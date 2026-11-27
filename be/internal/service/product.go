package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/keyboard-shop/be/internal/apperr"
	"github.com/keyboard-shop/be/internal/cache"
	"github.com/keyboard-shop/be/internal/model"
)

type ProductStore interface {
	List(ctx context.Context, f model.ProductFilter) ([]model.Product, int, error)
	Get(ctx context.Context, id int64) (*model.Product, error)
	Create(ctx context.Context, in model.ProductInput) (*model.Product, error)
	Update(ctx context.Context, id int64, in model.ProductInput) (*model.Product, error)
	Delete(ctx context.Context, id int64) error
}

const productCacheGroup = "products"

type ProductService struct {
	store ProductStore
	cache cache.Cache
}

func NewProductService(store ProductStore, c cache.Cache) *ProductService {
	return &ProductService{store: store, cache: c}
}

// List đọc qua cache. Key gồm "version" của nhóm products: mọi thao tác ghi
// tăng version → các key cũ tự hết hiệu lực (và hết hạn theo TTL).
func (s *ProductService) List(ctx context.Context, f model.ProductFilter) (*model.Page[model.Product], error) {
	if err := normalizeProductFilter(&f); err != nil {
		return nil, err
	}

	var key string
	if v := s.cache.Version(ctx, productCacheGroup); v != "" {
		key = fmt.Sprintf("%s:v%s:list:%s:%s:%d:%d", productCacheGroup, v, f.Category, url.QueryEscape(f.Query), f.Page, f.Size)
		if b, ok := s.cache.Get(ctx, key); ok {
			var page model.Page[model.Product]
			if json.Unmarshal(b, &page) == nil {
				return &page, nil
			}
		}
	}

	items, total, err := s.store.List(ctx, f)
	if err != nil {
		return nil, err
	}
	page := &model.Page[model.Product]{Items: items, Total: total, Page: f.Page, Size: f.Size}
	if key != "" {
		if b, err := json.Marshal(page); err == nil {
			s.cache.Set(ctx, key, b)
		}
	}
	return page, nil
}

func (s *ProductService) Get(ctx context.Context, id int64) (*model.Product, error) {
	return s.store.Get(ctx, id)
}

func (s *ProductService) Create(ctx context.Context, in model.ProductInput) (*model.Product, error) {
	if err := validateProduct(&in); err != nil {
		return nil, err
	}
	p, err := s.store.Create(ctx, in)
	if err != nil {
		return nil, err
	}
	s.Invalidate(ctx)
	return p, nil
}

func (s *ProductService) Update(ctx context.Context, id int64, in model.ProductInput) (*model.Product, error) {
	if err := validateProduct(&in); err != nil {
		return nil, err
	}
	p, err := s.store.Update(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.Invalidate(ctx)
	return p, nil
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	if err := s.store.Delete(ctx, id); err != nil {
		return err
	}
	s.Invalidate(ctx)
	return nil
}

// Invalidate xóa cache danh sách sản phẩm (gọi cả khi đặt/hủy đơn vì tồn kho đổi).
func (s *ProductService) Invalidate(ctx context.Context) {
	s.cache.Bump(ctx, productCacheGroup)
}

func normalizeProductFilter(f *model.ProductFilter) error {
	f.Category = strings.TrimSpace(f.Category)
	f.Query = strings.TrimSpace(f.Query)
	if f.Category != "" && !slices.Contains(model.Categories, f.Category) {
		return apperr.Validation("category phải là một trong %v", model.Categories)
	}
	if utf8.RuneCountInString(f.Query) > 100 {
		return apperr.Validation("q tối đa 100 ký tự")
	}
	normalizePage(&f.Page, &f.Size)
	return nil
}

func normalizePage(page, size *int) {
	if *page < 1 {
		*page = 1
	}
	if *size < 1 {
		*size = 20
	}
	if *size > 100 {
		*size = 100
	}
}

func validateProduct(in *model.ProductInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Brand = strings.TrimSpace(in.Brand)
	in.ImageURL = strings.TrimSpace(in.ImageURL)
	switch {
	case in.Name == "":
		return apperr.Validation("name là bắt buộc")
	case utf8.RuneCountInString(in.Name) > 200:
		return apperr.Validation("name tối đa 200 ký tự")
	case !slices.Contains(model.Categories, in.Category):
		return apperr.Validation("category phải là một trong %v", model.Categories)
	case utf8.RuneCountInString(in.Brand) > 100:
		return apperr.Validation("brand tối đa 100 ký tự")
	case utf8.RuneCountInString(in.Description) > 5000:
		return apperr.Validation("description tối đa 5000 ký tự")
	case in.Price < 0:
		return apperr.Validation("price phải >= 0")
	case in.Stock < 0:
		return apperr.Validation("stock phải >= 0")
	case len(in.ImageURL) > 500:
		return apperr.Validation("image_url tối đa 500 ký tự")
	}
	if in.ImageURL != "" {
		u, err := url.Parse(in.ImageURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return apperr.Validation("image_url phải là URL http(s)")
		}
	}
	return nil
}

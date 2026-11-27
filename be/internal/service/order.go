package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/keyboard-shop/be/internal/apperr"
	"github.com/keyboard-shop/be/internal/metrics"
	"github.com/keyboard-shop/be/internal/model"
	"github.com/keyboard-shop/be/internal/repository"
)

type OrderStore interface {
	Create(ctx context.Context, code string, in model.CreateOrderInput) (*model.Order, error)
	GetByCode(ctx context.Context, code string) (*model.Order, error)
	List(ctx context.Context, f model.OrderFilter) ([]model.Order, int, error)
	UpdateStatus(ctx context.Context, code, next string, check func(cur string) error) (*model.Order, error)
}

// Invalidator là phần của ProductService mà OrderService cần (đặt/hủy đơn làm đổi tồn kho).
type Invalidator interface{ Invalidate(ctx context.Context) }

const (
	maxItemsPerOrder = 20
	maxQtyPerItem    = 100
)

var (
	phoneRe = regexp.MustCompile(`^[0-9+\-\s]{8,20}$`)
	codeRe  = regexp.MustCompile(`^KB-\d{8}-[0-9A-F]{8}$`)
)

// transitions: trạng thái hiện tại → các trạng thái được phép chuyển tới.
var transitions = map[string][]string{
	model.StatusPending:   {model.StatusConfirmed, model.StatusCancelled},
	model.StatusConfirmed: {model.StatusShipping, model.StatusCancelled},
	model.StatusShipping:  {model.StatusDone},
}

var allStatuses = []string{model.StatusPending, model.StatusConfirmed, model.StatusShipping, model.StatusDone, model.StatusCancelled}

type OrderService struct {
	store    OrderStore
	products Invalidator
	now      func() time.Time
	newCode  func(time.Time) string
}

func NewOrderService(store OrderStore, products Invalidator) *OrderService {
	return &OrderService{store: store, products: products, now: time.Now, newCode: generateCode}
}

func (s *OrderService) Create(ctx context.Context, in model.CreateOrderInput) (*model.Order, error) {
	in.Items = mergeItems(in.Items)
	if err := validateOrder(&in); err != nil {
		return nil, err
	}

	// Mã đơn ngẫu nhiên; trùng (cực hiếm) thì sinh lại.
	for attempt := 0; ; attempt++ {
		o, err := s.store.Create(ctx, s.newCode(s.now()), in)
		if errors.Is(err, repository.ErrDuplicateCode) && attempt < 3 {
			continue
		}
		if err != nil {
			return nil, err
		}
		metrics.OrdersCreated.Inc()
		s.products.Invalidate(ctx)
		return o, nil
	}
}

func (s *OrderService) Get(ctx context.Context, code string) (*model.Order, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !codeRe.MatchString(code) {
		return nil, apperr.NotFound("Không tìm thấy đơn hàng %s", code)
	}
	return s.store.GetByCode(ctx, code)
}

func (s *OrderService) List(ctx context.Context, f model.OrderFilter) (*model.Page[model.Order], error) {
	if f.Status != "" && !slices.Contains(allStatuses, f.Status) {
		return nil, apperr.Validation("status phải là một trong %v", allStatuses)
	}
	normalizePage(&f.Page, &f.Size)
	items, total, err := s.store.List(ctx, f)
	if err != nil {
		return nil, err
	}
	return &model.Page[model.Order]{Items: items, Total: total, Page: f.Page, Size: f.Size}, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, code, next string) (*model.Order, error) {
	if !slices.Contains(allStatuses, next) {
		return nil, apperr.Validation("status phải là một trong %v", allStatuses)
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if !codeRe.MatchString(code) {
		return nil, apperr.NotFound("Không tìm thấy đơn hàng %s", code)
	}
	o, err := s.store.UpdateStatus(ctx, code, next, func(cur string) error {
		return CheckTransition(cur, next)
	})
	if err != nil {
		return nil, err
	}
	if next == model.StatusCancelled {
		s.products.Invalidate(ctx)
	}
	return o, nil
}

// CheckTransition trả lỗi INVALID_STATUS nếu không được chuyển cur → next.
func CheckTransition(cur, next string) error {
	if slices.Contains(transitions[cur], next) {
		return nil
	}
	return apperr.InvalidStatus("Không thể chuyển đơn từ %s sang %s", cur, next)
}

func validateOrder(in *model.CreateOrderInput) error {
	in.CustomerName = strings.TrimSpace(in.CustomerName)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Address = strings.TrimSpace(in.Address)
	switch {
	case in.CustomerName == "":
		return apperr.Validation("customer_name là bắt buộc")
	case utf8.RuneCountInString(in.CustomerName) > 100:
		return apperr.Validation("customer_name tối đa 100 ký tự")
	case !phoneRe.MatchString(in.Phone):
		return apperr.Validation("phone không hợp lệ")
	case in.Address == "":
		return apperr.Validation("address là bắt buộc")
	case utf8.RuneCountInString(in.Address) > 500:
		return apperr.Validation("address tối đa 500 ký tự")
	case len(in.Items) == 0:
		return apperr.Validation("items không được rỗng")
	case len(in.Items) > maxItemsPerOrder:
		return apperr.Validation("tối đa %d sản phẩm mỗi đơn", maxItemsPerOrder)
	}
	for _, it := range in.Items {
		if it.ProductID <= 0 {
			return apperr.Validation("product_id không hợp lệ")
		}
		if it.Quantity <= 0 || it.Quantity > maxQtyPerItem {
			return apperr.Validation("quantity phải từ 1 đến %d", maxQtyPerItem)
		}
	}
	return nil
}

// mergeItems gộp các dòng trùng product_id và sắp theo product_id tăng dần
// (thứ tự khóa cố định → hai đơn đồng thời không deadlock).
func mergeItems(items []model.OrderItemInput) []model.OrderItemInput {
	qty := map[int64]int64{}
	for _, it := range items {
		qty[it.ProductID] += it.Quantity
	}
	out := make([]model.OrderItemInput, 0, len(qty))
	for id, q := range qty {
		out = append(out, model.OrderItemInput{ProductID: id, Quantity: q})
	}
	slices.SortFunc(out, func(a, b model.OrderItemInput) int {
		switch {
		case a.ProductID < b.ProductID:
			return -1
		case a.ProductID > b.ProductID:
			return 1
		}
		return 0
	})
	return out
}

// generateCode sinh mã dạng KB-20261124-1A2B3C4D.
func generateCode(t time.Time) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "KB-" + t.UTC().Format("20060102") + "-" + strings.ToUpper(hex.EncodeToString(b))
}

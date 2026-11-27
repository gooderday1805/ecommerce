package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/keyboard-shop/be/internal/apperr"
	"github.com/keyboard-shop/be/internal/model"
	"github.com/keyboard-shop/be/internal/repository"
)

var ctx = context.Background()

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || e.Code != code {
		t.Fatalf("want error code %s, got %v", code, err)
	}
}

func validProduct() model.ProductInput {
	return model.ProductInput{Name: " K8 Pro ", Category: "keyboard", Price: 100, Stock: 5, ImageURL: "https://x.io/a.png"}
}

// ---------- ProductService ----------

func TestProductList_CachesAndInvalidates(t *testing.T) {
	store := newFakeProducts(model.Product{ID: 1, Name: "A", Category: "keyboard"})
	c := newFakeCache()
	s := NewProductService(store, c)

	for i := 0; i < 3; i++ {
		if _, err := s.List(ctx, model.ProductFilter{}); err != nil {
			t.Fatal(err)
		}
	}
	if store.listCalls != 1 {
		t.Fatalf("want 1 DB call (2 cache hits), got %d", store.listCalls)
	}

	if _, err := s.Create(ctx, validProduct()); err != nil {
		t.Fatal(err)
	}
	page, err := s.List(ctx, model.ProductFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if store.listCalls != 2 || page.Total != 2 {
		t.Fatalf("cache not invalidated after create: calls=%d total=%d", store.listCalls, page.Total)
	}
}

func TestProductList_RedisDownFallsBackToDB(t *testing.T) {
	store := newFakeProducts(model.Product{ID: 1, Name: "A", Category: "keyboard"})
	c := newFakeCache()
	c.down = true
	s := NewProductService(store, c)
	for i := 0; i < 2; i++ {
		if _, err := s.List(ctx, model.ProductFilter{}); err != nil {
			t.Fatal(err)
		}
	}
	if store.listCalls != 2 {
		t.Fatalf("want every call to hit DB, got %d", store.listCalls)
	}
}

func TestProductList_FilterValidationAndPaging(t *testing.T) {
	s := NewProductService(newFakeProducts(), newFakeCache())
	_, err := s.List(ctx, model.ProductFilter{Category: "mouse"})
	assertCode(t, err, apperr.CodeValidation)

	_, err = s.List(ctx, model.ProductFilter{Query: strings.Repeat("a", 101)})
	assertCode(t, err, apperr.CodeValidation)

	page, err := s.List(ctx, model.ProductFilter{Page: -1, Size: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if page.Page != 1 || page.Size != 100 {
		t.Fatalf("paging not normalized: %+v", page)
	}
}

func TestProductList_StoreError(t *testing.T) {
	store := newFakeProducts()
	store.err = errors.New("db down")
	s := NewProductService(store, newFakeCache())
	if _, err := s.List(ctx, model.ProductFilter{}); err == nil {
		t.Fatal("want error")
	}
}

func TestValidateProduct(t *testing.T) {
	cases := map[string]func(*model.ProductInput){
		"empty name":   func(p *model.ProductInput) { p.Name = "  " },
		"long name":    func(p *model.ProductInput) { p.Name = strings.Repeat("x", 201) },
		"bad category": func(p *model.ProductInput) { p.Category = "mouse" },
		"long brand":   func(p *model.ProductInput) { p.Brand = strings.Repeat("x", 101) },
		"long desc":    func(p *model.ProductInput) { p.Description = strings.Repeat("x", 5001) },
		"neg price":    func(p *model.ProductInput) { p.Price = -1 },
		"neg stock":    func(p *model.ProductInput) { p.Stock = -1 },
		"bad url":      func(p *model.ProductInput) { p.ImageURL = "javascript:alert(1)" },
		"long url":     func(p *model.ProductInput) { p.ImageURL = "https://x.io/" + strings.Repeat("a", 500) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			in := validProduct()
			mutate(&in)
			assertCode(t, validateProduct(&in), apperr.CodeValidation)
		})
	}
	in := validProduct()
	if err := validateProduct(&in); err != nil || in.Name != "K8 Pro" {
		t.Fatalf("valid input rejected or not trimmed: %v %q", err, in.Name)
	}
}

func TestProductCRUD(t *testing.T) {
	c := newFakeCache()
	s := NewProductService(newFakeProducts(), c)

	p, err := s.Create(ctx, validProduct())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	in := validProduct()
	in.Name = "New"
	if got, err := s.Update(ctx, p.ID, in); err != nil || got.Name != "New" {
		t.Fatalf("update: %v %+v", err, got)
	}
	_, err = s.Update(ctx, 999, in)
	assertCode(t, err, apperr.CodeNotFound)
	in.Price = -5
	_, err = s.Update(ctx, p.ID, in)
	assertCode(t, err, apperr.CodeValidation)
	_, err = s.Create(ctx, in)
	assertCode(t, err, apperr.CodeValidation)

	if err := s.Delete(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	assertCode(t, s.Delete(ctx, p.ID), apperr.CodeNotFound)
	if c.version != 3 { // create + update + delete
		t.Fatalf("want 3 invalidations, got %d", c.version)
	}
}

// ---------- OrderService ----------

func validOrder() model.CreateOrderInput {
	return model.CreateOrderInput{
		CustomerName: "Nguyễn Văn A", Phone: "0901234567", Address: "HCM",
		Items: []model.OrderItemInput{{ProductID: 5, Quantity: 1}, {ProductID: 2, Quantity: 2}, {ProductID: 5, Quantity: 3}},
	}
}

func newOrderSvc() (*OrderService, *fakeOrders, *countInvalidator) {
	store, inv := newFakeOrders(), &countInvalidator{}
	s := NewOrderService(store, inv)
	s.now = func() time.Time { return time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC) }
	return s, store, inv
}

func TestCreateOrder_MergesAndSortsItems(t *testing.T) {
	s, store, inv := newOrderSvc()
	o, err := s.Create(ctx, validOrder())
	if err != nil {
		t.Fatal(err)
	}
	got := store.created[0].Items
	want := []model.OrderItemInput{{ProductID: 2, Quantity: 2}, {ProductID: 5, Quantity: 4}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("items not merged/sorted: %+v", got)
	}
	if !codeRe.MatchString(o.Code) || !strings.HasPrefix(o.Code, "KB-20261124-") {
		t.Fatalf("bad code %q", o.Code)
	}
	if inv.n != 1 {
		t.Fatal("product cache not invalidated after order")
	}
}

func TestCreateOrder_RetriesDuplicateCode(t *testing.T) {
	s, store, _ := newOrderSvc()
	store.createErrs = []error{repository.ErrDuplicateCode, repository.ErrDuplicateCode, nil}
	if _, err := s.Create(ctx, validOrder()); err != nil {
		t.Fatal(err)
	}
	if len(store.codes) != 3 {
		t.Fatalf("want 3 attempts, got %d", len(store.codes))
	}

	store.createErrs = []error{repository.ErrDuplicateCode, repository.ErrDuplicateCode, repository.ErrDuplicateCode, repository.ErrDuplicateCode}
	if _, err := s.Create(ctx, validOrder()); !errors.Is(err, repository.ErrDuplicateCode) {
		t.Fatalf("want give-up after retries, got %v", err)
	}
}

func TestCreateOrder_PropagatesOutOfStock(t *testing.T) {
	s, store, inv := newOrderSvc()
	store.createErrs = []error{apperr.OutOfStock("hết")}
	_, err := s.Create(ctx, validOrder())
	assertCode(t, err, apperr.CodeOutOfStock)
	if inv.n != 0 {
		t.Fatal("must not invalidate on failure")
	}
}

func TestCreateOrder_Validation(t *testing.T) {
	cases := map[string]func(*model.CreateOrderInput){
		"no name":      func(o *model.CreateOrderInput) { o.CustomerName = " " },
		"long name":    func(o *model.CreateOrderInput) { o.CustomerName = strings.Repeat("a", 101) },
		"bad phone":    func(o *model.CreateOrderInput) { o.Phone = "abc" },
		"no address":   func(o *model.CreateOrderInput) { o.Address = "" },
		"long address": func(o *model.CreateOrderInput) { o.Address = strings.Repeat("a", 501) },
		"no items":     func(o *model.CreateOrderInput) { o.Items = nil },
		"bad product":  func(o *model.CreateOrderInput) { o.Items = []model.OrderItemInput{{ProductID: 0, Quantity: 1}} },
		"zero qty":     func(o *model.CreateOrderInput) { o.Items = []model.OrderItemInput{{ProductID: 1, Quantity: 0}} },
		"merged qty too large": func(o *model.CreateOrderInput) {
			o.Items = []model.OrderItemInput{{ProductID: 1, Quantity: 60}, {ProductID: 1, Quantity: 60}}
		},
		"too many items": func(o *model.CreateOrderInput) {
			o.Items = nil
			for i := 1; i <= 21; i++ {
				o.Items = append(o.Items, model.OrderItemInput{ProductID: int64(i), Quantity: 1})
			}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s, store, _ := newOrderSvc()
			in := validOrder()
			mutate(&in)
			_, err := s.Create(ctx, in)
			assertCode(t, err, apperr.CodeValidation)
			if len(store.codes) != 0 {
				t.Fatal("store must not be called on invalid input")
			}
		})
	}
}

func TestGetOrder(t *testing.T) {
	s, _, _ := newOrderSvc()
	o, err := s.Create(ctx, validOrder())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, " "+strings.ToLower(o.Code)+" "); err != nil {
		t.Fatalf("lookup should be case/space-insensitive: %v", err)
	}
	_, err = s.Get(ctx, "'; DROP TABLE orders; --")
	assertCode(t, err, apperr.CodeNotFound)
}

func TestListOrders(t *testing.T) {
	s, _, _ := newOrderSvc()
	_, err := s.List(ctx, model.OrderFilter{Status: "LOST"})
	assertCode(t, err, apperr.CodeValidation)
	if _, err := s.Create(ctx, validOrder()); err != nil {
		t.Fatal(err)
	}
	page, err := s.List(ctx, model.OrderFilter{Status: model.StatusPending})
	if err != nil || page.Total != 1 || page.Size != 20 {
		t.Fatalf("list: %v %+v", err, page)
	}
}

func TestUpdateStatus(t *testing.T) {
	s, _, inv := newOrderSvc()
	o, _ := s.Create(ctx, validOrder())
	inv.n = 0

	if _, err := s.UpdateStatus(ctx, o.Code, model.StatusConfirmed); err != nil {
		t.Fatal(err)
	}
	_, err := s.UpdateStatus(ctx, o.Code, model.StatusDone) // CONFIRMED → DONE: không được nhảy cóc
	assertCode(t, err, apperr.CodeInvalidStatus)

	if _, err := s.UpdateStatus(ctx, o.Code, model.StatusCancelled); err != nil {
		t.Fatal(err)
	}
	if inv.n != 1 {
		t.Fatal("cancel must invalidate product cache (stock restored)")
	}
	_, err = s.UpdateStatus(ctx, o.Code, model.StatusPending)
	assertCode(t, err, apperr.CodeInvalidStatus)

	_, err = s.UpdateStatus(ctx, o.Code, "WHATEVER")
	assertCode(t, err, apperr.CodeValidation)
	_, err = s.UpdateStatus(ctx, "bad", model.StatusDone)
	assertCode(t, err, apperr.CodeNotFound)
}

func TestCheckTransition(t *testing.T) {
	ok := [][2]string{
		{"PENDING", "CONFIRMED"}, {"PENDING", "CANCELLED"},
		{"CONFIRMED", "SHIPPING"}, {"CONFIRMED", "CANCELLED"}, {"SHIPPING", "DONE"},
	}
	for _, c := range ok {
		if err := CheckTransition(c[0], c[1]); err != nil {
			t.Errorf("%s→%s should be allowed", c[0], c[1])
		}
	}
	bad := [][2]string{{"SHIPPING", "CANCELLED"}, {"DONE", "PENDING"}, {"CANCELLED", "CONFIRMED"}, {"PENDING", "PENDING"}}
	for _, c := range bad {
		if CheckTransition(c[0], c[1]) == nil {
			t.Errorf("%s→%s should be rejected", c[0], c[1])
		}
	}
}

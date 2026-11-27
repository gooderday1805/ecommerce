package service

import (
	"context"
	"sort"

	"github.com/keyboard-shop/be/internal/apperr"
	"github.com/keyboard-shop/be/internal/model"
)

// ---- fake cache ----

type fakeCache struct {
	data    map[string][]byte
	version int
	down    bool
	gets    int
}

func newFakeCache() *fakeCache { return &fakeCache{data: map[string][]byte{}} }

func (c *fakeCache) Get(_ context.Context, k string) ([]byte, bool) {
	c.gets++
	if c.down {
		return nil, false
	}
	b, ok := c.data[k]
	return b, ok
}
func (c *fakeCache) Set(_ context.Context, k string, v []byte) {
	if !c.down {
		c.data[k] = v
	}
}
func (c *fakeCache) Version(context.Context, string) string {
	if c.down {
		return ""
	}
	return string(rune('0' + c.version))
}
func (c *fakeCache) Bump(context.Context, string) { c.version++ }

// ---- fake product store ----

type fakeProducts struct {
	items     map[int64]model.Product
	nextID    int64
	listCalls int
	err       error
}

func newFakeProducts(ps ...model.Product) *fakeProducts {
	f := &fakeProducts{items: map[int64]model.Product{}, nextID: 1}
	for _, p := range ps {
		f.items[p.ID] = p
		if p.ID >= f.nextID {
			f.nextID = p.ID + 1
		}
	}
	return f
}

func (f *fakeProducts) List(_ context.Context, flt model.ProductFilter) ([]model.Product, int, error) {
	f.listCalls++
	if f.err != nil {
		return nil, 0, f.err
	}
	out := []model.Product{}
	for _, p := range f.items {
		if flt.Category == "" || p.Category == flt.Category {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, len(out), nil
}
func (f *fakeProducts) Get(_ context.Context, id int64) (*model.Product, error) {
	p, ok := f.items[id]
	if !ok {
		return nil, apperr.NotFound("not found")
	}
	return &p, nil
}
func (f *fakeProducts) Create(_ context.Context, in model.ProductInput) (*model.Product, error) {
	p := model.Product{ID: f.nextID, Name: in.Name, Category: in.Category, Price: in.Price, Stock: in.Stock}
	f.items[p.ID] = p
	f.nextID++
	return &p, nil
}
func (f *fakeProducts) Update(_ context.Context, id int64, in model.ProductInput) (*model.Product, error) {
	if _, ok := f.items[id]; !ok {
		return nil, apperr.NotFound("not found")
	}
	p := model.Product{ID: id, Name: in.Name, Category: in.Category, Price: in.Price, Stock: in.Stock}
	f.items[id] = p
	return &p, nil
}
func (f *fakeProducts) Delete(_ context.Context, id int64) error {
	if _, ok := f.items[id]; !ok {
		return apperr.NotFound("not found")
	}
	delete(f.items, id)
	return nil
}

// ---- fake order store ----

type fakeOrders struct {
	created    []model.CreateOrderInput
	codes      []string
	createErrs []error // lần lượt trả lỗi cho mỗi lần gọi Create
	orders     map[string]*model.Order
}

func newFakeOrders() *fakeOrders { return &fakeOrders{orders: map[string]*model.Order{}} }

func (f *fakeOrders) Create(_ context.Context, code string, in model.CreateOrderInput) (*model.Order, error) {
	f.codes = append(f.codes, code)
	if len(f.createErrs) > 0 {
		err := f.createErrs[0]
		f.createErrs = f.createErrs[1:]
		if err != nil {
			return nil, err
		}
	}
	f.created = append(f.created, in)
	o := &model.Order{Code: code, CustomerName: in.CustomerName, Status: model.StatusPending}
	f.orders[code] = o
	return o, nil
}
func (f *fakeOrders) GetByCode(_ context.Context, code string) (*model.Order, error) {
	o, ok := f.orders[code]
	if !ok {
		return nil, apperr.NotFound("not found")
	}
	return o, nil
}
func (f *fakeOrders) List(context.Context, model.OrderFilter) ([]model.Order, int, error) {
	out := []model.Order{}
	for _, o := range f.orders {
		out = append(out, *o)
	}
	return out, len(out), nil
}
func (f *fakeOrders) UpdateStatus(_ context.Context, code, next string, check func(string) error) (*model.Order, error) {
	o, ok := f.orders[code]
	if !ok {
		return nil, apperr.NotFound("not found")
	}
	if err := check(o.Status); err != nil {
		return nil, err
	}
	o.Status = next
	return o, nil
}

type countInvalidator struct{ n int }

func (c *countInvalidator) Invalidate(context.Context) { c.n++ }

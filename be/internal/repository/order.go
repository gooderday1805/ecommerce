package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/keyboard-shop/be/internal/apperr"
	"github.com/keyboard-shop/be/internal/model"
)

// ErrDuplicateCode báo mã đơn bị trùng; service sẽ sinh mã khác và thử lại.
var ErrDuplicateCode = errors.New("duplicate order code")

type OrderRepo struct{ db *sql.DB }

func NewOrderRepo(db *sql.DB) *OrderRepo { return &OrderRepo{db: db} }

// Create trừ kho và ghi đơn trong MỘT transaction.
// items phải đã được gộp trùng và sắp theo product_id tăng dần (service lo) để tránh deadlock.
func (r *OrderRepo) Create(ctx context.Context, code string, in model.CreateOrderInput) (*model.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op sau Commit

	o := &model.Order{
		Code: code, CustomerName: in.CustomerName, Phone: in.Phone, Address: in.Address,
		Status: model.StatusPending,
	}

	for _, it := range in.Items {
		// Trừ kho có điều kiện: không bao giờ đọc-rồi-ghi.
		res, err := tx.ExecContext(ctx,
			"UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?",
			it.Quantity, it.ProductID, it.Quantity)
		if err != nil {
			return nil, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}

		var name string
		var price, stock int64
		err = tx.QueryRowContext(ctx, "SELECT name, price, stock FROM products WHERE id = ?", it.ProductID).
			Scan(&name, &price, &stock)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("Không tìm thấy sản phẩm %d", it.ProductID)
		}
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, apperr.OutOfStock("Sản phẩm \"%s\" không đủ hàng (còn %d)", name, stock)
		}

		o.Items = append(o.Items, model.OrderItem{
			ProductID: it.ProductID, ProductName: name, UnitPrice: price, Quantity: it.Quantity,
		})
		o.Total += price * it.Quantity // giá lấy từ DB, không tin client
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO orders (code, customer_name, phone, address, total, status) VALUES (?, ?, ?, ?, ?, ?)`,
		o.Code, o.CustomerName, o.Phone, o.Address, o.Total, o.Status)
	if isMySQLErr(err, errDupEntry) {
		return nil, ErrDuplicateCode
	}
	if err != nil {
		return nil, err
	}
	if o.ID, err = res.LastInsertId(); err != nil {
		return nil, err
	}

	ph := make([]string, len(o.Items))
	args := make([]any, 0, len(o.Items)*5)
	for i, it := range o.Items {
		ph[i] = "(?, ?, ?, ?, ?)"
		args = append(args, o.ID, it.ProductID, it.ProductName, it.UnitPrice, it.Quantity)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity) VALUES "+strings.Join(ph, ","),
		args...); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByCode(ctx, code)
}

func (r *OrderRepo) GetByCode(ctx context.Context, code string) (*model.Order, error) {
	var o model.Order
	err := r.db.QueryRowContext(ctx,
		`SELECT id, code, customer_name, phone, address, total, status, created_at FROM orders WHERE code = ?`, code).
		Scan(&o.ID, &o.Code, &o.CustomerName, &o.Phone, &o.Address, &o.Total, &o.Status, &o.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("Không tìm thấy đơn hàng %s", code)
	}
	if err != nil {
		return nil, err
	}
	items, err := r.items(ctx, []int64{o.ID})
	if err != nil {
		return nil, err
	}
	o.Items = items[o.ID]
	return &o, nil
}

func (r *OrderRepo) List(ctx context.Context, f model.OrderFilter) ([]model.Order, int, error) {
	cond, args := "", []any{}
	if f.Status != "" {
		cond, args = " WHERE status = ?", append(args, f.Status)
	}
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM orders"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, code, customer_name, phone, address, total, status, created_at FROM orders`+cond+
			` ORDER BY id DESC LIMIT ? OFFSET ?`, append(args, f.Size, (f.Page-1)*f.Size)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	orders := []model.Order{}
	var ids []int64
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.Code, &o.CustomerName, &o.Phone, &o.Address, &o.Total, &o.Status, &o.CreatedAt); err != nil {
			return nil, 0, err
		}
		orders = append(orders, o)
		ids = append(ids, o.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	items, err := r.items(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range orders {
		orders[i].Items = items[orders[i].ID]
	}
	return orders, total, nil
}

// UpdateStatus khóa dòng đơn (FOR UPDATE), gọi check để kiểm tra chuyển trạng thái,
// và hoàn kho nếu chuyển sang CANCELLED.
func (r *OrderRepo) UpdateStatus(ctx context.Context, code, next string, check func(cur string) error) (*model.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	var id int64
	var cur string
	err = tx.QueryRowContext(ctx, "SELECT id, status FROM orders WHERE code = ? FOR UPDATE", code).Scan(&id, &cur)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("Không tìm thấy đơn hàng %s", code)
	}
	if err != nil {
		return nil, err
	}
	if err := check(cur); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, "UPDATE orders SET status = ? WHERE id = ?", next, id); err != nil {
		return nil, err
	}
	if next == model.StatusCancelled {
		// Hoàn kho; sắp theo product_id để cùng thứ tự khóa với Create.
		if _, err := tx.ExecContext(ctx,
			`UPDATE products p
			   JOIN (SELECT product_id, SUM(quantity) AS qty FROM order_items WHERE order_id = ? GROUP BY product_id) i
			     ON p.id = i.product_id
			    SET p.stock = p.stock + i.qty`, id); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByCode(ctx, code)
}

func (r *OrderRepo) items(ctx context.Context, orderIDs []int64) (map[int64][]model.OrderItem, error) {
	out := map[int64][]model.OrderItem{}
	if len(orderIDs) == 0 {
		return out, nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(orderIDs)), ",")
	args := make([]any, len(orderIDs))
	for i, id := range orderIDs {
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx,
		"SELECT order_id, product_id, product_name, unit_price, quantity FROM order_items WHERE order_id IN ("+ph+") ORDER BY id",
		args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var oid int64
		var it model.OrderItem
		if err := rows.Scan(&oid, &it.ProductID, &it.ProductName, &it.UnitPrice, &it.Quantity); err != nil {
			return nil, err
		}
		out[oid] = append(out[oid], it)
	}
	return out, rows.Err()
}

package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/keyboard-shop/be/internal/apperr"
	"github.com/keyboard-shop/be/internal/model"
)

type ProductRepo struct{ db *sql.DB }

func NewProductRepo(db *sql.DB) *ProductRepo { return &ProductRepo{db: db} }

const productCols = `id, name, category, brand, description, price, stock, image_url, created_at, updated_at`

type scanner interface{ Scan(dest ...any) error }

func scanProduct(s scanner) (model.Product, error) {
	var p model.Product
	var brand, desc, img sql.NullString
	err := s.Scan(&p.ID, &p.Name, &p.Category, &brand, &desc, &p.Price, &p.Stock, &img, &p.CreatedAt, &p.UpdatedAt)
	p.Brand, p.Description, p.ImageURL = nullStr(brand), nullStr(desc), nullStr(img)
	return p, err
}

func (r *ProductRepo) List(ctx context.Context, f model.ProductFilter) ([]model.Product, int, error) {
	var where []string
	var args []any
	if f.Category != "" {
		where = append(where, "category = ?")
		args = append(args, f.Category)
	}
	if f.Query != "" {
		where = append(where, "name LIKE ?")
		args = append(args, "%"+escapeLike(f.Query)+"%")
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM products"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := "SELECT " + productCols + " FROM products" + cond + " ORDER BY id DESC LIMIT ? OFFSET ?"
	rows, err := r.db.QueryContext(ctx, q, append(args, f.Size, (f.Page-1)*f.Size)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	return items, total, rows.Err()
}

func (r *ProductRepo) Get(ctx context.Context, id int64) (*model.Product, error) {
	p, err := scanProduct(r.db.QueryRowContext(ctx, "SELECT "+productCols+" FROM products WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NotFound("Không tìm thấy sản phẩm %d", id)
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepo) Create(ctx context.Context, in model.ProductInput) (*model.Product, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO products (name, category, brand, description, price, stock, image_url)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.Name, in.Category, in.Brand, in.Description, in.Price, in.Stock, in.ImageURL)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, id)
}

func (r *ProductRepo) Update(ctx context.Context, id int64, in model.ProductInput) (*model.Product, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE products SET name = ?, category = ?, brand = ?, description = ?, price = ?, stock = ?, image_url = ?
		 WHERE id = ?`,
		in.Name, in.Category, in.Brand, in.Description, in.Price, in.Stock, in.ImageURL, id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, apperr.NotFound("Không tìm thấy sản phẩm %d", id)
	}
	return r.Get(ctx, id)
}

func (r *ProductRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id = ?", id)
	if isMySQLErr(err, errRowIsReferred) {
		return apperr.ProductInUse("Sản phẩm %d đã có trong đơn hàng, không thể xóa", id)
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.NotFound("Không tìm thấy sản phẩm %d", id)
	}
	return nil
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

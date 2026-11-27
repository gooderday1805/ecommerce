package model

import "time"

const (
	CategoryKeyboard = "keyboard"
	CategorySwitch   = "switch"
	CategoryKeycap   = "keycap"
)

var Categories = []string{CategoryKeyboard, CategorySwitch, CategoryKeycap}

const (
	StatusPending   = "PENDING"
	StatusConfirmed = "CONFIRMED"
	StatusShipping  = "SHIPPING"
	StatusDone      = "DONE"
	StatusCancelled = "CANCELLED"
)

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	Brand       string    `json:"brand"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	Stock       int64     `json:"stock"`
	ImageURL    string    `json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProductInput là body của POST/PUT /api/products.
type ProductInput struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Brand       string `json:"brand"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Stock       int64  `json:"stock"`
	ImageURL    string `json:"image_url"`
}

type ProductFilter struct {
	Category string
	Query    string
	Page     int
	Size     int
}

type Page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
	Page  int `json:"page"`
	Size  int `json:"size"`
}

type OrderItem struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	UnitPrice   int64  `json:"unit_price"`
	Quantity    int64  `json:"quantity"`
}

type Order struct {
	ID           int64       `json:"-"`
	Code         string      `json:"code"`
	CustomerName string      `json:"customer_name"`
	Phone        string      `json:"phone"`
	Address      string      `json:"address"`
	Total        int64       `json:"total"`
	Status       string      `json:"status"`
	Items        []OrderItem `json:"items"`
	CreatedAt    time.Time   `json:"created_at"`
}

type OrderItemInput struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

// CreateOrderInput là body của POST /api/orders. Không nhận giá từ client.
type CreateOrderInput struct {
	CustomerName string           `json:"customer_name"`
	Phone        string           `json:"phone"`
	Address      string           `json:"address"`
	Items        []OrderItemInput `json:"items"`
}

type OrderFilter struct {
	Status string
	Page   int
	Size   int
}

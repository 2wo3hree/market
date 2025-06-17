package models

import (
	"database/sql"
	"time"
)

type SupplierStatus int

const (
    StatusActive  SupplierStatus = 1
    StatusBlocked SupplierStatus = 2
    StatusPending SupplierStatus = 3
    StatusDeleted SupplierStatus = 4
)

type Suppliers []*Supplier

type Supplier struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	PhoneOne    string        `json:"phone1"`
    PhoneTwo    string        `json:"phone2"`
	Lat 		string 		  `json:"lat"`
	Lon 		string 		  `json:"lon"`
	Status 		SupplierStatus`json:"status"`
	Description string        `json:"description"`
	CreatedAt   time.Time     `json:"created_at"`
	CreatedBy   int           `json:"created_by"`
	UpdatedAt   sql.NullTime  `json:"updated_at"`
	UpdatedBy   sql.NullInt64 `json:"updated_by"`
	DeletedAt   sql.NullTime  `json:"deleted_at"`
	DeletedBy   sql.NullInt64 `json:"deleted_by"`
}

type SupplierProduct struct {
    ID               int64     `json:"id"`
    SupplierID       int64     `json:"supplier_id"`
    ProductID        int64     `json:"product_id"`
    Price            int64     `json:"price"`
    DiscountRatio    int       `json:"discount_ratio"`
    MinOrderQuantity int       `json:"min_order_quantity"`
    CreatedAt        time.Time `json:"created_at"`
}

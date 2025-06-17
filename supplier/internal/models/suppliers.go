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
    Id          int64              `json:"id"`
    Name        string             `json:"name" db:"name"`
    Address     string             `json:"address" db:"address"`
    Phone1      string             `json:"phone1" db:"phone1"`
    Phone2      sql.NullString     `json:"phone2" db:"phone2"`
    Lat         string             `json:"lat" db:"lat"`
    Lon         string             `json:"lon" db:"lon"`
    Status      SupplierStatus     `json:"status" db:"status"`
    Description sql.NullString     `json:"description" db:"description"`
    CreatedAt   time.Time          `json:"created_at" db:"created_at"`
    CreatedBy   int                `json:"created_by" db:"created_by"`
    UpdatedAt   sql.NullTime       `json:"updated_at" db:"updated_at"`
    UpdatedBy   sql.NullInt64      `json:"updated_by" db:"updated_by"`
    DeletedAt   sql.NullTime       `json:"deleted_at" db:"deleted_at"`
    DeletedBy   sql.NullInt64      `json:"deleted_by" db:"deleted_by"`
    Products    []*SupplierProduct `json:"products,omitempty" db:"-"`
}

type SupplierProduct struct {
    Id               int64     `json:"id" db:"id"`
    SupplierId       int64     `json:"supplier_id" db:"supplier_id"`
    ProductId        int64     `json:"product_id" db:"product_id"`
    Price            int64     `json:"price" db:"price"`
    DiscountRatio    int       `json:"discount_ratio" db:"discount_ratio"`
    MinOrderQuantity int       `json:"min_order_quantity" db:"min_order_quantity"`
    CreatedAt        time.Time `json:"created_at" db:"created_at"`
}

package models

import "database/sql"

type SupplierCreateIn struct {
	Name        string `json:"name" validate:"required"`
	Address     string `json:"address" validate:"required"`
	Phone1      string `json:"phone1" validate:"required"`
	Phone2      string `json:"phone2,omitempty"`
	Lat         string `json:"lat" validate:"required"`
	Lon         string `json:"lon" validate:"required"`
	Status      string `json:"status" validate:"oneof=active blocked pending"`
	Description string `json:"description,omitempty"`
	CreatedBy   int64  `json:"created_by" validate:"required"`
}

func (r *SupplierCreateIn) ToModel() *Supplier {
    return &Supplier{
        Name:        r.Name,
        Address:     r.Address,
        Phone1:      r.Phone1,
        Phone2:      sql.NullString{String: r.Phone2, Valid: r.Phone2 != ""},
        Lat:         r.Lat,
        Lon:         r.Lon,
        Status:      SupplierStatusFromString(r.Status),
        Description: sql.NullString{String: r.Description, Valid: r.Description != ""},
        CreatedBy:   int(r.CreatedBy),
    }
}

type SupplierUpdateIn struct {
	Id          int64  `json:"id" validate:"required"`
	Name        string `json:"name,omitempty"`
	Address     string `json:"address,omitempty"`
	Phone1      string `json:"phone1,omitempty"`
	Phone2      string `json:"phone2,omitempty"`
	Status      string `json:"status,omitempty" validate:"omitempty,oneof=active blocked pending"`
	Description string `json:"description,omitempty"`
	UpdatedBy   int64  `json:"updated_by" validate:"required"`
}

type SupplierProductAddIn struct {
	SupplierID       int64 `json:"supplier_id" validate:"required"`
	ProductID        int64 `json:"product_id" validate:"required"`
	Price            int64 `json:"price" validate:"required,gt=0"`
	DiscountRatio    int   `json:"discount_ratio" validate:"gte=0,lte=100"`
	MinOrderQuantity int   `json:"min_order_quantity" validate:"gt=0"`
}

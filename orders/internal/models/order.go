package models

import (
	"time"
)

type Order struct {
	ID             int64        `json:"id"`
	Request_number string       `json:"request_number"`
	Parent_id      int64        `json:"parent_id"` // в случае отмены заявки
	Store_id       int64        `json:"store_id"`
	Warehouse_id   int64        `json:"warehouse_id"`
	Suppliers_id   int64        `json:"suppliers_id"`
	Product_id     int64        `json:"product_id"`   //ид конкретного товара
	Quantity       int          `json:"quantity"`     //количество 1 товара
	Total_amount   int64        `json:"total_amount"` //
	Status         string       `json:"status"`
	Description    string       `json:"description"`
	Created_at     *time.Time   `json:"created_at"`
	Created_by     int          `json:"created_by"`
	Updated_at     *time.Time   `json:"updated_at"`
	Updated_by     int          `json:"updated_by"`
	Deleted_at     *time.Time   `json:"-"`
	Deleted_by     int          `json:"-"`
	OrderItems     []*OrderItem `json:"items"`
}

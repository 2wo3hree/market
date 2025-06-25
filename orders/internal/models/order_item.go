package models

import "time"

type OrderItem struct {
	ID              int64      `json:"id"`
	Order_id        int64      `json:"order_id"`
	Products_id     int64      `json:"products_id"`
	Quantity        int        `json:"quantity"`
	Unit_price      int64      `json:"unit_price"`
	Old_uni_price   int64      `json:"old_uni_price"`
	Total_price     int64      `json:"total_price"`
	Discount_ratio  int64      `json:"discount_ratio"`
	Status          string     `json:"status"`
	Description     string     `json:"description"`
	Idempotency_key string     `json:"Idempotency_key"`
	Create_at       *time.Time `json:"create_at"`
	Create_by       int        `json:"create_by"`
	Update_at       *time.Time `json:"update_at"`
	Update_by       int        `json:"update_by"`
	Delete_at       *time.Time `json:"delete_at"`
	Delete_by       int        `json:"delete_by"`
}

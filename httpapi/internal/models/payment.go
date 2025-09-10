package models

import (
	"database/sql"
	"time"
)

// PaymentMethods список методов платежей
type PaymentMethods []*PaymentMethod

type PaymentMethod struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Type        string        `json:"type"` // card, cash, transfer, etc.
	Description string        `json:"description"`
	IsActive    bool          `json:"is_active"`
	CreatedAt   time.Time     `json:"created_at"`
	CreatedBy   int           `json:"created_by"`
	UpdatedAt   sql.NullTime  `json:"updated_at"`
	UpdatedBy   sql.NullInt64 `json:"updated_by"`
	DeletedAt   sql.NullTime  `json:"deleted_at"`
	DeletedBy   sql.NullInt64 `json:"deleted_by"`
}

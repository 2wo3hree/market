package model

import "time"

// PaymentMethod модель платежного метода
type PaymentMethod struct {
	ID          int64      `db:"id"`
	Name        string     `db:"name"`
	Type        string     `db:"type"`
	Description string     `db:"description"`
	IsActive    bool       `db:"is_active"`
	CreatedAt   time.Time  `db:"created_at"`
	CreatedBy   int64      `db:"created_by"`
	UpdatedAt   *time.Time `db:"updated_at"`
	UpdatedBy   *int64     `db:"updated_by"`
	DeletedAt   *time.Time `db:"deleted_at"`
	DeletedBy   *int64     `db:"deleted_by"`
}

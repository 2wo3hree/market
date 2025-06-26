package dto

import (
	"time"

	"httpapi/internal/models"
)

type PaymentMethods []*PaymentMethod

// PaymentMethod модель ответа метода платежа
type PaymentMethod struct {
	Id          int64      `json:"id"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Description string     `json:"description,omitempty"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   int        `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
	UpdatedBy   int        `json:"updated_by,omitempty"`
}

// NewPaymentMethod конструктор сущности
func NewPaymentMethod(data *models.PaymentMethodOut) *PaymentMethod {
	if data == nil {
		return nil
	}

	item := &PaymentMethod{
		Id:          data.Id,
		Name:        data.Name,
		Type:        data.Type,
		Description: data.Description,
		IsActive:    data.IsActive,
		CreatedAt:   data.CreatedAt,
		CreatedBy:   data.CreatedBy,
	}

	if data.UpdatedAt != nil {
		item.UpdatedAt = data.UpdatedAt
		item.UpdatedBy = data.UpdatedBy
	}

	return item
}

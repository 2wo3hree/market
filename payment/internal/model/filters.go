package model

import (
	"github.com/market/tools/pkg/helpers"
)

// PaymentMethodsFilter фильтр для поиска методов платежей
type PaymentMethodsFilter struct {
	helpers.Pagination
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
	OrderBy     string `json:"order_by"`
}

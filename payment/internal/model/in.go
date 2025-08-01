package model

import (
	"time"

	"github.com/market/tools/pkg/helpers"
)

// PaymentMethodSearchIn запрос на получение списка методов платежей
type PaymentMethodSearchIn struct {
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Description string        `json:"description"`
	IsActive    string        `json:"is_active"`
	OrderBy     string        `json:"order_by"`
	Limit       int64         `json:"limit"`
	Offset      int64         `json:"offset"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *PaymentMethodSearchIn) ToFilter() *PaymentMethodsFilter {
	isActive := false
	if r.IsActive == "true" {
		isActive = true
	}
	return &PaymentMethodsFilter{
		Pagination:  *convert(r.Limit, r.Offset),
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		IsActive:    isActive,
		OrderBy:     r.OrderBy,
	}
}

// PaymentMethodItemIn запрос на поиск метода платежа
type PaymentMethodItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// PaymentMethodCreateIn запрос на создание метода платежа
type PaymentMethodCreateIn struct {
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Description string        `json:"description"`
	CreatedBy   int64         `json:"created_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *PaymentMethodCreateIn) ToModel() *PaymentMethod {
	return &PaymentMethod{
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		CreatedBy:   r.CreatedBy,
	}
}

// PaymentMethodUpdateIn запрос на редактирование метода платежа
type PaymentMethodUpdateIn struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Description string        `json:"description"`
	IsActive    bool          `json:"is_active"`
	UpdatedBy   int64         `json:"updated_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *PaymentMethodUpdateIn) ToModel() *PaymentMethod {
	return &PaymentMethod{
		ID:          r.Id,
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		IsActive:    r.IsActive,
		UpdatedBy:   &r.UpdatedBy,
	}
}

// PaymentMethodDeleteIn запрос на soft удаление метода платежа
type PaymentMethodDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

// PingIn запрос на проверку работоспособности
type PingIn struct {
	Data struct{} `json:"data"`
}

func convert(limit, offset int64) *helpers.Pagination {
	return &helpers.Pagination{
		Limit:  limit,
		Offset: offset,
	}
}

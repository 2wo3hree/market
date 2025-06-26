package model

import "time"

// PaymentMethodSearchOut ответ со списком методов платежей
type PaymentMethodSearchOut struct {
	Data []*PaymentMethodOut `json:"data"`
}

func ConvertPaymentMethodToSearchOut(items *[]*PaymentMethod) *PaymentMethodSearchOut {
	if len(*items) == 0 {
		return &PaymentMethodSearchOut{}
	}
	result := make([]*PaymentMethodOut, 0, len(*items))
	for _, item := range *items {
		result = append(result, ConvertPaymentMethodToOut(item))
	}
	return &PaymentMethodSearchOut{
		Data: result,
	}
}

// PaymentMethodOut ответ с методом платежа
type PaymentMethodOut struct {
	Id          int64      `json:"id"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Description string     `json:"description"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   int64      `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at"`
	UpdatedBy   *int64     `json:"updated_by"`
}

func ConvertPaymentMethodToOut(item *PaymentMethod) *PaymentMethodOut {
	if item == nil {
		return &PaymentMethodOut{}
	}
	out := &PaymentMethodOut{
		Id:          item.ID,
		Name:        item.Name,
		Type:        item.Type,
		Description: item.Description,
		IsActive:    item.IsActive,
		CreatedAt:   item.CreatedAt,
		CreatedBy:   item.CreatedBy,
	}
	if item.UpdatedAt != nil {
		out.UpdatedAt = item.UpdatedAt
		out.UpdatedBy = item.UpdatedBy
	}
	return out
}

// PaymentMethodDeleteOut ответ на удаление метода платежа
type PaymentMethodDeleteOut struct {
	Time *time.Time `json:"time"`
}

// PingOut ответ на проверку работоспособности
type PingOut struct {
	Data bool `json:"data"`
}

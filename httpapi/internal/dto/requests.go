package dto

import (
	"httpapi/internal/models"
)

// CategoryRequest запрос на создание / редактирование категории или подкатегории товара
type CategoryRequest struct {
	Name        string `json:"name"`
	ParentId    int64  `json:"parent_id"`
	Description string `json:"description"`
	IsArchive   string `json:"is_archive"`
}

// ToModel преобразование структуры запроса в модель
func (r *CategoryRequest) ToModel() *models.CategoryCreateIn {
	return &models.CategoryCreateIn{
		Name:        r.Name,
		ParentId:    r.ParentId,
		Description: r.Description,
	}
}

func (r *CategoryRequest) ConvertForUpdate(data *models.CategoryOut, updatedBy int) *models.CategoryUpdateIn {
	item := &models.CategoryUpdateIn{
		Id:          data.Id,
		Name:        data.Name,
		ParentId:    data.ParentId,
		Description: data.Description,
		IsArchive:   data.IsArchive,
		UpdatedBy:   updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}

	if r.ParentId > 0 {
		item.ParentId = r.ParentId
	}

	if r.Description != "" {
		item.Description = r.Description
	}

	if r.IsArchive == "true" {
		item.IsArchive = true
	}
	if r.IsArchive == "false" {
		item.IsArchive = false
	}

	return item
}

// SearchCategoriesRequest запрос на получение списка категорий
type SearchCategoriesRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentId    int64  `json:"parent_id"`
	IsArchive   string `json:"is_archive"`
	OrderBy     string `json:"order_by"`
	Limit       int64  `json:"limit"`
	Offset      int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка категорий
func (r *SearchCategoriesRequest) ToModel() *models.CategorySearchIn {
	return &models.CategorySearchIn{
		Name:        r.Name,
		Description: r.Description,
		ParentId:    r.ParentId,
		IsArchive:   r.IsArchive,
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// PaymentMethodRequest запрос на создание / редактирование метода платежа
type PaymentMethodRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	IsActive    string `json:"is_active"`
	CreatedBy   int    `json:"created_by"`
}

// ToModel преобразование структуры запроса в модель
func (r *PaymentMethodRequest) ToModel() *models.PaymentMethodCreateIn {
	return &models.PaymentMethodCreateIn{
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
	}
}

func (r *PaymentMethodRequest) ConvertForUpdate(data *models.PaymentMethodOut, updatedBy int) *models.PaymentMethodUpdateIn {
	item := &models.PaymentMethodUpdateIn{
		Id:          data.Id,
		Name:        data.Name,
		Type:        data.Type,
		Description: data.Description,
		IsActive:    data.IsActive,
		UpdatedBy:   updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}

	if r.Type != "" {
		item.Type = r.Type
	}

	if r.Description != "" {
		item.Description = r.Description
	}

	if r.IsActive == "true" {
		item.IsActive = true
	}
	if r.IsActive == "false" {
		item.IsActive = false
	}

	return item
}

// SearchPaymentMethodsRequest запрос на получение списка методов платежей
type SearchPaymentMethodsRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	IsActive    string `json:"is_active"`
	OrderBy     string `json:"order_by"`
	Limit       int64  `json:"limit"`
	Offset      int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка методов платежей
func (r *SearchPaymentMethodsRequest) ToModel() *models.PaymentMethodSearchIn {
	return &models.PaymentMethodSearchIn{
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		IsActive:    r.IsActive,
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

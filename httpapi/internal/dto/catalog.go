package dto

import (
	"time"

	"httpapi/internal/models"
)

type Categories []*Category

// Category модель ответа категории и подкатегории товаров
type Category struct {
	Id          int64      `json:"id"`
	Name        string     `json:"name"`
	ParentId    int64      `json:"parent_id,omitempty"`
	Description string     `json:"description,omitempty"`
	IsArchive   bool       `json:"is_archive"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   int        `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
	UpdatedBy   int        `json:"updated_by,omitempty"`
}

// NewCategory конструктор сущности
func NewCategory(data *models.CategoryOut) *Category {
	if data == nil {
		return nil
	}

	item := &Category{
		Id:          data.Id,
		Name:        data.Name,
		ParentId:    data.ParentId,
		Description: data.Description,
		IsArchive:   data.IsArchive,
		CreatedAt:   data.CreatedAt,
		CreatedBy:   data.CreatedBy,
	}

	if data.UpdatedAt != nil {
		item.UpdatedAt = data.UpdatedAt
		item.UpdatedBy = data.UpdatedBy
	}

	return item
}

// Attribute модель ответа атрибута
type Attribute struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

// NewAttribute конструктор сущности
func NewAttribute(data *models.AttributeOut) *Attribute {
	if data == nil {
		return nil
	}
	return &Attribute{
		Id:    data.Id,
		Name:  data.Name,
		Value: data.Value,
	}
}

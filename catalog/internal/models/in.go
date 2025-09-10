package models

import (
	"time"

	"github.com/market/tools/pkg/dbtools"
	"github.com/market/tools/pkg/helpers"
)

// CategorySearchIn запрос на получение списка категорий / подкатегорий товаров
type CategorySearchIn struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	ParentId    int64         `json:"parent_id"`
	IsArchive   string        `json:"is_archive"`
	OrderBy     string        `json:"order_by"`
	Limit       int64         `json:"limit"`
	Offset      int64         `json:"offset"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *CategorySearchIn) ToFilter() *CategoriesFilter {
	isArchive := false
	if r.IsArchive == "true" {
		isArchive = true
	}
	return &CategoriesFilter{
		Pagination:  *convert(r.Limit, r.Offset),
		Name:        r.Name,
		Description: r.Description,
		ParentId:    r.ParentId,
		IsArchive:   isArchive,
		OrderBy:     r.OrderBy,
	}
}

// CategoryItemIn запрос на поиск категории товара
type CategoryItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// CategoryCreateIn запрос на создание категории товара
type CategoryCreateIn struct {
	Name        string        `json:"name"`
	ParentId    int64         `json:"parent_id"`
	Description string        `json:"description"`
	CreatedBy   int           `json:"created_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *CategoryCreateIn) ToModel() *Category {
	return &Category{
		Name:        r.Name,
		ParentId:    r.ParentId,
		Description: r.Description,
		CreatedBy:   r.CreatedBy,
	}
}

// CategoryUpdateIn запрос на редактирование категории товара
type CategoryUpdateIn struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	ParentId    int64         `json:"parent_id"`
	Description string        `json:"description"`
	IsArchive   bool          `json:"is_archive"`
	UpdatedBy   int           `json:"updated_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *CategoryUpdateIn) ToModel() *Category {
	return &Category{
		Id:          r.Id,
		Name:        r.Name,
		ParentId:    r.ParentId,
		Description: r.Description,
		IsArchive:   r.IsArchive,
		UpdatedBy:   dbtools.ToSqlNullInt64(int64(r.UpdatedBy)),
	}
}

// CategoryDeleteIn запрос на soft удаление категории товара
type CategoryDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

// =============================================

type PingIn struct {
	Data struct{} `json:"data"`
}

// =============================================

// AttributeSearchIn запрос на получение списка атрибутов
type AttributeSearchIn struct {
	Name    string        `json:"name"`
	Value   string        `json:"value"`
	OrderBy string        `json:"order_by"`
	Limit   int64         `json:"limit"`
	Offset  int64         `json:"offset"`
	Timeout time.Duration `json:"timeout"`
}

func (r *AttributeSearchIn) ToFilter() *AttributeFilter {
	return &AttributeFilter{
		Pagination: *convert(r.Limit, r.Offset),
		Name:       r.Name,
		Value:      r.Value,
		OrderBy:    r.OrderBy,
	}
}

// AttributeItemIn запрос на получение одного атрибута
type AttributeItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// AttributeCreateIn запрос на создание атрибута
type AttributeCreateIn struct {
	Name    string        `json:"name"`
	Value   string        `json:"value"`
	Timeout time.Duration `json:"timeout"`
}

func (r *AttributeCreateIn) ToModel() *Attribute {
	return &Attribute{
		Name:  r.Name,
		Value: r.Value,
	}
}

// AttributeUpdateIn запрос на обновление атрибута
type AttributeUpdateIn struct {
	Id      int64         `json:"id"`
	Name    string        `json:"name"`
	Value   string        `json:"value"`
	Timeout time.Duration `json:"timeout"`
}

func (r *AttributeUpdateIn) ToModel() *Attribute {
	return &Attribute{
		Id:    r.Id,
		Name:  r.Name,
		Value: r.Value,
	}
}

// AttributeDeleteIn запрос на удаление атрибута
type AttributeDeleteIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// AttributeDeleteOut ответ на удаление атрибута
type AttributeDeleteOut struct {
	Deleted bool `json:"deleted"`
}

func convert(limit, offset int64) *helpers.Pagination {
	return &helpers.Pagination{
		Limit:  limit,
		Offset: offset,
	}
}

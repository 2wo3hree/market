package models

import (
	"database/sql"
	"time"
)

// Categories список категорий и подкатегорий товаров
type Categories []*Category

type Category struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	ParentId    int64         `json:"parent_id"`
	Description string        `json:"description"`
	IsArchive   bool          `json:"is_archive"`
	CreatedAt   time.Time     `json:"created_at"`
	CreatedBy   int           `json:"created_by"`
	UpdatedAt   sql.NullTime  `json:"updated_at"`
	UpdatedBy   sql.NullInt64 `json:"updated_by"`
	DeletedAt   sql.NullTime  `json:"deleted_at"`
	DeletedBy   sql.NullInt64 `json:"deleted_by"`
}

type Attributes []*Attribute

// Attribute бизнес-сущность атрибута
type Attribute struct {
	Id        int64         `json:"id"`
	Name      string        `json:"name"`
	Value     string        `json:"value"`
	CreatedAt time.Time     `json:"created_at"`
	CreatedBy int           `json:"created_by"`
	UpdatedAt sql.NullTime  `json:"updated_at"`
	UpdatedBy sql.NullInt64 `json:"updated_by"`
}

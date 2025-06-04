package models

import (
	"github.com/market/tools/pkg/helpers"
)

// CategoriesFilter фильтр для поиска категорий и подкатегорий товаров
type CategoriesFilter struct {
	helpers.Pagination
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentId    int64  `json:"parent_id"`
	IsArchive   bool   `json:"is_archive"`
	OrderBy     string `json:"order_by"`
}

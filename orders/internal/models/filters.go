package models

import (
	"time"

	"github.com/market/tools/pkg/helpers"
)

// CategoriesFilter фильтр для поиска категорий и подкатегорий товаров
type OrderFilter struct {
	helpers.Pagination
	CreatedFrom      *time.Time `json:"create_from"`
	CreatedTo        *time.Time `json:"create_to"`
	Total_amountFrom int64      `json:"total_from"`
	Total_amountTo   int64      `json:"total_to"`
	Description      string     `json:"description"`
	OrderBy          string     `json:"order_by"`
	Status           string     `json:"status"`
}

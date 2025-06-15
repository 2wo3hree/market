package dto

import "github.com/market/tools/pkg/httptools"

// ниже структуры для описания swagger документации

// CategoriesResponse структура ответа со списком
type CategoriesResponse struct {
	Data    []*Category       `json:"data"`
	Details httptools.Details `json:"details"`
}

// CategoryResponse структура ответа
type CategoryResponse struct {
	Item    Category          `json:"item"`
	Details httptools.Details `json:"details"`
}

// SuppliersResponse структура ответа со списком
type SuppliersResponse struct {
	Data    []*Supplier       `json:"data"`
	Details httptools.Details `json:"details"`
}

// SupplierResponse структура ответа
type SupplierResponse struct {
	Item    Supplier          `json:"item"`
	Details httptools.Details `json:"details"`
}

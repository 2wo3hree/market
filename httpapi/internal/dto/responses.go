package dto

import (
	"github.com/market/tools/pkg/httptools"
)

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

// WarehousesResponse структура ответа со складом
type WarehousesResponse struct {
	Data    []*Warehouse      `json:"data"`
	Details httptools.Details `json:"details"`
}

// WarehouseResponse структура ответа
type WarehouseResponse struct {
	Item    Warehouse         `json:"item"`
	Details httptools.Details `json:"details"`
}

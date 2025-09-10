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

// UsersResponse структура ответа списком
type UsersResponse struct {
	Data    []*User
	Details httptools.Details
}

// UserResponse структура ответа
type UserResponse struct {
	Item    User              `json:"item"`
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

// Attributes ответ со списком атрибутов
type Attributes struct {
	Data []*Attribute `json:"data"`
}

// AttributeResponse ответ с атрибутом
type AttributeResponse struct {
	Data *Attribute `json:"data"`
}

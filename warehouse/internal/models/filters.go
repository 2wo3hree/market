package models

import (
	"github.com/market/tools/pkg/helpers"
)

// WarehousesFilter фильтр для поиска складов
type WarehousesFilter struct {
	helpers.Pagination
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone1  int    `json:"phone1"`
	Phone2  int    `json:"phone2"`
	Lat     string `json:"lat"`
	Lon     string `json:"lon"`
	Status  string `json:"status"`
	OrderBy string `json:"order_by"`
}

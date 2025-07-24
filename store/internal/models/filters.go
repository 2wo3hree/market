package models

import (
	"github.com/market/tools/pkg/helpers"
)

// StoresFilter фильтр для поиска магазина
type StoresFilter struct {
	helpers.Pagination
	Name    string `json:"name"`
	Address string `json:"address"`
	Status  string `json:"status"`
	OrderBy string `json:"order_by"`
	Phone1  int64  `json:"phone1"`
	Phone2  int64  `json:"phone2"`
	Lat     string `json:"lat"`
	Lng     string `json:"lng"`
}

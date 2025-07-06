package models

import (
	"github.com/market/tools/pkg/helpers"
)

// StoresFilter фильтр для поиска магазина
type StoresFilter struct {
	helpers.Pagination
	Name    string  `json:"name"`
	Address string  `json:"address"`
	Status  string  `json:"status"`
	OrderBy string  `json:"order_by"`
	Phone1  *int64  `json:"phone1,omitempty"`
	Phone2  *int64  `json:"phone2,omitempty"`
	Lat     *string `json:"lat,omitempty"`
	Lng     *string `json:"lng,omitempty"`
}

package models

import (
	"github.com/market/tools/pkg/helpers"
)

// Suppliers filter for choosing suppliers via location (lat, lon)
type SuppliersFilter struct {
	helpers.Pagination
	Name        string `json:"name"`
	Description string `json:"description"`
	Address     string `json:"address"`
	Status      int    `json:"status"`
	PhoneOne 	int	   `json:"phone1"`
	PhoneTwo 	int	   `json:"phone2"`
	Lat 		string `json:"lat"`
	Lon 		string `json:"lon"`
	OrderBy     string `json:"order_by"`
}

// TODO: Check this SuppliersFilter for YAGNI (do we need it?)
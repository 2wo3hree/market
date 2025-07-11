package models

import (
	"github.com/market/tools/pkg/helpers"
)

// Suppliers filter for choosing suppliers via geolocation (lat, lon), radius in meters
type SuppliersFilter struct {
    helpers.Pagination
    Name        string         `json:"name"`
    Address     string         `json:"address"`
    Status      SupplierStatus `json:"status"`
    NearLat     string         `json:"near_lat"`
    NearLon     string         `json:"near_lon"`
    Radius      int            `json:"radius"`
}

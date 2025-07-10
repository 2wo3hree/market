package supplier

import (
	"time"

	"github.com/market/tools/pkg/httptools"
)

// SupplierResponse структура ответа со списком
type SuppliersResponse struct {
	Data    []*Supplier       `json:"data"`
	Details httptools.Details `json:"details"`
}

// SupplierResponse структура ответа
type SupplierResponse struct {
    Id          int64          `json:"id"`
    Name        string         `json:"name"`
    Address     string         `json:"address"`
    Phone1      string         `json:"phone1"`
    Phone2      string         `json:"phone2,omitempty"`
    Lat         string         `json:"lat"`
    Lon         string         `json:"lon"`
    Status      SupplierStatus `json:"status"`
    Description string         `json:"description,omitempty"`
    CreatedAt   time.Time      `json:"created_at"`
    CreatedBy   int64          `json:"created_by"`
    UpdatedAt   *time.Time     `json:"updated_at,omitempty"`
}

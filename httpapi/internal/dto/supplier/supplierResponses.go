package supplier

import "github.com/market/tools/pkg/httptools"


// SupplierResponse структура ответа со списком
type SuppliersResponse struct {
	Data    []*Supplier       `json:"data"`
	Details httptools.Details `json:"details"`
}

// SupplierResponse структура ответа
type SupplierResponse struct {
	Item    Supplier          `json:"item"`
	Details httptools.Details `json:"details"`
}

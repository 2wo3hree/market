package order

import (
	"github.com/market/tools/pkg/httptools"
)

type OrderResponse struct {
	Data    *Order
	Deatils *httptools.Details
}
type OrdersResponse struct {
	Data    []*Order
	Details *httptools.Details
}

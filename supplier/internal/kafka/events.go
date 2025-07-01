// package kafka

// type EventType string

// const (
//     OrderCreated      EventType = "OrderCreated"
//     OrderStatusChanged EventType = "OrderStatusChanged"
// )

// type Event struct {
//     Type       EventType `json:"type"`
//     OrderID    string    `json:"order_id"`
//     SupplierID int64     `json:"supplier_id"`
//     Items      []Item    `json:"items"`
// }

// type Item struct {
//     ProductID int64 `json:"product_id"`
//     Quantity  int   `json:"quantity"`
//     Price     int64 `json:"price"`
// }

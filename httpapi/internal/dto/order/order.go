package order

import (
	"time"

	pb "github.com/market/tools/order/grpc/gen"
)

type Order struct {
	ID             int64        `json:"id"`
	Request_number string       `json:"request_number"`
	Parent_id      int64        `json:"parent_id"` // в случае отмены заявки
	Store_id       int64        `json:"store_id"`
	Warehouse_id   int64        `json:"warehouse_id"`
	Suppliers_id   int64        `json:"suppliers_id"`
	Product_id     int64        `json:"product_id"`   //ид конкретного товара
	Quantity       int          `json:"quantity"`     //количество 1 товара
	Total_amount   int64        `json:"total_amount"` //
	Status         string       `json:"status"`
	Description    string       `json:"description"`
	Created_at     *time.Time   `json:"created_at"`
	Created_by     int          `json:"created_by"`
	Updated_at     *time.Time   `json:"updated_at"`
	Updated_by     int          `json:"updated_by"`
	OrderItem      []*OrderItem `json:"orderItem"`
}
type OrderItem struct {
	ID              int64      `json:"id"`
	Order_id        int64      `json:"order_id"`
	Products_id     int64      `json:"products_id"`
	Quantity        int        `json:"quantity"`
	Unit_price      int64      `json:"unit_price"`
	Old_uni_price   int64      `json:"old_uni_price"`
	Total_price     int64      `json:"total_price"`
	Discount_ratio  int64      `json:"discount_ratio"`
	Status          string     `json:"status"`
	Description     string     `json:"description"`
	Idempotency_key string     `json:"Idempotency_key"`
	Create_at       *time.Time `json:"create_at"`
	Create_by       int        `json:"create_by"`
	Update_at       *time.Time `json:"update_at"`
	Update_by       int        `json:"update_by"`
	Delete_at       *time.Time `json:"delete_at"`
	Delete_by       int        `json:"delete_by"`
}

func NewOrder(in *pb.OrderResponse) *Order {
	if in == nil {
		return nil
	}
	orderItems := make([]*OrderItem, 0)
	for _, item := range in.OrderItem {
		var createAt *time.Time
		var updateAt *time.Time
		parsCreateAt, err := time.Parse("2006-01-02 15:04:05", in.CreatedAt)
		if err != nil {
			createAt = &parsCreateAt
		}
		parsUpdateAt, err := time.Parse("2006-01-02 15:04:05", in.UpdatedAt)
		if err != nil {
			updateAt = &parsUpdateAt
		}
		orderItems = append(orderItems, &OrderItem{
			ID:              item.Id,
			Order_id:        item.OrderId,
			Products_id:     item.ProductsId,
			Quantity:        int(item.Quantity),
			Unit_price:      item.UnitPrice,
			Old_uni_price:   item.OldUniPrice,
			Total_price:     item.TotalPrice,
			Discount_ratio:  item.DiscountRatio,
			Status:          item.Status,
			Description:     item.Description,
			Idempotency_key: item.IdempotencyKey,
			Create_at:       createAt,
			Create_by:       int(item.CreateBy),
			Update_at:       updateAt,
			Update_by:       int(item.UpdateBy),
		})
	}
	item := &Order{
		ID:             in.Id,
		Request_number: in.RequestNumber,
		Parent_id:      in.ParentId,
		Store_id:       in.StoreId,
		Warehouse_id:   in.WarehouseId,
		Suppliers_id:   in.SuppliersId,
		Quantity:       int(in.Quantity),
		Total_amount:   in.TotalAmount,
		Status:         in.Status,
		Description:    in.Description,
		Created_by:     int(in.CreatedBy),
		Updated_by:     int(in.UpdatedBy),
		OrderItem:      orderItems,
	}

	createAt, err := time.Parse("2006-01-02 15:04:05", in.CreatedAt)
	if err != nil {
		return item
	}
	item.Created_at = &createAt
	updateAt, err := time.Parse("2006-01-02 15:04:05", in.UpdatedAt)
	if err != nil {
		return item
	}
	item.Updated_at = &updateAt
	return item
}

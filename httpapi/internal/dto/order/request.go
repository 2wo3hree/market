package order

import (
	"time"

	pb "github.com/market/tools/order/grpc/gen"
)

type OrderCrtUpdRequest struct {
	Request_number string `json:"id"`
	ParentID       int    `json:"parent_id"`
	Status         string `json:"status"`
	WarehouseId    int    `json:"warehouse_id"`
	SuppliersId    int    `json:"suppliers_id"`
	Description    string `json:"description"`
	UpdatedBy      int    `json:"updateBy"`
	Quantity       int    `json:"quantity"`
	TotalAmount    int    `json:"total_amount"`
	CreateBy       int    `json:"createBy"`
	Store_id       int    `json:"store_id"`
}

func CrtReq(in *OrderCrtUpdRequest) *pb.OrderCreateRequest {
	return &pb.OrderCreateRequest{
		ParentId:    int64(in.ParentID),
		Status:      in.Status,
		WarehouseId: int64(in.WarehouseId),
		SuppliersId: int64(in.SuppliersId),
		Description: in.Description,
		Quantity:    int32(in.Quantity),
		TotalAmount: int64(in.TotalAmount),
		CreatedBy:   int32(in.CreateBy),
		StoreId:     int64(in.Store_id),
	}
}
func UpdateReq(in *OrderCrtUpdRequest) *pb.OrderUpdateRequest {
	return &pb.OrderUpdateRequest{
		ReqNumber:   in.Request_number,
		ParentId:    int64(in.ParentID),
		Status:      in.Status,
		WarehouseId: int64(in.WarehouseId),
		SuppliersId: int64(in.SuppliersId),
		Description: in.Description,
		UpdatedBy:   int32(in.UpdatedBy),
		Quantity:    int32(in.Quantity),
		TotalAmount: int64(in.TotalAmount),
		StoreID:     int64(in.Store_id),
	}
}

type OrderSearchRequest struct {
	CreatedFrom      *time.Time `json:"createFrom"`
	CreatedTo        *time.Time `json:"createTo"`
	Total_amountFrom int64      `json:"totalFrom"`
	Total_amountTo   int64      `json:"totalTo"`
	Description      string     `json:"description"`
	OrderBy          string     `json:"order_by"`
	Limit            int64      `json:"limit"`
	Offset           int64      `json:"offset"`
	Status           string     `json:"status"`
}

func NewOrderSearch(in *OrderSearchRequest) *pb.OrderSearchRequest {
	if in == nil {
		return nil
	}
	var createdFromStr, createdToStr string
	if in.CreatedFrom != nil {
		createdFromStr = in.CreatedFrom.Format("2006-01-02 15:04:05")
	}
	if in.CreatedTo != nil {
		createdToStr = in.CreatedTo.Format("2006-01-02 15:04:05")
	}
	return &pb.OrderSearchRequest{
		CreateFrom:  createdFromStr,
		CreateTo:    createdToStr,
		TotalFrom:   in.Total_amountFrom,
		TotalTo:     in.Total_amountTo,
		Description: in.Description,
		OrderBy:     in.OrderBy,
		Limit:       in.Limit,
		Status:      in.Status,
	}
}

package services

import (
	"encoding/json"
	"orders/internal/models"
	"time"

	pb "github.com/market/tools/order/grpc/gen"
	"github.com/market/tools/pkg/helpers"
)

func filtersConevrt(in *pb.OrderSearchRequest) (*models.OrderFilter, error) {
	var createFromTime time.Time
	var createToTime time.Time
	var err error
	if in.CreateFrom != "" {
		createFromTime, err = time.Parse("2006-01-02 15:04:05", in.CreateFrom)
		if err != nil {
			return nil, err
		}
	}
	if in.CreateTo != "" {

		createToTime, err = time.Parse("2006-01-02 15:04:05", in.CreateTo)
		if err != nil {
			return nil, err
		}
	}

	return &models.OrderFilter{
		Pagination: helpers.Pagination{
			Limit:  in.Limit,
			Offset: in.Offset,
		},

		CreatedFrom:      &createFromTime,
		CreatedTo:        &createToTime,
		Total_amountFrom: in.TotalFrom,
		Total_amountTo:   in.TotalTo,
		Description:      in.Description,
		OrderBy:          in.OrderBy,
		Status:           in.Status,
	}, nil
}
func createConv(in *pb.OrderCreateRequest) *models.Order {
	return &models.Order{
		Parent_id:    in.ParentId,
		Status:       in.Status,
		Warehouse_id: in.WarehouseId,
		Suppliers_id: in.SuppliersId,
		Description:  in.Description,
		Created_by:   int(in.CreatedBy),
		Quantity:     int(in.Quantity),
		Total_amount: in.TotalAmount,
		Store_id:     in.StoreId,
	}
}
func orderUpdateReq(in *pb.OrderUpdateRequest) *models.Order {
	return &models.Order{
		Request_number: in.ReqNumber,
		Parent_id:      in.ParentId,
		Status:         in.Status,
		Warehouse_id:   in.WarehouseId,
		Suppliers_id:   in.SuppliersId,
		Description:    in.Description,
		Updated_by:     int(in.UpdatedBy),
		Quantity:       int(in.Quantity),
		Total_amount:   in.TotalAmount,
		Store_id:       in.StoreID,
	}
}

// =====================================================================================
func orderResponseConv(in *models.Order) *pb.OrderResponse {
	if in == nil {
		return nil
	}

	orderItemResp := make([]*pb.OrderItemResponse, 0)
	if in.OrderItems != nil && len(in.OrderItems) > 0 {
		for _, item := range in.OrderItems {
			var crtAt string
			var updAt string
			if item.Create_at != nil && !item.Create_at.IsZero() {
				crtAt = item.Create_at.Format("2006-01-02 15:04:05")
			}
			if item.Update_at != nil && !item.Update_at.IsZero() {
				updAt = item.Update_at.Format("2006-01-02 15:04:05")
			}
			orderItemResp = append(orderItemResp,
				&pb.OrderItemResponse{
					Id:             item.ID,
					OrderId:        item.Order_id,
					ProductsId:     item.Products_id,
					Quantity:       int64(item.Quantity),
					UnitPrice:      item.Unit_price,
					OldUniPrice:    item.Old_uni_price,
					TotalPrice:     item.Total_price,
					DiscountRatio:  item.Discount_ratio,
					Status:         item.Status,
					Description:    item.Description,
					IdempotencyKey: item.Idempotency_key,
					CreateAt:       crtAt,
					CreateBy:       int64(item.Create_by),
					UpdateAt:       updAt,
					UpdateBy:       int64(item.Update_by),
				})
		}
	}
	var crtTime string
	var updTime string
	if in.Created_at != nil && !in.Created_at.IsZero() {
		crtTime = in.Created_at.Format("2006-01-02 15:04:05")
	}
	if in.Updated_at != nil && !in.Updated_at.IsZero() {
		updTime = in.Updated_at.Format("2006-01-02 15:04:05")
	}

	return &pb.OrderResponse{
		Id:            in.ID,
		RequestNumber: in.Request_number,
		ParentId:      in.Parent_id,
		StoreId:       in.Store_id,
		WarehouseId:   in.Warehouse_id,
		SuppliersId:   in.Suppliers_id,
		UpdatedAt:     updTime,
		UpdatedBy:     int32(in.Updated_by),
		CreatedAt:     crtTime,
		CreatedBy:     int32(in.Created_by),
		Quantity:      int32(in.Quantity),
		TotalAmount:   in.Total_amount,
		Description:   in.Description,
		OrderItem:     orderItemResp,
	}
}
func orderSearchRespConv(in *[]*models.Order) *pb.OrderSearchResponse {
	if in == nil {
		return nil
	}
	response := make([]*pb.OrderResponse, 0, len(*in))
	for _, resp := range *in {
		orderResp := orderResponseConv(resp)
		response = append(response, orderResp)
	}
	return &pb.OrderSearchResponse{
		Data: response,
	}
}

func deleteResp(in int) *pb.OrderDeleteResponse {
	return &pb.OrderDeleteResponse{
		ItemID: int32(in),
	}
}
func structConverter(from any, to any) error {
	b, err := json.Marshal(from)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, to)
}

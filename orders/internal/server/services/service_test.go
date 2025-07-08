package services

import (
	"context"
	"fmt"
	"math/rand"
	"orders/internal/models"
	"orders/internal/server/services/mocks"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	pb "github.com/market/tools/order/grpc/gen"
	"github.com/market/tools/pkg/helpers"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

var logger = zap.NewNop()

func randTime(start, end time.Time) *time.Time {
	diff := end.Sub(start)
	t := start.Add(time.Duration(rand.Int63n(int64(diff))))
	return &t
}
func newMock(t *testing.T) (*mocks.MockOrderRepository, *gomock.Controller) {
	ctrl := gomock.NewController(t)
	return mocks.NewMockOrderRepository(ctrl), ctrl
}
func generated() []*models.Order {
	items := make([]*models.Order, 100)
	for i := 0; i < 100; i++ {
		items[i] = &models.Order{
			ID:             int64(rand.Intn(200)),
			Request_number: uuid.New().String(),
			Parent_id:      int64(rand.Intn(200)),
			Store_id:       int64(rand.Intn(200)),
			Warehouse_id:   int64(rand.Intn(200)),
			Suppliers_id:   int64(rand.Intn(200)),
			Product_id:     int64(rand.Intn(200)),
			Quantity:       rand.Intn(10),
			Total_amount:   int64(rand.Intn(400)),
			Status:         "pending",
			Description:    "Заказ на поставку 3 единиц товара",
			Created_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
			Created_by: 1,
			Updated_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
			Updated_by: 1,
		}
	}
	return items
}

func oneItem() *models.Order {
	return &models.Order{
		ID:             int64(rand.Intn(200)),
		Request_number: uuid.New().String(),
		Parent_id:      int64(rand.Intn(200)),
		Store_id:       int64(rand.Intn(200)),
		Warehouse_id:   int64(rand.Intn(200)),
		Suppliers_id:   int64(rand.Intn(200)),
		Product_id:     int64(rand.Intn(200)),
		Quantity:       rand.Intn(10),
		Total_amount:   int64(rand.Intn(400)),
		Status:         "pending",
		Description:    "Заказ на поставку 3 единиц товара",
		Created_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
		Created_by: 1,
		Updated_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
		Updated_by: 1,
	}
}

const invalidArgErr = "rpc error: code = InvalidArgument desc = invalid request argument"
const ctxErr = "rpc error: code = DeadlineExceeded desc = context deadline exceeded"

func applyFilters(items []*models.Order, filters *models.OrderFilter) []*models.Order {
	result := make([]*models.Order, 0)

	for _, item := range items {
		if filters.CreatedFrom != nil && item.Created_at != nil && item.Created_at.Before(*filters.CreatedFrom) {
			continue
		}
		if filters.CreatedTo != nil && item.Created_at != nil && item.Created_at.After(*filters.CreatedTo) {
			continue
		}
		if item.Total_amount < filters.Total_amountFrom {
			continue
		}
		if item.Total_amount > filters.Total_amountTo {
			continue
		}
		if filters.Description != "" && !strings.Contains(item.Description, filters.Description) {
			continue
		}
		if filters.Status != "" && item.Status != filters.Status {
			continue
		}
		result = append(result, item)

	}
	return result
}
func timeFormat(t *time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}
func TestSearchOrder(t *testing.T) {
	now := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
	logger := zap.NewNop()
	late := time.Date(2025, time.February, 1, 0, 0, 0, 0, time.UTC)
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	filters := &models.OrderFilter{
		Pagination: helpers.Pagination{
			Limit:  100,
			Offset: 100,
		},
		CreatedFrom:      &now,
		CreatedTo:        &late,
		Total_amountFrom: 100,
		Total_amountTo:   200,
		Description:      "oneTwo",
		OrderBy:          "id",
		Status:           "ok",
	}
	items := generated()
	withFilters := applyFilters(items, filters)
	repo.EXPECT().Search(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, got *models.OrderFilter) ([]*models.Order, error) {
			require.Equal(t, got.CreatedFrom, filters.CreatedFrom)
			require.Equal(t, got.CreatedTo, filters.CreatedTo)
			require.Equal(t, got.Description, filters.Description)
			require.Equal(t, got.Status, filters.Status)
			require.Equal(t, got.OrderBy, filters.OrderBy)
			require.Equal(t, got.Limit, filters.Limit)
			require.Equal(t, got.Offset, filters.Offset)
			return withFilters, nil
		},
	)
	service := NewOrderService(repo, logger)

	resp, err := service.SearchGrpc(context.Background(), &pb.OrderSearchRequest{
		CreateFrom:  timeFormat(filters.CreatedFrom),
		CreateTo:    timeFormat(filters.CreatedTo),
		Description: filters.Description,
		Status:      filters.Status,
		OrderBy:     filters.OrderBy,
		Limit:       filters.Limit,
		Offset:      filters.Offset,
	})

	expected := orderSearchRespConv(&withFilters)
	t.Run("valid request", func(t *testing.T) {
		require.NotNil(t, resp)
		require.Equal(t, expected, resp)
		require.Nil(t, err)
	})

	resp, err = service.SearchGrpc(context.Background(), &pb.OrderSearchRequest{
		CreateFrom: "2006-02-01",
	})
	t.Run("invalid createFrom", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})

	resp, err = service.SearchGrpc(context.Background(), &pb.OrderSearchRequest{
		CreateTo: "2006-02-01",
	})
	t.Run("invalid createTo", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})

	resp, err = service.SearchGrpc(context.Background(), nil)
	t.Run("nil arguments", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})

}
func TestItemOrder(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	item := oneItem()
	item.ID = 1
	repo.EXPECT().Item(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, id string) (*models.Order, error) {
			require.Equal(t, id, "notNil")
			return item, nil
		},
	)
	srv := NewOrderService(repo, logger)
	resp, err := srv.ItemGrpc(context.Background(), &pb.OrderSearchItem{
		ReqNumber: "notNil",
	})
	exp := orderResponseConv(item)
	t.Run("valid", func(t *testing.T) {
		require.Equal(t, exp, resp)
		require.Nil(t, err)
	})
	resp, err = srv.ItemGrpc(context.Background(), nil)
	t.Run("nil pointer", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})
	repo.EXPECT().Item(gomock.Any(), "-1").Return(nil, fmt.Errorf("item not found"))
	resp, err = srv.ItemGrpc(context.Background(), &pb.OrderSearchItem{ReqNumber: "-1"})
	t.Run("invalid args", func(t *testing.T) {
		require.EqualError(t, err, "rpc error: code = NotFound desc = item not found")
		require.Nil(t, resp)
	})
}
func TestUpdateOrder(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	item := oneItem()
	item.Created_at = nil
	item.Updated_at = nil
	item.Created_by = 0
	item.ID = 0

	repo.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, got *models.Order, _ string) (*models.Order, error) {

		require.Equal(t, item.Request_number, got.Request_number)
		require.Equal(t, item.Parent_id, got.Parent_id)
		require.Equal(t, item.Store_id, got.Store_id)
		require.Equal(t, item.Warehouse_id, got.Warehouse_id)
		require.Equal(t, item.Suppliers_id, got.Suppliers_id)
		require.Equal(t, item.Quantity, got.Quantity)
		require.Equal(t, item.Total_amount, got.Total_amount)
		require.Equal(t, item.Status, got.Status)
		require.Equal(t, item.Description, got.Description)
		require.Equal(t, item.Updated_by, got.Updated_by)

		return item, nil
	})
	srv := NewOrderService(repo, logger)
	req := &pb.OrderUpdateRequest{
		ReqNumber:   item.Request_number,
		ParentId:    item.Parent_id,
		StoreID:     item.Store_id,
		WarehouseId: item.Warehouse_id,
		SuppliersId: item.Suppliers_id,
		Quantity:    int32(item.Quantity),
		TotalAmount: item.Total_amount,
		Status:      item.Status,
		Description: item.Description,
		UpdatedBy:   int32(item.Updated_by),
	}
	resp, err := srv.UpdateGrpc(context.Background(), req)
	exp := orderResponseConv(item)
	t.Run("valid req", func(t *testing.T) {
		require.Equal(t, exp, resp)
		require.Nil(t, err)

	})
	resp, err = srv.UpdateGrpc(context.Background(), nil)
	t.Run("nil pointer", func(t *testing.T) {
		require.Nil(t, resp)
		require.EqualError(t, err, invalidArgErr)
	})
	resp, err = srv.UpdateGrpc(context.Background(), &pb.OrderUpdateRequest{
		ReqNumber: "",
	})
	t.Run("invalid reqNumber", func(t *testing.T) {
		require.Nil(t, resp)
		require.EqualError(t, err, invalidArgErr)

	})
}
func TestCreateOrder(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	item := oneItem()
	repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, got *models.Order) (*models.Order, error) {
			require.Equal(t, item.Parent_id, got.Parent_id)
			require.Equal(t, item.Store_id, got.Store_id)
			require.Equal(t, item.Warehouse_id, got.Warehouse_id)
			require.Equal(t, item.Suppliers_id, got.Suppliers_id)
			require.Equal(t, item.Quantity, got.Quantity)
			require.Equal(t, item.Total_amount, got.Total_amount)
			require.Equal(t, item.Status, got.Status)
			require.Equal(t, item.Description, got.Description)
			require.Equal(t, item.Created_by, got.Created_by)
			return item, nil
		},
	)
	srv := NewOrderService(repo, logger)
	req := &pb.OrderCreateRequest{
		ParentId:    item.Parent_id,
		StoreId:     item.Store_id,
		WarehouseId: item.Warehouse_id,
		SuppliersId: item.Suppliers_id,
		Quantity:    int32(item.Quantity),
		TotalAmount: item.Total_amount,
		Status:      item.Status,
		Description: item.Description,
		CreatedBy:   int32(item.Created_by),
	}

	resp, err := srv.CreateGrpc(context.Background(), req)
	exp := orderResponseConv(item)
	t.Run("valid req", func(t *testing.T) {
		require.Nil(t, err)
		require.Equal(t, resp, exp)
	})
	require.Nil(t, err)
	resp, err = srv.CreateGrpc(context.Background(), nil)
	t.Run("nil pointer teset create grpc", func(t *testing.T) {
		require.Nil(t, resp)
		require.EqualError(t, err, invalidArgErr)
	})

}
func TestDeleteOrder(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	item := oneItem()
	repo.EXPECT().Delete(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, request_number string, userID int) (int, error) {
			require.Equal(t, item.Request_number, request_number)
			require.Equal(t, item.Created_by, userID)
			return 1, nil
		},
	)
	srv := NewOrderService(repo, logger)
	resp, err := srv.DeleteGrpc(context.Background(), &pb.OrderDeleteRequest{
		UserID:    int32(item.Created_by),
		ReqNumber: item.Request_number,
	})
	t.Run("valid req deleteGrpc", func(t *testing.T) {
		require.Equal(t, int32(1), resp.ItemID)
		require.Nil(t, err)
	})
	resp, err = srv.DeleteGrpc(context.Background(), nil)
	t.Run("nil pointer", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})

	_, err = srv.DeleteGrpc(context.Background(), &pb.OrderDeleteRequest{
		UserID:    0,
		ReqNumber: item.Request_number,
	})
	t.Run("invalid Request", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
	})
	_, err = srv.DeleteGrpc(context.Background(), &pb.OrderDeleteRequest{
		UserID:    100,
		ReqNumber: "",
	})
	t.Run("invalid Request", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
	})
}

func generatedItems() []*models.OrderItem {
	items := make([]*models.OrderItem, 100)
	for i := 0; i < 100; i++ {
		items[i] = &models.OrderItem{
			ID:              rand.Int63n(1000),
			Order_id:        rand.Int63n(100),
			Products_id:     rand.Int63n(100),
			Quantity:        rand.Intn(50) + 1,
			Unit_price:      rand.Int63n(10000),
			Old_uni_price:   rand.Int63n(10000),
			Total_price:     rand.Int63n(20000),
			Discount_ratio:  rand.Int63n(100),
			Status:          "ok",
			Description:     "ok",
			Idempotency_key: uuid.New().String(),
			Create_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
			Create_by: rand.Intn(100),
			Update_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
			Update_by: rand.Intn(100),
			Delete_at: nil, // можно менять вручную
			Delete_by: 0,
		}
	}
	return items
}
func generateOrderItem() *models.OrderItem {
	return &models.OrderItem{
		ID:              rand.Int63n(1000),
		Order_id:        rand.Int63n(100),
		Products_id:     rand.Int63n(100),
		Quantity:        rand.Intn(50) + 1,
		Unit_price:      rand.Int63n(10000),
		Old_uni_price:   rand.Int63n(10000),
		Total_price:     rand.Int63n(20000),
		Discount_ratio:  rand.Int63n(100),
		Status:          "ok",
		Description:     "ok",
		Idempotency_key: uuid.New().String(),
		Create_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
		Create_by: rand.Intn(100),
		Update_at: randTime(time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)),
		Update_by: rand.Intn(100),
		Delete_at: nil, // можно менять вручную
		Delete_by: 0,
	}
}

func TestCreateOrderItem(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	items := generatedItems()
	repo.EXPECT().CreateOrderItems(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, req []*models.OrderItem, _ string) ([]*models.OrderItem, error) {
			for it := range items {
				require.Equal(t, items[it].Description, req[it].Description)
				require.Equal(t, items[it].Status, req[it].Status)
				require.Equal(t, items[it].Order_id, req[it].Order_id)
				require.Equal(t, items[it].Products_id, req[it].Products_id)
				require.Equal(t, items[it].Discount_ratio, req[it].Discount_ratio)
				require.Equal(t, items[it].Create_at, req[it].Create_at)
			}

			return items, nil
		},
	)
	srv := NewOrderService(repo, logger)
	req := &pb.OrderItemCreateRequest{}
	structConverter(items, &req.CreateReq)
	resp, err := srv.CreateOrderItemGrpc(context.Background(), req)
	exp := &pb.OrderItemResponse{}
	structConverter(&items[0], &exp)
	t.Run("valid req", func(t *testing.T) {
		require.Nil(t, err)
		require.Equal(t, exp, resp)
	})
	resp, err = srv.CreateOrderItemGrpc(context.Background(), nil)
	t.Run("nil pointer", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})

	resp, err = srv.CreateOrderItemGrpc(context.Background(), &pb.OrderItemCreateRequest{})
	t.Run("nil pointer inside", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})

	resp, err = srv.CreateOrderItemGrpc(context.Background(), &pb.OrderItemCreateRequest{
		CreateReq: []*pb.OrderItemResponse{},
	})

	t.Run("0 len array", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
		require.Nil(t, resp)
	})

}
func TestUpdateOrderItem(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	item := generateOrderItem()
	repo.EXPECT().UpdateOrderItem(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, req *models.OrderItem, id int64) (*models.OrderItem, error) {
			require.Equal(t, req.Description, item.Description)
			require.Equal(t, req.Order_id, item.Order_id)
			require.Equal(t, req.Create_at, item.Create_at)
			require.Equal(t, req.Status, item.Status)
			require.Equal(t, req.Discount_ratio, item.Discount_ratio)
			require.Equal(t, id, req.ID)
			return item, nil
		})
	srv := NewOrderService(repo, logger)
	req := &pb.OrderItemUpdateRequest{}
	structConverter(&item, &req.UpdateReq)
	resp, err := srv.UpdateOrderItemGrpc(context.Background(), req)
	var exp = new(pb.OrderItemResponse)
	structConverter(&item, exp)

	t.Run("valid req", func(t *testing.T) {
		require.Nil(t, err)
		require.Equal(t, exp, resp)
	})
	_, err = srv.UpdateOrderItemGrpc(context.Background(), nil)
	t.Run("nil pointer", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
	})
	_, err = srv.UpdateOrderItemGrpc(context.Background(), &pb.OrderItemUpdateRequest{})

	t.Run("nil pointer in update req", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
	})

	_, err = srv.UpdateOrderItemGrpc(context.Background(), &pb.OrderItemUpdateRequest{
		UpdateReq: &pb.OrderItemResponse{},
	})

	t.Run("invalid req", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
	})
}
func TestDeleteOrderItem(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	item := generateOrderItem()
	repo.EXPECT().DeleteOrderItem(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(
			func(ctx context.Context, itemID int64, userID int64) error {
				require.Equal(t, item.ID, itemID)
				require.Equal(t, int64(item.Create_by), userID)
				return nil
			},
		)
	srv := NewOrderService(repo, logger)
	resp, err := srv.DeleOrderItemGrpc(context.Background(), &pb.OrderItemDeleteRequest{
		ItemID: int32(item.ID),
		UserID: int64(item.Create_by),
	})
	t.Run("Valid req delete order item", func(t *testing.T) {
		require.Nil(t, resp)
		require.Nil(t, err)
	})
	_, err = srv.DeleOrderItemGrpc(context.Background(), nil)
	t.Run("Nil pointer", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
	})
	_, err = srv.DeleOrderItemGrpc(context.Background(), &pb.OrderItemDeleteRequest{})

	t.Run("Invalid request ", func(t *testing.T) {
		require.EqualError(t, err, invalidArgErr)
	})

}

func TestContext(t *testing.T) {
	repo, ctrl := newMock(t)
	defer ctrl.Finish()
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()
	repo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(
			func(ctx context.Context, _ *models.Order) (*models.Order, error) {
				time.Sleep(1 * time.Second)
				return nil, nil
			},
		)
	srv := NewOrderService(repo, logger)
	_, err := srv.CreateGrpc(ctx, &pb.OrderCreateRequest{})
	require.EqualError(t, err, ctxErr)

}

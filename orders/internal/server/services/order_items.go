package services

import (
	"context"
	"orders/internal/models"
	"strconv"

	pb "github.com/market/tools/order/grpc/gen"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (o *OrderServiceGRPC) UpdateOrderItemGrpc(ctx context.Context, in *pb.OrderItemUpdateRequest) (*pb.OrderItemResponse, error) {
	info := "order item update req grpc"
	if in == nil || in.UpdateReq == nil || in.UpdateReq.Id == 0 {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", in))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	var item = new(models.OrderItem)
	err := structConverter(in.UpdateReq, item)

	if err != nil {
		requestError(o.logger, err, in, info)
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	if in == nil {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", in))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.OrderItem)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := o.repo.UpdateOrderItem(ctxRepo, item, in.UpdateReq.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- result

	}()
	items, err := httptools.SelectChannels[models.OrderItem](ctx, ch, chErr, info, in, o.logger)
	var grpcRes = new(pb.OrderItemResponse)
	err = structConverter(items, grpcRes)

	return grpcRes, err

}
func (o *OrderServiceGRPC) CreateOrderItemGrpc(ctx context.Context, items *pb.OrderItemCreateRequest) (*pb.OrderItemResponse, error) {
	info := "order items create grpc"
	if items == nil {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", items))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	var reqID int64
	if len(items.CreateReq) != 0 {
		reqID = items.CreateReq[0].OrderId
	} else {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", items))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	repoItems := make([]*models.OrderItem, len(items.CreateReq))
	for index, item := range items.CreateReq {
		unitItem := &models.OrderItem{}
		structConverter(item, unitItem)
		repoItems[index] = unitItem

	}

	reqItems, err := o.repo.CreateOrderItems(ctx, repoItems, strconv.Itoa(int(reqID)))
	if err != nil {
		return nil, err
	}
	result := &pb.OrderItemResponse{}
	if len(reqItems) > 0 {
		err = structConverter(reqItems[0], result)
	}
	return result, err
}
func (o *OrderServiceGRPC) DeleOrderItemGrpc(ctx context.Context, item *pb.OrderItemDeleteRequest) (*pb.OrderItemDeleteRequest, error) {
	info := "delete order item grpc"
	if item == nil || item.ItemID == 0 || item.UserID == 0 {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", item))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	err := o.repo.DeleteOrderItem(ctx, int64(item.ItemID), item.UserID)
	return nil, err
}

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
	var item = new(models.OrderItem)
	err := strctConverter(in.UpdateReq, item)
	info := "order service search grpc"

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
	err = strctConverter(items, grpcRes)

	return grpcRes, err

}
func (o *OrderServiceGRPC) CreateOrderItemGrpc(ctx context.Context, items *pb.OrderItemCreateRequest) (*pb.OrderItemResponse, error) {

	var reqID int64
	if len(items.CreateReq) != 0 {
		reqID = items.CreateReq[0].OrderId
	}
	repoItems := make([]*models.OrderItem, len(items.CreateReq))
	for index, item := range items.CreateReq {
		unitItem := &models.OrderItem{}
		strctConverter(item, unitItem)
		repoItems[index] = unitItem

	}

	reqItems, err := o.repo.CreateOrderItems(ctx, repoItems, strconv.Itoa(int(reqID)))
	if err != nil {
		return nil, err
	}
	result := &pb.OrderItemResponse{}
	err = strctConverter(reqItems[0], result)
	return result, err
}
func (o *OrderServiceGRPC) DeleOrderItemGrpc(ctx context.Context, item *pb.OrderItemDeleteRequest) (*pb.OrderItemDeleteRequest, error) {
	err := o.repo.DeleteOrderItem(ctx, int64(item.ItemID), item.UserID)
	return nil, err
}

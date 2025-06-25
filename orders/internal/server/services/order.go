package services

import (
	"context"
	"orders/internal/models"
	"orders/internal/repository"

	pb "github.com/market/tools/order/grpc/gen"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderServiceGRPC struct {
	pb.UnimplementedOrderServiceGRPCServer
	repo   repository.OrderRepositroy
	logger *zap.Logger
}

func NewOrderService(repo repository.OrderRepositroy, logger *zap.Logger) *OrderServiceGRPC {
	return &OrderServiceGRPC{
		UnimplementedOrderServiceGRPCServer: pb.UnimplementedOrderServiceGRPCServer{},
		repo:                                repo,
		logger:                              logger,
	}
}
func (o *OrderServiceGRPC) SearchGrpc(ctx context.Context, in *pb.OrderSearchRequest) (*pb.OrderSearchResponse, error) {
	info := "order service search grpc"
	filters, err := filtersConevrt(in)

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

	ch := make(chan *[]*models.Order)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := o.repo.Search(ctxRepo, filters)
		if err != nil {
			chErr <- err
			return
		}

		ch <- &result
		return
	}()
	items, err := httptools.SelectChannels[[]*models.Order](ctx, ch, chErr, info, in, o.logger)
	return orderSearchRespConv(items), err
}
func (o *OrderServiceGRPC) ItemGrpc(ctx context.Context, in *pb.OrderSearchItem) (*pb.OrderResponse, error) {
	info := "order service item grpc"
	if in == nil {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", in))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()
	ch := make(chan *models.Order)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := o.repo.Item(ctxRepo, in.ReqNumber)
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()
	item, err := httptools.SelectChannels[models.Order](ctx, ch, chErr, info, in, o.logger)

	if err != nil {
		return nil, err
	}
	return orderResponseConv(item), nil
}
func (o *OrderServiceGRPC) CreateGrpc(ctx context.Context, in *pb.OrderCreateRequest) (*pb.OrderResponse, error) {
	info := "order service creage grpc"
	if in == nil {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", in))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Order)
	chErr := make(chan error)
	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := o.repo.Create(ctxRepo, createConv(in))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[models.Order](ctx, ch, chErr, info, in, o.logger)
	return orderResponseConv(item), err
}
func (o *OrderServiceGRPC) UpdateGrpc(ctx context.Context, in *pb.OrderUpdateRequest) (*pb.OrderResponse, error) {
	info := "order service update grpc"
	if in == nil {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", in))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Order)
	chErr := make(chan error)
	go func() {
		defer close(ch)
		defer close(chErr)
		orderUpdate := orderUpdateReq(in)
		result, err := o.repo.Update(ctxRepo, orderUpdate, orderUpdate.Request_number)
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()
	item, err := httptools.SelectChannels[models.Order](ctx, ch, chErr, info, in, o.logger)

	return orderResponseConv(item), err
}
func (o *OrderServiceGRPC) DeleteGrpc(ctx context.Context, in *pb.OrderDeleteRequest) (*pb.OrderDeleteResponse, error) {
	info := "order service delete grpc"
	if in == nil {
		o.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", in))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	//log.Println("start")
	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *int)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := o.repo.Delete(ctxRepo, in.ReqNumber, int(in.UserID))
		if err != nil {
			chErr <- err
			return
		}

		ch <- &result
		return
	}()

	item, err := httptools.SelectChannels[int](ctx, ch, chErr, info, in, o.logger)
	if err != nil {
		return nil, err
	}
	return deleteResp(*item), nil
}

package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
	pb "github.com/market/tools/pkg/payment/grpc/gen"

	"payment/internal/model"
	"payment/internal/repository"
)

type PaymentMethodServiceGrpc struct {
	pb.UnimplementedPaymentMethodGrpcServer
	repo   repository.PaymentMethodRepository
	logger *zap.Logger
}

func NewPaymentMethodServerGrpc(repo repository.PaymentMethodRepository, logger *zap.Logger) *PaymentMethodServiceGrpc {
	return &PaymentMethodServiceGrpc{
		UnimplementedPaymentMethodGrpcServer: pb.UnimplementedPaymentMethodGrpcServer{},
		repo:                                 repo,
		logger:                               logger,
	}
}

func (g *PaymentMethodServiceGrpc) SearchGrpc(ctx context.Context, request *pb.PaymentMethodSearchRequest) (*pb.PaymentMethodSearchResponse, error) {
	info := "grpc payment service payment method search items"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *[]*model.PaymentMethod)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Search(ctxRepo, toPaymentMethodFilter(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- &result
		return
	}()

	items, err := httptools.SelectChannels[[]*model.PaymentMethod](ctx, ch, chErr, info, request, g.logger)
	return convertToSearchResponse(items), err
}

func (g *PaymentMethodServiceGrpc) ItemGrpc(ctx context.Context, request *pb.PaymentMethodItemRequest) (*pb.PaymentMethodResponse, error) {
	info := "grpc payment service payment method get item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *model.PaymentMethod)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.GetByID(ctxRepo, request.GetId())
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[model.PaymentMethod](ctx, ch, chErr, info, request, g.logger)
	return convertToPaymentMethodResponse(item), err
}

func (g *PaymentMethodServiceGrpc) CreateGrpc(ctx context.Context, request *pb.PaymentMethodCreateRequest) (*pb.PaymentMethodResponse, error) {
	info := "grpc payment service payment method create item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *model.PaymentMethod)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Create(ctxRepo, toPaymentMethodCreateIn(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[model.PaymentMethod](ctx, ch, chErr, info, request, g.logger)
	return convertToPaymentMethodResponse(item), err
}

func (g *PaymentMethodServiceGrpc) UpdateGrpc(ctx context.Context, request *pb.PaymentMethodUpdateRequest) (*pb.PaymentMethodResponse, error) {
	info := "grpc payment service payment method update item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *model.PaymentMethod)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Update(ctxRepo, toPaymentMethodUpdateIn(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[model.PaymentMethod](ctx, ch, chErr, info, request, g.logger)
	return convertToPaymentMethodResponse(item), err
}

func (g *PaymentMethodServiceGrpc) DeleteGrpc(ctx context.Context, request *pb.PaymentMethodDeleteRequest) (*pb.PaymentMethodDeleteResponse, error) {
	info := "grpc payment service payment method delete item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *time.Time)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Delete(ctxRepo, request.GetDeletedBy(), request.GetId())
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[time.Time](ctx, ch, chErr, info, request, g.logger)
	return convertToDeleteResponse(item), err
}

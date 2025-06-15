package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"supplier/internal/models"
	"supplier/internal/repository"
)

type SuppliersServiceGrpc struct {
	pb.UnimplementedSupplierSuppliersGrpcServer
	repo   repository.SuppliersRepository
	logger *zap.Logger
}

func NewSuppliersServerGrpc(repo repository.SuppliersRepository, logger *zap.Logger) *SuppliersServiceGrpc {
	return &SuppliersServiceGrpc{
		UnimplementedSupplierSuppliersGrpcServer: pb.UnimplementedSupplierSuppliersGrpcServer{},
		repo:                                   repo,
		logger:                                 logger,
	}
}

func (g *SuppliersServiceGrpc) SearchGrpc(ctx context.Context, request *pb.SuppliersSearchRequest) (*pb.SuppliersSearchResponse, error) {
	info := "grpc supplier service suppliers search items"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *[]*models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Search(ctxRepo, toSuppliersFilter(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- &result
		return
	}()

	items, err := httptools.SelectChannels[[]*models.Suppliers](ctx, ch, chErr, info, request, g.logger)
	return convertToSearchResponse(items), err
}

func (g *SuppliersServiceGrpc) ItemGrpc(ctx context.Context, request *pb.SuppliersItemRequest) (*pb.SuppliersResponse, error) {
	info := "grpc supplier service suppliers get item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Item(ctxRepo, request.GetId())
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[models.Suppliers](ctx, ch, chErr, info, request, g.logger)
	return convertToSuppliersResponse(item), err
}

func (g *SuppliersServiceGrpc) CreateGrpc(ctx context.Context, request *pb.SuppliersCreateRequest) (*pb.SuppliersResponse, error) {
	info := "grpc supplier service suppliers create item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Create(ctxRepo, toSuppliersCreateIn(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[models.Suppliers](ctx, ch, chErr, info, request, g.logger)
	return convertToSuppliersResponse(item), err
}

func (g *SuppliersServiceGrpc) UpdateGrpc(ctx context.Context, request *pb.SuppliersUpdateRequest) (*pb.SuppliersResponse, error) {
	info := "grpc supplier service suppliers update item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Update(ctxRepo, toSuppliersUpdateIn(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[models.Suppliers](ctx, ch, chErr, info, request, g.logger)
	return convertToSuppliersResponse(item), err
}

func (g *SuppliersServiceGrpc) DeleteGrpc(ctx context.Context, request *pb.SuppliersDeleteRequest) (*pb.SuppliersDeleteResponse, error) {
	info := "grpc supplier service suppliers delete item"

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

		result, err := g.repo.Delete(ctxRepo, request.DeletedBy, request.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[time.Time](ctx, ch, chErr, info, request, g.logger)
	return convertToSuppliersDeleteResponse(item), err
}

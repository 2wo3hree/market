package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"catalog/internal/models"
	"catalog/internal/repository"
)

type CategoryServiceGrpc struct {
	pb.UnimplementedCatalogCategoryGrpcServer
	repo   repository.CategoryRepository
	logger *zap.Logger
}

func NewCategoryServerGrpc(repo repository.CategoryRepository, logger *zap.Logger) *CategoryServiceGrpc {
	return &CategoryServiceGrpc{
		UnimplementedCatalogCategoryGrpcServer: pb.UnimplementedCatalogCategoryGrpcServer{},
		repo:                                   repo,
		logger:                                 logger,
	}
}

func (g *CategoryServiceGrpc) SearchGrpc(ctx context.Context, request *pb.CategorySearchRequest) (*pb.CategorySearchResponse, error) {
	info := "grpc catalog service category search items"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *[]*models.Category)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Search(ctxRepo, toCategoryFilter(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- &result
		return
	}()

	items, err := httptools.SelectChannels[[]*models.Category](ctx, ch, chErr, info, request, g.logger)
	return convertToSearchResponse(items), err
}

func (g *CategoryServiceGrpc) ItemGrpc(ctx context.Context, request *pb.CategoryItemRequest) (*pb.CategoryResponse, error) {
	info := "grpc catalog service category get item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Category)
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

	item, err := httptools.SelectChannels[models.Category](ctx, ch, chErr, info, request, g.logger)
	return convertToCategoryResponse(item), err
}

func (g *CategoryServiceGrpc) CreateGrpc(ctx context.Context, request *pb.CategoryCreateRequest) (*pb.CategoryResponse, error) {
	info := "grpc catalog service category create item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Category)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Create(ctxRepo, toCategoryCreateIn(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[models.Category](ctx, ch, chErr, info, request, g.logger)
	return convertToCategoryResponse(item), err
}

func (g *CategoryServiceGrpc) UpdateGrpc(ctx context.Context, request *pb.CategoryUpdateRequest) (*pb.CategoryResponse, error) {
	info := "grpc catalog service category update item"

	if request == nil {
		g.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Category)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := g.repo.Update(ctxRepo, toCategoryUpdateIn(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
		return
	}()

	item, err := httptools.SelectChannels[models.Category](ctx, ch, chErr, info, request, g.logger)
	return convertToCategoryResponse(item), err
}

func (g *CategoryServiceGrpc) DeleteGrpc(ctx context.Context, request *pb.CategoryDeleteRequest) (*pb.CategoryDeleteResponse, error) {
	info := "grpc catalog service category delete item"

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
	return convertToCategoryDeleteResponse(item), err
}

package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
	pb "github.com/market/tools/pkg/store/grpc/gen/store"

	"store/internal/models"
	"store/internal/repository"
)

const DefaultServiceTimeout = 3 * time.Second
const DiffTimeout = 500 * time.Microsecond

type StoreServiceGrpc struct {
	pb.UnimplementedStoreGrpcServer
	repo   repository.StoreRepository
	logger *zap.Logger
}

func NewStoreServiceGrpc(repo repository.StoreRepository, logger *zap.Logger) *StoreServiceGrpc {
	return &StoreServiceGrpc{
		UnimplementedStoreGrpcServer: pb.UnimplementedStoreGrpcServer{},
		repo:                         repo,
		logger:                       logger,
	}
}

func (s *StoreServiceGrpc) SearchGrpc(ctx context.Context, request *pb.StoreSearchRequest) (*pb.StoreSearchResponse, error) {
	info := "grpc store service search store"

	if request == nil {
		s.logger.Warn(
			info,
			zap.String("error", errors.StatusInvalidArgumentError),
			zap.Any("request", request),
		)

		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *[]*models.Store)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.Search(ctxRepo, toStoreSearchRequest(request))
		if err != nil {
			chErr <- err
			return
		}
		ch <- &result
	}()

	items, err := httptools.SelectChannels[[]*models.Store](ctx, ch, chErr, info, request, s.logger)

	return convertToSearchResponse(items), err
}

func (s *StoreServiceGrpc) ItemGrpc(ctx context.Context, request *pb.StoreItemRequest) (*pb.StoreResponse, error) {
	info := "grpc store service stores get item"

	if request == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Store)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.Item(ctxRepo, request.GetId())
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
	}()

	item, err := httptools.SelectChannels[models.Store](ctx, ch, chErr, info, request, s.logger)

	return convertToCategoryResponse(item), err
}

func (s *StoreServiceGrpc) CreateGrpc(ctx context.Context, request *pb.StoreCreateRequest) (*pb.StoreResponse, error) {
	info := "grpc store service stores create item"

	if request == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Store)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.Create(ctxRepo, toStoreCreateIn(request))
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
	}()

	item, err := httptools.SelectChannels[models.Store](ctx, ch, chErr, info, request, s.logger)
	return convertToCategoryResponse(item), err
}

func (s *StoreServiceGrpc) UpdateGrpc(ctx context.Context, request *pb.StoreUpdateRequest) (*pb.StoreResponse, error) {
	info := "grpc store service stores update item"

	if request == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *models.Store)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.Update(ctxRepo, toCategoryUpdateIn(request))
		if err != nil {
			chErr <- err
			return
		}
		ch <- result
	}()
	item, err := httptools.SelectChannels[models.Store](ctx, ch, chErr, info, request, s.logger)

	return convertToCategoryResponse(item), err
}

func (s *StoreServiceGrpc) DeleteGrpc(ctx context.Context, request *pb.StoreDeleteRequest) (*pb.StoreDeleteResponse, error) {
	info := "grpc store service stores delete item"

	if request == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("request", request))
		return nil, status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctxRepo, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan *time.Time)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.Delete(ctxRepo, request.DeletedBy, request.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
	}()

	item, err := httptools.SelectChannels[time.Time](ctx, ch, chErr, info, request, s.logger)

	return convertToStoreDeleteResponse(item), err
}

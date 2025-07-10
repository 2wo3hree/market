package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"catalog/internal/models"
	"catalog/internal/repository"
)

type AttributeService struct {
	repo   repository.AttributeRepository
	logger *zap.Logger
}

func NewAttributeService(repo repository.AttributeRepository, logger *zap.Logger) *AttributeService {
	return &AttributeService{repo: repo, logger: logger}
}

func (s *AttributeService) Search(in *models.AttributeSearchIn, out *models.AttributeSearchOut) error {
	info := "rpc attribute service search"
	if in == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-500*time.Microsecond)
	defer cancel()

	ch := make(chan *[]*models.Attribute)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		res, err := s.repo.Search(realCtx, in.ToFilter())
		if err != nil {
			chErr <- err
			return
		}
		ch <- &res
	}()

	items, err := httptools.SelectChannels[[]*models.Attribute](ctx, ch, chErr, info, in, s.logger)
	*out = *models.ConvertAttributeToSearchOut(items)
	return err
}

func (s *AttributeService) Item(in *models.AttributeItemIn, out *models.AttributeOut) error {
	info := "rpc attribute service item"
	if in == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-500*time.Microsecond)
	defer cancel()

	ch := make(chan *models.Attribute)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		res, err := s.repo.Item(realCtx, in.Id)
		if err != nil {
			chErr <- err
			return
		}
		ch <- res
	}()

	item, err := httptools.SelectChannels[models.Attribute](ctx, ch, chErr, info, in, s.logger)
	*out = *models.ConvertAttributeToOut(item)
	return err
}

func (s *AttributeService) Create(in *models.AttributeCreateIn, out *models.AttributeOut) error {
	info := "rpc attribute service create"
	if in == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-500*time.Microsecond)
	defer cancel()

	ch := make(chan *models.Attribute)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		res, err := s.repo.Create(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}
		ch <- res
	}()

	item, err := httptools.SelectChannels[models.Attribute](ctx, ch, chErr, info, in, s.logger)
	*out = *models.ConvertAttributeToOut(item)
	return err
}

func (s *AttributeService) Update(in *models.AttributeUpdateIn, out *models.AttributeOut) error {
	info := "rpc attribute service update"
	if in == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-500*time.Microsecond)
	defer cancel()

	ch := make(chan *models.Attribute)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		res, err := s.repo.Update(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}
		ch <- res
	}()

	item, err := httptools.SelectChannels[models.Attribute](ctx, ch, chErr, info, in, s.logger)
	*out = *models.ConvertAttributeToOut(item)
	return err
}

func (s *AttributeService) Delete(in *models.AttributeDeleteIn, out *models.AttributeDeleteOut) error {
	info := "rpc attribute service delete"
	if in == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}
	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-500*time.Microsecond)
	defer cancel()

	ch := make(chan error)

	go func() {
		defer close(ch)
		ch <- s.repo.Delete(realCtx, in.Id)
	}()

	err := <-ch
	if err == nil {
		*out = models.AttributeDeleteOut{Deleted: true}
	} else {
		*out = models.AttributeDeleteOut{Deleted: false}
	}
	return err
}

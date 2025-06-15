package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"supplier/internal/models"
	"supplier/internal/repository"
)

type SuppliersService struct {
	repo   repository.SuppliersRepository
	logger *zap.Logger
}

func NewSuppliersService(repo repository.SuppliersRepository, logger *zap.Logger) SuppliersServices {
	return &SuppliersService{
		repo:   repo,
		logger: logger,
	}
}

func (c *SuppliersService) Search(in *models.SuppliersSearchIn, out *models.SuppliersSearchOut) error {
	info := "rpc supplier service suppliers search items"

	if in == nil || in.Name == "" || in.Timeout == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *[]*models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := c.repo.Search(realCtx, in.ToFilter())
		if err != nil {
			chErr <- err
			return
		}

		ch <- &res
		return
	}()

	items, err := httptools.SelectChannels[[]*models.Suppliers](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertSuppliersToSearchOut(items)

	return err
}

func (c *SuppliersService) Item(in *models.SuppliersItemIn, out *models.SuppliersOut) error {
	info := "rpc supplier service suppliers get item"

	if in == nil || in.Id == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := c.repo.Item(realCtx, in.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.Suppliers](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertSuppliersToOut(item)

	return err
}

func (c *SuppliersService) Create(in *models.SuppliersCreateIn, out *models.SuppliersOut) error {
	info := "rpc supplier service suppliers create item"

	if in == nil || in.Name == "" || in.CreatedBy == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := c.repo.Create(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.Suppliers](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertSuppliersToOut(item)

	return err
}

func (c *SuppliersService) Update(in *models.SuppliersUpdateIn, out *models.SuppliersOut) error {
	info := "rpc supplier service suppliers update item"

	if in == nil || in.Id == 0 || in.Name == "" || in.UpdatedBy == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Suppliers)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := c.repo.Update(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.Suppliers](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertSuppliersToOut(item)

	return err
}

func (c *SuppliersService) Delete(in *models.SuppliersDeleteIn, out *models.SuppliersDeleteOut) error {
	info := "rpc supplier service suppliers delete item"

	if in == nil || in.Id == 0 || in.DeletedBy == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *time.Time)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := c.repo.Delete(realCtx, in.DeletedBy, in.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[time.Time](ctx, ch, chErr, info, in, c.logger)
	*out = models.SuppliersDeleteOut{Time: item}

	return err
}

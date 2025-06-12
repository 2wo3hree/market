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

type SupplierService struct {
	repo   repository.SuppliersRepository
	logger *zap.Logger
}

func NewCategoryService(repo repository.SuppliersRepository, logger *zap.Logger) SuppliersServices {
	return &SuppliersService{
		repo:   repo,
		logger: logger,
	}
}

func (c *SuppliersService) Search(in *models.SuppliersSearchIn, out *models.SuppliersSearchOut) error {
	info := "rpc catalog service category search items"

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

	items, err := httptools.SelectChannels[[]*models.Category](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertCategoryToSearchOut(items)

	return err
}

func (c *CategoryService) Item(in *models.CategoryItemIn, out *models.CategoryOut) error {
	info := "rpc catalog service category get item"

	if in == nil || in.Id == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Category)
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

	item, err := httptools.SelectChannels[models.Category](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertCategoryToOut(item)

	return err
}

func (c *CategoryService) Create(in *models.CategoryCreateIn, out *models.CategoryOut) error {
	info := "rpc catalog service category create item"

	if in == nil || in.Name == "" || in.CreatedBy == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Category)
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

	item, err := httptools.SelectChannels[models.Category](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertCategoryToOut(item)

	return err
}

func (c *CategoryService) Update(in *models.CategoryUpdateIn, out *models.CategoryOut) error {
	info := "rpc catalog service category update item"

	if in == nil || in.Id == 0 || in.Name == "" || in.UpdatedBy == 0 {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Category)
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

	item, err := httptools.SelectChannels[models.Category](ctx, ch, chErr, info, in, c.logger)
	*out = *models.ConvertCategoryToOut(item)

	return err
}

func (c *CategoryService) Delete(in *models.CategoryDeleteIn, out *models.CategoryDeleteOut) error {
	info := "rpc catalog service category delete item"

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
	*out = models.CategoryDeleteOut{Time: item}

	return err
}

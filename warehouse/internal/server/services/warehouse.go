package warehouse

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"warehouse/internal/models"
	"warehouse/internal/repository"
)

type WarehouseService struct {
	repo   repository.WarehouseRepository
	logger *zap.Logger
}

func NewWarehouseService(repo repository.WarehouseRepository, logger *zap.Logger) *WarehouseService {
	return &WarehouseService{
		repo:   repo,
		logger: logger,
	}
}

func (w *WarehouseService) Search(in *models.WarehouseSearchIn, out *models.WarehouseSearchOut) error {
	info := "rpc warehouse service warehouse search items"

	if in == nil || in.Timeout == 0 {
		w.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *[]*models.Warehouse)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := w.repo.Search(realCtx, in.ToFilter())
		if err != nil {
			chErr <- err
			return
		}

		ch <- &res
		return
	}()

	items, err := httptools.SelectChannels[[]*models.Warehouse](ctx, ch, chErr, info, in, w.logger)
	*out = *models.ConvertWarehouseToSearchOut(items)

	return err
}

func (w *WarehouseService) Item(in *models.WarehouseItemIn, out *models.WarehouseOut) error {
	info := "rpc warehouse service warehouse get item"

	if in == nil || in.Id == 0 {
		w.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Warehouse)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := w.repo.Item(realCtx, in.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.Warehouse](ctx, ch, chErr, info, in, w.logger)
	*out = *models.ConvertWarehouseToOut(item)

	return err
}

func (w *WarehouseService) Create(in *models.WarehouseCreateIn, out *models.WarehouseOut) error {
	info := "rpc warehouse service warehouse create item"

	// TODO: каждое not null проверять? 8шт
	if in == nil || in.Name == "" || in.CreatedBy == 0 {
		w.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Warehouse)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := w.repo.Create(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.Warehouse](ctx, ch, chErr, info, in, w.logger)
	*out = *models.ConvertWarehouseToOut(item)

	return err
}

func (w *WarehouseService) Update(in *models.WarehouseUpdateIn, out *models.WarehouseOut) error {
	info := "rpc warehouse service warehouse update item"

	// тоже самое что и с create
	if in == nil || in.Id == 0 || in.Name == "" || in.UpdatedBy == 0 {
		w.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, in.Timeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Warehouse)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		res, err := w.repo.Update(realCtx, in.ToModel())
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[models.Warehouse](ctx, ch, chErr, info, in, w.logger)
	*out = *models.ConvertWarehouseToOut(item)

	return err
}

func (w *WarehouseService) Delete(in *models.WarehouseDeleteIn, out *models.WarehouseDeleteOut) error {
	info := "rpc warehouse service warehouse delete item"

	if in == nil || in.Id == 0 || in.DeletedBy == 0 {
		w.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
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

		res, err := w.repo.Delete(realCtx, in.DeletedBy, in.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- res
		return
	}()

	item, err := httptools.SelectChannels[time.Time](ctx, ch, chErr, info, in, w.logger)
	*out = models.WarehouseDeleteOut{Time: item}

	return err
}

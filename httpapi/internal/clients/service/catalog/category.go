package catalog

import (
	"context"
	"net/rpc"
	"time"

	"go.uber.org/zap"

	"httpapi/internal/models"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
)

// catalogCategoryClient структура RPC-клиента (первая конкретная фабрика)
type CatalogCategoryClient struct {
	Client *rpc.Client
	logger *zap.Logger
}

func NewCatalogClient(client *rpc.Client, logger *zap.Logger) CategoryServices {
	return &CatalogCategoryClient{
		Client: client,
		logger: logger,
	}
}

func (c *CatalogCategoryClient) Search(ctx context.Context, in *models.CategorySearchIn) (*models.CategorySearchOut, error) {
	info := "client rpc catalog service category search items"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.CategorySearchOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.CategorySearchOut)
		err := c.Client.Call("CategoryService.Search", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.CategorySearchOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *CatalogCategoryClient) Item(ctx context.Context, id int64) (*models.CategoryOut, error) {
	info := "client rpc catalog service category get item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Int64("id", id))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	timeout := time.Until(deadline) - DefaultDiffTimeout
	in := &models.CategoryItemIn{Id: id, Timeout: timeout}

	ch := make(chan *models.CategoryOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		reply := new(models.CategoryOut)
		err := c.Client.Call("CategoryService.Item", in, reply)
		c.logger.Info("Client", zap.Any("reply", reply))
		c.logger.Info("Client", zap.Error(err))
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()

	return httptools.SelectChannels[models.CategoryOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *CatalogCategoryClient) Create(ctx context.Context, in *models.CategoryCreateIn) (*models.CategoryOut, error) {
	info := "client rpc catalog service category create item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.CategoryOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.CategoryOut)
		err := c.Client.Call("CategoryService.Create", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.CategoryOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *CatalogCategoryClient) Update(ctx context.Context, in *models.CategoryUpdateIn) (*models.CategoryOut, error) {
	info := "client rpc catalog service category update item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.CategoryOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.CategoryOut)
		err := c.Client.Call("CategoryService.Update", in, reply)
		c.logger.Info("rpc!!!!", zap.Any("reply", reply), zap.Any("in", in))

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.CategoryOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *CatalogCategoryClient) Delete(ctx context.Context, in *models.CategoryDeleteIn) (*models.CategoryDeleteOut, error) {
	info := "client rpc catalog service category delete item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.CategoryDeleteOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.CategoryDeleteOut)
		err := c.Client.Call("CategoryService.Delete", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.CategoryDeleteOut](ctx, ch, chErr, info, in, c.logger)
}

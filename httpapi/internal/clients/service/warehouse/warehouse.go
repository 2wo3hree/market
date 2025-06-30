package warehouse

import (
	"context"
	"net/rpc"
	"time"

	"go.uber.org/zap"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
	"httpapi/internal/models"
)

// warehouseClient структура RPC-клиента (первая конкретная фабрика)
type warehouseClient struct {
	Client *rpc.Client
	logger *zap.Logger
}

func NewWarehouseClient(client *rpc.Client, logger *zap.Logger) WarehouseServices {
	return &warehouseClient{
		Client: client,
		logger: logger,
	}
}

func (c *warehouseClient) Search(ctx context.Context, in *models.WarehouseSearchIn) (*models.WarehouseSearchOut, error) {
	info := "client rpc warehouse service search items"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.WarehouseSearchOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.WarehouseSearchOut)
		err := c.Client.Call("WarehouseService.Search", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.WarehouseSearchOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Item(ctx context.Context, id int64) (*models.WarehouseOut, error) {
	info := "client rpc warehouse service get item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Int64("id", id))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	timeout := time.Until(deadline) - DefaultDiffTimeout
	in := &models.WarehouseItemIn{Id: id, Timeout: timeout}

	ch := make(chan *models.WarehouseOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		reply := new(models.WarehouseOut)
		err := c.Client.Call("WarehouseService.Item", in, reply)
		c.logger.Info("Client", zap.Any("reply", reply))
		c.logger.Info("Client", zap.Error(err))
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()

	return httptools.SelectChannels[models.WarehouseOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Create(ctx context.Context, in *models.WarehouseCreateIn) (*models.WarehouseOut, error) {
	info := "client rpc warehouse service create item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.WarehouseOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.WarehouseOut)
		err := c.Client.Call("WarehouseService.Create", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.WarehouseOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Update(ctx context.Context, in *models.WarehouseUpdateIn) (*models.WarehouseOut, error) {
	info := "client rpc warehouse service update item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.WarehouseOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.WarehouseOut)
		err := c.Client.Call("WarehouseService.Update", in, reply)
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

	return httptools.SelectChannels[models.WarehouseOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Delete(ctx context.Context, in *models.WarehouseDeleteIn) (*models.WarehouseDeleteOut, error) {
	info := "client rpc warehouse service delete item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.WarehouseDeleteOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.WarehouseDeleteOut)
		err := c.Client.Call("WarehouseService.Delete", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.WarehouseDeleteOut](ctx, ch, chErr, info, in, c.logger)
}

package warehouse

import (
	"context"
	"net/rpc"
	"time"

	"go.uber.org/zap"
	"httpapi/internal/models/warehouse"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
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

func (c *warehouseClient) Search(ctx context.Context, in *warehouse.WarehouseSearchIn) (*warehouse.WarehouseSearchOut, error) {
	info := "client rpc warehouse service search items"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *warehouse.WarehouseSearchOut)
	chErr := make(chan error)

	go func() {
		reply := new(warehouse.WarehouseSearchOut)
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

	return httptools.SelectChannels[warehouse.WarehouseSearchOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Item(ctx context.Context, id int64) (*warehouse.WarehouseOut, error) {
	info := "client rpc warehouse service get item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Int64("id", id))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	timeout := time.Until(deadline) - DefaultDiffTimeout
	in := &warehouse.WarehouseItemIn{Id: id, Timeout: timeout}

	ch := make(chan *warehouse.WarehouseOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		reply := new(warehouse.WarehouseOut)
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

	return httptools.SelectChannels[warehouse.WarehouseOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Create(ctx context.Context, in *warehouse.WarehouseCreateIn) (*warehouse.WarehouseOut, error) {
	info := "client rpc warehouse service create item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *warehouse.WarehouseOut)
	chErr := make(chan error)

	go func() {
		reply := new(warehouse.WarehouseOut)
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

	return httptools.SelectChannels[warehouse.WarehouseOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Update(ctx context.Context, in *warehouse.WarehouseUpdateIn) (*warehouse.WarehouseOut, error) {
	info := "client rpc warehouse service update item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *warehouse.WarehouseOut)
	chErr := make(chan error)

	go func() {
		reply := new(warehouse.WarehouseOut)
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

	return httptools.SelectChannels[warehouse.WarehouseOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *warehouseClient) Delete(ctx context.Context, in *warehouse.WarehouseDeleteIn) (*warehouse.WarehouseDeleteOut, error) {
	info := "client rpc warehouse service delete item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *warehouse.WarehouseDeleteOut)
	chErr := make(chan error)

	go func() {
		reply := new(warehouse.WarehouseDeleteOut)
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

	return httptools.SelectChannels[warehouse.WarehouseDeleteOut](ctx, ch, chErr, info, in, c.logger)
}

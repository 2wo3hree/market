package supplier

import (
	"context"
	"net/rpc"
	"time"

	"go.uber.org/zap"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
	"httpapi/internal/models"
)

// supplierSuppliersClient структура RPC-клиента (первая конкретная фабрика)
type supplierSuppliersClient struct {
	Client *rpc.Client
	logger *zap.Logger
}

func NewSupplierClient(client *rpc.Client, logger *zap.Logger) SuppliersServices {
	return &supplierSuppliersClient{
		Client: client,
		logger: logger,
	}
}

func (c *supplierSuppliersClient) Search(ctx context.Context, in *models.SuppliersSearchIn) (*models.SuppliersSearchOut, error) {
	info := "client rpc supplier service suppliers search items"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SuppliersSearchOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SuppliersSearchOut)
		err := c.Client.Call("SuppliersService.Search", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.SuppliersSearchOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierSuppliersClient) Item(ctx context.Context, id int64) (*models.SuppliersOut, error) {
	info := "client rpc supplier service suppliers get item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Int64("id", id))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	timeout := time.Until(deadline) - DefaultDiffTimeout
	in := &models.SuppliersItemIn{Id: id, Timeout: timeout}

	ch := make(chan *models.SuppliersOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		reply := new(models.SuppliersOut)
		err := c.Client.Call("SuppliersService.Item", in, reply)
		c.logger.Info("Client", zap.Any("reply", reply))
		c.logger.Info("Client", zap.Error(err))
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()
	
	return httptools.SelectChannels[models.SuppliersOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierSuppliersClient) Create(ctx context.Context, in *models.SuppliersCreateIn) (*models.SuppliersOut, error) {
	info := "client rpc supplier service suppliers create item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SuppliersOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SuppliersOut)
		err := c.Client.Call("SuppliersService.Create", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.SuppliersOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierSuppliersClient) Update(ctx context.Context, in *models.SuppliersUpdateIn) (*models.SuppliersOut, error) {
	info := "client rpc supplier service suppliers update item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SuppliersOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SuppliersOut)
		err := c.Client.Call("SuppliersService.Update", in, reply)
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

	return httptools.SelectChannels[models.SuppliersOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierSuppliersClient) Delete(ctx context.Context, in *models.SuppliersDeleteIn) (*models.SuppliersDeleteOut, error) {
	info := "client rpc supplier service suppliers delete item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SuppliersDeleteOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SuppliersDeleteOut)
		err := c.Client.Call("SuppliersService.Delete", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
		return
	}()

	return httptools.SelectChannels[models.SuppliersDeleteOut](ctx, ch, chErr, info, in, c.logger)
}

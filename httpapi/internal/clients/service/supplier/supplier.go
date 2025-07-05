package supplier

import (
	"context"
	"net/rpc"
	"time"

	"go.uber.org/zap"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	models "httpapi/internal/models/supplier"
)

// supplierClient структура RPC-клиента (первая конкретная фабрика)
type supplierClient struct {
	Client *rpc.Client
	logger *zap.Logger
}

func NewSupplierClient(client *rpc.Client, logger *zap.Logger) SupplierServices {
    return &supplierClient{
        Client: client,
        logger: logger,
    }
}

// // Connection monitoring
// func (c *supplierClient) checkConnection() error {
//     if c.Client == nil {
//         return errors.New("RPC client not initialized")
//     }
//     // Simple ping test
//     var reply struct{}
//     return c.Client.Call("SupplierService.Ping", struct{}{}, &reply)
// }

func (c *supplierClient) Search(ctx context.Context, in *models.SupplierSearchIn) (*models.SupplierSearchOut, error) {
	info := "client rpc supplier service search items"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SupplierSearchOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SupplierSearchOut)
		err := c.Client.Call("SupplierService.Search", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
	}()

	return httptools.SelectChannels[models.SupplierSearchOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Item(ctx context.Context, id int64) (*models.SupplierOut, error) {
	info := "client rpc supplier service get item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Int64("id", id))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	timeout := time.Until(deadline) - DefaultDiffTimeout
	in := &models.SupplierItemIn{Id: id, Timeout: timeout}

	ch := make(chan *models.SupplierOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		reply := new(models.SupplierOut)
		err := c.Client.Call("SupplierService.Item", in, reply)
		c.logger.Info("Client", zap.Any("reply", reply))
		c.logger.Info("Client", zap.Error(err))
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
	}()
	
	return httptools.SelectChannels[models.SupplierOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Create(ctx context.Context, in *models.SupplierCreateIn) (*models.SupplierOut, error) {
	info := "client rpc supplier service create item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SupplierOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SupplierOut)
		err := c.Client.Call("SupplierService.Create", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
	}()

	return httptools.SelectChannels[models.SupplierOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Update(ctx context.Context, in *models.SupplierUpdateIn) (*models.SupplierOut, error) {
	info := "client rpc supplier service update item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SupplierOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SupplierOut)
		err := c.Client.Call("SupplierService.Update", in, reply)
		c.logger.Info("rpc!!!!", zap.Any("reply", reply), zap.Any("in", in))

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
	}()

	return httptools.SelectChannels[models.SupplierOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Delete(ctx context.Context, in *models.SupplierDeleteIn) (*models.SupplierDeleteOut, error) {
	info := "client rpc supplier service delete item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SupplierDeleteOut)
	chErr := make(chan error)

	go func() {
		reply := new(models.SupplierDeleteOut)
		err := c.Client.Call("SupplierService.Delete", in, reply)

		if err != nil {
			chErr <- err
			close(chErr)
			return
		}
		ch <- reply
		close(ch)
	}()

	return httptools.SelectChannels[models.SupplierDeleteOut](ctx, ch, chErr, info, in, c.logger)
}

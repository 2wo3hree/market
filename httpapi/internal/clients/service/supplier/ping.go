package supplier

import (
	"context"
	"net/rpc"

	"go.uber.org/zap"

	models "httpapi/internal/models/supplier"
)


// supplierHealthClient структура RPC-клиента (первая конкретная фабрика)
type supplierHealthClient struct {
	client *rpc.Client
	logger *zap.Logger
}

func NewSupplierHealthClient(client *rpc.Client, logger *zap.Logger) SupplierHealthServices {
	return &supplierHealthClient{
		client: client,
		logger: logger,
	}
}

func (c *supplierHealthClient) Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error) {
	info := "client rpc supplier service ping"

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	ch := make(chan *models.PingOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		reply := new(models.PingOut)
		err := c.client.Call("HealthService.PingGrpc", in, reply)

		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
	}()

	select {
	case <-ctxCli.Done():
		c.logger.Warn(info, zap.String("error", ctxCli.Err().Error()))
		return &models.PingOut{Data: false}, nil

	case reply := <-ch:
		return reply, nil

	case err := <-chErr:
		c.logger.Warn(info, zap.Error(err))
		return &models.PingOut{Data: false}, nil
	}
}

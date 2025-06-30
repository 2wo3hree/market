package warehouse

import (
	"context"
	"net/rpc"

	"go.uber.org/zap"

	"httpapi/internal/models"
)

// warehouseHealthClient структура RPC-клиента (первая конкретная фабрика)
type warehouseHealthClient struct {
	client *rpc.Client
	logger *zap.Logger
}

func NewWarehouseHealthClient(client *rpc.Client, logger *zap.Logger) HealthServices {
	return &warehouseHealthClient{
		client: client,
		logger: logger,
	}
}

func (c *warehouseHealthClient) Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error) {
	info := "client rpc warehouse service ping"

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	ch := make(chan *models.PingOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		reply := new(models.PingOut)
		err := c.client.Call("HealthService.Ping", in, reply)

		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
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

package auth

import (
	"context"
	"net/rpc"

	"go.uber.org/zap"

	"httpapi/internal/models"
)

// userHealthClient - структура клиента для проверки работоспособности сервиса пользователей
type userHealthClient struct {
	client *rpc.Client
	logger *zap.Logger
}

// NewAuthHealthClient - создает новый клиент для проверки работоспособности сервиса пользователей
func NewAuthHealthClient(client *rpc.Client, logger *zap.Logger) HealthServices {
	return &userHealthClient{
		client: client,
		logger: logger,
	}
}

// Ping - проверяет работоспособность сервиса пользователей
func (rr *userHealthClient) Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error) {
	info := "client rpc user service ping"

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	ch := make(chan *models.PingOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		reply := new(models.PingOut)
		err := rr.client.Call("HealthService.Ping", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
		return
	}()

	select {
	case <-ctxCli.Done():
		rr.logger.Warn(info, zap.String("error", ctxCli.Err().Error()))
		return &models.PingOut{Data: false}, nil

	case reply := <-ch:
		return reply, nil

	case err := <-chErr:
		rr.logger.Warn(info, zap.Error(err))
		return &models.PingOut{Data: false}, nil
	}
}

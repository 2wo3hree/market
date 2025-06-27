package services

import (
	"context"

	"go.uber.org/zap"

	errors "github.com/market/tools/pkg/helpers"

	"auth/internal/models"
)

// HealthService - структура для проверки состояния сервера
type HealthService struct {
	logger *zap.Logger
}

// NewHealthService - создает новый экземпляр HealthService
func NewHealthService(logger *zap.Logger) HealthServices {
	return &HealthService{
		logger: logger,
	}
}

// Ping - проверяет состояние сервера
func (rr *HealthService) Ping(in *models.PingIn, out *models.PingOut) error {
	info := "rpc auth health service ping"

	ctx, cancel := context.WithTimeout(context.Background(), DefaultServiceTimeout)
	defer cancel()

	ch := make(chan bool)

	go func() {
		defer close(ch)

		if in == nil {
			rr.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
			ch <- false
		}

		ch <- true
	}()

	select {
	case <-ctx.Done():
		out.Data = false
		return nil
	case res := <-ch:
		out.Data = res
		return nil
	}
}

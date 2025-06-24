package warehouse

import (
	"context"

	"go.uber.org/zap"

	errors "github.com/market/tools/pkg/helpers"

	"warehouse/internal/models"
)

type HealthService struct {
	logger *zap.Logger
}

func NewHealthService(logger *zap.Logger) HealthServices {
	return &HealthService{
		logger: logger,
	}
}

func (c *HealthService) Ping(in *models.PingIn, out *models.PingOut) error {
	info := "rpc warehouse health service ping"

	ctx, cancel := context.WithTimeout(context.Background(), DefaultServiceTimeout)
	defer cancel()

	ch := make(chan bool)

	go func() {
		defer close(ch)

		if in == nil {
			c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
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

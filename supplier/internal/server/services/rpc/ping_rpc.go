package rpc

import (
	"context"
	"supplier/internal/models"

	"go.uber.org/zap"
)

type HealthService struct {
	logger *zap.Logger
}

func NewHealthService(logger *zap.Logger) *HealthService {
	return &HealthService{logger: logger}
}

func (h *HealthService) Ping(ctx context.Context, in *models.PingIn, out *models.PingOut) error {
	h.logger.Debug("Health check request received")
	out.Data = true
	return nil
}

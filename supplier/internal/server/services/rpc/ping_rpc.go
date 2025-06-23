package services

import (
	"go.uber.org/zap"
	"supplier/internal/models"
)

type HealthServiceRpc struct {
	logger *zap.Logger
}

func NewHealthService(logger *zap.Logger) *HealthServiceRpc {
	return &HealthServiceRpc{logger: logger}
}

func (h *HealthServiceRpc) Ping(_ *models.PingIn, out *models.PingOut) error {
	h.logger.Debug("Health check request received")
	out.Data = true
	return nil
}
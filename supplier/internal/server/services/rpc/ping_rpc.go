package rpc

import (
	"supplier/internal/models"
	"go.uber.org/zap"
)

type HealthService struct {
	logger *zap.Logger
}

func NewHealthService(logger *zap.Logger) *HealthService {
	return &HealthService{logger: logger}
}

// Must use this exact signature for RPC to work
func (h *HealthService) PingGrpc(in *models.PingIn, out *models.PingOut) error {
	h.logger.Debug("Health check request received")
	out.Data = true
	return nil
}
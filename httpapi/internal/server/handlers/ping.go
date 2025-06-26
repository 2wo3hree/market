package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/clients/service/warehouse"
	"httpapi/internal/models"
	"httpapi/internal/tools"
)

// HealthHandlers handler для ping проверки работоспособности сервисов
type HealthHandlers struct {
	health          catalog.HealthServices
	healthWarehouse warehouse.HealthServices
	timeout         time.Duration
	logger          *zap.Logger
}

// NewHealthHandlers - конструктор для HealthHandlers
func NewHealthHandlers(healthService catalog.HealthServices, healthWarehouse warehouse.HealthServices, timeout time.Duration,
	logger *zap.Logger) *HealthHandlers {

	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}

	return &HealthHandlers{
		health:          healthService,
		healthWarehouse: healthWarehouse,
		timeout:         ts,
		logger:          logger,
	}
}

// PingCatalogServer возвращает bool ответ catalog сервера о работоспособности
//
//	@Summary		возвращает bool ответ catalog сервера о работоспособности
//	@Description	запрос ping ответ catalog сервера о работоспособности
//	@ID				health-catalog-ping
//	@Tags			Health
//	@Accept			json
//	@Produce		json
//	@Success		200					{object}	httptools.SuccessResponse	"Success"
//	@Router			/v1/catalog/ping/	[get]
func (h *HealthHandlers) PingCatalogServer(c *fiber.Ctx) (any, error) {
	info := "ping catalog service"

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.health.Ping(ctx, &models.PingIn{Data: struct{}{}})
	if err != nil {
		h.logger.Error(info, zap.Error(err))
		return false, err
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewSuccessResponse(result.Data), nil
}

// PingWarehouseServer возвращает bool ответ warehouse сервера о работоспособности
//
//	@Summary		возвращает bool ответ warehouse сервера о работоспособности
//	@Description	запрос ping ответ warehouse сервера о работоспособности
//	@ID				health-warehouse-ping
//	@Tags			Health
//	@Accept			json
//	@Produce		json
//	@Success		200					{object}	httptools.SuccessResponse	"Success"
//	@Router			/v1/warehouse/ping/	[get]
func (h *HealthHandlers) PingWarehouseServer(c *fiber.Ctx) (any, error) {
	info := "ping warehouse service"

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.health.Ping(ctx, &models.PingIn{Data: struct{}{}})
	if err != nil {
		h.logger.Error(info, zap.Error(err))
		return false, err
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewSuccessResponse(result.Data), nil
}

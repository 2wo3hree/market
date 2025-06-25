package handlers

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	"go.uber.org/zap"
	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/clients/service/supplier"
	"httpapi/internal/models"
)

// HealthHandlers handler для ping проверки работоспособности сервисов
type HealthHandlers struct {
	health  		catalog.HealthServices
	healthSupplier  supplier.SupplierHealthServices
	timeout 		time.Duration
	logger  		*zap.Logger
}

// NewHealthHandlers - конструктор для HealthHandlers
func NewHealthHandlers(
	healthService catalog.HealthServices,
	healthSupplier supplier.SupplierHealthServices,  
	timeout time.Duration, 
	logger *zap.Logger,
) *HealthHandlers {

	ts := timeout
	if ts.Seconds() == 0 {
		ts = DefaultHandlersTimeout
	}

	return &HealthHandlers{
		health:  healthService,
		timeout: ts,
		logger:  logger,
	}
}

// PingCatalogServer возвращает bool ответ catalog сервера о работоспособности
//
//	@Summary		возвращает bool ответ catalog сервера о работоспособности
//	@Description	запрос ping ответ catalog сервера о работоспособности
//	@ID				health-catalog-ping
//	@Tags 			Health
//	@Accept			json
//	@Produce		json
//	@Success		200		{object}	httptools.SuccessResponse				"Success"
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

//  PingSupplierServer возвращает bool ответ supplier сервера о работоспособности
//
//	@Summary		возвращает bool ответ supplier сервера о работоспособности
//	@Description	запрос ping ответ supplier сервера о работоспособности
//	@ID				health-supplier-ping
//	@Tags 			Health
//	@Accept			json
//	@Produce		json
//	@Success		200		{object}	httptools.SuccessResponse				"Success"
//	@Router			/v1/supplier/ping/	[get]
func (h *HealthHandlers) PingSupplierServer(c *fiber.Ctx) (any, error) {
	info := "ping supplier service"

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

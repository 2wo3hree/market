package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/auth"
	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/clients/service/stores"
	"httpapi/internal/clients/service/warehouse"
	"httpapi/internal/models"
	"httpapi/internal/models/store"
	"httpapi/internal/tools"
)

// HealthHandlers handler для ping проверки работоспособности сервисов
type HealthHandlers struct {
	catalog   catalog.HealthServices
	auth      auth.HealthServices
	warehouse warehouse.HealthServices
	store     stores.HealthServices
	timeout   time.Duration
	logger    *zap.Logger
}

// NewHealthHandlers - конструктор для HealthHandlers
func NewHealthHandlers(
	healthService catalog.HealthServices,
	authHealthService auth.HealthServices,
	healthWarehouse warehouse.HealthServices,
	storeHealthService stores.HealthServices,
	timeout time.Duration,
	logger *zap.Logger,
) *HealthHandlers {

	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}

	return &HealthHandlers{
		catalog:   healthService,
		auth:      authHealthService,
		warehouse: healthWarehouse,
		store:     storeHealthService,
		timeout:   ts,
		logger:    logger,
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

	result, err := h.catalog.Ping(ctx, &models.PingIn{Data: struct{}{}})
	if err != nil {
		h.logger.Error(info, zap.Error(err))
		return false, err
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewSuccessResponse(result.Data), nil
}

// PingUserServer returns bool weather the user server is working
//
//	@Summary		returns true if user service is working
//	@Description	returns bool if user service is working
//	@ID				health-user-ping
//	@Tags 			Health
//	@Accept			json
//	@Produce		json
//	@Success		200		{object}	httptools.SuccessResponse				"Success"
//	@Router			/v1/auth/ping/	[get]
func (rr *HealthHandlers) PingUserServer(c *fiber.Ctx) (any, error) {
	info := "ping user service"

	ctx, cancel := context.WithTimeout(c.Context(), rr.timeout)
	defer cancel()

	result, err := rr.auth.Ping(ctx, &models.PingIn{Data: struct{}{}})
	if err != nil {
		rr.logger.Error(info, zap.Error(err))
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

	result, err := h.warehouse.Ping(ctx, &models.PingIn{Data: struct{}{}})
	if err != nil {
		h.logger.Error(info, zap.Error(err))
		return false, err
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewSuccessResponse(result.Data), nil
}

// PingStoreServer возвращает bool ответ store сервера о работоспособности
//
//	@Summary		возвращает bool ответ store сервера о работоспособности
//	@Description	запрос ping ответ store сервера о работоспособности
//	@ID				health-store-ping
//	@Tags			Health
//	@Accept			json
//	@Produce		json
//	@Success		200					{object}	httptools.SuccessResponse	"Success"
//	@Router			/v1/store/ping/	[get]
func (s *HealthHandlers) PingStoreServer(c *fiber.Ctx) (any, error) {
	info := "ping store service"

	ctx, cancel := context.WithTimeout(c.Context(), s.timeout)
	defer cancel()

	result, err := s.store.Ping(ctx, &store.PingIn{Data: struct{}{}})
	if err != nil {
		s.logger.Error(info, zap.Error(err))
		return false, err
	}
	return httptools.NewSuccessResponse(result.Data), nil
}

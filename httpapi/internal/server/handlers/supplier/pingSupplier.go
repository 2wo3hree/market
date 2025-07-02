package supplier

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	"go.uber.org/zap"
	"httpapi/internal/clients/service/supplier"
	models "httpapi/internal/models/supplier"
)

// SupplierHealthHandlers handler для ping проверки работоспособности сервисов
type SupplierHealthHandlers struct {
	health   supplier.SupplierHealthServices
	timeout  time.Duration
	logger   *zap.Logger
}

// NewSupplierHealthHandlers - конструктор для HealthHandlers

func NewSupplierHealthHandlers(
	healthService supplier.SupplierHealthServices,
	timeout time.Duration, 
	logger *zap.Logger,
) *SupplierHealthHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = DefaultSupplierHandlersTimeout
	}

	return &SupplierHealthHandlers{
		health:  healthService,
		timeout: ts,
		logger:  logger,
	}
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
func (h *SupplierHealthHandlers) PingSupplierServer(c *fiber.Ctx) (interface{}, error) {
	info := "ping supplier service"

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.health.Ping(ctx, &models.PingIn{Data: struct{}{}})
	if err != nil {
		h.logger.Error(info, 
			zap.Error(err),
			zap.String("path", c.Path()),
		)
		return false, err
	}

	return httptools.NewSuccessResponse(result.Data), nil
}

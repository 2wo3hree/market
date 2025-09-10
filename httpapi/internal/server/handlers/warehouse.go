package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"
	models "httpapi/internal/models/warehouse"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/warehouse"
	"httpapi/internal/dto"
	"httpapi/internal/tools"
)

// WarehouseHandlers handlers для взаимодействия с warehouse api
type WarehouseHandlers struct {
	godecoder.Decoder
	service warehouse.WarehouseServices
	timeout time.Duration
	logger  *zap.Logger
}

// NewWarehouseHandlers - конструктор для WarehouseHandlers
func NewWarehouseHandlers(decoder godecoder.Decoder, warehouseService warehouse.WarehouseServices, timeout time.Duration,
	logger *zap.Logger) *WarehouseHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}
	return &WarehouseHandlers{
		Decoder: decoder,
		service: warehouseService,
		timeout: ts,
		logger:  logger,
	}
}

// Search возвращает список складов
//
//	@Summary		возвращает список складов
//	@Description	запрос на поиск складов
//	@ID				warehouse-search
//	@Tags			Warehouse
//	@Accept			json
//	@Produce		json
//	@Param			req						body		dto.SearchWarehousesRequest	true	"request filter"
//	@Success		200						{object}	dto.Warehouses				"Success"
//	@Failure		400						{object}	httptools.Response			"Bad request"
//	@Failure		404						{object}	httptools.Response			"Not found"
//	@Failure		500						{object}	httptools.Response			"Internal error"
//	@Router			/v1/warehouse/search/	[post]
func (h *WarehouseHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "warehouses search"

	var req dto.SearchWarehousesRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewWarehouse, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.service.Search(ctx, req.ToModel())
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewWarehouse, nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewItemsResponse(dto.NewWarehouse, result.Data, errors.NoError), nil
}

// Item получение склада по идентификатору
//
//	@Summary		возвращает склад по идентификатору
//	@Description	запрос на получение склада по идентификатору
//	@ID				warehouse-item
//	@Tags			Warehouse
//	@Accept			json
//	@Produce		json
//	@Param			id					path		int						true	"warehouse id"
//	@Success		200					{object}	dto.WarehouseResponse	"Success"
//	@Failure		400					{object}	httptools.Response		"Bad request"
//	@Failure		404					{object}	httptools.Response		"Not found"
//	@Failure		500					{object}	httptools.Response		"Internal error"
//	@Router			/v1/warehouse/{id}	[get]
func (h *WarehouseHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "warehouse item"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	item, err := h.service.Item(ctx, int64(id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	h.logger.Info("Handler", zap.Any("item", item))

	//observability.GetCounter(git_api_service, branch, "item").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewWarehouse(item), 0), nil
}

// Create создает новый склад
//
//	@Summary		создание нового склада
//	@Description	запрос на создание нового склада
//	@ID				warehouse-create
//	@Tags			Warehouse
//	@Accept			json
//	@Produce		json
//	@Param			req				body		dto.WarehouseRequest	true	"warehouse info"
//	@Success		200				{object}	dto.WarehouseResponse	"Success"
//	@Failure		400				{object}	httptools.Response		"Bad request"
//	@Failure		404				{object}	httptools.Response		"Not found"
//	@Failure		500				{object}	httptools.Response		"Internal error"
//	@Router			/v1/warehouse	[put]
func (h *WarehouseHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "warehouse create"

	var req dto.WarehouseRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	if req.Name == "" {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//user, err := tools.GetUserInfoFromCtx(c)
	//if err != nil {
	//	code, errFinal := errors.Require(info, err, user, h.logger)
	//		return httptools.NewItemResponse(nil, code), errFinal
	//}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	data := req.ToModel()
	//data.CreatedBy = int(user.Id)
	data.CreatedBy = 1

	item, err := h.service.Create(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "create").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewWarehouse(item), errors.NoError), nil
}

// Update обновляет информацию о складе
//
//	@Summary		обновление склада
//	@Description	запрос на обновление склада
//	@ID				warehouse-update
//	@Tags			Warehouse
//	@Accept			json
//	@Produce		json
//	@Param			id					path		int						true	"permission id"
//	@Param			req					body		dto.WarehouseRequest	true	"repository info"
//	@Success		200					{object}	dto.WarehouseResponse	"Success"
//	@Failure		400					{object}	httptools.Response		"Bad request"
//	@Failure		404					{object}	httptools.Response		"Not found"
//	@Failure		500					{object}	httptools.Response		"Internal error"
//	@Router			/v1/warehouse/{id}	[put]
func (h *WarehouseHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "warehouse update"

	//wh, err := tools.GetItem[models.WarehouseOut](h.service, c)
	//if err != nil {
	//	code, errFinal := errors.Require(info, err, wh, h.logger)
	//	return httptools.NewItemResponse(nil, code), errFinal
	//}

	wh, err := h.Item(c)
	if err != nil {
		code, errFinal := errors.Require(info, err, wh, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	var req dto.WarehouseRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewWarehouse, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	//TODO remove hard code
	//data.UpdatedBy = int(user.Id)
	v, ok := wh.(httptools.ItemResponse)
	if !ok {
		err = errors.New("Error interface conversion in httptools.ItemResponse")
		code, errFinal := errors.Require(info, err, wh, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	dwh, ok := v.Item.(*dto.Warehouse)
	if !ok {
		err = errors.New("Error interface conversion in dto.Warehouse")
		code, errFinal := errors.Require(info, err, dwh, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	whOut := &models.WarehouseOut{
		Id:        dwh.Id,
		Name:      dwh.Name,
		Address:   dwh.Address,
		Phone1:    dwh.Phone1,
		Phone2:    dwh.Phone2,
		Lat:       dwh.Lat,
		Lon:       dwh.Lon,
		Status:    dwh.Status,
		CreatedAt: dwh.CreatedAt,
		CreatedBy: dwh.CreatedBy,
	}

	data := req.ConvertForUpdate(whOut, 1)

	item, err := h.service.Update(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, item, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "update").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewWarehouse(item), errors.NoError), nil
}

// Delete помечает удалённым склад
//
//	@Summary		обновляет информацию об удалении склада
//	@Description	запрос обновление информации об удалении склада
//	@ID				warehouse-delete
//	@Tags			Warehouse
//	@Accept			json
//	@Produce		json
//	@Param			id					path		int							true	"warehouse id"
//	@Success		200					{object}	httptools.SuccessResponse	"Success"
//	@Failure		400					{object}	httptools.Response			"Bad request"
//	@Failure		404					{object}	httptools.Response			"Not found"
//	@Failure		500					{object}	httptools.Response			"Internal error"
//	@Router			/v1/warehouse/{id}	[delete]
func (h *WarehouseHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "warehouse delete"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//user, err := tools.GetUserInfoFromCtx(c)
	//if err != nil {
	//	code, errFinal := errors.Require(info, err, user, h.logger)
	//		return httptools.NewItemResponse(nil, code), errFinal
	//}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	//deletedBy := user.Id
	deletedBy := int64(1)

	deletedAt, err := h.service.Delete(ctx, models.ConvertToWarehouseDeleteIn(deletedBy, id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		h.logger.Error("warehouse delete error", zap.Int("status code", code), zap.Error(errFinal),
			zap.Int("id", id), zap.Int64("deleted by", deletedBy))
		return httptools.NewSuccessResponse(deletedAt != nil), errFinal
	}

	return httptools.NewSuccessResponse(deletedAt != nil), nil
}

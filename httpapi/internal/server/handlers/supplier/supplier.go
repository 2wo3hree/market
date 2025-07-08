package supplier

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/supplier"
	dto "httpapi/internal/dto/supplier"
	models "httpapi/internal/models/supplier"
	"httpapi/internal/tools"
)

const DefaultSupplierHandlersTimeout = 5 * time.Second

// SupplierHandlers handlers для взаимодействия с supplier api
type SupplierHandlers struct {
	godecoder.Decoder
	service supplier.SupplierServices
	timeout time.Duration
	logger  *zap.Logger
}

// NewSupplierHandlers - конструктор для SupplierHandlers
func NewSupplierHandlers(
		decoder godecoder.Decoder, 
		supplierService supplier.SupplierServices, 
		timeout time.Duration,
		logger *zap.Logger,
	) *SupplierHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = DefaultSupplierHandlersTimeout
	}
	return &SupplierHandlers{
		Decoder: decoder,
		service: supplierService,
		timeout: ts,
		logger:  logger,
	}
}

//  Search возвращает список suppliers по фильтру
//
//	@Summary		возвращает список  suppliers
//	@Description	запрос на поиск  suppliers
//	@ID				supplier-search
//	@Tags 			Supplier
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.SearchSupplierRequest			true	"request filter"
//	@Success		200		{object}	dto.Supplier						"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier/search/	[post]
func (h *SupplierHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "supplier search"

	var req dto.SearchSupplierRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewSupplier, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.service.Search(ctx, req.ToModel())
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewSupplier, nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewItemsResponse(dto.NewSupplier, result.Data, errors.NoError), nil
}

//  Item получение объекта suppliers по идентификатору
//
//	@Summary		возвращает suppliers по идентификатору
//	@Description	запрос на получение объекта suppliers по идентификатору
//	@ID				supplier-item
//	@Tags 			Supplier
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"suppliers id"
//	@Success		200		{object}	dto.SupplierResponse			"Success"
//	@Failure		400		{object}	httptools.Response				"Bad request"
//	@Failure		404		{object}	httptools.Response				"Not found"
//	@Failure		500		{object}	httptools.Response				"Internal error"
//	@Router			/v1/supplier/{id}	[get]
func (h *SupplierHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "supplier item"
	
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
	return httptools.NewItemResponse(dto.NewSupplier(item), 0), nil
}

//  Create создает new supplier
//
//	@Summary		создание new supplier
//	@Description	запрос на создание new supplier
//	@ID				supplier-create
//	@Tags 			Supplier
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.SupplierRequest		true	"suppliers info"
//	@Success		200		{object}	dto.SupplierResponse				"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier	[put]
func (h *SupplierHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "supplier create"

	var req dto.SupplierRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	if req.Name == "" {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	data := req.ToModel()
	// data.CreatedBy = int(user.Id)
	data.CreatedBy = 1

	item, err := h.service.Create(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "create").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewSupplier(item), errors.NoError), nil
}

//  Update обновляет информацию о supplier
//
//	@Summary		обновление supplier
//	@Description	запрос на обновление supplier
//	@ID				supplier-update
//	@Tags 			Supplier
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"permission id"
//	@Param			req		body		dto.SupplierRequest		true	"repository info"
//	@Success		200		{object}	dto.SupplierResponse				"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier/{id}	[put]
func (h *SupplierHandlers) Update(c *fiber.Ctx) (any, error) {
    info := "supplier update"

	id, err := c.ParamsInt("id")
    if err != nil {
        code, errFinal := errors.Require(info, err, id, h.logger)
        return httptools.NewItemResponse(nil, code), errFinal
    }

	var req dto.SupplierRequest
    if err = h.FiberDecode(c, &req); err != nil {
        code, errFinal := errors.Require(info, err, req, h.logger)
        return httptools.NewItemResponse(nil, code), errFinal
    }

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
    defer cancel()

	// Create the update input with proper type conversion
    data := &models.SupplierUpdateIn{
        Id:        int64(id),
        Status:    int32(req.Status),
        UpdatedBy: 1,
    }

    h.logger.Debug("Update request data",
        zap.Any("data", data),
        zap.Int("id", id),
        zap.Int("status", req.Status))

	item, err := h.service.Update(ctx, data)
    if err != nil {
        h.logger.Error("Update failed",
            zap.Error(err),
            zap.Int("id", id))
        code, errFinal := errors.Require(info, err, data, h.logger)
        return httptools.NewItemResponse(nil, code), errFinal
    }

	//observability.GetCounter(git_api_service, permission, "update").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewSupplier(item), errors.NoError), nil
}

//  Delete помечает удалённой info about supplier
//
//	@Summary		обновляет информацию об удалении supplier
//	@Description	запрос обновление информации об удалении supplier
//	@ID				supplier-delete
//	@Tags 			Supplier
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"suppliers id"
//	@Success		200		{object}	httptools.SuccessResponse			"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier/{id}	[delete]
func (h *SupplierHandlers) Delete(c *fiber.Ctx) (any, error) {
    info := "supplier delete"

    id, err := c.ParamsInt("id")
    if err != nil {
        code, errFinal := errors.Require(info, err, id, h.logger)
        return httptools.NewItemResponse(nil, code), errFinal
    }

    user, statusCode := tools.GetUserInfoFromCtx(c)
    if user == nil {
        return httptools.NewItemResponse(nil, statusCode), errors.New("user not found")
    }

    ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
    defer cancel()

    deletedAt, err := h.service.Delete(ctx, models.ConvertToSupplierDeleteIn(user.Id, int64(id)))
	
    if err != nil {
        code, errFinal := errors.Require(info, err, id, h.logger)
        h.logger.Error("suppliers delete error", 
            zap.Int("status code", code), 
            zap.Error(errFinal),
            zap.Int("id", id), 
            zap.Int64("deleted by", user.Id))
        return httptools.NewSuccessResponse(deletedAt != nil), errFinal
    }

    return httptools.NewSuccessResponse(deletedAt != nil), nil
}

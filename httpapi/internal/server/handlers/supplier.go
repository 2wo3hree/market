package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/supplier"
	"httpapi/internal/dto"
	"httpapi/internal/models"
	"httpapi/internal/tools"
)

const DefaultSupplierHandlersTimeout = 5 * time.Second

// SupplierHandlers handlers для взаимодействия с supplier api
type SupplierHandlers struct {
	godecoder.Decoder
	service supplier.SuppliersServices
	timeout time.Duration
	logger  *zap.Logger
}

// NewSupplierHandlers - конструктор для SupplierHandlers
func NewSupplierHandlers(decoder godecoder.Decoder, supplierService supplier.SuppliersServices, timeout time.Duration,
	logger *zap.Logger) *SupplierHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = DefaultHandlersTimeout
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
//	@ID				supplier-suppliers-search
//	@Tags 			Suppliers
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.SearchSuppliersRequest			true	"request filter"
//	@Success		200		{object}	dto.Suppliers						"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier/suppliers/search/	[post]
func (h *SupplierHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "supplier suppliers search"

	var req dto.SearchSuppliersRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewSuppliers, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.service.Search(ctx, req.ToModel())
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewSuppliers, nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewItemsResponse(dto.NewSuppliers, result.Data, errors.NoError), nil
}

//  Item получение объекта suppliers по идентификатору
//
//	@Summary		возвращает suppliers по идентификатору
//	@Description	запрос на получение объекта suppliers по идентификатору
//	@ID				supplier-suppliers-item
//	@Tags 			Suppliers
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"suppliers id"
//	@Success		200		{object}	dto.SuppliersResponse			"Success"
//	@Failure		400		{object}	httptools.Response				"Bad request"
//	@Failure		404		{object}	httptools.Response				"Not found"
//	@Failure		500		{object}	httptools.Response				"Internal error"
//	@Router			/v1/supplier/suppliers/{id}	[get]
func (h *SupplierHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "supplier suppliers item"
	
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
	return httptools.NewItemResponse(dto.NewSuppliers(item), 0), nil
}

//  Create создает new supplier
//
//	@Summary		создание new supplier
//	@Description	запрос на создание new supplier
//	@ID				supplier-suppliers-create
//	@Tags 			Suppliers
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.SuppliersRequest		true	"suppliers info"
//	@Success		200		{object}	dto.SuppliersResponse				"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier/suppliers	[put]
func (h *SupplierHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "supplier suppliers create"

	var req dto.SuppliersRequest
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
	data.CreatedBy = int(user.Id)

	item, err := h.service.Create(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "create").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewSuppliers(item), errors.NoError), nil
}

//  Update обновляет информацию о supplier
//
//	@Summary		обновляение supplier
//	@Description	запрос на обновление supplier
//	@ID				supplier-suppliers-update
//	@Tags 			Suppliers
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"permission id"
//	@Param			req		body		dto.SuppliersRequest		true	"repository info"
//	@Success		200		{object}	dto.SuppliersResponse				"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier/suppliers/{id}	[put]
func (h *SupplierHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "supplier suppliers update"

	suppliers, err := tools.GetItem[models.SuppliersOut](h.service, c)
	if err != nil {
		code, errFinal := errors.Require(info, err, suppliers, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	var req dto.SuppliersRequest
	if err = h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewSuppliers, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	data := req.ConvertForUpdate(suppliers, 1)

	item, err := h.service.Update(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, item, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "update").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewSuppliers(item), errors.NoError), nil
}

//  Delete помечает удалённой info about supplier
//
//	@Summary		обновляет информацию об удалении supplier
//	@Description	запрос обновление информации об удалении supplier
//	@ID				supplier-suppliers-delete
//	@Tags 			Suppliers
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"suppliers id"
//	@Success		200		{object}	httptools.SuccessResponse			"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/supplier/suppliers/{id}	[delete]
func (h *SupplierHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "supplier suppliers delete"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	user, err := tools.GetUserInfoFromCtx(c)
	if err != nil {
		code, errFinal := errors.Require(info, err, user, h.logger)
			return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	deletedBy := user.Id

	deletedAt, err := h.service.Delete(ctx, models.ConvertToSuppliersDeleteIn(deletedBy, id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		h.logger.Error("suppliers delete error", zap.Int("status code", code), zap.Error(errFinal),
			zap.Int("id", id), zap.Int64("deleted by", deletedBy))
		return httptools.NewSuccessResponse(deletedAt != nil), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "delete").Add(c.Context(), 1)
	return httptools.NewSuccessResponse(deletedAt != nil), nil
}

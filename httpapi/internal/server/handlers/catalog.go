package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"

	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/dto"
	"httpapi/internal/models"
	"httpapi/internal/tools"
)

const DefaultHandlersTimeout = 5 * time.Second

// CatalogHandlers handlers для взаимодействия с catalog api
type CatalogHandlers struct {
	godecoder.Decoder
	service catalog.CategoryServices
	timeout time.Duration
	logger  *zap.Logger
}

// NewCatalogHandlers - конструктор для CatalogHandlers
func NewCatalogHandlers(decoder godecoder.Decoder, catalogService catalog.CategoryServices, timeout time.Duration,
	logger *zap.Logger) *CatalogHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = DefaultHandlersTimeout
	}
	return &CatalogHandlers{
		Decoder: decoder,
		service: catalogService,
		timeout: ts,
		logger:  logger,
	}
}

// Search возвращает список категорий / подкатегорий товаров по фильтру
//
//	@Summary		возвращает список  категорий / подкатегорий товаров
//	@Description	запрос на поиск  категорий / подкатегорий товаров
//	@ID				catalog-category-search
//	@Tags 			Category
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.SearchCategoriesRequest			true	"request filter"
//	@Success		200		{object}	dto.Categories						"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/catalog/category/search/	[post]
func (h *CatalogHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "catalog categories search"

	var req dto.SearchCategoriesRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewCategory, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.service.Search(ctx, req.ToModel())
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewCategory, nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, branch, "search").Add(c.Context(), 1)
	return httptools.NewItemsResponse(dto.NewCategory, result.Data, errors.NoError), nil
}

// Item получение объекта категория / подкатегория товара по идентификатору
//
//	@Summary		возвращает категорию / подкатегорию товара по идентификатору
//	@Description	запрос на получение объекта категории / подкатегории товара по идентификатору
//	@ID				catalog-category-item
//	@Tags 			Category
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"category id"
//	@Success		200		{object}	dto.CategoryResponse			"Success"
//	@Failure		400		{object}	httptools.Response				"Bad request"
//	@Failure		404		{object}	httptools.Response				"Not found"
//	@Failure		500		{object}	httptools.Response				"Internal error"
//	@Router			/v1/catalog/category/{id}	[get]
func (h *CatalogHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "catalog category item"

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
	return httptools.NewItemResponse(dto.NewCategory(item), 0), nil
}

// Create создает новую категорию / подкатегорию товара
//
//	@Summary		создание новую категорию / подкатегорию товара
//	@Description	запрос на создание новой категории / подкатегории товара
//	@ID				catalog-category-create
//	@Tags 			Category
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.CategoryRequest				true	"category info"
//	@Success		200		{object}	dto.CategoryResponse					"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/catalog/category	[put]
func (h *CatalogHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "catalog category create"

	var req dto.CategoryRequest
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
	return httptools.NewItemResponse(dto.NewCategory(item), errors.NoError), nil
}

// Update обновляет информацию о категории / подкатегории товара
//
//	@Summary		обновляение категории / подкатегории товара
//	@Description	запрос на обновление категории / подкатегории товара
//	@ID				catalog-category-update
//	@Tags 			Category
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"permission id"
//	@Param			req		body		dto.CategoryRequest			true	"repository info"
//	@Success		200		{object}	dto.CategoryResponse				"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/catalog/category/{id}	[put]
func (h *CatalogHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "catalog category update"

	category, err := tools.GetItem[models.CategoryOut](h.service, c)
	if err != nil {
		code, errFinal := errors.Require(info, err, category, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	var req dto.CategoryRequest
	if err = h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewCategory, nil, code), errFinal
	}

	//user, err := tools.GetUserInfoFromCtx(c)
	//if err != nil {
	//	code, errFinal := errors.Require(info, err, user, h.logger)
	//		return httptools.NewItemResponse(nil, code), errFinal
	//}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	//TODO remove hard code
	//data.UpdatedBy = int(user.Id)
	data := req.ConvertForUpdate(category, 1)

	item, err := h.service.Update(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, item, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "update").Add(c.Context(), 1)
	return httptools.NewItemResponse(dto.NewCategory(item), errors.NoError), nil
}

// Delete помечает удалённой категорию / подкатегорию товара
//
//	@Summary		обновляет информацию об удалении категории / подкатегории товара
//	@Description	запрос обновление информации об удалении категории / подкатегории товара
//	@ID				catalog-category-delete
//	@Tags 			Category
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"category id"
//	@Success		200		{object}	httptools.SuccessResponse			"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/catalog/category/{id}	[delete]
func (h *CatalogHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "catalog category delete"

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

	deletedAt, err := h.service.Delete(ctx, models.ConvertToCategoryDeleteIn(deletedBy, id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		h.logger.Error("category delete error", zap.Int("status code", code), zap.Error(errFinal),
			zap.Int("id", id), zap.Int64("deleted by", deletedBy))
		return httptools.NewSuccessResponse(deletedAt != nil), errFinal
	}

	//observability.GetCounter(git_api_service, permission, "delete").Add(c.Context(), 1)
	return httptools.NewSuccessResponse(deletedAt != nil), nil
}

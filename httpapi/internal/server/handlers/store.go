package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"

	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/stores"
	dto "httpapi/internal/dto/store"
	models "httpapi/internal/models/store"
	"httpapi/internal/tools"
)

// StoreHandlers handlers для взаимодействия с store api
type StoreHandlers struct {
	godecoder.Decoder
	service stores.StoreServices
	timeout time.Duration
	logger  *zap.Logger
}

// NewCatalogHandlers - конструктор для CatalogHandlers
func NewStoreHandlers(decoder godecoder.Decoder, storeService stores.StoreServices, timeout time.Duration,
	logger *zap.Logger) *StoreHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}
	return &StoreHandlers{
		Decoder: decoder,
		service: storeService,
		timeout: ts,
		logger:  logger,
	}
}

// Search возвращает список магазинов по фильтру
//
//	@Summary		возвращает список магазинов по фильтру
//	@Description	запрос на поиск магазинов
//	@ID				store-search
//	@Tags 			Store
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.SearchStoreRequest			true	"request filter"
//	@Success		200		{object}	dto.StoresResponse					"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/store/search/	[post]
func (s *StoreHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "stores search"

	var req dto.SearchStoreRequest
	if err := s.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, s.logger)
		return httptools.NewItemsResponse(dto.NewStore, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), s.timeout)
	defer cancel()

	result, err := s.service.Search(ctx, req.ToModel())
	if err != nil {
		code, errFinal := errors.Require(info, err, req, s.logger)
		return httptools.NewItemsResponse(dto.NewStore, nil, code), errFinal
	}

	return httptools.NewItemsResponse(dto.NewStore, result.Data, errors.NoError), nil
}

// Item получение магазина по идентификатору
//
//	@Summary		возвращает магазин по идентификатору
//	@Description	запрос на получение магазина по идентификатору
//	@ID				store-item
//	@Tags 			Store
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"store id"
//	@Success		200		{object}	dto.StoreResponse				"Success"
//	@Failure		400		{object}	httptools.Response				"Bad request"
//	@Failure		404		{object}	httptools.Response				"Not found"
//	@Failure		500		{object}	httptools.Response				"Internal error"
//	@Router			/v1/store/{id}	[get]
func (s *StoreHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "store item"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), s.timeout)
	defer cancel()

	item, err := s.service.Item(ctx, int64(id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	s.logger.Info("Handler", zap.Any("item", item))

	return httptools.NewItemResponse(dto.NewStore(item), 0), nil
}

// Create создает новый магазин
//
//	@Summary		создание нового магазина
//	@Description	запрос на создание нового магазина
//	@ID				store-create
//	@Tags 			Store
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.StoreRequest				true	"store info"
//	@Success		200		{object}	dto.StoreResponse					"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/store/	[put]
func (s *StoreHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "store create"

	var req dto.StoreRequest
	if err := s.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	if req.Name == "" {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), req, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), s.timeout)
	defer cancel()

	data := req.ToModel()
	data.CreatedBy = 1

	item, err := s.service.Create(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	return httptools.NewItemResponse(dto.NewStore(item), errors.NoError), nil
}

// Update обновляет информацию о магазине
//
//	@Summary		обновляение магазина
//	@Description	запрос на обновление магазина
//	@ID				store-update
//	@Tags 			Store
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"permission id"
//	@Param			req		body		dto.StoreRequest			true	"repository info"
//	@Success		200		{object}	dto.StoreResponse					"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/store/{id}	[put]
func (s *StoreHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "store update"

	store, err := tools.GetItem[models.StoreOut](s.service, c)
	if err != nil {
		code, errFinal := errors.Require(info, err, store, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	var req dto.StoreRequest
	if err = s.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, s.logger)
		return httptools.NewItemsResponse(dto.NewStore, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), s.timeout)
	defer cancel()

	data := req.ConvertForUpdate(store, 1)

	item, err := s.service.Update(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, item, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	return httptools.NewItemResponse(dto.NewStore(item), errors.NoError), nil
}

// Delete помечает удалённой магазин
//
//	@Summary		обновляет информацию об удалении магазина
//	@Description	запрос обновление информации об удалении магазина
//	@ID				store-delete
//	@Tags 			Store
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"store id"
//	@Success		200		{object}	httptools.SuccessResponse			"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/store/{id}	[delete]
func (s *StoreHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "store delete"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, s.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), s.timeout)
	defer cancel()

	deletedBy := int64(1)

	deletedAt, err := s.service.Delete(ctx, models.ConvertToStoreDeleteIn(deletedBy, id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, s.logger)
		s.logger.Error("store delete error", zap.Int("status code", code), zap.Error(errFinal),
			zap.Int("id", id), zap.Int64("deleted by", deletedBy))
		return httptools.NewSuccessResponse(deletedAt != nil), errFinal
	}

	return httptools.NewSuccessResponse(deletedAt != nil), nil
}

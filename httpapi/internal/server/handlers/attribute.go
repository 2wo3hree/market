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

// AttributeHandlers handlers для взаимодействия с attribute api
type AttributeHandlers struct {
	godecoder.Decoder
	service catalog.AttributeServices
	timeout time.Duration
	logger  *zap.Logger
}

func NewAttributeHandlers(decoder godecoder.Decoder, attributeService catalog.AttributeServices, timeout time.Duration, logger *zap.Logger) *AttributeHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}
	return &AttributeHandlers{
		Decoder: decoder,
		service: attributeService,
		timeout: ts,
		logger:  logger,
	}
}

// Search возвращает список атрибутов по фильтру
// @Summary Поиск атрибутов
// @Description Возвращает список атрибутов по фильтру
// @Tags Attribute
// @Accept json
// @Produce json
// @Param req body models.AttributeSearchIn true "Фильтр поиска"
// @Success 200 {object} dto.Attributes
// @Failure 400 {object} httptools.Response
// @Failure 404 {object} httptools.Response
// @Failure 500 {object} httptools.Response
// @Router /v1/catalog/attribute/search/ [post]
func (h *AttributeHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "attribute search"
	var req models.AttributeSearchIn
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewAttribute, nil, code), errFinal
	}
	req.Timeout = h.timeout
	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()
	result, err := h.service.Search(ctx, &req)
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewAttribute, nil, code), errFinal
	}
	return httptools.NewItemsResponse(dto.NewAttribute, result.Data, errors.NoError), nil
}

// Item получение атрибута по идентификатору
// @Summary Получить атрибут по id
// @Description Возвращает атрибут по идентификатору
// @Tags Attribute
// @Accept json
// @Produce json
// @Param id path int true "ID атрибута"
// @Success 200 {object} dto.AttributeResponse
// @Failure 400 {object} httptools.Response
// @Failure 404 {object} httptools.Response
// @Failure 500 {object} httptools.Response
// @Router /v1/catalog/attribute/{id} [get]
func (h *AttributeHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "attribute item"
	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	var req models.AttributeItemIn
	req.Id = int64(id)
	req.Timeout = h.timeout
	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()
	item, err := h.service.Item(ctx, &req)
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	return httptools.NewItemResponse(dto.NewAttribute(item), errors.NoError), nil
}

// Create создает новый атрибут
// @Summary Создать атрибут
// @Description Создает новый атрибут
// @Tags Attribute
// @Accept json
// @Produce json
// @Param req body models.AttributeCreateIn true "Данные атрибута"
// @Success 200 {object} dto.AttributeResponse
// @Failure 400 {object} httptools.Response
// @Failure 404 {object} httptools.Response
// @Failure 500 {object} httptools.Response
// @Router /v1/catalog/attribute [put]
func (h *AttributeHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "attribute create"
	var req models.AttributeCreateIn
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	req.Timeout = h.timeout
	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()
	item, err := h.service.Create(ctx, &req)
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	return httptools.NewItemResponse(dto.NewAttribute(item), errors.NoError), nil
}

// Update обновляет атрибут
// @Summary Обновить атрибут
// @Description Обновляет атрибут по id
// @Tags Attribute
// @Accept json
// @Produce json
// @Param id path int true "ID атрибута"
// @Param req body models.AttributeUpdateIn true "Данные атрибута"
// @Success 200 {object} dto.AttributeResponse
// @Failure 400 {object} httptools.Response
// @Failure 404 {object} httptools.Response
// @Failure 500 {object} httptools.Response
// @Router /v1/catalog/attribute/{id} [put]
func (h *AttributeHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "attribute update"
	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	var req models.AttributeUpdateIn
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	req.Id = int64(id)
	req.Timeout = h.timeout
	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()
	item, err := h.service.Update(ctx, &req)
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	return httptools.NewItemResponse(dto.NewAttribute(item), errors.NoError), nil
}

// Delete удаляет атрибут
// @Summary Удалить атрибут
// @Description Удаляет атрибут по id
// @Tags Attribute
// @Accept json
// @Produce json
// @Param id path int true "ID атрибута"
// @Success 200 {object} models.AttributeDeleteOut
// @Failure 400 {object} httptools.Response
// @Failure 404 {object} httptools.Response
// @Failure 500 {object} httptools.Response
// @Router /v1/catalog/attribute/{id} [delete]
func (h *AttributeHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "attribute delete"
	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	var req models.AttributeDeleteIn
	req.Id = int64(id)
	req.Timeout = h.timeout
	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()
	deleted, err := h.service.Delete(ctx, &req)
	if err != nil {
		return nil, err
	}
	return deleted, nil
}

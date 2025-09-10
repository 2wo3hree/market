package handlers

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/payment"
	"httpapi/internal/dto"
	"httpapi/internal/models"
	"httpapi/internal/tools"
)

// PaymentHandlers обработчики для работы с платежами
type PaymentHandlers struct {
	godecoder.Decoder
	paymentMethodService payment.PaymentMethodServiceInterface
	timeout              time.Duration
	logger               *zap.Logger
}

// NewPaymentHandlers - конструктор для PaymentHandlers
func NewPaymentHandlers(decoder godecoder.Decoder, paymentMethodService payment.PaymentMethodServiceInterface, timeout time.Duration,
	logger *zap.Logger) *PaymentHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}
	return &PaymentHandlers{
		Decoder:              decoder,
		paymentMethodService: paymentMethodService,
		timeout:              ts,
		logger:               logger,
	}
}

// Search возвращает список методов платежей по фильтру
//
//	@Summary		возвращает список методов платежей
//	@Description	запрос на поиск методов платежей
//	@ID				payment-method-search
//	@Tags 			PaymentMethod
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.SearchPaymentMethodsRequest		true	"request filter"
//	@Success		200		{object}	dto.PaymentMethods					"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/payment/method/search/	[post]
func (h *PaymentHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "payment methods search"

	var req dto.SearchPaymentMethodsRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewPaymentMethod, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	result, err := h.paymentMethodService.Search(ctx, req.ToModel())
	if err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewPaymentMethod, nil, code), errFinal
	}

	return httptools.NewItemsResponse(dto.NewPaymentMethod, result.Data, errors.NoError), nil
}

// Item получение объекта метода платежа по идентификатору
//
//	@Summary		возвращает метод платежа по идентификатору
//	@Description	запрос на получение объекта метода платежа по идентификатору
//	@ID				payment-method-item
//	@Tags 			PaymentMethod
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"payment method id"
//	@Success		200		{object}	dto.PaymentMethod		"Success"
//	@Failure		400		{object}	httptools.Response		"Bad request"
//	@Failure		404		{object}	httptools.Response		"Not found"
//	@Failure		500		{object}	httptools.Response		"Internal error"
//	@Router			/v1/payment/method/{id}	[get]
func (h *PaymentHandlers) Item(c *fiber.Ctx) (any, error) {
	info := "payment method item"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	item, err := h.paymentMethodService.Item(ctx, int64(id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	h.logger.Info("Handler", zap.Any("item", item))

	return httptools.NewItemResponse(dto.NewPaymentMethod(item), 0), nil
}

// Create создает новый метод платежа
//
//	@Summary		создание нового метода платежа
//	@Description	запрос на создание нового метода платежа
//	@ID				payment-method-create
//	@Tags 			PaymentMethod
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.PaymentMethodRequest	true	"payment method info"
//	@Success		200		{object}	dto.PaymentMethod			"Success"
//	@Failure		400		{object}	httptools.Response			"Bad request"
//	@Failure		404		{object}	httptools.Response			"Not found"
//	@Failure		500		{object}	httptools.Response			"Internal error"
//	@Router			/v1/payment/method	[put]
func (h *PaymentHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "payment method create"

	var req dto.PaymentMethodRequest
	if err := h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	if req.Name == "" {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	if req.Type == "" {
		code, errFinal := errors.Require(info, errors.New(errors.StatusInvalidArgumentError), req, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	data := req.ToModel()
	data.CreatedBy = 1

	item, err := h.paymentMethodService.Create(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	return httptools.NewItemResponse(dto.NewPaymentMethod(item), errors.NoError), nil
}

// Update обновляет информацию о методе платежа
//
//	@Summary		обновление метода платежа
//	@Description	запрос на обновление метода платежа
//	@ID				payment-method-update
//	@Tags 			PaymentMethod
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"payment method id"
//	@Param			req		body		dto.PaymentMethodRequest	true	"payment method info"
//	@Success		200		{object}	dto.PaymentMethod			"Success"
//	@Failure		400		{object}	httptools.Response			"Bad request"
//	@Failure		404		{object}	httptools.Response			"Not found"
//	@Failure		500		{object}	httptools.Response			"Internal error"
//	@Router			/v1/payment/method/{id}	[put]
func (h *PaymentHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "payment method update"

	paymentMethod, err := tools.GetItem[models.PaymentMethodOut](h.paymentMethodService, c)
	if err != nil {
		code, errFinal := errors.Require(info, err, paymentMethod, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	var req dto.PaymentMethodRequest
	if err = h.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, h.logger)
		return httptools.NewItemsResponse(dto.NewPaymentMethod, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	data := req.ConvertForUpdate(paymentMethod, 1)

	item, err := h.paymentMethodService.Update(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, item, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	return httptools.NewItemResponse(dto.NewPaymentMethod(item), errors.NoError), nil
}

// Delete помечает удалённым метод платежа
//
//	@Summary		обновляет информацию об удалении метода платежа
//	@Description	запрос обновление информации об удалении метода платежа
//	@ID				payment-method-delete
//	@Tags 			PaymentMethod
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"payment method id"
//	@Success		200		{object}	httptools.SuccessResponse	"Success"
//	@Failure		400		{object}	httptools.Response			"Bad request"
//	@Failure		404		{object}	httptools.Response			"Not found"
//	@Failure		500		{object}	httptools.Response			"Internal error"
//	@Router			/v1/payment/method/{id}	[delete]
func (h *PaymentHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "payment method delete"

	id, err := c.ParamsInt("id")
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), h.timeout)
	defer cancel()

	deletedBy := int64(1)

	deletedAt, err := h.paymentMethodService.Delete(ctx, models.ConvertToPaymentMethodDeleteIn(deletedBy, id))
	if err != nil {
		code, errFinal := errors.Require(info, err, id, h.logger)
		h.logger.Error("payment method delete error", zap.Int("status code", code), zap.Error(errFinal),
			zap.Int("id", id), zap.Int64("deleted by", deletedBy))
		return httptools.NewSuccessResponse(deletedAt != nil), errFinal
	}

	return httptools.NewSuccessResponse(deletedAt != nil), nil
}

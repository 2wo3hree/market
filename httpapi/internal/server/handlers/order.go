package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	pb "github.com/market/tools/order/grpc/gen"
	"github.com/market/tools/pkg/godecoder"
	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/clients/service/orders"
	dto "httpapi/internal/dto/order"
	"httpapi/internal/tools"
)

var orderErr = "order error не заполнен обязательный параметр"

// OrderHandlers handlers для взаимодействия с order api
type OrderHandlers struct {
	godecoder.Decoder
	orders.OrderServiceGRPC
	timeout time.Duration
	logger  *zap.Logger
}

func NewOrderHandlers(decoder godecoder.Decoder, client orders.OrderServiceGRPC, timeout time.Duration,
	logger *zap.Logger) *OrderHandlers {
	ts := timeout
	if ts.Seconds() == 0 {
		ts = tools.DefaultHandlersTimeout
	}
	return &OrderHandlers{
		Decoder:          decoder,
		OrderServiceGRPC: client,
		timeout:          ts,
		logger:           logger,
	}
}

// Search возвращает список заказов
//
//	@Summary		возвращает список  заказов
//	@Description	запрос на поиск  заказов
//	@ID				order-order-search
//	@Tags 			Orders
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.OrderSearchRequest			true	"request filter"
//	@Success		200		{object}	dto.OrdersResponse						"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/order/order/search	[post]
func (o *OrderHandlers) Search(c *fiber.Ctx) (any, error) {
	info := "order search catalog"
	req := &dto.OrderSearchRequest{}
	err := o.FiberDecode(c, &req)
	if err != nil {
		code, errFinal := errors.Require(info, err, req, o.logger)
		return httptools.NewItemsResponse(dto.NewOrder, nil, code), errFinal
	}

	ctx, cancel := context.WithTimeout(c.Context(), o.timeout)
	defer cancel()
	resp, err := o.SearchGrpc(ctx, dto.NewOrderSearch(req))
	if err != nil {
		code, errFinal := errors.Require(info, err, req, o.logger)
		return httptools.NewItemsResponse(dto.NewOrder, nil, code), errFinal
	}
	return httptools.NewItemsResponse(dto.NewOrder, resp.Data, len(resp.Data)), nil

}

// Item получение объекта заказа
//
//	@Summary		возвращает заказ по уникальному идентификатору
//	@Description	запрос на получение объекта заказа
//	@ID				order-order-item
//	@Tags 			Orders
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"order id"
//	@Success		200		{object}	dto.OrderResponse				"Success"
//	@Failure		400		{object}	httptools.Response				"Bad request"
//	@Failure		404		{object}	httptools.Response				"Not found"
//	@Failure		500		{object}	httptools.Response				"Internal error"
//	@Router			/v1/order/order/{id}	[get]
func (o *OrderHandlers) Item(c *fiber.Ctx) (any, error) {
	if o.OrderServiceGRPC == nil {
		log.Println("GRPC is nil")
	}
	info := "order item catalog"
	id := c.Params("id")
	if id == "" {
		return nil, fmt.Errorf("%s : requestNumber", orderErr)
	}
	ctx, cancel := context.WithTimeout(c.Context(), o.timeout)
	defer cancel()
	item, err := o.ItemGrpc(ctx, &pb.OrderSearchItem{ReqNumber: id})

	if err != nil {
		code, errFinal := errors.Require(info, err, id, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	o.logger.Info("Handler", zap.Any("item", item))
	return httptools.NewItemResponse(dto.NewOrder(item), 0), nil
}

// Update обновляет заказ
//
//	@Summary		обновляет заказ
//	@Description	запрос на обновление заказ
//	@ID				order-order-update
//	@Tags 			Orders
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"order id"
//	@Param			req		body		dto.OrderCrtUpdRequest				true	"order info"
//	@Success		200		{object}	dto.OrderResponse					"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/order/order/{id}	[put]
func (o *OrderHandlers) Update(c *fiber.Ctx) (any, error) {
	info := "update order catalog "
	var req *dto.OrderCrtUpdRequest
	id := c.Query("request_number")
	if id == "" {
		return nil, fmt.Errorf("%s [request_number] должен быть заполнен", orderErr)
	}
	if err := o.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	err := orderValidator(req)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(c.Context(), o.timeout)
	defer cancel()
	data := dto.UpdateReq(req)
	data.ReqNumber = id
	item, err := o.UpdateGrpc(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	return httptools.NewItemResponse(dto.NewOrder(item), errors.NoError), nil

}

// Create создает новый заказ
//
//	@Summary		создание заказа
//	@Description	запрос на создание нового заказа
//	@ID				order-order-create
//	@Tags 			Orders
//	@Accept			json
//	@Produce		json
//	@Param			req		body		dto.OrderCrtUpdRequest				true	"order info"
//	@Success		200		{object}	dto.OrderResponse					"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/order/order	[post]
func (o *OrderHandlers) Create(c *fiber.Ctx) (any, error) {
	info := "create order catalog "
	var req *dto.OrderCrtUpdRequest
	if err := o.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	err := orderValidator(req)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(c.Context(), o.timeout)
	defer cancel()
	data := dto.CrtReq(req)
	item, err := o.CreateGrpc(ctx, data)
	if err != nil {
		code, errFinal := errors.Require(info, err, data, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	return httptools.NewItemResponse(dto.NewOrder(item), errors.NoError), nil

}

// Delete удаляет заказ
//
//	@Summary		удаляет заказ
//	@Description	запрос на удаление заказ
//	@ID				order-order-delete
//	@Tags 			Orders
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"order id"
//	@Success		200		{object}	httptools.SuccessResponse			"Success"
//	@Failure		400		{object}	httptools.Response					"Bad request"
//	@Failure		404		{object}	httptools.Response					"Not found"
//	@Failure		500		{object}	httptools.Response					"Internal error"
//	@Router			/v1/order/order/{id}	[delete]
func (o *OrderHandlers) Delete(c *fiber.Ctx) (any, error) {
	info := "delete order catalog"
	reqNumber := c.Query("request_number")
	deleteBy := c.Query("userID")
	if reqNumber == "" {
		return nil, fmt.Errorf("%s : [request_number]", orderErr)
	}
	if deleteBy == "" {
		return nil, fmt.Errorf("%s : [userID]", orderErr)
	}
	deleteByINT, err := strconv.Atoi(deleteBy)
	if err != nil {
		if deleteBy == "" {
			return nil, fmt.Errorf("order error : [userID] ожидает значения int")
		}
	}
	ctx, cancel := context.WithTimeout(c.Context(), o.timeout)
	defer cancel()
	item, err := o.DeleteGrpc(ctx, &pb.OrderDeleteRequest{
		ReqNumber: reqNumber,
		UserID:    int32(deleteByINT),
	})
	if err != nil {
		code, errFinal := errors.Require(info, err, reqNumber, o.logger)
		o.logger.Error("category delete error", zap.Int("status code", code), zap.Error(errFinal),
			zap.String("id", reqNumber), zap.Int64("deleted by", int64(deleteByINT)))
		return httptools.NewSuccessResponse(item != nil), errFinal
	}
	return httptools.NewSuccessResponse(item != nil), nil

}

// =========================================
// OrderItem

func (o *OrderHandlers) AddOrderItem(c *fiber.Ctx) (any, error) {
	info := "add order item handler"
	var req = make([]*dto.OrderItem, 0)
	if err := o.FiberDecode(c, &req); err != nil {
		code, errFinal := errors.Require(info, err, req, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	if err := orderItemValidator(req); err != nil {
		return nil, err
	}
	var in = new(pb.OrderItemCreateRequest)
	b, err := json.Marshal(req)
	if err != nil {
		code, errFinal := errors.Require(info, err, req, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	err = json.Unmarshal(b, &in.CreateReq)
	ctx, cancel := context.WithTimeout(c.Context(), o.timeout)
	defer cancel()
	items, err := o.OrderServiceGRPC.CreateOrderItemGrpc(ctx, in)
	if err != nil {
		code, errFinal := errors.Require(info, err, items, o.logger)
		return httptools.NewItemResponse(nil, code), errFinal
	}
	return httptools.NewItemResponse(items, errors.NoError), nil

}

func orderItemValidator(items []*dto.OrderItem) error {
	fields := make([]string, 0)
	for elementNumber, item := range items {
		elementNumber += 1
		if item.Order_id == 0 {
			fields = append(fields, fmt.Sprintf("order_id (element:%d)", elementNumber))
		}
		if item.Unit_price == 0 {
			fields = append(fields, fmt.Sprintf("unit_price (element:%d)", elementNumber))
		}
		if item.Products_id == 0 {
			fields = append(fields, fmt.Sprintf("products_id (element:%d)", elementNumber))
		}
		if item.Status == "" {
			fields = append(fields, fmt.Sprintf("status (element:%d)", elementNumber))
		}
		if item.Quantity == 0 {
			fields = append(fields, fmt.Sprintf("qantity (element:%d)", elementNumber))
		}

	}
	if len(fields) != 0 {
		return fmt.Errorf("%s: %v", orderErr, fields)
	}
	return nil
}
func orderValidator(item *dto.OrderCrtUpdRequest) error {
	fields := make([]string, 0)
	if item.Store_id == 0 {
		fields = append(fields, "store_id")
	}
	if item.SuppliersId == 0 {
		fields = append(fields, "suppliers_id")
	}
	if item.WarehouseId == 0 {
		fields = append(fields, "warehouse_id")
	}
	if item.CreateBy == 0 {
		fields = append(fields, "create_by")
	}
	if len(fields) != 0 {
		return fmt.Errorf("%s: %v", orderErr, fields)
	}
	return nil
}

// HealthChecker health
func (o *OrderHandlers) HealthChecker(c *fiber.Ctx) (any, error) {
	info := "ping order service"

	ctx, cancel := context.WithTimeout(c.Context(), o.timeout)
	defer cancel()

	result, err := o.OrderServiceGRPC.HealthChecker(ctx, &pb.HealthRequest{})
	if err != nil {
		o.logger.Error(info, zap.Error(err))
		return false, err
	}

	return httptools.NewSuccessResponse(result.Ok), nil
}

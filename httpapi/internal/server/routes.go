package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"httpapi/internal/server/handlers"
	"httpapi/internal/server/handlers/supplier"
	_ "httpapi/swagger"
)

func addCatalogRoutesV1(router fiber.Router, response httptools.Responder, catalogHandlers *handlers.CatalogHandlers,
	healthHandlers *handlers.HealthHandlers, attributeHandlers *handlers.AttributeHandlers) {

	catalogGroup := router.Group("/category")
	catalogGroup.Add("POST", "/search", response.OutputJSONWrapper(catalogHandlers.Search))
	catalogGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Item))
	catalogGroup.Add("PUT", "", response.OutputJSONWrapper(catalogHandlers.Create))
	catalogGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Update))
	catalogGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingCatalogServer))

	attributeGroup := router.Group("/attribute")
	attributeGroup.Add("POST", "/search", response.OutputJSONWrapper(attributeHandlers.Search))
	attributeGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(attributeHandlers.Item))
	attributeGroup.Add("PUT", "", response.OutputJSONWrapper(attributeHandlers.Create))
	attributeGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(attributeHandlers.Update))
	attributeGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(attributeHandlers.Delete))
}

func addOrderRoutesV1(router fiber.Router, response httptools.Responder, orderHandlers *handlers.OrderHandlers) {

	orderGroup := router.Group("/order")
	orderGroup.Add("POST", "/search", response.OutputJSONWrapper(orderHandlers.Search))
	orderGroup.Add("GET", "/:id<string>", response.OutputJSONWrapper(orderHandlers.Item))
	orderGroup.Add("POST", "", response.OutputJSONWrapper(orderHandlers.Create))
	orderGroup.Add("PUT", "", response.OutputJSONWrapper(orderHandlers.Update))
	orderGroup.Add("DELETE", "", response.OutputJSONWrapper(orderHandlers.Delete))
	orderGroup.Add("POST", "/orderItem", response.OutputJSONWrapper(orderHandlers.AddOrderItem))
	orderGroup.Add("GET", "/ping", response.OutputJSONWrapper(orderHandlers.HealthChecker))
}

// addAuthRoutesV1 добавляем роутинг для версии auth API v1
func addAuthRoutesV1(router fiber.Router, response httptools.Responder, authHandlers *handlers.AuthHandlers,
	healthHandlers *handlers.HealthHandlers) {

	catalogGroup := router.Group("/user")
	catalogGroup.Add("POST", "/search", response.OutputJSONWrapper(authHandlers.Search))
	catalogGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(authHandlers.Item))
	catalogGroup.Add("PUT", "", response.OutputJSONWrapper(authHandlers.Create))
	catalogGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(authHandlers.Update))
	catalogGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(authHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingUserServer))
}

// addWarehouseRoutesV1 добавляем роутинг для версии catalog API v1
func addWarehouseRoutesV1(router fiber.Router, response httptools.Responder, warehouseHandlers *handlers.WarehouseHandlers,
	healthHandlers *handlers.HealthHandlers) {

	router.Add("POST", "/search", response.OutputJSONWrapper(warehouseHandlers.Search))
	router.Add("GET", "/:id<int>", response.OutputJSONWrapper(warehouseHandlers.Item))
	router.Add("PUT", "", response.OutputJSONWrapper(warehouseHandlers.Create))
	router.Add("PUT", "/:id<int>", response.OutputJSONWrapper(warehouseHandlers.Update))
	router.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(warehouseHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingWarehouseServer))
}

func addSupplierRoutesV1(router fiber.Router, response httptools.Responder, supplierHandlers *supplier.SupplierHandlers,
	healthHandlers *supplier.SupplierHealthHandlers) {

	supplierGroup := router.Group("")
	supplierGroup.Add("POST", "/search", response.OutputJSONWrapper(supplierHandlers.Search))
	supplierGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Item))
	supplierGroup.Add("PUT", "", response.OutputJSONWrapper(supplierHandlers.Create))
	supplierGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Update))
	supplierGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingSupplierServer))
}

// addStoreRoutesV1 добавляем роутинг для версии store API v1
func addStoreRoutesV1(router fiber.Router, response httptools.Responder, storeHandlers *handlers.StoreHandlers,
	healthHandlers *handlers.HealthHandlers) {

	router.Add("POST", "/search", response.OutputJSONWrapper(storeHandlers.Search))
	router.Add("GET", "/:id<int>", response.OutputJSONWrapper(storeHandlers.Item))
	router.Add("PUT", "", response.OutputJSONWrapper(storeHandlers.Create))
	router.Add("PUT", "/:id<int>", response.OutputJSONWrapper(storeHandlers.Update))
	router.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(storeHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingUserServer))
}

// addPaymentRoutesV1 добавляем роутинг для версии payment API v1
func addPaymentRoutesV1(router fiber.Router, response httptools.Responder, paymentHandlers *handlers.PaymentHandlers) {

	paymentGroup := router.Group("/method")
	paymentGroup.Add("POST", "/search", response.OutputJSONWrapper(paymentHandlers.Search))
	paymentGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(paymentHandlers.Item))
	paymentGroup.Add("PUT", "", response.OutputJSONWrapper(paymentHandlers.Create))
	paymentGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(paymentHandlers.Update))
	paymentGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(paymentHandlers.Delete))
}

// addSwaggerRoute добавляет роут для Swagger UI
func addSwaggerRoute(router fiber.Router) {
	router.Get("/swagger/*", fiberSwagger.WrapHandler)
}

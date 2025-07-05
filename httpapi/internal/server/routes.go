package server

import (
//	"httpapi/internal/server/handlers"
	_ "httpapi/swagger"

	"github.com/gofiber/fiber/v2"

	// fiberSwagger "github.com/swaggo/fiber-swagger"

	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"


	"httpapi/internal/server/handlers"
)

// addCatalogRoutesV1 добавляем роутинг для версии catalog API v1
func addCatalogRoutesV1(router fiber.Router, response httptools.Responder, catalogHandlers *handlers.CatalogHandlers,
	healthHandlers *handlers.HealthHandlers) {

	router.Get("/swagger/*", fiberSwagger.WrapHandler)

	catalogGroup := router.Group("/category")
	catalogGroup.Add("POST", "/search", response.OutputJSONWrapper(catalogHandlers.Search))
	catalogGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Item))
	catalogGroup.Add("PUT", "", response.OutputJSONWrapper(catalogHandlers.Create))
	catalogGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Update))
	catalogGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingCatalogServer))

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

	// Если мы добавляем эту строку, то получается некорректный путь для ручек, а именно следующего вида:
	// "v1/warehouse/warehouse", т.к. в server.go уже есть group
	//warehouseGroup := router.Group("/warehouse")
	router.Add("POST", "/search", response.OutputJSONWrapper(warehouseHandlers.Search))
	router.Add("GET", "/:id<int>", response.OutputJSONWrapper(warehouseHandlers.Item))
	// TODO: POST сделать для создания объекта (?)
	router.Add("PUT", "", response.OutputJSONWrapper(warehouseHandlers.Create))
	router.Add("PUT", "/:id<int>", response.OutputJSONWrapper(warehouseHandlers.Update))
	router.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(warehouseHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingWarehouseServer))
}

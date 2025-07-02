package server

import (
	"httpapi/internal/server/handlers"
	_ "httpapi/swagger"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"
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

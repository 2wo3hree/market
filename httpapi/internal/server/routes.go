package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"httpapi/internal/server/handlers"
	_ "httpapi/swagger" // импорт сгенерированной swagger документации
)

// addCatalogRoutesV1 добавляем роутинг для версии catalog API v1
func addCatalogRoutesV1(router fiber.Router, response httptools.Responder, catalogHandlers *handlers.CatalogHandlers,
	healthHandlers *handlers.HealthHandlers) {

	catalogGroup := router.Group("/category")
	catalogGroup.Add("POST", "/search", response.OutputJSONWrapper(catalogHandlers.Search))
	catalogGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Item))
	catalogGroup.Add("PUT", "", response.OutputJSONWrapper(catalogHandlers.Create))
	catalogGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Update))
	catalogGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingCatalogServer))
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

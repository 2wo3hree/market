package server

import (
	"github.com/gofiber/fiber/v2"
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

// addSupplierRoutesV1 добавляем роутинг для версии supplier API v1
func addSupplierRoutesV1(router fiber.Router, response httptools.Responder, supplierHandlers *handlers.SupplierHandlers,
	healthHandlers *handlers.HealthHandlers) {

	router.Get("/swagger/*", fiberSwagger.WrapHandler)

	supplierGroup := router.Group("/suppliers") // TODO - ask and check the TZ
	supplierGroup.Add("POST", "/search", response.OutputJSONWrapper(supplierHandlers.Search))
	supplierGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Item))
	supplierGroup.Add("PUT", "", response.OutputJSONWrapper(supplierHandlers.Create))
	supplierGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Update))
	supplierGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingSupplierServer))
}

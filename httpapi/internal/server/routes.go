package server

import (
	"github.com/gofiber/fiber/v2"

	// fiberSwagger "github.com/swaggo/fiber-swagger"

	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/server/handlers"
)

// addCatalogRoutesV1 добавляем роутинг для версии catalog API v1
func addCatalogRoutesV1(router fiber.Router, response httptools.Responder, catalogHandlers *handlers.CatalogHandlers,
	healthHandlers *handlers.HealthHandlers) {

	// router.Get("/swagger/*", fiberSwagger.WrapHandler)

	catalogGroup := router.Group("/category")
	catalogGroup.Add("POST", "/search", response.OutputJSONWrapper(catalogHandlers.Search))
	catalogGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Item))
	catalogGroup.Add("PUT", "", response.OutputJSONWrapper(catalogHandlers.Create))
	catalogGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Update))
	catalogGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(catalogHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingCatalogServer))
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

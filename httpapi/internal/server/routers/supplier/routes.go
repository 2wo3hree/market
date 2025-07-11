package supplier

import (
	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	handlers "httpapi/internal/server/handlers/supplier"
)

// AddSupplierRoutesV1 добавляем роутинг для версии supplier API v1
func AddSupplierRoutesV1(router fiber.Router, response httptools.Responder, supplierHandlers *handlers.SupplierHandlers,
	healthHandlers *handlers.SupplierHealthHandlers) {

	router.Get("/swagger/*", fiberSwagger.WrapHandler)

	supplierGroup := router.Group("/suppliers")
	supplierGroup.Add("POST", "/search", response.OutputJSONWrapper(supplierHandlers.Search))
	supplierGroup.Add("GET", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Item))
	supplierGroup.Add("PUT", "", response.OutputJSONWrapper(supplierHandlers.Create))
	supplierGroup.Add("PUT", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Update))
	supplierGroup.Add("DELETE", "/:id<int>", response.OutputJSONWrapper(supplierHandlers.Delete))

	healthGroup := router.Group("/ping")
	healthGroup.Add("GET", "", response.OutputJSONWrapper(healthHandlers.PingSupplierServer))
}

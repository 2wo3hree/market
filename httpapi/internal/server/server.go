package server

import (
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"httpapi/internal/config"
	"httpapi/internal/server/handlers"
	"httpapi/internal/server/handlers/supplier"
	"httpapi/internal/server/middleware"
	_ "httpapi/swagger"
)

// NewHttpServer конструктор сущности для запуска
func NewHttpServer(cfg config.Config, logger *zap.Logger) *fiber.App {
	app := fiber.New(fiber.Config{
		ReadTimeout:       cfg.HttpApiServerConfig.HttpReadTimeout,
		WriteTimeout:      cfg.HttpApiServerConfig.HttpWriteTimeout,
		IdleTimeout:       cfg.HttpApiServerConfig.HttpIdleTimeout,
		ReadBufferSize:    1024 * 1024 * 10,
		CaseSensitive:     true,
		StrictRouting:     false,
		ServerHeader:      "http-api server",
		AppName:           cfg.AppName,
		StreamRequestBody: true,
	})

	// // Recovery FIRST
	// app.Use(recover.New())

	// // Then logger
	// app.Use(logger.New())

	logger.Info("http server started", zap.String("host", cfg.HttpApiServerConfig.ServerHost),
		zap.String("port", cfg.HttpApiServerConfig.ServerPort))

	// Вынесем в конструктор:
	app.Use(middleware.Logging(logger))
	//router := app.Use(recover.New())

	return app
}

// AddCatalogApiRoutes добавляет роуты к внутреннему серверу catalog
func AddCatalogApiRoutes(app *fiber.App, response *httptools.Responder, catalogHandlers *handlers.CatalogHandlers,
	healthHandlers *handlers.HealthHandlers, attributeHandlers *handlers.AttributeHandlers) {

	// версия Catalog API v1
	catalogRouterV1 := app.Group("/v1/catalog/")
	addCatalogRoutesV1(catalogRouterV1, *response, catalogHandlers, healthHandlers, attributeHandlers)
}
func AddOrderApiRoutes(app *fiber.App, response *httptools.Responder, orderHandlers *handlers.OrderHandlers,
	logger *zap.Logger) {

	// верси Order API v1
	orserRouterV1 := app.Group("/v1/order/")
	addOrderRoutesV1(orserRouterV1, *response, orderHandlers)
}

// AddAuthApiRoutes добавляет роуты к внутреннему серверу auth
func AddAuthApiRoutes(app *fiber.App, response *httptools.Responder, authHandlers *handlers.AuthHandlers,
	healthHandlers *handlers.HealthHandlers) {

	// верси Auth API v1
	authRouterV1 := app.Group("/v1/auth/")
	addAuthRoutesV1(authRouterV1, *response, authHandlers, healthHandlers)
}

func AddSwaggerRoute(app *fiber.App) {
	app.Get("v1/swagger/*", fiberSwagger.WrapHandler)
}

// AddWarehouseApiRoutes добавляет роуты к внутреннему серверу warehouse
func AddWarehouseApiRoutes(app *fiber.App, response *httptools.Responder, warehouseHandlers *handlers.WarehouseHandlers,
	healthHandlers *handlers.HealthHandlers) {

	warehouseRouterV1 := app.Group("/v1/warehouse/")
	addWarehouseRoutesV1(warehouseRouterV1, *response, warehouseHandlers, healthHandlers)
}

// AddSupplierApiRoutes добавляет роуты к внутреннему серверу supplier
func AddSupplierApiRoutes(app *fiber.App, response *httptools.Responder, supplierHandlers *supplier.SupplierHandlers,
	healthHandlers *supplier.SupplierHealthHandlers, logger *zap.Logger) {

	// верси Supplier API v1
	supplierRouterV1 := app.Group("/v1/supplier/")
	addSupplierRoutesV1(supplierRouterV1, *response, supplierHandlers, healthHandlers)
}

// AddStoreApiRoutes добавляет роуты к внутреннему серверу store
func AddStoreApiRoutes(app *fiber.App, response *httptools.Responder, storeHandlers *handlers.StoreHandlers,
	healthHandlers *handlers.HealthHandlers) {

	// версия Store API v1
	storeRouterV1 := app.Group("/v1/store/")
	addStoreRoutesV1(storeRouterV1, *response, storeHandlers, healthHandlers)
}

// AddPaymentApiRoutes добавляет роуты к внутреннему серверу payment
func AddPaymentApiRoutes(app *fiber.App, response *httptools.Responder, paymentHandlers *handlers.PaymentHandlers, logger *zap.Logger) {

	// общий роутер для сервера
	router := app.Use(middleware.Logging(logger))

	// добавляем Swagger UI
	addSwaggerRoute(router)

	// версия Payment API v1
	paymentRouterV1 := router.Group("/v1/payment/")
	addPaymentRoutesV1(paymentRouterV1, *response, paymentHandlers)
}

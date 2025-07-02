package server

import (
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"httpapi/internal/config"
	"httpapi/internal/server/handlers"
	handlersSupplier "httpapi/internal/server/handlers/supplier"
	"httpapi/internal/server/middleware"
	"httpapi/internal/server/routers/supplier"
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

	logger.Info("http server started", zap.String("host", cfg.HttpApiServerConfig.ServerHost),
		zap.String("port", cfg.HttpApiServerConfig.ServerPort))

	return app
}

// AddCatalogApiRoutes добавляет роуты к внутреннему серверу catalog
func AddCatalogApiRoutes(app *fiber.App, response *httptools.Responder, catalogHandlers *handlers.CatalogHandlers,
	healthHandlers *handlers.HealthHandlers, logger *zap.Logger) {

	// общий роутер для сервера
	//router := app.Use(recover.New())
	router := app.Use(middleware.Logging(logger))

	// верси Catalog API v1
	catalogRouterV1 := router.Group("/v1/catalog/")
	addCatalogRoutesV1(catalogRouterV1, *response, catalogHandlers, healthHandlers)
}

// AddSupplierApiRoutes добавляет роуты к внутреннему серверу supplier
// TODO: ADD SupplierHandlers or check
func AddSupplierApiRoutes(app *fiber.App, response *httptools.Responder, supplierHandlers *handlersSupplier.SupplierHandlers,
	healthHandlers *handlersSupplier.SupplierHealthHandlers, logger *zap.Logger) {

	// общий роутер для сервера
	//router := app.Use(recover.New())
	router := app.Use(middleware.Logging(logger))

	// верси Supplier API v1
	supplierRouterV1 := router.Group("/v1/supplier/")
	supplier.AddSupplierRoutesV1(supplierRouterV1, *response, supplierHandlers, healthHandlers)
}

func AddSwaggerRoute(app *fiber.App, logger *zap.Logger) {
	app.Get("/swagger/*", fiberSwagger.WrapHandler)
}

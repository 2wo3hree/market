package server

import (
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/market/tools/pkg/httptools"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"httpapi/internal/config"
	"httpapi/internal/server/handlers"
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

	logger.Info("http server started", zap.String("host", cfg.HttpApiServerConfig.ServerHost),
		zap.String("port", cfg.HttpApiServerConfig.ServerPort))

	// Вынесем в конструктор, т.к. если инициализировать в каждом отдельном API сервиса
	// то происходит повторение отображений записей в логах
	app.Use(middleware.Logging(logger))

	return app
}

// AddCatalogApiRoutes добавляет роуты к внутреннему серверу catalog
func AddCatalogApiRoutes(app *fiber.App, response *httptools.Responder, catalogHandlers *handlers.CatalogHandlers,
	healthHandlers *handlers.HealthHandlers, attributeHandlers *handlers.AttributeHandlers) {

	// общий роутер для сервера
	//router := app.Use(recover.New())
	//router := app.Use(middleware.Logging(logger))

	// версия Catalog API v1
	catalogRouterV1 := app.Group("/v1/catalog/")
	addCatalogRoutesV1(catalogRouterV1, *response, catalogHandlers, healthHandlers, attributeHandlers)
}
func AddOrderApiRoutes(app *fiber.App, response *httptools.Responder, orderHandlers *handlers.OrderHandlers,
	logger *zap.Logger) {

	// общий роутер для сервера
	//router := app.Use(recover.New())
	router := app.Use(middleware.Logging(logger))

	// верси Catalog API v1
	catalogRouterV1 := router.Group("/v1/order/")
	addOrderRoutesV1(catalogRouterV1, *response, orderHandlers)
	}

// AddAuthApiRoutes добавляет роуты к внутреннему серверу auth
func AddAuthApiRoutes(app *fiber.App, response *httptools.Responder, authHandlers *handlers.AuthHandlers,
	healthHandlers *handlers.HealthHandlers) {

	// верси Auth API v1
	authRouterV1 := app.Group("/v1/auth/")
	addAuthRoutesV1(authRouterV1, *response, authHandlers, healthHandlers)
}

func AddSwaggerRoute(app *fiber.App) {
	app.Get("/swagger/*", fiberSwagger.WrapHandler)
}

// AddWarehouseApiRoutes добавляет роуты к внутреннему серверу warehouse
func AddWarehouseApiRoutes(app *fiber.App, response *httptools.Responder, warehouseHandlers *handlers.WarehouseHandlers,
	healthHandlers *handlers.HealthHandlers) {

	warehouseRouterV1 := app.Group("/v1/warehouse")
	addWarehouseRoutesV1(warehouseRouterV1, *response, warehouseHandlers, healthHandlers)
}

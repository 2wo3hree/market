package server

import (
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "httpapi/swagger"

	"github.com/market/tools/pkg/httptools"

	"httpapi/internal/config"
	"httpapi/internal/server/handlers"
	"httpapi/internal/server/middleware"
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

// AddAuthApiRoutes добавляет роуты к внутреннему серверу auth
func AddAuthApiRoutes(app *fiber.App, response *httptools.Responder, authHandlers *handlers.AuthHandlers,
	healthHandlers *handlers.HealthHandlers, logger *zap.Logger) {

	// общий роутер для сервера
	//router := app.Use(recover.New())
	router := app.Use(middleware.Logging(logger))

	// верси Auth API v1
	authRouterV1 := router.Group("/v1/auth/")
	addAuthRoutesV1(authRouterV1, *response, authHandlers, healthHandlers)
}

func AddSwaggerRoute(app *fiber.App, logger *zap.Logger) {
	router := app.Use(middleware.Logging(logger))
	router.Get("/swagger/*", fiberSwagger.WrapHandler)
}

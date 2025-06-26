// Market System HTTP API
//
//	@title			Market System API
//	@version		1.0
//	@description	HTTP API для Market System - микросервисной системы интернет-магазина
//	@termsOfService	http://swagger.io/terms/
//
//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io
//
//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT
//
//	@host		127.0.0.1:8080
//	@BasePath	/
//	@schemes	http
//
//	@securityDefinitions.basic	BasicAuth
//
//	@externalDocs.description	OpenAPI
//	@externalDocs.url			https://swagger.io/resources/open-api/
package main

import (
	"fmt"
	"log"
	"os"
	"sync"

	jsoniter "github.com/json-iterator/go"
	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/godecoder"
	"github.com/market/tools/pkg/httptools"
	"go.uber.org/zap"

	"httpapi/internal/clients"
	"httpapi/internal/config"
	logs "httpapi/internal/logger"
	"httpapi/internal/server"
	"httpapi/internal/server/handlers"
)

func main() {
	// инициализация конфига
	var cfg config.Config
	if err := configcore.Load(&cfg, ""); err != nil {
		log.Panic("Can't load config file", err)
	}

	// Создаем логгер
	logger := logs.NewLogger(cfg, os.Stdout)

	// инициализация rpc/grpc клиентов к сервисам
	servicesClients := clients.NewServicesClients()
	wg := &sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()

		// set rpc/grpc client
		catalogClient, healthClient, err := clients.SetCatalogClient(cfg.CatalogServiceConfig, logger)
		if err != nil {
			logger.Warn("Can't connect to catalog server, catalog routes will be disabled",
				zap.Error(err))
			return
		}

		servicesClients.SetCatalogService(catalogClient)
		servicesClients.SetHealthService(healthClient)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		// set payment client
		paymentClient, err := clients.SetPaymentClient(cfg.PaymentServiceConfig, logger)
		if err != nil {
			logger.Warn("Can't connect to payment server, payment routes will be disabled",
				zap.Error(err))
			return
		}

		servicesClients.SetPaymentMethodService(paymentClient)
	}()
	wg.Wait()

	// инициализация responder
	decoder := godecoder.NewDecoder(jsoniter.Config{
		EscapeHTML:             true,
		SortMapKeys:            true,
		ValidateJsonRawMessage: true,
		DisallowUnknownFields:  true,
	})
	responder := httptools.NewRespond(logger, decoder)

	// инициализация handlers
	timeoutWrite := cfg.CatalogServiceConfig.HttpWriteTimeout

	// инициализация payment service и handlers
	paymentHandler := handlers.NewPaymentHandlers(decoder, servicesClients.GetPaymentMethodService(), timeoutWrite, logger)

	// инициализация http сервера
	webServer := server.NewHttpServer(cfg, logger)

	// добавляем роуты для экземпляра сервера
	if servicesClients.GetCatalogService() != nil {
		catalogHandler := handlers.NewCatalogHandlers(decoder, servicesClients.GetCatalogService(), timeoutWrite, logger)
		healthHandler := handlers.NewHealthHandlers(servicesClients.GetHealthService(), timeoutWrite, logger)
		server.AddCatalogApiRoutes(webServer, &responder, catalogHandler, healthHandler, logger)
	}
	server.AddPaymentApiRoutes(webServer, &responder, paymentHandler, logger)

	// запуск публичного web-сервера
	addr := fmt.Sprintf("%s:%s", cfg.HttpApiServerConfig.ServerHost, cfg.HttpApiServerConfig.ServerPort)
	if err := webServer.Listen(addr); err != nil {
		log.Panic(err)
	}
}

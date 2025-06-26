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

		// set rpc/grpc client for catalog
		catalogClient, healthClient, err := clients.SetCatalogClient(cfg.CatalogServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect catalog server", err)
		}

		servicesClients.SetCatalogService(catalogClient)
		servicesClients.SetHealthService(healthClient)

		// set rpc/grpc client for supplier
		supplierClient, supplierHealthClient, err := clients.SetSupplierClient(cfg.SupplierServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect supplier server", err)
		}

		servicesClients.SetSupplierService(supplierClient)
		servicesClients.SetSupplierHealthService(supplierHealthClient)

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
	
	catalogHandler := handlers.NewCatalogHandlers(
		decoder, 
		servicesClients.GetCatalogService(), 
		timeoutWrite, 
		logger,
	)

	supplierHandler := handlers.NewSupplierHandlers(
		decoder, 
		servicesClients.GetSupplierService(), 
		timeoutWrite, 
		logger,
	)

	healthHandler := handlers.NewHealthHandlers(
		servicesClients.GetHealthService(),
		servicesClients.GetSupplierHealthService(),  
		timeoutWrite, 
		logger,
	)

	// инициализация http сервера
	webServer := server.NewHttpServer(cfg, logger)

	// добавляем роуты для экземпляра сервера
	server.AddSwaggerRoute(webServer, logger)
	
	server.AddCatalogApiRoutes(
		webServer, 
		&responder, 
		catalogHandler, 
		healthHandler, 
		logger,
	)

	server.AddSupplierApiRoutes(
		webServer, 
		&responder, 
		supplierHandler, 
		healthHandler, 
		logger,
	)

	// запуск публичного web-сервера
	addr := fmt.Sprintf(
		"%s:%s", 
		cfg.HttpApiServerConfig.ServerHost, 
		cfg.HttpApiServerConfig.ServerPort,
	)
	if err := webServer.Listen(addr); err != nil {
		log.Panic(err)
	}
}

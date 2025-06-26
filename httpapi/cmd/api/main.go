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
		// set rpc client
		catalogClient, healthClient, err := clients.SetCatalogClient(cfg.CatalogServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect catalog server", err)
		}

		servicesClients.SetCatalogService(catalogClient)
		servicesClients.SetHealthService(healthClient)

		warehouseClient, healthClientWarehouse, err := clients.SetWarehouseClient(cfg.WarehouseServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect warehouse server", err)
		}

		servicesClients.SetWarehouseService(warehouseClient)
		servicesClients.SetHealthServiceW(healthClientWarehouse)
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
	// инициализация catalog handlers
	catalogHandler := handlers.NewCatalogHandlers(decoder, servicesClients.GetCatalogService(), timeoutWrite, logger)
	healthHandler := handlers.NewHealthHandlers(servicesClients.GetHealthService(), servicesClients.GetHealthServiceW(), timeoutWrite, logger)
	// инициализация warehouse handlers
	warehouseHandler := handlers.NewWarehouseHandlers(decoder, servicesClients.GetWarehouseService(), timeoutWrite, logger)

	// инициализация http сервера
	webServer := server.NewHttpServer(cfg, logger)

	// добавляем роуты для экземпляра сервера
	server.AddCatalogApiRoutes(webServer, &responder, catalogHandler, healthHandler)
	server.AddSwaggerRoute(webServer)
	server.AddWarehouseApiRoutes(webServer, &responder, warehouseHandler, healthHandler)

	// запуск публичного web-сервера
	addr := fmt.Sprintf("%s:%s", cfg.HttpApiServerConfig.ServerHost, cfg.HttpApiServerConfig.ServerPort)
	if err := webServer.Listen(addr); err != nil {
		log.Panic(err)
	}
}

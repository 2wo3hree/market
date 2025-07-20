package main

import (
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/go-playground/validator/v10"
	jsoniter "github.com/json-iterator/go"
	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/godecoder"
	"github.com/market/tools/pkg/httptools"
	"go.uber.org/zap"

	"httpapi/internal/clients"
	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/config"
	logs "httpapi/internal/logger"
	"httpapi/internal/server"
	"httpapi/internal/server/handlers"
	handlersSupplier "httpapi/internal/server/handlers/supplier"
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

	wg.Add(6)
	go func() {
		defer wg.Done()

		// set rpc/grpc client for catalog
		catalogClient, healthClient, err := clients.SetCatalogClient(cfg.CatalogServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect catalog server", err)
		}
		servicesClients.SetCatalogService(catalogClient)
		servicesClients.SetHealthService(healthClient)

		// Инициализация AttributeServices
		if rpcClient, ok := catalogClient.(*catalog.CatalogCategoryClient); ok {
			attrClient := catalog.NewAttributeClient(rpcClient.Client)
			servicesClients.SetAttributeService(attrClient)
		}
	}()

	go func() {
		defer wg.Done()

		authClient, authHealthClient, err := clients.SetAuthClient(cfg.AuthServiceConfig, logger)
		if err != nil {
			log.Panic("can't start rpc/grpc clients for connect auth server", err)
		}

		servicesClients.SetAuthService(authClient)
		servicesClients.SetAuthHealthService(authHealthClient)
	}()

	go func() {
		defer wg.Done()

		warehouseClient, healthClientWarehouse, err := clients.SetWarehouseClient(cfg.WarehouseServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect warehouse server", err)
		}

		servicesClients.SetWarehouseService(warehouseClient)
		servicesClients.SetHealthServiceW(healthClientWarehouse)

	}()

	go func() {
		defer wg.Done()

		logger.Info("Supplier connection config",
			zap.String("host", cfg.SupplierServiceConfig.ServerHost),
			zap.String("port", cfg.SupplierServiceConfig.ServerPort),
			zap.String("type", cfg.SupplierServiceConfig.ServerType))

		// set rpc/grpc client for supplier
		supplierClient, supplierHealthClient, err := clients.SetSupplierClient(cfg.SupplierServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect supplier server", err)
		}

		servicesClients.SetSupplierService(supplierClient)
		servicesClients.SetSupplierHealthService(supplierHealthClient)
	}()

	go func() {
		defer wg.Done()

		// set rpc/grpc client
		orderClient, err := clients.SetOrderClient(cfg.OrderServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect catalog server", err)
		}
		servicesClients.SetOrderService(orderClient)
	}()

	go func() {
		defer wg.Done()

		// set rpc/grpc client for store
		storeClient, storeHealthClient, err := clients.SetStoreClient(cfg.StoreServiceConfig, logger)
		if err != nil {
			log.Panic("Can't start rpc/grpc clients for connect store server", err)
		}

		servicesClients.SetStoreService(storeClient)
		servicesClients.SetStoreHealthService(storeHealthClient)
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

	validator := validator.New(validator.WithRequiredStructEnabled())

	// инициализация handlers
	timeoutWrite := cfg.CatalogServiceConfig.HttpWriteTimeout
	catalogHandler := handlers.NewCatalogHandlers(decoder, servicesClients.GetCatalogService(), timeoutWrite, logger)
	attributeHandler := handlers.NewAttributeHandlers(decoder, servicesClients.GetAttributeService(), timeoutWrite, logger)
	healthHandler := handlers.NewHealthHandlers(servicesClients.GetHealthService(), servicesClients.GetAuthHealthService(),
		servicesClients.GetHealthServiceW(), servicesClients.GetStoreHealthService(), timeoutWrite, logger)
	orderHandler := handlers.NewOrderHandlers(decoder, servicesClients.GetOrderService(), timeoutWrite, logger)

	supplierHandler := handlersSupplier.NewSupplierHandlers(
		decoder,
		servicesClients.GetSupplierService(),
		timeoutWrite,
		logger,
	)

	authHandler := handlers.NewAuthHandlers(decoder, servicesClients.GetAuthService(), timeoutWrite, logger, validator)
	// инициализация warehouse handlers
	warehouseHandler := handlers.NewWarehouseHandlers(decoder, servicesClients.GetWarehouseService(), timeoutWrite, logger)
	// инициализация store handlers
	storeHandler := handlers.NewStoreHandlers(decoder, servicesClients.GetStoreService(), timeoutWrite, logger)

	// Create supplier health handler
	supplierHealthHandler := handlersSupplier.NewSupplierHealthHandlers(
		servicesClients.GetSupplierHealthService(),
		timeoutWrite,
		logger,
	)

	// инициализация http сервера
	webServer := server.NewHttpServer(cfg, logger)

	// добавляем роуты для экземпляра сервера
	server.AddCatalogApiRoutes(webServer, &responder, catalogHandler, healthHandler, attributeHandler)
	server.AddOrderApiRoutes(webServer, &responder, orderHandler, logger)
	server.AddSwaggerRoute(webServer)
	// supplier api routes
	server.AddSupplierApiRoutes(
		webServer,
		&responder,
		supplierHandler,
		supplierHealthHandler,
		logger,
	)
	server.AddAuthApiRoutes(webServer, &responder, authHandler, healthHandler)
	server.AddWarehouseApiRoutes(webServer, &responder, warehouseHandler, healthHandler)
	server.AddStoreApiRoutes(webServer, &responder, storeHandler, healthHandler)

	// запуск публичного web-сервера
	addr := fmt.Sprintf("%s:%s", cfg.HttpApiServerConfig.ServerHost, cfg.HttpApiServerConfig.ServerPort)
	if err := webServer.Listen(addr); err != nil {
		log.Panic(err)
	}
}

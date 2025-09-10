package config

import (
	"time"

	"github.com/market/tools/pkg/configcore"
)

// Config конфигурация сервиса каталога и аутентификации
type Config struct {
	AppName             string `envconfig:"APP_NAME"`
	AppDebug            bool   `envconfig:"APP_DEBUG"`
	HttpApiServerConfig configcore.ServerConfig

	CatalogServiceConfig   CatalogServiceConfig
	OrderServiceConfig     OrderServiceConfig
	AuthServiceConfig      AuthServiceConfig
	WarehouseServiceConfig WarehouseServiceConfig
	SupplierServiceConfig  SupplierServiceConfig
	StoreServiceConfig     StoreServiceConfig
	PaymentServiceConfig   PaymentServiceConfig

	LogLevel              string `envconfig:"LOG_LEVEL" default:"info"`
	ObservabilitySettings configcore.Observer
}

type CatalogServiceConfig struct {
	ServerHost       string        `envconfig:"CATALOG_SERVER_HOST"`
	ServerPort       string        `envconfig:"CATALOG_SERVER_PORT"`
	ServerType       string        `envconfig:"CATALOG_SERVER_TYPE" default:"grpc"`
	HttpReadTimeout  time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"5s"`
	HttpWriteTimeout time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
	HttpIdleTimeout  time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"1000s"`
}

type PaymentServiceConfig struct {
	ServerHost string `envconfig:"PAYMENT_SERVER_HOST"`
	ServerPort string `envconfig:"PAYMENT_SERVER_PORT"`
	ServerType string `envconfig:"PAYMENT_SERVER_TYPE" default:"grpc"`
}

type OrderServiceConfig struct {
	ServerHost string `envconfig:"ORDER_SERVER_HOST"`
	ServerPort string `envconfig:"ORDER_SERVER_PORT"`
	ServerType string `envconfig:"ORDER_SERVER_TYPE" default:"grpc"`
}

type AuthServiceConfig struct {
	ServerHost       string        `envconfig:"AUTH_SERVER_HOST"`
	ServerPort       string        `envconfig:"AUTH_SERVER_PORT"`
	ServerType       string        `envconfig:"AUTH_SERVER_TYPE" default:"rpc"`
	HttpReadTimeout  time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"5s"`
	HttpWriteTimeout time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
	HttpIdleTimeout  time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"1000s"`
}

type WarehouseServiceConfig struct {
	ServerHost       string        `envconfig:"WAREHOUSE_SERVER_HOST"`
	ServerPort       string        `envconfig:"WAREHOUSE_SERVER_PORT"`
	ServerType       string        `envconfig:"WAREHOUSE_SERVER_TYPE" default:"rpc"`
	HttpReadTimeout  time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"5s"`
	HttpWriteTimeout time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
	HttpIdleTimeout  time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"1000s"`
}

type StoreServiceConfig struct {
	ServerHost       string        `envconfig:"STORE_SERVER_HOST"`
	ServerPort       string        `envconfig:"STORE_SERVER_PORT"`
	ServerType       string        `envconfig:"STORE_SERVER_TYPE" default:"grpc"`
	HttpReadTimeout  time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"5s"`
	HttpWriteTimeout time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
	HttpIdleTimeout  time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"1000s"`
}

type SupplierServiceConfig struct {
	ServerHost       string        `envconfig:"SUPPLIER_SERVER_HOST" default:"supplier"`
	ServerPort       string        `envconfig:"SUPPLIER_SERVER_PORT" default:"9542"`
	ServerType       string        `envconfig:"SUPPLIER_SERVER_TYPE" default:"rpc"`
	HttpReadTimeout  time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"5s"`
	HttpWriteTimeout time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
	HttpIdleTimeout  time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"1000s"`
}

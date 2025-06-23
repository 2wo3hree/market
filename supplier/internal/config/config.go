package config

import "github.com/market/tools/pkg/configcore"

// Config конфигурация сервиса supplier
type Config struct {
	AppName               string `envconfig:"APP_NAME"`
	AppDebug              bool   `envconfig:"APP_DEBUG"`
	SupplierServerConfig  configcore.ServerConfig
	DatabaseURI           string `envconfig:"DATABASE_URI"`
	LogLevel              string `envconfig:"LOG_LEVEL" default:"info"`
	ObservabilitySettings configcore.Observer
	// KafkaBrokers 		  string `envconfig:"KAFKA_BROKERS"`
}

package config

import (
	"fmt"
	"time"
)

// Config основной конфиг для payment service
type Config struct {
	AppName              string               `envconfig:"APP_NAME" default:"payment-service"`
	PaymentServiceConfig PaymentServiceConfig `envconfig:"PAYMENT"`
	DatabaseConfig       DatabaseConfig       `envconfig:"PAYMENT_DB"`
}

// PaymentServiceConfig конфиг для payment service
type PaymentServiceConfig struct {
	GRPCPort         string        `envconfig:"GRPC_PORT" default:"50053"`
	GRPCHost         string        `envconfig:"GRPC_HOST" default:"0.0.0.0"`
	GRPCReadTimeout  time.Duration `envconfig:"GRPC_READ_TIMEOUT" default:"5s"`
	GRPCWriteTimeout time.Duration `envconfig:"GRPC_WRITE_TIMEOUT" default:"5s"`
}

// DatabaseConfig конфиг базы данных
type DatabaseConfig struct {
	Host     string `envconfig:"HOST" default:"db"`
	Port     string `envconfig:"PORT" default:"5432"`
	Name     string `envconfig:"NAME" default:"payment_db"`
	User     string `envconfig:"USER" default:"payment_user"`
	Password string `envconfig:"PASSWORD" default:"payment_password"`
	SSLMode  string `envconfig:"SSL_MODE" default:"disable"`
}

// GetDSN возвращает строку подключения к БД
func (c DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode)
}

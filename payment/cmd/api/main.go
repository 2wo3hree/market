package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/market/tools/pkg/configcore"

	"payment/internal/config"
	logs "payment/internal/logger"
	"payment/internal/repository"
	"payment/internal/server"
)

func main() {
	// инициализация конфига
	var cfg config.Config
	if err := configcore.Load(&cfg, ""); err != nil {
		log.Panic("Can't load config file", err)
	}

	// Создаем логгер
	logger := logs.NewLogger(cfg, os.Stdout)

	// подключение к БД
	db, err := sql.Open("postgres", cfg.DatabaseConfig.GetDSN())
	if err != nil {
		log.Panic("Failed to connect to database:", err)
	}
	defer db.Close()

	// проверка подключения
	if err := db.Ping(); err != nil {
		log.Panic("Failed to ping database:", err)
	}

	// инициализация репозитория
	repo := repository.NewPaymentMethodRepository(db)

	// инициализация и запуск gRPC сервера
	serverConfig := configcore.ServerConfig{
		ServerType: "grpc",
		ServerHost: cfg.PaymentServiceConfig.GRPCHost,
		ServerPort: cfg.PaymentServiceConfig.GRPCPort,
	}

	grpcServer, err := server.SetServer(repo, serverConfig, logger)
	if err != nil {
		log.Panic("Failed to create gRPC server:", err)
	}

	ctx := context.Background()
	if err := grpcServer.Serve(ctx, serverConfig); err != nil {
		log.Panic("Failed to start gRPC server:", err)
	}
}

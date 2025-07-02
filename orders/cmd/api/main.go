package main

import (
	"context"
	"log"
	"orders/internal/config"
	"orders/internal/logger"
	"orders/internal/repository"
	"orders/internal/server"
	"os"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/dbtools"
	"go.uber.org/zap"
)

func main() {
	// инициализация конфига
	var cfg config.Config
	if err := configcore.Load(&cfg, ""); err != nil {
		log.Panic("Can't load config file", err)
	}

	// Создаем логгер
	logger := logger.NewLogger(cfg, os.Stdout)

	// инициализация БД
	db, err := dbtools.NewClient(context.Background(), cfg.DatabaseURI)
	if err != nil {
		logger.Panic("order db connection error", zap.Error(err))
	}

	// инициализация репозиториев
	txRepo := dbtools.NewTxRepository(db)
	repo := repository.NewOrderRepository(txRepo, logger)

	// инициализация rpc/grpc сервера
	serverRpc, err := server.SetServer(repo, cfg.OrderServerConfig, logger)
	if err != nil {
		logger.Panic("set order rpc/grpc server error", zap.Error(err))
	}

	// запуск rpc/grpc сервера
	err = server.Run(cfg.OrderServerConfig, serverRpc, logger)
	if err != nil {
		logger.Panic("run order rpc/grpc server error", zap.Error(err))
	}
}

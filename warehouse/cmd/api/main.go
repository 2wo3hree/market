package main

import (
	"context"
	"log"
	"os"

	"go.uber.org/zap"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/dbtools"
	"warehouse/internal/config"
	logs "warehouse/internal/logger"
	"warehouse/internal/repository"
	"warehouse/internal/server"
)

func main() {
	// инициализация конфига
	var cfg config.Config
	if err := configcore.Load(&cfg, ""); err != nil {
		log.Panic("Can't load config file", err)
	}

	// Создаем логгер
	logger := logs.NewLogger(cfg, os.Stdout)

	// инициализация БД
	db, err := dbtools.NewClient(context.Background(), cfg.DatabaseURI)
	if err != nil {
		logger.Panic("warehouse db connection error", zap.Error(err))
	}

	// инициализация репозиториев
	repo := repository.NewWarehouseRepository(db, logger)

	// инициализация rpc/grpc сервера
	serverRpc, err := server.SetServer(repo, cfg.WarehouseServerConfig, logger)
	if err != nil {
		logger.Panic("set warehouse rpc/grpc server error", zap.Error(err))
	}

	// запуск rpc/grpc сервера
	err = server.Run(cfg.WarehouseServerConfig, serverRpc, logger)
	if err != nil {
		logger.Panic("run warehouse rpc/grpc server error", zap.Error(err))
	}
}

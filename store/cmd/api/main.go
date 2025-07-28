package main

import (
	"context"
	"log"
	"os"
	"store/internal/config"
	logs "store/internal/logger"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/dbtools"
	"go.uber.org/zap"

	"store/internal/repository"
	"store/internal/server"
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
		logger.Panic("store db connection error", zap.Error(err))
	}

	// инициализация репозиториев
	repo := repository.NewStoreRepository(db, logger)

	// инициализация grpc сервера
	serverRpc, err := server.SetServer(repo, cfg.StoreServerConfig, logger)
	if err != nil {
		logger.Panic("set store grpc server error", zap.Error(err))
	}

	// запуск grpc сервера
	err = server.Run(cfg.StoreServerConfig, serverRpc, logger)
	if err != nil {
		logger.Panic("run store grpc server error", zap.Error(err))
	}
}

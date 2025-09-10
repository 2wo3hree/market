package main

import (
	"context"
	"log"
	"os"

	"go.uber.org/zap"

	"catalog/internal/config"
	logs "catalog/internal/logger"
	"catalog/internal/repository"
	"catalog/internal/server"
	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/dbtools" 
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
		logger.Panic("catalog db connection error", zap.Error(err))
	}

	// инициализация репозиториев
	repo := repository.NewCategoryRepository(db, logger)

	// инициализация rpc/grpc сервера
	serverRpc, err := server.SetServer(repo, cfg.CatalogServerConfig, logger)
	if err != nil {
		logger.Panic("set catalog rpc/grpc server error", zap.Error(err))
	}

	// запуск rpc/grpc сервера
	err = server.Run(cfg.CatalogServerConfig, serverRpc, logger)
	if err != nil {
		logger.Panic("run catalog rpc/grpc server error", zap.Error(err))
	}
}

package main

import (
	"context"
	"log"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"payment/internal/config"
	logs "payment/internal/logger"
	"payment/internal/repository"
	"payment/internal/server"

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
	logger := logs.NewLogger(cfg, zapcore.AddSync(os.Stdout))
	//
	// инициализация БД
	db, err := dbtools.NewClient(context.Background(), cfg.DatabaseURI)
	if err != nil {
		logger.Panic("payment db connection error", zap.Error(err))
	}

	// инициализация репозитория
	repo := repository.NewPaymentMethodRepository(db, logger)

	// инициализация и запуск gRPC сервера
	serverGrpc, err := server.SetServer(repo, cfg.PaymentServerConfig, logger)
	if err != nil {
		logger.Panic("set payment grpc server error", zap.Error(err))
	}

	err = server.Run(cfg.PaymentServerConfig, serverGrpc, logger)
	if err != nil {
		logger.Panic("run payment grpc server error", zap.Error(err))
	}
}

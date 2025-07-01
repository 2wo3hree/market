package main

import (
	"context"
	"log"
	"os"
	// "strings"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/dbtools"
	"go.uber.org/zap"

	"supplier/internal/config"
	logs "supplier/internal/logger"
	"supplier/internal/repository"
	"supplier/internal/server"
	// "supplier/internal/kafka"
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
		logger.Panic("supplier db connection error", zap.Error(err))
	}

	// инициализация репозиториев
	repo := repository.NewSupplierRepository(db, logger)

	// инициализация rpc/grpc сервера
	serverRpc, err := server.SetServer(repo, cfg.SupplierServerConfig, logger)
	if err != nil {
		logger.Panic("set supplier rpc/grpc server error", zap.Error(err))
	}

	// запуск rpc/grpc сервера
	err = server.Run(cfg.SupplierServerConfig, serverRpc, logger)
	if err != nil {
		logger.Panic("run supplier rpc/grpc server error", zap.Error(err))
	}

	// // Kafka components
	// kafkaProducer := kafka.NewProducer(
	// 	strings.Split(cfg.KafkaBrokers, ","),
	// 	os.Getenv("KAFKA_NOTIFICATIONS_TOPIC"),
	// )
	// defer kafkaProducer.Close()

	// // Service instance for Kafka handler
	// supplierService := service.NewSupplierService(repo, kafkaProducer, logger)

	// kafkaConsumer := kafka.NewConsumer(
	// 	strings.Split(cfg.KafkaBrokers, ","),
	// 	os.Getenv("KAFKA_ORDERS_TOPIC"),
	// 	os.Getenv("KAFKA_CONSUMER_GROUP"),
	// 	supplierService,
	// )

	// // Run consumer in background with proper context
	// go func() {
	// 	if err := kafkaConsumer.Run(context.Background()); err != nil {
	// 		logger.Fatal("kafka consumer failed", zap.Error(err))
	// 	}
	// }()
}

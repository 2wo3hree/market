package main

import (
	"context"
	"log"
	"os"

	"go.uber.org/zap"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/dbtools"

	"auth/internal/config"
	logs "auth/internal/logger"
	"auth/internal/repository"
	"auth/internal/server"
)

func main() {
	var cfg config.Config
	err := configcore.Load(&cfg, "")
	if err != nil {
		log.Panic("can't load config file, err")
	}

	logger := logs.NewLogger(cfg, os.Stdout)

	db, err := dbtools.NewClient(context.Background(), cfg.DatabaseURI)
	if err != nil {
		logger.Panic("auth db connection error", zap.Error(err))
	}

	repo := repository.NewUserRepository(db, logger)

	serverRpc, err := server.SetServer(repo, cfg.AuthServerConfig, logger)
	if err != nil {
		// TODO: edit panic message when implement a grpc or jsonrpc server
		logger.Panic("set user rpc server error", zap.Error(err))
	}

	err = server.Run(cfg.AuthServerConfig, serverRpc, logger)
	if err != nil {
		logger.Panic("run user rpc server error", zap.Error(err))
	}
}

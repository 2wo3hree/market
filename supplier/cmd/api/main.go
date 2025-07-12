package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"sync"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/dbtools"
	"go.uber.org/zap"

	"supplier/internal/config"
	logs "supplier/internal/logger"
	"supplier/internal/repository"
	"supplier/internal/server"
)

func main() {
	var cfg config.Config
	if err := configcore.Load(&cfg, ""); err != nil {
		log.Panic("Can't load config file", err)
	}

	logger := logs.NewLogger(cfg, os.Stdout)

	db, err := dbtools.NewClient(context.Background(), cfg.DatabaseURI)
	if err != nil {
		logger.Panic("supplier db connection error", zap.Error(err))
	}

	repo := repository.NewSupplierRepository(db, logger)

	serverRpc, err := server.SetServer(repo, cfg.SupplierServerConfig, logger)
	if err != nil {
		logger.Panic("set supplier rpc/grpc server error", zap.Error(err))
	}

	go func() {
		http.HandleFunc("/debug", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("OK"))
		})
		if err := http.ListenAndServe(":9543", nil); err != nil {
			logger.Error("debug server failed", zap.Error(err))
		}
	}()

	lis, err := net.Listen("tcp", "0.0.0.0:9542")
	if err != nil {
		logger.Panic("failed to listen", zap.Error(err))
	}
	logger.Info("Server started", zap.String("address", lis.Addr().String()))

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := server.Run(cfg.SupplierServerConfig, serverRpc, logger); err != nil {
			logger.Panic("rpc server failed", zap.Error(err))
		}
	}()
	wg.Wait()
}

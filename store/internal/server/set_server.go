package server

import (
	"context"

	"store/internal/repository"

	"github.com/market/tools/pkg/configcore"
	"go.uber.org/zap"
)

// Server - интерфейс сервера
type Server interface {
	Serve(ctx context.Context, cfg configcore.ServerConfig) error
}

// SetServer - создает и настраивает сервер, регистрирует сервисы
func SetServer(repo repository.StoreRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {
	// if cfg.ServerType == "grpc" {
	// 	srv := grpc.NewServer() //дефолтный gRPC-сервер

	// 	storeSrv := s

	// }

	return nil, nil
}

package clients

import (
	"context"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	errors "github.com/market/tools/pkg/helpers"

	"httpapi/internal/clients/service/store"
	"httpapi/internal/config"
)

func SetStoreClient(cfg config.StoreServiceConfig, logger *zap.Logger) (store.StoreServices, store.HealthServices, error) {
	if cfg.ServerPort == "" || cfg.ServerHost == "" {
		logger.Warn("empty server port or host", zap.String("host", cfg.ServerHost), zap.String("port", cfg.ServerPort))

		return nil, nil, errors.New("store client port or host is nil")
	}

	if cfg.ServerType == "rpc" {
		clientConn, err := rpc.Dial("tcp", rpcStoreClientAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to store service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("store client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return store.NewStoreClient(clientConn, logger), store.NewStoreHealthClient(clientConn, logger), nil
	}

	if cfg.ServerType == "json-rpc" {
		clientConn, err := jsonrpc.Dial("tcp", rpcStoreClientAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to store service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("store client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return store.NewStoreClient(clientConn, logger), store.NewStoreHealthClient(clientConn, logger), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if cfg.ServerType == "grpc" {
		clientConn, err := grpc.DialContext(
			ctx,
			rpcStoreClientAddress(cfg),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			logger.Error("failed to create client to store service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("store client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return store.NewStoreClientGrpc(clientConn, logger), store.NewStoreHealthClientGrpc(clientConn, logger), nil
	}

	return nil, nil, errors.New("unknown client type protocol")
}
func rpcStoreClientAddress(conf config.StoreServiceConfig) string {
	return net.JoinHostPort(conf.ServerHost, conf.ServerPort)
}

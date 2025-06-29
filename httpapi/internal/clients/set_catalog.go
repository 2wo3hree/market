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

	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/config"
)

func SetCatalogClient(cfg config.CatalogServiceConfig, logger *zap.Logger) (catalog.CategoryServices, catalog.HealthServices, error) {
	if cfg.ServerPort == "" || cfg.ServerHost == "" {
		logger.Warn("empty server port or host", zap.String("host", cfg.ServerHost), zap.String("port", cfg.ServerPort))

		return nil, nil, errors.New("user client port or host is nil")
	}

	if cfg.ServerType == "rpc" {
		clientConn, err := rpc.Dial("tcp", rpcCatalogClientAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to catalog service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("catalog client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return catalog.NewCatalogClient(clientConn, logger), catalog.NewCatalogHealthClient(clientConn, logger), nil
	}

	if cfg.ServerType == "json-rpc" {
		clientConn, err := jsonrpc.Dial("tcp", rpcCatalogClientAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to catalog service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("catalog client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return catalog.NewCatalogClient(clientConn, logger), catalog.NewCatalogHealthClient(clientConn, logger), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if cfg.ServerType == "grpc" {
		clientConn, err := grpc.DialContext(
			ctx,
			rpcCatalogClientAddress(cfg),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			logger.Error("failed to create client to catalog service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("catalog client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return catalog.NewCatalogClientGrpc(clientConn, logger), catalog.NewCatalogHealthClientGrpc(clientConn, logger), nil
	}

	return nil, nil, errors.New("unknown client type protocol")
}
func rpcCatalogClientAddress(conf config.CatalogServiceConfig) string {
	return net.JoinHostPort(conf.ServerHost, conf.ServerPort)
}

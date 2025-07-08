package clients

import (
	"context"
	"net"
	"time"

	"httpapi/internal/clients/service/orders"
	"httpapi/internal/config"

	errors "github.com/market/tools/pkg/helpers"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func SetOrderClient(cfg config.OrderServiceConfig, logger *zap.Logger) (orders.OrderServiceGRPC, error) {
	if cfg.ServerPort == "" || cfg.ServerHost == "" {
		logger.Warn("empty server port or host", zap.String("host", cfg.ServerHost), zap.String("port", cfg.ServerPort))

		return nil, errors.New("user client port or host is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if cfg.ServerType == "grpc" {
		clientConn, err := grpc.DialContext(
			ctx,
			rpcOrderClientAddress(cfg),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			logger.Error("failed to create client to catalog service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, err
		}

		logger.Info("catalog client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return orders.NewOrderServiceGRPC(clientConn, logger), nil
	}

	return nil, errors.New("unknown client type protocol")
}
func rpcOrderClientAddress(conf config.OrderServiceConfig) string {
	return net.JoinHostPort(conf.ServerHost, conf.ServerPort)
}

package clients

import (
	"context"
	"net"
	"time"

	"httpapi/internal/clients/service/payment"
	"httpapi/internal/config"

	errors "github.com/market/tools/pkg/helpers"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func SetPaymentClient(cfg config.PaymentServiceConfig, logger *zap.Logger) (payment.PaymentMethodServiceInterface, error) {
	if cfg.ServerPort == "" || cfg.ServerHost == "" {
		logger.Warn("empty server port or host", zap.String("host", cfg.ServerHost), zap.String("port", cfg.ServerPort))
		return nil, errors.New("payment client port or host is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if cfg.ServerType == "grpc" {
		_, err := grpc.DialContext(
			ctx,
			rpcPaymentClientAddress(cfg),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			logger.Error("failed to create client to payment service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, err
		}

		logger.Info("payment client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return payment.NewPaymentMethodService(logger, cfg.HttpReadTimeout, rpcPaymentClientAddress(cfg))
	}

	return nil, errors.New("unknown client type protocol")
}

func rpcPaymentClientAddress(conf config.PaymentServiceConfig) string {
	return net.JoinHostPort(conf.ServerHost, conf.ServerPort)
}

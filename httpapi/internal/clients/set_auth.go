package clients

import (
	"errors"
	"net"
	"net/rpc"

	"go.uber.org/zap"

	"httpapi/internal/clients/service/auth"
	"httpapi/internal/config"
)

// SetAuthClient - устанавливает клиент сервиса пользователей и клиент сервиса проверки работоспособности сервиса пользователей
func SetAuthClient(cfg config.AuthServiceConfig, logger *zap.Logger) (auth.UserServices, auth.HealthServices, error) {
	if cfg.ServerPort == "" || cfg.ServerHost == "" {
		logger.Warn("empty server port or host", zap.String("host", cfg.ServerHost), zap.String("port", cfg.ServerPort))
		return nil, nil, errors.New("user client port or host is nil")
	}

	if cfg.ServerType == "rpc" {
		clientConn, err := rpc.Dial("tcp", rpcAuthCilentAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to catalog service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("catalog client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))
		return auth.NewAuthClient(clientConn, logger), auth.NewAuthHealthClient(clientConn, logger), nil
	}

	// TODO: implement grpc protocol
	return nil, nil, errors.New("unknown client type protocol")
}

// rpcAuthCilentAddress - обертка для создания адреса
func rpcAuthCilentAddress(cfg config.AuthServiceConfig) string {
	return net.JoinHostPort(cfg.ServerHost, cfg.ServerPort)
}

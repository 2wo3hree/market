package clients

import (
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"

	errors "github.com/market/tools/pkg/helpers"
	"go.uber.org/zap"

	"httpapi/internal/clients/service/warehouse"
	"httpapi/internal/config"
)

func SetWarehouseClient(cfg config.WarehouseServiceConfig, logger *zap.Logger) (warehouse.WarehouseServices, warehouse.HealthServices, error) {
	if cfg.ServerPort == "" || cfg.ServerHost == "" {
		logger.Warn("empty server port or host", zap.String("host", cfg.ServerHost), zap.String("port", cfg.ServerPort))

		return nil, nil, errors.New("user client port or host is nil")
	}

	if cfg.ServerType == "rpc" {
		clientConn, err := rpc.Dial("tcp", rpcWarehouseClientAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to warehouse service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("warehouse client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return warehouse.NewWarehouseClient(clientConn, logger), warehouse.NewWarehouseHealthClient(clientConn, logger), nil
	}

	if cfg.ServerType == "json-rpc" {
		clientConn, err := jsonrpc.Dial("tcp", rpcWarehouseClientAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to warehouse service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("warehouse client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return warehouse.NewWarehouseClient(clientConn, logger), warehouse.NewWarehouseHealthClient(clientConn, logger), nil
	}

	//ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	//defer cancel()

	//if cfg.ServerType == "grpc" {
	//	clientConn, err := grpc.DialContext(
	//		ctx,
	//		rpcWarehouseClientAddress(cfg),
	//		grpc.WithTransportCredentials(insecure.NewCredentials()),
	//	)
	//	if err != nil {
	//		logger.Error("failed to create client to warehouse service connect", zap.Error(err), zap.String("type", cfg.ServerType))
	//		return nil, nil, err
	//	}
	//
	//	logger.Info("warehouse client started", zap.String("host", cfg.ServerHost),
	//		zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))
	//
	//	return warehouse.NewWarehouseClientGrpc(clientConn, logger), warehouse.NewWarehouseHealthClientGrpc(clientConn, logger), nil
	//}

	return nil, nil, errors.New("unknown client type protocol")
}
func rpcWarehouseClientAddress(conf config.WarehouseServiceConfig) string {
	return net.JoinHostPort(conf.ServerHost, conf.ServerPort)
}

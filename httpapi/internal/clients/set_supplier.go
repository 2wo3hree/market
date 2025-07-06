package clients

import (
	"context"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"time"

	"httpapi/internal/clients/service/supplier"
	supcon "httpapi/internal/config/supplierConfig"
	
	// "httpapi/internal/models"
	supmod "httpapi/internal/models/supplier"

	errors "github.com/market/tools/pkg/helpers"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	maxRetries = 3
	retryDelay = 1 * time.Second
)

func SetSupplierClient(cfg supcon.SupplierServiceConfig, logger *zap.Logger) (supplier.SupplierServices, supplier.SupplierHealthServices, error) {
	
	if cfg.ServerPort == "" || cfg.ServerHost == "" {
		logger.Warn("empty server port or host", 
			zap.String("host", cfg.ServerHost), 
			zap.String("port", cfg.ServerPort))
		return nil, nil, errors.New("user client port or host is nil")
	}

	addr := rpcSupplierClientAddress(cfg)
	
	// if cfg.ServerType == "rpc" {
	// 	clientConn, err := rpc.Dial("tcp", rpcSupplierClientAddress(cfg))
	// 	if err != nil {
	// 		logger.Error("failed to create client to supplier service connect", zap.Error(err), zap.String("type", cfg.ServerType))
	// 		return nil, nil, err
	// 	}

	// 	logger.Info("supplier client started", zap.String("host", cfg.ServerHost),
	// 		zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

	// 	return supplier.NewSupplierClient(clientConn, logger), supplier.NewSupplierHealthClient(clientConn, logger), nil
	// }

	if cfg.ServerType == "rpc" || cfg.ServerType == "json-rpc" {
		var clientConn *rpc.Client
		var err error
		
		// With retry logic
		for i := 0; i < maxRetries; i++ {
			if cfg.ServerType == "rpc" {
				clientConn, err = rpc.Dial("tcp", addr)
			} else {
				clientConn, err = jsonrpc.Dial("tcp", addr)
			}
			
			if err == nil {
				pingClient := supplier.NewSupplierHealthClient(clientConn, logger)
				_, pingErr := pingClient.Ping(context.Background(), &supmod.PingIn{})
				if pingErr == nil {
					break
				}
				clientConn.Close()
			}
			
			if i < maxRetries-1 {
				time.Sleep(retryDelay)
			}
		}
		
		if err != nil {
			logger.Error("failed to create client to supplier service", 
				zap.Error(err), 
				zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("supplier client started", 
			zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), 
			zap.String("protocol", cfg.ServerType))

		return supplier.NewSupplierClient(clientConn, logger, addr), 
			supplier.NewSupplierHealthClient(clientConn, logger), nil
	}


	if cfg.ServerType == "json-rpc" {
		clientConn, err := jsonrpc.Dial("tcp", rpcSupplierClientAddress(cfg))
		if err != nil {
			logger.Error("failed to create client to supplier service connect", zap.Error(err), zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("supplier client started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return supplier.NewSupplierClient(clientConn, logger, addr), 
			supplier.NewSupplierHealthClient(clientConn, logger), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if cfg.ServerType == "grpc" {
		clientConn, err := grpc.DialContext(
			ctx,
			addr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			logger.Error("failed to create client to supplier service connect", 
				zap.Error(err), 
				zap.String("type", cfg.ServerType))
			return nil, nil, err
		}

		logger.Info("supplier client started", 
			zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), 
			zap.String("protocol", cfg.ServerType))

		return supplier.NewSupplierClientGrpc(clientConn, logger), 
			supplier.NewSupplierHealthClientGrpc(clientConn, logger), nil
	}

	return nil, nil, errors.New("unknown client type protocol")
}


func rpcSupplierClientAddress(conf supcon.SupplierServiceConfig) string {
	return net.JoinHostPort(conf.ServerHost, conf.ServerPort)
}

package server

import (
	"context"
	"fmt"
	"net"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/market/tools/pkg/configcore"
	pb "github.com/market/tools/pkg/payment/grpc/gen"
	"github.com/market/tools/pkg/rpctools"

	"payment/internal/config"
	"payment/internal/repository"
	"payment/internal/server/services"
)

type Server interface {
	Serve(ctx context.Context, config configcore.ServerConfig) error
}

// SetServer установка rpc сервера и регистрация сервисов
func SetServer(repo repository.PaymentMethodRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {
	if cfg.ServerType == "grpc" {
		srvRPC := grpc.NewServer()

		paymentMethodSrv := services.NewPaymentMethodServerGrpc(repo, logger)

		//регистрация каждого сервиса в сервере в прото-файле
		pb.RegisterPaymentMethodGrpcServer(srvRPC, paymentMethodSrv)

		//встраивание зарегистрированного сервера в структуру приложения
		serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)

		logger.Info("payment grpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverGRPC, nil
	}

	return nil, fmt.Errorf("unsupported server type: %s", cfg.ServerType)
}

// GRPCServer структура gRPC сервера
type GRPCServer struct {
	server *grpc.Server
	cfg    config.Config
	logger *zap.Logger
}

// NewGRPCServer создает новый gRPC сервер
func NewGRPCServer(cfg config.Config, logger *zap.Logger) *GRPCServer {
	server := grpc.NewServer()

	return &GRPCServer{
		server: server,
		cfg:    cfg,
		logger: logger,
	}
}

// Start запускает gRPC сервер
func (s *GRPCServer) Start() error {
	addr := fmt.Sprintf("%s:%s", s.cfg.PaymentServiceConfig.GRPCHost, s.cfg.PaymentServiceConfig.GRPCPort)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		s.logger.Error("Failed to listen", zap.Error(err), zap.String("addr", addr))
		return err
	}

	s.logger.Info("Payment gRPC server starting", zap.String("addr", addr))

	if err := s.server.Serve(listener); err != nil {
		s.logger.Error("Failed to serve", zap.Error(err))
		return err
	}

	return nil
}

// Stop останавливает gRPC сервер
func (s *GRPCServer) Stop() {
	s.logger.Info("Stopping payment gRPC server")
	s.server.GracefulStop()
}

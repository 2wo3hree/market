package rpctools

import (
	"context"
	"fmt"
	"net"

	"github.com/market/tools/pkg/configcore"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type ServerGRPC struct {
	logger *zap.Logger
	srv    *grpc.Server
}

func NewServerGRPC(srv *grpc.Server, logger *zap.Logger) *ServerGRPC {
	return &ServerGRPC{
		logger: logger,
		srv:    srv,
	}
}

func (s *ServerGRPC) Serve(ctx context.Context, cfg configcore.ServerConfig) error {
	l, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.ServerPort))
		if err != nil {
			s.logger.Error("grpc server register error", zap.Error(err))
			return err
		}

	go func() {
		<-ctx.Done()
		s.logger.Warn("grpc server: shutting down...")
		s.srv.GracefulStop()
	}()
	
	s.logger.Info("grps server started", zap.String("port", cfg.ServerPort))
	return s.srv.Serve(l)
}

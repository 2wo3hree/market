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
	chErr := make(chan error, 1)

	go func() {
		l, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.ServerPort))
		if err != nil {
			s.logger.Error("grpc server register error", zap.Error(err))
			chErr <- err
			return
		}
		defer l.Close()

		// Запускаем gRPC сервер в горутине
		go func() {
			err = s.srv.Serve(l)
			if err != nil {
				s.logger.Error("grpc server: serve error", zap.Error(err))
				chErr <- err
			}
		}()

		// Ждем отмены контекста
		<-ctx.Done()
		s.logger.Info("grpc server: shutting down gracefully")
		s.srv.GracefulStop()
	}()

	select {
	case err := <-chErr:
		return err
	case <-ctx.Done():
		s.logger.Info("grpc server: context canceled")
		return ctx.Err()
	}
}

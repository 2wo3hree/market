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
		s.logger.Error("grpc server listen error", zap.Error(err))
		return err
	}

	// запустим Graceful Stop через отдельную горутину
	go func() {
		<-ctx.Done()
		s.logger.Warn("grpc server: shutting down...")
		s.srv.GracefulStop()
	}()

	return s.srv.Serve(l)

	//chErr := make(chan error)
	//
	//go func() {
	//	l, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.ServerPort))
	//	if err != nil {
	//		s.logger.Error("grpc server register error", zap.Error(err))
	//		chErr <- err
	//		return
	//	}
	//
	//	for {
	//		select {
	//		case <-ctx.Done():
	//			s.logger.Warn("grpc server: context canceled")
	//			chErr <- ctx.Err()
	//			return
	//
	//		default:
	//			if ctx.Err() != nil {
	//				s.logger.Error("grpc server: context error", zap.Error(err))
	//				chErr <- ctx.Err()
	//				return
	//			}
	//
	//			go func() {
	//				err = s.srv.Serve(l)
	//				if err != nil {
	//					s.logger.Error("grpc server: connection error", zap.Error(err))
	//					chErr <- err
	//					return
	//				}
	//			}()
	//		}
	//	}
	//}()
	//
	//select {
	//case err := <-chErr:
	//	return err
	//case <-ctx.Done():
	//}
	//
	//s.srv.GracefulStop()
	//return nil
}

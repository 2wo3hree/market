package rpctools

import (
	"context"
	"fmt"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"time"

	"github.com/market/tools/pkg/configcore"
	"go.uber.org/zap"
)

type ServerRPC struct {
	logger *zap.Logger
	srv    *rpc.Server
}

func NewServerRPC(srv *rpc.Server, logger *zap.Logger) *ServerRPC {
	return &ServerRPC{
		logger: logger,
		srv:    srv,
	}
}

func (s *ServerRPC) Serve(ctx context.Context, cfg configcore.ServerConfig) error {
	chErr := make(chan error, 1)

	go func() {
		l, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.ServerPort))
		if err != nil {
			s.logger.Error("rpc server register error", zap.Error(err))
			chErr <- err
			return
		}

		defer l.Close()
		var conn net.Conn

		for {
			select {
			case <-ctx.Done():
				s.logger.Warn("rpc server: context canceled")
				chErr <- ctx.Err()
				return

			default:
				if ctx.Err() != nil {
					chErr <- ctx.Err()
					return
				}

				conn, err = l.Accept()
				if err != nil {
					s.logger.Error("rpc server: connection error", zap.Error(err))
					chErr <- err
					return
				}

				err = conn.SetDeadline(time.Now().Add(cfg.HttpIdleTimeout))
				if err != nil {
					s.logger.Error("rpc server: set idle deadline error", zap.Error(err))
					chErr <- err
					return
				}

				switch cfg.ServerType {
				case "json-rpc":
					go s.srv.ServeCodec(jsonrpc.NewServerCodec(conn))
				case "rpc":
					go s.srv.ServeConn(conn)
				}
			}
		}
	}()

	select {
	case err := <-chErr:
		return err
	case <-ctx.Done():
		s.logger.Info("server shutting down gracefully")
		return ctx.Err()
	}
}

package server

import (
	"context"
	"errors"
	"net/http"
	"net/rpc"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/rpctools"

	"auth/internal/repository"
	"auth/internal/server/services"
)

// Server - интерфейс сервера
type Server interface {
	Serve(ctx context.Context, cfg configcore.ServerConfig) error
}

// SetServer - создает и настраивает сервер, регистрирует сервисы
func SetServer(repo repository.UserRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {
	if cfg.ServerType == "rpc" {
		userService := services.NewUserService(repo, logger)
		healthService := services.NewHealthService(logger)
		srv := rpc.NewServer()

		err := srv.Register(userService)
		if err != nil {
			logger.Fatal("error register auth user rpc server methods", zap.Error(err))
			return nil, err
		}

		err = srv.Register(healthService)
		if err != nil {
			logger.Fatal("error register auth health rpc server methods", zap.Error(err))
			return nil, err
		}

		serverRPC := rpctools.NewServerRPC(srv, logger)
		logger.Info("user servise started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))
		return serverRPC, nil
	}

	// TODO: реализовать grpc сервер
	return nil, errors.New("unknown client type protocol")
}

// Run - запускает сервер
func Run(cfg configcore.ServerConfig, server Server, logger *zap.Logger) error {
	ctx, cancel := context.WithCancel(context.Background())

	g, gCtx := errgroup.WithContext(ctx)

	shutdownChan := make(chan struct{})
	sig := make(chan os.Signal, 1)

	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	g.Go(func() error {
		sigInt := <-sig
		logger.Info("signal interrupt received", zap.Stringer("os_signal", sigInt))
		close(sig)

		shutdownChan <- struct{}{}
		cancel()

		return nil
	})

	g.Go(func() error {
		err := server.Serve(gCtx, cfg)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("app: user server error", zap.Error(err))
			return err
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		logger.Error("wait group: user server error")
		return err
	}

	<-shutdownChan
	close(shutdownChan)

	return nil
}

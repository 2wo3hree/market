package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/rpctools"
	pb "github.com/market/tools/pkg/store/grpc/gen/store"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"store/internal/repository"
	"store/internal/server/services"
)

// Server - интерфейс сервера
type Server interface {
	Serve(ctx context.Context, cfg configcore.ServerConfig) error
}

// SetServer - создает и настраивает сервер, регистрирует сервисы
func SetServer(repo repository.StoreRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {
	if cfg.ServerType == "grpc" {
		//дефолтный gRPC-сервер
		srvRPC := grpc.NewServer()

		//сервисы для gRPC-сервера
		storeSrv := services.NewStoreServiceGrpc(repo, logger)
		healthSrv := services.NewHealthServiceGrpc(logger)
		reflection.Register(srvRPC)
		//регистрация каждого сервиса в сервере в прото-файле
		pb.RegisterStoreGrpcServer(srvRPC, storeSrv)
		pb.RegisterStoreHealthGrpcServer(srvRPC, healthSrv)

		//встраивание зарегистрированного сервера в структуру приложения
		serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)

		logger.Info("store grpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverGRPC, nil
	}

	logger.Error("store grpc server don't started", zap.String("host", cfg.ServerHost),
		zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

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
			logger.Error("app: store server error", zap.Error(err))
			return err
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		logger.Error("wait group: store server error")
		return err
	}

	<-shutdownChan
	close(shutdownChan)

	return nil
}

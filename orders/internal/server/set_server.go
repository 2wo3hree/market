package server

import (
	"context"
	"errors"
	"net/http"
	"orders/internal/repository"
	"orders/internal/server/services"
	"os/signal"
	"syscall"

	"github.com/market/tools/pkg/rpctools"
	"golang.org/x/sync/errgroup"

	pb "github.com/market/tools/order/grpc/gen"
	"github.com/market/tools/pkg/configcore"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type Server interface {
	Serve(ctx context.Context, config configcore.ServerConfig) error
}

func SetServer(repo repository.OrderRepositroy, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {

	if cfg.ServerType == "grpc" {
		srvRPC := grpc.NewServer() //дефолтный gRPC-сервер

		categorySrv := services.NewOrderService(repo, logger) //сервисы для gRPC-сервера

		//регистрация каждого сервиса в сервере в прото-файле
		pb.RegisterOrderServiceGRPCServer(srvRPC, categorySrv)

		//встраивание зарегистрированного сервера в структуру приложения
		serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)

		logger.Info("catalog grpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverGRPC, nil
	}
	return nil, nil
}
func Run(cfg configcore.ServerConfig, server Server, logger *zap.Logger) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	g, gCtx := errgroup.WithContext(ctx)

	//ловлю сигнал
	notifyCtx, stop := signal.NotifyContext(gCtx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	//слушаю сигнал
	g.Go(func() error {
		<-notifyCtx.Done()
		logger.Warn("server gracefully stop")
		cancel() //закрываю контекст
		return nil
	})

	//run grpc
	g.Go(func() error {
		err := server.Serve(gCtx, cfg)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", zap.Error(err))
			return err
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		logger.Error("graceful shutdown completed with error", zap.Error(err))
		return err
	}

	logger.Info("graceful shutdown completed successfully")
	return nil
}

package server

import (
	"context"
	"errors"
	"net/http"
	"net/rpc"
	"os"
	"os/signal"
	"syscall"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/rpctools"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"warehouse/internal/repository"
	"warehouse/internal/server/services"
)

type Server interface {
	Serve(ctx context.Context, config configcore.ServerConfig) error
}

// SetServer установка rpc сервера и регистрация сервисов
func SetServer(repo repository.WarehouseRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {

	//if cfg.ServerType == "grpc" {
	//	srvRPC := grpc.NewServer() //дефолтный gRPC-сервер
	//
	//	warehouseSrv := services.NewWarehouseServerGrpc(repo, logger) //сервисы для gRPC-сервера
	//	healthSrv := services.NewHealthServiceGrpc(logger)
	//
	//	//регистрация каждого сервиса в сервере в прото-файле
	//	pb.RegisterWarehouseGrpcServer(srvRPC, warehouseSrv)
	//	pb.RegisterWarehouseHealthGrpcServer(srvRPC, healthSrv)
	//
	//	//встраивание зарегистрированного сервера в структуру приложения
	//	serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)
	//
	//	logger.Info("warehouse grpc server started", zap.String("host", cfg.ServerHost),
	//		zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))
	//
	//	return serverGRPC, nil
	//
	//}

	warehouseService := warehouse.NewWarehouseService(repo, logger) //сервисы для RPC-сервера
	healthService := warehouse.NewHealthService(logger)
	srv := rpc.NewServer() //дефолтный RPC-сервер (rpc и json-rpc)

	//регистрация каждого сервиса в сервере
	err := srv.Register(warehouseService)
	if err != nil {
		logger.Fatal("error register warehouse category rpc server methods", zap.Error(err))
		return nil, err
	}
	err = srv.Register(healthService)
	if err != nil {
		logger.Fatal("error register warehouse health rpc server methods", zap.Error(err))
		return nil, err
	}

	//встраивание зарегистрированного сервера в структуру приложения
	serverRPC := rpctools.NewServerRPC(srv, logger)

	logger.Info("warehouse rpc server started", zap.String("host", cfg.ServerHost),
		zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

	return serverRPC, nil

}

func Run(cfg configcore.ServerConfig, server Server, logger *zap.Logger) error {
	// создаем контекст для graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())

	g, gCtx := errgroup.WithContext(ctx)

	shutdownChan := make(chan struct{})
	sig := make(chan os.Signal, 1)

	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	// запускаем горутину для graceful shutdown
	// при получении сигнала SIGINT вызываем cancel для контекста
	g.Go(func() error {
		sigInt := <-sig
		logger.Info("signal interrupt received", zap.Stringer("os_signal", sigInt))
		close(sig)

		shutdownChan <- struct{}{}
		cancel()

		return nil
	})

	// запускаем rpc/grpc сервер
	g.Go(func() error {
		err := server.Serve(gCtx, cfg)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("app: warehouse server error", zap.Error(err))
			return err
		}
		return nil
	})

	// Остановка сервера с использованием graceful shutdown
	if err := g.Wait(); err != nil {
		logger.Error("wait group: warehouse server error", zap.Error(err))
		return err
	}
	<-shutdownChan
	close(shutdownChan)

	return nil
}

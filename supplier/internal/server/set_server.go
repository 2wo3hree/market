package server

import (
	"context"
	"errors"
	"net/http"
	"net/rpc"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/rpctools"
	pb "github.com/market/tools/pkg/supplier/grpc/gen"

	"supplier/internal/repository"
	"supplier/internal/server/services"
)

type Server interface {
	Serve(ctx context.Context, config configcore.ServerConfig) error
}

// SetServer установка rpc сервера и регистрация сервисов
func SetServer(repo repository.SuppliersRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {

	if cfg.ServerType == "grpc" {
		srvRPC := grpc.NewServer() //дефолтный gRPC-сервер

		supplierSrv := services.NewSuppliersServerGrpc(repo, logger) //сервисы для gRPC-сервера
		healthSrv := services.NewHealthServiceGrpc(logger)

		//регистрация каждого сервиса в сервере в прото-файле
		pb.RegisterSupplierSuppliersGrpcServer(srvRPC, supplierSrv)
		pb.RegisterSupplierHealthGrpcServer(srvRPC, healthSrv)

		//встраивание зарегистрированного сервера в структуру приложения
		serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)

		logger.Info("supplier grpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverGRPC, nil

	} else {
		supplierService := services.NewSuppliersService(repo, logger) //сервисы для RPC-сервера
		healthService := services.NewHealthService(logger)
		srv := rpc.NewServer() //дефолтный RPC-сервер (rpc и json-rpc)

		//регистрация каждого сервиса в сервере
		err := srv.Register(supplierService)
		if err != nil {
			logger.Fatal("error register supplier suppliers rpc server methods", zap.Error(err))
			return nil, err
		}
		err = srv.Register(healthService)
		if err != nil {
			logger.Fatal("error register supplier health rpc server methods", zap.Error(err))
			return nil, err
		}

		//встраивание зарегистрированного сервера в структуру приложения
		serverRPC := rpctools.NewServerRPC(srv, logger)

		logger.Info("supplier rpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverRPC, nil
	}
}

func Run(cfg configcore.ServerConfig, server Server, logger *zap.Logger) error {
	// создаем контекст для graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	g, gCtx := errgroup.WithContext(ctx)

	// get the signal
	notifyCtx, stop := signal.NotifyContext(
		gCtx,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	// listen to the signal
	g.Go(func() error {
		<-notifyCtx.Done()
		logger.Warn("server graceful stop")
		cancel()
		return nil
	})

	// запускаем rpc/grpc сервер
	g.Go(func() error {
		err := server.Serve(gCtx, cfg)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("app: supplier server error", zap.Error(err))
			return err
		}
		return nil
	})

	// Остановка сервера с использованием graceful shutdown
	if err := g.Wait(); err != nil {
		logger.Error("wait group: supplier server error", zap.Error(err))
		return err
	}

	logger.Info("graceful shutdown completed successfully")
	return nil
}

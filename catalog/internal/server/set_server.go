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
	"google.golang.org/grpc"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	"github.com/market/tools/pkg/configcore"
	"github.com/market/tools/pkg/rpctools"

	"catalog/internal/repository"
	"catalog/internal/server/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server interface {
	Serve(ctx context.Context, config configcore.ServerConfig) error
}

// SetServer установка rpc сервера и регистрация сервисов
func SetServer(repo repository.CategoryRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {

	if cfg.ServerType == "grpc" {
		srvRPC := grpc.NewServer() //дефолтный gRPC-сервер

		categorySrv := services.NewCategoryServerGrpc(repo, logger) //сервисы для gRPC-сервера
		healthSrv := services.NewHealthServiceGrpc(logger)

		//регистрация каждого сервиса в сервере в прото-файле
		pb.RegisterCatalogCategoryGrpcServer(srvRPC, categorySrv)
		pb.RegisterCatalogHealthGrpcServer(srvRPC, healthSrv)

		//встраивание зарегистрированного сервера в структуру приложения
		serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)

		logger.Info("catalog grpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverGRPC, nil

	} else {
		categoryService := services.NewCategoryService(repo, logger) //сервисы для RPC-сервера
		// Получаем *pgxpool.Pool из categoryRepo через GetNative()
		categoryRepoWithNative, _ := repo.(interface{ GetNative() *pgxpool.Pool })
		attributeRepo := repository.NewAttributeRepository(categoryRepoWithNative.GetNative(), logger)
		attributeService := services.NewAttributeService(attributeRepo, logger)
		healthService := services.NewHealthService(logger)
		srv := rpc.NewServer() //дефолтный RPC-сервер (rpc и json-rpc)

		//регистрация каждого сервиса в сервере
		err := srv.Register(categoryService)
		if err != nil {
			logger.Fatal("error register catalog category rpc server methods", zap.Error(err))
			return nil, err
		}
		err = srv.Register(attributeService)
		if err != nil {
			logger.Fatal("error register catalog attribute rpc server methods", zap.Error(err))
			return nil, err
		}
		err = srv.Register(healthService)
		if err != nil {
			logger.Fatal("error register catalog health rpc server methods", zap.Error(err))
			return nil, err
		}

		//встраивание зарегистрированного сервера в структуру приложения
		serverRPC := rpctools.NewServerRPC(srv, logger)

		logger.Info("catalog rpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverRPC, nil
	}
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
			logger.Error("app: catalog server error", zap.Error(err))
			return err
		}
		return nil
	})

	// Остановка сервера с использованием graceful shutdown
	if err := g.Wait(); err != nil {
		logger.Error("wait group: catalog server error", zap.Error(err))
		return err
	}
	<-shutdownChan
	close(shutdownChan)

	return nil
}

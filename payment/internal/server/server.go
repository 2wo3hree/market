package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	"github.com/market/tools/pkg/configcore"
	pb "github.com/market/tools/pkg/payment/grpc/gen"
	"github.com/market/tools/pkg/rpctools"

	"payment/internal/repository"
	"payment/internal/server/services"
)

type Server interface {
	Serve(ctx context.Context, config configcore.ServerConfig) error
}

// SetServer установка grpc сервера и регистрация сервисов
func SetServer(repo repository.PaymentMethodRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {
	if cfg.ServerType == "grpc" {
		srvRPC := grpc.NewServer()

		paymentMethodSrv := services.NewPaymentMethodServerGrpc(repo, logger)

		//регистрация каждого сервиса в сервере в прото-файле
		pb.RegisterPaymentMethodGrpcServer(srvRPC, paymentMethodSrv)

		//встраивание зарегистрированного сервера в структуру приложения
		serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)

		logger.Info("payment grpc server started", zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), zap.String("protocol", cfg.ServerType))

		return serverGRPC, nil
	}

	return nil, fmt.Errorf("unsupported server type: %s", cfg.ServerType)
}

func Run(cfg configcore.ServerConfig, server Server, logger *zap.Logger) error {
	// создаем контекст для graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())

	g, gCtx := errgroup.WithContext(ctx)

	shutdownChan := make(chan struct{})
	sig := make(chan os.Signal, 1)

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

	// запускаем grpc сервер
	g.Go(func() error {
		err := server.Serve(gCtx, cfg)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("app: payment server error", zap.Error(err))
			return err
		}
		return nil
	})

	// Остановка сервера с использованием graceful shutdown
	if err := g.Wait(); err != nil {
		logger.Error("wait group: payment server error", zap.Error(err))
		return err
	}
	<-shutdownChan
	close(shutdownChan)

	return nil
}

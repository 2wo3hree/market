package server

import (
	"context"
	"errors"
	"net/http"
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
	"supplier/internal/server/services/grpc"
	"supplier/internal/server/services/rpc"
)

type Server interface {
	Serve(ctx context.Context, config configcore.ServerConfig) error
}

func SetServer(repo repository.SupplierRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {
	if cfg.ServerType == "grpc" {
		srv := grpc.NewServer()

		// Register services using the central service constructors
		pb.RegisterSupplierGrpcServiceServer(srv, services.NewSupplierServerGrpc(repo, logger))
		pb.RegisterSupplierHealthGrpcServer(srv, services.NewHealthServiceGrpc(logger))

		return rpctools.NewGrpcServer(srv, cfg, logger), nil
	}

	// Default to RPC
	srv := rpctools.NewRpcServer()
	if err := srv.Register(services.NewSupplierService(repo, logger)); err != nil {
		return nil, err
	}
	if err := srv.Register(services.NewHealthService(logger)); err != nil {
		return nil, err
	}

	return rpctools.NewRPCServerWrapper(srv, cfg, logger), nil
}

func Run(cfg configcore.ServerConfig, server Server, logger *zap.Logger) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		<-ctx.Done()
		logger.Info("shutting down server gracefully")
		return nil
	})

	g.Go(func() error {
		if err := server.Serve(ctx, cfg); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", zap.Error(err))
			return err
		}
		return nil
	})

	return g.Wait()
}

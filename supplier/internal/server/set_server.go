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

func SetServer(repo repository.SupplierRepository, cfg configcore.ServerConfig, logger *zap.Logger) (Server, error) {
	
	if cfg.ServerType == "grpc" {
		
		srvRPC := grpc.NewServer() // default gRPC server for our MAR2-4

		supplierSrv := services.NewSupplierServerGrpc(repo, logger) // services for gRPC server
		healthSrv := services.NewHealthServiceGrpc(logger)

		// register services using the central service constructors in protofile
		pb.RegisterSupplierGrpcServiceServer(srvRPC, supplierSrv)
		pb.RegisterSupplierHealthGrpcServer(srvRPC, healthSrv)

		// registered server injection into the app structure
		serverGRPC := rpctools.NewServerGRPC(srvRPC, logger)

		logger.Info(
			"supplier grpc server started", 
			zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), 
			zap.String("protocol", cfg.ServerType),
		)
		
		return serverGRPC, nil
	
	} else {

		supplierService := services.NewSupplierService(repo, logger) // services for our RPC server
		healthService := services.NewHealthService(logger) // manual health check if our server works or not
		srv := rpc.NewServer() // default RPC server (RPC and jRPC)
		


		err := srv.Register(supplierService)
		// err := srv.RegisterName("SupplierService", supplierService)
		if err != nil {
			logger.Fatal("error register supplier rpc server methods", zap.Error(err))
			return nil, err
		}
		err = srv.Register(healthService)
		// err = srv.RegisterName("HealthService", healthService)
		if err != nil {
			logger.Fatal("error register supplier health rpc server methods", zap.Error(err))
			return nil, err
		}

		// registered server injection into the app structure
		serverRPC := rpctools.NewServerRPC(srv, logger)

		logger.Info(
			"supplier rpc server started", 
			zap.String("host", cfg.ServerHost),
			zap.String("port", cfg.ServerPort), 
			zap.String("protocol", cfg.ServerType),
		)

		return serverRPC, nil
	}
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

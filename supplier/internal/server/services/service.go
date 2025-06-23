package services

import (
	"go.uber.org/zap"
	"supplier/internal/repository"
	"supplier/internal/server/services/grpc"
	"supplier/internal/server/services/rpc"
)

// NewSupplierServiceGrpc creates gRPC service implementation
func NewSupplierServerGrpc(repo repository.SupplierRepository, logger *zap.Logger) *grpc.SupplierServiceGrpc {
	return grpc.NewSupplierServerGrpc(repo, logger)
}

// NewHealthServiceGrpc creates gRPC health service
func NewHealthServiceGrpc(logger *zap.Logger) *grpc.HealthServiceGrpc {
	return grpc.NewHealthServiceGrpc(logger)
}

// NewSupplierService creates RPC service implementation
func NewSupplierService(repo repository.SupplierRepository, logger *zap.Logger) *rpc.SupplierServiceRpc {
	return rpc.NewSupplierService(repo, logger)
}

// NewHealthService creates RPC health service
func NewHealthService(logger *zap.Logger) *rpc.HealthServiceRpc {
	return rpc.NewHealthService(logger)
}

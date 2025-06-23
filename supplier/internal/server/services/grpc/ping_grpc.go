package services

import (
	"context"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	"go.uber.org/zap"
)

type HealthServiceGrpc struct {
	pb.UnimplementedSupplierHealthGrpcServer
	logger *zap.Logger
}

func NewHealthServiceGrpc(logger *zap.Logger) *HealthServiceGrpc {
	return &HealthServiceGrpc{logger: logger}
}

func (h *HealthServiceGrpc) PingGrpc(ctx context.Context, _ *pb.PingRequest) (*pb.PingResponse, error) {
	h.logger.Debug("Health check request received")
	return &pb.PingResponse{Data: true}, nil
}
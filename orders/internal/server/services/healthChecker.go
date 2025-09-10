package services

import (
	"context"

	pb "github.com/market/tools/order/grpc/gen"
)

func (o OrderServiceGRPC) HealthChecker(ctx context.Context, in *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{
		Ok: true,
	}, nil
}

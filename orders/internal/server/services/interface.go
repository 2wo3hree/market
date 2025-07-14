package services

import (
	"orders/internal/repository"
	"time"

	pb "github.com/market/tools/order/grpc/gen"
	"go.uber.org/zap"
)

const DefaultServiceTimeout = 3 * time.Second

type OrderServiceGRPC struct {
	pb.UnimplementedOrderServiceGRPCServer
	repo   repository.OrderRepository
	logger *zap.Logger
}

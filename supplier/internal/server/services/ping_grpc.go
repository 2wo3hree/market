package services

import (
	"context"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	errors "github.com/market/tools/pkg/helpers"
	"go.uber.org/zap"
)

type HealthServiceGrpc struct {
	pb.UnimplementedSupplierHealthGrpcServer
	logger *zap.Logger
}

func NewHealthServiceGrpc(logger *zap.Logger) *HealthServiceGrpc {
	return &HealthServiceGrpc{
		UnimplementedSupplierHealthGrpcServer: pb.UnimplementedSupplierHealthGrpcServer{},
		logger:                               logger,
	}
}

func (c *HealthServiceGrpc) PingGrpc(ctx context.Context, in *pb.PingRequest) (*pb.PingResponse, error) {
	info := "grpc supplier health service ping"

	ctx, cancel := context.WithTimeout(ctx, DefaultServiceTimeout)
	defer cancel()

	ch := make(chan bool)

	go func() {
		defer close(ch)

		if in == nil {
			c.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
			ch <- false
		}

		ch <- true
	}()

	out := new(pb.PingResponse)

	select {
	case <-ctx.Done():
		out.Data = false
		return out, nil
	case res := <-ch:
		out.Data = res
		return out, nil
	}
}

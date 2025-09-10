package services

import (
	"context"

	errors "github.com/market/tools/pkg/helpers"
	pb "github.com/market/tools/pkg/store/grpc/gen/store"
	"go.uber.org/zap"
)

type HealthServiceGrpc struct {
	pb.UnimplementedStoreHealthGrpcServer
	logger *zap.Logger
}

func NewHealthServiceGrpc(logger *zap.Logger) *HealthServiceGrpc {
	return &HealthServiceGrpc{
		UnimplementedStoreHealthGrpcServer: pb.UnimplementedStoreHealthGrpcServer{},
		logger:                             logger,
	}
}

func (c *HealthServiceGrpc) PingGrpc(ctx context.Context, in *pb.PingRequest) (*pb.PingResponse, error) {
	info := "grpc store health service ping"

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

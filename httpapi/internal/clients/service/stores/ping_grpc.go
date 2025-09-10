package stores

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	pb "github.com/market/tools/pkg/store/grpc/gen/store"

	models "httpapi/internal/models/store"
)

// storeHealthClientGrpc структура gRPC-клиента (третья конкретная фабрика)
type storeHealthClientGrpc struct {
	pb.StoreHealthGrpcClient
	logger *zap.Logger
}

func NewStoreHealthClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) HealthServices {
	return &storeHealthClientGrpc{
		StoreHealthGrpcClient: pb.NewStoreHealthGrpcClient(clientConn),
		logger:                logger,
	}
}

func (c *storeHealthClientGrpc) Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error) {
	info := "client grpc store service ping"

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	ch := make(chan *pb.PingResponse)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		response, err := c.PingGrpc(ctxCli, &pb.PingRequest{})

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
	}()

	select {
	case <-ctxCli.Done():
		c.logger.Warn(info, zap.String("error", ctxCli.Err().Error()))
		return &models.PingOut{Data: false}, nil

	case reply := <-ch:
		return &models.PingOut{Data: reply.Data}, nil

	case err := <-chErr:
		c.logger.Warn(info, zap.Error(err))
		return &models.PingOut{Data: false}, nil
	}
}

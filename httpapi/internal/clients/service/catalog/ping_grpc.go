package catalog

import (
	"context"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"httpapi/internal/models"
)

// catalogHealthClientGrpc структура gRPC-клиента (третья конкретная фабрика)
type catalogHealthClientGrpc struct {
	pb.CatalogHealthGrpcClient
	logger *zap.Logger
}

func NewCatalogHealthClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) HealthServices {
	return &catalogHealthClientGrpc{
		CatalogHealthGrpcClient: pb.NewCatalogHealthGrpcClient(clientConn),
		logger:                  logger,
	}
}

func (c *catalogHealthClientGrpc) Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error) {
	info := "client grpc catalog service ping"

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
		return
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

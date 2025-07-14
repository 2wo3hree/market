package supplier

import (
	"context"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	
	models "httpapi/internal/models/supplier"
)

// supplierHealthClientGrpc структура gRPC-клиента (третья конкретная фабрика)
type supplierHealthClientGrpc struct {
	pb.SupplierHealthGrpcClient
	logger *zap.Logger
}

func NewSupplierHealthClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) SupplierHealthServices {
	return &supplierHealthClientGrpc{
		SupplierHealthGrpcClient: pb.NewSupplierHealthGrpcClient(clientConn),
		logger:                  logger,
	}
}

func (c *supplierHealthClientGrpc) Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error) {
	info := "client grpc supplier service ping"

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

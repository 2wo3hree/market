package stores

import (
	"go.uber.org/zap"
	"google.golang.org/grpc"

	pb "github.com/market/tools/pkg/store/grpc/gen/store"
)

// storeClientGrpc структура GRPC-клиента (третья конкретная фабрика)
type storeClientGrpc struct {
	pb.StoreGrpcClient
	logger *zap.Logger
}

func NewStoreClientGrpc(clientConn grpc.ClientConnInterface, logger *zap.Logger) StoreServices {
	return &storeClientGrpc{
		StoreGrpcClient: pb.NewStoreGrpcClient(clientConn),
		logger:          logger,
	}
}

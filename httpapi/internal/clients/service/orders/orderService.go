package orders

import (
	"context"
	"time"

	pb "github.com/market/tools/order/grpc/gen"
	"github.com/market/tools/pkg/httptools"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type GrpcClient struct {
	pb.OrderServiceGRPCClient
	logger *zap.Logger
}

func NewOrderServiceGRPC(clientConn grpc.ClientConnInterface, logger *zap.Logger) *GrpcClient {
	return &GrpcClient{
		OrderServiceGRPCClient: pb.NewOrderServiceGRPCClient(clientConn),
		logger:                 logger,
	}
}

func (o *GrpcClient) SearchGrpc(ctx context.Context, in *pb.OrderSearchRequest, opts ...grpc.CallOption) (*pb.OrderSearchResponse, error) {
	ch := make(chan *pb.OrderSearchResponse)
	chErr := make(chan error)

	ctxCli, cancel := context.WithTimeout(ctx, DefaultClientServiceTimeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := o.OrderServiceGRPCClient.SearchGrpc(ctxCli, in)

		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()
	info := "client grpc order service order search items"
	items, err := httptools.SelectChannels[pb.OrderSearchResponse](ctx, ch, chErr, info, in, o.logger)

	return items, err
}
func (o *GrpcClient) ItemGrpc(ctx context.Context, in *pb.OrderSearchItem, opts ...grpc.CallOption) (*pb.OrderResponse, error) {
	ch := make(chan *pb.OrderResponse)
	chErr := make(chan error)

	var timeout time.Duration
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		timeout = DefaultClientServiceTimeout
	}
	timeout = time.Until(deadline) - DefaultDiffTimeout

	ctxCli, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	go func() {
		defer close(ch)
		defer close(chErr)
		response, err := o.OrderServiceGRPCClient.ItemGrpc(ctxCli, in)
		if err != nil {
			chErr <- err
			return
		}
		ch <- response
		return
	}()
	info := "order service grpc item grpc"
	item, err := httptools.SelectChannels[pb.OrderResponse](ctx, ch, chErr, info, in, o.logger)
	return item, err
}
func (o *GrpcClient) CreateGrpc(ctx context.Context, in *pb.OrderCreateRequest, opts ...grpc.CallOption) (*pb.OrderResponse, error) {
	return o.OrderServiceGRPCClient.CreateGrpc(ctx, in)
}
func (o *GrpcClient) UpdateGrpc(ctx context.Context, in *pb.OrderUpdateRequest, opts ...grpc.CallOption) (*pb.OrderResponse, error) {
	return o.OrderServiceGRPCClient.UpdateGrpc(ctx, in)
}
func (o *GrpcClient) DeleteGrpc(ctx context.Context, in *pb.OrderDeleteRequest, opts ...grpc.CallOption) (*pb.OrderDeleteResponse, error) {
	return o.OrderServiceGRPCClient.DeleteGrpc(ctx, in)
}

// ===========================================================================
func (o *GrpcClient) CreateOrderItemGrpc(ctx context.Context, in *pb.OrderItemCreateRequest, opts ...grpc.CallOption) (*pb.OrderItemResponse, error) {
	return o.OrderServiceGRPCClient.CreateOrderItemGrpc(ctx, in)
}
func (o *GrpcClient) UpdateOrderItemGrpc(ctx context.Context, in *pb.OrderItemUpdateRequest, opts ...grpc.CallOption) (*pb.OrderItemResponse, error) {
	return o.OrderServiceGRPCClient.UpdateOrderItemGrpc(ctx, in)
}
func (o *GrpcClient) DeleOrderItemGrpc(ctx context.Context, in *pb.OrderItemDeleteRequest, opts ...grpc.CallOption) (*pb.OrderItemDeleteRequest, error) {
	return o.OrderServiceGRPCClient.DeleOrderItemGrpc(ctx, in)
}

// //////////////////////////////////////////////////////////////
func (o *GrpcClient) HealthChecker(ctx context.Context, in *pb.HealthRequest) (*pb.HealthResponse, error) {
	return o.OrderServiceGRPCClient.HealthChecker(ctx, in)
}

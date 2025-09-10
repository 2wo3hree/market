package orders

import (
	"context"
	"time"

	pb "github.com/market/tools/order/grpc/gen"
	"google.golang.org/grpc"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

type OrderServiceGRPC interface {
	SearchGrpc(ctx context.Context, in *pb.OrderSearchRequest, opts ...grpc.CallOption) (*pb.OrderSearchResponse, error)
	ItemGrpc(ctx context.Context, in *pb.OrderSearchItem, opts ...grpc.CallOption) (*pb.OrderResponse, error)
	CreateGrpc(ctx context.Context, in *pb.OrderCreateRequest, opts ...grpc.CallOption) (*pb.OrderResponse, error)
	DeleteGrpc(ctx context.Context, in *pb.OrderDeleteRequest, opts ...grpc.CallOption) (*pb.OrderDeleteResponse, error)
	UpdateGrpc(ctx context.Context, in *pb.OrderUpdateRequest, opts ...grpc.CallOption) (*pb.OrderResponse, error)

	HealthChecker(ctx context.Context, in *pb.HealthRequest) (*pb.HealthResponse, error)

	CreateOrderItemGrpc(ctx context.Context, in *pb.OrderItemCreateRequest, opts ...grpc.CallOption) (*pb.OrderItemResponse, error)
	UpdateOrderItemGrpc(ctx context.Context, in *pb.OrderItemUpdateRequest, opts ...grpc.CallOption) (*pb.OrderItemResponse, error)
	DeleOrderItemGrpc(ctx context.Context, in *pb.OrderItemDeleteRequest, opts ...grpc.CallOption) (*pb.OrderItemDeleteRequest, error)
}

package services

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"github.com/market/tools/pkg/dbtools"

	pb "github.com/market/tools/pkg/supplier/grpc/gen"
	"supplier/internal/models"
	"supplier/internal/repository"
)

type SupplierServiceGrpc struct {
	pb.UnimplementedSupplierGrpcServiceServer
	repo   repository.SupplierRepository
	logger *zap.Logger
}

func NewSupplierServerGrpc(repo repository.SupplierRepository, logger *zap.Logger) *SupplierServiceGrpc {
	return &SupplierServiceGrpc{
		repo:   repo,
		logger: logger,
	}
}

func (s *SupplierServiceGrpc) SearchGrpc(ctx context.Context, req *pb.SupplierSearchRequest) (*pb.SupplierSearchResponse, error) {
    filter, err := toSupplierFilter(req)
    if err != nil {
        return nil, err
    }

    suppliers, err := s.repo.Search(ctx, filter)
    if err != nil {
        s.logger.Error("failed to search suppliers", zap.Error(err))
        return nil, status.Error(codes.Internal, "failed to search suppliers")
    }

    // Since supplier interface doesn't return total, we'll use the length
    return convertToSearchResponse(suppliers, int64(len(suppliers))), nil
}

func (s *SupplierServiceGrpc) ItemGrpc(ctx context.Context, req *pb.SupplierItemRequest) (*pb.SupplierResponse, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	supplier, err := s.repo.Item(ctx, req.GetId())
	if err != nil {
		s.logger.Error("failed to get supplier", zap.Error(err))
		return nil, status.Error(codes.NotFound, "supplier not found")
	}

	return convertToSupplierResponse(supplier), nil
}

func (s *SupplierServiceGrpc) CreateGrpc(ctx context.Context, req *pb.SupplierCreateRequest) (*pb.SupplierResponse, error) {
	supplier, err := toSupplierModel(req)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.Create(ctx, supplier)
	if err != nil {
		s.logger.Error("failed to create supplier", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to create supplier")
	}

	return convertToSupplierResponse(created), nil
}

func (s *SupplierServiceGrpc) UpdateGrpc(ctx context.Context, req *pb.SupplierUpdateRequest) (*pb.SupplierResponse, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	supplier := &models.Supplier{
		Id:          req.GetId(),
		Name:        req.GetName(),
		Address:     req.GetAddress(),
		Phone1:      req.GetPhone1(),
		Phone2:      dbtools.ToSqlNullString(req.GetPhone2()),
		Lat:         req.GetLat(),
		Lon:         req.GetLon(),
		Status:      models.SupplierStatus(req.GetStatus()),
		Description: dbtools.ToSqlNullString(req.GetDescription()),
		UpdatedBy:   dbtools.ToSqlNullInt64(req.GetUpdatedBy()),
	}

	updated, err := s.repo.Update(ctx, supplier)
	if err != nil {
		s.logger.Error("failed to update supplier", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to update supplier")
	}

	return convertToSupplierResponse(updated), nil
}

func (s *SupplierServiceGrpc) DeleteGrpc(ctx context.Context, req *pb.SupplierDeleteRequest) (*pb.SupplierDeleteResponse, error) {
	if req.GetId() == 0 || req.GetDeletedBy() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id and deleted_by are required")
	}

	deletedAt, err := s.repo.Delete(ctx, req.GetDeletedBy(), req.GetId())
	if err != nil {
		s.logger.Error("failed to delete supplier", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to delete supplier")
	}

	return &pb.SupplierDeleteResponse{
		Time: deletedAt.Format(time.RFC3339),
	}, nil
}

func (s *SupplierServiceGrpc) GetProductsGrpc(ctx context.Context, req *pb.SupplierProductsRequest) (*pb.SupplierProductsResponse, error) {
	if req.GetSupplierId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "supplier_id is required")
	}

	products, err := s.repo.GetSupplierProducts(ctx, req.GetSupplierId())
	if err != nil {
		s.logger.Error("failed to get supplier products", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get products")
	}

	return convertToProductsResponse(products), nil
}

// THE FOLLOWING CODE IS "TODO: FOR KAFKA INTEGRATION"
// func (s *SupplierServiceGrpc) HandleOrderProcessedGrpc(ctx context.Context, event *pb.OrderProcessedEvent) (*pb.Empty, error) {
// 	processedEvent := toOrderProcessedEvent(event)
// 	if processedEvent == nil {
// 		return nil, status.Error(codes.InvalidArgument, "invalid event data")
// 	}

// 	// Handle each item in the order
// 	for _, item := range processedEvent.Items {
// 		product := &models.SupplierProduct{
// 			SupplierId:       processedEvent.SupplierId,
// 			ProductId:        item.ProductId,
// 			Price:            item.Price,
// 			MinOrderQuantity: item.Quantity,
// 		}

// 		if err := s.repo.AddProductToSupplier(ctx, product); err != nil {
// 			s.logger.Error("failed to process order item", 
// 				zap.Error(err),
// 				zap.Int64("product_id", item.ProductId))
// 			return nil, status.Error(codes.Internal, "failed to process order")
// 		}
// 	}

// 	return &pb.Empty{}, nil
// }
package services

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"supplier/internal/models"
	"supplier/internal/repository"
)

type SupplierServiceRpc struct {
	repo   repository.SupplierRepository
	logger *zap.Logger
}

func NewSupplierService(repo repository.SupplierRepository, logger *zap.Logger) *SupplierServiceRpc {
	return &SupplierServiceRpc{
		repo:   repo,
		logger: logger,
	}
}

func (s *SupplierServiceRpc) Search(in *models.SupplierSearchIn, out *models.SupplierSearchOut) error {
	ctx, cancel := context.WithTimeout(context.Background(), in.Timeout-DiffTimeout)
	defer cancel()

	suppliers, err := s.repo.Search(ctx, in.ToFilter())
	if err != nil {
		s.logger.Error("failed to search suppliers", zap.Error(err))
		return status.Error(codes.Internal, "failed to search suppliers")
	}

	*out = *models.ConvertSuppliersToSearchOut(suppliers)
	return nil
}

func (s *SupplierServiceRpc) Item(in *models.SupplierItemIn, out *models.SupplierOut) error {
	ctx, cancel := context.WithTimeout(context.Background(), in.Timeout-DiffTimeout)
	defer cancel()

	supplier, err := s.repo.Item(ctx, in.Id)
	if err != nil {
		s.logger.Error("failed to get supplier", zap.Error(err))
		return status.Error(codes.NotFound, "supplier not found")
	}

	*out = *models.ConvertSupplierToOut(supplier)
	return nil
}

func (s *SupplierServiceRpc) Create(in *models.SupplierCreateIn, out *models.SupplierOut) error {
	ctx, cancel := context.WithTimeout(context.Background(), in.Timeout-DiffTimeout)
	defer cancel()

	supplier := in.ToModel()
	created, err := s.repo.Create(ctx, supplier)
	if err != nil {
		s.logger.Error("failed to create supplier", zap.Error(err))
		return status.Error(codes.Internal, "failed to create supplier")
	}

	*out = *models.ConvertSupplierToOut(created)
	return nil
}

func (s *SupplierServiceRpc) Update(in *models.SupplierUpdateIn, out *models.SupplierOut) error {
	ctx, cancel := context.WithTimeout(context.Background(), in.Timeout-DiffTimeout)
	defer cancel()

	supplier := in.ToModel()
	updated, err := s.repo.Update(ctx, supplier)
	if err != nil {
		s.logger.Error("failed to update supplier", zap.Error(err))
		return status.Error(codes.Internal, "failed to update supplier")
	}

	*out = *models.ConvertSupplierToOut(updated)
	return nil
}

func (s *SupplierServiceRpc) Delete(in *models.SupplierDeleteIn, out *models.SupplierDeleteOut) error {
	ctx, cancel := context.WithTimeout(context.Background(), in.Timeout-DiffTimeout)
	defer cancel()

	deletedAt, err := s.repo.Delete(ctx, in.DeletedBy, in.Id)
	if err != nil {
		s.logger.Error("failed to delete supplier", zap.Error(err))
		return status.Error(codes.Internal, "failed to delete supplier")
	}

	*out = models.SupplierDeleteOut{Time: deletedAt}
	return nil
}

func (s *SupplierServiceRpc) HandleOrderProcessed(ctx context.Context, event *models.OrderProcessedEvent) error {
	for _, item := range event.Items {
		product := &models.SupplierProduct{
			SupplierId:       event.SupplierId,
			ProductId:        item.ProductId,
			Price:            item.Price,
			MinOrderQuantity: item.Quantity,
		}

		if err := s.repo.AddProductToSupplier(ctx, product); err != nil {
			s.logger.Error("failed to process order item", 
				zap.Error(err),
				zap.Int64("product_id", item.ProductId))
			return status.Error(codes.Internal, "failed to process order")
		}
	}
	return nil
}
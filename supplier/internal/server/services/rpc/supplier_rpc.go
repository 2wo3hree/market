package rpc

import (
	"context"
	"database/sql"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"

	"supplier/internal/models"
	"supplier/internal/repository"
)

const (
    DefaultServiceTimeout = 15 * time.Second  // Increased from 3s
    DiffTimeout           = 1 * time.Second   // Increased buffer
)

type SupplierService struct {
	repo   repository.SupplierRepository
	logger *zap.Logger
}

func NewSupplierService(repo repository.SupplierRepository, logger *zap.Logger) *SupplierService {
	return &SupplierService{
		repo:   repo,
		logger: logger,
	}
}

func (s *SupplierService) Search(in *models.SupplierSearchIn, out *models.SupplierListOut) error {
	
	info := "rpc supplier service search items"

	// input validation
	if in == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	// context with timeout
	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, DefaultServiceTimeout-DiffTimeout)
	defer cancel()

	// channels for results and errors
	ch := make(chan *[]*models.Supplier) // pointer to slice of suppliers
	chErr := make(chan error)

	// goroutine for repository call
	go func() {
		defer close(ch)
		defer close(chErr)

		// call repository search with filter
		result, err := s.repo.Search(realCtx, in.ToFilter())
		if err != nil {
			chErr <- err
			return
		}

		// send pointer to result slice
		ch <- &result
	}()

	// w8 for results
	itemsPtr, err := httptools.SelectChannels[[]*models.Supplier](ctx, ch, chErr, info, in, s.logger)
	if err != nil {
		return err
	}

	// dereference the pointer before conversion to avoid type mismatch
	items := *itemsPtr

	// convert repo-models to output dtos
	*out = *models.ConvertSuppliersToSearchOut(items, int64(len(items)))

	return nil
}

func (s *SupplierService) Item(in *models.SupplierItemIn, out *models.SupplierOut) error {
	
	info := "rpc supplier service get item"

	if in == nil || in.Id == 0 {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, DefaultServiceTimeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Supplier)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.Item(realCtx, in.Id)
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
	}()

	item, err := httptools.SelectChannels[models.Supplier](ctx, ch, chErr, info, in, s.logger)
	if err != nil {
		return err
	}

	*out = *models.ConvertSupplierToOut(item)
	
	return nil
}

func (s *SupplierService) Create(in *models.SupplierCreateIn, out *models.SupplierOut) error {
	
	info := "rpc supplier service create item"

	if in == nil {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, DefaultServiceTimeout-DiffTimeout)
	defer cancel()

	ch := make(chan *models.Supplier)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		supplier := in.ToModel()
		result, err := s.repo.Create(realCtx, supplier)
		if err != nil {
			chErr <- err
			return
		}

		ch <- result
	}()

	item, err := httptools.SelectChannels[models.Supplier](ctx, ch, chErr, info, in, s.logger)
	if err != nil {
		return err
	}

	*out = *models.ConvertSupplierToOut(item)
	
	return nil
}

func (s *SupplierService) Update(in *models.SupplierUpdateIn, out *models.SupplierOut) error {
    if in == nil || in.Id == 0 {
        s.logger.Warn("Invalid update input", 
            zap.Any("input", in))
        return status.Error(codes.InvalidArgument, "invalid input")
    }

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    // First get the existing supplier to ensure it exists
    existing, err := s.repo.Item(ctx, in.Id)
    if err != nil {
        s.logger.Error("Failed to get supplier for update",
            zap.Int64("id", in.Id),
            zap.Error(err))
        return status.Error(codes.NotFound, "supplier not found")
    }

    s.logger.Debug("Update request received",
        zap.Int64("id", in.Id),
        zap.Int("status", in.Status),
        zap.Int64("updated_by", in.UpdatedBy))

    // Update only the changed fields
    updateData := &models.Supplier{
        Id:          in.Id,
        Name:        existing.Name,        // Keep existing if not provided
        Address:     existing.Address,     // Keep existing if not provided
        Phone1:      existing.Phone1,      // Keep existing if not provided
        Phone2:      existing.Phone2,      // Keep existing if not provided
        Lat:         existing.Lat,         // Keep existing if not provided
        Lon:         existing.Lon,         // Keep existing if not provided
        Status:      models.SupplierStatus(in.Status),
        Description: existing.Description, // Keep existing if not provided
        UpdatedBy:   sql.NullInt64{Int64: in.UpdatedBy, Valid: true},
    }

    updated, err := s.repo.Update(ctx, updateData)
    if err != nil {
        s.logger.Error("Update operation failed",
            zap.Int64("id", in.Id),
            zap.Error(err))
        return status.Errorf(codes.Internal, "update failed: %v", err)
    }

    *out = *models.ConvertSupplierToOut(updated)
    return nil
}

func (s *SupplierService) Delete(in *models.SupplierDeleteIn, out *time.Time) error {
    if in == nil || in.Id == 0 || in.DeletedBy == 0 {
        s.logger.Warn("Invalid delete input",
            zap.Any("input", in))
        return status.Error(codes.InvalidArgument, "invalid input")
    }

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    // First verify the supplier exists
    if _, err := s.repo.Item(ctx, in.Id); err != nil {
        s.logger.Warn("Supplier not found for deletion",
            zap.Int64("id", in.Id),
            zap.Error(err))
        return status.Error(codes.NotFound, "supplier not found")
    }


    // Now delete the supplier
    deletedAt, err := s.repo.Delete(ctx, in.DeletedBy, in.Id)
    if err != nil {
        s.logger.Error("Delete operation failed",
            zap.Int64("id", in.Id),
            zap.Error(err))
        return status.Error(codes.Internal, "delete failed")
    }

    *out = *deletedAt
    return nil
}

func (s *SupplierService) GetProducts(in *models.SupplierProductsIn, out *[]models.SupplierProductOut) error {
	
	info := "rpc supplier service get products"

	if in == nil || in.SupplierId == 0 {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, DefaultServiceTimeout-DiffTimeout)
	defer cancel()

	// channel must match our SelectChannels
	ch := make(chan *[]*models.SupplierProduct)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.GetSupplierProducts(realCtx, in.SupplierId)
		if err != nil {
			chErr <- err
			return
		}

		ch <- &result
	}()

	// get pointer to slice from SelectChannels
	productsPtr, err := httptools.SelectChannels[[]*models.SupplierProduct](ctx, ch, chErr, info, in, s.logger)
	if err != nil {
		return err
	}

	// dereference the pointer to get the slice
	products := *productsPtr

	productOuts := make([]models.SupplierProductOut, len(products))
	for i, p := range products {
		productOuts[i] = models.ConvertSupplierProductToOut(p) // p is a pointer (*SupplierProduct)
	}

	*out = productOuts
	
	return nil
}

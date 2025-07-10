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
    DefaultServiceTimeout = 15 * time.Second
    DiffTimeout           = 1 * time.Second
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
    
	s.logger.Info("Update request started",
        zap.Any("input", in),
        zap.Stack("stacktrace"))
    
	if in == nil {
        s.logger.Warn("Nil update input")
        return status.Error(codes.InvalidArgument, "nil input")
    }

    ctx, cancel := context.WithTimeout(context.Background(), DefaultServiceTimeout-DiffTimeout)
    defer cancel()

    // Convert UpdateIn to Supplier model
    updateData := &models.Supplier{
        Id:          in.Id,
        Name:        in.Name,
        Address:     in.Address,
        Phone1:      in.Phone1,
        Phone2:      sql.NullString{String: in.Phone2, Valid: in.Phone2 != ""},
        Lat:         in.Lat,
        Lon:         in.Lon,
        Status:      models.SupplierStatus(in.Status),
        Description: sql.NullString{String: in.Description, Valid: in.Description != ""},
        UpdatedBy:   sql.NullInt64{Int64: in.UpdatedBy, Valid: true},
    }

    ch := make(chan *models.Supplier)
    chErr := make(chan error)

    go func() {
        defer close(ch)
        defer close(chErr)

        updated, err := s.repo.Update(ctx, updateData)
        if err != nil {
            s.logger.Error("Repository update failed",
                zap.Error(err),
                zap.Any("input", updateData))
            chErr <- err
            return
        }
        ch <- updated
    }()

    item, err := httptools.SelectChannels[models.Supplier](ctx, ch, chErr, "supplier update", in, s.logger)
    if err != nil {
        s.logger.Error("Update failed completely",
            zap.Error(err),
            zap.Any("original_input", in),
            zap.Any("db_input", updateData))
        return status.Errorf(codes.Internal, "update failed: %v", err)
    }

    *out = *models.ConvertSupplierToOut(item)
    return nil
}

func (s *SupplierService) Delete(in *models.SupplierDeleteIn, out *models.SupplierDeleteOut) error {
    ctx, cancel := context.WithTimeout(context.Background(), DefaultServiceTimeout-DiffTimeout)
    defer cancel()

    deletedAt, err := s.repo.Delete(ctx, in.Id, in.DeletedBy)
    if err != nil {
        s.logger.Error("Delete failed",
            zap.Int64("id", in.Id),
            zap.Error(err))
        return status.Error(codes.Internal, "delete failed")
    }
    
    out.DeletedAt = deletedAt
    out.Success = deletedAt != nil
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

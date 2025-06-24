package services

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
	DefaultServiceTimeout = 3 * time.Second
	DiffTimeout          = 500 * time.Microsecond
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

func (s *SupplierServiceRpc) Search(in *models.SupplierSearchIn, out *models.SupplierListOut) error {
	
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

func (s *SupplierServiceRpc) Item(in *models.SupplierItemIn, out *models.SupplierOut) error {
	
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

func (s *SupplierServiceRpc) Create(in *models.SupplierCreateIn, out *models.SupplierOut) error {
	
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

func (s *SupplierServiceRpc) Update(in *models.SupplierUpdateIn, out *models.SupplierOut) error {
	
	info := "rpc supplier service update item"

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

		supplier := &models.Supplier{
			Id:          in.Id,
			Name:        in.Name,
			Address:     in.Address,
			Phone1:      in.Phone1,
			Phone2:      sql.NullString{String: in.Phone2, Valid: in.Phone2 != ""},
			Lat:         in.Lat,
			Lon:         in.Lon,
			Status:      models.SupplierStatusFromString(in.Status),
			Description: sql.NullString{String: in.Description, Valid: in.Description != ""},
			UpdatedBy:   sql.NullInt64{Int64: in.UpdatedBy, Valid: true},
		}

		result, err := s.repo.Update(realCtx, supplier)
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

func (s *SupplierServiceRpc) Delete(in *models.SupplierDeleteIn, out *time.Time) error {
	
	info := "rpc supplier service delete item"

	if in == nil || in.Id == 0 || in.DeletedBy == 0 {
		s.logger.Warn(info, zap.String("error", errors.StatusInvalidArgumentError), zap.Any("in", in))
		return status.Error(codes.InvalidArgument, errors.StatusInvalidArgumentError)
	}

	ctx := context.Background()
	realCtx, cancel := context.WithTimeout(ctx, DefaultServiceTimeout-DiffTimeout)
	defer cancel()

	ch := make(chan *time.Time)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)

		result, err := s.repo.Delete(realCtx, in.DeletedBy, in.Id)
		if err != nil {
			chErr <- err
			return
		}

		// send *time.Time directly (with no &)
		ch <- result
	}()

	deletedAt, err := httptools.SelectChannels[time.Time](ctx, ch, chErr, info, in, s.logger)
	if err != nil {
		return err
	}

	*out = *deletedAt
	
	return nil
}

func (s *SupplierServiceRpc) GetProducts(in *models.SupplierProductsIn, out *[]models.SupplierProductOut) error {
	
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

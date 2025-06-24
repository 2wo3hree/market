package contracts

import (
	"context"
	"time"

	"supplier/internal/models"
)

const (
	DefaultServiceTimeout = 3 * time.Second
	DiffTimeout          = 500 * time.Microsecond
)

type SupplierService interface {
	Search(ctx context.Context, filter *models.SuppliersFilter) ([]*models.Supplier, error)
	Item(ctx context.Context, id int64) (*models.Supplier, error)
	Create(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error)
	Update(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error)
	Delete(ctx context.Context, id int64, deletedBy int64) error
	GetProducts(ctx context.Context, supplierID int64) ([]*models.SupplierProduct, error)
	// HandleOrderProcessed(ctx context.Context, event *models.OrderProcessedEvent) error
}

type HealthService interface {
	Ping(ctx context.Context) (bool, error)
}

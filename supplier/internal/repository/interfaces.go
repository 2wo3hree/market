package repository

import (
	"context"
	"time"

	"github.com/market/tools/pkg/dbtools"

	"supplier/internal/models"
)

const DefaultRepositoryTimeout = 2 * time.Second

// SuppliersRepository handles layer operations for suppliers
type SuppliersRepository interface {
    dbtools.TxRepository
    Search(ctx context.Context, filter *models.SuppliersFilter) ([]*models.Supplier, error)
    Item(ctx context.Context, id int64) (*models.Supplier, error)
    Create(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error)
    Update(ctx context.Context, supplier *models.Supplier) (*models.Supplier, error)
    Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error)
    GetSupplierProducts(ctx context.Context, supplierID int64) ([]*models.SupplierProduct, error)
    AddProductToSupplier(ctx context.Context, product *models.SupplierProduct) error
    UpdateSupplierProduct(ctx context.Context, product *models.SupplierProduct) error
}

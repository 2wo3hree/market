package repository

import (
	"context"
	"time"

	"github.com/market/tools/pkg/dbtools"

	"warehouse/internal/models"
)

const DefaultRepositoryTimeout = 2 * time.Second

// WarehouseRepository интерфейс хранилища категорий и подкатегорий товаров
type WarehouseRepository interface {
	dbtools.TxRepository
	Search(ctx context.Context, filter *models.WarehousesFilter) ([]*models.Warehouse, error)
	Item(ctx context.Context, id int64) (*models.Warehouse, error)
	Create(ctx context.Context, item *models.Warehouse) (*models.Warehouse, error)
	Update(ctx context.Context, item *models.Warehouse) (*models.Warehouse, error)
	Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error)
}

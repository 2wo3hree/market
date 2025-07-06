package repository

import (
	"context"
	"time"

	"store/internal/models"

	"github.com/market/tools/pkg/dbtools"
)

const DefaultRepositoryTimeout = 2 * time.Second

type StoreRepository interface {
	dbtools.TxRepository
	Search(ctx context.Context, filter *models.StoresFilter) ([]*models.Store, error)
	// Item(ctx context.Context, id int64) (*models.Category, error)
	// Create(ctx context.Context, item *models.Category) (*models.Category, error)
	// Update(ctx context.Context, item *models.Category) (*models.Category, error)
	// Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error)
}

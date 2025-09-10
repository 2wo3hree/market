package repository

import (
	"context"
	"time"

	"github.com/market/tools/pkg/dbtools"

	"catalog/internal/models"
)

const DefaultRepositoryTimeout = 2 * time.Second

// CategoryRepository интерфейс хранилища категорий и подкатегорий товаров
type CategoryRepository interface {
	dbtools.TxRepository
	Search(ctx context.Context, filter *models.CategoriesFilter) ([]*models.Category, error)
	Item(ctx context.Context, id int64) (*models.Category, error)
	Create(ctx context.Context, item *models.Category) (*models.Category, error)
	Update(ctx context.Context, item *models.Category) (*models.Category, error)
	Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error)
}

// AttributeRepository интерфейс хранилища атрибутов
type AttributeRepository interface {
	dbtools.TxRepository
	Search(ctx context.Context, filter *models.AttributeFilter) ([]*models.Attribute, error)
	Item(ctx context.Context, id int64) (*models.Attribute, error)
	Create(ctx context.Context, item *models.Attribute) (*models.Attribute, error)
	Update(ctx context.Context, item *models.Attribute) (*models.Attribute, error)
	Delete(ctx context.Context, id int64) error
}

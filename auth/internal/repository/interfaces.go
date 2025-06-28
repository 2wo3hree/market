package repository

import (
	"context"
	"time"

	"github.com/market/tools/pkg/dbtools"

	"auth/internal/models"
)

const DefaultRepositoryTimeout = 2 * time.Second

// UserRepository - интерфейс для работы с пользователями
type UserRepository interface {
	dbtools.TxRepository
	Search(ctx context.Context, filter *models.UsersFilter) ([]*models.User, error)
	Item(ctx context.Context, id int64) (*models.User, error)
	Create(ctx context.Context, item *models.User) (*models.User, error)
	Update(ctx context.Context, item *models.User) (*models.User, error)
	Delete(ctx context.Context, deleteBy, id int64) (*time.Time, error)
}

package auth

import (
	"context"
	"time"

	"httpapi/internal/models"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

// UserService интерфейс для работы с сервисом пользователей
type UserServices interface {
	Search(ctx context.Context, in *models.UserSearchIn) (*models.UserSearchOut, error)
	Item(ctx context.Context, id int64) (*models.UserOut, error)
	Create(ctx context.Context, in *models.UserCreateIn) (*models.UserOut, error)
	Update(ctx context.Context, in *models.UserUpdateIn) (*models.UserOut, error)
	Delete(ctx context.Context, in *models.UserDeleteIn) (*models.UserDeleteOut, error)
}

// HealthService интерфейс для проверки работоспособности сервиса пользователей
type HealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

package catalog

import (
	"context"
	"time"

	"httpapi/internal/models"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

//go:generate mockgen -source=interface.go

type CategoryServices interface {
	Search(ctx context.Context, in *models.CategorySearchIn) (*models.CategorySearchOut, error)
	Item(ctx context.Context, in int64) (*models.CategoryOut, error)
	Create(ctx context.Context, in *models.CategoryCreateIn) (*models.CategoryOut, error)
	Update(ctx context.Context, in *models.CategoryUpdateIn) (*models.CategoryOut, error)
	Delete(ctx context.Context, in *models.CategoryDeleteIn) (*models.CategoryDeleteOut, error)
}

type HealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

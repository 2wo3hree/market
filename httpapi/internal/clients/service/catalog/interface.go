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

type AttributeServices interface {
	Search(ctx context.Context, in *models.AttributeSearchIn) (*models.AttributeSearchOut, error)
	Item(ctx context.Context, in *models.AttributeItemIn) (*models.AttributeOut, error)
	Create(ctx context.Context, in *models.AttributeCreateIn) (*models.AttributeOut, error)
	Update(ctx context.Context, in *models.AttributeUpdateIn) (*models.AttributeOut, error)
	Delete(ctx context.Context, in *models.AttributeDeleteIn) (*models.AttributeDeleteOut, error)
}

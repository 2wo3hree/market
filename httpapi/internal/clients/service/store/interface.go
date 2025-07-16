package store

import (
	"context"
	"time"

	models "httpapi/internal/models/store"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

//go:generate mockgen -source=interface.go

type StoreServices interface {
	Search(ctx context.Context, in *models.CategorySearchIn) (*models.CategorySearchOut, error)
	Item(ctx context.Context, in int64) (*models.S, error)
	Create(ctx context.Context, in *models.CategoryCreateIn) (*models.CategoryOut, error)
	Update(ctx context.Context, in *models.CategoryUpdateIn) (*models.CategoryOut, error)
	Delete(ctx context.Context, in *models.CategoryDeleteIn) (*models.CategoryDeleteOut, error)
}

type HealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

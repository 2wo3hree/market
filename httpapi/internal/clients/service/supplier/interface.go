package supplier

import (
	"context"
	"time"

	"httpapi/internal/models"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

//go:generate mockgen -source=interface.go

type SuppliersServices interface {
	Search(ctx context.Context, in *models.SuppliersSearchIn) (*models.SuppliersSearchOut, error)
	Item(ctx context.Context, in int64) (*models.SuppliersOut, error)
	Create(ctx context.Context, in *models.SuppliersCreateIn) (*models.SuppliersOut, error)
	Update(ctx context.Context, in *models.SuppliersUpdateIn) (*models.SuppliersOut, error)
	Delete(ctx context.Context, in *models.SuppliersDeleteIn) (*models.SuppliersDeleteOut, error)
}

type HealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

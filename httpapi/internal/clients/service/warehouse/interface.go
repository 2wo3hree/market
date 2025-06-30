package warehouse

import (
	"context"
	"time"

	"httpapi/internal/models"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

//go:generate mockgen -source=interface.go

type WarehouseServices interface {
	Search(ctx context.Context, in *models.WarehouseSearchIn) (*models.WarehouseSearchOut, error)
	Item(ctx context.Context, in int64) (*models.WarehouseOut, error)
	Create(ctx context.Context, in *models.WarehouseCreateIn) (*models.WarehouseOut, error)
	Update(ctx context.Context, in *models.WarehouseUpdateIn) (*models.WarehouseOut, error)
	Delete(ctx context.Context, in *models.WarehouseDeleteIn) (*models.WarehouseDeleteOut, error)
}

type HealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

package warehouse

import (
	"context"
	"time"

	"httpapi/internal/models"
	"httpapi/internal/models/warehouse"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

//go:generate mockgen -source=interface.go

type WarehouseServices interface {
	Search(ctx context.Context, in *warehouse.WarehouseSearchIn) (*warehouse.WarehouseSearchOut, error)
	Item(ctx context.Context, in int64) (*warehouse.WarehouseOut, error)
	Create(ctx context.Context, in *warehouse.WarehouseCreateIn) (*warehouse.WarehouseOut, error)
	Update(ctx context.Context, in *warehouse.WarehouseUpdateIn) (*warehouse.WarehouseOut, error)
	Delete(ctx context.Context, in *warehouse.WarehouseDeleteIn) (*warehouse.WarehouseDeleteOut, error)
}

type HealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

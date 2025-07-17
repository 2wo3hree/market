package stores

import (
	"context"
	"time"

	models "httpapi/internal/models/store"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

//go:generate mockgen -source=interface.go

type StoreServices interface {
	Search(ctx context.Context, in *models.StoreSearchIn) (*models.StoreSearchOut, error)
	Item(ctx context.Context, in int64) (*models.StoreItemIn, error)
	Create(ctx context.Context, in *models.StoreCreateIn) (*models.StoreOut, error)
	Update(ctx context.Context, in *models.StoreUpdateIn) (*models.StoreOut, error)
	Delete(ctx context.Context, in *models.StoreDeleteIn) (*models.StoreDeleteOut, error)
}

type HealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

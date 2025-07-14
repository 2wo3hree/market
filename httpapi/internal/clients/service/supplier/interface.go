package supplier

import (
	"context"
	"time"

	models "httpapi/internal/models/supplier"
)

const DefaultClientServiceTimeout = 4 * time.Second
const DefaultDiffTimeout = 1 * time.Second

//go:generate mockgen -destination=mocks/mock_supplier.go -package=mocks . SupplierServices,SupplierHealthServices

type SupplierServices interface {
	Search(ctx context.Context, in *models.SupplierSearchIn) (*models.SupplierSearchOut, error)
	Item(ctx context.Context, in int64) (*models.SupplierOut, error)
	Create(ctx context.Context, in *models.SupplierCreateIn) (*models.SupplierOut, error)
	Update(ctx context.Context, in *models.SupplierUpdateIn) (*models.SupplierOut, error)
	Delete(ctx context.Context, in *models.SupplierDeleteIn) (*models.SupplierDeleteOut, error)
}

type SupplierHealthServices interface {
	Ping(ctx context.Context, in *models.PingIn) (*models.PingOut, error)
}

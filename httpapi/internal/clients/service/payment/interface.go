package payment

import (
	"context"
	"time"

	"httpapi/internal/models"
)

// DefaultClientServiceTimeout дефолтный таймаут для клиентских сервисов
const DefaultClientServiceTimeout = 5 * time.Second
const DefaultDiffTimeout = 1 * time.Second

// PaymentMethodServiceInterface интерфейс для работы с методами платежей
type PaymentMethodServiceInterface interface {
	Search(ctx context.Context, in *models.PaymentMethodSearchIn) (*models.PaymentMethodSearchOut, error)
	Item(ctx context.Context, in int64) (*models.PaymentMethodOut, error)
	Create(ctx context.Context, in *models.PaymentMethodCreateIn) (*models.PaymentMethodOut, error)
	Update(ctx context.Context, in *models.PaymentMethodUpdateIn) (*models.PaymentMethodOut, error)
	Delete(ctx context.Context, in *models.PaymentMethodDeleteIn) (*models.PaymentMethodDeleteOut, error)
}

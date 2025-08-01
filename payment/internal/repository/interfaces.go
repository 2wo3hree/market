package repository

import (
	"context"
	"time"

	"github.com/market/tools/pkg/dbtools"

	"payment/internal/model"
)

const DefaultRepositoryTimeout = 2 * time.Second

// PaymentMethodRepository интерфейс репозитория для работы с платежными методами
type PaymentMethodRepository interface {
	dbtools.TxRepository
	Search(ctx context.Context, filter *model.PaymentMethodsFilter) ([]*model.PaymentMethod, error)
	GetByID(ctx context.Context, id int64) (*model.PaymentMethod, error)
	Create(ctx context.Context, method *model.PaymentMethod) (*model.PaymentMethod, error)
	Update(ctx context.Context, method *model.PaymentMethod) (*model.PaymentMethod, error)
	Delete(ctx context.Context, deletedBy, id int64) (*time.Time, error)
}

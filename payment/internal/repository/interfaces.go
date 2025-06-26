package repository

import (
	"context"
	"payment/internal/model"
)

// PaymentMethodRepository интерфейс репозитория для работы с платежными методами
type PaymentMethodRepository interface {
	Search(ctx context.Context) ([]*model.PaymentMethod, error)
	GetByID(ctx context.Context, id int64) (*model.PaymentMethod, error)
	Create(ctx context.Context, method *model.PaymentMethod) error
	Update(ctx context.Context, method *model.PaymentMethod) error
	Delete(ctx context.Context, id int64, deletedBy int64) error
}

package repository

import (
	"context"
	"orders/internal/models"

	"github.com/market/tools/pkg/dbtools"
)

type OrderRepository interface {
	dbtools.TxRepository
	Search(ctx context.Context, filters *models.OrderFilter) ([]*models.Order, error)
	Item(ctx context.Context, request_number string) (*models.Order, error)
	Create(ctx context.Context, order *models.Order) (*models.Order, error)
	Update(ctx context.Context, order *models.Order, reqNumber string) (*models.Order, error)
	Delete(ctx context.Context, request_number string, userID int) (int, error)
	CreateOrderItems(ctx context.Context, items []*models.OrderItem, reqNumber string) ([]*models.OrderItem, error)
	DeleteOrderItem(ctx context.Context, itemID, userID int64) error
	UpdateOrderItem(ctx context.Context, item *models.OrderItem, id int64) (*models.OrderItem, error)
}

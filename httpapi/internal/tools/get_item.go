package tools

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	errors "github.com/market/tools/pkg/helpers"
)

const DefaultHandlersTimeout = 5 * time.Second

// itemCatalog - общий интерфейс хранилища сущностей
type itemCatalog[T any] interface {
	Item(ctx context.Context, id int64) (*T, error)
}

// T - *models.Item

// NewItem - конструктор шаблона поиска сущности в каталоге
func NewItem[T any](input itemCatalog[T], c *fiber.Ctx) (*T, error) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(c.Context(), DefaultHandlersTimeout)
	defer cancel()

	item, err := input.Item(ctx, int64(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New(errors.StatusItemNotFound)
	}

	return item, nil
}

// GetItem - шаблонная функция поиска сущности в каталоге
func GetItem[T any](input itemCatalog[T], c *fiber.Ctx) (*T, error) {
	return NewItem[T](input, c)
}

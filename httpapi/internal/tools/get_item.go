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

// itemSupplier - общий интерфейс хранилища supplier
type itemSupplier[T any] interface {
	Item(ctx context.Context, id int64) (*T, error) // Changed to use same method name
}

// GetItem - универсальная функция для получения элемента
func GetItem[T any, S interface {
	Item(ctx context.Context, id int64) (*T, error)
}](service S, c *fiber.Ctx) (*T, error) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(c.Context(), DefaultHandlersTimeout)
	defer cancel()

	item, err := service.Item(ctx, int64(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New(errors.StatusItemNotFound)
	}

	return item, nil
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

// NewItem - конструктор шаблона поиска supplier
func NewSupplierItem[T any](input itemSupplier[T], c *fiber.Ctx) (*T, error) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return nil, err
	}

	item, err := input.Item(c.Context(), int64(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New(errors.StatusItemNotFound)
	}

	return item, nil
}

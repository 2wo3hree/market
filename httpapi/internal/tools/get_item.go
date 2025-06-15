package tools

import (
	"context"

	"github.com/gofiber/fiber/v2"
	errors "github.com/market/tools/pkg/helpers"
)

// itemCatalog - общий интерфейс хранилища сущностей
type itemCatalog[T any] interface {
	Item(ctx context.Context, id int64) (*T, error)
}

// itemSupplier - общий интерфейс хранилища suppliers
type itemSupplier[T any] interface {
	SupplierItem(ctx context.Context, id int64) (*T, error)
}


// T - *models.Item

// NewItem - конструктор шаблона поиска сущности в каталоге
func NewItem[T any](input itemCatalog[T], c *fiber.Ctx) (*T, error) {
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

// NewItem - конструктор шаблона поиска supplier
func NewSupplierItem[T any](input itemSupplier[T], c *fiber.Ctx) (*T, error) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return nil, err
	}

	item, err := input.SupplierItem(c.Context(), int64(id))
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

func GetSupplier[T any](input itemSupplier[T], c *fiber.Ctx) (*T, error) {
	return NewSupplierItem[T](input, c)
}

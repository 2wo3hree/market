package services

import (
	"time"

	"catalog/internal/models"
)

const DefaultServiceTimeout = 3 * time.Second
const DiffTimeout = 500 * time.Microsecond

// CategoryServices интерфейс сервиса для работы с каталогом продукции
type CategoryServices interface {
	Search(in *models.CategorySearchIn, out *models.CategorySearchOut) error
	Item(in *models.CategoryItemIn, out *models.CategoryOut) error
	Create(in *models.CategoryCreateIn, out *models.CategoryOut) error
	Update(in *models.CategoryUpdateIn, out *models.CategoryOut) error
	Delete(in *models.CategoryDeleteIn, out *models.CategoryDeleteOut) error
}

// HealthServices интерфейс проверки работоспособности сервера
type HealthServices interface {
	Ping(in *models.PingIn, out *models.PingOut) error
}

// AttributeServices интерфейс сервиса для работы с атрибутами
type AttributeServices interface {
	Search(in *models.AttributeSearchIn, out *models.Attributes) error
	Item(in *models.AttributeItemIn, out *models.Attribute) error
	Create(in *models.AttributeCreateIn, out *models.Attribute) error
	Update(in *models.AttributeUpdateIn, out *models.Attribute) error
	Delete(in *models.AttributeDeleteIn, out *models.AttributeDeleteOut) error
}

package warehouse

import (
	"time"

	"warehouse/internal/models"
)

const DefaultServiceTimeout = 3 * time.Second
const DiffTimeout = 500 * time.Microsecond

// WarehousesServices интерфейс сервиса для работы с каталогом продукции
type WarehousesServices interface {
	Search(in *models.WarehouseSearchIn, out *models.WarehouseSearchOut) error
	Item(in *models.WarehouseItemIn, out *models.WarehouseOut) error
	Create(in *models.WarehouseCreateIn, out *models.WarehouseOut) error
	Update(in *models.WarehouseUpdateIn, out *models.WarehouseOut) error
	Delete(in *models.WarehouseDeleteIn, out *models.WarehouseDeleteOut) error
}

// HealthServices интерфейс проверки работоспособности сервера
type HealthServices interface {
	Ping(in *models.PingIn, out *models.PingOut) error
}

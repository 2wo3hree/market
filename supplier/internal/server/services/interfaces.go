package services

import (
	"time"

	"supplier/internal/models"
)

const DefaultServiceTimeout = 3 * time.Second
const DiffTimeout = 500 * time.Microsecond

// SuppliersServices интерфейс сервиса для работы с Suppliers
type SuppliersServices interface {
	Search(in *models.SuppliersSearchIn, out *models.SuppliersSearchOut) error
	Item(in *models.SuppliersItemIn, out *models.SuppliersOut) error
	Create(in *models.SuppliersCreateIn, out *models.SuppliersOut) error
	Update(in *models.SuppliersUpdateIn, out *models.SuppliersOut) error
	Delete(in *models.SuppliersDeleteIn, out *models.SuppliersDeleteOut) error
}

// HealthServices интерфейс проверки работоспособности сервера
type HealthServices interface {
	Ping(in *models.PingIn, out *models.PingOut) error
}

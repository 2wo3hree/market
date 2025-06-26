package services

import (
	"payment/internal/model"
	"time"
)

const DefaultServiceTimeout = 3 * time.Second
const DiffTimeout = 500 * time.Microsecond

// PaymentMethodServices интерфейс сервиса для работы с методами платежей
type PaymentMethodServices interface {
	Search(in *model.PaymentMethodSearchIn, out *model.PaymentMethodSearchOut) error
	Item(in *model.PaymentMethodItemIn, out *model.PaymentMethodOut) error
	Create(in *model.PaymentMethodCreateIn, out *model.PaymentMethodOut) error
	Update(in *model.PaymentMethodUpdateIn, out *model.PaymentMethodOut) error
	Delete(in *model.PaymentMethodDeleteIn, out *model.PaymentMethodDeleteOut) error
}

// HealthServices интерфейс проверки работоспособности сервера
type HealthServices interface {
	Ping(in *model.PingIn, out *model.PingOut) error
}

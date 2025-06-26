package clients

import (
	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/clients/service/payment"
)

// ServicesClients клиенты для работы с сервисами
type ServicesClients struct {
	catalogCategory      catalog.CategoryServices
	catalogHealth        catalog.HealthServices
	paymentMethodService payment.PaymentMethodServiceInterface
}

// NewServicesClients конструктор для ServicesClients
func NewServicesClients() *ServicesClients {
	return &ServicesClients{}
}

// SetCatalogService установка сервиса каталога
func (s *ServicesClients) SetCatalogService(service catalog.CategoryServices) {
	s.catalogCategory = service
}

// GetCatalogService получение сервиса каталога
func (s *ServicesClients) GetCatalogService() catalog.CategoryServices {
	return s.catalogCategory
}

// -------------------------------------------

// SetHealthService установка сервиса проверки здоровья
func (s *ServicesClients) SetHealthService(service catalog.HealthServices) {
	s.catalogHealth = service
}

// GetHealthService получение сервиса проверки здоровья
func (s *ServicesClients) GetHealthService() catalog.HealthServices {
	return s.catalogHealth
}

// -------------------------------------------

// SetPaymentMethodService установка сервиса методов платежей
func (s *ServicesClients) SetPaymentMethodService(service payment.PaymentMethodServiceInterface) {
	s.paymentMethodService = service
}

// GetPaymentMethodService получение сервиса методов платежей
func (s *ServicesClients) GetPaymentMethodService() payment.PaymentMethodServiceInterface {
	return s.paymentMethodService
}

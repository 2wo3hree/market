package clients

import (
	"httpapi/internal/clients/service/auth"
	"httpapi/internal/clients/service/catalog"

	"httpapi/internal/clients/service/orders"
	"httpapi/internal/clients/service/payment"
	"httpapi/internal/clients/service/stores"
	"httpapi/internal/clients/service/supplier"
	"httpapi/internal/clients/service/warehouse"
)

// ServicesClients - клиенты сервисa
type ServicesClients struct {
	catalogAttribute catalog.AttributeServices
	catalogCategory  catalog.CategoryServices
	catalogHealth    catalog.HealthServices
	orderClient      orders.OrderServiceGRPC

	warehouse            warehouse.WarehouseServices
	warehouseHealth      warehouse.HealthServices
	authUser             auth.UserServices
	authHealth           auth.HealthServices
	supplier             supplier.SupplierServices
	supplierHealth       supplier.SupplierHealthServices
	store                stores.StoreServices
	storeHealth          stores.HealthServices
	paymentMethodService payment.PaymentMethodServiceInterface
}

// NewServicesClients - создает экземпляр клиентов сервисов
func NewServicesClients() *ServicesClients {
	return &ServicesClients{}
}

// SetCatalogService - устанавливает клиент сервиса каталога
func (g *ServicesClients) SetCatalogService(catalog catalog.CategoryServices) {
	g.catalogCategory = catalog
}

// GetCatalogService - возвращает клиент сервиса каталога
func (g *ServicesClients) GetCatalogService() catalog.CategoryServices {
	return g.catalogCategory
}

func (g *ServicesClients) SetAttributeService(attr catalog.AttributeServices) {
	g.catalogAttribute = attr
}

func (g *ServicesClients) GetAttributeService() catalog.AttributeServices {
	return g.catalogAttribute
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

// SetAuthService - устанавливает клиент сервиса пользователей
func (g *ServicesClients) SetAuthService(auth auth.UserServices) {
	g.authUser = auth
}

// GetAuthService - возвращает клиент сервиса пользователей
func (g *ServicesClients) GetAuthService() auth.UserServices {
	return g.authUser
}

// -------------------------------------------

// ----------------------------
func (g *ServicesClients) SetOrderService(orders orders.OrderServiceGRPC) {
	if orders == nil {
		return
	}
	g.orderClient = orders
}
func (g *ServicesClients) GetOrderService() orders.OrderServiceGRPC {
	if g.orderClient != nil {
		return g.orderClient
	}
	return nil
}

// SetAuthHealthService - устанавливает клиент сервиса проверки работоспособности сервиса пользователей
func (g *ServicesClients) SetAuthHealthService(health auth.HealthServices) {
	if health == nil {
		return
	}
	g.authHealth = health
}

// GetAuthHealthService - возвращает клиент сервиса проверки работоспособности сервиса пользователей
func (g *ServicesClients) GetAuthHealthService() auth.HealthServices {
	if g.authHealth != nil {
		return g.authHealth
	}
	return nil
}

// -------------------------------------------

func (g *ServicesClients) SetWarehouseService(warehouse warehouse.WarehouseServices) {
	g.warehouse = warehouse
}
func (g *ServicesClients) GetWarehouseService() warehouse.WarehouseServices {
	return g.warehouse
}

// -------------------------------------------

func (g *ServicesClients) SetHealthServiceW(health warehouse.HealthServices) {
	if health == nil {
		return
	}
	g.warehouseHealth = health
}
func (g *ServicesClients) GetHealthServiceW() warehouse.HealthServices {
	if g.warehouseHealth != nil {
		return g.warehouseHealth

	}
	return nil
}

// -------------------------------------------

func (g *ServicesClients) SetSupplierService(supplier supplier.SupplierServices) {
	g.supplier = supplier
}
func (g *ServicesClients) GetSupplierService() supplier.SupplierServices {
	return g.supplier
}

func (g *ServicesClients) SetSupplierHealthService(health supplier.SupplierHealthServices) {
	if health == nil {
		return
	}
	g.supplierHealth = health
}
func (g *ServicesClients) GetSupplierHealthService() supplier.SupplierHealthServices {
	if g.supplierHealth != nil {
		return g.supplierHealth
	}
	return nil
}

// ---------------------------------------------

func (g *ServicesClients) SetStoreService(store stores.StoreServices) {
	g.store = store
}
func (g *ServicesClients) GetStoreService() stores.StoreServices {
	return g.store
}

func (g *ServicesClients) SetStoreHealthService(health stores.HealthServices) {
	if health == nil {
		return
	}
	g.storeHealth = health
}
func (g *ServicesClients) GetStoreHealthService() stores.HealthServices {
	if g.storeHealth != nil {
		return g.storeHealth
	}
	return nil
}

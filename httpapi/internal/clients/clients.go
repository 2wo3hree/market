package clients

import (
	"httpapi/internal/clients/service/auth"
	"httpapi/internal/clients/service/catalog"

	"httpapi/internal/clients/service/orders"

	"httpapi/internal/clients/service/warehouse"
	"httpapi/internal/clients/service/supplier"
)

// ServicesClients - клиенты сервисa
type ServicesClients struct {
	catalogCategory catalog.CategoryServices
	catalogHealth   catalog.HealthServices
	orderClient     orders.OrderServiceGRPC
	catalogAttribute catalog.AttributeServices
	warehouse       warehouse.WarehouseServices
	warehouseHealth warehouse.HealthServices
	authUser        auth.UserServices
	authHealth      auth.HealthServices
	supplier		supplier.SupplierServices
	supplierHealth	supplier.SupplierHealthServices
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

// SetAuthService - устанавливает клиент сервиса пользователей
func (g *ServicesClients) SetAuthService(auth auth.UserServices) {
	g.authUser = auth
}

// GetAuthService - возвращает клиент сервиса пользователей
func (g *ServicesClients) GetAuthService() auth.UserServices {
	return g.authUser
}

// -------------------------------------------

// SetHealthService - устанавливает клиент сервиса проверки работоспособности сервиса каталога
func (g *ServicesClients) SetHealthService(health catalog.HealthServices) {
	if health == nil {
		return
	}
	g.catalogHealth = health
}

// GetHealthService - возвращает клиент сервиса проверки работоспособности сервиса каталога
func (g *ServicesClients) GetHealthService() catalog.HealthServices {
	if g.catalogHealth != nil {
		return g.catalogHealth
	}
	return nil
}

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

// -------------------------------------------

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

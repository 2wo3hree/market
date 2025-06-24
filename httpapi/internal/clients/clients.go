package clients

import (
	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/clients/service/warehouse"
)

type ServicesClients struct {
	catalogCategory catalog.CategoryServices
	catalogHealth   catalog.HealthServices

	warehouse       warehouse.WarehouseServices
	warehouseHealth warehouse.HealthServices
}

func NewServicesClients() *ServicesClients {
	return &ServicesClients{}
}

func (g *ServicesClients) SetCatalogService(catalog catalog.CategoryServices) {
	g.catalogCategory = catalog
}
func (g *ServicesClients) GetCatalogService() catalog.CategoryServices {
	return g.catalogCategory
}

// -------------------------------------------

func (g *ServicesClients) SetHealthService(health catalog.HealthServices) {
	if health == nil {
		return
	}
	g.catalogHealth = health
}
func (g *ServicesClients) GetHealthService() catalog.HealthServices {
	if g.catalogHealth != nil {
		return g.catalogHealth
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

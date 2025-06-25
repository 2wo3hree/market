package clients

import (
	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/clients/service/orders"
)

type ServicesClients struct {
	catalogCategory catalog.CategoryServices
	catalogHealth   catalog.HealthServices
	orderClient     orders.OrderServiceGRPC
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

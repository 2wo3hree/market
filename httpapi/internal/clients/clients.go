package clients

import (
	"httpapi/internal/clients/service/catalog"
)

type ServicesClients struct {
	catalogCategory catalog.CategoryServices
	catalogHealth   catalog.HealthServices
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

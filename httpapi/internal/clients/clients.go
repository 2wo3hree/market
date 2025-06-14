package clients

import (
	"httpapi/internal/clients/service/auth"
	"httpapi/internal/clients/service/catalog"
)

type ServicesClients struct {
	catalogCategory catalog.CategoryServices
	catalogHealth   catalog.HealthServices
	authUser        auth.UserServices
	authHealth      auth.HealthServices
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

func (g *ServicesClients) SetAuthService(auth auth.UserServices) {
	g.authUser = auth
}
func (g *ServicesClients) GetAuthService() auth.UserServices {
	return g.authUser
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

func (g *ServicesClients) SetAuthHealthService(health auth.HealthServices) {
	if health == nil {
		return
	}
	g.authHealth = health
}
func (g *ServicesClients) GetAuthHealthService() auth.HealthServices {
	if g.authHealth != nil {
		return g.authHealth
	}
	return nil
}

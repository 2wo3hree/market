package clients

import (
	"httpapi/internal/clients/service/catalog"
	"httpapi/internal/clients/service/supplier"
)

type ServicesClients struct {
	catalogCategory   catalog.CategoryServices
	supplier 		  supplier.SupplierServices
	catalogHealth     catalog.HealthServices
	supplierHealth    supplier.SupplierHealthServices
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

func (g *ServicesClients) SetSupplierService(supplier supplier.SupplierServices) {
	g.supplier = supplier
}
func (g *ServicesClients) GetSupplierService() supplier.SupplierServices {
	return g.supplier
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

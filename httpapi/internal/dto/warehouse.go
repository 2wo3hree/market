package dto

import (
	"time"

	"httpapi/internal/models/warehouse"
)

type Warehouses []*Warehouse

// Warehouse модель ответа склада
type Warehouse struct {
	Id        int64      `json:"id"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	Phone1    int        `json:"phone1"`
	Phone2    int        `json:"phone2"`
	Lat       string     `json:"lat"`
	Lon       string     `json:"lon"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy int        `json:"created_by"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	UpdatedBy int        `json:"updated_by,omitempty"`
}

// NewWarehouse конструктор сущности
func NewWarehouse(data *warehouse.WarehouseOut) *Warehouse {
	if data == nil {
		return nil
	}

	item := &Warehouse{
		Id:        data.Id,
		Name:      data.Name,
		Address:   data.Address,
		Phone1:    data.Phone1,
		Phone2:    data.Phone2,
		Lat:       data.Lat,
		Lon:       data.Lon,
		Status:    data.Status,
		CreatedAt: data.CreatedAt,
		CreatedBy: data.CreatedBy,
	}

	if data.UpdatedAt != nil {
		item.UpdatedAt = data.UpdatedAt
		item.UpdatedBy = data.UpdatedBy
	}

	return item
}

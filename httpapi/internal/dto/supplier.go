package dto

import (
	"database/sql"
	"time"

	"httpapi/internal/models"
)

type SupplierStatus int

const (
	StatusOneActive SupplierStatus = iota + 1
	StatusTwoBlocked
	StatusThreePending
)

// Suppliers keeps info about suppliers
type Suppliers []*Supplier

type Supplier struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	PhoneOne 	string		  `json:"phone1"`
	PhoneTwo 	string		  `json:"phone2"`
	Lat 		string 		  `json:"lat"`
	Lon 		string 		  `json:"lon"`
	Status 		SupplierStatus`json:"status"`
	Description string        `json:"description"`
	CreatedAt   time.Time     `json:"created_at"`
	CreatedBy   int           `json:"created_by"`
	UpdatedAt   sql.NullTime  `json:"updated_at"`
	UpdatedBy   sql.NullInt64 `json:"updated_by"`
	DeletedAt   sql.NullTime  `json:"deleted_at"`
	DeletedBy   sql.NullInt64 `json:"deleted_by"`
}

// NewSuppliers конструктор сущности
func NewSupplier(data *models.SupplierOut) *Supplier {
	if data == nil {
		return nil
	}

	item := &Supplier{
		Id:          data.Id,
		Name:        data.Name,
		Address: 	 data.Address, 
		PhoneOne: 	 data.PhoneOne,
		PhoneTwo: 	 data.PhoneTwo,
		Lat: 		 data.Lat,
		Lon: 		 data.Lon,
		Status: 	 data.SupplierStatus,
		Description: data.Description,
		CreatedAt:   data.CreatedAt,
		CreatedBy:   data.CreatedBy,
	}

	if data.UpdatedAt != nil {
		item.UpdatedAt = data.UpdatedAt
		item.UpdatedBy = data.UpdatedBy
	}

	return item
}

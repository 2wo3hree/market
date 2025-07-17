package store

import (
	"time"

	models "httpapi/internal/models/store"
)

// Store модель ответа магазина
type Store struct {
	Id        int64      `json:"id"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	Phone1    *int64     `json:"phone1,omitempty"`
	Phone2    *int64     `json:"phone2,omitempty"`
	Lat       *string    `json:"lat"`
	Lng       *string    `json:"lng"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy int        `json:"created_by"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	UpdatedBy int        `json:"updated_by,omitempty"`
}

// NewStore конструктор сущности
func NewStore(data *models.StoreOut) *Store {
	if data == nil {
		return nil
	}

	item := &Store{
		Id:        data.Id,
		Name:      data.Name,
		Address:   data.Address,
		Phone1:    data.Phone1,
		Phone2:    data.Phone2,
		Lat:       data.Lat,
		Lng:       data.Lng,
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

package store

import (
	"database/sql"
	models "httpapi/internal/models/store"
	"time"
)

// StoreRequest запрос на поиск по фильтру
type StoreRequest struct {
	Id        int64         `json:"id,omitempty"`
	Name      string        `json:"name,omitempty"`
	Address   string        `json:"address,omitempty"`
	Phone1    int64         `json:"phone1,omitempty"`
	Phone2    int64         `json:"phone2,omitempty"`
	Lat       string        `json:"lat,omitempty"`
	Lng       string        `json:"lng,omitempty"`
	Status    string        `json:"status,omitempty"`
	CreatedAt time.Time     `json:"created_at,omitempty"`
	CreatedBy int64         `json:"created_by,omitempty"`
	UpdatedAt sql.NullTime  `json:"updated_at,omitempty"`
	UpdatedBy sql.NullInt64 `json:"updated_by,omitempty"`
	DeletedAt sql.NullTime  `json:"deleted_at,omitempty"`
	DeletedBy sql.NullInt64 `json:"deleted_by,omitempty"`
}

// ToModel преобразование структуры запроса в модель
func (r *StoreRequest) ToModel() *models.StoreCreateIn {
	return &models.StoreCreateIn{
		Name:      r.Name,
		Address:   r.Address,
		Phone1:    r.Phone1,
		Phone2:    r.Phone2,
		Lat:       r.Lat,
		Lng:       r.Lng,
		Status:    r.Status,
		CreatedBy: r.CreatedBy,
	}
}

func (r *StoreRequest) ConvertForUpdate(data *models.StoreOut, updatedBy int64) *models.StoreUpdateIn {
	item := &models.StoreUpdateIn{
		Id:        data.Id,
		Name:      data.Name,
		Address:   data.Address,
		Phone1:    data.Phone1,
		Phone2:    data.Phone2,
		Lat:       data.Lat,
		Lng:       data.Lng,
		Status:    data.Status,
		UpdatedBy: updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}

	if r.Address != "" {
		item.Address = r.Address
	}

	if r.Phone1 != 0 {
		item.Phone1 = r.Phone1
	}
	if r.Phone2 != 0 {
		item.Phone2 = r.Phone2
	}
	if r.Lat != "" {
		item.Lat = r.Lat
	}
	if r.Lng != "" {
		item.Lng = r.Lng
	}
	if r.Status != "" {
		item.Status = r.Status
	}

	return item
}

// SearchStoreRequest запрос на получение списка
type SearchStoreRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Status  string `json:"status"`
	OrderBy string `json:"order_by"`
	Phone1  int64  `json:"phone1,omitempty"`
	Phone2  int64  `json:"phone2,omitempty"`
	Lat     string `json:"lat,omitempty"`
	Lng     string `json:"lng,omitempty"`
	Limit   int64  `json:"limit"`
	Offset  int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка категорий
func (r *SearchStoreRequest) ToModel() *models.StoreSearchIn {
	return &models.StoreSearchIn{
		Name:    r.Name,
		Address: r.Address,
		Status:  r.Status,
		OrderBy: r.OrderBy,
		Phone1:  r.Phone1,
		Phone2:  r.Phone2,
		Lat:     r.Lat,
		Lng:     r.Lng,
		Limit:   r.Limit,
		Offset:  r.Offset,
	}
}

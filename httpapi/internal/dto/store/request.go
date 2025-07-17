package store

import (
	"time"

	models "httpapi/internal/models/store"
)

// StoreRequest запрос на поиск по фильтру
type StoreRequest struct {
	Id      int64         `json:"id"`
	Name    string        `json:"name"`
	Address string        `json:"address"`
	Phone1  int64         `json:"phone1"`
	Phone2  int64         `json:"phone2"`
	Lat     string        `json:"lat"`
	Lng     string        `json:"lng"`
	Status  string        `json:"status"`
	Timeout time.Duration `json:"timeout"`
}

// ToModel преобразование структуры запроса в модель
func (r *StoreRequest) ToModel() *models.StoreCreateIn {
	return &models.StoreCreateIn{
		Name:    r.Name,
		Address: r.Address,
		Phone1:  &r.Phone1,
		Phone2:  &r.Phone2,
		Lat:     &r.Lat,
		Lng:     &r.Lng,
		Status:  r.Status,
	}
}

func (r *StoreRequest) ConvertForUpdate(data *models.StoreOut, updatedBy int) *models.StoreUpdateIn {
	item := &models.StoreUpdateIn{
		Name:      &data.Name,
		Address:   &data.Address,
		Phone1:    data.Phone1,
		Phone2:    data.Phone2,
		Lat:       data.Lat,
		Lng:       data.Lng,
		Status:    &data.Status,
		UpdatedBy: int64(updatedBy),
	}

	if r.Name != "" {
		item.Name = &r.Name
	}

	if r.Address != "" {
		item.Address = &r.Address
	}

	if r.Description != "" {
		item.Description = r.Description
	}

	if r.IsArchive == "true" {
		item.IsArchive = true
	}
	if r.IsArchive == "false" {
		item.IsArchive = false
	}

	return item
}

// SearchStoreRequest запрос на получение списка
type SearchStoreRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentId    int64  `json:"parent_id"`
	IsArchive   string `json:"is_archive"`
	OrderBy     string `json:"order_by"`
	Limit       int64  `json:"limit"`
	Offset      int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка категорий
func (r *SearchStoreRequest) ToModel() *models.StoreSearchIn {
	return &models.StoreSearchIn{
		Name:        r.Name,
		Description: r.Description,
		ParentId:    r.ParentId,
		IsArchive:   r.IsArchive,
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

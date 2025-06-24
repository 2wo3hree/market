package dto

import (
	"httpapi/internal/models"
)

// CategoryRequest запрос на создание / редактирование категории или подкатегории товара
type CategoryRequest struct {
	Name        string `json:"name"`
	ParentId    int64  `json:"parent_id"`
	Description string `json:"description"`
	IsArchive   string `json:"is_archive"`
}

// ToModel преобразование структуры запроса в модель
func (r *CategoryRequest) ToModel() *models.CategoryCreateIn {
	return &models.CategoryCreateIn{
		Name:        r.Name,
		ParentId:    r.ParentId,
		Description: r.Description,
	}
}

func (r *CategoryRequest) ConvertForUpdate(data *models.CategoryOut, updatedBy int) *models.CategoryUpdateIn {
	item := &models.CategoryUpdateIn{
		Id:          data.Id,
		Name:        data.Name,
		ParentId:    data.ParentId,
		Description: data.Description,
		IsArchive:   data.IsArchive,
		UpdatedBy:   updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}

	if r.ParentId > 0 {
		item.ParentId = r.ParentId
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

// SearchCategoriesRequest запрос на получение списка категорий
type SearchCategoriesRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentId    int64  `json:"parent_id"`
	IsArchive   string `json:"is_archive"`
	OrderBy     string `json:"order_by"`
	Limit       int64  `json:"limit"`
	Offset      int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка категорий
func (r *SearchCategoriesRequest) ToModel() *models.CategorySearchIn {
	return &models.CategorySearchIn{
		Name:        r.Name,
		Description: r.Description,
		ParentId:    r.ParentId,
		IsArchive:   r.IsArchive,
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// WarehouseRequest запрос на создание склада
type WarehouseRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone1  int    `json:"phone1"`
	Phone2  int    `json:"phone2"`
	Lat     string `json:"lat"`
	Lon     string `json:"lon"`
	Status  string `json:"status"`
}

// ToModel преобразование структуры запроса в модель
func (r *WarehouseRequest) ToModel() *models.WarehouseCreateIn {
	return &models.WarehouseCreateIn{
		Name:    r.Name,
		Address: r.Address,
		Phone1:  r.Phone1,
		Phone2:  r.Phone2,
		Lat:     r.Lat,
		Lon:     r.Lon,
		Status:  r.Status,
	}
}

func (r *WarehouseRequest) ConvertForUpdate(data *models.WarehouseOut, updatedBy int) *models.WarehouseUpdateIn {
	item := &models.WarehouseUpdateIn{
		Id:        data.Id,
		Name:      data.Name,
		Address:   data.Address,
		Phone1:    data.Phone1,
		Phone2:    data.Phone2,
		Lat:       data.Lat,
		Lon:       data.Lon,
		Status:    data.Status,
		UpdatedBy: updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}

	if r.Address != "" {
		item.Address = r.Address
	}

	// TODO: переделать в стрингу и сделать нормальную проверку
	if r.Phone1 > 0 {
		item.Phone1 = r.Phone1
	}

	if r.Phone2 > 0 {
		item.Phone2 = r.Phone2
	}

	if r.Lat != "" {
		item.Lat = r.Lat
	}

	if r.Lon != "" {
		item.Lon = r.Lon
	}

	if r.Status != "" {
		item.Status = r.Status
	}

	return item
}

// SearchWarehousesRequest запрос на получение склада
type SearchWarehousesRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone1  int    `json:"phone1"`
	Phone2  int    `json:"phone2"`
	Lat     string `json:"lat"`
	Lon     string `json:"lon"`
	Status  string `json:"status"`
	OrderBy string `json:"order_by"`
	Limit   int64  `json:"limit"`
	Offset  int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка категорий
func (r *SearchWarehousesRequest) ToModel() *models.WarehouseSearchIn {
	return &models.WarehouseSearchIn{
		Name:    r.Name,
		Address: r.Address,
		Phone1:  r.Phone1,
		Phone2:  r.Phone2,
		Lat:     r.Lat,
		Lon:     r.Lon,
		Status:  r.Status,
		OrderBy: r.OrderBy,
		Limit:   r.Limit,
		Offset:  r.Offset,
	}
}

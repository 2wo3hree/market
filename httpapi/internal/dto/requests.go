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

// SupplierRequest запрос на создание / редактирование supplier
type SupplierRequest struct {
	Name        string         `json:"name"`
	Address     string         `json:"address"`
	Phone1      string         `json:"phone1"`
	Phone2      string         `json:"phone2"`
	Lat         string         `json:"lat"`
	Lon         string         `json:"lon"`
	Status      SupplierStatus `json:"status"`
	Description string         `json:"description"`
}

// ToModelSupplier преобразование структуры запроса в модель
func (r *SupplierRequest) ToModel() *models.SupplierCreateIn {
	return &models.SupplierCreateIn{
		Name:        r.Name,
		Address:     r.Address,
		Phone1:      r.Phone1,
		Phone2:      r.Phone2,
		Lat:         r.Lat,
		Lon:         r.Lon,
		Status:      int32(r.Status), // Convert SupplierStatus to int32
		Description: r.Description,
	}
}

func (r *SupplierRequest) ConvertForUpdate(data *models.SupplierOut, updatedBy int) *models.SupplierUpdateIn {
	item := &models.SupplierUpdateIn{
		Id:          data.Id,
		Name:        data.Name,
		Address:     data.Address,
		Phone1:      data.Phone1,
		Phone2:      stringFromPtr(data.Phone2),
		Lat:         data.Lat,
		Lon:         data.Lon,
		Status:      SupplierStatusFromString(data.Status).ToProto(),
		Description: stringFromPtr(data.Description),
		UpdatedBy:   int64(updatedBy),
	}

	if r.Name != "" {
		item.Name = r.Name
	}
	if r.Address != "" {
		item.Address = r.Address
	}
	if r.Phone1 != "" {
		item.Phone1 = r.Phone1
	}
	if r.Phone2 != "" {
		item.Phone2 = r.Phone2
	}
	if r.Lat != "" {
		item.Lat = r.Lat
	}
	if r.Lon != "" {
		item.Lon = r.Lon
	}
	if r.Status != 0 {
		item.Status = int32(r.Status)
	}
	if r.Description != "" {
		item.Description = r.Description
	}

	return item
}

// SearchSupplierRequest запрос на получение списка suppliers
type SearchSupplierRequest struct {
	Name    string         `json:"name"`
	Address string         `json:"address"`
	Status  SupplierStatus `json:"status"`
	Lat     string         `json:"lat"`
	Lon     string         `json:"lon"`
	Limit   int64          `json:"limit"`
	Offset  int64          `json:"offset"`
}

func (r *SearchSupplierRequest) ToModel() *models.SupplierSearchIn {
	return &models.SupplierSearchIn{
		Name:    r.Name,
		Address: r.Address,
		Status:  int32(r.Status),
		Lat:     r.Lat,
		Lon:     r.Lon,
		Limit:   r.Limit,
		Offset:  r.Offset,
	}
}

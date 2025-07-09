package supplier

import (
	"httpapi/internal/models/supplier"
)

// SupplierRequest запрос на создание / редактирование supplier
type SupplierRequest struct {
<<<<<<< HEAD:httpapi/internal/dto/supplier/requests.go
	Name        string `json:"name" validate:"required"`
	Address     string `json:"address" validate:"required"`
	Phone1      string `json:"phone1" validate:"required"`
	Phone2      string `json:"phone2,omitempty"`
	Lat         string `json:"lat,omitempty"`
	Lon         string `json:"lon,omitempty"`
	Status      int    `json:"status" validate:"required,gte=1,lte=4"`
	CreatedBy   int    `json:"created_by" validate:"required,gt=0"`
	Description string `json:"description,omitempty"`
}

// ToModel преобразование структуры запроса в модель
func (r *SupplierRequest) ToModel() *supplier.SupplierCreateIn {
	return &supplier.SupplierCreateIn{
		Name:        r.Name,
		Address:     r.Address,
		Phone1:      r.Phone1,
		Phone2:      r.Phone2,
		Lat:         r.Lat,
		Lon:         r.Lon,
		Status:      int32(r.Status),
		CreatedBy:   int64(r.CreatedBy),
		Description: r.Description,
	}
=======
    Name        string         `json:"name,omitempty"`
    Address     string         `json:"address,omitempty"`
    Phone1      string         `json:"phone1,omitempty"`
    Phone2      string         `json:"phone2,omitempty"`
    Lat         string         `json:"lat,omitempty"`
    Lon         string         `json:"lon,omitempty"`
    Status      SupplierStatus `json:"status,omitempty"`
    Description string         `json:"description,omitempty"`
    CreatedBy  	int64  		   `json:"created_by"`
}

type SupplierUpdateRequest struct {
    Supplier struct {
        Status 	 	int    `json:"status,omitempty"`
		Name   	 	string `json:"name,omitempty"`
		Address  	string `json:"address,omitempty"`
		Phone1   	string `json:"phone1,omitempty"`
		Phone2   	string `json:"phone2,omitempty"`
		Lat      	string `json:"lat,omitempty"`
		Lon      	string `json:"lon,omitempty"`
        Description string `json:"description,omitempty"`
    } `json:"supplier"`
    UpdatedBy int64 `json:"updated_by"`
}
// ToModelSupplier преобразование структуры запроса в модель
func (r *SupplierRequest) ToModel() *supplier.SupplierCreateIn {
    return &supplier.SupplierCreateIn{
        Name:        r.Name,
        Address:     r.Address,
        Phone1:      r.Phone1,
        Phone2:      r.Phone2,
        Lat:         r.Lat,
        Lon:         r.Lon,
        Status:      int32(r.Status),
        Description: r.Description,
    }
>>>>>>> a9df44e (UPDATE method solved):httpapi/internal/dto/supplier/supplierRequests.go
}

func (r *SupplierRequest) ConvertForUpdate(data *supplier.SupplierOut, updatedBy int) *supplier.SupplierUpdateIn {
	item := &supplier.SupplierUpdateIn{
		Id:          data.Id,
		Name:        data.Name,
		Address:     data.Address,
		Phone1:      data.Phone1,
		Phone2:      stringFromPtr(data.Phone2),
		Lat:         data.Lat,
		Lon:         data.Lon,
		Status:      int32(r.Status),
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

func (r *SearchSupplierRequest) ToModel() *supplier.SupplierSearchIn {
	return &supplier.SupplierSearchIn{
		Name:    r.Name,
		Address: r.Address,
		Status:  int32(r.Status),
		Lat:     r.Lat,
		Lon:     r.Lon,
		Limit:   r.Limit,
		Offset:  r.Offset,
	}
}

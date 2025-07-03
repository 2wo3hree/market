package models

import (
	"time"

	"github.com/market/tools/pkg/dbtools"
	"github.com/market/tools/pkg/helpers"
)

// WarehouseSearchIn запрос на получение списка складов
type WarehouseSearchIn struct {
	Id      int64         `json:"id"`
	Name    string        `json:"name"`
	Address string        `json:"address"`
	Phone1  int           `json:"phone1"`
	Phone2  int           `json:"phone2"`
	Lat     string        `json:"lat"`
	Lon     string        `json:"lon"`
	Status  string        `json:"status"`
	OrderBy string        `json:"order_by"`
	Limit   int64         `json:"limit"`
	Offset  int64         `json:"offset"`
	Timeout time.Duration `json:"timeout"`
}

func (r *WarehouseSearchIn) ToFilter() *WarehousesFilter {
	return &WarehousesFilter{
		Pagination: *convert(r.Limit, r.Offset),
		Name:       r.Name,
		Address:    r.Address,
		Phone1:     r.Phone1,
		Phone2:     r.Phone2,
		Lat:        r.Lat,
		Lon:        r.Lon,
		Status:     r.Status,
		OrderBy:    r.OrderBy,
	}
}

// WarehouseItemIn запрос на поиск склада
type WarehouseItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// WarehouseCreateIn запрос на создание склада
type WarehouseCreateIn struct {
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Phone1    int           `json:"phone1"`
	Phone2    int           `json:"phone2"`
	Lat       string        `json:"lat"`
	Lon       string        `json:"lon"`
	Status    string        `json:"status"`
	CreatedBy int           `json:"created_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *WarehouseCreateIn) ToModel() *Warehouse {
	return &Warehouse{
		Name:      r.Name,
		Address:   r.Address,
		Phone1:    r.Phone1,
		Phone2:    r.Phone2,
		Lat:       r.Lat,
		Lon:       r.Lon,
		Status:    r.Status,
		CreatedBy: r.CreatedBy,
	}
}

// WarehouseUpdateIn запрос на редактирование склада
type WarehouseUpdateIn struct {
	Id        int64         `json:"id"`
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Phone1    int           `json:"phone1"`
	Phone2    int           `json:"phone2"`
	Lat       string        `json:"lat"`
	Lon       string        `json:"lon"`
	Status    string        `json:"status"`
	UpdatedBy int           `json:"updated_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *WarehouseUpdateIn) ToModel() *Warehouse {
	return &Warehouse{
		Id:        r.Id,
		Name:      r.Name,
		Address:   r.Address,
		Phone1:    r.Phone1,
		Phone2:    r.Phone2,
		Lat:       r.Lat,
		Lon:       r.Lon,
		Status:    r.Status,
		UpdatedBy: dbtools.ToSqlNullInt64(int64(r.UpdatedBy)),
	}
}

// WarehouseDeleteIn запрос на soft удаление категории товара
type WarehouseDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

// =============================================

type PingIn struct {
	Data struct{} `json:"data"`
}

// =============================================

func convert(limit, offset int64) *helpers.Pagination {
	return &helpers.Pagination{
		Limit:  limit,
		Offset: offset,
	}
}

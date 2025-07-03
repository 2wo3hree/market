package models

import "time"

// WarehouseSearchOut ответ со списком складов
type WarehouseSearchOut struct {
	Data []*WarehouseOut `json:"data"`
}

func ConvertWarehouseToSearchOut(items *[]*Warehouse) *WarehouseSearchOut {
	// if len(*items) == 0
	if items == nil {
		return &WarehouseSearchOut{}
	}
	result := make([]*WarehouseOut, 0, len(*items))
	for _, item := range *items {
		result = append(result, ConvertWarehouseToOut(item))
	}
	return &WarehouseSearchOut{
		Data: result,
	}
}

// WarehouseOut ответ со складом
type WarehouseOut struct {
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
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy int        `json:"updated_by"`
}

func ConvertWarehouseToOut(item *Warehouse) *WarehouseOut {
	if item == nil {
		return &WarehouseOut{}
	}
	out := &WarehouseOut{
		Id:        item.Id,
		Name:      item.Name,
		Address:   item.Address,
		Phone1:    item.Phone1,
		Phone2:    item.Phone2,
		Lat:       item.Lat,
		Lon:       item.Lon,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
		CreatedBy: item.CreatedBy,
	}
	if item.UpdatedAt.Valid {
		out.UpdatedAt = &item.UpdatedAt.Time
		out.UpdatedBy = int(item.UpdatedBy.Int64)
	}

	return out
}

// WarehouseDeleteOut ответ на удаление склада
type WarehouseDeleteOut struct {
	Time *time.Time `json:"time"`
}

type PingOut struct {
	Data bool `json:"data"`
}

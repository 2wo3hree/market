package warehouse

import (
	"time"
)

// WarehouseSearchOut ответ со списком складов
type WarehouseSearchOut struct {
	Data []*WarehouseOut `json:"data"`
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

// WarehouseDeleteOut ответ на удаление категории / подкатегории
type WarehouseDeleteOut struct {
	Time *time.Time `json:"time"`
}

//func ConvertToWarehouseSearchOut(res *pb.WarehouseSearchResponse) *WarehouseSearchOut {
//	if res == nil {
//		return nil
//	}
//	items := make([]*WarehouseOut, 0, len(res.GetData()))
//
//	for _, data := range res.Data {
//		ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetCreatedAt())
//		if err != nil {
//			return nil
//		}
//		item := &WarehouseOut{
//			Id:        ts.GetId(),
//			Name:      ts.GetName(),
//			Address:   ts.GetAddress(),
//			Phone1:    ts.GetPhone1(),
//			Phone2:    ts.GetPhone2(),
//			Lat:       ts.Lat(),
//			Lon:       ts.Lon(),
//			Status:    ts.Status(),
//			CreatedAt: ts,
//			CreatedBy: int(data.GetCreatedBy()),
//		}
//
//		if data.GetUpdatedAt() != "" {
//			ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetUpdatedAt())
//			if err != nil {
//				return nil
//			}
//			item.UpdatedAt = &ts
//			item.UpdatedBy = int(data.GetUpdatedBy())
//		}
//		items = append(items, item)
//	}
//
//	return &WarehouseSearchOut{
//		Data: items,
//	}
//}

//func ConvertToWarehouseOut(res *pb.WarehouseResponse) *WarehouseOut {
//	if res == nil {
//		return nil
//	}
//	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetCreatedAt())
//	if err != nil {
//		return nil
//	}
//
//	item := &WarehouseOut{
//		Id:        res.Id,
//		Name:      res.Name,
//		Address:   res.Address,
//		Phone1:    res.Phone1,
//		Phone2:    res.Phone2,
//		Lat:       res.Lat,
//		Lon:       res.Lon,
//		Status:    res.Status,
//		CreatedAt: ts,
//		CreatedBy: int(res.GetCreatedBy()),
//	}
//
//	if res.GetUpdatedAt() != "" {
//		ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetUpdatedAt())
//		if err != nil {
//			return nil
//		}
//		item.UpdatedAt = &ts
//		item.UpdatedBy = int(res.GetUpdatedBy())
//	}
//
//	return item
//}

//func ConvertToWarehouseDeleteOut(res *pb.WarehouseDeleteResponse) *WarehouseDeleteOut {
//	if res == nil {
//		return nil
//	}
//	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetTime())
//	if err != nil {
//		return nil
//	}
//	return &WarehouseDeleteOut{
//		Time: &ts,
//	}
//}

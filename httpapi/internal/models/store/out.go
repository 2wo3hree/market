package store

import (
	"time"

	pb "github.com/market/tools/pkg/store/grpc/gen/store"
)

// StoreSearchOut ответ со списком магазинов
type StoreSearchOut struct {
	Data []*StoreOut `json:"data"`
}

// StoreOut ответ с информацией о магазине
type StoreOut struct {
	Id        int64      `json:"id"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	Phone1    *int64     `json:"phone1"`
	Phone2    *int64     `json:"phone2"`
	Lat       *string    `json:"lat"`
	Lng       *string    `json:"lng"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy int        `json:"created_by"`
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy int        `json:"updated_by"`
}

// StoreDeleteOut ответ на удаление магазина
type StoreDeleteOut struct {
	Time *time.Time `json:"time"`
}

func ConvertToStoreSearchOut(res *pb.StoreSearchResponse) *StoreSearchOut {
	if res == nil {
		return nil
	}
	items := make([]*StoreOut, 0, len(res.GetData()))

	for _, data := range res.Data {
		ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetCreatedAt())
		if err != nil {
			return nil
		}
		item := &StoreOut{
			Id:        data.GetId(),
			Name:      data.GetName(),
			Address:   data.GetAddress(),
			Phone1:    &data.GetPhone1().Value,
			Phone2:    &data.GetPhone2().Value,
			Lat:       &data.GetLat().Value,
			Lng:       &data.GetLng().Value,
			Status:    data.GetStatus(),
			CreatedAt: ts,
			CreatedBy: int(data.GetCreatedBy()),
		}

		if data.GetUpdatedAt() != "" {
			ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetUpdatedAt())
			if err != nil {
				return nil
			}
			item.UpdatedAt = &ts
			item.UpdatedBy = int(data.GetUpdatedBy())
		}
		items = append(items, item)
	}

	return &StoreSearchOut{
		Data: items,
	}
}

func ConvertToStoreOut(data *pb.StoreResponse) *StoreOut {
	if data == nil {
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetCreatedAt())
	if err != nil {
		return nil
	}

	item := &StoreOut{
		Id:        data.GetId(),
		Name:      data.GetName(),
		Address:   data.GetAddress(),
		Phone1:    &data.GetPhone1().Value,
		Phone2:    &data.GetPhone2().Value,
		Lat:       &data.GetLat().Value,
		Lng:       &data.GetLng().Value,
		Status:    data.GetStatus(),
		CreatedAt: ts,
		CreatedBy: int(data.GetCreatedBy()),
	}

	if data.GetUpdatedAt() != "" {
		ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetUpdatedAt())
		if err != nil {
			return nil
		}
		item.UpdatedAt = &ts
		item.UpdatedBy = int(data.GetUpdatedBy())
	}

	return item
}

func ConvertToStoreDeleteOut(res *pb.StoreDeleteResponse) *StoreDeleteOut {
	if res == nil {
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetTime())
	if err != nil {
		return nil
	}
	return &StoreDeleteOut{
		Time: &ts,
	}
}

// ------------------------

type PingOut struct {
	Data bool `json:"data"`
}

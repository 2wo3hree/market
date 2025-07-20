package store

import (
	"time"

	"github.com/gofiber/fiber/v2/log"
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
	Phone1    *int64     `json:"phone1,omitempty"`
	Phone2    *int64     `json:"phone2,omitempty"`
	Lat       *string    `json:"lat,omitempty"`
	Lng       *string    `json:"lng,omitempty"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy int64      `json:"created_by"`
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy int64      `json:"updated_by"`
}

// StoreDeleteOut ответ на удаление магазина
type StoreDeleteOut struct {
	Time *time.Time `json:"time"`
}

func ConvertToStoreSearchOut(res *pb.StoreSearchResponse) *StoreSearchOut {
	if res == nil {
		log.Warn("ConvertToStoreSearchOut: got nil input")
		return nil
	}
	items := make([]*StoreOut, 0, len(res.GetData()))

	for _, data := range res.Data {
		ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetCreatedAt())
		if err != nil {
			log.Warn("ConvertToStoreSearchOut: error when parse time from data.GetCreatedAt()")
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
			CreatedBy: data.GetCreatedBy(),
		}

		if data.GetUpdatedAt() != "" {
			ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetUpdatedAt())
			if err != nil {
				log.Warn("ConvertToStoreSearchOut: error when parse time from data.GetUpdatedAt()")
				return nil
			}
			item.UpdatedAt = &ts
			item.UpdatedBy = data.GetUpdatedBy()
		}
		items = append(items, item)
	}

	return &StoreSearchOut{
		Data: items,
	}
}

func ConvertToStoreOut(data *pb.StoreResponse) *StoreOut {
	if data == nil {
		log.Warn("ConvertToStoreOut: got nil input")
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetCreatedAt())
	if err != nil {
		log.Warn("ConvertToStoreOut: error when parse time from data.GetCreatedAt()")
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
		CreatedBy: data.GetCreatedBy(),
	}

	if data.GetUpdatedAt() != "" {
		ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetUpdatedAt())
		if err != nil {
			log.Warn("ConvertToStoreOut: error when parse time from data.GetUpdatedAt()")
			return nil
		}
		item.UpdatedAt = &ts
		item.UpdatedBy = data.GetUpdatedBy()
	}

	return item
}

func ConvertToStoreDeleteOut(res *pb.StoreDeleteResponse) *StoreDeleteOut {
	if res == nil {
		log.Warn("ConvertToStoreDeleteOut: got nil input")
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetTime())
	if err != nil {
		log.Warn("ConvertToStoreDeleteOut: error when parse time from res.GetTime()")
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

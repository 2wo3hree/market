package models

import (
	"database/sql"
	"time"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
)

// CategorySearchOut ответ со списком категорий / подкатегорий товаров
type CategorySearchOut struct {
	Data []*CategoryOut `json:"data"`
}

// CategoryOut ответ с категорией товара
type CategoryOut struct {
	Id          int64      `json:"id"`
	Name        string     `json:"name"`
	ParentId    int64      `json:"parent_id"`
	Description string     `json:"description"`
	IsArchive   bool       `json:"is_archive"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   int        `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at"`
	UpdatedBy   int        `json:"updated_by"`
}

// CategoryDeleteOut ответ на удаление категории / подкатегории
type CategoryDeleteOut struct {
	Time *time.Time `json:"time"`
}

func ConvertToCategorySearchOut(res *pb.CategorySearchResponse) *CategorySearchOut {
	if res == nil {
		return nil
	}
	items := make([]*CategoryOut, 0, len(res.GetData()))

	for _, data := range res.Data {
		ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetCreatedAt())
		if err != nil {
			return nil
		}
		item := &CategoryOut{
			Id:          data.GetId(),
			Name:        data.GetName(),
			ParentId:    data.GetParentId(),
			Description: data.GetDescription(),
			IsArchive:   data.GetIsArchive(),
			CreatedAt:   ts,
			CreatedBy:   int(data.GetCreatedBy()),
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

	return &CategorySearchOut{
		Data: items,
	}
}

func ConvertToCategoryOut(res *pb.CategoryResponse) *CategoryOut {
	if res == nil {
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetCreatedAt())
	if err != nil {
		return nil
	}

	item := &CategoryOut{
		Id:          res.GetId(),
		Name:        res.GetName(),
		ParentId:    res.GetParentId(),
		Description: res.GetDescription(),
		IsArchive:   res.GetIsArchive(),
		CreatedAt:   ts,
		CreatedBy:   int(res.GetCreatedBy()),
	}

	if res.GetUpdatedAt() != "" {
		ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetUpdatedAt())
		if err != nil {
			return nil
		}
		item.UpdatedAt = &ts
		item.UpdatedBy = int(res.GetUpdatedBy())
	}

	return item
}

func ConvertToCategoryDeleteOut(res *pb.CategoryDeleteResponse) *CategoryDeleteOut {
	if res == nil {
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetTime())
	if err != nil {
		return nil
	}
	return &CategoryDeleteOut{
		Time: &ts,
	}
}


// SupplierSearchOut ответ со списком Supplier
type SupplierSearchOut struct {
	Data []*SupplierOut `json:"data"`
}

// SupplierOut ответ с suppliers
type SupplierOut struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Phone1      string        `json:"phone1"`
    Phone2      string        `json:"phone2"`
	Lat 		string 		  `json:"lat"`
	Lon 		string 		  `json:"lon"`
	Status      string        `json:"status"`
	Description string        `json:"description"`
	CreatedAt   time.Time     `json:"created_at"`
	CreatedBy   int           `json:"created_by"`
	UpdatedAt   sql.NullTime  `json:"updated_at"`
	UpdatedBy   sql.NullInt64 `json:"updated_by"`
	DeletedAt   sql.NullTime  `json:"deleted_at"`
	DeletedBy   sql.NullInt64 `json:"deleted_by"`
}

// SupplierDeleteOut ответ на удаление suppliers
type SupplierDeleteOut struct {
	Time *time.Time `json:"time"`
}

func ConvertToSupplierSearchOut(res *pb.SupplierSearchResponse) *SupplierSearchOut {
	if res == nil {
		return nil
	}
	items := make([]*SupplierOut, 0, len(res.GetData()))

	for _, data := range res.Data {
		ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", data.GetCreatedAt())
		if err != nil {
			return nil
		}
		item := &SupplierOut{
			Id:          data.GetId(),
			Name:        data.GetName(),
			Address:     data.GetAddress(),
			Description: data.GetDescription(),
			CreatedAt:   ts,
			CreatedBy:   int(data.GetCreatedBy()),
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

	return &SupplierSearchOut{
		Data: items,
	}
}

func ConvertToSupplierOut(res *pb.SupplierResponse) *SupplierOut {
	if res == nil {
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetCreatedAt())
	if err != nil {
		return nil
	}

	item := &SupplierOut{
		Id:          res.GetId(),
		Name:        res.GetName(),
		Address:     res.GetAddress(),
		Description: res.GetDescription(),
		CreatedAt:   ts,
		CreatedBy:   int(res.GetCreatedBy()),
	}

	if res.GetUpdatedAt() != "" {
		ts, err = time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetUpdatedAt())
		if err != nil {
			return nil
		}
		item.UpdatedAt = &ts
		item.UpdatedBy = int(res.GetUpdatedBy())
	}

	return item
}

func ConvertToSupplierDeleteOut(res *pb.SupplierDeleteResponse) *SupplierDeleteOut {
	if res == nil {
		return nil
	}
	ts, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", res.GetTime())
	if err != nil {
		return nil
	}
	return &SupplierDeleteOut{
		Time: &ts,
	}
}

type PingOut struct {
	Data bool `json:"data"`
}

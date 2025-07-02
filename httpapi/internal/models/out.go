package models

import (
	"time"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	pbsupplier "github.com/market/tools/pkg/supplier/grpc/gen"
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
    Data  []*SupplierOut `json:"data"`
    Total int64          `json:"total"`
}

// SupplierOut ответ с suppliers
type SupplierOut struct {
    Id          int64               `json:"id"`
    Name        string              `json:"name"`
    Address     string              `json:"address"`
    Phone1      string              `json:"phone1"`
    Phone2      *string             `json:"phone2,omitempty"`
    Lat         string              `json:"lat"`
    Lon         string              `json:"lon"`
    Status      string              `json:"status"`
    Description *string             `json:"description,omitempty"`
    CreatedAt   time.Time           `json:"created_at"`
    CreatedBy   int64               `json:"created_by"`
    UpdatedAt   *time.Time          `json:"updated_at,omitempty"`
    UpdatedBy   *int64              `json:"updated_by,omitempty"`
    Products    []SupplierProductOut `json:"products,omitempty"`
}

// SupplierDeleteOut ответ на удаление suppliers
type SupplierDeleteOut struct {
	Time *time.Time `json:"time"`
}

func ConvertToSupplierSearchOut(res *pbsupplier.SupplierSearchResponse) *SupplierSearchOut {
    if res == nil {
        return nil
    }
    
    out := &SupplierSearchOut{
        Data:  make([]*SupplierOut, len(res.GetData())),
        Total: res.GetTotal(),
    }
    
    for i, item := range res.GetData() {
        out.Data[i] = &SupplierOut{
            Id:          item.GetId(),
            Name:        item.GetName(),
            Address:     item.GetAddress(),
            Phone1:      item.GetPhone1(),
            Phone2:      stringPtr(item.GetPhone2()),
            Lat:         item.GetLat(),
            Lon:         item.GetLon(),
            Status:      statusToString(item.GetStatus()),
            Description: stringPtr(item.GetDescription()),
            CreatedAt:   parseTime(item.GetCreatedAt()),
            CreatedBy:   item.GetCreatedBy(),
            UpdatedAt:   timePtr(parseTime(item.GetUpdatedAt())),
            Products:    convertSupplierProducts(item.GetProducts()),
        }
    }
    
    return out
}

func ConvertToSupplierOut(res *pbsupplier.SupplierResponse) *SupplierOut {
	if res == nil {
		return nil
	}
	ts, err := time.Parse(time.RFC3339, res.GetCreatedAt())
	if err != nil {
		return nil
	}

	item := &SupplierOut{
		Id:          res.GetId(),
		Name:        res.GetName(),
		Address:     res.GetAddress(),
		Phone1:      res.GetPhone1(),
		Phone2:      stringPtr(res.GetPhone2()),
		Lat:         res.GetLat(),
		Lon:         res.GetLon(),
		Status:      statusToString(res.GetStatus()),
		Description: stringPtr(res.GetDescription()),
		CreatedAt:   ts,
		CreatedBy:   res.GetCreatedBy(),
	}

	if res.GetUpdatedAt() != "" {
		ts, err = time.Parse(time.RFC3339, res.GetUpdatedAt())
		if err != nil {
			return nil
		}
		item.UpdatedAt = &ts
		// item.UpdatedBy = res.GetUpdatedBy()
	}

	return item
}

func ConvertToSupplierDeleteOut(res *pbsupplier.SupplierDeleteResponse) *SupplierDeleteOut {
	if res == nil {
		return nil
	}
	ts, err := time.Parse(time.RFC3339, res.GetTime())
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

type SupplierProductOut struct {
    Id               int64  `json:"id"`
    ProductId        int64  `json:"product_id"`
    Price            int64  `json:"price"`
    DiscountRatio    int32  `json:"discount_ratio"`
    MinOrderQuantity int32  `json:"min_order_quantity"`
}

func convertSupplierProducts(products []*pbsupplier.SupplierProduct) []SupplierProductOut {
    result := make([]SupplierProductOut, 0, len(products))
    for _, p := range products {
        result = append(result, SupplierProductOut{
            Id:               p.GetId(),
            ProductId:        p.GetProductId(),
            Price:            p.GetPrice(),
            DiscountRatio:    p.GetDiscountRatio(),
            MinOrderQuantity: p.GetMinOrderQuantity(),
        })
    }
    return result
}

func stringPtr(s string) *string {
    if s == "" {
        return nil
    }
    return &s
}

func timePtr(t time.Time) *time.Time {
    if t.IsZero() {
        return nil
    }
    return &t
}

func parseTime(s string) time.Time {
    t, _ := time.Parse(time.RFC3339, s)
    return t
}

func statusToString(status int32) string {
    switch status {
    case 1:
        return "active"
    case 2:
        return "blocked"
    case 3:
        return "pending"
    case 4:
        return "deleted"
    default:
        return "unknown"
    }
}

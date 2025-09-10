package models

import (
	"time"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	paymentpb "github.com/market/tools/pkg/payment/grpc/gen"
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

// PaymentMethodSearchOut ответ со списком методов платежей
type PaymentMethodSearchOut struct {
	Data []*PaymentMethodOut `json:"data"`
}

// PaymentMethodOut ответ с методом платежа
type PaymentMethodOut struct {
	Id          int64      `json:"id"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Description string     `json:"description"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   int        `json:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at"`
	UpdatedBy   int        `json:"updated_by"`
}

// PaymentMethodDeleteOut ответ на удаление метода платежа
type PaymentMethodDeleteOut struct {
	Time *time.Time `json:"time"`
}

func ConvertToPaymentMethodSearchOut(res *paymentpb.PaymentMethodSearchResponse) *PaymentMethodSearchOut {
	if res == nil {
		return nil
	}
	items := make([]*PaymentMethodOut, 0, len(res.GetData()))

	for _, data := range res.Data {
		createdAt, _ := time.Parse(time.RFC3339, data.GetCreatedAt())
		var updatedAt *time.Time
		if data.GetUpdatedAt() != "" {
			t, _ := time.Parse(time.RFC3339, data.GetUpdatedAt())
			updatedAt = &t
		}

		item := &PaymentMethodOut{
			Id:          data.GetId(),
			Name:        data.GetName(),
			Type:        data.GetType(),
			Description: data.GetDescription(),
			IsActive:    data.GetIsActive(),
			CreatedAt:   createdAt,
			CreatedBy:   int(data.GetCreatedBy()),
			UpdatedAt:   updatedAt,
			UpdatedBy:   int(data.GetUpdatedBy()),
		}
		items = append(items, item)
	}

	return &PaymentMethodSearchOut{
		Data: items,
	}
}

func ConvertToPaymentMethodOut(res *paymentpb.PaymentMethodResponse) *PaymentMethodOut {
	if res == nil {
		return nil
	}

	createdAt, _ := time.Parse(time.RFC3339, res.GetCreatedAt())
	var updatedAt *time.Time
	if res.GetUpdatedAt() != "" {
		t, _ := time.Parse(time.RFC3339, res.GetUpdatedAt())
		updatedAt = &t
	}

	item := &PaymentMethodOut{
		Id:          res.GetId(),
		Name:        res.GetName(),
		Type:        res.GetType(),
		Description: res.GetDescription(),
		IsActive:    res.GetIsActive(),
		CreatedAt:   createdAt,
		CreatedBy:   int(res.GetCreatedBy()),
		UpdatedAt:   updatedAt,
		UpdatedBy:   int(res.GetUpdatedBy()),
	}

	return item
}

func ConvertToPaymentMethodDeleteOut(res *paymentpb.PaymentMethodDeleteResponse) *PaymentMethodDeleteOut {
	if res == nil {
		return nil
	}
	deletedAt, _ := time.Parse(time.RFC3339, res.GetTime())
	return &PaymentMethodDeleteOut{
		Time: &deletedAt,
	}
}

// UserSearchOut - response with a list of users
type UserSearchOut struct {
	Data []*UserOut
}

// UserOut - response with user
type UserOut struct {
	Id             int64      `json:"id"`
	ExternalId     string     `json:"external_id"`
	ExternalType   string     `json:"external_type"`
	IsBlocked      bool       `json:"is_blocked"`
	Phone1         int64      `json:"phone1"`
	Phone1Verified bool       `json:"phone1_verified"`
	Phone2         int64      `json:"phone2"`
	Phone2Verified bool       `json:"phone2_verified"`
	Email          string     `json:"email"`
	EmailVerified  bool       `json:"email_verified"`
	PasswordHash   string     `json:"password_hash"`
	Address        string     `json:"address"`
	Username       string     `json:"username"`
	FirstName      string     `json:"first_name"`
	MiddleName     string     `json:"middle_name"`
	LastName       string     `json:"last_name"`
	CreatedAt      time.Time  `json:"created_at"`
	CreatedBy      int64      `json:"created_by"`
	UpdatedAt      *time.Time `json:"updated_at"`
	UpdatedBy      int64      `json:"updated_by"`
}

// UserDeleteOut - response to delete a user
type UserDeleteOut struct {
	Time *time.Time
}

// AttributeOut ответ с атрибутом
type AttributeOut struct {
	Id    int64  `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

// AttributeSearchOut ответ со списком атрибутов
type AttributeSearchOut struct {
	Data []*AttributeOut `json:"data"`
}

type PingOut struct {
	Data bool `json:"data"`
}

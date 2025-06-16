package models

import (
	"time"
)

// UserSearchOut - ответ с списком пользователей
type UserSearchOut struct {
	Data []*UserOut
}

func ConvertUserToSearchOut(items *[]*User) *UserSearchOut {
	if items == nil {
		return &UserSearchOut{}
	}
	if len(*items) == 0 {
		return &UserSearchOut{}
	}
	result := make([]*UserOut, 0, len(*items))
	for _, item := range *items {
		result = append(result, ConvertUserToOut(item))
	}
	return &UserSearchOut{
		Data: result,
	}
}

// UserOut - ответ с данными пользователя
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

// ConvertUserToOut - конвертирует User в UserOut
func ConvertUserToOut(item *User) *UserOut {
	if item == nil {
		return &UserOut{}
	}

	out := &UserOut{
		Id:             item.Id,
		IsBlocked:      item.IsBlocked,
		Phone1:         item.Phone1,
		Phone1Verified: item.Phone1Verified,
		Phone2Verified: item.Phone2Verified,
		Email:          item.Email,
		EmailVerified:  item.EmailVerified,
		Address:        item.Address,
		Username:       item.Username,
		FirstName:      item.FirstName,
		MiddleName:     item.MiddleName,
		LastName:       item.LastName,
		CreatedAt:      item.CreatedAt,
		CreatedBy:      item.CreatedBy,
	}

	if item.ExternalId.Valid {
		out.ExternalId = item.ExternalId.String
		out.ExternalType = item.ExternalType.String
	}
	if item.UpdatedAt.Valid {
		out.UpdatedAt = &item.UpdatedAt.Time
		out.UpdatedBy = item.UpdatedBy.Int64
	}
	if item.Phone2.Valid {
		out.Phone2 = item.Phone2.Int64
	}

	return out
}

// UserDeleteOut - ответ с данными о удалении пользователя
type UserDeleteOut struct {
	Time *time.Time
}

// PingOut - ответ с данными о проверке сервера
type PingOut struct {
	Data bool `json:"data"`
}

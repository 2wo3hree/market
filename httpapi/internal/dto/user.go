package dto

import (
	"time"

	"httpapi/internal/models"
)

type Users []*User

// User - модель пользователя
type User struct {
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

// NewUser - конструктор сущности
func NewUser(data *models.UserOut) *User {
	if data == nil {
		return nil
	}

	item := &User{
		Id:             data.Id,
		ExternalId:     data.ExternalId,
		ExternalType:   data.ExternalType,
		IsBlocked:      data.IsBlocked,
		Phone1:         data.Phone1,
		Phone1Verified: data.Phone1Verified,
		Phone2:         data.Phone2,
		Phone2Verified: data.Phone2Verified,
		Email:          data.Email,
		EmailVerified:  data.EmailVerified,
		Address:        data.Address,
		Username:       data.Username,
		FirstName:      data.FirstName,
		MiddleName:     data.MiddleName,
		LastName:       data.LastName,
		CreatedAt:      data.CreatedAt,
		CreatedBy:      data.CreatedBy,
	}

	if data.UpdatedAt != nil {
		item.UpdatedAt = data.UpdatedAt
		item.UpdatedBy = data.UpdatedBy
	}
	return item
}

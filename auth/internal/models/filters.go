package models

import (
	"github.com/market/tools/pkg/helpers"
)

// UsersFilter - фильтры для фильтрации пользователей из базы данных
type UsersFilter struct {
	helpers.Pagination
	ExternalId     string `json:"external_id"`
	ExternalType   string `json:"external_type"`
	IsBlocked      string `json:"is_blocked"`
	Phone1         int64  `json:"phone1"`
	Phone1Verified string `json:"phone1_verified"`
	Phone2         int64  `json:"phone2"`
	Phone2Verified string `json:"phone2_verified"`
	Email          string `json:"email"`
	EmailVerified  string `json:"email_verified"`
	Address        string `json:"address"`
	Username       string `json:"username"`
	FirstName      string `json:"first_name"`
	MiddleName     string `json:"middle_name"`
	LastName       string `json:"last_name"`
	OrderBy        string `json:"order_by"`
}

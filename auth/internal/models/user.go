package models

import (
	"database/sql"
	"time"
)

type Users []*User

// User - модель пользователя
type User struct {
	Id             int64          `json:"id"`
	ExternalId     sql.NullString `json:"external_id"`
	ExternalType   sql.NullString `json:"external_type"`
	IsBlocked      bool           `json:"is_blocked"`
	Phone1         int64          `json:"phone1"`
	Phone1Verified bool           `json:"phone1_verified"`
	Phone2         sql.NullInt64  `json:"phone2"`
	Phone2Verified bool           `json:"phone2_verified"`
	Email          string         `json:"email"`
	EmailVerified  bool           `json:"email_verified"`
	PasswordHash   string         `json:"password_hash"`
	Address        string         `json:"address"`
	Username       string         `json:"username"`
	FirstName      string         `json:"first_name"`
	MiddleName     string         `json:"middle_name"`
	LastName       string         `json:"last_name"`
	CreatedAt      time.Time      `json:"created_at"`
	CreatedBy      int64          `json:"created_by"`
	UpdatedAt      sql.NullTime   `json:"updated_at"`
	UpdatedBy      sql.NullInt64  `json:"updated_by"`
	DeletedAt      sql.NullTime   `json:"deleted_at"`
	DeletedBy      sql.NullInt64  `json:"deleted_by"`
}

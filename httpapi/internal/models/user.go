package models

import (
	"database/sql"
	"time"
)

// Users тип данных для списка пользователей
type Users []User

// User модель данных пользователя
type User struct {
	Id           int64          `json:"id"`
	ExternalId   string         `json:"external_id"`
	ExternalType string         `json:"external_type"`
	IsBlocked    bool           `json:"is_blocked"`
	Username     string         `json:"username"`
	Email        sql.NullString `json:"email"`
	Name         string         `json:"name"`
	FirstName    string         `json:"first_name"`
	MiddleName   string         `json:"middle_name"`
	LastName     string         `json:"last_name"`
	CreatedAt    time.Time      `json:"created_at"`
	CreatedBy    int            `json:"created_by"`
	UpdatedAt    sql.NullTime   `json:"updated_at"`
	UpdatedBy    sql.NullInt64  `json:"updated_by"`
}

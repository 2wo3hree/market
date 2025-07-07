package models

import (
	"database/sql"
	"time"
)

type Stores []*Store

type Store struct {
	Id        int64         `json:"id"`
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Phone1    *int64        `json:"phone1,omitempty"`
	Phone2    *int64        `json:"phone2,omitempty"`
	Lat       *string       `json:"lat,omitempty"`
	Lng       *string       `json:"lng,omitempty"`
	Status    string        `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	CreatedBy int64         `json:"created_by"`
	UpdatedAt sql.NullTime  `json:"updated_at"`
	UpdatedBy sql.NullInt64 `json:"updated_by"`
	DeletedAt sql.NullTime  `json:"deleted_at"`
	DeletedBy sql.NullInt64 `json:"deleted_by"`
}

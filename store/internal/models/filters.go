package models

import (
	"database/sql"
	"time"

	"github.com/market/tools/pkg/helpers"
)

// StoresFilter фильтр для поиска магазина
type StoresFilter struct {
	helpers.Pagination
	Name    string  `json:"name"`
	Address string  `json:"address"`
	Status  string  `json:"status"`
	OrderBy string  `json:"order_by"`
	Phone1  *int64  `json:"phone1,omitempty"`
	Phone2  *int64  `json:"phone2,omitempty"`
	Lat     *string `json:"lat,omitempty"`
	Lng     *string `json:"lng,omitempty"`
}

// StoresUpdateFilter фильтр для обвноления магазина
type StoresUpdateFilter struct {
	Id        int64         `json:"id"`
	Name      *string       `json:"name,omitempty"`
	Address   *string       `json:"address,omitempty"`
	Phone1    *int64        `json:"phone1,omitempty"`
	Phone2    *int64        `json:"phone2,omitempty"`
	Lat       *string       `json:"lat,omitempty"`
	Lng       *string       `json:"lng,omitempty"`
	Status    *string       `json:"status,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
	CreatedBy int64         `json:"created_by"`
	UpdatedAt sql.NullTime  `json:"updated_at"`
	UpdatedBy sql.NullInt64 `json:"updated_by"`
	DeletedAt sql.NullTime  `json:"deleted_at"`
	DeletedBy sql.NullInt64 `json:"deleted_by"`
}

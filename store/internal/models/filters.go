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
	Phone1  *int64  `json:"phone1"`
	Phone2  *int64  `json:"phone2"`
	Lat     *string `json:"lat"`
	Lng     *string `json:"lng"`
}

// StoresUpdateFilter фильтр для обвноления магазина
type StoresUpdateFilter struct {
	Id        int64         `json:"id"`
	Name      *string       `json:"name"`
	Address   *string       `json:"address"`
	Phone1    *int64        `json:"phone1"`
	Phone2    *int64        `json:"phone2"`
	Lat       *string       `json:"lat"`
	Lng       *string       `json:"lng"`
	Status    *string       `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	CreatedBy int64         `json:"created_by"`
	UpdatedAt sql.NullTime  `json:"updated_at"`
	UpdatedBy sql.NullInt64 `json:"updated_by"`
	DeletedAt sql.NullTime  `json:"deleted_at"`
	DeletedBy sql.NullInt64 `json:"deleted_by"`
}

package warehouse

import (
	"database/sql"
	"time"
)

// Warehouses список складов
type Warehouses []*Warehouse

type Warehouse struct {
	Id        int64         `json:"id"`
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Phone1    int           `json:"phone1"`
	Phone2    int           `json:"phone2"`
	Lat       string        `json:"lat"`
	Lon       string        `json:"lon"`
	Status    string        `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	CreatedBy int           `json:"created_by"`
	UpdatedAt sql.NullTime  `json:"updated_at"`
	UpdatedBy sql.NullInt64 `json:"updated_by"`
	DeletedAt sql.NullTime  `json:"deleted_at"`
	DeletedBy sql.NullInt64 `json:"deleted_by"`
}

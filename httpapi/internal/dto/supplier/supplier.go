package supplier

import (
	"database/sql"
	"time"

	"httpapi/internal/models/supplier"
)

type SupplierStatus int

const (
	StatusOneActive SupplierStatus = iota + 1
	StatusTwoBlocked
	StatusThreePending
)

// Suppliers keeps info about suppliers
type Suppliers []*Supplier

type Supplier struct {
	Id          int64          `json:"id"`
	Name        string         `json:"name"`
	Address     string         `json:"address"`
	Phone1      string         `json:"phone1"`
	Phone2      string         `json:"phone2"`
	Lat         string         `json:"lat"`
	Lon         string         `json:"lon"`
	Status      SupplierStatus `json:"status"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	CreatedBy   int            `json:"created_by"`
	UpdatedAt   sql.NullTime   `json:"updated_at"`
	UpdatedBy   sql.NullInt64  `json:"updated_by"`
	DeletedAt   sql.NullTime   `json:"deleted_at"`
	DeletedBy   sql.NullInt64  `json:"deleted_by"`
}

func (s SupplierStatus) ToProto() int32 {
    return int32(s)
}

func StatusFromProto(status int32) SupplierStatus {
    switch status {
    case 1:
        return StatusOneActive
    case 2:
        return StatusTwoBlocked
    case 3:
        return StatusThreePending
    default:
        return StatusOneActive
    }
}

func SupplierStatusFromString(s string) SupplierStatus {
    switch s {
    case "active":
        return StatusOneActive
    case "blocked":
        return StatusTwoBlocked
    case "pending":
        return StatusThreePending
    default:
        return StatusOneActive
    }
}

// NewSupplier конструктор сущности
func NewSupplier(data *supplier.SupplierOut) *Supplier {
    if data == nil {
        return nil
    }

    return &Supplier{
        Id:          data.Id,
        Name:        data.Name,
        Address:     data.Address,
        Phone1:      data.Phone1,
        Phone2:      stringFromPtr(data.Phone2),
        Lat:         data.Lat,
        Lon:         data.Lon,
        Status:      SupplierStatusFromString(data.Status),
        Description: stringFromPtr(data.Description),
        CreatedAt:   data.CreatedAt,
        CreatedBy:   int(data.CreatedBy),
        UpdatedAt:   timeFromPtr(data.UpdatedAt),
        UpdatedBy:   int64FromPtr(data.UpdatedBy),
    }
}


func stringFromPtr(s *string) string {
    if s == nil {
        return ""
    }
    return *s
}

func timeFromPtr(t *time.Time) sql.NullTime {
    if t == nil {
        return sql.NullTime{Valid: false}
    }
    return sql.NullTime{Time: *t, Valid: true}
}

func int64FromPtr(i *int64) sql.NullInt64 {
    if i == nil {
        return sql.NullInt64{Valid: false}
    }
    return sql.NullInt64{Int64: *i, Valid: true}
}

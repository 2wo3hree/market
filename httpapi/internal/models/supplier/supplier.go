package supplier

import (
	"database/sql"
	"time"
)

type SupplierStatus int

const (
	StatusOneActive SupplierStatus = iota + 1
	StatusTwoBlocked
	StatusThreePending
)

type Suppliers []*Supplier

type Supplier struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	PhoneOne 	string		  `json:"phone1"`
	PhoneTwo 	string		  `json:"phone2"`
	Lat 		string 		  `json:"lat"`
	Lon 		string 		  `json:"lon"`
	Status 		SupplierStatus`json:"status"`
	Description string        `json:"description"`
	CreatedAt   time.Time     `json:"created_at"`
	CreatedBy   int           `json:"created_by"`
	UpdatedAt   sql.NullTime  `json:"updated_at"`
	UpdatedBy   sql.NullInt64 `json:"updated_by"`
	DeletedAt   sql.NullTime  `json:"deleted_at"`
	DeletedBy   sql.NullInt64 `json:"deleted_by"`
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

func NewSupplier(data *SupplierOut) *Supplier {
    if data == nil {
        return nil
    }

    item := &Supplier{
        Id:          data.Id,
        Name:        data.Name,
        Address:     data.Address, 
        PhoneOne:    data.Phone1,
        PhoneTwo:    stringFromPtr(data.Phone2),
        Lat:         data.Lat,
        Lon:         data.Lon,
        Status:      SupplierStatusFromString(data.Status),
        Description: stringFromPtr(data.Description),
        CreatedAt:   data.CreatedAt,
        CreatedBy:   int(data.CreatedBy),
    }

    
    if data.UpdatedAt != nil {
        item.UpdatedAt = sql.NullTime{Time: *data.UpdatedAt, Valid: true}
        // item.UpdatedBy = data.UpdatedBy
    }

    return item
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

func stringFromPtr(s *string) string {
    if s == nil {
        return ""
    }
    return *s
}

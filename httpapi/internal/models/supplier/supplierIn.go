package supplier

import (
	"time"

	pbsupplier "github.com/market/tools/pkg/supplier/grpc/gen"
)

// SupplierSearchIn request for searching suppliers
type SupplierSearchIn struct {
    Name    string        `json:"name"`
    Address string        `json:"address"`
    Status  int32         `json:"status"`
    Lat     string        `json:"lat"`
    Lon     string        `json:"lon"`
    Radius  int32         `json:"radius"`
    Limit   int64         `json:"limit"`
    Offset  int64         `json:"offset"`
    Timeout time.Duration `json:"timeout"`
}

func (r *SupplierSearchIn) ToPbModel() *pbsupplier.SupplierSearchRequest {
    return &pbsupplier.SupplierSearchRequest{
        Name:    r.Name,
        Address: r.Address,
        Status:  r.Status,
        NearLat: r.Lat,
        NearLon: r.Lon,
        Radius:  r.Radius,
        Limit:   r.Limit,
        Offset:  r.Offset,
    }
}

// SupplierItemIn request for getting a single supplier
type SupplierItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// SupplierCreateIn request for creating a supplier
type SupplierCreateIn struct {
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Phone1      string        `json:"phone1"`
	Phone2      string        `json:"phone2"`
	Lat         string        `json:"lat"`
	Lon         string        `json:"lon"`
	Status      int32         `json:"status"`
	Description string        `json:"description"`
	CreatedBy   int64         `json:"created_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SupplierCreateIn) ToPbModel() *pbsupplier.SupplierCreateRequest {
	return &pbsupplier.SupplierCreateRequest{
		Name:        r.Name,
		Address:     r.Address,
		Phone1:      r.Phone1,
		Phone2:      r.Phone2,
		Lat:         r.Lat,
		Lon:         r.Lon,
		Status:      r.Status,
		Description: r.Description,
		CreatedBy:   r.CreatedBy,
	}
}

// SupplierUpdateIn request for updating a supplier
type SupplierUpdateIn struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Phone1      string        `json:"phone1"`
	Phone2      string        `json:"phone2"`
	Lat         string        `json:"lat"`
	Lon         string        `json:"lon"`
	Status      int32         `json:"status"`
	Description string        `json:"description"`
	UpdatedBy   int64         `json:"updated_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SupplierUpdateIn) ToPbModel() *pbsupplier.SupplierUpdateRequest {
	return &pbsupplier.SupplierUpdateRequest{
		Id:          r.Id,
		Name:        r.Name,
		Address:     r.Address,
		Phone1:      r.Phone1,
		Phone2:      r.Phone2,
		Lat:         r.Lat,
		Lon:         r.Lon,
		Status:      r.Status,
		Description: r.Description,
		UpdatedBy:   r.UpdatedBy,
	}
}

// SupplierDeleteIn request for deleting a supplier
type SupplierDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *SupplierDeleteIn) ToPbModel() *pbsupplier.SupplierDeleteRequest {
	return &pbsupplier.SupplierDeleteRequest{
		Id:        r.Id,
		DeletedBy: r.DeletedBy,
	}
}

func ConvertToSupplierDeleteIn(deletedBy int64, id int64) *SupplierDeleteIn {
	return &SupplierDeleteIn{
		Id:        id,
		DeletedBy: deletedBy,
	}
}

// =============================================

type PingIn struct {
	Data struct{} `json:"data"`
}

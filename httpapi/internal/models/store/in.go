package store

import (
	"time"

	pb "github.com/market/tools/pkg/store/grpc/gen/store"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// StoreSearchIn запрос на получение списка магазинов по фильтру
type StoreSearchIn struct {
	Name    string        `json:"name"`
	Address string        `json:"address"`
	Status  string        `json:"status"`
	OrderBy string        `json:"order_by"`
	Phone1  *int64        `json:"phone1,omitempty"`
	Phone2  *int64        `json:"phone2,omitempty"`
	Lat     *string       `json:"lat,omitempty"`
	Lng     *string       `json:"lng,omitempty"`
	Limit   int64         `json:"limit"`
	Offset  int64         `json:"offset"`
	Timeout time.Duration `json:"timeout"`
}

func (r *StoreSearchIn) ToPbModel() *pb.StoreSearchRequest {
	return &pb.StoreSearchRequest{
		Name:    r.Name,
		Address: r.Address,
		Status:  r.Status,
		OrderBy: r.OrderBy,
		Phone1:  &wrapperspb.Int64Value{Value: *r.Phone1},
		Phone2:  wrapperspb.Int64(*r.Phone2),
		Lat:     wrapperspb.String(*r.Lat),
		Lng:     wrapperspb.String(*r.Lng),
		Limit:   r.Limit,
		Offset:  r.Offset,
	}
}

// StoreItemIn запрос на поиск магазина
type StoreItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// StoreCreateIn запрос на создание магазина
type StoreCreateIn struct {
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Phone1    *int64        `json:"phone1,omitempty"`
	Phone2    *int64        `json:"phone2,omitempty"`
	Lat       *string       `json:"lat,omitempty"`
	Lng       *string       `json:"lng,omitempty"`
	Status    string        `json:"status"`
	CreatedBy int64         `json:"created_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *StoreCreateIn) ToPbModel() *pb.StoreCreateRequest {
	return &pb.StoreCreateRequest{
		Name:      r.Name,
		Address:   r.Address,
		Phone1:    wrapperspb.Int64(*r.Phone1),
		Phone2:    wrapperspb.Int64(*r.Phone2),
		Lat:       wrapperspb.String(*r.Lat),
		Lng:       wrapperspb.String(*r.Lng),
		Status:    r.Status,
		CreatedBy: r.CreatedBy,
	}
}

// StoreUpdateIn запрос на редактирование магазина
type StoreUpdateIn struct {
	Id        int64         `json:"id"`
	Name      *string       `json:"name,omitempty"`
	Address   *string       `json:"address,omitempty"`
	Phone1    *int64        `json:"phone1,omitempty"`
	Phone2    *int64        `json:"phone2,omitempty"`
	Lat       *string       `json:"lat,omitempty"`
	Lng       *string       `json:"lng,omitempty"`
	Status    *string       `json:"status,omitempty"`
	UpdatedBy int64         `json:"updated_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *StoreUpdateIn) ToPbModel() *pb.StoreUpdateRequest {
	return &pb.StoreUpdateRequest{
		Id:        r.Id,
		Name:      wrapperspb.String(*r.Name),
		Address:   wrapperspb.String(*r.Address),
		Phone1:    wrapperspb.Int64(*r.Phone1),
		Phone2:    wrapperspb.Int64(*r.Phone2),
		Lat:       wrapperspb.String(*r.Lat),
		Lng:       wrapperspb.String(*r.Lng),
		Status:    wrapperspb.String(*r.Status),
		UpdatedBy: r.UpdatedBy,
	}
}

// StoreDeleteIn запрос на soft удаление магазина
type StoreDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *StoreDeleteIn) ToPbModel() *pb.StoreDeleteRequest {
	return &pb.StoreDeleteRequest{
		Id:        r.Id,
		DeletedBy: r.DeletedBy,
	}
}

func ConvertToStoreDeleteIn(deletedBy int64, id int) *StoreDeleteIn {
	return &StoreDeleteIn{
		Id:        int64(id),
		DeletedBy: deletedBy,
	}
}

// =============================================

type PingIn struct {
	Data struct{} `json:"data"`
}

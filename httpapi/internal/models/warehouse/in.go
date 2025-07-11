package warehouse

import "time"

// WarehouseSearchIn запрос на получение списка складов
type WarehouseSearchIn struct {
	Id      int64         `json:"id"`
	Name    string        `json:"name"`
	Address string        `json:"address"`
	Phone1  int           `json:"phone1"`
	Phone2  int           `json:"phone2"`
	Lat     string        `json:"lat"`
	Lon     string        `json:"lon"`
	Status  string        `json:"status"`
	OrderBy string        `json:"order_by"`
	Limit   int64         `json:"limit"`
	Offset  int64         `json:"offset"`
	Timeout time.Duration `json:"timeout"`
}

//func (r *WarehouseSearchIn) ToPbModel() *pb.WarehouseSearchRequest {
//	return &pb.WarehouseSearchRequest{
//		Name:    r.Name,
//		Address: r.Address,
//		Status:  r.Status,
//		OrderBy: r.OrderBy,
//		Limit:   r.Limit,
//		Offset:  r.Offset,
//	}
//}

// WarehouseItemIn запрос на поиск склада
type WarehouseItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// WarehouseCreateIn запрос на создание склада
type WarehouseCreateIn struct {
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Phone1    int           `json:"phone1"`
	Phone2    int           `json:"phone2"`
	Lat       string        `json:"lat"`
	Lon       string        `json:"lon"`
	Status    string        `json:"status"`
	CreatedBy int           `json:"created_by"`
	Timeout   time.Duration `json:"timeout"`
}

//func (r *WarehouseCreateIn) ToPbModel() *pb.WarehouseCreateRequest {
//	return &pb.WarehouseCreateRequest{
//		Name:      r.Name,
//		Address:   r.Address,
//		Phone1:    r.Phone1,
//		Phone2:    r.Phone2,
//		Lat:       r.Lat,
//		Lon:       r.Lon,
//		Status:    r.Status,
//		CreatedBy: int64(r.CreatedBy),
//	}
//}

// WarehouseUpdateIn запрос на редактирование склада
type WarehouseUpdateIn struct {
	Id        int64         `json:"id"`
	Name      string        `json:"name"`
	Address   string        `json:"address"`
	Phone1    int           `json:"phone1"`
	Phone2    int           `json:"phone2"`
	Lat       string        `json:"lat"`
	Lon       string        `json:"lon"`
	Status    string        `json:"status"`
	UpdatedBy int           `json:"updated_by"`
	Timeout   time.Duration `json:"timeout"`
}

//func (r *WarehouseUpdateIn) ToPbModel() *pb.WarehouseUpdateRequest {
//	return &pb.WarehouseUpdateRequest{
//		Id:        r.Id,
//		Name:      r.Name,
//		Address:   r.Address,
//		Phone1:    r.Phone1,
//		Phone2:    r.Phone2,
//		Lat:       r.Lat,
//		Lon:       r.Lon,
//		Status:    r.Status,
//		UpdatedBy: int64(r.UpdatedBy),
//	}
//}

// WarehouseDeleteIn запрос на soft удаление категории товара
type WarehouseDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

////func (r *CategoryDeleteIn) ToPbModel() *pb.CategoryDeleteRequest {
////	return &pb.CategoryDeleteRequest{
////		Id:        r.Id,
////		DeletedBy: r.DeletedBy,
////	}
////}

func ConvertToWarehouseDeleteIn(deletedBy int64, id int) *WarehouseDeleteIn {
	return &WarehouseDeleteIn{
		Id:        int64(id),
		DeletedBy: deletedBy,
	}
}

// =============================================

//type PingIn struct {
//	Data struct{} `json:"data"`
//}

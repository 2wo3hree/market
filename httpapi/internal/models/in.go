package models

import (
	"time"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
)

// CategorySearchIn запрос на получение списка категорий / подкатегорий товаров
type CategorySearchIn struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	ParentId    int64         `json:"parent_id"`
	IsArchive   string        `json:"is_archive"`
	OrderBy     string        `json:"order_by"`
	Limit       int64         `json:"limit"`
	Offset      int64         `json:"offset"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *CategorySearchIn) ToPbModel() *pb.CategorySearchRequest {
	return &pb.CategorySearchRequest{
		Name:        r.Name,
		Description: r.Description,
		ParentId:    r.ParentId,
		IsArchive:   r.IsArchive,
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// CategoryItemIn запрос на поиск категории товара
type CategoryItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// CategoryCreateIn запрос на создание категории товара
type CategoryCreateIn struct {
	Name        string        `json:"name"`
	ParentId    int64         `json:"parent_id"`
	Description string        `json:"description"`
	CreatedBy   int           `json:"created_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *CategoryCreateIn) ToPbModel() *pb.CategoryCreateRequest {
	return &pb.CategoryCreateRequest{
		Name:        r.Name,
		ParentId:    r.ParentId,
		Description: r.Description,
		CreatedBy:   int64(r.CreatedBy),
	}
}

// CategoryUpdateIn запрос на редактирование категории товара
type CategoryUpdateIn struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	ParentId    int64         `json:"parent_id"`
	Description string        `json:"description"`
	IsArchive   bool          `json:"is_archive"`
	UpdatedBy   int           `json:"updated_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *CategoryUpdateIn) ToPbModel() *pb.CategoryUpdateRequest {
	return &pb.CategoryUpdateRequest{
		Id:          r.Id,
		Name:        r.Name,
		ParentId:    r.ParentId,
		Description: r.Description,
		IsArchive:   r.IsArchive,
		UpdatedBy:   int64(r.UpdatedBy),
	}
}

// CategoryDeleteIn запрос на soft удаление категории товара
type CategoryDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *CategoryDeleteIn) ToPbModel() *pb.CategoryDeleteRequest {
	return &pb.CategoryDeleteRequest{
		Id:        r.Id,
		DeletedBy: r.DeletedBy,
	}
}

func ConvertToCategoryDeleteIn(deletedBy int64, id int) *CategoryDeleteIn {
	return &CategoryDeleteIn{
		Id:        int64(id),
		DeletedBy: deletedBy,
	}
}

// =============================================


// SuppliersSearchIn запрос на получение списка Suppliers
type SuppliersSearchIn struct {
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Description string        `json:"description"`
	Limit       int64         `json:"limit"`
	Offset      int64         `json:"offset"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SuppliersSearchIn) ToPbModel() *pb.SuppliersSearchRequest {
	return &pb.SuppliersSearchRequest{
		Name:        r.Name,
		Address:     r.Address,
		Description: r.Description,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// SuppliersItemIn запрос на поиск Suppliers
type SuppliersItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// SuppliersCreateIn запрос на создание Suppliers
type SuppliersCreateIn struct {
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Description string        `json:"description"`
	CreatedBy   int           `json:"created_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SuppliersCreateIn) ToPbModel() *pb.SuppliersCreateRequest {
	return &pb.SuppliersCreateRequest{
		Name:        r.Name,
		Address:     r.Address,
		Description: r.Description,
		CreatedBy:   int64(r.CreatedBy),
	}
}

// SuppliersUpdateIn запрос на редактирование Suppliers
type SuppliersUpdateIn struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Description string        `json:"description"`
	UpdatedBy   int           `json:"updated_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SuppliersUpdateIn) ToPbModel() *pb.SuppliersUpdateRequest {
	return &pb.SuppliersUpdateRequest{
		Id:          r.Id,
		Name:        r.Name,
		Address:     r.Address,
		Description: r.Description,
		UpdatedBy:   int64(r.UpdatedBy),
	}
}

// SuppliersDeleteIn запрос на soft удаление категории товара
type SuppliersDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *SuppliersDeleteIn) ToPbModel() *pb.SuppliersDeleteRequest {
	return &pb.SuppliersDeleteRequest{
		Id:        r.Id,
		DeletedBy: r.DeletedBy,
	}
}

func ConvertToSuppliersDeleteIn(deletedBy int64, id int) *SuppliersDeleteIn {
	return &SuppliersDeleteIn{
		Id:        int64(id),
		DeletedBy: deletedBy,
	}
}

// =============================================

type PingIn struct {
	Data struct{} `json:"data"`
}

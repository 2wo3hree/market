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


// SupplierSearchIn запрос на получение списка Supplier
type SupplierSearchIn struct {
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Description string        `json:"description"`
	Limit       int64         `json:"limit"`
	Offset      int64         `json:"offset"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SupplierSearchIn) ToPbModel() *pb.SupplierSearchRequest {
	return &pb.SupplierSearchRequest{
		Name:        r.Name,
		Address:     r.Address,
		Description: r.Description,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// SupplierItemIn запрос на поиск Supplier
type SupplierItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// SupplierCreateIn запрос на создание Supplier
type SupplierCreateIn struct {
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Description string        `json:"description"`
	CreatedBy   int           `json:"created_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SupplierCreateIn) ToPbModel() *pb.SupplierCreateRequest {
	return &pb.SupplierCreateRequest{
		Name:        r.Name,
		Address:     r.Address,
		Description: r.Description,
		CreatedBy:   int64(r.CreatedBy),
	}
}

// SupplierUpdateIn запрос на редактирование Supplier
type SupplierUpdateIn struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Description string        `json:"description"`
	UpdatedBy   int           `json:"updated_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *SupplierUpdateIn) ToPbModel() *pb.SupplierUpdateRequest {
	return &pb.SupplierUpdateRequest{
		Id:          r.Id,
		Name:        r.Name,
		Address:     r.Address,
		Description: r.Description,
		UpdatedBy:   int64(r.UpdatedBy),
	}
}

// SupplierDeleteIn запрос на soft удаление категории товара
type SupplierDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *SupplierDeleteIn) ToPbModel() *pb.SupplierDeleteRequest {
	return &pb.SupplierDeleteRequest{
		Id:        r.Id,
		DeletedBy: r.DeletedBy,
	}
}

func ConvertToSupplierDeleteIn(deletedBy int64, id int) *SupplierDeleteIn {
	return &SupplierDeleteIn{
		Id:        int64(id),
		DeletedBy: deletedBy,
	}
}

// =============================================

type PingIn struct {
	Data struct{} `json:"data"`
}

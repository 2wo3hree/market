package models

import (
	"time"

	pb "github.com/market/tools/pkg/catalog/grpc/gen"
	paymentpb "github.com/market/tools/pkg/payment/grpc/gen"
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

// PaymentMethodSearchIn запрос на получение списка методов платежей
type PaymentMethodSearchIn struct {
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Description string        `json:"description"`
	IsActive    string        `json:"is_active"`
	OrderBy     string        `json:"order_by"`
	Limit       int64         `json:"limit"`
	Offset      int64         `json:"offset"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *PaymentMethodSearchIn) ToPbModel() *paymentpb.PaymentMethodSearchRequest {
	return &paymentpb.PaymentMethodSearchRequest{
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		IsActive:    r.IsActive == "true",
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// PaymentMethodItemIn запрос на поиск метода платежа
type PaymentMethodItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// PaymentMethodCreateIn запрос на создание метода платежа
type PaymentMethodCreateIn struct {
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Description string        `json:"description"`
	CreatedBy   int           `json:"created_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *PaymentMethodCreateIn) ToPbModel() *paymentpb.PaymentMethodCreateRequest {
	return &paymentpb.PaymentMethodCreateRequest{
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		CreatedBy:   int64(r.CreatedBy),
	}
}

// PaymentMethodUpdateIn запрос на редактирование метода платежа
type PaymentMethodUpdateIn struct {
	Id          int64         `json:"id"`
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Description string        `json:"description"`
	IsActive    bool          `json:"is_active"`
	UpdatedBy   int           `json:"updated_by"`
	Timeout     time.Duration `json:"timeout"`
}

func (r *PaymentMethodUpdateIn) ToPbModel() *paymentpb.PaymentMethodUpdateRequest {
	return &paymentpb.PaymentMethodUpdateRequest{
		Id:          r.Id,
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		IsActive:    r.IsActive,
		UpdatedBy:   int64(r.UpdatedBy),
	}
}

// PaymentMethodDeleteIn запрос на soft удаление метода платежа
type PaymentMethodDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"deleted_by"`
	Timeout   time.Duration `json:"timeout"`
}

func (r *PaymentMethodDeleteIn) ToPbModel() *paymentpb.PaymentMethodDeleteRequest {
	return &paymentpb.PaymentMethodDeleteRequest{
		Id:        r.Id,
		DeletedBy: r.DeletedBy,
	}
}

func ConvertToPaymentMethodDeleteIn(deletedBy int64, id int) *PaymentMethodDeleteIn {
	return &PaymentMethodDeleteIn{
		Id:        int64(id),
		DeletedBy: deletedBy,
	}
}

// =============================================

type PingIn struct {
	Data struct{} `json:"data"`
}

// =============================================

// UserSearchIn - request to find users by filters
type UserSearchIn struct {
	ExternalId     string        `json:"external_id"`
	ExternalType   string        `json:"external_type"`
	IsBlocked      string        `json:"is_blocked"`
	Phone1         int64         `json:"phone1"`
	Phone1Verified string        `json:"phone1_verified"`
	Phone2         int64         `json:"phone2"`
	Phone2Verified string        `json:"phone2_verified"`
	Email          string        `json:"email"`
	EmailVerified  string        `json:"email_verified"`
	Address        string        `json:"address"`
	Username       string        `json:"username"`
	FirstName      string        `json:"first_name"`
	MiddleName     string        `json:"middle_name"`
	LastName       string        `json:"last_name"`
	OrderBy        string        `json:"order_by"`
	Limit          int64         `json:"limit"`
	Offset         int64         `json:"offset"`
	Timeout        time.Duration `json:"timeout"`
}

func (rr *UserSearchIn) String() string {
	// TODO: write correct output
	return rr.Username
}

// UserItemIn - request to find a user
type UserItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// UserCreateIn - request to create a user
type UserCreateIn struct {
	ExternalId     string        `json:"external_id"`
	ExternalType   string        `json:"external_type"`
	Phone1         int64         `json:"phone1"`
	Phone1Verified bool          `json:"phone1_verified"`
	Phone2         int64         `json:"phone2"`
	Phone2Verified bool          `json:"phone2_verified"`
	Email          string        `json:"email"`
	EmailVerified  bool          `json:"email_verified"`
	PasswordHash   string        `json:"password_hash"`
	Address        string        `json:"address"`
	Username       string        `json:"username"`
	FirstName      string        `json:"first_name"`
	MiddleName     string        `json:"middle_name"`
	LastName       string        `json:"last_name"`
	CreatedBy      int64         `json:"created_by"`
	Timeout        time.Duration `json:"timeout"`
}

func (rr *UserCreateIn) String() string {
	// TODO: write correct output
	return rr.Username
}

// UserUpdateIn - request to update a user
type UserUpdateIn struct {
	Id             int64         `json:"id"`
	ExternalId     string        `json:"external_id"`
	ExternalType   string        `json:"external_type"`
	IsBlocked      string        `json:"is_blocked"`
	Phone1         int64         `json:"phone1"`
	Phone1Verified bool          `json:"phone1_verified"`
	Phone2         int64         `json:"phone2"`
	Phone2Verified bool          `json:"phone2_verified"`
	Email          string        `json:"email"`
	EmailVerified  bool          `json:"email_verified"`
	PasswordHash   string        `json:"password_hash"`
	Address        string        `json:"address"`
	Username       string        `json:"username"`
	FirstName      string        `json:"first_name"`
	MiddleName     string        `json:"middle_name"`
	LastName       string        `json:"last_name"`
	UpdatedBy      int64         `json:"updated_by"`
	Timeout        time.Duration `json:"timeout"`
}

func (rr *UserUpdateIn) String() string {
	// TODO: write correct output
	return rr.Username
}

// UserDeleteIn - request to delete a user
type UserDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"delete_by"`
	Timeout   time.Duration `json:"timeout"`
}

func ConvertToUserDeleteIn(deletedBy int64, id int) *UserDeleteIn {
	return &UserDeleteIn{
		Id:        int64(id),
		DeletedBy: deletedBy,
	}
}

// AttributeSearchIn запрос на получение списка атрибутов
type AttributeSearchIn struct {
	Name    string        `json:"name"`
	Value   string        `json:"value"`
	OrderBy string        `json:"order_by"`
	Limit   int64         `json:"limit"`
	Offset  int64         `json:"offset"`
	Timeout time.Duration `json:"timeout"`
}

// AttributeItemIn запрос на получение одного атрибута
type AttributeItemIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// AttributeCreateIn запрос на создание атрибута
type AttributeCreateIn struct {
	Name    string        `json:"name"`
	Value   string        `json:"value"`
	Timeout time.Duration `json:"timeout"`
}

// AttributeUpdateIn запрос на обновление атрибута
type AttributeUpdateIn struct {
	Id      int64         `json:"id"`
	Name    string        `json:"name"`
	Value   string        `json:"value"`
	Timeout time.Duration `json:"timeout"`
}

// AttributeDeleteIn запрос на удаление атрибута
type AttributeDeleteIn struct {
	Id      int64         `json:"id"`
	Timeout time.Duration `json:"timeout"`
}

// AttributeDeleteOut ответ на удаление атрибута
type AttributeDeleteOut struct {
	Deleted bool `json:"deleted"`
}

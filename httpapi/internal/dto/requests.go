package dto

import (
	"errors"
	"time"

	"httpapi/internal/models"
	"httpapi/internal/models/warehouse"

	"github.com/go-playground/validator/v10"
)

var (
	ErrExternalIdError   = errors.New("external_id is required")
	ErrExternalTypeError = errors.New("external_type is required")
)

// CategoryRequest запрос на создание / редактирование категории или подкатегории товара
type CategoryRequest struct {
	Name        string `json:"name"`
	ParentId    int64  `json:"parent_id"`
	Description string `json:"description"`
	IsArchive   string `json:"is_archive"`
}

// ToModel преобразование структуры запроса в модель
func (r *CategoryRequest) ToModel() *models.CategoryCreateIn {
	return &models.CategoryCreateIn{
		Name:        r.Name,
		ParentId:    r.ParentId,
		Description: r.Description,
	}
}

func (r *CategoryRequest) ConvertForUpdate(data *models.CategoryOut, updatedBy int) *models.CategoryUpdateIn {
	item := &models.CategoryUpdateIn{
		Id:          data.Id,
		Name:        data.Name,
		ParentId:    data.ParentId,
		Description: data.Description,
		IsArchive:   data.IsArchive,
		UpdatedBy:   updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}

	if r.ParentId > 0 {
		item.ParentId = r.ParentId
	}

	if r.Description != "" {
		item.Description = r.Description
	}

	if r.IsArchive == "true" {
		item.IsArchive = true
	}
	if r.IsArchive == "false" {
		item.IsArchive = false
	}

	return item
}

// SearchCategoriesRequest запрос на получение списка категорий
type SearchCategoriesRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentId    int64  `json:"parent_id"`
	IsArchive   string `json:"is_archive"`
	OrderBy     string `json:"order_by"`
	Limit       int64  `json:"limit"`
	Offset      int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка категорий
func (r *SearchCategoriesRequest) ToModel() *models.CategorySearchIn {
	return &models.CategorySearchIn{
		Name:        r.Name,
		Description: r.Description,
		ParentId:    r.ParentId,
		IsArchive:   r.IsArchive,
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// PaymentMethodRequest запрос на создание / редактирование метода платежа
type PaymentMethodRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	IsActive    string `json:"is_active"`
	CreatedBy   int    `json:"created_by"`
}

// ToModel преобразование структуры запроса в модель
func (r *PaymentMethodRequest) ToModel() *models.PaymentMethodCreateIn {
	return &models.PaymentMethodCreateIn{
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		CreatedBy:   r.CreatedBy,
	}
}

func (r *PaymentMethodRequest) ConvertForUpdate(data *models.PaymentMethodOut, updatedBy int) *models.PaymentMethodUpdateIn {
	item := &models.PaymentMethodUpdateIn{
		Id:          data.Id,
		Name:        data.Name,
		Type:        data.Type,
		Description: data.Description,
		IsActive:    data.IsActive,
		UpdatedBy:   updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}
	if r.Type != "" {
		item.Type = r.Type
	}
	if r.Description != "" {
		item.Description = r.Description
	}
	if r.IsActive == "true" {
		item.IsActive = true
	}
	if r.IsActive == "false" {
		item.IsActive = false
	}

	return item
}

// ======================================================

// UserRequest запрос на создание / редактирование пользователя
type UserRequest struct {
	ExternalId     string `json:"external_id" validate:"required_with=ExternalType"`
	ExternalType   string `json:"external_type" validate:"required_with=ExternalId"`
	IsBlocked      bool   `json:"is_blocked"`
	Phone1         int64  `json:"phone1" validate:"required_without=ExternalId,omitempty,gt=8999999999,lte=9999999999"`
	Phone1Verified bool   `json:"phone1_verified"`
	Phone2         int64  `json:"phone2" validate:"omitempty,gt=8999999999,lte=9999999999"`
	Phone2Verified bool   `json:"phone2_verified"`
	Email          string `json:"email" validate:"required_without=ExternalId,omitempty,email"`
	EmailVerified  bool   `json:"email_verified"`
	Password       string `json:"password" validate:"required_without=ExternalId,omitempty,min=8,max=20"`
	Address        string `json:"address" validate:"omitempty,min=2,max=100"`
	Username       string `json:"username" validate:"required_without=ExternalId,omitempty,min=2,max=20"`
	FirstName      string `json:"first_name" validate:"omitempty,min=2,max=20"`
	MiddleName     string `json:"middle_name" validate:"omitempty,min=2,max=20"`
	LastName       string `json:"last_name" validate:"omitempty,min=2,max=20"`
}

func (rr *UserRequest) IsValid(validator *validator.Validate) error {
	return validator.Struct(rr)
}

// ToModel преобразование в модель сервиса для создания пользователя
func (rr *UserRequest) ToModel(passHash string) *models.UserCreateIn {
	return &models.UserCreateIn{
		ExternalId:     rr.ExternalId,
		ExternalType:   rr.ExternalType,
		Phone1:         rr.Phone1,
		Phone1Verified: rr.Phone1Verified,
		Phone2:         rr.Phone2,
		Phone2Verified: rr.Phone2Verified,
		Email:          rr.Email,
		EmailVerified:  rr.EmailVerified,
		PasswordHash:   passHash,
		Address:        rr.Address,
		Username:       rr.Username,
		FirstName:      rr.FirstName,
		MiddleName:     rr.MiddleName,
		LastName:       rr.LastName,
	}
}

// ConvertForUpdate преобразование в модель сервиса для обновления пользователя
func (rr *UserRequest) ConvertForUpdate(data *models.UserOut, updatedBy int64, passHash string) *models.UserUpdateIn {
	item := &models.UserUpdateIn{
		Id:             data.Id,
		ExternalId:     data.ExternalId,
		ExternalType:   data.ExternalType,
		Phone1:         data.Phone1,
		Phone1Verified: data.Phone1Verified,
		Phone2:         data.Phone2,
		Phone2Verified: data.Phone2Verified,
		Email:          data.Email,
		EmailVerified:  data.EmailVerified,
		PasswordHash:   data.PasswordHash,
		Address:        data.Address,
		Username:       data.Username,
		FirstName:      data.FirstName,
		MiddleName:     data.MiddleName,
		LastName:       data.LastName,
		UpdatedBy:      updatedBy,
	}

	if rr.ExternalId != "" {
		item.ExternalId = rr.ExternalId
		item.ExternalType = rr.ExternalType
	}

	if rr.Phone1 != 0 {
		item.Phone1 = rr.Phone1
		item.Phone1Verified = rr.Phone1Verified
	}

	if rr.Phone2 != 0 {
		item.Phone2 = rr.Phone2
		item.Phone2Verified = rr.Phone2Verified
	}
	if rr.Email != "" {
		item.Email = rr.Email
		item.EmailVerified = rr.EmailVerified
	}
	if rr.Password != "" {
		item.PasswordHash = passHash
	}
	if rr.Address != "" {
		item.Address = rr.Address
	}
	if rr.Username != "" {
		item.Username = rr.Username
	}
	if rr.FirstName != "" {
		item.FirstName = rr.FirstName
	}
	if rr.MiddleName != "" {
		item.MiddleName = rr.MiddleName
	}
	if rr.LastName != "" {
		item.LastName = rr.LastName
	}
	return item
}

// SearchUserRequest запрос на получение списка пользователей
type SearchUsersRequest struct {
	ExternalId     string `json:"external_id"`
	ExternalType   string `json:"external_type"`
	IsBlocked      string `json:"is_blocked"`
	Phone1         int64  `json:"phone1"`
	Phone1Verified string `json:"phone1_verified"`
	Phone2         int64  `json:"phone2"`
	Phone2Verified string `json:"phone2_verified"`
	Email          string `json:"email"`
	EmailVerified  string `json:"email_verified"`
	Address        string `json:"address"`
	Username       string `json:"username"`
	FirstName      string `json:"first_name"`
	MiddleName     string `json:"middle_name"`
	LastName       string `json:"last_name"`
	OrderBy        string `json:"order_by"`
	Limit          int64  `json:"limit"`
	Offset         int64  `json:"offset"`
}

// IsValid - weather request is valid
func (rr *SearchUsersRequest) IsValid() bool {
	if rr.Limit > 0 &&
		(rr.IsBlocked == "true" || rr.IsBlocked == "false" || rr.IsBlocked == "") &&
		(rr.Phone1Verified == "true" || rr.Phone1Verified == "false" || rr.Phone1Verified == "") &&
		(rr.Phone2Verified == "true" || rr.Phone2Verified == "false" || rr.Phone2Verified == "") &&
		(rr.EmailVerified == "true" || rr.EmailVerified == "false" || rr.EmailVerified == "") {
		return true
	}
	return false
}

// ToModel преобразование в модель сервиса для поиска списка пользователей
func (rr *SearchUsersRequest) ToModel() *models.UserSearchIn {
	return &models.UserSearchIn{
		ExternalId:     rr.ExternalId,
		ExternalType:   rr.ExternalType,
		IsBlocked:      rr.IsBlocked,
		Phone1:         rr.Phone1,
		Phone1Verified: rr.Phone1Verified,
		Phone2:         rr.Phone2,
		Phone2Verified: rr.Phone2Verified,
		Email:          rr.Email,
		EmailVerified:  rr.EmailVerified,
		Address:        rr.Address,
		Username:       rr.Username,
		FirstName:      rr.FirstName,
		MiddleName:     rr.MiddleName,
		LastName:       rr.LastName,
		OrderBy:        rr.OrderBy,
		Limit:          rr.Limit,
		Offset:         rr.Offset,
	}
}

// WarehouseRequest запрос на создание склада
type WarehouseRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone1  int    `json:"phone1"`
	Phone2  int    `json:"phone2"`
	Lat     string `json:"lat"`
	Lon     string `json:"lon"`
	Status  string `json:"status"`
}

// ToModel преобразование структуры запроса в модель
func (r *WarehouseRequest) ToModel() *warehouse.WarehouseCreateIn {
	return &warehouse.WarehouseCreateIn{
		Name:    r.Name,
		Address: r.Address,
		Phone1:  r.Phone1,
		Phone2:  r.Phone2,
		Lat:     r.Lat,
		Lon:     r.Lon,
		Status:  r.Status,
	}
}

func (r *WarehouseRequest) ConvertForUpdate(data *warehouse.WarehouseOut, updatedBy int) *warehouse.WarehouseUpdateIn {
	item := &warehouse.WarehouseUpdateIn{
		Id:        data.Id,
		Name:      data.Name,
		Address:   data.Address,
		Phone1:    data.Phone1,
		Phone2:    data.Phone2,
		Lat:       data.Lat,
		Lon:       data.Lon,
		Status:    data.Status,
		UpdatedBy: updatedBy,
	}

	if r.Name != "" {
		item.Name = r.Name
	}

	if r.Address != "" {
		item.Address = r.Address
	}

	// TODO: переделать в стрингу и сделать нормальную проверку
	if r.Phone1 > 0 {
		item.Phone1 = r.Phone1
	}

	if r.Phone2 > 0 {
		item.Phone2 = r.Phone2
	}

	if r.Lat != "" {
		item.Lat = r.Lat
	}

	if r.Lon != "" {
		item.Lon = r.Lon
	}

	if r.Status != "" {
		item.Status = r.Status
	}

	return item
}

// SearchPaymentMethodsRequest запрос на получение списка методов платежей
type SearchPaymentMethodsRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	IsActive    string `json:"is_active"`
	OrderBy     string `json:"order_by"`
	Limit       int64  `json:"limit"`
	Offset      int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка методов платежей
func (r *SearchPaymentMethodsRequest) ToModel() *models.PaymentMethodSearchIn {
	return &models.PaymentMethodSearchIn{
		Name:        r.Name,
		Type:        r.Type,
		Description: r.Description,
		IsActive:    r.IsActive,
		OrderBy:     r.OrderBy,
		Limit:       r.Limit,
		Offset:      r.Offset,
	}
}

// SearchWarehousesRequest запрос на получение склада
type SearchWarehousesRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone1  int    `json:"phone1"`
	Phone2  int    `json:"phone2"`
	Lat     string `json:"lat"`
	Lon     string `json:"lon"`
	Status  string `json:"status"`
	OrderBy string `json:"order_by"`
	Limit   int64  `json:"limit"`
	Offset  int64  `json:"offset"`
}

// ToModel преобразование в модель сервиса для поиска списка категорий
func (r *SearchWarehousesRequest) ToModel() *warehouse.WarehouseSearchIn {
	return &warehouse.WarehouseSearchIn{
		Name:    r.Name,
		Address: r.Address,
		Phone1:  r.Phone1,
		Phone2:  r.Phone2,
		Lat:     r.Lat,
		Lon:     r.Lon,
		Status:  r.Status,
		OrderBy: r.OrderBy,
		Limit:   r.Limit,
		Offset:  r.Offset,
	}
}

// AttributeSearchRequest запрос на поиск атрибутов
type AttributeSearchRequest struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	OrderBy string `json:"order_by"`
	Limit   int64  `json:"limit"`
	Offset  int64  `json:"offset"`
}

func (r *AttributeSearchRequest) ToModel(timeout time.Duration) *models.AttributeSearchIn {
	return &models.AttributeSearchIn{
		Name:    r.Name,
		Value:   r.Value,
		OrderBy: r.OrderBy,
		Limit:   r.Limit,
		Offset:  r.Offset,
		Timeout: timeout,
	}
}

// AttributeRequest запрос на создание атрибута
type AttributeRequest struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (r *AttributeRequest) ToModel(timeout time.Duration) *models.AttributeCreateIn {
	return &models.AttributeCreateIn{
		Name:    r.Name,
		Value:   r.Value,
		Timeout: timeout,
	}
}

// AttributeUpdateRequest запрос на обновление атрибута
type AttributeUpdateRequest struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (r *AttributeUpdateRequest) ToModel(id int64, timeout time.Duration) *models.AttributeUpdateIn {
	return &models.AttributeUpdateIn{
		Id:      id,
		Name:    r.Name,
		Value:   r.Value,
		Timeout: timeout,
	}
}

// AttributeDeleteRequest запрос на удаление атрибута
type AttributeDeleteRequest struct {
	Id int64 `json:"id"`
}

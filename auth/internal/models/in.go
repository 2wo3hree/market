package models

import (
	"time"

	"github.com/market/tools/pkg/dbtools"
	"github.com/market/tools/pkg/helpers"
)

//go:generate easytags $GOFILE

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

// func (rr *UserSearchIn) String() string {
// 	// TODO: write correct output
// 	return rr.Username
// }

// ToFilter - converts UsesSEarchIn to UsersFilter
func (rr *UserSearchIn) ToFilter() *UsersFilter {
	return &UsersFilter{
		Pagination:     *convert(rr.Limit, rr.Offset),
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
	}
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

// func (rr *UserCreateIn) String() string {
// 	// TODO: write correct output
// 	return rr.Username
// }

// ToModel - converts UserCreateIn to User
func (rr *UserCreateIn) ToModel() *User {
	return &User{
		ExternalId:     dbtools.ToSqlNullString(rr.ExternalId),
		ExternalType:   dbtools.ToSqlNullString(rr.ExternalType),
		Phone1:         rr.Phone1,
		Phone1Verified: rr.Phone1Verified,
		Phone2:         dbtools.ToSqlNullInt64(rr.Phone2),
		Phone2Verified: rr.Phone2Verified,
		Email:          rr.Email,
		EmailVerified:  rr.EmailVerified,
		Address:        rr.Address,
		Username:       rr.Username,
		FirstName:      rr.FirstName,
		MiddleName:     rr.MiddleName,
		LastName:       rr.LastName,
		CreatedBy:      rr.CreatedBy,
	}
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

// func (rr *UserUpdateIn) String() string {
// 	// TODO: write correct output
// 	return rr.Username
// }

// ToModel - converts UserUpdateIn to User
func (rr *UserUpdateIn) ToModel() *User {
	return &User{
		Id:             rr.Id,
		ExternalId:     dbtools.ToSqlNullString(rr.ExternalId),
		ExternalType:   dbtools.ToSqlNullString(rr.ExternalType),
		Phone1:         rr.Phone1,
		Phone1Verified: rr.Phone1Verified,
		Phone2:         dbtools.ToSqlNullInt64(rr.Phone2),
		Phone2Verified: rr.Phone2Verified,
		Email:          rr.Email,
		EmailVerified:  rr.EmailVerified,
		PasswordHash:   rr.PasswordHash,
		Address:        rr.Address,
		Username:       rr.Username,
		FirstName:      rr.FirstName,
		MiddleName:     rr.MiddleName,
		LastName:       rr.LastName,
		UpdatedBy:      dbtools.ToSqlNullInt64(rr.UpdatedBy),
	}
}

// UserDeleteIn - request to delete a user
type UserDeleteIn struct {
	Id        int64         `json:"id"`
	DeletedBy int64         `json:"delete_by"`
	Timeout   time.Duration `json:"timeout"`
}

// PingIn - request to check server health
type PingIn struct {
	Data struct{} `json:"data"`
}

// convert - converts limit and offset vars to helpers.Pagination
func convert(limit, offset int64) *helpers.Pagination {
	return &helpers.Pagination{
		Limit:  limit,
		Offset: offset,
	}
}

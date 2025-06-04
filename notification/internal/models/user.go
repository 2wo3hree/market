package models

import "github.com/golang-jwt/jwt/v5"

//go:generate easytags $GOFILE

type User struct {
	ID            int    `json:"id" example:"2"`
	Name          string `json:"name" example:"Bob"`
	Phone         string `json:"phone" example:"9274554545"`
	Email         string `json:"email" example:"user2@example.com"`
	Password      string `json:"password" example:"password2"`
	Role          int    `json:"role" example:"1"`
	Verified      bool   `json:"verified" example:"false"`
	EmailVerified bool   `json:"email_verified" example:"false"`
	PhoneVerified bool   `json:"phone_verified" example:"false"`
}

type ProfileResponse struct {
	Success     bool        `json:"success" example:"true"`
	ErrorCode   int         `json:"error_code,omitempty" example:"0"`
	DataProfile DataProfile `json:"data_profile"`
}

type DataProfile struct {
	Message string `json:"message,omitempty"`
	User    User   `json:"user,omitempty"`
}

// UserClaims include custom claims on jwt.
type UserClaims struct {
	ID     string `json:"uid" example:"2"`
	Role   string `json:"role" example:"1"`
	Groups string `json:"groups"`
	Layers string `json:"layers"`
	jwt.RegisteredClaims
}

type UserFromClaims struct {
	ID     int   `json:"id" example:"2"`
	Role   int   `json:"role" example:"1"`
	Groups []int `json:"groups"`
	Layers []int `json:"layers"`
}

type UsersListIn struct {
	Offset int64 `json:"offset" example:"5"`
	Limit  int64 `json:"limit" example:"5"`
}

type UsersListOut struct {
	Success   bool   `json:"success" example:"true"`
	ErrorCode int    `json:"error_code,omitempty" example:"0"`
	Users     []User `json:"users"`
}

type UserCreateIn struct {
	Name     string `json:"name" example:"Bob"`
	Phone    string `json:"phone" example:"89274554545"`
	Email    string `json:"email" example:"user2@example.com"`
	Password string `json:"password" example:"password2"`
	Role     int    `json:"role" example:"1"`
}

type GetByEmailIn struct {
	Email string `json:"email" example:"user2@example.com"`
}

type GetByIDIn struct {
	UserID int `json:"user_id" example:"2"`
}

type UserCreateOut struct {
	UserID    int `json:"user_id" example:"2"`
	ErrorCode int `json:"error_code" example:"0"`
}

type UserVerifyEmailIn struct {
	UserID int `json:"user_id" example:"2"`
}

type UserUpdateOut struct {
	Success   bool `json:"success" example:"true"`
	ErrorCode int  `json:"error_code" example:"0"`
}

type UserOut struct {
	User      *User `json:"user"`
	ErrorCode int   `json:"error_code" example:"0"`
}

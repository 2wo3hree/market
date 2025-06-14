package services

import (
	"time"

	"auth/internal/models"
)

const DefaultServiceTimeout = 3 * time.Second
const DiffTimeout = 500 * time.Microsecond

// UserServices - interface to work with user storage
type UserServices interface {
	Search(in *models.UserSearchIn, out *models.UserSearchOut) error
	Item(in *models.UserItemIn, out *models.UserOut) error
	Create(in *models.UserCreateIn, out *models.UserOut) error
	Update(in *models.UserUpdateIn, out *models.UserOut) error
	Delete(in *models.UserDeleteIn, out *models.UserDeleteOut) error
}

// HealthServices - interface to check server health
type HealthServices interface {
	Ping(in *models.PingIn, out *models.PingOut) error
}

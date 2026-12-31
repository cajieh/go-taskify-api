package models

import (
	"time"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID      `json:"id" gorm:"primaryKey" swaggertype:"string" format:"uuid"`
	Username  string         `json:"username"`
	Email     string         `json:"email"`
	Password  string         `json:"-"`
	CreatedAt time.Time      `json:"CreatedAt"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `json:"-"`
}

type Permission struct {
	Resource string   `json:"resource"`
	Actions  []string `json:"actions"`
}

type Principal struct {
	UserID      uuid.UUID    `json:"user_id" swaggertype:"string" format:"uuid"`
	Roles       []string     `json:"roles"`
	IsAdmin     bool         `json:"is_admin"`
	Permissions []Permission `json:"permissions"`
}

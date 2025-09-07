package models

import (
	"github.com/gofrs/uuid"
	"time"
)

type User struct {
	UserID       uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserName     string    `json:"user_name" gorm:"type:varchar(255)"`
	PasswordHash string    `json:"password_hash" gorm:"type:varchar(255)"`
	Email        string    `json:"email" gorm:"type:varchar(255)"`
	FirstName    string    `json:"first_name" gorm:"type:varchar(255)"`
	LastName     string    `json:"last_name" gorm:"type:varchar(255)"`
	Phone        string    `json:"phone" gorm:"type:varchar(20)"`
	CreatedAt    time.Time `json:"created_at" gorm:"type:timestamptz;default:current_timestamp"`
}

func (User) TableName() string {
	return "users"
}
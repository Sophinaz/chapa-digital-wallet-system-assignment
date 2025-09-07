package models

import (
	"time"
	"github.com/gofrs/uuid"
)


type Wallet struct {
	WalletID   uuid.UUID  `json:"wallet_id" gorm:"type:uuid;primaryKey;column:wallet_id"`
	UserID     uuid.UUID  `json:"user_id" gorm:"type:uuid;not null"`
	Balance    float64    `json:"balance" gorm:"type:numeric(10,2);default:0.00"`
	CreatedAt  time.Time  `json:"created_at" gorm:"type:timestamptz;default:current_timestamp"`
	UpdatedAt  time.Time  `json:"updated_at" gorm:"type:timestamptz;default:current_timestamp"`
}

func (Wallet) TableName() string {
	return "wallets"
}

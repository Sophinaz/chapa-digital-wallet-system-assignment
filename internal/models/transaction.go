package models

import (
	"time"
	"github.com/gofrs/uuid"
)

type TransactionType string

const (
	TransactionTypeDeposit    TransactionType = "DEPOSIT"
	TransactionTypeTransfer   TransactionType = "TRANSFER"
	TransactionTypeWithdrawal TransactionType = "WITHDRAWAL"
)

type Transaction struct {
	TransactionID       uuid.UUID           `json:"transaction_id" gorm:"type:uuid;primaryKey;column:transaction_id"`
	SourceWalletID      uuid.UUID          `json:"source_wallet_id" gorm:"type:uuid"`
	DestinationWalletID uuid.UUID          `json:"destination_wallet_id" gorm:"type:uuid"`
	Amount              float64             `json:"amount" gorm:"type:numeric(10,2);not null"`
	TransactionType     TransactionType     `json:"transaction_type" gorm:"type:varchar(50);not null"`
	Description         string              `json:"description" gorm:"type:text"`
	CreatedAt           time.Time           `json:"created_at" gorm:"type:timestamptz;default:current_timestamp"`
}

func (Transaction) TableName() string {
	return "transactions"
}

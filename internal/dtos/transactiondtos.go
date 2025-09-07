package dtos

import "github.com/gofrs/uuid"

type CreateTransactionDTO struct {
	Amount float64 `json:"amount" binding:"required"`
	Description string `json:"description" binding:"required"`
	SourceWalletID uuid.UUID `json:"source_wallet_id" binding:"required"`
	DestinationWalletID uuid.UUID `json:"destination_wallet_id" binding:"required"`
}


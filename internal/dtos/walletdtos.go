package dtos

type CreateWalletDTO struct {
	Amount float64 `json:"amount" binding:"required"`
}

type DepositWalletDTO struct {
	Amount float64 `json:"amount" binding:"required;gt=0"`
}

type WithdrawWalletDTO struct {
	Amount float64 `json:"amount" binding:"required"`
}


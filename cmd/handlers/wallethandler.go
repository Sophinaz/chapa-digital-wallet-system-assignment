package handlers

import (
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/dtos"
	errs "github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/errors"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
)

type WalletHandler struct {
	walletService *services.WalletService
}

func NewWalletHandler(walletService *services.WalletService) *WalletHandler {
	return &WalletHandler{
		walletService: walletService,
	}
}

func (h *WalletHandler) CreateWallet(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.Error(errs.Unauthorized("User not authenticated", nil))
		return
	}

	var dto dtos.CreateWalletDTO
	err := c.ShouldBindJSON(&dto)
	if err != nil {
		c.Error(errs.BadRequest("Invalid input data", err))
		return
	}

	userUUID, _ := uuid.FromString(userID.(string))


	wallet, err := h.walletService.CreateWalletService(userUUID, &dto)
	if err != nil {
		c.Error(errs.InternalError("Failed to create wallet", err))
		return
	}

	c.JSON(201, gin.H{
		"wallet":  wallet,
		"message": "Wallet created successfully",
	})
}

func (h *WalletHandler) GetWallet(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.Error(errs.Unauthorized("User not authenticated", nil))
		return
	}
	userUUID, _ := uuid.FromString(userID.(string))


	wallet, err := h.walletService.GetWalletService(userUUID)
	if err != nil {
		c.Error(errs.InternalError("Failed to get wallet", err))
		return
	}
	c.JSON(200, gin.H{
		"wallet": wallet,
	})
}

func (h *WalletHandler) Deposit(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.Error(errs.Unauthorized("User not authenticated", nil))
		return
	}

	var dto dtos.DepositWalletDTO
	err := c.ShouldBindJSON(&dto)
	if err != nil {
		c.Error(errs.BadRequest("Invalid input data", err))
		return
	}

	userUUID, _ := uuid.FromString(userID.(string))

	wallet, err := h.walletService.DepositService(userUUID, &dto)
	if err != nil {
		c.Error(errs.InternalError("Failed to deposit", err))
		return
	}
	c.JSON(200, gin.H{
		"wallet":  wallet,
		"message": "Wallet deposited successfully",
	})
}

func (h *WalletHandler) Withdraw(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.Error(errs.Unauthorized("User not authenticated", nil))
		return
	}

	var dto dtos.WithdrawWalletDTO
	err := c.ShouldBindJSON(&dto)
	if err != nil {
		c.Error(errs.BadRequest("Invalid input data", err))
		return
	}

	userUUID, _ := uuid.FromString(userID.(string))

	wallet, err := h.walletService.WithdrawService(userUUID, &dto)
	if err != nil {
		c.Error(errs.InternalError("Failed to withdraw", err))
		return
	}
	c.JSON(200, gin.H{
		"wallet":  wallet,
		"message": "Withdrawal successful",
	})
}

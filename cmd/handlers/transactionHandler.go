package handlers

import (
	"strconv"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/dtos"
	errs "github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/errors"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
)

type TransactionHandler struct {
	transactionService *services.TransactionService
}

func NewTransactionHandler(transactionService *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
	}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
    var dto dtos.CreateTransactionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.Error(errs.BadRequest("Invalid input data", err))
		return
	}
	
	transaction, err := h.transactionService.CreateTransferService(&dto)
	if err != nil {
		c.Error(errs.InternalError("Failed to create transaction", err))
		return
	}
	c.JSON(200, gin.H{
		"transaction": transaction,
		"message": "Transaction made successfully",
	})
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	transaction_id, err := uuid.FromString(c.Param("transaction_id"))
	if err != nil {
		c.Error(errs.BadRequest("Invalid transaction ID", err))
		return
	}

	transaction, err := h.transactionService.GetTransactionService(transaction_id)
	if err != nil {
		c.Error(errs.InternalError("Failed to get transaction", err))
		return
	}

	c.JSON(200, gin.H{
		"transaction": transaction,
		"message": "Transaction retrieved successfully",
	})
}

func (h *TransactionHandler) GetTransactionsByWallet(c *gin.Context) {
	wallet_id, err := uuid.FromString(c.Param("wallet_id"))
	if err != nil {
		c.Error(errs.BadRequest("Invalid wallet ID", err))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	transactions, err := h.transactionService.GetTransactionsByWalletService(wallet_id, page, limit)

	if err != nil {
		c.Error(errs.InternalError("Failed to get transactions by wallet", err))
		return
	}

	c.JSON(200, gin.H{
		"transactions": transactions,
		"message": "Transactions retrieved successfully",
	})
}

func (h *TransactionHandler) GetTransactionsByUser(c *gin.Context) {
	user_id, err := uuid.FromString(c.Param("user_id"))
	if err != nil {
		c.Error(errs.BadRequest("Invalid user ID", err))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	transactions, err := h.transactionService.GetTransactionsByUserService(user_id, page, limit)
	if err != nil {
		c.Error(errs.InternalError("Failed to get transactions by user", err))
		return
	}
	c.JSON(200, gin.H{
		"transactions": transactions,
		"message": "Transactions retrieved successfully",
	})
}


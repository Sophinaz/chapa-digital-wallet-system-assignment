package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/cmd/handlers"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/middlewares"
)

func NewTransactionRoute(router *gin.RouterGroup, transactionHandler *handlers.TransactionHandler, authMiddleware *middlewares.AuthMiddleware) {
	transaction := router.Group("/transactions")

	transaction.Use(authMiddleware.AuthMiddleware())

	transaction.POST("", transactionHandler.CreateTransaction)
	transaction.GET("/:transaction_id", transactionHandler.GetTransaction)
	transaction.GET("/wallet/:wallet_id", transactionHandler.GetTransactionsByWallet)
	transaction.GET("/user/:user_id", transactionHandler.GetTransactionsByUser)
}
package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/cmd/handlers"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/middlewares"
)

func NewWalletRoute(router *gin.RouterGroup, walletHandler *handlers.WalletHandler, authMiddleware *middlewares.AuthMiddleware) {
	wallet := router.Group("/wallets")
	
	wallet.Use(authMiddleware.AuthMiddleware())

	wallet.POST("", walletHandler.CreateWallet)
	wallet.GET("/:wallet_id", walletHandler.GetWallet)
	wallet.POST("/:wallet_id/deposit", walletHandler.Deposit)
	wallet.POST("/:wallet_id/withdraw", walletHandler.Withdraw)
}
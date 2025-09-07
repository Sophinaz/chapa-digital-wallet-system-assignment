package routers

import (
	"errors"
	"fmt"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/cmd/handlers"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/infrastructure/jwt"
	config "github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/configs"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/middlewares"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/repositories"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewRouter(router *gin.Engine, db *gorm.DB) *gin.Engine {
	new_router := router.Group("/api/v1")

	// Initialize JWT service
	secret := config.ENVS.JWTSecretKey
	jwtService := jwt.NewJWT(secret, "chapa")
	authMiddleware := middlewares.NewAuthMiddleware(jwtService)

	authRepository := repositories.NewAuthRepository(db)
	walletRepository := repositories.NewWalletRepository(db)
	transactionRepository := repositories.NewTransactionRepository(db)
	
	
	// Auth routes
	authService := services.NewAuthService(authRepository)
	authHandler := handlers.NewAuthHandler(authService)
	NewAuthRoute(new_router, authHandler)

	// Wallet routes
	walletService := services.NewWalletService(walletRepository, transactionRepository)
	walletHandler := handlers.NewWalletHandler(walletService)
	NewWalletRoute(new_router, walletHandler, authMiddleware)

	// Transaction routes
	transactionService := services.NewTransactionService(transactionRepository, walletRepository)
	transactionHandler := handlers.NewTransactionHandler(transactionService)
	NewTransactionRoute(new_router, transactionHandler, authMiddleware)

	return router
}

// Run starts the Gin server with the configured host and port.
func Run(router *gin.Engine) error {
	serverHost := config.ENVS.ServerHost
	serverPort := config.ENVS.ServerPort

	if serverHost == "" || serverPort == "" {
		return errors.New("server host or port is not configured")
	}
	fmt.Printf("Starting server at %s:%s\n", serverHost, serverPort)

	address := serverHost + ":" + serverPort
	return router.Run(address)
}

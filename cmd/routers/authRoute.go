package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/cmd/handlers"
)


func NewAuthRoute(router *gin.RouterGroup, authHandler *handlers.AuthHandler) {
	auth := router.Group("/auth")

	auth.POST("/login", authHandler.Login)
	auth.POST("/signup", authHandler.SignUp)
}
package handlers

import (
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/infrastructure/jwt"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/configs"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/dtos"
	errs "github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/errors"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/services"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: service,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var userInformation dtos.UserLoginDTO
	err := c.ShouldBindJSON(&userInformation)

	if err != nil {
		c.Error(errs.BadRequest("Invalid input data", err))
		return
	}
	_, token, err := h.authService.LoginService(&userInformation)
	if err != nil {
		c.Error(errs.Unauthorized("Invalid email or password", err))
		return
	}
	c.JSON(200, gin.H{
		"token":   token,
		"message": "Login successful",
	})
}

func (h *AuthHandler) SignUp(c *gin.Context) {
	var userInformation dtos.UserSignUpDTO
	err := c.ShouldBindJSON(&userInformation)
	if err != nil {
		c.Error(errs.BadRequest("Invalid input data", err))
		return
	}

	user, err := h.authService.SignUpService(&userInformation)
	if err != nil {
		c.Error(errs.InternalError("Failed to register user", err))
		return
	}

	// Generate token for the new user
	jwtService := jwt.NewJWT(configs.ENVS.JWTSecretKey, "chapa")
	token, err := jwtService.GenerateToken(
		user.UserID.String(),
		user.UserName,
		user.Email,
		user.FirstName,
		user.LastName,
		user.Phone,
	)
	if err != nil {
		c.Error(errs.InternalError("Failed to generate token", err))
		return
	}

	c.JSON(201, gin.H{
		"user": gin.H{
				"id":         user.UserID,
				"user_name":  user.UserName,
				"email":      user.Email,
				"first_name": user.FirstName,
				"last_name":  user.LastName,
				"phone":      user.Phone,
			},
		"token":   token,
		"message": "User registered successfully",
	})
}

package middlewares

import (
	"net/http"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/infrastructure/jwt"
	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	jwtService *jwt.JWT
}

func NewAuthMiddleware(jwtService *jwt.JWT) *AuthMiddleware {
	return &AuthMiddleware{jwtService: jwtService}
}

func (a *AuthMiddleware) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			token = c.GetHeader("authorization")
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token is required"})
			c.Abort()
			return
		}

		// Accept 'Bearer ' prefix
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		claims, err := a.jwtService.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		c.Set("claims", claims)
		c.Set("user_id", claims.UserID)
		c.Next()
	}
}


// func (a *AuthMiddleware) ExtractUserID() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		claims, exists := c.Get("claims")
// 		if !exists {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
// 			c.Abort()
// 			return
// 		}

// 		// Extract user_id from claims and set in context
// 		if userClaims, ok := claims.(jwt.CustomClaims); ok {
// 			if userClaims.UserID != "" {
// 				c.Set("user_id", userClaims.UserID)
// 			} else {
// 				c.JSON(http.StatusUnauthorized, gin.H{"error": "user_id not found in token"})
// 				c.Abort()
// 				return
// 			}
// 		} else {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
// 			c.Abort()
// 			return
// 		}

// 		c.Next()
// 	}
// }

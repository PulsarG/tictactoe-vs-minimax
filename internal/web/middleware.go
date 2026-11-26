package web

import (
	"net/http"
	"tictactoe-vs-minimax/internal/domain"

	"github.com/gin-gonic/gin"
)

type UserAuthenticator struct {
	authService domain.AuthService
}

func NewUserAuthenticator(aS domain.AuthService) *UserAuthenticator {
	return &UserAuthenticator{authService: aS}
}

func (ua *UserAuthenticator) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		uUUID, err := ua.authService.SignIn(authHeader)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.Set("user_id", uUUID)
		c.Next()
	}
}

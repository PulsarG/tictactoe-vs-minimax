package web

import (
	"net/http"
	"strings"
	"tictactoe-vs-minimax/internal/domain"

	"github.com/gin-gonic/gin"
)

type UserAuthenticator struct {
	jwtProvider *domain.JwtProvider
	//authService domain.AuthService
}

func NewUserAuthenticator(jwtProvider *domain.JwtProvider) *UserAuthenticator {
	return &UserAuthenticator{jwtProvider: jwtProvider}
}

func (ua *UserAuthenticator) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, prefix)
		valid, err := ua.jwtProvider.ValidateAccessToken(tokenStr)
		if err != nil || !valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or other problem with token"})
			return
		}
		uUUID, err := ua.jwtProvider.GetUUIDFromToken(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.Set("user_id", uUUID)
		c.Next()
	}
}

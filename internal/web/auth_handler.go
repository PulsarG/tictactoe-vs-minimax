package web

import (
	"errors"
	"log"
	"net/http"
	"tictactoe-vs-minimax/internal/domain"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService domain.AuthService
}

func NewAuthHandler(authService domain.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) RegisterRoutes(r *gin.Engine, authMiddleware *UserAuthenticator) {
	auth := r.Group("/auth")
	{
		auth.POST("/signup", h.signUp)
		auth.POST("/login", h.signIn)
		auth.POST("/refresh", h.refreshAccessToken)
		auth.POST("/refresh-token", authMiddleware.Middleware(), h.refreshRefreshToken)
	}
}

func (h *AuthHandler) signUp(c *gin.Context) {
	var req domain.SignUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Login (3 char) and pass (4 char) need!"})
		return
	}
	ok, err := h.authService.SignUp(req)
	if errors.Is(err, domain.ErrUserAlreadyExists) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil || !ok {
		log.Printf("ОШИБКА РЕГИСТРАЦИИ: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error registration"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Register succefull"})
}

func (h *AuthHandler) signIn(c *gin.Context) {
	var req domain.JwtRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Log and pass are reuired"})
		return
	}
	resp, err := h.authService.SignIn(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid login or pass"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) refreshAccessToken(c *gin.Context) {
	var req domain.RefreshJwtRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh token is required"})
		return
	}
	resp, err := h.authService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) refreshRefreshToken(c *gin.Context) {
	var req domain.RefreshJwtRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh token is required"})
		return
	}
	resp, err := h.authService.RefreshRefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

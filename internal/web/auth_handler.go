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

func (h *AuthHandler) RegisterRoutes(r *gin.Engine) {
	auth := r.Group("/auth")
	{
		auth.POST("/signup", h.signUp)
		auth.POST("/login", h.signIn)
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
	authHeader := c.GetHeader("Authorization")
	uUUID, err := h.authService.SignIn(authHeader)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid login or pass"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": uUUID})
}

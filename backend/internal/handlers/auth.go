package handlers

import (
	"net/http"
	"strings"

	"task-manager/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db          *gorm.DB
	authService services.AuthService
}

type AuthRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func NewAuthHandler(db *gorm.DB, authService services.AuthService) *AuthHandler {
	return &AuthHandler{db: db, authService: authService}
}

// @Summary Sign in
// @Description Both tokens expire after 3600 seconds. Use the access token on protected routes.
// @Tags Authentication
// @Produce json
// @Accept json
// @Param body body AuthRequest true "Request body"
// @Success 200 {object} models.TokenPair
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Token(c *gin.Context) {
	var req AuthRequest
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.Username) == "" || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid login request"})
		return
	}
	pair, err := h.authService.LoginUser(h.db.WithContext(c.Request.Context()), strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		handleError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, pair)
}

package handlers

import (
	"net/http"
	"strings"

	"task-manager/backend/internal/models"
	"task-manager/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RegisterHandler struct {
	db              *gorm.DB
	registerService services.RegisterService
}

func NewRegisterHandler(db *gorm.DB, registerService services.RegisterService) *RegisterHandler {
	return &RegisterHandler{db: db, registerService: registerService}
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,max=255"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required"`
}

// @Summary Register a user
// @Description Creates a regular account. Passwords must be nonblank and at most 72 bytes.
// @Tags Authentication
// @Produce json
// @Accept json
// @Param body body RegisterRequest true "Request body"
// @Success 201 {object} RegistrationResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/register [post]
func (h *RegisterHandler) Registration(c *gin.Context) {
	var req RegisterRequest
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid username, email or password"})
		return
	}
	user := models.User{Username: strings.TrimSpace(req.Username), Email: strings.ToLower(req.Email), Password: req.Password}
	if err := h.registerService.RegisterUser(h.db.WithContext(c.Request.Context()), user); err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
}

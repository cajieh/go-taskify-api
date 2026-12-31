package handlers

import (
	"net/http"

	"task-manager/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	db          *gorm.DB
	userService services.UserService
}

func NewUserHandler(db *gorm.DB, userService services.UserService) *UserHandler {
	return &UserHandler{db: db, userService: userService}
}

// @Summary Read a profile
// @Description Defaults to the authenticated profile. Admins may read other profiles.
// @Tags Users
// @Produce json
// @Security Bearer
// @Param user_id path string true "Resource UUID" format(uuid)
// @Success 200 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/profile [get]
// @Router /users/profile/{user_id} [get]
func (h *UserHandler) GetUserProfile(c *gin.Context) {
	id := principal(c).UserID
	if c.Param("user_id") != "" {
		var ok bool
		id, ok = pathID(c, "user_id")
		if !ok {
			return
		}
		if id != principal(c).UserID && !principal(c).IsAdmin {
			handleError(c, services.ErrForbidden)
			return
		}
	}
	user, err := h.userService.GetUserProfile(h.db.WithContext(c.Request.Context()), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// @Summary List active users
// @Description Admins only.
// @Tags Users
// @Produce json
// @Security Bearer
// @Success 200 {array} models.User
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	users, err := h.userService.GetUsers(h.db.WithContext(c.Request.Context()))
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

// @Summary Deactivate a user
// @Description Admins only. Revokes active refresh tokens.
// @Tags Users
// @Produce json
// @Security Bearer
// @Param user_id path string true "Resource UUID" format(uuid)
// @Success 204 "Deleted"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{user_id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, ok := pathID(c, "user_id")
	if !ok {
		return
	}
	if err := h.userService.DeleteUser(h.db.WithContext(c.Request.Context()), id); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

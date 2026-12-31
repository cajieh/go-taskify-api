package handlers

import (
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"

	"task-manager/backend/internal/models"
	"task-manager/backend/internal/services"
	"task-manager/backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

const principalKey = "principal"

func principal(c *gin.Context) models.Principal {
	return c.MustGet(principalKey).(models.Principal)
}

func (h *AuthHandler) Require(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		fields := strings.Fields(c.GetHeader("Authorization"))
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			handleError(c, services.ErrUnauthorized)
			return
		}
		p, err := h.authService.Authenticate(h.db.WithContext(c.Request.Context()), fields[1])
		if err != nil {
			handleError(c, err)
			return
		}
		c.Set(principalKey, p)
		required := resource
		if resource == "profile" && c.Param("user_id") != "" {
			id, ok := pathID(c, "user_id")
			if !ok {
				return
			}
			if id != p.UserID {
				required = "user"
			}
		}
		if (required == "user" || action == "delete") && !p.IsAdmin {
			handleError(c, services.ErrForbidden)
			return
		}
		for _, grant := range p.Permissions {
			if grant.Resource == required && slices.Contains(grant.Actions, action) {
				c.Next()
				return
			}
		}
		handleError(c, services.ErrForbidden)
	}
}

func pathID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := utils.ParseUUID(c.Param(name))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
		return uuid.Nil, false
	}
	return id, true
}

func handleError(c *gin.Context, err error) {
	status, message := http.StatusInternalServerError, "internal server error"
	switch {
	case errors.Is(err, services.ErrUnauthorized):
		status, message = http.StatusUnauthorized, services.ErrUnauthorized.Error()
	case errors.Is(err, services.ErrForbidden):
		status, message = http.StatusForbidden, services.ErrForbidden.Error()
	case errors.Is(err, services.ErrDuplicateUser):
		status, message = http.StatusConflict, services.ErrDuplicateUser.Error()
	case errors.Is(err, gorm.ErrRecordNotFound):
		status, message = http.StatusNotFound, "resource not found"
	}
	if status == 401 || status == 403 || status == 404 {
		actor, _ := c.Get(principalKey)
		p, _ := actor.(models.Principal)
		log.Printf("request denied method=%s route=%s user=%s status=%d", c.Request.Method, c.FullPath(), p.UserID, status)
	} else if status == 500 {
		log.Printf("request failed method=%s route=%s error_type=%T", c.Request.Method, c.FullPath(), err)
	}
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}

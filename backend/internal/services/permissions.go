package services

import (
	"slices"

	"task-manager/backend/internal/models"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

// Load the active user's grants in a stable order for both issuance and verification.
func loadPrincipal(db *gorm.DB, id uuid.UUID) (models.Principal, error) {
	principal := models.Principal{UserID: id}
	var rows []struct{ Role, Resource, Action string }
	err := db.Raw(`SELECT r.name AS role,p.resource,p.action
  FROM users u
  JOIN user_roles ur ON ur.user_id=u.id
  JOIN roles r ON r.id=ur.role_id
  JOIN role_permissions rp ON rp.role_id=r.id
  JOIN permissions p ON p.id=rp.permission_id
  WHERE u.id=? AND u.deleted_at IS NULL
  ORDER BY p.resource,p.action,r.name`, id).Scan(&rows).Error
	if err != nil {
		return principal, err
	}
	for _, row := range rows {
		if !slices.Contains(principal.Roles, row.Role) {
			principal.Roles = append(principal.Roles, row.Role)
		}
		n := len(principal.Permissions)
		if n == 0 || principal.Permissions[n-1].Resource != row.Resource {
			principal.Permissions = append(principal.Permissions, models.Permission{Resource: row.Resource})
		}
		grant := &principal.Permissions[len(principal.Permissions)-1]
		if !slices.Contains(grant.Actions, row.Action) {
			grant.Actions = append(grant.Actions, row.Action)
		}
	}
	principal.IsAdmin = slices.Contains(principal.Roles, "admin")
	if !principal.IsAdmin && !slices.Contains(principal.Roles, "user") {
		return principal, ErrForbidden
	}
	return principal, nil
}

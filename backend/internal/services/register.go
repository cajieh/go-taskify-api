package services

import (
	"errors"

	"task-manager/backend/internal/models"

	"github.com/gofrs/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrDuplicateUser = errors.New("username or email already exists")

type RegisterService interface {
	RegisterUser(db *gorm.DB, user models.User) error
}

type RegisterServiceImpl struct{}

func NewRegisterService() *RegisterServiceImpl { return &RegisterServiceImpl{} }

func (s *RegisterServiceImpl) RegisterUser(db *gorm.DB, user models.User) error {
	id, err := uuid.NewV4()
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), 12)
	if err != nil {
		return err
	}
	user.ID, user.Password = id, string(hash)
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			var state interface{ SQLState() string }
			if errors.As(err, &state) && state.SQLState() == "23505" {
				return ErrDuplicateUser
			}
			return err
		}
		// Missing seed data must roll back the account, not leave a roleless user.
		result := tx.Exec("INSERT INTO user_roles (user_id,role_id) SELECT ?,id FROM roles WHERE name = 'user'", id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("missing default user role")
		}
		return nil
	})
}

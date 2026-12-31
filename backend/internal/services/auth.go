package services

import (
	"errors"
	"reflect"
	"time"

	"task-manager/backend/internal/models"
	"task-manager/backend/internal/utils"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	lifetime = time.Hour
)

var (
	ErrUnauthorized = utils.ErrInvalidToken
	ErrForbidden    = errors.New("access denied")
)

type AuthService interface {
	LoginUser(db *gorm.DB, username, password string) (models.TokenPair, error)
	Refresh(db *gorm.DB, raw string) (models.TokenPair, error)
	Authenticate(db *gorm.DB, raw string) (models.Principal, error)
}

type AuthServiceImpl struct{ key []byte }

func NewAuthService(secret string) (*AuthServiceImpl, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	return &AuthServiceImpl{key: []byte(secret)}, nil
}

func (s *AuthServiceImpl) sign(id uuid.UUID, kind string, now time.Time, principal *models.Principal) (string, uuid.UUID, error) {
	jti, err := uuid.NewV4()
	if err != nil {
		return "", uuid.Nil, err
	}
	c := utils.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: utils.Issuer, Subject: id.String(), ID: jti.String(),
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		},
		Type: kind, Principal: principal,
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.key)
	return raw, jti, err
}

func (s *AuthServiceImpl) Authenticate(db *gorm.DB, raw string) (models.Principal, error) {
	c, err := utils.ParseToken(s.key, raw, "access")
	if err != nil || c.Principal == nil || c.Subject != c.UserID.String() {
		return models.Principal{}, ErrUnauthorized
	}
	current, err := loadPrincipal(db, c.UserID)
	if err != nil {
		return models.Principal{}, err
	}
	// Any grant change requires a refresh before the old access token can be used.
	if !reflect.DeepEqual(*c.Principal, current) {
		return models.Principal{}, ErrForbidden
	}
	return current, nil
}

func (s *AuthServiceImpl) LoginUser(db *gorm.DB, username, password string) (models.TokenPair, error) {
	var user models.User
	err := db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.TokenPair{}, ErrUnauthorized
	}
	if err != nil {
		return models.TokenPair{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return models.TokenPair{}, ErrUnauthorized
	}
	return s.issue(db, user.ID)
}

func (s *AuthServiceImpl) issue(db *gorm.DB, id uuid.UUID) (models.TokenPair, error) {
	p, err := loadPrincipal(db, id)
	if err != nil {
		return models.TokenPair{}, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	access, _, err := s.sign(id, "access", now, &p)
	if err != nil {
		return models.TokenPair{}, err
	}
	refresh, jti, err := s.sign(id, "refresh", now, nil)
	if err != nil {
		return models.TokenPair{}, err
	}
	rowID, err := uuid.NewV4()
	if err != nil {
		return models.TokenPair{}, err
	}
	row := models.Token{ID: rowID, UserID: id, RefreshToken: jti, ExpiresAt: now.Add(lifetime)}
	if err := db.Create(&row).Error; err != nil {
		return models.TokenPair{}, err
	}
	return models.TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(lifetime.Seconds())}, nil
}

func (s *AuthServiceImpl) Refresh(db *gorm.DB, raw string) (models.TokenPair, error) {
	c, err := utils.ParseToken(s.key, raw, "refresh")
	if err != nil {
		return models.TokenPair{}, err
	}
	var pair models.TokenPair
	err = db.Transaction(func(tx *gorm.DB) error {
		// A conditional soft delete serializes concurrent attempts to consume one token.
		result := tx.Where("user_id = ? AND refresh_token = ? AND expires_at > CURRENT_TIMESTAMP", c.Subject, c.ID).Delete(&models.Token{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrUnauthorized
		}
		var issueErr error
		pair, issueErr = s.issue(tx, uuid.FromStringOrNil(c.Subject))
		return issueErr
	})
	if err != nil {
		return models.TokenPair{}, err
	}
	return pair, nil
}

package utils

import (
	"errors"
	"os"
	"strconv"
	"time"

	"task-manager/backend/internal/models"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
)

func GetEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func GetEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func GetEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

var ErrInvalidToken = errors.New("invalid credentials or token")

const Issuer = "task-manager"

func ParseUUID(value string) (uuid.UUID, error) {
	id, err := uuid.FromString(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("invalid UUID")
	}
	return id, nil
}

type Claims struct {
	jwt.RegisteredClaims
	Type string `json:"token_type"`
	*models.Principal
}

func ParseToken(key []byte, raw, kind string) (*Claims, error) {
	c := &Claims{}
	token, err := jwt.ParseWithClaims(raw, c, func(*jwt.Token) (any, error) { return key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(Issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid || c.Type != kind || c.IssuedAt == nil {
		return nil, ErrInvalidToken
	}
	if _, err := ParseUUID(c.ID); err != nil {
		return nil, ErrInvalidToken
	}
	if _, err := ParseUUID(c.Subject); err != nil {
		return nil, ErrInvalidToken
	}
	return c, nil
}

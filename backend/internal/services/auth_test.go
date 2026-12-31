package services

import (
	"strings"
	"task-manager/backend/internal/utils"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/require"
)

func TestTokenValidation(t *testing.T) {
	_, err := NewAuthService("")
	require.Error(t, err)
	s, err := NewAuthService(strings.Repeat("a", 32))
	require.NoError(t, err)
	other, err := NewAuthService(strings.Repeat("b", 32))
	require.NoError(t, err)
	user := uuid.Must(uuid.NewV4())
	for _, kind := range []string{"access", "refresh"} {
		t.Run(kind, func(t *testing.T) {
			raw, id, err := s.sign(user, kind, time.Now(), nil)
			require.NoError(t, err)
			c, err := utils.ParseToken(s.key, raw, kind)
			require.NoError(t, err)
			require.Equal(t, id.String(), c.ID)
			require.Equal(t, user.String(), c.Subject)
			require.Equal(t, time.Hour, c.ExpiresAt.Sub(c.IssuedAt.Time))

			_, err = utils.ParseToken(other.key, raw, kind)
			require.ErrorIs(t, err, ErrUnauthorized)
			expired, _, err := s.sign(user, kind, time.Now().Add(-2*time.Hour), nil)
			require.NoError(t, err)
			_, err = utils.ParseToken(s.key, expired, kind)
			require.ErrorIs(t, err, ErrUnauthorized)
		})
	}
}

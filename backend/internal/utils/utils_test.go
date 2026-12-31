package utils

import (
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestEnvironment(t *testing.T) {
	const key = "TASKIFY_UNIT_TEST_SETTING"
	require.Equal(t, "default", GetEnv(key, "default"))
	for _, invalid := range []string{"", "wrong"} {
		t.Setenv(key, invalid)
		require.Equal(t, 5, GetEnvAsInt(key, 5))
		require.Equal(t, time.Second, GetEnvAsDuration(key, time.Second))
	}
	t.Setenv(key, "9")
	require.Equal(t, "9", GetEnv(key, ""))
	require.Equal(t, 9, GetEnvAsInt(key, 0))
	t.Setenv(key, "3m")
	require.Equal(t, 3*time.Minute, GetEnvAsDuration(key, 0))
}

func TestParseUUID(t *testing.T) {
	id := uuid.Must(uuid.NewV4())
	parsed, err := ParseUUID(id.String())
	require.NoError(t, err)
	require.Equal(t, id, parsed)
	for _, bad := range []string{"", uuid.Nil.String(), "invalid"} {
		_, err = ParseUUID(bad)
		require.Error(t, err)
	}
}

func TestRejectInvalidJWT(t *testing.T) {
	_, err := ParseToken([]byte("test"), "bad", "access")
	require.ErrorIs(t, err, ErrInvalidToken)
}

package repositories

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDatabaseConfig(t *testing.T) {
	t.Setenv("DB_HOST", "test.invalid")
	t.Setenv("DB_MAX_OPEN_CONNS", "15")
	t.Setenv("DB_CONN_MAX_LIFETIME", "45m")
	cfg := NewDatabaseConfig()
	require.Equal(t, "test.invalid", cfg.Host)
	require.Equal(t, 15, cfg.MaxOpenConns)
	require.Equal(t, 45*time.Minute, cfg.ConnMaxLifetime)
	cfg.Port = "invalid"
	_, err := cfg.Connect()
	require.Error(t, err)
}

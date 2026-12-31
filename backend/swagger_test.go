package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestSwaggerMatchesRouter(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=localhost"), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	defer pool.Close()
	router := newRouter(db, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/swagger/doc.json", nil))
	require.Equal(t, 200, w.Code)
	spec, err := os.ReadFile("docs/swagger.json")
	require.NoError(t, err)
	// The Swagger runtime adds empty host and schemes defaults to the generated spec.
	var generated, served map[string]any
	require.NoError(t, json.Unmarshal(spec, &generated))
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &served))
	for _, field := range []string{"host", "schemes"} {
		require.Empty(t, served[field])
		delete(served, field)
	}
	require.Equal(t, generated, served)
	var doc struct {
		BasePath string
		Paths    map[string]map[string]struct{ Security []map[string][]string }
	}
	require.NoError(t, json.Unmarshal(spec, &doc))
	require.Equal(t, "/api/v1", doc.BasePath)
	pathVar := regexp.MustCompile(`:([a-z_]+)`)
	for _, route := range router.Routes() {
		if !strings.HasPrefix(route.Path, doc.BasePath) {
			continue
		}
		path := pathVar.ReplaceAllString(strings.TrimPrefix(route.Path, doc.BasePath), "{$1}")
		verb := strings.ToLower(route.Method)
		entry, ok := doc.Paths[path][verb]
		require.True(t, ok, "%s %s missing from Swagger", verb, path)
		if !strings.HasPrefix(path, "/auth/") {
			require.NotEmpty(t, entry.Security, path)
		}
		delete(doc.Paths[path], verb)
	}
	for path, ops := range doc.Paths {
		require.Empty(t, ops, path)
	}
}

func TestStartupRequiresSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	require.ErrorContains(t, run(), "JWT_SECRET")
}

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"task-manager/backend/internal/models"
	"task-manager/backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Use a separate search path on every pooled connection, including concurrent refreshes.
func testDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_DSN to run PostgreSQL integration tests")
	}
	schema := "taskify_" + strings.ReplaceAll(uuid.Must(uuid.NewV4()).String(), "-", "")
	db, err := gorm.Open(postgres.Open(dsn+" search_path="+schema), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { pool.Close() })
	require.NoError(t, db.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { require.NoError(t, db.Exec("DROP SCHEMA "+schema+" CASCADE").Error) })
	var active string
	require.NoError(t, db.Raw("SELECT current_schema()").Scan(&active).Error)
	require.Equal(t, schema, active)
	return db
}

func migrate(t *testing.T, db *gorm.DB, dir string, first, last int) {
	t.Helper()
	files, err := filepath.Glob("../database-migrations/migrations/*." + dir + ".sql")
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(files), last)
	files = files[first-1 : last]
	if dir == "down" {
		slices.Reverse(files)
	}
	for _, file := range files {
		sql, err := os.ReadFile(file)
		require.NoError(t, err)
		require.NoError(t, db.Exec(string(sql)).Error, file)
	}
}

func TestMigrationUpgradeAndRollback(t *testing.T) {
	db := testDatabase(t)
	migrate(t, db, "up", 1, 2)
	require.NoError(t, db.Exec("INSERT INTO users(id,username,email,password) VALUES(gen_random_uuid(),'existing','existing@example.com','test')").Error)
	migrate(t, db, "up", 3, 6)
	var roles []string
	require.NoError(t, db.Raw("SELECT r.name FROM roles r JOIN user_roles ur ON ur.role_id=r.id JOIN users u ON u.id=ur.user_id ORDER BY u.username").Scan(&roles).Error)
	require.Equal(t, []string{"admin", "user"}, roles)
	migrate(t, db, "down", 3, 6)
	var users int64
	require.NoError(t, db.Model(&models.User{}).Count(&users).Error)
	require.EqualValues(t, 2, users)
	migrate(t, db, "up", 3, 6)
	migrate(t, db, "down", 1, 6)
	var tables int
	require.NoError(t, db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema=current_schema()").Scan(&tables).Error)
	require.Zero(t, tables)
}

func request(router http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal([]byte(body), &v))
	return v
}

func TestAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testDatabase(t)
	migrate(t, db, "up", 1, 6)
	key := strings.Repeat("a", 32)
	auth, err := services.NewAuthService(key)
	require.NoError(t, err)
	router := newRouter(db, auth)
	health := httptest.NewRecorder()
	router.ServeHTTP(health, httptest.NewRequest("GET", "/healthz", nil))
	require.Equal(t, 200, health.Code)
	call := func(method, path, token, body string, status int) string {
		t.Helper()
		w := request(router, method, path, token, body)
		require.Equal(t, status, w.Code, "%s %s", method, path)
		return w.Body.String()
	}
	login := func(name string) models.TokenPair {
		t.Helper()
		return decode[models.TokenPair](t, call("POST", "/auth/login", "", `{"username":"`+name+`","password":"pass1234"}`, 200))
	}
	refresh := func(raw string, status int) string {
		t.Helper()
		return call("POST", "/auth/refresh", "", `{"refresh_token":"`+raw+`"}`, status)
	}

	const registration = `{"username":"alice","email":"alice@example.com","password":"pass1234","roles":["admin"]}`
	call("POST", "/auth/register", "", "{}", 400)
	call("POST", "/auth/register", "", registration, 201)
	call("POST", "/auth/register", "", strings.Replace(registration, "alice@", "other@", 1), 409)
	call("POST", "/auth/register", "", strings.Replace(registration, "alice", "other", 1), 409)
	var alice models.User
	require.NoError(t, db.Where("username = ?", "alice").First(&alice).Error)
	cost, err := bcrypt.Cost([]byte(alice.Password))
	require.NoError(t, err)
	require.Equal(t, 12, cost)
	call("POST", "/auth/login", "", `{"username":"alice","password":"wrong"}`, 401)
	pair := login("alice")
	require.Equal(t, 3600, pair.ExpiresIn)
	var claims struct {
		jwt.RegisteredClaims
		models.Principal
	}
	_, err = jwt.ParseWithClaims(pair.AccessToken, &claims, func(*jwt.Token) (any, error) { return []byte(key), nil })
	require.NoError(t, err)
	require.Equal(t, alice.ID, claims.UserID)
	require.Equal(t, time.Hour, claims.ExpiresAt.Sub(claims.IssuedAt.Time))
	require.Equal(t, []string{"user"}, claims.Roles)
	require.False(t, claims.IsAdmin)
	require.Contains(t, claims.Permissions, models.Permission{Resource: "task", Actions: []string{"read", "write"}})
	var stored models.Token
	require.NoError(t, db.Where("user_id = ?", alice.ID).First(&stored).Error)
	var rc jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(pair.RefreshToken, &rc, func(*jwt.Token) (any, error) { return []byte(key), nil })
	require.NoError(t, err)
	require.Equal(t, stored.RefreshToken.String(), rc.ID)
	require.True(t, stored.ExpiresAt.Equal(rc.ExpiresAt.Time))
	require.Equal(t, time.Hour, rc.ExpiresAt.Sub(rc.IssuedAt.Time))
	call("GET", "/tasks", "", "", 401)
	call("GET", "/tasks", pair.RefreshToken, "", 401)
	refresh(pair.AccessToken, 401)
	rotated := decode[models.TokenPair](t, refresh(pair.RefreshToken, 200))
	require.NotEqual(t, pair.AccessToken, rotated.AccessToken)
	require.NotEqual(t, pair.RefreshToken, rotated.RefreshToken)
	refresh(pair.RefreshToken, 401)
	a := rotated.AccessToken
	profile := call("GET", "/users/profile", a, "", 200)
	require.NotContains(t, profile, "password")
	require.Contains(t, profile, alice.ID.String())
	call("GET", "/users/profile/"+alice.ID.String(), a, "", 200)
	call("GET", "/users/profile/not-a-uuid%27", a, "", 400)
	call("GET", "/users", a, "", 403)

	// Use a known password only inside the disposable test schema.
	hash, err := bcrypt.GenerateFromPassword([]byte("pass1234"), bcrypt.MinCost)
	require.NoError(t, err)
	require.NoError(t, db.Exec("UPDATE users SET password=? WHERE username='admin'", string(hash)).Error)
	admin := login("admin").AccessToken
	require.NotContains(t, call("GET", "/users", admin, "", 200), "password")
	call("GET", "/users/profile/"+alice.ID.String(), admin, "", 200)
	call("POST", "/auth/register", "", strings.ReplaceAll(registration, "alice", "bob"), 201)
	b := login("bob").AccessToken
	call("GET", "/users/profile/"+alice.ID.String(), b, "", 403)
	call("DELETE", "/users/"+alice.ID.String(), b, "", 403)
	for _, invalid := range []string{`{"title":" "}`, `{"title":"x","due_date":"bad"}`, `{"title":"x","priority":"urgent"}`} {
		call("POST", "/tasks", a, invalid, 400)
	}
	task := decode[models.Task](t, call("POST", "/tasks", a, `{"title":"One","description":"test","due_date":"2030-01-02T00:00:00Z","priority":"High"}`, 201))
	require.Equal(t, alice.ID, task.UserID)
	require.NotNil(t, task.DueDate)
	path := "/tasks/" + task.ID.String()
	byUser := "/users/" + alice.ID.String() + "/tasks"
	require.Len(t, decode[[]models.Task](t, call("GET", byUser, a, "", 200)), 1)
	require.JSONEq(t, "[]", call("GET", "/tasks", b, "", 200))
	call("GET", byUser, b, "", 403)
	call("GET", path, b, "", 404)
	call("PUT", path, b, `{"title":"blocked"}`, 404)
	call("DELETE", path, a, "", 403)
	require.True(t, decode[models.Task](t, call("PUT", path, a, `{"completed":true}`, 200)).Completed)
	call("PUT", path, a, `{"user_id":"bd006d41-aded-4040-9934-2ba4e909ef9a","title":"moved"}`, 404)
	updated := decode[models.Task](t, call("PUT", path, a, `{"title":"Two","completed":false,"description":""}`, 200))
	require.Equal(t, "Two", updated.Title)
	require.False(t, updated.Completed)
	require.Empty(t, updated.Description)
	require.Equal(t, "High", updated.Priority)
	require.Equal(t, task.ID, updated.ID)
	require.True(t, updated.UpdatedAt.After(task.UpdatedAt))
	require.Equal(t, "Two", decode[models.Task](t, call("GET", path, a, "", 200)).Title)
	call("PUT", path, admin, `{"priority":"Low"}`, 200)
	delegated := `{"title":"Assigned","user_id":"` + alice.ID.String() + `"}`
	call("POST", "/tasks", b, delegated, 403)
	call("POST", "/tasks", admin, delegated, 201)
	call("POST", "/tasks", admin, `{"title":"Admin only"}`, 201)
	require.Len(t, decode[[]models.Task](t, call("GET", "/tasks", admin, "", 200)), 3)
	require.Len(t, decode[[]models.Task](t, call("GET", "/tasks", a, "", 200)), 2)
	for _, endpoint := range []string{"/tasks", byUser} {
		for _, field := range []string{"title", "priority", "created_at", "updated_at", "due_date", "completed"} {
			prefix := endpoint + "?page_size=1&order=asc&sort=" + field
			first := request(router, "GET", prefix, a, "")
			require.Equal(t, 200, first.Code)
			require.Equal(t, "2", first.Header().Get("X-Total-Count"))
			page1 := decode[[]models.Task](t, first.Body.String())
			page2 := decode[[]models.Task](t, call("GET", prefix+"&page=2", a, "", 200))
			require.Len(t, page1, 1)
			require.Len(t, page2, 1)
			require.NotEqual(t, page1[0].ID, page2[0].ID)
			if field == "title" {
				require.Equal(t, "Assigned", page1[0].Title)
			}
			if field == "due_date" {
				require.NotNil(t, page1[0].DueDate)
			}
		}
		require.JSONEq(t, "[]", call("GET", endpoint+"?page=900", a, "", 200))
		call("GET", endpoint+"?sort=no", a, "", 400)
		call("GET", endpoint+"?page_size=101", a, "", 400)
	}
	call("DELETE", path, admin, "", 204)
	call("GET", path, a, "", 404)

	statuses := make(chan int, 2)
	for range 2 {
		go func() {
			statuses <- request(router, "POST", "/auth/refresh", "", `{"refresh_token":"`+rotated.RefreshToken+`"}`).Code
		}()
	}
	require.ElementsMatch(t, []int{200, 401}, []int{<-statuses, <-statuses})
	expired := login("alice")
	require.NoError(t, db.Exec("UPDATE tokens SET expires_at=now() WHERE user_id=?", alice.ID).Error)
	refresh(expired.RefreshToken, 401)
	fresh := login("alice")
	require.NoError(t, db.Exec(`DELETE FROM role_permissions WHERE role_id=(SELECT id FROM roles WHERE name='user')
  AND permission_id=(SELECT id FROM permissions WHERE resource='task' AND action='write')`).Error)
	call("POST", "/tasks", a, `{"title":"Denied"}`, 403)
	limited := decode[models.TokenPair](t, refresh(fresh.RefreshToken, 200))
	call("GET", "/tasks", limited.AccessToken, "", 200)
	call("POST", "/tasks", limited.AccessToken, `{"title":"Denied"}`, 403)
	call("DELETE", "/users/"+alice.ID.String(), admin, "", 204)
	call("GET", "/users/profile", limited.AccessToken, "", 403)
	refresh(limited.RefreshToken, 401)

	require.NoError(t, db.Exec(`DELETE FROM role_permissions WHERE role_id=(SELECT id FROM roles WHERE name='admin')
 AND permission_id=(SELECT id FROM permissions WHERE resource='user' AND action='read')`).Error)
	restricted := login("admin").AccessToken
	call("GET", "/users/profile", restricted, "", 200)
	call("GET", "/users/profile/"+alice.ID.String(), restricted, "", 403)

	require.NoError(t, db.Exec("DELETE FROM roles WHERE name='user'").Error)
	call("POST", "/auth/register", "", strings.ReplaceAll(registration, "alice", "rollback"), 500)
	var count int64
	require.NoError(t, db.Model(&models.User{}).Where("username = ?", "rollback").Count(&count).Error)
	require.Zero(t, count)
}

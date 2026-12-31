package handlers

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"task-manager/backend/internal/models"
	"task-manager/backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type stub struct {
	actor models.Principal
	err   error
	query models.TaskQuery
}

func (s *stub) RegisterUser(_ *gorm.DB, user models.User) error { return s.err }
func (s *stub) LoginUser(_ *gorm.DB, username, password string) (models.TokenPair, error) {
	return models.TokenPair{ExpiresIn: 3600}, s.err
}
func (s *stub) Refresh(_ *gorm.DB, raw string) (models.TokenPair, error) {
	return models.TokenPair{ExpiresIn: 3600}, s.err
}
func (s *stub) Authenticate(_ *gorm.DB, raw string) (models.Principal, error) { return s.actor, s.err }
func (s *stub) GetUserProfile(_ *gorm.DB, id uuid.UUID) (models.User, error) {
	return models.User{ID: id, Password: "private"}, s.err
}
func (s *stub) GetUsers(*gorm.DB) ([]models.User, error) { return []models.User{}, s.err }
func (s *stub) DeleteUser(*gorm.DB, uuid.UUID) error     { return s.err }
func (s *stub) CreateTask(_ *gorm.DB, p models.Principal, in models.TaskInput) (models.Task, error) {
	return models.Task{Title: *in.Title, UserID: p.UserID}, s.err
}
func (s *stub) UpdateTask(_ *gorm.DB, p models.Principal, id uuid.UUID, in models.TaskInput) (models.Task, error) {
	return models.Task{ID: id}, s.err
}
func (s *stub) GetTaskByID(_ *gorm.DB, p models.Principal, id uuid.UUID) (models.Task, error) {
	return models.Task{ID: id}, s.err
}
func (s *stub) GetTasks(_ *gorm.DB, p models.Principal, id *uuid.UUID, q models.TaskQuery) ([]models.Task, int64, error) {
	s.query = q
	return []models.Task{}, 25, s.err
}
func (s *stub) DeleteTask(*gorm.DB, models.Principal, uuid.UUID) error { return s.err }

func TestHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(postgres.Open("host=localhost"), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	defer pool.Close()
	id := uuid.Must(uuid.NewV4())
	s := &stub{actor: models.Principal{UserID: id}}
	auth := NewAuthHandler(db, s)
	users := NewUserHandler(db, s)
	tasks := NewTaskHandler(db, s)
	call := func(handler gin.HandlerFunc, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/?page=2&page_size=5&sort=title", strings.NewReader(body))
		c.Request.Header.Set("Authorization", "Bearer test")
		c.Set(principalKey, s.actor)
		c.Params = gin.Params{{Key: "id", Value: id.String()}, {Key: "user_id", Value: id.String()}}
		handler(c)
		c.Writer.WriteHeaderNow()
		require.Equal(t, status, w.Code)
		return w
	}
	call(NewRegisterHandler(db, s).Registration, `{"username":"user","email":"test@example.org","password":"pass"}`, 201)
	call(NewRegisterHandler(db, s).Registration, `{}`, 400)
	call(auth.Token, `{"username":"user","password":"pass"}`, 200)
	call(auth.Token, `{}`, 400)
	call(NewRefreshHandler(db, s).Refresh, `{"refresh_token":"test"}`, 200)
	call(NewRefreshHandler(db, s).Refresh, `{}`, 400)
	call(auth.Require("task", "write"), "", 403)
	s.actor.Permissions = []models.Permission{{Resource: "task", Actions: []string{"write", "delete"}}}
	call(auth.Require("task", "delete"), "", 403)
	call(auth.Require("task", "write"), "", 200)
	require.NotContains(t, call(users.GetUserProfile, "", 200).Body.String(), "private")
	call(users.GetUsers, "", 200)
	call(users.DeleteUser, "", 204)
	call(tasks.CreateTask, `{"title":"  "}`, 400)
	require.Contains(t, call(tasks.CreateTask, `{"title":"  demo "}`, 201).Body.String(), `"title":"demo"`)
	call(tasks.UpdateTask, `{"due_date":null}`, 200)
	call(tasks.UpdateTask, `{}`, 400)
	call(tasks.GetTaskByID, "", 200)
	call(tasks.DeleteTask, "", 204)
	w := call(tasks.GetTasks, "", 200)
	require.Equal(t, "25", w.Header().Get("X-Total-Count"))
	require.Equal(t, models.TaskQuery{Page: 2, PageSize: 5, Sort: "title", Order: "desc"}, s.query)
	for code, failure := range map[int]error{401: services.ErrUnauthorized, 403: services.ErrForbidden, 404: gorm.ErrRecordNotFound, 409: services.ErrDuplicateUser, 500: errors.New("private")} {
		s.err = failure
		require.NotContains(t, call(tasks.GetTaskByID, "", code).Body.String(), "private")
	}
}

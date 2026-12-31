package services

import (
	"strings"
	"testing"

	"task-manager/backend/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func mockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	conn, m, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { defer conn.Close(); require.NoError(t, m.ExpectationsWereMet()) })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: conn}), &gorm.Config{SkipDefaultTransaction: true, Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	return db, m
}

func TestRegistrationRollback(t *testing.T) {
	db, m := mockDB(t)
	m.ExpectBegin()
	m.ExpectExec("INSERT INTO .users.").WillReturnResult(sqlmock.NewResult(0, 1))
	m.ExpectExec("INSERT INTO user_roles").WillReturnResult(sqlmock.NewResult(0, 0))
	m.ExpectRollback()
	err := NewRegisterService().RegisterUser(db, models.User{Username: "test", Password: "password"})
	require.ErrorContains(t, err, "missing default user role")
}

func TestLoginAndAuthorize(t *testing.T) {
	db, m := mockDB(t)
	s, err := NewAuthService(strings.Repeat("k", 32))
	require.NoError(t, err)
	id := uuid.Must(uuid.NewV4())
	hash, err := bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.MinCost)
	require.NoError(t, err)
	m.ExpectQuery("SELECT .* FROM .users.").WillReturnRows(sqlmock.NewRows([]string{"id", "password"}).AddRow(id.String(), string(hash)))
	grants := func() {
		m.ExpectQuery("SELECT r.name").WithArgs(id.String()).WillReturnRows(sqlmock.NewRows([]string{"role", "resource", "action"}).AddRow("user", "task", "read"))
	}
	grants()
	m.ExpectExec("INSERT INTO .tokens.").WillReturnResult(sqlmock.NewResult(0, 1))
	pair, err := s.LoginUser(db, "member", "pass")
	require.NoError(t, err)
	require.Equal(t, 3600, pair.ExpiresIn)
	grants()
	p, err := s.Authenticate(db, pair.AccessToken)
	require.NoError(t, err)
	require.Equal(t, id, p.UserID)
	_, err = s.Authenticate(db, pair.RefreshToken)
	require.ErrorIs(t, err, ErrUnauthorized)
	m.ExpectBegin()
	m.ExpectExec("UPDATE .tokens.").WillReturnResult(sqlmock.NewResult(0, 0))
	m.ExpectRollback()
	_, err = s.Refresh(db, pair.RefreshToken)
	require.ErrorIs(t, err, ErrUnauthorized)
}

func TestUsers(t *testing.T) {
	db, m := mockDB(t)
	s := NewUserService()
	id := uuid.Must(uuid.NewV4())
	m.ExpectQuery("SELECT .* FROM .users. WHERE id = \\$1").WithArgs(id.String(), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(id.String()))
	profile, err := s.GetUserProfile(db, id)
	require.NoError(t, err)
	require.Equal(t, id, profile.ID)
	m.ExpectQuery("SELECT .* FROM .users.").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	users, err := s.GetUsers(db)
	require.NoError(t, err)
	require.Empty(t, users)
	m.ExpectBegin()
	m.ExpectExec("UPDATE .users.").WillReturnResult(sqlmock.NewResult(0, 1))
	m.ExpectExec("UPDATE .tokens.").WillReturnResult(sqlmock.NewResult(0, 1))
	m.ExpectCommit()
	require.NoError(t, s.DeleteUser(db, id))
}

func TestTaskService(t *testing.T) {
	db, m := mockDB(t)
	s := NewTaskService()
	p := models.Principal{UserID: uuid.Must(uuid.NewV4())}
	title := "Task"
	in := models.TaskInput{Title: &title}
	m.ExpectExec("INSERT INTO .tasks.").WillReturnResult(sqlmock.NewResult(0, 1))
	task, err := s.CreateTask(db, p, in)
	require.NoError(t, err)
	require.Equal(t, p.UserID, task.UserID)
	require.Equal(t, "Low", task.Priority)
	m.ExpectQuery("SELECT .* FROM .tasks. WHERE user_id = .* AND id =").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	_, err = s.GetTaskByID(db, p, task.ID)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	m.ExpectQuery("UPDATE .tasks. SET .*WHERE user_id = .* AND id =").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	_, err = s.UpdateTask(db, p, task.ID, in)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	m.ExpectQuery("SELECT count.* FROM .tasks. WHERE user_id").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))
	m.ExpectQuery("ORDER BY lower\\(title\\) ASC NULLS LAST, id ASC LIMIT .* OFFSET").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(task.ID.String()))
	tasks, total, err := s.GetTasks(db, p, nil, models.TaskQuery{Page: 2, PageSize: 3, Sort: "title", Order: "asc"})
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	require.EqualValues(t, 4, total)
	require.ErrorIs(t, s.DeleteTask(db, p, task.ID), ErrForbidden)
	m.ExpectExec("DELETE FROM .tasks.").WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, s.DeleteTask(db, models.Principal{IsAdmin: true}, task.ID))
}

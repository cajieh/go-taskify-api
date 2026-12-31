package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"task-manager/backend/internal/models"
	"task-manager/backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type TaskHandler struct {
	db          *gorm.DB
	taskService services.TaskService
}

func NewTaskHandler(db *gorm.DB, taskService services.TaskService) *TaskHandler {
	return &TaskHandler{db: db, taskService: taskService}
}

func bindTask(c *gin.Context, create bool) (models.TaskInput, bool) {
	var in models.TaskInput
	err := c.ShouldBindJSON(&in)
	if in.Title != nil {
		*in.Title = strings.TrimSpace(*in.Title)
	}
	if err != nil || (create && in.Title == nil) || (in.Title != nil && *in.Title == "") ||
		(in.UserID != nil && *in.UserID == uuid.Nil) ||
		(in.Title == nil && in.Description == nil && in.DueDate == nil && !in.ClearDueDate && in.Priority == nil && in.Completed == nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task"})
		return in, false
	}
	return in, true
}

// @Summary Create a task
// @Description Title is required. Priority defaults to Low. Only admins may set another owner. Dates use RFC 3339.
// @Tags Tasks
// @Produce json
// @Security Bearer
// @Accept json
// @Param body body models.TaskInput true "Request body"
// @Success 201 {object} models.Task
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	in, ok := bindTask(c, true)
	if !ok {
		return
	}
	task, err := h.taskService.CreateTask(h.db.WithContext(c.Request.Context()), principal(c), in)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, task)
}

// @Summary Edit a task
// @Description Supply one or more changed fields. Send null for due_date to clear it. Ownership is immutable. Owners and admins may edit.
// @Tags Tasks
// @Produce json
// @Security Bearer
// @Param id path string true "Resource UUID" format(uuid)
// @Accept json
// @Param body body models.TaskInput true "Request body"
// @Success 200 {object} models.Task
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	in, ok := bindTask(c, false)
	if !ok {
		return
	}
	task, err := h.taskService.UpdateTask(h.db.WithContext(c.Request.Context()), principal(c), id, in)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, task)
}

// @Summary Delete a task
// @Description Admins only.
// @Tags Tasks
// @Produce json
// @Security Bearer
// @Param id path string true "Resource UUID" format(uuid)
// @Success 204 "Deleted"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.taskService.DeleteTask(h.db.WithContext(c.Request.Context()), principal(c), id); err != nil {
		handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Read a task
// @Description Requires ownership or the admin role.
// @Tags Tasks
// @Produce json
// @Security Bearer
// @Param id path string true "Resource UUID" format(uuid)
// @Success 200 {object} models.Task
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks/{id} [get]
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	task, err := h.taskService.GetTaskByID(h.db.WithContext(c.Request.Context()), principal(c), id)
	if err != nil {
		handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, task)
}

// @Summary List visible tasks
// @Description Users see their own tasks. Admins can list all tasks or select an owner. Undated tasks sort last by due date.
// @Tags Tasks
// @Produce json
// @Security Bearer
// @Param user_id path string true "Resource UUID" format(uuid)
// @Param page query int false "One-based page" minimum(1) default(1)
// @Param page_size query int false "Tasks per page" minimum(1) maximum(100) default(20)
// @Param sort query string false "Sort field" Enums(created_at,updated_at,title,priority,completed,due_date) default(created_at)
// @Param order query string false "Direction" Enums(asc,desc) default(desc)
// @Success 200 {array} models.Task
// @Header 200 {integer} X-Total-Count "Total visible tasks"
// @Header 200 {integer} X-Page "Current page"
// @Header 200 {integer} X-Page-Size "Page size"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /tasks [get]
// @Router /users/{user_id}/tasks [get]
func (h *TaskHandler) GetTasks(c *gin.Context) {
	var owner *uuid.UUID
	if c.Param("user_id") != "" {
		id, ok := pathID(c, "user_id")
		if !ok {
			return
		}
		owner = &id
	}
	opts, err := models.ParseTaskQuery(c.Request.URL.Query())
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	tasks, total, err := h.taskService.GetTasks(h.db.WithContext(c.Request.Context()), principal(c), owner, opts)
	if err != nil {
		handleError(c, err)
		return
	}
	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.Header("X-Page", strconv.Itoa(opts.Page))
	c.Header("X-Page-Size", strconv.Itoa(opts.PageSize))
	c.JSON(http.StatusOK, tasks)
}

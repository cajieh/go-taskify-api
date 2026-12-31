package services

import (
	"errors"

	"task-manager/backend/internal/models"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService interface {
	CreateTask(*gorm.DB, models.Principal, models.TaskInput) (models.Task, error)
	UpdateTask(*gorm.DB, models.Principal, uuid.UUID, models.TaskInput) (models.Task, error)
	DeleteTask(*gorm.DB, models.Principal, uuid.UUID) error
	GetTaskByID(*gorm.DB, models.Principal, uuid.UUID) (models.Task, error)
	GetTasks(*gorm.DB, models.Principal, *uuid.UUID, models.TaskQuery) ([]models.Task, int64, error)
}

type TaskServiceImpl struct{}

func NewTaskService() *TaskServiceImpl { return &TaskServiceImpl{} }

func visibleTasks(db *gorm.DB, p models.Principal) *gorm.DB {
	if !p.IsAdmin {
		return db.Where("user_id = ?", p.UserID)
	}
	return db
}

func (s *TaskServiceImpl) CreateTask(db *gorm.DB, p models.Principal, in models.TaskInput) (models.Task, error) {
	owner := p.UserID
	if in.UserID != nil && *in.UserID != owner {
		if !p.IsAdmin {
			return models.Task{}, ErrForbidden
		}
		owner = *in.UserID
		if err := db.Select("id").Where("id = ?", owner).First(&models.User{}).Error; err != nil {
			return models.Task{}, err
		}
	}
	id, err := uuid.NewV4()
	if err != nil {
		return models.Task{}, err
	}
	task := models.Task{ID: id, UserID: owner, Title: *in.Title, DueDate: in.DueDate, Priority: "Low"}
	if in.Description != nil {
		task.Description = *in.Description
	}
	if in.Priority != nil {
		task.Priority = *in.Priority
	}
	if in.Completed != nil {
		task.Completed = *in.Completed
	}
	err = db.Create(&task).Error
	return task, err
}

func (s *TaskServiceImpl) UpdateTask(db *gorm.DB, p models.Principal, id uuid.UUID, in models.TaskInput) (models.Task, error) {
	var task models.Task
	query := visibleTasks(db, p).Model(&task).Where("id = ?", id)
	// Ownership is immutable, even for a full task object sent by a client.
	if in.UserID != nil {
		query = query.Where("user_id = ?", *in.UserID)
	}
	changes := map[string]any{}
	if in.Title != nil {
		changes["title"] = *in.Title
	}
	if in.Description != nil {
		changes["description"] = *in.Description
	}
	if in.Priority != nil {
		changes["priority"] = *in.Priority
	}
	if in.Completed != nil {
		changes["completed"] = *in.Completed
	}
	if in.DueDate != nil || in.ClearDueDate {
		changes["due_date"] = in.DueDate
	}
	result := query.Clauses(clause.Returning{}).Updates(changes)
	if result.Error != nil {
		return task, result.Error
	}
	if result.RowsAffected == 0 {
		return task, gorm.ErrRecordNotFound
	}
	return task, nil
}

func (s *TaskServiceImpl) DeleteTask(db *gorm.DB, p models.Principal, id uuid.UUID) error {
	if !p.IsAdmin {
		return ErrForbidden
	}
	result := db.Where("id = ?", id).Delete(&models.Task{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *TaskServiceImpl) GetTaskByID(db *gorm.DB, p models.Principal, id uuid.UUID) (models.Task, error) {
	var task models.Task
	err := visibleTasks(db, p).Where("id = ?", id).First(&task).Error
	return task, err
}

func (s *TaskServiceImpl) GetTasks(db *gorm.DB, p models.Principal, userID *uuid.UUID, opts models.TaskQuery) ([]models.Task, int64, error) {
	var tasks []models.Task
	query := visibleTasks(db, p)
	if userID != nil {
		if !p.IsAdmin && *userID != p.UserID {
			return nil, 0, ErrForbidden
		}
		query = query.Where("user_id = ?", *userID)
	}
	var total int64
	if err := query.Model(&models.Task{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := int64(opts.Page-1) * int64(opts.PageSize)
	if offset >= total {
		return []models.Task{}, total, nil
	}
	// Only fixed expressions can reach Order. The UUID provides stable page boundaries.
	columns := map[string]string{
		"title": "lower(title)", "completed": "completed", "created_at": "created_at",
		"updated_at": "updated_at", "due_date": "due_date",
		"priority": "CASE priority WHEN 'High' THEN 3 WHEN 'Medium' THEN 2 ELSE 1 END",
	}
	field, ok := columns[opts.Sort]
	if !ok {
		return nil, 0, errors.New("invalid sort column")
	}
	direction := " ASC"
	if opts.Order == "desc" {
		direction = " DESC"
	}
	err := query.Order(field + direction + " NULLS LAST, id ASC").Offset(int(offset)).Limit(opts.PageSize).Find(&tasks).Error
	return tasks, total, err
}

package models

import (
	"encoding/json"
	"time"

	"github.com/gofrs/uuid"
)

type Task struct {
	ID          uuid.UUID  `json:"id" gorm:"primaryKey" swaggertype:"string" format:"uuid"`
	UserID      uuid.UUID  `json:"user_id" swaggertype:"string" format:"uuid"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueDate     *time.Time `json:"due_date"`
	Priority    string     `json:"priority"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Pointers distinguish omitted update fields from empty strings and false.
type TaskInput struct {
	ClearDueDate bool       `json:"-" gorm:"-"`
	UserID       *uuid.UUID `json:"user_id" swaggertype:"string" format:"uuid"`
	Title        *string    `json:"title" binding:"omitempty,max=255"`
	Description  *string    `json:"description"`
	DueDate      *time.Time `json:"due_date"`
	Priority     *string    `json:"priority" binding:"omitempty,oneof=Low Medium High"`
	Completed    *bool      `json:"completed"`
}

// Distinguish an explicit JSON null (clear the deadline) from an omitted date.
func (in *TaskInput) UnmarshalJSON(data []byte) error {
	type input TaskInput
	var fields struct {
		*input
		Date json.RawMessage `json:"due_date"`
	}
	fields.input = (*input)(in)
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields.Date == nil {
		return nil
	}
	if string(fields.Date) == "null" {
		in.ClearDueDate = true
		return nil
	}
	return json.Unmarshal(fields.Date, &in.DueDate)
}

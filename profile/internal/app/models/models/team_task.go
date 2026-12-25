package models

import "time"

const (
	TaskStatusTodo  = "todo"
	TaskStatusDoing = "doing"
	TaskStatusDone  = "done"
)

type TeamTask struct {
	ID         int64
	TeamID     int64
	Title      string
	Status     string
	AssigneeID *int64
	// DueDate is a calendar date formatted as YYYY-MM-DD.
	DueDate   *string
	CreatedBy *int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

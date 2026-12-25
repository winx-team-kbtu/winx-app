package task

import (
	"time"

	"winx-profile/internal/app/models/models"
)

type Resource struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Status     string    `json:"status"`
	AssigneeID *int64    `json:"assignee_id"`
	DueDate    *string   `json:"due_date"`
	CreatedBy  *int64    `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func NewResource(item models.TeamTask) Resource {
	return Resource{
		ID: item.ID, Title: item.Title, Status: item.Status, AssigneeID: item.AssigneeID,
		DueDate: item.DueDate, CreatedBy: item.CreatedBy, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func NewCollection(items []models.TeamTask) []Resource {
	out := make([]Resource, 0, len(items))
	for _, item := range items {
		out = append(out, NewResource(item))
	}

	return out
}

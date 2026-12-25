package task

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	repository "winx-profile/internal/app/domain/repositories/task"
	"winx-profile/internal/app/models/models"

	"gorm.io/gorm"
)

const MaxTitleLength = 200

var (
	ErrTeamNotFound      = repository.ErrTeamNotFound
	ErrNotFound          = repository.ErrNotFound
	ErrTooManyTasks      = repository.ErrTooManyTasks
	ErrAssigneeNotMember = repository.ErrAssigneeNotMember

	ErrInvalidInput = errors.New("invalid task")
)

type Input struct {
	Title      string
	Status     string
	AssigneeID *int64
	DueDate    *string
}

// Service manages the task board of the user's team. Any member may edit any task.
type Service interface {
	List(ctx context.Context, userID, courseID int64) ([]models.TeamTask, error)
	Create(ctx context.Context, userID, courseID int64, input Input) (models.TeamTask, error)
	Update(ctx context.Context, userID, courseID, taskID int64, input Input) (models.TeamTask, error)
	Delete(ctx context.Context, userID, courseID, taskID int64) error
}

type service struct {
	repository repository.Repository
}

func NewService(db *gorm.DB) Service {
	return NewServiceWithRepository(repository.NewRepository(db))
}

func NewServiceWithRepository(repo repository.Repository) Service {
	return &service{repository: repo}
}

func (s *service) List(ctx context.Context, userID, courseID int64) ([]models.TeamTask, error) {
	return s.repository.List(ctx, userID, courseID)
}

func (s *service) Create(ctx context.Context, userID, courseID int64, input Input) (models.TeamTask, error) {
	if input.Status == "" {
		input.Status = models.TaskStatusTodo
	}

	task, err := normalize(input)
	if err != nil {
		return models.TeamTask{}, err
	}

	return s.repository.Create(ctx, userID, courseID, task)
}

func (s *service) Update(ctx context.Context, userID, courseID, taskID int64, input Input) (models.TeamTask, error) {
	task, err := normalize(input)
	if err != nil {
		return models.TeamTask{}, err
	}

	task.ID = taskID

	return s.repository.Update(ctx, userID, courseID, task)
}

func (s *service) Delete(ctx context.Context, userID, courseID, taskID int64) error {
	return s.repository.Delete(ctx, userID, courseID, taskID)
}

func normalize(input Input) (models.TeamTask, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" || utf8.RuneCountInString(title) > MaxTitleLength {
		return models.TeamTask{}, ErrInvalidInput
	}

	switch input.Status {
	case models.TaskStatusTodo, models.TaskStatusDoing, models.TaskStatusDone:
	default:
		return models.TeamTask{}, ErrInvalidInput
	}

	due := input.DueDate
	if due != nil && *due == "" {
		due = nil
	}

	if due != nil {
		parsed, err := time.Parse(time.DateOnly, *due)
		if err != nil || parsed.Year() < 2000 {
			return models.TeamTask{}, ErrInvalidInput
		}
	}

	return models.TeamTask{Title: title, Status: input.Status, AssigneeID: input.AssigneeID, DueDate: due}, nil
}

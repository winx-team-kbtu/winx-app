package task

import (
	"context"
	"errors"
	"strings"
	"testing"

	repository "winx-profile/internal/app/domain/repositories/task"
	"winx-profile/internal/app/models/models"
)

type fakeRepository struct {
	repository.Repository
	task  models.TeamTask
	calls int
}

func (f *fakeRepository) Create(_ context.Context, _, _ int64, task models.TeamTask) (models.TeamTask, error) {
	f.task = task
	f.calls++
	return task, nil
}

func (f *fakeRepository) Update(_ context.Context, _, _ int64, task models.TeamTask) (models.TeamTask, error) {
	f.task = task
	f.calls++
	return task, nil
}

func ptr(v string) *string { return &v }

func TestCreate_NormalizesInput(t *testing.T) {
	repo := &fakeRepository{}

	got, err := NewServiceWithRepository(repo).Create(context.Background(), 1, 2, Input{Title: "  Schema ", DueDate: ptr("")})
	if err != nil || got.Title != "Schema" || got.Status != models.TaskStatusTodo || got.DueDate != nil {
		t.Fatalf("unexpected task %+v err=%v", got, err)
	}
}

func TestUpdate_RejectsInvalidInput(t *testing.T) {
	repo := &fakeRepository{}
	svc := NewServiceWithRepository(repo)

	for name, input := range map[string]Input{
		"blank title":     {Title: "  ", Status: "todo"},
		"long title":      {Title: strings.Repeat("я", MaxTitleLength+1), Status: "todo"},
		"missing status":  {Title: "x"},
		"unknown status":  {Title: "x", Status: "later"},
		"impossible date": {Title: "x", Status: "todo", DueDate: ptr("2026-02-30")},
		"wrong format":    {Title: "x", Status: "todo", DueDate: ptr("31.12.2026")},
	} {
		if _, err := svc.Update(context.Background(), 1, 2, 3, input); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("%s: expected ErrInvalidInput, got %v", name, err)
		}
	}
	if repo.calls != 0 {
		t.Fatal("invalid input reached the repository")
	}

	if _, err := svc.Update(context.Background(), 1, 2, 3, Input{Title: "x", Status: "done", DueDate: ptr("2026-12-31")}); err != nil || repo.task.ID != 3 {
		t.Fatalf("valid update failed: %+v err=%v", repo.task, err)
	}
}

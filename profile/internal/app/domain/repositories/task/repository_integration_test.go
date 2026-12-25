//go:build integration

package task

import (
	"context"
	"errors"
	"os"
	"testing"

	"winx-profile/internal/app/domain/repositories/team"
	"winx-profile/internal/app/models/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Requires WINX_TEST_DSN. Users 821 and 822 share a team, 823 has another one, 824 has none.
func setup(t *testing.T) (*gorm.DB, Repository, int64) {
	t.Helper()

	dsn := os.Getenv("WINX_TEST_DSN")
	if dsn == "" {
		t.Skip("WINX_TEST_DSN is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	cleanup := func() {
		db.Exec(`DELETE FROM teams WHERE course_id IN (SELECT id FROM courses WHERE code = 'TSTTASK')`)
		db.Exec(`DELETE FROM users WHERE id BETWEEN 821 AND 824`)
		db.Exec(`DELETE FROM courses WHERE code = 'TSTTASK'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	var courseID int64
	db.Raw(`INSERT INTO courses (code, title) VALUES ('TSTTASK', 'Task test') RETURNING id`).Scan(&courseID)

	for id := 821; id <= 824; id++ {
		db.Exec(`INSERT INTO users (id, email, password) VALUES (?, 'task-' || (?::bigint)::text || '@test.io', 'x')`, id, id)
		db.Exec(`INSERT INTO user_courses (user_id, course_id) VALUES (?, ?)`, id, courseID)
	}

	teams := team.NewRepository(db)
	if _, err := teams.Create(context.Background(), 821, courseID, "Alpha", "TASKAA"); err != nil {
		t.Fatal(err)
	}
	if _, err := teams.Join(context.Background(), 822, "TASKAA"); err != nil {
		t.Fatal(err)
	}
	if _, err := teams.Create(context.Background(), 823, courseID, "Beta", "TASKBB"); err != nil {
		t.Fatal(err)
	}

	return db, NewRepository(db), courseID
}

func ptr[T any](v T) *T { return &v }

func TestTasks_SharedByTheTeamAndHiddenFromOthers(t *testing.T) {
	_, repo, courseID := setup(t)
	ctx := context.Background()

	created, err := repo.Create(ctx, 821, courseID, models.TeamTask{
		Title: "Schema", Status: "todo", AssigneeID: ptr(int64(822)), DueDate: ptr("2026-12-31"),
	})
	if err != nil || created.ID == 0 || created.DueDate == nil || *created.DueDate != "2026-12-31" {
		t.Fatalf("unexpected task %+v err=%v", created, err)
	}

	created.Status, created.DueDate = "done", nil
	updated, err := repo.Update(ctx, 822, courseID, created)
	if err != nil || updated.Status != "done" || updated.DueDate != nil {
		t.Fatalf("teammate must update the task: %+v err=%v", updated, err)
	}

	if list, err := repo.List(ctx, 823, courseID); err != nil || len(list) != 0 {
		t.Fatalf("another team must not see the task: %+v err=%v", list, err)
	}
	if _, err := repo.Update(ctx, 823, courseID, created); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := repo.Delete(ctx, 823, courseID, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if _, err := repo.List(ctx, 824, courseID); !errors.Is(err, ErrTeamNotFound) {
		t.Fatalf("expected ErrTeamNotFound, got %v", err)
	}

	if err := repo.Delete(ctx, 822, courseID, created.ID); err != nil {
		t.Fatal(err)
	}
}

func TestTasks_AssigneeMustBeAMember(t *testing.T) {
	_, repo, courseID := setup(t)

	_, err := repo.Create(context.Background(), 821, courseID, models.TeamTask{
		Title: "Schema", Status: "todo", AssigneeID: ptr(int64(823)),
	})
	if !errors.Is(err, ErrAssigneeNotMember) {
		t.Fatalf("expected ErrAssigneeNotMember, got %v", err)
	}
}

func TestTasks_SurviveDepartureOfTheAssignee(t *testing.T) {
	db, repo, courseID := setup(t)
	ctx := context.Background()

	if _, err := repo.Create(ctx, 822, courseID, models.TeamTask{
		Title: "Schema", Status: "doing", AssigneeID: ptr(int64(822)),
	}); err != nil {
		t.Fatal(err)
	}

	if err := db.Exec(`DELETE FROM team_members WHERE user_id = 822`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`DELETE FROM users WHERE id = 822`).Error; err != nil {
		t.Fatal(err)
	}

	list, err := repo.List(ctx, 821, courseID)
	if err != nil || len(list) != 1 || list[0].AssigneeID != nil || list[0].CreatedBy != nil {
		t.Fatalf("task must stay without assignee: %+v err=%v", list, err)
	}
}

func TestTasks_LimitPerTeam(t *testing.T) {
	db, repo, courseID := setup(t)

	db.Exec(`INSERT INTO team_tasks (team_id, title)
	         SELECT t.id, 'x' FROM teams t, generate_series(1, ?) WHERE t.join_code = 'TASKAA'`, MaxTasks)

	_, err := repo.Create(context.Background(), 821, courseID, models.TeamTask{Title: "One more", Status: "todo"})
	if !errors.Is(err, ErrTooManyTasks) {
		t.Fatalf("expected ErrTooManyTasks, got %v", err)
	}
}

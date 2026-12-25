package task

import (
	"context"
	"errors"
	"fmt"

	"winx-profile/internal/app/domain/repositories/team"
	"winx-profile/internal/app/models/models"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// MaxTasks keeps a board readable and bounds the list response.
const MaxTasks = 100

const constraintAssignee = "team_tasks_assignee_fkey"

var (
	ErrTeamNotFound      = team.ErrNotFound
	ErrNotFound          = errors.New("task not found")
	ErrTooManyTasks      = errors.New("too many tasks")
	ErrAssigneeNotMember = errors.New("assignee is not a team member")
)

// Every method resolves the team from the user's membership, so a task of
// another team is indistinguishable from a missing one.
type Repository interface {
	List(ctx context.Context, userID, courseID int64) ([]models.TeamTask, error)
	Create(ctx context.Context, userID, courseID int64, task models.TeamTask) (models.TeamTask, error)
	Update(ctx context.Context, userID, courseID int64, task models.TeamTask) (models.TeamTask, error)
	Delete(ctx context.Context, userID, courseID, taskID int64) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

const columns = `id, team_id, title, status, assignee_id, to_char(due_date, 'YYYY-MM-DD') AS due_date,
	created_by, created_at, updated_at`

func teamID(tx *gorm.DB, userID, courseID int64) (int64, error) {
	var id int64

	// FOR SHARE keeps the membership in place until the write commits.
	if err := tx.Raw(
		`SELECT team_id FROM team_members WHERE user_id = ? AND course_id = ? FOR SHARE`, userID, courseID,
	).Scan(&id).Error; err != nil {
		return 0, fmt.Errorf("find team: %w", err)
	}

	if id == 0 {
		return 0, ErrTeamNotFound
	}

	return id, nil
}

func (r *repository) List(ctx context.Context, userID, courseID int64) ([]models.TeamTask, error) {
	tasks := []models.TeamTask{}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := teamID(tx, userID, courseID)
		if err != nil {
			return err
		}

		if err := tx.Raw(
			`SELECT `+columns+` FROM team_tasks t WHERE team_id = ?
			  ORDER BY t.due_date NULLS LAST, t.id`, id,
		).Scan(&tasks).Error; err != nil {
			return fmt.Errorf("list tasks: %w", err)
		}

		return nil
	})

	return tasks, err
}

func (r *repository) Create(ctx context.Context, userID, courseID int64, task models.TeamTask) (models.TeamTask, error) {
	var out models.TeamTask

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := teamID(tx, userID, courseID)
		if err != nil {
			return err
		}

		var count int64
		if err := tx.Raw(`SELECT COUNT(*) FROM team_tasks WHERE team_id = ?`, id).Scan(&count).Error; err != nil {
			return fmt.Errorf("count tasks: %w", err)
		}

		if count >= MaxTasks {
			return ErrTooManyTasks
		}

		if err := tx.Raw(
			`INSERT INTO team_tasks (team_id, title, status, assignee_id, due_date, created_by)
			 VALUES (?, ?, ?, ?, ?::date, ?)
			 RETURNING `+columns,
			id, task.Title, task.Status, task.AssigneeID, task.DueDate, userID,
		).Scan(&out).Error; err != nil {
			return mapWriteError(err)
		}

		return nil
	})

	return out, err
}

func (r *repository) Update(ctx context.Context, userID, courseID int64, task models.TeamTask) (models.TeamTask, error) {
	var out models.TeamTask

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := teamID(tx, userID, courseID)
		if err != nil {
			return err
		}

		res := tx.Raw(
			`UPDATE team_tasks
			    SET title = ?, status = ?, assignee_id = ?, due_date = ?::date, updated_at = NOW()
			  WHERE id = ? AND team_id = ?
			  RETURNING `+columns,
			task.Title, task.Status, task.AssigneeID, task.DueDate, task.ID, id,
		).Scan(&out)
		if res.Error != nil {
			return mapWriteError(res.Error)
		}

		if res.RowsAffected == 0 {
			return ErrNotFound
		}

		return nil
	})

	return out, err
}

func (r *repository) Delete(ctx context.Context, userID, courseID, taskID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := teamID(tx, userID, courseID)
		if err != nil {
			return err
		}

		res := tx.Exec(`DELETE FROM team_tasks WHERE id = ? AND team_id = ?`, taskID, id)
		if res.Error != nil {
			return fmt.Errorf("delete task: %w", res.Error)
		}

		if res.RowsAffected == 0 {
			return ErrNotFound
		}

		return nil
	})
}

func mapWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == constraintAssignee {
		return ErrAssigneeNotMember
	}

	return fmt.Errorf("write task: %w", err)
}

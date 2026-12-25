package recruitment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"winx-profile/internal/app/domain/repositories/team"
	"winx-profile/internal/app/models/models"

	"gorm.io/gorm"
)

const (
	statusPending  = "pending"
	statusDeclined = "declined"
)

var (
	ErrCourseNotSelected = team.ErrCourseNotSelected
	ErrTeamNotFound      = team.ErrNotFound
	ErrAlreadyInTeam     = team.ErrAlreadyInTeam
	ErrTeamFull          = team.ErrTeamFull

	ErrNotCreator      = errors.New("only the team creator can manage recruitment")
	ErrTeamClosed      = errors.New("team is not recruiting")
	ErrRequestDeclined = errors.New("join request was declined")
	ErrRequestNotFound = errors.New("join request not found")
	ErrApplicantTaken  = errors.New("applicant already joined another team")
)

type Repository interface {
	HasCourse(ctx context.Context, userID, courseID int64) (bool, error)
	// ListOpen returns recruiting teams with free seats, excluding the user's own team.
	ListOpen(ctx context.Context, userID, courseID, limit, offset int64) ([]models.OpenTeam, error)
	// Get returns the catalogue settings of the user's team. Requests are filled only for its creator.
	Get(ctx context.Context, userID, courseID int64) (models.TeamRecruitment, error)
	Save(ctx context.Context, userID, courseID int64, input models.TeamRecruitment) error
	Apply(ctx context.Context, userID, teamID int64, message string) error
	// Cancel withdraws a pending request. It is idempotent.
	Cancel(ctx context.Context, userID, teamID int64) error
	Accept(ctx context.Context, userID, requestID int64) error
	Decline(ctx context.Context, userID, requestID int64) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) HasCourse(ctx context.Context, userID, courseID int64) (bool, error) {
	return team.NewRepository(r.db).HasCourse(ctx, userID, courseID)
}

func (r *repository) ListOpen(ctx context.Context, userID, courseID, limit, offset int64) ([]models.OpenTeam, error) {
	type row struct {
		ID, MemberCount                  int64
		Name, Description, RequestStatus string
		LookingFor                       []byte
	}

	var rows []row
	if err := r.db.WithContext(ctx).Raw(
		`SELECT t.id, t.name, t.description, t.looking_for, size.member_count,
		        COALESCE(jr.status, '') AS request_status
		   FROM teams t
		   CROSS JOIN LATERAL (SELECT COUNT(*) AS member_count FROM team_members m WHERE m.team_id = t.id) size
		   LEFT JOIN team_join_requests jr ON jr.team_id = t.id AND jr.user_id = ?
		  WHERE t.course_id = ? AND t.is_open AND size.member_count < ?
		    AND NOT EXISTS (SELECT 1 FROM team_members me WHERE me.team_id = t.id AND me.user_id = ?)
		  ORDER BY t.id DESC
		  LIMIT ? OFFSET ?`,
		userID, courseID, team.MaxMembers, userID, limit, offset,
	).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("list open teams: %w", err)
	}

	out := make([]models.OpenTeam, 0, len(rows))
	for _, rec := range rows {
		roles, err := decodeList(rec.LookingFor)
		if err != nil {
			return nil, err
		}

		out = append(out, models.OpenTeam{
			ID: rec.ID, Name: rec.Name, Description: rec.Description, LookingFor: roles,
			MemberCount: rec.MemberCount, RequestStatus: rec.RequestStatus,
		})
	}

	return out, nil
}

func (r *repository) Get(ctx context.Context, userID, courseID int64) (models.TeamRecruitment, error) {
	var head struct {
		ID          int64
		CreatedBy   *int64
		Description string
		LookingFor  []byte
		IsOpen      bool
	}

	res := r.db.WithContext(ctx).Raw(
		`SELECT t.id, t.created_by, t.description, t.looking_for, t.is_open
		   FROM teams t
		   JOIN team_members me ON me.team_id = t.id
		  WHERE me.user_id = ? AND t.course_id = ?`, userID, courseID,
	).Scan(&head)
	if res.Error != nil {
		return models.TeamRecruitment{}, fmt.Errorf("get recruitment: %w", res.Error)
	}

	if res.RowsAffected == 0 {
		return models.TeamRecruitment{}, ErrTeamNotFound
	}

	roles, err := decodeList(head.LookingFor)
	if err != nil {
		return models.TeamRecruitment{}, err
	}

	out := models.TeamRecruitment{
		TeamID: head.ID, Description: head.Description, LookingFor: roles, IsOpen: head.IsOpen,
		CanManage: head.CreatedBy != nil && *head.CreatedBy == userID,
		Requests:  []models.TeamJoinRequest{},
	}
	if !out.CanManage {
		return out, nil
	}

	out.Requests, err = r.pending(ctx, head.ID)

	return out, err
}

func (r *repository) pending(ctx context.Context, teamID int64) ([]models.TeamJoinRequest, error) {
	type row struct {
		ID, UserID                   int64
		Name, PreferredRole, Message string
		Skills                       []byte
		CreatedAt                    time.Time
	}

	var rows []row
	if err := r.db.WithContext(ctx).Raw(
		`SELECT jr.id, jr.user_id, jr.message, jr.created_at,
		        COALESCE(p.name, '')             AS name,
		        COALESCE(ap.skills, '[]'::jsonb) AS skills,
		        COALESCE(ap.preferred_role, '')  AS preferred_role
		   FROM team_join_requests jr
		   JOIN users u ON u.id = jr.user_id AND u.deletion_requested_at IS NULL
		   LEFT JOIN profiles p           ON p.user_id = jr.user_id
		   LEFT JOIN academic_profiles ap ON ap.user_id = jr.user_id
		  WHERE jr.team_id = ? AND jr.status = 'pending'
		  ORDER BY jr.created_at, jr.id`, teamID,
	).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("list join requests: %w", err)
	}

	out := make([]models.TeamJoinRequest, 0, len(rows))
	for _, rec := range rows {
		skills, err := decodeList(rec.Skills)
		if err != nil {
			return nil, err
		}

		out = append(out, models.TeamJoinRequest{
			ID: rec.ID, UserID: rec.UserID, Name: rec.Name, Skills: skills,
			PreferredRole: rec.PreferredRole, Message: rec.Message, CreatedAt: rec.CreatedAt,
		})
	}

	return out, nil
}

func (r *repository) Save(ctx context.Context, userID, courseID int64, input models.TeamRecruitment) error {
	roles, err := json.Marshal(input.LookingFor)
	if err != nil {
		return fmt.Errorf("encode roles: %w", err)
	}

	res := r.db.WithContext(ctx).Exec(
		`UPDATE teams t
		    SET description = ?, looking_for = ?::jsonb, is_open = ?
		  WHERE t.course_id = ? AND t.created_by = ?
		    AND EXISTS (SELECT 1 FROM team_members m WHERE m.team_id = t.id AND m.user_id = ?)`,
		input.Description, string(roles), input.IsOpen, courseID, userID, userID,
	)
	if res.Error != nil {
		return fmt.Errorf("save recruitment: %w", res.Error)
	}

	if res.RowsAffected > 0 {
		return nil
	}

	if _, err := team.NewRepository(r.db).GetByUserCourse(ctx, userID, courseID); err != nil {
		return err
	}

	return ErrNotCreator
}

type lockedTeam struct {
	ID, CourseID int64
	CreatedBy    *int64
	IsOpen       bool
}

// lockTeam takes the same row lock as joining by code, invitations and account
// deletion, so the size check and the insert cannot race with any of them.
func lockTeam(tx *gorm.DB, teamID int64) (lockedTeam, error) {
	var locked lockedTeam

	res := tx.Raw(`SELECT id, course_id, created_by, is_open FROM teams WHERE id = ? FOR UPDATE`, teamID).Scan(&locked)
	if res.Error != nil {
		return lockedTeam{}, fmt.Errorf("lock team: %w", res.Error)
	}

	if res.RowsAffected == 0 {
		return lockedTeam{}, ErrTeamNotFound
	}

	return locked, nil
}

func checkSeat(tx *gorm.DB, locked lockedTeam, userID int64, taken error) error {
	var eligible bool
	if err := tx.Raw(
		`SELECT EXISTS (SELECT 1 FROM user_courses uc
		                  JOIN users u ON u.id = uc.user_id AND u.deletion_requested_at IS NULL
		                 WHERE uc.user_id = ? AND uc.course_id = ?)`, userID, locked.CourseID,
	).Scan(&eligible).Error; err != nil {
		return fmt.Errorf("check enrolment: %w", err)
	}

	if !eligible {
		return ErrCourseNotSelected
	}

	var hasTeam bool
	if err := tx.Raw(
		`SELECT EXISTS (SELECT 1 FROM team_members WHERE user_id = ? AND course_id = ?)`, userID, locked.CourseID,
	).Scan(&hasTeam).Error; err != nil {
		return fmt.Errorf("check membership: %w", err)
	}

	if hasTeam {
		return taken
	}

	var size int64
	if err := tx.Raw(`SELECT COUNT(*) FROM team_members WHERE team_id = ?`, locked.ID).Scan(&size).Error; err != nil {
		return fmt.Errorf("count members: %w", err)
	}

	if size >= team.MaxMembers {
		return ErrTeamFull
	}

	return nil
}

func (r *repository) Apply(ctx context.Context, userID, teamID int64, message string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, err := lockTeam(tx, teamID)
		if err != nil {
			return err
		}

		// Checked before is_open so that students outside the course learn nothing about the team.
		if err := checkSeat(tx, locked, userID, ErrAlreadyInTeam); err != nil {
			return err
		}

		if !locked.IsOpen {
			return ErrTeamClosed
		}

		var status string
		if err := tx.Raw(
			`SELECT status FROM team_join_requests WHERE team_id = ? AND user_id = ?`, teamID, userID,
		).Scan(&status).Error; err != nil {
			return fmt.Errorf("get join request: %w", err)
		}

		switch status {
		case statusPending:
			return nil
		case statusDeclined:
			return ErrRequestDeclined
		}

		// An accepted request belongs to a former member, who may apply again.
		if err := tx.Exec(
			`INSERT INTO team_join_requests (team_id, user_id, course_id, message)
			 VALUES (?, ?, ?, ?)
			 ON CONFLICT (team_id, user_id) DO UPDATE
			   SET message = EXCLUDED.message, status = 'pending', created_at = NOW(), updated_at = NOW()`,
			teamID, userID, locked.CourseID, message,
		).Error; err != nil {
			return fmt.Errorf("store join request: %w", err)
		}

		return nil
	})
}

func (r *repository) Cancel(ctx context.Context, userID, teamID int64) error {
	if err := r.db.WithContext(ctx).Exec(
		`DELETE FROM team_join_requests WHERE team_id = ? AND user_id = ? AND status = 'pending'`, teamID, userID,
	).Error; err != nil {
		return fmt.Errorf("cancel join request: %w", err)
	}

	return nil
}

// lockRequest locks the team before reading the request, the same order Apply uses.
// Anyone but the team creator gets ErrRequestNotFound.
func lockRequest(tx *gorm.DB, userID, requestID int64) (lockedTeam, int64, error) {
	var teamID int64
	if err := tx.Raw(`SELECT team_id FROM team_join_requests WHERE id = ?`, requestID).Scan(&teamID).Error; err != nil {
		return lockedTeam{}, 0, fmt.Errorf("find join request: %w", err)
	}

	locked, err := lockTeam(tx, teamID)
	if errors.Is(err, ErrTeamNotFound) {
		return lockedTeam{}, 0, ErrRequestNotFound
	}
	if err != nil {
		return lockedTeam{}, 0, err
	}

	if locked.CreatedBy == nil || *locked.CreatedBy != userID {
		return lockedTeam{}, 0, ErrRequestNotFound
	}

	var applicantID int64
	if err := tx.Raw(
		`SELECT user_id FROM team_join_requests WHERE id = ? AND status = 'pending' FOR UPDATE`, requestID,
	).Scan(&applicantID).Error; err != nil {
		return lockedTeam{}, 0, fmt.Errorf("lock join request: %w", err)
	}

	if applicantID == 0 {
		return lockedTeam{}, 0, ErrRequestNotFound
	}

	return locked, applicantID, nil
}

func (r *repository) Accept(ctx context.Context, userID, requestID int64) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, applicantID, err := lockRequest(tx, userID, requestID)
		if err != nil {
			return err
		}

		if err := checkSeat(tx, locked, applicantID, ErrApplicantTaken); err != nil {
			if errors.Is(err, ErrCourseNotSelected) {
				return ErrRequestNotFound
			}

			return err
		}

		if err := setStatus(tx, requestID, "accepted"); err != nil {
			return err
		}

		return team.AddMember(tx, locked.ID, applicantID, locked.CourseID)
	})
	// Another team can add the applicant between the check and the insert.
	if errors.Is(err, ErrAlreadyInTeam) {
		return ErrApplicantTaken
	}

	return err
}

func (r *repository) Decline(ctx context.Context, userID, requestID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, _, err := lockRequest(tx, userID, requestID); err != nil {
			return err
		}

		return setStatus(tx, requestID, statusDeclined)
	})
}

func setStatus(tx *gorm.DB, requestID int64, status string) error {
	if err := tx.Exec(
		`UPDATE team_join_requests SET status = ?, updated_at = NOW() WHERE id = ?`, status, requestID,
	).Error; err != nil {
		return fmt.Errorf("update join request: %w", err)
	}

	return nil
}

func decodeList(raw []byte) ([]string, error) {
	out := []string{}
	if len(raw) == 0 {
		return out, nil
	}

	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode list: %w", err)
	}

	return out, nil
}

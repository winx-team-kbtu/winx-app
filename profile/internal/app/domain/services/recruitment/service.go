package recruitment

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	repository "winx-profile/internal/app/domain/repositories/recruitment"
	"winx-profile/internal/app/models/models"

	"gorm.io/gorm"
)

const (
	DefaultLimit = 20
	MaxLimit     = 50

	MaxDescriptionLength = 500
	MaxMessageLength     = 300
	MaxRoles             = 5
	MaxRoleLength        = 50

	DecisionAccept  = "accept"
	DecisionDecline = "decline"
)

var (
	ErrCourseNotSelected = repository.ErrCourseNotSelected
	ErrTeamNotFound      = repository.ErrTeamNotFound
	ErrAlreadyInTeam     = repository.ErrAlreadyInTeam
	ErrTeamFull          = repository.ErrTeamFull
	ErrNotCreator        = repository.ErrNotCreator
	ErrTeamClosed        = repository.ErrTeamClosed
	ErrRequestDeclined   = repository.ErrRequestDeclined
	ErrRequestNotFound   = repository.ErrRequestNotFound
	ErrApplicantTaken    = repository.ErrApplicantTaken

	ErrInvalidInput = errors.New("invalid recruitment input")
)

type SaveInput struct {
	Description string
	LookingFor  []string
	IsOpen      bool
}

type Service interface {
	ListOpen(ctx context.Context, userID, courseID, limit, offset int64) ([]models.OpenTeam, error)
	Get(ctx context.Context, userID, courseID int64) (models.TeamRecruitment, error)
	Save(ctx context.Context, userID, courseID int64, input SaveInput) (models.TeamRecruitment, error)
	Apply(ctx context.Context, userID, teamID int64, message string) error
	Cancel(ctx context.Context, userID, teamID int64) error
	Decide(ctx context.Context, userID, requestID int64, decision string) error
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

// ListOpen is available only to students who selected the course.
func (s *service) ListOpen(ctx context.Context, userID, courseID, limit, offset int64) ([]models.OpenTeam, error) {
	selected, err := s.repository.HasCourse(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}

	if !selected {
		return nil, ErrCourseNotSelected
	}

	if limit <= 0 {
		limit = DefaultLimit
	}

	return s.repository.ListOpen(ctx, userID, courseID, min(limit, MaxLimit), max(offset, 0))
}

func (s *service) Get(ctx context.Context, userID, courseID int64) (models.TeamRecruitment, error) {
	return s.repository.Get(ctx, userID, courseID)
}

func (s *service) Save(ctx context.Context, userID, courseID int64, input SaveInput) (models.TeamRecruitment, error) {
	description := strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(description) > MaxDescriptionLength {
		return models.TeamRecruitment{}, ErrInvalidInput
	}

	roles, err := normalizeRoles(input.LookingFor)
	if err != nil {
		return models.TeamRecruitment{}, err
	}

	if err := s.repository.Save(ctx, userID, courseID, models.TeamRecruitment{
		Description: description, LookingFor: roles, IsOpen: input.IsOpen,
	}); err != nil {
		return models.TeamRecruitment{}, err
	}

	return s.repository.Get(ctx, userID, courseID)
}

func (s *service) Apply(ctx context.Context, userID, teamID int64, message string) error {
	message = strings.TrimSpace(message)
	if utf8.RuneCountInString(message) > MaxMessageLength {
		return ErrInvalidInput
	}

	return s.repository.Apply(ctx, userID, teamID, message)
}

func (s *service) Cancel(ctx context.Context, userID, teamID int64) error {
	return s.repository.Cancel(ctx, userID, teamID)
}

func (s *service) Decide(ctx context.Context, userID, requestID int64, decision string) error {
	switch decision {
	case DecisionAccept:
		return s.repository.Accept(ctx, userID, requestID)
	case DecisionDecline:
		return s.repository.Decline(ctx, userID, requestID)
	default:
		return ErrInvalidInput
	}
}

// normalizeRoles trims values, drops empty ones and case-insensitive duplicates.
func normalizeRoles(raw []string) ([]string, error) {
	roles := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))

	for _, value := range raw {
		role := strings.TrimSpace(value)
		if role == "" {
			continue
		}

		if utf8.RuneCountInString(role) > MaxRoleLength {
			return nil, ErrInvalidInput
		}

		key := strings.ToLower(role)
		if _, ok := seen[key]; ok {
			continue
		}

		seen[key] = struct{}{}
		roles = append(roles, role)
	}

	if len(roles) > MaxRoles {
		return nil, ErrInvalidInput
	}

	return roles, nil
}

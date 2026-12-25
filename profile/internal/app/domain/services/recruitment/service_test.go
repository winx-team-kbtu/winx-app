package recruitment

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	repository "winx-profile/internal/app/domain/repositories/recruitment"
	"winx-profile/internal/app/models/models"
)

type fakeRepository struct {
	repository.Repository
	hasCourse     bool
	limit, offset int64
	saved         *models.TeamRecruitment
	calls         []string
}

func (f *fakeRepository) HasCourse(context.Context, int64, int64) (bool, error) {
	return f.hasCourse, nil
}

func (f *fakeRepository) ListOpen(_ context.Context, _, _, limit, offset int64) ([]models.OpenTeam, error) {
	f.limit, f.offset = limit, offset
	return nil, nil
}

func (f *fakeRepository) Save(_ context.Context, _, _ int64, input models.TeamRecruitment) error {
	f.saved = &input
	return nil
}

func (f *fakeRepository) Get(context.Context, int64, int64) (models.TeamRecruitment, error) {
	return *f.saved, nil
}

func (f *fakeRepository) Apply(context.Context, int64, int64, string) error {
	f.calls = append(f.calls, "apply")
	return nil
}

func (f *fakeRepository) Accept(context.Context, int64, int64) error {
	f.calls = append(f.calls, "accept")
	return nil
}

func (f *fakeRepository) Decline(context.Context, int64, int64) error {
	f.calls = append(f.calls, "decline")
	return nil
}

func TestListOpen_RequiresCourseAndBoundsPage(t *testing.T) {
	repo := &fakeRepository{}
	svc := NewServiceWithRepository(repo)

	if _, err := svc.ListOpen(context.Background(), 1, 2, 0, 0); !errors.Is(err, ErrCourseNotSelected) {
		t.Fatalf("expected ErrCourseNotSelected, got %v", err)
	}

	repo.hasCourse = true
	for requested, want := range map[int64]int64{0: DefaultLimit, 10: 10, 1000: MaxLimit} {
		if _, err := svc.ListOpen(context.Background(), 1, 2, requested, 0); err != nil || repo.limit != want {
			t.Fatalf("limit %d: got %d, want %d (err=%v)", requested, repo.limit, want, err)
		}
	}
}

func TestSave_NormalizesAndValidates(t *testing.T) {
	repo := &fakeRepository{}
	svc := NewServiceWithRepository(repo)

	got, err := svc.Save(context.Background(), 1, 2, SaveInput{
		Description: "  App  ", LookingFor: []string{" Backend ", "backend", "", "Дизайнер"}, IsOpen: true,
	})
	if err != nil || got.Description != "App" || !slices.Equal(got.LookingFor, []string{"Backend", "Дизайнер"}) || !got.IsOpen {
		t.Fatalf("unexpected result %+v err=%v", got, err)
	}

	for name, input := range map[string]SaveInput{
		"description": {Description: strings.Repeat("я", MaxDescriptionLength+1)},
		"role length": {LookingFor: []string{strings.Repeat("я", MaxRoleLength+1)}},
		"role count":  {LookingFor: []string{"1", "2", "3", "4", "5", "6"}},
	} {
		if _, err := svc.Save(context.Background(), 1, 2, input); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("%s: expected ErrInvalidInput, got %v", name, err)
		}
	}
}

func TestApplyAndDecide_ValidateBeforeRepository(t *testing.T) {
	repo := &fakeRepository{}
	svc := NewServiceWithRepository(repo)
	ctx := context.Background()

	if err := svc.Apply(ctx, 1, 2, strings.Repeat("я", MaxMessageLength+1)); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if err := svc.Decide(ctx, 1, 2, "maybe"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if len(repo.calls) != 0 {
		t.Fatalf("invalid input reached the repository: %v", repo.calls)
	}

	_ = svc.Apply(ctx, 1, 2, "hi")
	_ = svc.Decide(ctx, 1, 2, DecisionAccept)
	_ = svc.Decide(ctx, 1, 2, DecisionDecline)
	if !slices.Equal(repo.calls, []string{"apply", "accept", "decline"}) {
		t.Fatalf("unexpected calls %v", repo.calls)
	}
}

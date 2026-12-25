//go:build integration

package recruitment

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"winx-profile/internal/app/domain/repositories/team"
	"winx-profile/internal/app/models/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	owner  = int64(801)
	rival  = int64(802)
	alice  = int64(803)
	bob    = int64(804)
	absent = int64(805) // did not select the course
	first  = int64(806) // 806..809 fill teams
)

type fixture struct {
	db       *gorm.DB
	repo     Repository
	teams    team.Repository
	courseID int64
}

// Requires WINX_TEST_DSN pointing at a database with every migration applied.
func setup(t *testing.T) fixture {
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
		db.Exec(`DELETE FROM teams WHERE course_id IN (SELECT id FROM courses WHERE code = 'TSTRECR')`)
		db.Exec(`DELETE FROM users WHERE id BETWEEN 801 AND 809`)
		db.Exec(`DELETE FROM courses WHERE code = 'TSTRECR'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	f := fixture{db: db, repo: NewRepository(db), teams: team.NewRepository(db)}
	db.Raw(`INSERT INTO courses (code, title) VALUES ('TSTRECR', 'Recruitment test') RETURNING id`).Scan(&f.courseID)

	for id := int64(801); id <= 809; id++ {
		if err := db.Exec(`INSERT INTO users (id, email, password) VALUES (?, 'rec-' || (?::bigint)::text || '@test.io', 'x')`, id, id).Error; err != nil {
			t.Fatal(err)
		}
		if id != absent {
			db.Exec(`INSERT INTO user_courses (user_id, course_id) VALUES (?, ?)`, id, f.courseID)
		}
	}

	return f
}

func (f fixture) openTeam(t *testing.T, creator int64, code string) int64 {
	t.Helper()

	created, err := f.teams.Create(context.Background(), creator, f.courseID, "Team "+code, code)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Save(context.Background(), creator, f.courseID, models.TeamRecruitment{
		Description: "Delivery app", LookingFor: []string{"Backend"}, IsOpen: true,
	}); err != nil {
		t.Fatal(err)
	}

	return created.ID
}

func (f fixture) apply(t *testing.T, userID, teamID int64) int64 {
	t.Helper()

	if err := f.repo.Apply(context.Background(), userID, teamID, "hi"); err != nil {
		t.Fatal(err)
	}

	var id int64
	f.db.Raw(`SELECT id FROM team_join_requests WHERE user_id = ? AND team_id = ?`, userID, teamID).Scan(&id)

	return id
}

func (f fixture) fill(t *testing.T, code string, from int64, count int) {
	t.Helper()

	for i := range count {
		if _, err := f.teams.Join(context.Background(), from+int64(i), code); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCatalogue_ListsOnlyOpenTeamsWithSeats(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	if _, err := f.teams.Create(ctx, rival, f.courseID, "Hidden", "RRRRRR"); err != nil {
		t.Fatal(err)
	}

	teamID := f.openTeam(t, owner, "OOOOOO")
	f.apply(t, alice, teamID)

	list, err := f.repo.ListOpen(ctx, alice, f.courseID, 20, 0)
	if err != nil || len(list) != 1 {
		t.Fatalf("only the open team must be listed: %+v err=%v", list, err)
	}

	got := list[0]
	if got.ID != teamID || got.MemberCount != 1 || got.RequestStatus != "pending" || len(got.LookingFor) != 1 {
		t.Fatalf("unexpected entry %+v", got)
	}

	if own, _ := f.repo.ListOpen(ctx, owner, f.courseID, 20, 0); len(own) != 0 {
		t.Fatalf("own team must not be listed: %+v", own)
	}

	f.fill(t, "OOOOOO", first, 4)
	if full, _ := f.repo.ListOpen(ctx, alice, f.courseID, 20, 0); len(full) != 0 {
		t.Fatalf("full team must not be listed: %+v", full)
	}
}

func TestSettings_OnlyCreatorManagesAndSeesRequests(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	teamID := f.openTeam(t, owner, "OOOOOO")
	f.fill(t, "OOOOOO", first, 1)
	f.apply(t, alice, teamID)

	mine, err := f.repo.Get(ctx, owner, f.courseID)
	if err != nil || !mine.CanManage || len(mine.Requests) != 1 || mine.Requests[0].UserID != alice {
		t.Fatalf("creator must see the request: %+v err=%v", mine, err)
	}

	member, err := f.repo.Get(ctx, first, f.courseID)
	if err != nil || member.CanManage || len(member.Requests) != 0 {
		t.Fatalf("member must not see requests: %+v err=%v", member, err)
	}

	if err := f.repo.Save(ctx, first, f.courseID, models.TeamRecruitment{LookingFor: []string{}}); !errors.Is(err, ErrNotCreator) {
		t.Fatalf("expected ErrNotCreator, got %v", err)
	}

	if err := f.repo.Save(ctx, alice, f.courseID, models.TeamRecruitment{LookingFor: []string{}}); !errors.Is(err, ErrTeamNotFound) {
		t.Fatalf("expected ErrTeamNotFound, got %v", err)
	}
}

func TestApply_RejectsIneligibleStudents(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	teamID := f.openTeam(t, owner, "OOOOOO")
	f.openTeam(t, rival, "RRRRRR")

	if err := f.repo.Apply(ctx, absent, teamID, ""); !errors.Is(err, ErrCourseNotSelected) {
		t.Fatalf("expected ErrCourseNotSelected, got %v", err)
	}

	if err := f.repo.Apply(ctx, rival, teamID, ""); !errors.Is(err, ErrAlreadyInTeam) {
		t.Fatalf("expected ErrAlreadyInTeam, got %v", err)
	}

	f.db.Exec(`UPDATE teams SET is_open = FALSE WHERE id = ?`, teamID)
	if err := f.repo.Apply(ctx, alice, teamID, ""); !errors.Is(err, ErrTeamClosed) {
		t.Fatalf("expected ErrTeamClosed, got %v", err)
	}
}

func TestDecision_AcceptAddsMemberAndWithdrawsOtherRequests(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	teamID := f.openTeam(t, owner, "OOOOOO")
	otherID := f.openTeam(t, rival, "RRRRRR")
	requestID := f.apply(t, alice, teamID)
	otherRequest := f.apply(t, alice, otherID)

	if err := f.repo.Accept(ctx, rival, requestID); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("another creator must not decide, got %v", err)
	}

	if err := f.repo.Accept(ctx, alice, requestID); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("applicant must not decide, got %v", err)
	}

	if err := f.repo.Accept(ctx, owner, requestID); err != nil {
		t.Fatal(err)
	}

	joined, err := f.teams.GetByUserCourse(ctx, alice, f.courseID)
	if err != nil || joined.ID != teamID || joined.MemberCount != 2 {
		t.Fatalf("applicant must join the team: %+v err=%v", joined, err)
	}

	if err := f.repo.Accept(ctx, rival, otherRequest); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("other requests must be withdrawn, got %v", err)
	}
}

func TestDecision_DeclineIsFinalAndCancelAllowsRetry(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	teamID := f.openTeam(t, owner, "OOOOOO")

	f.apply(t, bob, teamID)
	if err := f.repo.Cancel(ctx, bob, teamID); err != nil {
		t.Fatal(err)
	}
	f.apply(t, bob, teamID)

	if err := f.repo.Decline(ctx, owner, f.apply(t, alice, teamID)); err != nil {
		t.Fatal(err)
	}

	// Cancelling must not erase the decision.
	if err := f.repo.Cancel(ctx, alice, teamID); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Apply(ctx, alice, teamID, ""); !errors.Is(err, ErrRequestDeclined) {
		t.Fatalf("expected ErrRequestDeclined, got %v", err)
	}
}

func TestJoinByCode_WithdrawsPendingRequests(t *testing.T) {
	f := setup(t)
	teamID := f.openTeam(t, owner, "OOOOOO")
	f.openTeam(t, rival, "RRRRRR")
	requestID := f.apply(t, alice, teamID)
	f.fill(t, "RRRRRR", alice, 1)

	if err := f.repo.Accept(context.Background(), owner, requestID); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("expected ErrRequestNotFound, got %v", err)
	}
}

func TestAccept_ConcurrentRequestsNeverExceedTheLimit(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	teamID := f.openTeam(t, owner, "OOOOOO")
	f.fill(t, "OOOOOO", first, 3) // one seat left

	ids := []int64{f.apply(t, alice, teamID), f.apply(t, bob, teamID)}
	errs := make([]error, len(ids))

	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() { errs[i] = f.repo.Accept(ctx, owner, id) })
	}
	wg.Wait()

	accepted, full := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, ErrTeamFull):
			full++
		default:
			t.Fatalf("unexpected error %v", err)
		}
	}

	if accepted != 1 || full != 1 {
		t.Fatalf("expected one accept and one full, got %d and %d", accepted, full)
	}
}

func TestAccept_ConcurrentTeamsShareOneApplicant(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	creators := []int64{owner, rival}
	ids := []int64{
		f.apply(t, alice, f.openTeam(t, owner, "OOOOOO")),
		f.apply(t, alice, f.openTeam(t, rival, "RRRRRR")),
	}
	errs := make([]error, len(ids))

	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() { errs[i] = f.repo.Accept(ctx, creators[i], id) })
	}
	wg.Wait()

	accepted := 0
	for _, err := range errs {
		if err == nil {
			accepted++
		} else if !errors.Is(err, ErrApplicantTaken) && !errors.Is(err, ErrRequestNotFound) {
			t.Fatalf("unexpected error %v", err)
		}
	}

	if accepted != 1 {
		t.Fatalf("exactly one team must get the applicant, got %d", accepted)
	}
}

func TestRequests_RemovedWithEnrolmentAndAccount(t *testing.T) {
	f := setup(t)
	teamID := f.openTeam(t, owner, "OOOOOO")
	f.apply(t, alice, teamID)
	f.apply(t, bob, teamID)

	f.db.Exec(`DELETE FROM user_courses WHERE user_id = ?`, alice)
	f.db.Exec(`DELETE FROM users WHERE id = ?`, bob)

	var left int64
	f.db.Raw(`SELECT COUNT(*) FROM team_join_requests WHERE team_id = ?`, teamID).Scan(&left)
	if left != 0 {
		t.Fatalf("expected no requests, found %d", left)
	}
}

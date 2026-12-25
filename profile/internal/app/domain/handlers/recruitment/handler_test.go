package recruitment

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	headercontract "winx-profile/internal/app/core/contracts/microservices/header-contract"
	"winx-profile/internal/app/core/validation"
	service "winx-profile/internal/app/domain/services/recruitment"
	"winx-profile/internal/app/models/models"
	pkgvalidation "winx-profile/pkg/validation"

	"github.com/gin-gonic/gin"
)

type fakeService struct {
	service.Service
	err    error
	userID int64
}

func (f *fakeService) ListOpen(_ context.Context, userID, _, _, _ int64) ([]models.OpenTeam, error) {
	f.userID = userID
	return []models.OpenTeam{{ID: 1, Name: "Alpha", LookingFor: []string{}, MemberCount: 3}}, f.err
}

func (f *fakeService) Apply(_ context.Context, userID, _ int64, _ string) error {
	f.userID = userID
	return f.err
}

func serve(t *testing.T, svc service.Service, authenticated bool, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	v, err := pkgvalidation.New()
	if err != nil {
		t.Fatal(err)
	}

	h := NewHandler(svc, validation.NewBinder(v))
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if authenticated {
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), headercontract.AuthUserKey{}, headercontract.AuthUser{ID: 1}))
		}
	})
	r.GET("/open", h.ListOpen)
	r.POST("/requests", h.Apply)
	r.POST("/decision", h.Decide)

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	return rec
}

func TestHandler_ListOpen(t *testing.T) {
	svc := &fakeService{}

	if rec := serve(t, svc, false, http.MethodGet, "/open?course_id=1", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if rec := serve(t, svc, true, http.MethodGet, "/open", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}

	rec := serve(t, svc, true, http.MethodGet, "/open?course_id=1", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ready"`) {
		t.Fatalf("unexpected response %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "join_code") {
		t.Fatal("catalogue must not expose join codes")
	}
}

func TestHandler_ApplyAndDecideValidation(t *testing.T) {
	svc := &fakeService{}

	if rec := serve(t, svc, true, http.MethodPost, "/requests", `{"team_id":5,"message":"hi"}`); rec.Code != http.StatusCreated || svc.userID != 1 {
		t.Fatalf("unexpected response %d for user %d", rec.Code, svc.userID)
	}
	if rec := serve(t, svc, true, http.MethodPost, "/decision", `{"request_id":5,"decision":"maybe"}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}

func TestHandler_MapsServiceErrors(t *testing.T) {
	for err, want := range map[error]int{
		service.ErrCourseNotSelected: http.StatusForbidden,
		service.ErrNotCreator:        http.StatusForbidden,
		service.ErrTeamNotFound:      http.StatusNotFound,
		service.ErrRequestNotFound:   http.StatusNotFound,
		service.ErrAlreadyInTeam:     http.StatusConflict,
		service.ErrApplicantTaken:    http.StatusConflict,
		service.ErrTeamFull:          http.StatusConflict,
		service.ErrTeamClosed:        http.StatusConflict,
		service.ErrRequestDeclined:   http.StatusConflict,
		service.ErrInvalidInput:      http.StatusUnprocessableEntity,
		context.DeadlineExceeded:     http.StatusInternalServerError,
	} {
		if got, _ := failureResponse(err); got != want {
			t.Fatalf("%v: got %d, want %d", err, got, want)
		}
	}
}

package task

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	headercontract "winx-profile/internal/app/core/contracts/microservices/header-contract"
	"winx-profile/internal/app/core/validation"
	service "winx-profile/internal/app/domain/services/task"
	"winx-profile/internal/app/models/models"
	pkgvalidation "winx-profile/pkg/validation"

	"github.com/gin-gonic/gin"
)

type fakeService struct {
	service.Service
	err    error
	userID int64
}

func (f *fakeService) Create(_ context.Context, userID, _ int64, input service.Input) (models.TeamTask, error) {
	f.userID = userID
	return models.TeamTask{ID: 9, Title: input.Title, Status: "todo"}, f.err
}

func (f *fakeService) Update(_ context.Context, _, _, taskID int64, input service.Input) (models.TeamTask, error) {
	return models.TeamTask{ID: taskID, Title: input.Title, Status: input.Status}, f.err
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
	r.POST("/tasks", h.Store)
	r.PUT("/tasks", h.Update)

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	return rec
}

func TestHandler_StoreAndUpdate(t *testing.T) {
	svc := &fakeService{}

	if rec := serve(t, svc, false, http.MethodPost, "/tasks", `{"course_id":1,"title":"x"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if rec := serve(t, svc, true, http.MethodPost, "/tasks", `{"title":"x"}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
	if rec := serve(t, svc, true, http.MethodPost, "/tasks", `{"course_id":1,"title":"x","assignee_id":null}`); rec.Code != http.StatusCreated || svc.userID != 1 {
		t.Fatalf("unexpected response %d for user %d", rec.Code, svc.userID)
	}
	if rec := serve(t, svc, true, http.MethodPut, "/tasks", `{"course_id":1,"title":"x","status":"done"}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("update without id: expected 422, got %d", rec.Code)
	}

	rec := serve(t, svc, true, http.MethodPut, "/tasks", `{"course_id":1,"id":9,"title":"x","status":"done"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"id":9`) {
		t.Fatalf("unexpected response %d %s", rec.Code, rec.Body)
	}
}

func TestHandler_MapsServiceErrors(t *testing.T) {
	for err, want := range map[error]int{
		service.ErrTeamNotFound:      http.StatusNotFound,
		service.ErrNotFound:          http.StatusNotFound,
		service.ErrTooManyTasks:      http.StatusConflict,
		service.ErrAssigneeNotMember: http.StatusUnprocessableEntity,
		service.ErrInvalidInput:      http.StatusUnprocessableEntity,
		context.DeadlineExceeded:     http.StatusInternalServerError,
	} {
		if got, _ := failureResponse(err); got != want {
			t.Fatalf("%v: got %d, want %d", err, got, want)
		}
	}
}

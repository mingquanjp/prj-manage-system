package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/service/auth"
	ps "ai-staffing/internal/service/projectsetup"
)

type projectHTTPRepository struct {
	ps.Repository
	calls  int
	create ps.CreateCommand
}

func (s *projectHTTPRepository) Create(_ context.Context, c ps.CreateCommand) (ps.Info, error) {
	s.calls++
	s.create = c
	return ps.Info{Summary: ps.Summary{ID: 7, Code: c.Code}}, nil
}

func projectHTTPRouter(t *testing.T, actor *passwordChangeHTTPStub, repo ps.Repository) http.Handler {
	t.Helper()
	clock := csrfTestClock{time.Unix(1800000000, 0)}
	h, err := NewAuthRouter(fakeHealth{}, "prod", loginTestOrigin, AuthServices{Sessions: actor, Login: auth.NewLoginService(&loginHTTPRepo{}, clock, 8*time.Hour), PasswordChange: actor, Clock: clock, ProjectSetup: ps.NewService(repo)})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestProjectHTTPGatePrecedesParsingAndActorComesFromSession(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		roles      []string
		limited    bool
		edit       func(*http.Request)
		status     int
		code       string
	}{
		{"actor server", projectJSONCreate, []string{"ADMIN", "HR", "DIRECTOR"}, false, nil, 201, ""},
		{"role trước parse", `{`, []string{"ADMIN", "HR"}, false, nil, 403, "FORBIDDEN"},
		{"limited trước parse", `{`, []string{"DIRECTOR"}, true, nil, 403, "PASSWORD_CHANGE_REQUIRED"},
		{"Origin trước query", `{`, []string{"DIRECTOR"}, false, func(r *http.Request) { r.Header.Del("Origin"); r.URL.RawQuery = "unknown=1" }, 403, "FORBIDDEN"},
		{"CSRF trước parse", `{`, []string{"DIRECTOR"}, false, func(r *http.Request) { r.Header.Del(csrfHeaderName) }, 403, "FORBIDDEN"},
		{"phiên trước parse", `{`, []string{"DIRECTOR"}, false, func(r *http.Request) { r.Header.Del("Cookie") }, 401, "UNAUTHENTICATED"},
		{"query mutation", projectJSONCreate, []string{"DIRECTOR"}, false, func(r *http.Request) { r.URL.RawQuery = "page=1" }, 400, "VALIDATION_ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor := catalogHR()
			actor.principal.SystemRoles = tc.roles
			actor.principal.MustChangePassword = tc.limited
			repo := &projectHTTPRepository{}
			r := passwordChangeRequest("POST", "/api/projects", tc.body)
			if tc.edit != nil {
				tc.edit(r)
			}
			w := httptest.NewRecorder()
			projectHTTPRouter(t, actor, repo).ServeHTTP(w, r)
			assertCatalogHTTP(t, w, tc.status, tc.code)
			if tc.status == 201 {
				if repo.calls != 1 || repo.create.ActorID != 42 || repo.create.PMEmployeeID != 142 || repo.create.Code != "PST-01" {
					t.Fatal("sai nguồn actor/subject hoặc service không chuẩn hóa")
				}
			} else if repo.calls != 0 {
				t.Fatal("gate/parse sai vẫn gọi repository")
			}
		})
	}
}

func TestProjectHTTPErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{ps.ErrValidation, 400, "VALIDATION_ERROR"}, {ps.ErrUnauthenticated, 401, "UNAUTHENTICATED"},
		{ps.ErrPasswordChangeRequired, 403, "PASSWORD_CHANGE_REQUIRED"}, {ps.ErrForbidden, 403, "FORBIDDEN"}, {ps.ErrNotFound, 404, "NOT_FOUND"},
		{ps.ErrStale, 409, "STALE_DATA"}, {ps.ErrProjectNotEditable, 409, "PROJECT_NOT_EDITABLE"},
		{ps.ErrTargetIneligible, 409, "TARGET_INELIGIBLE"}, {ps.ErrResponsibilityConflict, 409, "RESPONSIBILITY_CONFLICT"},
		{ps.ErrProjectCodeConflict, 409, "PROJECT_CODE_CONFLICT"}, {ps.ErrGroupNameConflict, 409, "GROUP_NAME_CONFLICT"}, {ps.ErrTaskCodeConflict, 409, "TASK_CODE_CONFLICT"},
		{ps.ErrSpecFrozen, 409, "SPEC_FROZEN"}, {ps.ErrReferenceConflict, 409, "REFERENCE_CONFLICT"},
		{ps.ErrUnavailable, 503, "SERVICE_UNAVAILABLE"}, {ps.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"}, {ps.ErrPersistence, 500, "INTERNAL_ERROR"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/api/projects", nil)
			writeProjectError(w, r, fmt.Errorf("PRIVATE_MARKER: %w", tc.err))
			if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" {
				t.Fatal("status hoặc cache/cookie sai")
			}
			if !strings.Contains(w.Body.String(), `"code":"`+tc.code+`"`) || strings.Contains(w.Body.String(), "PRIVATE_MARKER") {
				t.Fatal("sai mã lỗi hoặc lộ lỗi thô")
			}
		})
	}
}

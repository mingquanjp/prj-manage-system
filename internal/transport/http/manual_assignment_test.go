package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/service/auth"
	ma "ai-staffing/internal/service/manualassignment"
)

type manualHTTPStartStub struct {
	calls int
	input ma.StartInput
}

func (s *manualHTTPStartStub) Start(_ context.Context, in ma.StartInput) (ma.StartResult, error) {
	s.calls++
	s.input = in
	return ma.StartResult{ProjectID: in.ProjectID, Status: "IN_PROGRESS", StartedAt: time.Unix(1800000000, 0)}, nil
}
func manualHTTPRouter(t *testing.T, actor *passwordChangeHTTPStub, start manualAssignmentStartUseCase) http.Handler {
	t.Helper()
	clock := csrfTestClock{time.Unix(1800000000, 0)}
	h, err := NewAuthRouter(fakeHealth{}, "prod", loginTestOrigin, AuthServices{Sessions: actor, Login: auth.NewLoginService(&loginHTTPRepo{}, clock, 8*time.Hour), PasswordChange: actor, Clock: clock, ManualAssignmentStart: start})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestManualAssignmentHTTPStartBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		edit       func(*http.Request)
		status     int
		code       string
	}{
		{"actor server", `{"expected_status":"PLANNING"}`, nil, 200, ""},
		{"body65536", `{"expected_status":"PLANNING"}` + strings.Repeat(" ", 65536-len(`{"expected_status":"PLANNING"}`)), nil, 200, ""},
		{"body65537", strings.Repeat(" ", 65537), nil, 413, "PAYLOAD_TOO_LARGE"},
		{"duplicate", `{"expected_status":"PLANNING","expected_status":"PLANNING"}`, nil, 400, "VALIDATION_ERROR"},
		{"extra", `{"expected_status":"PLANNING","actor_id":42}`, nil, 400, "VALIDATION_ERROR"},
		{"null", `{"expected_status":null}`, nil, 400, "VALIDATION_ERROR"},
		{"unicode", `{"expected_status":"\ud800"}`, nil, 400, "VALIDATION_ERROR"},
		{"nul", `{"expected_status":"\u0000"}`, nil, 400, "VALIDATION_ERROR"},
		{"bad utf8", string([]byte{'{', '"', 255, '"', ':', '1', '}'}), nil, 400, "VALIDATION_ERROR"},
		{"trailing", `{"expected_status":"PLANNING"} {}`, nil, 400, "VALIDATION_ERROR"},
		{"media", `{}`, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"encoding", `{}`, func(r *http.Request) { r.Header.Set("Content-Encoding", "gzip") }, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"origin", `{`, func(r *http.Request) { r.Header.Del("Origin") }, 403, "FORBIDDEN"},
		{"csrf", `{`, func(r *http.Request) { r.Header.Del(csrfHeaderName) }, 403, "FORBIDDEN"},
		{"session", `{`, func(r *http.Request) { r.Header.Del("Cookie") }, 401, "UNAUTHENTICATED"},
		{"query", `{}`, func(r *http.Request) { r.URL.RawQuery = "page=1" }, 400, "VALIDATION_ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &manualHTTPStartStub{}
			r := passwordChangeRequest("POST", "/api/projects/7/start", tc.body)
			r.ContentLength = -1
			if tc.edit != nil {
				tc.edit(r)
			}
			w := httptest.NewRecorder()
			manualHTTPRouter(t, catalogHR(), repo).ServeHTTP(w, r)
			assertCatalogHTTP(t, w, tc.status, tc.code)
			if tc.status == 200 {
				if repo.calls != 1 || repo.input.ActorID != 42 || repo.input.ProjectID != 7 {
					t.Fatal("sai actor hoặc project")
				}
				var fields map[string]json.RawMessage
				if json.Unmarshal(w.Body.Bytes(), &fields) != nil || len(fields) != 3 || fields["started_at"] == nil || fields["project_id"] == nil {
					t.Fatal("DTO Start sai canonical")
				}
			} else if repo.calls != 0 {
				t.Fatal("input bị từ chối vẫn gọi use case")
			}
		})
	}
	actor := catalogHR()
	actor.principal.MustChangePassword = true
	repo := &manualHTTPStartStub{}
	w := httptest.NewRecorder()
	manualHTTPRouter(t, actor, repo).ServeHTTP(w, passwordChangeRequest("POST", "/api/projects/7/start", "{"))
	assertCatalogHTTP(t, w, 403, "PASSWORD_CHANGE_REQUIRED")
	if repo.calls != 0 {
		t.Fatal("limited vẫn gọi service")
	}
}

func TestManualAssignmentHTTPQueryStrict(t *testing.T) {
	for _, tc := range []struct{ kind, raw string }{
		{"directory", "page=0"}, {"directory", "page=2147483648"}, {"directory", "page_size=101"}, {"directory", "page=1&page=2"}, {"directory", "actor_id=42"}, {"directory", "min_level="}, {"directory", "q=%ff"}, {"directory", "q=%00"}, {"candidates", "employee_id=5&page=2"}, {"detail", "q=x"}, {"my-tasks", "employee_id=42"}, {"my-tasks", "status="}, {"item", "page=1"},
	} {
		if _, err := parseManualAssignmentQuery(tc.raw, tc.kind); !errors.Is(err, ma.ErrValidation) {
			t.Errorf("accepted %s %s", tc.kind, tc.raw)
		}
	}
	q, err := parseManualAssignmentQuery("q=%25%5F&skill_id=7&min_years=0&min_level=BASIC", "directory")
	if err != nil || q.MinYears == nil || *q.MinYears != "0" || q.Search != "%_" {
		t.Fatal("sai literal/decimal")
	}
}

func TestManualAssignmentHTTPBatchStrict(t *testing.T) {
	row := `{"task_id":1,"employee_id":2,"spec_fingerprint":"` + strings.Repeat("a", 64) + `","skill_fingerprint":"` + strings.Repeat("b", 64) + `"}`
	for _, body := range []string{`null`, `{"items":null}`, `{"items":[]}`, `{"items":[` + row + `],"status":"ASSIGNED"}`, `{"items":[` + strings.Replace(row, `"task_id":1`, `"task_id":1,"task_id":2`, 1) + `]}`, `{"items":[` + strings.Replace(row, `"employee_id":2`, `"employee_id":null`, 1) + `]}`, `{"items":[` + strings.Replace(row, `"employee_id":2`, `"employee_id":2,"actor_id":42`, 1) + `]}`, `{"items":[` + strings.Repeat(row+",", 20) + row + `]}`} {
		if _, err := decodeManualAssignmentBatch([]byte(body)); !errors.Is(err, ma.ErrValidation) {
			t.Fatal("accepted malformed batch")
		}
	}
	items, err := decodeManualAssignmentBatch([]byte(`{"items":[` + strings.TrimSuffix(row, "}") + `,"adjust_reason":null}]}`))
	if err != nil || len(items) != 1 || items[0].AdjustReason != nil {
		t.Fatal("null reason khác chuỗi")
	}
}

func TestManualAssignmentHTTPErrorCodes(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{ma.ErrValidation, 400, "VALIDATION_ERROR"}, {ma.ErrUnauthenticated, 401, "UNAUTHENTICATED"}, {ma.ErrPasswordChangeRequired, 403, "PASSWORD_CHANGE_REQUIRED"}, {ma.ErrForbidden, 403, "FORBIDDEN"}, {ma.ErrNotFound, 404, "NOT_FOUND"}, {ma.ErrResultNotFound, 404, "RESULT_NOT_FOUND"},
		{ma.ErrTaskAlreadyAssigned, 409, "TASK_ALREADY_ASSIGNED"}, {ma.ErrTaskNotAssignable, 409, "TASK_NOT_ASSIGNABLE"}, {ma.ErrProjectNotEditable, 409, "PROJECT_NOT_EDITABLE"}, {ma.ErrProjectAlreadyStarted, 409, "PROJECT_ALREADY_STARTED"}, {ma.ErrNoAssignedTasks, 409, "NO_ASSIGNED_TASKS"}, {ma.ErrSpecFrozen, 409, "SPEC_FROZEN"}, {ma.ErrStale, 409, "STALE_DATA"}, {ma.ErrTargetIneligible, 409, "TARGET_INELIGIBLE"}, {ma.ErrOverrideRequired, 409, "OVERRIDE_REASON_REQUIRED"}, {ma.ErrReferenceConflict, 409, "REFERENCE_CONFLICT"}, {ma.ErrKeyReused, 409, "IDEMPOTENCY_CONFLICT"}, {ma.ErrKeyExpired, 409, "IDEMPOTENCY_KEY_EXPIRED"}, {ma.ErrUnavailable, 503, "SERVICE_UNAVAILABLE"}, {ma.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"}, {ma.ErrPersistence, 500, "INTERNAL_ERROR"},
	} {
		w := httptest.NewRecorder()
		writeManualAssignmentError(w, httptest.NewRequest("GET", "/", nil), fmt.Errorf("PRIVATE_MARKER: %w", tc.err))
		var envelope authErrorResponse
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" || json.Unmarshal(w.Body.Bytes(), &envelope) != nil || envelope.Code != tc.code || envelope.Message == "" {
			t.Fatalf("mapping %s sai: %d %s", tc.code, w.Code, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "PRIVATE_MARKER") {
			t.Fatal("lộ lỗi nội bộ")
		}
	}
	batch := &ma.BatchError{Cause: ma.ErrStale, Items: []ma.ErrorItem{{Index: 1, TaskID: 3, Code: "STALE_DATA"}}}
	w := httptest.NewRecorder()
	writeManualAssignmentError(w, httptest.NewRequest("GET", "/", nil), batch)
	var out manualErrorResponse
	if json.Unmarshal(w.Body.Bytes(), &out) != nil || len(out.Items) != 1 || out.Items[0].Index != 1 || out.Items[0].TaskID != 3 {
		t.Fatal("mất index request gốc")
	}
	batch.Cause = ma.ErrNotFound
	w = httptest.NewRecorder()
	writeManualAssignmentError(w, httptest.NewRequest("GET", "/", nil), batch)
	if strings.Contains(w.Body.String(), `"items"`) {
		t.Fatal("lộ lỗi dòng ngoài quyền")
	}
}

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/service/auth"
	te "ai-staffing/internal/service/taskexecution"
)

type taskHTTPStub struct {
	calls      int
	actor, id  int
	replay     bool
	err        error
	transition te.TransitionInput
}

func (s *taskHTTPStub) record(actor, id int) error {
	s.calls++
	s.actor = actor
	s.id = id
	return s.err
}
func (s *taskHTTPStub) Start(_ context.Context, in te.TransitionInput) (te.TransitionResult, error) {
	s.transition = in
	return te.TransitionResult{TaskID: in.TaskID, AssignmentID: in.ExpectedAssignmentID, TaskStatus: "IN_PROGRESS", StatusHistoryID: 9, OccurredAt: time.Unix(1800000000, 0)}, s.record(in.ActorID, in.TaskID)
}
func (s *taskHTTPStub) Pause(c context.Context, in te.TransitionInput) (te.TransitionResult, error) {
	return s.Start(c, in)
}
func (s *taskHTTPStub) Resume(c context.Context, in te.TransitionInput) (te.TransitionResult, error) {
	return s.Start(c, in)
}
func (s *taskHTTPStub) Execution(_ context.Context, q te.OwnTaskQuery) (te.Execution, error) {
	return te.Execution{}, s.record(q.ActorID, q.TaskID)
}
func (s *taskHTTPStub) ListContributions(_ context.Context, q te.ContributionQuery) (te.ContributionPage, error) {
	return te.ContributionPage{Items: []te.ContributionRow{}, Page: q.Page, PageSize: q.PageSize}, s.record(q.ActorID, q.TaskID)
}
func (s *taskHTTPStub) Contribution(_ context.Context, q te.ContributionDetailQuery) (te.ContributionDetail, error) {
	return te.ContributionDetail{}, s.record(q.ActorID, q.AssignmentID)
}
func (s *taskHTTPStub) Submit(_ context.Context, q te.SubmitInput) (te.SubmitOutcome, error) {
	return te.SubmitOutcome{IdempotentReplay: s.replay}, s.record(q.ActorID, q.TaskID)
}
func (s *taskHTTPStub) Lookup(_ context.Context, q te.LookupInput) (te.Receipt, error) {
	return te.Receipt{}, s.record(q.ActorID, q.TaskID)
}
func (s *taskHTTPStub) ListSubmissions(_ context.Context, q te.SubmissionQuery) (te.SubmissionPage, error) {
	return te.SubmissionPage{Items: []te.SubmissionRow{}, Page: q.Page, PageSize: q.PageSize}, s.record(q.ActorID, q.TaskID)
}
func (s *taskHTTPStub) Submission(_ context.Context, q te.SubmissionDetailQuery) (te.SubmissionDetail, error) {
	return te.SubmissionDetail{}, s.record(q.ActorID, q.SubmissionID)
}
func (s *taskHTTPStub) Accept(_ context.Context, q te.AcceptInput) (te.DecisionResult, error) {
	return te.DecisionResult{}, s.record(q.ActorID, q.SubmissionID)
}
func (s *taskHTTPStub) RequestChanges(_ context.Context, q te.RequestChangesInput) (te.DecisionResult, error) {
	return te.DecisionResult{}, s.record(q.ActorID, q.SubmissionID)
}
func (s *taskHTTPStub) ListReviews(_ context.Context, q te.ReviewQueueQuery) (te.ReviewQueuePage, error) {
	return te.ReviewQueuePage{Items: []te.ReviewQueueRow{}, Page: q.Page, PageSize: q.PageSize}, s.record(q.ActorID, q.ProjectID)
}

func taskHTTPServices(s *taskHTTPStub) AuthServices {
	return AuthServices{TaskTransitions: s, TaskExecutionReads: s, TaskSubmissions: s, TaskSubmissionReads: s, TaskDecisions: s, TaskReviews: s}
}
func taskHTTPRouter(t *testing.T, actor *passwordChangeHTTPStub, s AuthServices) http.Handler {
	t.Helper()
	clock := csrfTestClock{time.Unix(1800000000, 0)}
	s.Sessions = actor
	s.PasswordChange = actor
	s.Login = auth.NewLoginService(&loginHTTPRepo{}, clock, 8*time.Hour)
	s.Clock = clock
	h, err := NewAuthRouter(fakeHealth{}, "prod", loginTestOrigin, s)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

const taskHTTPExpected = `{"expected_assignment_id":4,"expected_status_history_id":8}`
const taskHTTPSubmit = `{"expected_assignment_id":4,"expected_status_history_id":8,"result_summary":"Kết quả tổng hợp","evidence_links":[]}`
const taskHTTPKey = "12345678-1234-4234-8234-123456789abc"

func TestTaskExecutionHTTPRoutesAndProjection(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/api/my-tasks/7/execution", "", 200},
		{"POST", "/api/my-tasks/7/start", taskHTTPExpected, 200},
		{"POST", "/api/my-tasks/7/pause", strings.TrimSuffix(taskHTTPExpected, "}") + `,"reason":"Chờ làm rõ"}`, 200},
		{"POST", "/api/my-tasks/7/resume", taskHTTPExpected, 200},
		{"POST", "/api/my-tasks/7/submissions", taskHTTPSubmit, 201},
		{"POST", "/api/my-tasks/7/submission-result", `{"idempotency_key":"` + taskHTTPKey + `"}`, 200},
		{"GET", "/api/my-contributions", "", 200},
		{"GET", "/api/my-contributions/7", "", 200},
		{"GET", "/api/tasks/7/submissions", "", 200},
		{"GET", "/api/task-submissions/7", "", 200},
		{"GET", "/api/projects/7/task-reviews", "", 200},
		{"POST", "/api/task-submissions/7/accept", `{}`, 200},
		{"POST", "/api/task-submissions/7/request-changes", `{"reason":"Bổ sung kiểm thử"}`, 200},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			stub := &taskHTTPStub{}
			r := passwordChangeRequest(tc.method, tc.path, tc.body)
			r.Header.Set("Idempotency-Key", taskHTTPKey)
			w := httptest.NewRecorder()
			taskHTTPRouter(t, catalogHR(), taskHTTPServices(stub)).ServeHTTP(w, r)
			assertCatalogHTTP(t, w, tc.status, "")
			if stub.calls != 1 || stub.actor != 42 || (tc.path != "/api/my-contributions" && stub.id != 7) {
				t.Fatalf("Sai route/actor: %+v", stub)
			}
			if w.Header().Get("Cache-Control") != "no-store" || len(w.Header().Values("Set-Cookie")) != 0 {
				t.Fatal("Sai cache/cookie")
			}
			if strings.HasSuffix(tc.path, "/start") {
				var fields map[string]json.RawMessage
				if json.Unmarshal(w.Body.Bytes(), &fields) != nil || len(fields) != 5 || fields["status_history_id"] == nil {
					t.Fatal("DTO transition sai canonical")
				}
				if stub.transition.ExpectedAssignmentID != 4 || stub.transition.ExpectedStatusHistoryID != 8 {
					t.Fatal("Mất bản đã đọc")
				}
			}
		})
	}
	for _, replay := range []bool{false, true} {
		stub := &taskHTTPStub{replay: replay}
		r := passwordChangeRequest("POST", "/api/my-tasks/7/submissions", taskHTTPSubmit)
		r.Header.Set("Idempotency-Key", taskHTTPKey)
		w := httptest.NewRecorder()
		taskHTTPRouter(t, catalogHR(), taskHTTPServices(stub)).ServeHTTP(w, r)
		want := 201
		if replay {
			want = 200
		}
		assertCatalogHTTP(t, w, want, "")
	}
}
func TestTaskExecutionHTTPBodySecurity(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		edit       func(*http.Request)
		status     int
		code       string
	}{
		{"boundary65536", taskHTTPExpected + strings.Repeat(" ", 65536-len(taskHTTPExpected)), nil, 200, ""},
		{"boundary65537", strings.Repeat(" ", 65537), nil, 413, "PAYLOAD_TOO_LARGE"},
		{"invalidwithinlimit", strings.Repeat(" ", 65536), nil, 400, "VALIDATION_ERROR"},
		{"duplicate", `{"expected_assignment_id":4,"expected_assignment_id":4,"expected_status_history_id":8}`, nil, 400, "VALIDATION_ERROR"},
		{"escapedduplicate", `{"expected_assignment_id":4,"expected_assignment_i\u0064":4,"expected_status_history_id":8}`, nil, 400, "VALIDATION_ERROR"},
		{"unknown", `{"expected_assignment_id":4,"expected_status_history_id":8,"actor_id":42}`, nil, 400, "VALIDATION_ERROR"},
		{"missing", `{"expected_assignment_id":4}`, nil, 400, "VALIDATION_ERROR"},
		{"null", `{"expected_assignment_id":null,"expected_status_history_id":8}`, nil, 400, "VALIDATION_ERROR"},
		{"decimal", `{"expected_assignment_id":4.0,"expected_status_history_id":8}`, nil, 400, "VALIDATION_ERROR"},
		{"surrogate", `{"expected_assignment_id":4,"expected_status_history_id":8,"\ud800":0}`, nil, 400, "VALIDATION_ERROR"},
		{"nul", `{"expected_assignment_id":4,"expected_status_history_id":8,"\u0000":0}`, nil, 400, "VALIDATION_ERROR"},
		{"trailing", taskHTTPExpected + `{}`, nil, 400, "VALIDATION_ERROR"},
		{"array", `[]`, nil, 400, "VALIDATION_ERROR"},
		{"media", `{}`, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"encoding", `{}`, func(r *http.Request) { r.Header.Set("Content-Encoding", "gzip") }, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"origin", `{`, func(r *http.Request) { r.Header.Del("Origin") }, 403, "FORBIDDEN"},
		{"csrf", `{`, func(r *http.Request) { r.Header.Del(csrfHeaderName) }, 403, "FORBIDDEN"},
		{"session", `{`, func(r *http.Request) { r.Header.Del("Cookie") }, 401, "UNAUTHENTICATED"},
		{"query", taskHTTPExpected, func(r *http.Request) { r.URL.RawQuery = "page=1" }, 400, "VALIDATION_ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &taskHTTPStub{}
			r := passwordChangeRequest("POST", "/api/my-tasks/7/start", tc.body)
			r.ContentLength = -1
			if tc.edit != nil {
				tc.edit(r)
			}
			w := httptest.NewRecorder()
			taskHTTPRouter(t, catalogHR(), taskHTTPServices(stub)).ServeHTTP(w, r)
			assertCatalogHTTP(t, w, tc.status, tc.code)
			if tc.status != 200 && stub.calls != 0 {
				t.Fatal("Input sai vẫn gọi use case")
			}
		})
	}
	actor := catalogHR()
	actor.principal.MustChangePassword = true
	stub := &taskHTTPStub{}
	w := httptest.NewRecorder()
	taskHTTPRouter(t, actor, taskHTTPServices(stub)).ServeHTTP(w, passwordChangeRequest("POST", "/api/my-tasks/7/start", `{`))
	assertCatalogHTTP(t, w, 403, "PASSWORD_CHANGE_REQUIRED")
	if stub.calls != 0 {
		t.Fatal("limited gọi use case")
	}
}
func TestTaskExecutionJSONShapesAndQuery(t *testing.T) {
	for _, tc := range []struct{ op, body string }{
		{"start", `{"expected_assignment_id":4,"expected_status_history_id":8,"reason":"x"}`},
		{"pause", taskHTTPExpected}, {"submit", `{"expected_assignment_id":4,"expected_status_history_id":8,"result_summary":"x","evidence_links":null}`},
		{"submit", `{"expected_assignment_id":4,"expected_status_history_id":8,"result_summary":"x","evidence_links":[null]}`},
		{"accept", `{"reason":"x"}`}, {"accept", `{"comment":false}`}, {"request-changes", `{"reason":null}`}, {"lookup", `{"idempotency_key":null}`},
	} {
		if _, err := decodeTaskExecutionBody([]byte(tc.body), tc.op); !errors.Is(err, te.ErrValidation) {
			t.Fatalf("Nhận JSON sai %s %s", tc.op, tc.body)
		}
	}
	for _, tc := range []struct{ op, raw string }{{"execution", "page=1"}, {"submissions", "q=x"}, {"reviews", "page=1&page=2"}, {"reviews", "page=01"}, {"reviews", "page_size=101"}, {"contributions", "employee_id=42"}, {"contributions", "task_id=0"}, {"reviews", "q=%zz"}} {
		if _, err := parseTaskExecutionQuery(tc.raw, tc.op); !errors.Is(err, te.ErrValidation) {
			t.Fatalf("Nhận query sai %+v", tc)
		}
	}
	q, err := parseTaskExecutionQuery("q=%25_&page=2&task_id=7", "reviews")
	if err != nil || q.Search != "%_" || q.TaskID != 7 || q.Page != 2 {
		t.Fatal("Sai query literal")
	}
}
func TestTaskExecutionHTTPKey(t *testing.T) {
	for _, keys := range [][]string{nil, {strings.ToUpper(taskHTTPKey)}, {"g" + taskHTTPKey[1:]}, {taskHTTPKey, taskHTTPKey}, {" " + taskHTTPKey}, {strings.Replace(taskHTTPKey, "-4234-", "-1234-", 1)}} {
		stub := &taskHTTPStub{}
		r := passwordChangeRequest("POST", "/api/my-tasks/7/submissions", taskHTTPSubmit)
		for _, key := range keys {
			r.Header.Add("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		taskHTTPRouter(t, catalogHR(), taskHTTPServices(stub)).ServeHTTP(w, r)
		assertCatalogHTTP(t, w, 400, "VALIDATION_ERROR")
		if stub.calls != 0 {
			t.Fatal("Key sai vẫn gọi service")
		}
	}
}
func TestTaskExecutionHTTPErrorAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{te.ErrValidation, 400, "VALIDATION_ERROR"}, {te.ErrUnauthenticated, 401, "UNAUTHENTICATED"}, {te.ErrPasswordChangeRequired, 403, "PASSWORD_CHANGE_REQUIRED"}, {te.ErrForbidden, 403, "FORBIDDEN"}, {te.ErrNotFound, 404, "NOT_FOUND"},
		{te.ErrStaleTask, 409, "STALE_TASK"}, {te.ErrInvalidTaskState, 409, "INVALID_TASK_STATE"}, {te.ErrInvalidProjectState, 409, "INVALID_PROJECT_STATE"}, {te.ErrReferenceConflict, 409, "REFERENCE_CONFLICT"}, {te.ErrStaleSubmission, 409, "STALE_SUBMISSION"}, {te.ErrAlreadyReviewed, 409, "SUBMISSION_ALREADY_REVIEWED"}, {te.ErrKeyReused, 409, "IDEMPOTENCY_CONFLICT"}, {te.ErrKeyExpired, 409, "IDEMPOTENCY_KEY_EXPIRED"}, {te.ErrResultNotFound, 409, "RESULT_NOT_FOUND"},
		{te.ErrUnavailable, 503, "SERVICE_UNAVAILABLE"}, {context.DeadlineExceeded, 503, "SERVICE_UNAVAILABLE"}, {te.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"}, {te.ErrPersistence, 500, "INTERNAL_ERROR"},
		{errors.Join(te.ErrUnavailable, context.Canceled), 503, "SERVICE_UNAVAILABLE"}, {errors.Join(te.ErrCommitUnknown, te.ErrUnavailable, context.Canceled), 503, "COMMIT_OUTCOME_UNKNOWN"},
	} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		w := httptest.NewRecorder()
		writeTaskExecutionError(w, httptest.NewRequest("GET", "/", nil).WithContext(ctx), tc.err)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), `"code":"`+tc.code+`"`) {
			t.Fatalf("Mapper %v: %d %s", tc.err, w.Code, w.Body.String())
		}
	}
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	defer slog.SetDefault(old)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Fatal("Hủy thuần không ngắt response")
		}
		if strings.Contains(logs.String(), "ERROR") {
			t.Fatal("Hủy thuần ghi ERROR")
		}
	}()
	writeTaskExecutionError(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil).WithContext(ctx), context.Canceled)
}

func TestTaskExecutionPartialServices(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		services   AuthServices
	}{
		{"execution", "/api/my-tasks/7/execution", AuthServices{TaskExecutionReads: &taskHTTPStub{}}},
		{"reviews", "/api/projects/7/task-reviews", AuthServices{TaskReviews: &taskHTTPStub{}}},
		{"submissions", "/api/tasks/7/submissions", AuthServices{TaskSubmissionReads: &taskHTTPStub{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			taskHTTPRouter(t, catalogHR(), tc.services).ServeHTTP(w, passwordChangeRequest("GET", tc.path, ""))
			assertCatalogHTTP(t, w, 200, "")
		})
	}
}

func TestTaskExecutionProjectionKeysMatchCanonical(t *testing.T) {
	// So tập khóa lồng nhau để projection service không vô tình mở thêm trường HTTP.
	var spec struct {
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}
	raw, err := os.ReadFile("../../../docs/api/task-execution.openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"Execution", te.Execution{Spec: te.Spec{Requirements: []te.Requirement{{}}}, AllowedActions: []string{}}},
		{"ContributionPage", te.ContributionPage{Items: []te.ContributionRow{{}}}},
		{"ContributionDetail", te.ContributionDetail{Spec: te.Spec{Requirements: []te.Requirement{{}}}}},
		{"SubmissionPage", te.SubmissionPage{Items: []te.SubmissionRow{{Review: &te.Review{}}}}},
		{"SubmissionDetail", te.SubmissionDetail{Spec: te.Spec{Requirements: []te.Requirement{{}}}, EvidenceLinks: []string{}, LogSnapshot: te.LogSnapshot{Logs: []te.LogEntry{{}}}, Review: &te.Review{}}},
		{"ReviewQueuePage", te.ReviewQueuePage{Items: []te.ReviewQueueRow{{}}}},
		{"TransitionResult", te.TransitionResult{}}, {"SubmitOutcome", te.SubmitOutcome{}}, {"Receipt", te.Receipt{}}, {"DecisionResult", te.DecisionResult{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, e := json.Marshal(tc.value)
			if e != nil {
				t.Fatal(e)
			}
			var value any
			if e = json.Unmarshal(body, &value); e != nil {
				t.Fatal(e)
			}
			assertTaskProjectionKeys(t, spec.Components.Schemas, spec.Components.Schemas[tc.name], value)
		})
	}
}

func assertTaskProjectionKeys(t *testing.T, schemas map[string]json.RawMessage, raw json.RawMessage, value any) {
	t.Helper()
	if value == nil {
		return
	}
	var schema struct {
		Ref        string                     `json:"$ref"`
		Properties map[string]json.RawMessage `json:"properties"`
		Items      json.RawMessage            `json:"items"`
		OneOf      []json.RawMessage          `json:"oneOf"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	if schema.Ref != "" {
		assertTaskProjectionKeys(t, schemas, schemas[strings.TrimPrefix(schema.Ref, "#/components/schemas/")], value)
		return
	}
	if len(schema.OneOf) > 0 {
		assertTaskProjectionKeys(t, schemas, schema.OneOf[0], value)
		return
	}
	switch value := value.(type) {
	case map[string]any:
		if len(value) != len(schema.Properties) {
			t.Fatalf("Projection có tập khóa khác canonical: %v, muốn %s", value, raw)
		}
		for key, child := range value {
			property, exists := schema.Properties[key]
			if !exists {
				t.Fatalf("Trường ngoài allowlist: %s", key)
			}
			assertTaskProjectionKeys(t, schemas, property, child)
		}
	case []any:
		for _, child := range value {
			assertTaskProjectionKeys(t, schemas, schema.Items, child)
		}
	}
}

package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/service/auth"
	sc "ai-staffing/internal/service/skillchange"
	"github.com/go-chi/chi/v5/middleware"
)

const skillHTTPKey = "abcdef01-2345-4678-9abc-0123456789ab"
const skillHTTPSubmit = `{"skill_id":9,"expected_before_values":null,"proposed_values":{"proficiency_level":"BASIC","years_experience":null,"note":null},"explanation":"Giải trình"}`
const skillHTTPDecision = `{"expected_request_version":1,"reason":"Lý do","expert_opinion":null}`

type skillHTTPStub struct {
	calls    int
	err      error
	submit   sc.SubmitInput
	decision sc.DecisionInput
	query    sc.ListQuery
	official sc.OfficialQuery
	read     sc.DetailQuery
}

func skillHTTPDetail() sc.Detail {
	return sc.Detail{
		Summary: sc.Summary{
			RequestID: 7,
			Employee:  sc.Employee{ID: 142, Code: "EMP000142", Fullname: "Nhân viên tổng hợp", Position: sc.Category{ID: 1, Name: "Vị trí"}},
			Skill:     sc.Skill{ID: 9, Name: "Go", Category: sc.Category{ID: 2, Name: "Backend"}},
			Operation: "ADD", Source: "MANUAL", Status: "PENDING", Version: 1,
			RequestedAt: time.Unix(1800000000, 0).UTC(),
		},
		Proposed: sc.Values{Level: "BASIC"}, Explanation: "Giải trình", RequestedBy: 42,
	}
}
func (s *skillHTTPStub) Submit(_ context.Context, in sc.SubmitInput) (sc.Detail, error) {
	s.calls++
	s.submit = in
	return skillHTTPDetail(), s.err
}
func (s *skillHTTPStub) Approve(_ context.Context, in sc.DecisionInput) (sc.Detail, error) {
	s.calls++
	s.decision = in
	return skillHTTPDetail(), s.err
}
func (s *skillHTTPStub) Reject(_ context.Context, in sc.DecisionInput) (sc.Detail, error) {
	s.calls++
	s.decision = in
	return skillHTTPDetail(), s.err
}
func (s *skillHTTPStub) Read(_ context.Context, q sc.DetailQuery) (sc.Detail, error) {
	s.calls++
	s.read = q
	return skillHTTPDetail(), s.err
}
func (s *skillHTTPStub) List(_ context.Context, q sc.ListQuery) (sc.Page, error) {
	s.calls++
	s.query = q
	return sc.Page{Items: []sc.Summary{skillHTTPDetail().Summary}, Page: q.Page, PageSize: q.PageSize, Total: 1}, s.err
}
func (s *skillHTTPStub) Official(_ context.Context, q sc.OfficialQuery) (sc.OfficialPage, error) {
	s.calls++
	s.official = q
	return sc.OfficialPage{Items: []sc.Official{}, EmployeeID: q.EmployeeID, Page: q.Page, PageSize: q.PageSize}, s.err
}
func skillHTTPRouter(t *testing.T, actor *passwordChangeHTTPStub, s *skillHTTPStub) http.Handler {
	t.Helper()
	clock := csrfTestClock{time.Unix(1800000000, 0)}
	h, err := NewAuthRouter(fakeHealth{}, "prod", loginTestOrigin, AuthServices{Sessions: actor, Login: auth.NewLoginService(&loginHTTPRepo{}, clock, 8*time.Hour), PasswordChange: actor, Clock: clock, SkillChanges: s})
	if err != nil {
		t.Fatal(err)
	}
	return h
}
func skillHTTPRequest(method, path, body string) *http.Request {
	r := passwordChangeRequest(method, path, body)
	r.Header.Set("Idempotency-Key", skillHTTPKey)
	return r
}
func TestSkillChangeStrictSubmit(t *testing.T) {
	padded := skillHTTPSubmit + strings.Repeat(" ", 65536-len(skillHTTPSubmit))
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"valid", skillHTTPSubmit, 201}, {"65536", padded, 201}, {"65537", padded + " ", 413},
		{"empty", "", 400}, {"null", "null", 400}, {"trailing", skillHTTPSubmit + "{}", 400},
		{"unknown", strings.TrimSuffix(skillHTTPSubmit, "}") + `,"actor_id":1}`, 400},
		{"duplicate", strings.TrimSuffix(skillHTTPSubmit, "}") + `,"skill_id":10}`, 400},
		{"nested duplicate", strings.Replace(skillHTTPSubmit, `"note":null`, `"note":null,"note":"x"`, 1), 400},
		{"escaped duplicate", strings.Replace(skillHTTPSubmit, `"note":null`, `"note":null,"n\u006fte":"x"`, 1), 400},
		{"missing before", strings.Replace(skillHTTPSubmit, `"expected_before_values":null,`, "", 1), 400},
		{"missing proposed note", strings.Replace(skillHTTPSubmit, `,"note":null`, "", 1), 400},
		{"number years", strings.Replace(skillHTTPSubmit, `"years_experience":null`, `"years_experience":0`, 1), 400},
		{"level null", strings.Replace(skillHTTPSubmit, `"BASIC"`, `null`, 1), 400},
		{"null explanation", strings.Replace(skillHTTPSubmit, `"Giải trình"`, `null`, 1), 400},
		{"surrogate", strings.Replace(skillHTTPSubmit, `"Giải trình"`, `"\ud800"`, 1), 400},
		{"NUL", strings.Replace(skillHTTPSubmit, `"Giải trình"`, `"x\u0000"`, 1), 400},
		{"UTF8", strings.Replace(skillHTTPSubmit, "Giải trình", string([]byte{255}), 1), 400},
		{"unicode", strings.Replace(skillHTTPSubmit, `"Giải trình"`, `"\ud83d\ude00"`, 1), 201},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &skillHTTPStub{}
			w := httptest.NewRecorder()
			r := skillHTTPRequest("POST", "/api/employees/142/skill-change-requests", tc.body)
			if r.ContentLength != -1 {
				t.Fatal("cần đọc byte không Content-Length")
			}
			skillHTTPRouter(t, catalogHR(), s).ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d", w.Code, tc.status)
			}
			if tc.status == 201 {
				if s.calls != 1 || s.submit.ActorID != 42 || s.submit.EmployeeID != 142 || s.submit.Key != skillHTTPKey {
					t.Fatal("Sai nguồn actor/resource/key")
				}
			} else if s.calls != 0 {
				t.Fatal("Input sai gọi service")
			}
			if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" {
				t.Fatal("Sai response headers")
			}
		})
	}
}
func TestSkillChangeDecisionJSON(t *testing.T) {
	for _, body := range []string{"{}", "null", `{"expected_request_version":null,"reason":"x"}`, `{"expected_request_version":1,"reason":null}`, `{"expected_request_version":1,"reason":"x","reason":"y"}`, `{"expected_request_version":1,"reason":"x","proposed_values":{}}`, skillHTTPDecision + "{}"} {
		if _, err := decodeSkillDecision([]byte(body)); !errors.Is(err, sc.ErrValidation) {
			t.Fatal("Decision sai được nhận")
		}
	}
	in, err := decodeSkillDecision([]byte(skillHTTPDecision))
	if err != nil || in.ExpectedVersion != 1 || in.Reason != "Lý do" || in.ExpertOpinion != nil {
		t.Fatal("Sai decision input")
	}
}
func TestSkillChangeQueryAllowlist(t *testing.T) {
	for _, tc := range []struct{ op, raw string }{
		{"official", "scope=review"}, {"official", "employee_id=1"}, {"read", "status=PENDING"}, {"submit", "page=1"}, {"approve", "scope=review"},
		{"list", "page=1&page=2"}, {"list", "page_size=101"}, {"list", "scope=HR"}, {"list", "status="}, {"list", "q=abc"}, {"list", "skill_id=2147483648"}, {"list", "page=0"}, {"list", "status=%ZZ"},
	} {
		if _, err := parseSkillChangeQuery(tc.raw, tc.op); err == nil {
			t.Fatalf("Query %s/%s được nhận", tc.op, tc.raw)
		}
	}
	q, err := parseSkillChangeQuery("scope=review&status=all&page=2&page_size=100&employee_id=142&skill_id=9", "list")
	if err != nil || q.Scope != "review" || q.Status != "" || q.EmployeeID != 142 || q.SkillID != 9 || q.Page != 2 || q.PageSize != 100 {
		t.Fatal("Sai query")
	}
}
func TestSkillChangeMutationProtection(t *testing.T) {
	for _, mutate := range []func(*http.Request){
		func(r *http.Request) { r.Header.Del("Origin") }, func(r *http.Request) { r.Header.Set("Origin", "https://other.invalid") }, func(r *http.Request) { r.Header.Del(csrfHeaderName) },
		func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, func(r *http.Request) { r.Header.Set("Content-Encoding", "gzip") }, func(r *http.Request) { r.Header.Set("Idempotency-Key", strings.ToUpper(skillHTTPKey)) }, func(r *http.Request) { r.Header.Add("Idempotency-Key", skillHTTPKey) }, func(r *http.Request) { r.Header.Del("Idempotency-Key") },
	} {
		s := &skillHTTPStub{}
		r := skillHTTPRequest("POST", "/api/employees/142/skill-change-requests", skillHTTPSubmit)
		mutate(r)
		w := httptest.NewRecorder()
		skillHTTPRouter(t, catalogHR(), s).ServeHTTP(w, r)
		if w.Code < 400 || s.calls != 0 {
			t.Fatal("Mutation sai đã gọi service")
		}
	}
}
func TestSkillChangeErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{sc.ErrValidation, 400, "VALIDATION_ERROR"}, {sc.ErrNoChanges, 400, "NO_CHANGES"}, {sc.ErrUnauthenticated, 401, "UNAUTHENTICATED"}, {sc.ErrPasswordChangeRequired, 403, "PASSWORD_CHANGE_REQUIRED"}, {sc.ErrForbidden, 403, "FORBIDDEN"}, {sc.ErrNotFound, 404, "NOT_FOUND"},
		{sc.ErrStale, 409, "STALE_DATA"}, {sc.ErrStaleRequest, 409, "STALE_REQUEST"}, {sc.ErrAlreadyResolved, 409, "REQUEST_ALREADY_RESOLVED"}, {sc.ErrTargetInactive, 409, "TARGET_INACTIVE"}, {sc.ErrPendingExists, 409, "PENDING_REQUEST_EXISTS"}, {sc.ErrKeyReused, 409, "IDEMPOTENCY_CONFLICT"}, {sc.ErrKeyExpired, 409, "IDEMPOTENCY_KEY_EXPIRED"},
		{sc.ErrPersistence, 500, "INTERNAL_ERROR"}, {sc.ErrUnavailable, 503, "SERVICE_UNAVAILABLE"}, {context.DeadlineExceeded, 503, "SERVICE_UNAVAILABLE"}, {sc.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"}, {errors.Join(sc.ErrCommitUnknown, context.Canceled), 503, "COMMIT_OUTCOME_UNKNOWN"},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		middleware.RequestID(catalogNoStore(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writeSkillChangeError(w, r, tc.err) }))).ServeHTTP(w, r)
		assertCatalogHTTP(t, w, tc.status, tc.code)
	}
}
func TestSkillChangeDTOAndScope(t *testing.T) {
	s := &skillHTTPStub{}
	w := httptest.NewRecorder()
	skillHTTPRouter(t, catalogHR(), s).ServeHTTP(w, skillHTTPRequest("GET", "/api/skill-change-requests/7?scope=self", ""))
	assertCatalogHTTP(t, w, 200, "")
	var dto map[string]json.RawMessage
	if json.Unmarshal(w.Body.Bytes(), &dto) != nil {
		t.Fatal("Sai JSON")
	}
	want := []string{"request_id", "employee", "skill", "operation", "source", "status", "version", "requested_at", "before_values", "proposed_values", "current_values", "explanation", "external_evidence", "expert_opinion", "requested_by", "resolved_by", "resolved_at", "decision_reason"}
	if len(dto) != len(want) {
		t.Fatal("Sai allowlist detail")
	}
	for _, k := range want {
		if _, ok := dto[k]; !ok {
			t.Fatal("Thiếu trường DTO")
		}
	}
	if !reflect.DeepEqual(s.read, sc.DetailQuery{ActorID: 42, RequestID: 7, Scope: "self"}) {
		t.Fatal("Sai actor/scope")
	}
	w = httptest.NewRecorder()
	skillHTTPRouter(t, catalogHR(), s).ServeHTTP(w, skillHTTPRequest("GET", "/api/skill-change-requests?scope=review", ""))
	assertCatalogHTTP(t, w, 403, "FORBIDDEN")
	for _, op := range []string{"approve", "reject"} {
		w = httptest.NewRecorder()
		skillHTTPRouter(t, catalogHR(), s).ServeHTTP(w, skillHTTPRequest("POST", "/api/skill-change-requests/7/"+op, skillHTTPDecision))
		assertCatalogHTTP(t, w, 403, "FORBIDDEN")
	}
}

func TestSkillChangeCancellationDoesNotHideDatabaseOrCommit(t *testing.T) {
	for _, err := range []error{errors.Join(context.Canceled, sc.ErrUnavailable), errors.Join(context.Canceled, sc.ErrCommitUnknown)} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		r := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
		w := httptest.NewRecorder()
		writeSkillChangeError(w, r, err)
		if w.Code != 503 {
			t.Fatal("Lỗi DB/commit bị che bởi cancel")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Fatal("Request hủy thuần không ngắt response")
		}
	}()
	writeSkillChangeError(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil).WithContext(ctx), context.Canceled)
}

func TestSkillChangeKeyRejectsNonHexBeforeService(t *testing.T) {
	for _, character := range []string{"g", "i", "l", "s", "z", "-"} {
		t.Run(character, func(t *testing.T) {
			stub := &skillHTTPStub{}
			request := skillHTTPRequest("POST", "/api/employees/142/skill-change-requests", skillHTTPSubmit)
			request.Header.Set("Idempotency-Key", character+skillHTTPKey[1:])
			response := httptest.NewRecorder()
			skillHTTPRouter(t, catalogHR(), stub).ServeHTTP(response, request)
			assertCatalogHTTP(t, response, 400, "VALIDATION_ERROR")
			if stub.calls != 0 {
				t.Fatal("Key sai đã gọi service")
			}
		})
	}
}

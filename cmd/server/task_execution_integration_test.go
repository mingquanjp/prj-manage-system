//go:build integration

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func texApplicationFixture(t *testing.T) *masHTTPFixture {
	t.Helper()
	x := newMASHTTPFixture(t, 1)
	masHTTPCall(t, x.app, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, masHTTPJSON(t, x.items), 201, nil)
	masHTTPCall(t, x.app, "POST", x.path("/start"), x.pmCookie, x.pmToken, "", `{"expected_status":"PLANNING"}`, 200, nil)
	return x
}
func texOwnPath(x *masHTTPFixture, suffix string) string {
	return fmt.Sprintf("/api/my-tasks/%d%s", x.tasks[0], suffix)
}
func texApplicationJSON(t *testing.T, v any) string {
	t.Helper()
	b, e := json.Marshal(v)
	authdb.Require(t, "payload TEX", e)
	return string(b)
}
func texApplicationDecode[T any](t *testing.T, b []byte) T {
	t.Helper()
	var v T
	authdb.Require(t, "DTO TEX", json.Unmarshal(b, &v))
	return v
}
func texApplicationExecution(t *testing.T, x *masHTTPFixture) te.Execution {
	t.Helper()
	return texApplicationDecode[te.Execution](t, masHTTPCall(t, x.app, "GET", texOwnPath(x, "/execution"), x.workerCookie, "", "", "", 200, nil))
}
func texExpectedJSON(t *testing.T, v te.Execution) string {
	return texApplicationJSON(t, map[string]any{"expected_assignment_id": v.AssignmentID, "expected_status_history_id": v.LastStatusHistoryID})
}
func texSubmitJSON(t *testing.T, v te.Execution) string {
	return texApplicationJSON(t, map[string]any{"expected_assignment_id": v.AssignmentID, "expected_status_history_id": v.LastStatusHistoryID, "result_summary": " Hoàn tất đầu ra tổng hợp ", "evidence_links": []string{" https://example.invalid/result "}})
}
func texApplicationCount(t *testing.T, x *masHTTPFixture, q string, args ...any) int {
	t.Helper()
	var n int
	authdb.Require(t, "đối soát PostgreSQL TEX", x.app.fixture.DB.Conn.QueryRow(t.Context(), q, args...).Scan(&n))
	return n
}
func texApplicationKeys(t *testing.T, b []byte, keys string) {
	t.Helper()
	m := texApplicationDecode[map[string]json.RawMessage](t, b)
	wanted := strings.Fields(keys)
	if len(m) != len(wanted) {
		t.Fatal("DTO khác allowlist canonical TEX")
	}
	for _, k := range wanted {
		if _, ok := m[k]; !ok {
			t.Fatalf("DTO thiếu %s", k)
		}
	}
}

func TestTEXApplicationPostgresThirteenOperations(t *testing.T) {
	x := texApplicationFixture(t)
	a := x.app
	wt := a.csrf(t, x.workerCookie)
	raw := masHTTPCall(t, a, "GET", texOwnPath(x, "/execution"), x.workerCookie, "", "", "", 200, nil)
	texApplicationKeys(t, raw, "task spec assignment_id assigned_at assigned_by last_status_history_id allowed_actions")
	initial := texApplicationDecode[te.Execution](t, raw)
	body := texExpectedJSON(t, initial)
	raw = masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", body, 200, nil)
	texApplicationKeys(t, raw, "task_id assignment_id task_status status_history_id occurred_at")
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", body, 409, nil), "STALE_TASK")
	current := texApplicationExecution(t, x)
	pause := texApplicationJSON(t, map[string]any{"expected_assignment_id": current.AssignmentID, "expected_status_history_id": current.LastStatusHistoryID, "reason": " Chờ đối chiếu "})
	masHTTPCall(t, a, "POST", texOwnPath(x, "/pause"), x.workerCookie, wt, "", pause, 200, nil)
	masHTTPCall(t, a, "POST", texOwnPath(x, "/resume"), x.workerCookie, wt, "", texExpectedJSON(t, texApplicationExecution(t, x)), 200, nil)
	current = texApplicationExecution(t, x)
	body = texSubmitJSON(t, current)
	first := texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, body, 201, nil))
	if first.IdempotentReplay || first.Receipt.AssignmentID != initial.AssignmentID {
		t.Fatal("nộp mới sai biên nhận")
	}
	lookup := `{"idempotency_key":"` + masHTTPKey + `"}`
	receipt := texApplicationDecode[te.Receipt](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submission-result"), x.workerCookie, wt, "", lookup, 200, nil))
	if receipt.SubmissionID != first.Receipt.SubmissionID || !receipt.SubmittedAt.Equal(first.Receipt.SubmittedAt) {
		t.Fatal("tra biên nhận khác bản lưu")
	}
	replay := texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, body, 200, nil))
	if !replay.IdempotentReplay || replay.Receipt.SubmissionID != receipt.SubmissionID {
		t.Fatal("replay nhân lần nộp")
	}
	conflict := strings.Replace(body, "Hoàn tất", "Thay đổi", 1)
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, conflict, 409, nil), "IDEMPOTENCY_CONFLICT")
	queue := x.path("/task-reviews")
	page := texApplicationDecode[te.ReviewQueuePage](t, masHTTPCall(t, a, "GET", queue, x.leadCookie, "", "", "", 200, nil))
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].SubmissionID != receipt.SubmissionID {
		t.Fatal("hàng chờ không mở đúng lần nộp")
	}
	texApplicationNotification(t, x, x.leadCookie, x.token, "TASK_SUBMITTED", receipt.SubmissionID, "Có kết quả công việc chờ nghiệm thu.")
	submissionPath := fmt.Sprintf("/api/task-submissions/%d", receipt.SubmissionID)
	raw = masHTTPCall(t, a, "GET", submissionPath, x.leadCookie, "", "", "", 200, nil)
	texApplicationKeys(t, raw, "submission_id task spec assignment_id submitted_by submitted_at result_summary evidence_links log_snapshot review can_review")
	detail := texApplicationDecode[te.SubmissionDetail](t, raw)
	if !detail.CanReview || detail.ResultSummary != "Hoàn tất đầu ra tổng hợp" || len(detail.LogSnapshot.Logs) != 0 {
		t.Fatal("chi tiết sai chuẩn hóa/quyền hoặc tạo giờ giả")
	}
	history := fmt.Sprintf("/api/tasks/%d/submissions?assignment_id=%d", x.tasks[0], receipt.AssignmentID)
	masHTTPCall(t, a, "GET", history, x.workerCookie, "", "", "", 200, nil)
	masHTTPCall(t, a, "POST", submissionPath+"/request-changes", x.leadCookie, x.token, "", `{"reason":" Bổ sung tiêu chí thứ hai "}`, 200, nil)
	texApplicationNotification(t, x, x.workerCookie, wt, "TASK_CHANGES_REQUESTED", receipt.SubmissionID, "Kết quả công việc cần chỉnh sửa.")
	assertErrorCode(t, masHTTPCall(t, a, "POST", submissionPath+"/accept", x.leadCookie, x.token, "", `{}`, 409, nil), "SUBMISSION_ALREADY_REVIEWED")
	replay = texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, body, 200, nil))
	if !replay.IdempotentReplay {
		t.Fatal("trả sửa làm mất replay")
	}
	body2 := texSubmitJSON(t, texApplicationExecution(t, x))
	secondKey := "22222222-2222-4222-8222-222222222222"
	second := texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, secondKey, body2, 201, nil))
	secondPath := fmt.Sprintf("/api/task-submissions/%d", second.Receipt.SubmissionID)
	masHTTPCall(t, a, "POST", secondPath+"/accept", x.leadCookie, x.token, "", `{"comment":" Đạt tiêu chí "}`, 200, nil)
	texApplicationNotification(t, x, x.workerCookie, wt, "TASK_ACCEPTED", second.Receipt.SubmissionID, "Kết quả công việc đã được nghiệm thu.")
	contributions := texApplicationDecode[te.ContributionPage](t, masHTTPCall(t, a, "GET", fmt.Sprintf("/api/my-contributions?task_id=%d", x.tasks[0]), x.workerCookie, "", "", "", 200, nil))
	if contributions.Total != 1 || len(contributions.Items) != 1 || contributions.Items[0].EndReason != "DONE" {
		t.Fatal("DONE không giữ đóng góp đúng lượt")
	}
	masHTTPCall(t, a, "GET", fmt.Sprintf("/api/my-contributions/%d", receipt.AssignmentID), x.workerCookie, "", "", "", 200, nil)
	masHTTPCall(t, a, "GET", texOwnPath(x, "/execution"), x.workerCookie, "", "", "", 404, nil)
	masHTTPCall(t, a, "GET", history, x.workerCookie, "", "", "", 200, nil)
	replay = texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, secondKey, body2, 200, nil))
	if !replay.IdempotentReplay || replay.Receipt.SubmissionID != second.Receipt.SubmissionID {
		t.Fatal("DONE làm mất biên nhận")
	}
	masHTTPCall(t, a, "POST", texOwnPath(x, "/submission-result"), x.workerCookie, wt, "", `{"idempotency_key":"`+secondKey+`"}`, 200, nil)
	if texApplicationCount(t, x, `SELECT count(*) FROM assignments WHERE ended_at IS NOT NULL AND end_reason='DONE'`) != 1 || texApplicationCount(t, x, `SELECT count(*) FROM task_submissions`) != 2 || texApplicationCount(t, x, `SELECT count(*) FROM notifications WHERE notification_type='TASK_ACCEPTED'`) != 1 || texApplicationCount(t, x, `SELECT count(*) FROM notifications WHERE notification_type='TASK_CHANGES_REQUESTED'`) != 1 || texApplicationCount(t, x, `SELECT count(*) FROM work_logs`) != 0 {
		t.Fatal("HTTP chain lưu sai quyết định/lượt/thông báo")
	}
	masHTTPCall(t, a, "GET", queue, x.leadCookie, "", "", "", 200, nil)
}

func TestTEXApplicationPostgresSecurityAndBodyBoundaries(t *testing.T) {
	x := texApplicationFixture(t)
	a := x.app
	wt := a.csrf(t, x.workerCookie)
	initial := texApplicationExecution(t, x)
	body := texExpectedJSON(t, initial)
	for _, suffix := range []string{"/execution", "/start", "/pause", "/resume", "/submissions", "/submission-result"} {
		method, b := "POST", body
		if suffix == "/execution" {
			method, b = "GET", ""
		}
		if suffix == "/submission-result" {
			b = `{"idempotency_key":"` + masHTTPKey + `"}`
		}
		if suffix == "/submissions" {
			b = texSubmitJSON(t, initial)
		}
		if suffix == "/pause" {
			b = strings.TrimSuffix(body, "}") + `,"reason":"Chờ"}`
		}
		masHTTPCall(t, a, method, texOwnPath(x, suffix), nil, "", masHTTPKey, b, 401, nil)
		limitedToken := a.csrf(t, x.limitedCookie)
		assertErrorCode(t, masHTTPCall(t, a, method, texOwnPath(x, suffix), x.limitedCookie, limitedToken, masHTTPKey, b, 403, nil), "PASSWORD_CHANGE_REQUIRED")
		masHTTPCall(t, a, method, texOwnPath(x, suffix), x.adminCookie, a.csrf(t, x.adminCookie), masHTTPKey, b, 404, nil)
	}
	for _, raw := range []string{`{}`, `null`, `[]`, strings.TrimSuffix(body, "}") + `,"actor_id":1}`, strings.TrimSuffix(body, "}") + `,"expected_assignment_id":1}`, body + ` {}`, strings.Replace(body, `"expected_assignment_id":`, `"expected_assignment_id":null,"x":`, 1), `{"expected_assignment_id":"1","expected_status_history_id":1}`, `{"expected_assignment_id":1.0,"expected_status_history_id":1}`} {
		assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", raw, 400, nil), "VALIDATION_ERROR")
	}
	for _, headers := range []map[string]string{{"Origin": "https://other.invalid"}, {"X-CSRF-Token": "wrong"}} {
		masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", body, 403, headers)
	}
	for _, headers := range []map[string]string{{"Content-Type": "text/plain"}, {"Content-Type": "application/json; charset=latin1"}, {"Content-Encoding": "gzip"}} {
		masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", body, 415, headers)
	}
	for _, path := range []string{texOwnPath(x, "/execution?actor_id=1"), texOwnPath(x, "/execution?page=1"), "/api/my-contributions?page=1&page=2", "/api/my-contributions?employee_id=1", x.path("/task-reviews?status=PENDING"), x.path("/task-reviews?q=") + url.QueryEscape(strings.Repeat("界", 151))} {
		masHTTPCall(t, a, "GET", path, x.leadCookie, "", "", "", 400, nil)
	}
	masHTTPCall(t, a, "GET", x.path("/task-reviews?q=")+url.QueryEscape("\u3000"+strings.Repeat("界", 150)+"\u00a0"), x.leadCookie, "", "", "", 200, nil)
	masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", body+strings.Repeat(" ", 65537-len(body)), 413, nil)
	if texApplicationCount(t, x, `SELECT count(*) FROM task_status_history WHERE new_status='IN_PROGRESS'`) != 0 {
		t.Fatal("body lỗi vẫn ghi trạng thái")
	}
	masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", body+strings.Repeat(" ", 65536-len(body)), 200, nil)
	current := texApplicationExecution(t, x)
	submit := texSubmitJSON(t, current)
	for _, raw := range []string{strings.Replace(submit, "Hoàn tất", `\ud800`, 1), strings.Replace(submit, "Hoàn tất", `\u0000`, 1), strings.Replace(submit, "Hoàn tất", string([]byte{0xff}), 1), strings.Replace(submit, `"evidence_links":[" https://example.invalid/result "]`, `"evidence_links":null`, 1)} {
		masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, raw, 400, nil)
	}
	for _, key := range []string{"", "11111111-1111-1111-8111-111111111111", "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA"} {
		masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, key, submit, 400, nil)
	}
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submission-result"), x.workerCookie, wt, "", `{"idempotency_key":"`+masHTTPKey+`"}`, 409, nil), "RESULT_NOT_FOUND")
	masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, submit+strings.Repeat(" ", 65537-len(submit)), 413, nil)
	if texApplicationCount(t, x, `SELECT count(*) FROM task_submissions`) != 0 {
		t.Fatal("đầu vào lỗi vẫn tạo lần nộp")
	}
	masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, submit+strings.Repeat(" ", 65536-len(submit)), 201, nil)
}

func TestTEXApplicationPostgresAllRoutesSessionAndResourceGates(t *testing.T) {
	x := texApplicationFixture(t)
	a := x.app
	wt := a.csrf(t, x.workerCookie)
	state := texApplicationExecution(t, x)
	expected := texExpectedJSON(t, state)
	masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", expected, 200, nil)
	submit := texSubmitJSON(t, texApplicationExecution(t, x))
	out := texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, submit, 201, nil))
	sp := fmt.Sprintf("/api/task-submissions/%d", out.Receipt.SubmissionID)
	routes := []struct{ method, path, body string }{
		{"GET", texOwnPath(x, "/execution"), ""}, {"POST", texOwnPath(x, "/start"), expected}, {"POST", texOwnPath(x, "/pause"), strings.TrimSuffix(expected, "}") + `,"reason":"Chờ"}`}, {"POST", texOwnPath(x, "/resume"), expected},
		{"POST", texOwnPath(x, "/submissions"), submit}, {"POST", texOwnPath(x, "/submission-result"), `{"idempotency_key":"` + masHTTPKey + `"}`},
		{"GET", "/api/my-contributions", ""}, {"GET", fmt.Sprintf("/api/my-contributions/%d", state.AssignmentID), ""},
		{"GET", fmt.Sprintf("/api/tasks/%d/submissions", x.tasks[0]), ""}, {"GET", sp, ""}, {"GET", x.path("/task-reviews"), ""}, {"POST", sp + "/accept", `{}`}, {"POST", sp + "/request-changes", `{"reason":"Bổ sung"}`},
	}
	lt := a.csrf(t, x.limitedCookie)
	at := a.csrf(t, x.adminCookie)
	for _, route := range routes {
		masHTTPCall(t, a, route.method, route.path, nil, "", masHTTPKey, route.body, 401, nil)
		assertErrorCode(t, masHTTPCall(t, a, route.method, route.path, x.limitedCookie, lt, masHTTPKey, route.body, 403, nil), "PASSWORD_CHANGE_REQUIRED")
		status := 404
		if route.path == "/api/my-contributions" {
			status = 200
		}
		raw := masHTTPCall(t, a, route.method, route.path, x.adminCookie, at, masHTTPKey, route.body, status, nil)
		if status == 200 {
			page := texApplicationDecode[te.ContributionPage](t, raw)
			if page.Total != 0 || len(page.Items) != 0 {
				t.Fatal("vai trò ngoài phạm vi đọc đóng góp người khác")
			}
		}
	}
	for _, cookie := range []*http.Cookie{x.pmCookie, x.adminCookie} {
		masHTTPCall(t, a, "GET", sp, cookie, "", "", "", 404, nil)
		masHTTPCall(t, a, "POST", sp+"/accept", cookie, a.csrf(t, cookie), "", `{}`, 404, nil)
	}
	masHTTPCall(t, a, "POST", sp+"/accept", x.workerCookie, wt, "", `{}`, 404, nil)
	if texApplicationCount(t, x, `SELECT count(*) FROM task_submissions WHERE review_result IS NOT NULL`) != 0 {
		t.Fatal("guard lỗi vẫn ghi quyết định")
	}
}

func TestTEXApplicationPostgresEveryPostBodyBoundary(t *testing.T) {
	x := texApplicationFixture(t)
	a := x.app
	wt := a.csrf(t, x.workerCookie)
	call := func(path, body string, lead bool, status int) []byte {
		cookie, token := x.workerCookie, wt
		if lead {
			cookie, token = x.leadCookie, x.token
		}
		for _, h := range []map[string]string{{"Origin": "https://other.invalid"}, {"X-CSRF-Token": "wrong"}} {
			masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body, 403, h)
		}
		masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body, 415, map[string]string{"Content-Type": "text/plain"})
		masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body+strings.Repeat(" ", 65537-len(body)), 413, nil)
		return masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body+strings.Repeat(" ", 65536-len(body)), status, nil)
	}
	call(texOwnPath(x, "/start"), texExpectedJSON(t, texApplicationExecution(t, x)), false, 200)
	pause := strings.TrimSuffix(texExpectedJSON(t, texApplicationExecution(t, x)), "}") + `,"reason":"Tạm dừng"}`
	call(texOwnPath(x, "/pause"), pause, false, 200)
	call(texOwnPath(x, "/resume"), texExpectedJSON(t, texApplicationExecution(t, x)), false, 200)
	out := texApplicationDecode[te.SubmitOutcome](t, call(texOwnPath(x, "/submissions"), texSubmitJSON(t, texApplicationExecution(t, x)), false, 201))
	call(texOwnPath(x, "/submission-result"), `{"idempotency_key":"`+masHTTPKey+`"}`, false, 200)
	call(fmt.Sprintf("/api/task-submissions/%d/request-changes", out.Receipt.SubmissionID), `{"reason":"Bổ sung"}`, true, 200)
	body := texSubmitJSON(t, texApplicationExecution(t, x))
	key := "22222222-2222-4222-8222-222222222222"
	out = texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, key, body, 201, nil))
	call(fmt.Sprintf("/api/task-submissions/%d/accept", out.Receipt.SubmissionID), `{}`, true, 200)
	if texApplicationCount(t, x, `SELECT count(*) FROM task_submissions`) != 2 || texApplicationCount(t, x, `SELECT count(*) FROM task_submissions WHERE review_result IS NOT NULL`) != 2 || texApplicationCount(t, x, `SELECT count(*) FROM notifications WHERE resource_type='TASK_SUBMISSION'`) != 4 {
		t.Fatal("boundary/mutation lỗi nhân tác động")
	}
}

func TestTEXApplicationPostgresSubmitKeyAndDuplicateHeaders(t *testing.T) {
	x := texApplicationFixture(t)
	a := x.app
	wt := a.csrf(t, x.workerCookie)
	masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", texExpectedJSON(t, texApplicationExecution(t, x)), 200, nil)
	body := texSubmitJSON(t, texApplicationExecution(t, x))
	beforeHistory := texApplicationCount(t, x, `SELECT count(*) FROM task_status_history`)
	for _, header := range []string{"Idempotency-Key", "Origin", "X-CSRF-Token"} {
		req, e := http.NewRequestWithContext(t.Context(), "POST", a.server.URL+texOwnPath(x, "/submissions"), strings.NewReader(body))
		authdb.Require(t, "request header trùng TEX", e)
		req.AddCookie(x.workerCookie)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", testOrigin)
		req.Header.Set("X-CSRF-Token", wt)
		req.Header.Set("Idempotency-Key", masHTTPKey)
		req.Header.Add(header, req.Header.Get(header))
		req.ContentLength = -1
		response, e := a.server.Client().Do(req)
		authdb.Require(t, "HTTP header trùng", e)
		raw, e := io.ReadAll(response.Body)
		response.Body.Close()
		authdb.Require(t, "response header trùng", e)
		status, code := 400, "VALIDATION_ERROR"
		if header != "Idempotency-Key" {
			status, code = 403, "FORBIDDEN"
		}
		if response.StatusCode != status || response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("Set-Cookie") != "" {
			t.Fatal("header trùng trả sai status/cache/cookie")
		}
		assertErrorCode(t, raw, code)
		if texApplicationCount(t, x, `SELECT count(*) FROM task_submissions`) != 0 || texApplicationCount(t, x, `SELECT count(*) FROM notifications WHERE resource_type='TASK_SUBMISSION'`) != 0 || texApplicationCount(t, x, `SELECT count(*) FROM idempotency_records WHERE operation LIKE 'TEX_SUBMIT:%'`) != 0 || texApplicationCount(t, x, `SELECT count(*) FROM task_status_history`) != beforeHistory {
			t.Fatal("header trùng vẫn ghi dữ liệu")
		}
	}
	masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, body, 201, nil)
	newKey := "33333333-3333-4333-8333-333333333333"
	// Bản đọc trước nộp đã cũ; bản đọc mới đúng nhưng trạng thái PENDING_REVIEW không cho nộp tiếp.
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, newKey, body, 409, nil), "STALE_TASK")
	pending := texSubmitJSON(t, texApplicationExecution(t, x))
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, newKey, pending, 409, nil), "INVALID_TASK_STATE")
	outside := x.adminCookie
	ot := a.csrf(t, outside)
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), outside, ot, newKey, body, 404, nil), "NOT_FOUND")
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submission-result"), outside, ot, "", `{"idempotency_key":"`+newKey+`"}`, 404, nil), "NOT_FOUND")
	// Dời cửa sổ ledger để kiểm HTTP key hết hạn, không đợi 24 giờ thực.
	_, e := a.fixture.DB.Conn.Exec(t.Context(), `UPDATE idempotency_records SET created_at=created_at-interval '25 hours',expires_at=expires_at-interval '25 hours',result_reference=jsonb_set(result_reference,'{submitted_at}',to_jsonb((result_reference->>'submitted_at')::timestamptz-interval '25 hours')) WHERE actor_id=$1 AND operation=$2 AND idempotency_key=$3`, x.worker.UserID, te.SubmissionOperation(x.tasks[0]), masHTTPKey)
	authdb.Require(t, "fixture key TEX hết hạn", e)
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, body, 409, nil), "IDEMPOTENCY_KEY_EXPIRED")
	assertErrorCode(t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submission-result"), x.workerCookie, wt, "", `{"idempotency_key":"`+masHTTPKey+`"}`, 409, nil), "IDEMPOTENCY_KEY_EXPIRED")
	if texApplicationCount(t, x, `SELECT count(*) FROM task_submissions`) != 1 || texApplicationCount(t, x, `SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED'`) != 1 || texApplicationCount(t, x, `SELECT count(*) FROM idempotency_records WHERE operation LIKE 'TEX_SUBMIT:%'`) != 1 {
		t.Fatal("pending/outside/expired nhân lần nộp hoặc key/thông báo")
	}
}

//go:build integration

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
)

const masHTTPKey = "11111111-1111-4111-8111-111111111111"

type masHTTPFixture struct {
	app                                                            *authApp
	pm, lead, worker                                               authdb.Account
	pmCookie, leadCookie, workerCookie, adminCookie, limitedCookie *http.Cookie
	pmToken, token                                                 string
	project, skill                                                 int
	tasks                                                          []int
	items                                                          []ma.DraftItem
}

func newMASHTTPFixture(t *testing.T, count int) *masHTTPFixture {
	t.Helper()
	a := newAuthApp(t)
	f := a.fixture
	f.AddAccount(t, authdb.AccountOptions{Email: "mas-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "mas-pm@example.invalid"})
	lead := f.AddAccount(t, authdb.AccountOptions{Email: "mas-lead@example.invalid"})
	worker := f.AddAccount(t, authdb.AccountOptions{Email: "mas-worker@example.invalid"})
	f.AddAccount(t, authdb.AccountOptions{Email: "mas-admin@example.invalid", Roles: []string{"ADMIN", "HR", "DIRECTOR"}})
	f.AddAccount(t, authdb.AccountOptions{Email: "mas-limited@example.invalid", MustChangePassword: true})
	dc := a.login(t, "mas-director@example.invalid", authdb.FixturePassword, nil)
	x := &masHTTPFixture{app: a, pm: pm, lead: lead, worker: worker}
	x.pmCookie = a.login(t, "mas-pm@example.invalid", authdb.FixturePassword, nil)
	x.leadCookie = a.login(t, "mas-lead@example.invalid", authdb.FixturePassword, nil)
	x.workerCookie = a.login(t, "mas-worker@example.invalid", authdb.FixturePassword, nil)
	x.adminCookie = a.login(t, "mas-admin@example.invalid", authdb.FixturePassword, nil)
	x.limitedCookie = a.login(t, "mas-limited@example.invalid", authdb.FixturePassword, nil)
	x.pmToken = a.csrf(t, x.pmCookie)
	x.token = a.csrf(t, x.leadCookie)
	_, raw := catalogCall(t, a, "POST", "/api/projects", dc, a.csrf(t, dc), map[string]any{"project_code": "MAS-HTTP", "project_name": "Dự án phân công", "pm_employee_id": pm.EmployeeID, "start_date": "2026-12-01", "planned_end_date": "2027-01-31", "priority": "MEDIUM"}, 201)
	var p struct {
		ID int `json:"project_id"`
	}
	authdb.Require(t, "project HTTP", json.Unmarshal(raw, &p))
	x.project = p.ID
	path := x.path("")
	catalogCall(t, a, "PATCH", path, x.pmCookie, x.pmToken, map[string]any{"expected_before_values": map[string]any{"technical_lead_employee_id": nil}, "changes": map[string]any{"technical_lead_employee_id": lead.EmployeeID}}, 200)
	_, raw = catalogCall(t, a, "POST", path+"/task-groups", x.leadCookie, x.token, map[string]any{"group_name": "Nhóm MAS", "description": nil}, 201)
	var group struct {
		ID int `json:"task_group_id"`
	}
	authdb.Require(t, "nhóm HTTP", json.Unmarshal(raw, &group))
	var category int
	authdb.Require(t, "nhóm kỹ năng fixture", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name)VALUES('MAS HTTP') RETURNING category_id`).Scan(&category))
	authdb.Require(t, "kỹ năng fixture", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skills(category_id,skill_name)VALUES($1,'MAS HTTP') RETURNING skill_id`, category).Scan(&x.skill))
	for i := 0; i < count; i++ {
		spec := st.Spec{GroupID: group.ID, Code: fmt.Sprintf("MAS-%d", i), Name: "Công việc kiểm API", Description: "Đầu ra kiểm được", Criteria: "Tiêu chí rõ", Estimate: "1.5", Priority: "MEDIUM", Requirements: []st.RequirementValue{{SkillID: x.skill, Level: "BASIC", Weight: 1, Mandatory: false}}}
		_, raw = catalogCall(t, a, "POST", path+"/tasks", x.leadCookie, x.token, spec, 201)
		var task struct {
			ID int `json:"task_id"`
		}
		authdb.Require(t, "task HTTP", json.Unmarshal(raw, &task))
		x.tasks = append(x.tasks, task.ID)
		x.items = append(x.items, x.draft(t, task.ID))
	}
	return x
}
func (x *masHTTPFixture) path(suffix string) string {
	return fmt.Sprintf("/api/projects/%d%s", x.project, suffix)
}
func (x *masHTTPFixture) draft(t *testing.T, task int) ma.DraftItem {
	t.Helper()
	path := x.path(fmt.Sprintf("/tasks/%d", task))
	_, raw := catalogCall(t, x.app, "GET", path+"/assignment-context", x.leadCookie, "", nil, 200)
	var context struct {
		Fingerprint string `json:"spec_fingerprint"`
	}
	authdb.Require(t, "context HTTP", json.Unmarshal(raw, &context))
	_, raw = catalogCall(t, x.app, "GET", path+fmt.Sprintf("/candidates?employee_id=%d", x.worker.EmployeeID), x.leadCookie, "", nil, 200)
	var candidates struct {
		Items []struct {
			Fingerprint string `json:"skill_fingerprint"`
		} `json:"items"`
	}
	authdb.Require(t, "ứng viên HTTP", json.Unmarshal(raw, &candidates))
	if len(candidates.Items) != 1 {
		t.Fatal("lookup ứng viên không có đúng người")
	}
	return ma.DraftItem{TaskID: task, EmployeeID: x.worker.EmployeeID, SpecFingerprint: context.Fingerprint, SkillFingerprint: candidates.Items[0].Fingerprint}
}
func masHTTPCall(t *testing.T, a *authApp, method, path string, cookie *http.Cookie, token, key, body string, status int, headers map[string]string) []byte {
	t.Helper()
	req, e := http.NewRequestWithContext(t.Context(), method, a.server.URL+path, strings.NewReader(body))
	authdb.Require(t, "request MAS", e)
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if token != "" {
		req.Header.Set("X-CSRF-Token", token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.ContentLength = -1
	response, e := a.server.Client().Do(req)
	authdb.Require(t, "HTTP MAS qua socket", e)
	defer response.Body.Close()
	raw, e := io.ReadAll(response.Body)
	authdb.Require(t, "response MAS", e)
	if response.StatusCode != status {
		t.Fatalf("%s %s: HTTP %d cần %d", method, path, response.StatusCode, status)
	}
	if response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("Set-Cookie") != "" {
		t.Fatal("MAS thiếu no-store hoặc cấp cookie nghiệp vụ")
	}
	return raw
}
func masHTTPJSON(t *testing.T, items []ma.DraftItem) string {
	t.Helper()
	raw, e := json.Marshal(map[string]any{"items": items})
	authdb.Require(t, "payload MAS", e)
	return string(raw)
}
func masHTTPNoAssignments(t *testing.T, x *masHTTPFixture) {
	t.Helper()
	for _, sql := range []string{`SELECT count(*) FROM assignments`, `SELECT count(*) FROM notifications WHERE notification_type='TASK_ASSIGNED'`, `SELECT count(*) FROM idempotency_records WHERE operation LIKE 'MANUAL_ASSIGN:%'`, `SELECT count(*) FROM tasks WHERE first_assigned_at IS NOT NULL`, `SELECT count(*) FROM task_status_history WHERE new_status='ASSIGNED'`} {
		var n int
		authdb.Require(t, "đối soát không ghi một phần", x.app.fixture.DB.Conn.QueryRow(t.Context(), sql).Scan(&n))
		if n != 0 {
			t.Fatal("lỗi để lại ghi nghiệp vụ")
		}
	}
}

func TestMASApplicationPostgresTenOperationsAndNotifications(t *testing.T) {
	x := newMASHTTPFixture(t, 2)
	a := x.app
	catalogCall(t, a, "GET", "/api/personnel?q=MAS&page_size=1", x.pmCookie, "", nil, 200)
	_, raw := catalogCall(t, a, "GET", fmt.Sprintf("/api/personnel/%d?page_size=1", x.worker.EmployeeID), x.pmCookie, "", nil, 200)
	for _, field := range []string{"email", "address", "phone", "password_hash", "note"} {
		if strings.Contains(string(raw), `"`+field+`"`) {
			t.Fatal("tra cứu lộ trường ngoài mục đích")
		}
	}
	payload := masHTTPJSON(t, x.items)
	masHTTPCall(t, a, "POST", x.path("/assignment-previews"), x.leadCookie, x.token, "", payload, 200, nil)
	masHTTPNoAssignments(t, x)
	raw = masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, payload, 201, nil)
	var first ma.BatchResult
	authdb.Require(t, "kết quả confirm", json.Unmarshal(raw, &first))
	if first.Replayed || len(first.Items) != 2 {
		t.Fatal("confirm không đủ kết quả")
	}
	raw = masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, payload, 201, nil)
	var replay ma.BatchResult
	authdb.Require(t, "replay", json.Unmarshal(raw, &replay))
	if !replay.Replayed || replay.Items[0].AssignmentID != first.Items[0].AssignmentID {
		t.Fatal("replay tạo kết quả khác")
	}
	raw = masHTTPCall(t, a, "POST", x.path("/assignment-results"), x.leadCookie, x.token, "", `{"idempotency_key":"`+masHTTPKey+`"}`, 200, nil)
	authdb.Require(t, "lookup result", json.Unmarshal(raw, &replay))
	if !replay.Replayed || replay.Items[0].AssignmentID != first.Items[0].AssignmentID {
		t.Fatal("lookup không trả record đã commit")
	}
	raw = masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, masHTTPJSON(t, x.items[:1]), 409, nil)
	assertErrorCode(t, raw, "IDEMPOTENCY_CONFLICT")
	raw = masHTTPCall(t, a, "POST", x.path("/assignment-results"), x.leadCookie, x.token, "", `{"idempotency_key":"22222222-2222-4222-8222-222222222222"}`, 404, nil)
	assertErrorCode(t, raw, "RESULT_NOT_FOUND")
	_, raw = catalogCall(t, a, "GET", "/api/my-tasks?page_size=1", x.workerCookie, "", nil, 200)
	var page struct {
		Total int                          `json:"total"`
		Items []map[string]json.RawMessage `json:"items"`
	}
	authdb.Require(t, "own list", json.Unmarshal(raw, &page))
	if page.Total != 2 || len(page.Items) != 1 {
		t.Fatal("own list/count sai")
	}
	for _, task := range x.tasks {
		catalogCall(t, a, "GET", fmt.Sprintf("/api/my-tasks/%d", task), x.workerCookie, "", nil, 200)
		catalogCall(t, a, "GET", fmt.Sprintf("/api/my-tasks/%d", task), x.adminCookie, "", nil, 404)
	}
	catalogCall(t, a, "GET", x.path(fmt.Sprintf("/tasks/%d/assignment-context", x.tasks[0])), x.leadCookie, "", nil, 200)
	// Hai dòng fixture bổ sung chỉ kiểm đọc trộn; TASK_ASSIGNED ở trên đến từ writer Confirm thật.
	for _, family := range []string{"PROFILE", "SKILL"} {
		_, e := a.fixture.DB.Conn.Exec(t.Context(), `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,$2,$3,701,'Có cập nhật đề nghị.')`, x.worker.UserID, family+"_CHANGE_APPROVED", family+"_CHANGE_REQUEST")
		authdb.Require(t, "fixture đọc trộn", e)
	}
	_, raw = catalogCall(t, a, "GET", "/api/notifications", x.workerCookie, "", nil, 200)
	var notifications struct {
		Items []struct {
			ID       int    `json:"notification_id"`
			Type     string `json:"notification_type"`
			Resource string `json:"resource_type"`
		} `json:"items"`
		Total int `json:"total"`
	}
	authdb.Require(t, "task notifications", json.Unmarshal(raw, &notifications))
	if notifications.Total != 4 {
		t.Fatal("writer không tạo đúng số thông báo")
	}
	for _, n := range notifications.Items {
		if (n.Type == "TASK_ASSIGNED" && n.Resource != "TASK") || (n.Type == "PROFILE_CHANGE_APPROVED" && n.Resource != "PROFILE_CHANGE_REQUEST") || (n.Type == "SKILL_CHANGE_APPROVED" && n.Resource != "SKILL_CHANGE_REQUEST") {
			t.Fatal("type/resource sai")
		}
		catalogCall(t, a, "POST", fmt.Sprintf("/api/notifications/%d/read", n.ID), x.workerCookie, a.csrf(t, x.workerCookie), map[string]any{}, 204)
	}
	raw = masHTTPCall(t, a, "POST", x.path("/start"), x.pmCookie, x.pmToken, "", `{"expected_status":"PLANNING"}`, 200, nil)
	var started struct {
		ProjectID int       `json:"project_id"`
		Status    string    `json:"status"`
		StartedAt time.Time `json:"started_at"`
	}
	authdb.Require(t, "PM Start", json.Unmarshal(raw, &started))
	if started.ProjectID != x.project || started.Status != "IN_PROGRESS" || started.StartedAt.IsZero() {
		t.Fatal("Start response sai")
	}
	raw = masHTTPCall(t, a, "POST", x.path("/start"), x.pmCookie, x.pmToken, "", `{"expected_status":"PLANNING"}`, 409, nil)
	assertErrorCode(t, raw, "PROJECT_ALREADY_STARTED")
	var assignmentCount, historyCount int
	authdb.Require(t, "số assignment thật", a.fixture.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM assignments WHERE employee_id=$1`, x.worker.EmployeeID).Scan(&assignmentCount))
	authdb.Require(t, "Start history actor thật", a.fixture.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM project_status_history WHERE project_id=$1 AND new_status='IN_PROGRESS' AND actor_id=$2`, x.project, x.pm.UserID).Scan(&historyCount))
	if assignmentCount != 2 || historyCount != 1 {
		t.Fatal("replay/Start nhân tác động")
	}
	_, e := a.fixture.DB.Conn.Exec(t.Context(), `UPDATE idempotency_records SET created_at=created_at-interval '25 hours',expires_at=expires_at-interval '25 hours' WHERE operation LIKE 'MANUAL_ASSIGN:%'`)
	authdb.Require(t, "key hết hạn fixture", e)
	raw = masHTTPCall(t, a, "POST", x.path("/assignment-results"), x.leadCookie, x.token, "", `{"idempotency_key":"`+masHTTPKey+`"}`, 409, nil)
	assertErrorCode(t, raw, "IDEMPOTENCY_KEY_EXPIRED")
}

func TestMASApplicationPostgresGuardsAndStrictRequests(t *testing.T) {
	x := newMASHTTPFixture(t, 1)
	a := x.app
	payload := masHTTPJSON(t, x.items)
	for _, cookie := range []*http.Cookie{x.adminCookie, x.workerCookie} {
		catalogCall(t, a, "GET", "/api/personnel", cookie, "", nil, 403)
	}
	catalogCall(t, a, "GET", "/api/personnel", nil, "", nil, 401)
	catalogCall(t, a, "GET", "/api/personnel", x.limitedCookie, "", nil, 403)
	for _, cookie := range []*http.Cookie{x.pmCookie, x.adminCookie, x.workerCookie} {
		status := 404
		if cookie == x.pmCookie || cookie == x.adminCookie {
			status = 403
		}
		// Admin có role DIRECTOR nên đọc project nhưng không có trách nhiệm chuyên môn.
		masHTTPCall(t, a, "POST", x.path("/assignments"), cookie, a.csrf(t, cookie), masHTTPKey, payload, status, nil)
	}
	raw := masHTTPCall(t, a, "POST", x.path("/start"), x.leadCookie, x.token, "", `{"expected_status":"PLANNING"}`, 403, nil)
	assertErrorCode(t, raw, "FORBIDDEN")
	raw = masHTTPCall(t, a, "POST", x.path("/start"), x.pmCookie, x.pmToken, "", `{"expected_status":"PLANNING"}`, 409, nil)
	assertErrorCode(t, raw, "NO_ASSIGNED_TASKS")
	catalogCall(t, a, "GET", fmt.Sprintf("/api/my-tasks/%d", x.tasks[0]), x.workerCookie, "", nil, 404)
	for _, path := range []string{"/api/personnel?page=1&page=2", "/api/personnel?unknown=1", "/api/personnel?min_years=60.1&skill_id=1", "/api/personnel?min_years=0", "/api/my-tasks?employee_id=1", "/api/my-tasks?status=BOGUS"} {
		cookie := x.pmCookie
		if strings.HasPrefix(path, "/api/my-tasks") {
			cookie = x.workerCookie
		}
		catalogCall(t, a, "GET", path, cookie, "", nil, 400)
	}
	for _, body := range []string{`{"items":[],"items":[]}`, `{"items":[],"actor_id":1}`, `{"items":null}`, `{"items":[]} {}`, `{"items":[{"task_id":1,"employee_id":1,"spec_fingerprint":"\u0000","skill_fingerprint":"x"}]}`, string([]byte{'{', '"', 0xff, '"', ':', '1', '}'})} {
		raw = masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, body, 400, nil)
		assertErrorCode(t, raw, "VALIDATION_ERROR")
	}
	for _, key := range []string{"", "11111111-1111-1111-8111-111111111111", "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA"} {
		masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, key, payload, 400, nil)
	}
	for _, headers := range []map[string]string{{"Origin": "https://wrong.invalid"}, {"X-CSRF-Token": "wrong"}} {
		masHTTPCall(t, a, "POST", x.path("/assignment-previews"), x.leadCookie, x.token, "", payload, 403, headers)
	}
	for _, headers := range []map[string]string{{"Content-Type": "text/plain"}, {"Content-Type": "application/json; charset=latin1"}, {"Content-Encoding": "gzip"}} {
		masHTTPCall(t, a, "POST", x.path("/assignment-previews"), x.leadCookie, x.token, "", payload, 415, headers)
	}
	masHTTPNoAssignments(t, x)
	for _, extra := range []int{1, 0} {
		status := 200
		if extra == 1 {
			status = 413
		}
		masHTTPCall(t, a, "POST", x.path("/assignment-previews"), x.leadCookie, x.token, "", payload+strings.Repeat(" ", 65536+extra-len(payload)), status, nil)
	}
	masHTTPNoAssignments(t, x)
	masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, payload+strings.Repeat(" ", 65537-len(payload)), 413, nil)
	masHTTPNoAssignments(t, x)
	masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, payload+strings.Repeat(" ", 65536-len(payload)), 201, nil)
}

func TestMASApplicationPostgresBatchFailureAndDatabaseRollback(t *testing.T) {
	x := newMASHTTPFixture(t, 2)
	a := x.app
	changed := append([]ma.DraftItem(nil), x.items...)
	changed[0], changed[1] = changed[1], changed[0]
	changed[1].SpecFingerprint = strings.Repeat("0", 64)
	raw := masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, masHTTPJSON(t, changed), 409, nil)
	assertErrorCode(t, raw, "STALE_DATA")
	var failure struct {
		Items []struct {
			Index  int `json:"index"`
			TaskID int `json:"task_id"`
		} `json:"items"`
	}
	authdb.Require(t, "lỗi dòng batch", json.Unmarshal(raw, &failure))
	if len(failure.Items) != 1 || failure.Items[0].Index != 1 || failure.Items[0].TaskID != x.tasks[0] {
		t.Fatal("lỗi dòng mất thứ tự request gốc")
	}
	masHTTPNoAssignments(t, x)
	outside := append([]ma.DraftItem(nil), x.items...)
	outside[1].TaskID = 2147483647
	raw = masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, masHTTPJSON(t, outside), 404, nil)
	assertErrorCode(t, raw, "NOT_FOUND")
	var hidden map[string]json.RawMessage
	authdb.Require(t, "envelope ngoài quyền", json.Unmarshal(raw, &hidden))
	if hidden["items"] != nil {
		t.Fatal("ID ngoài phạm vi vẫn trả lỗi từng dòng")
	}
	masHTTPNoAssignments(t, x)
	// Trigger test gây lỗi sau khi ghi assignment; PostgreSQL phải rollback cả history/key/thông báo.
	_, e := a.fixture.DB.Conn.Exec(t.Context(), `CREATE FUNCTION mas_http_notification_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'controlled fault'; END $$; CREATE TRIGGER mas_http_notification_fault BEFORE INSERT ON notifications FOR EACH ROW EXECUTE FUNCTION mas_http_notification_fault()`)
	authdb.Require(t, "fault notification kiểm soát", e)
	raw = masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, masHTTPJSON(t, x.items), 500, nil)
	assertErrorCode(t, raw, "INTERNAL_ERROR")
	masHTTPNoAssignments(t, x)
	_, e = a.fixture.DB.Conn.Exec(t.Context(), `DROP TRIGGER mas_http_notification_fault ON notifications; DROP FUNCTION mas_http_notification_fault()`)
	authdb.Require(t, "dọn fault", e)
	masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, masHTTPJSON(t, x.items), 201, nil)
}

//go:build integration

package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
)

// Chỉ chụp bảng setup tổng hợp, không đọc user/hash/cookie để so bất biến sau lỗi.
func pstHTTPStoredState(t *testing.T, f *authdb.Fixture) string {
	t.Helper()
	var snapshot string
	err := f.DB.Conn.QueryRow(t.Context(), `SELECT jsonb_build_object(
 'projects',(SELECT coalesce(jsonb_agg(to_jsonb(p) ORDER BY project_id),'[]') FROM projects p),
 'groups',(SELECT coalesce(jsonb_agg(to_jsonb(g) ORDER BY task_group_id),'[]') FROM task_groups g),
 'tasks',(SELECT coalesce(jsonb_agg(to_jsonb(t) ORDER BY task_id),'[]') FROM tasks t),
 'requirements',(SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY task_req_id),'[]') FROM task_requirements r),
 'project_history',(SELECT coalesce(jsonb_agg(to_jsonb(h) ORDER BY project_id,history_id),'[]') FROM project_status_history h),
 'task_history',(SELECT coalesce(jsonb_agg(to_jsonb(h) ORDER BY task_id,history_id),'[]') FROM task_status_history h),
 'audit',(SELECT coalesce(jsonb_agg(to_jsonb(a) ORDER BY audit_id),'[]') FROM audit_events a))::text`).Scan(&snapshot)
	authdb.Require(t, "chụp trạng thái PG trước và sau request lỗi", err)
	return snapshot
}

func TestProjectSetupHTTPPostgresStrictInputLeavesDataUnchanged(t *testing.T) {
	s := pstHTTPStructureFixture(t)
	f, h := s.Fixture, s.Handler
	path := fmt.Sprintf("/api/projects/%d", s.Project)
	spec := pstHTTPTaskSpec(s.Group, s.Skill)
	w := pcaHTTPCall(t, h, s.Lead, "POST", path+"/tasks", pstHTTPJSON(t, spec), 0, 201, "")
	task := pstHTTPObject(t, w, pstTaskDetailKeys)
	taskPath := fmt.Sprintf("/api/tasks/%d", int(task["task_id"].(float64)))
	authdb.Require(t, "snapshot task cho validation", json.Unmarshal(w.Body.Bytes(), &spec))
	create := pstHTTPJSON(t, spec)
	project := pstHTTPCreateBody(s.PM.EmployeeID, "STRICT")
	groupPath := fmt.Sprintf("/api/task-groups/%d", s.Group)
	before := pstHTTPStoredState(t, f)
	for _, tc := range []struct {
		name, method, path, body string
		actor                    authdb.Account
	}{
		{"root duplicate", "POST", "/api/projects", strings.TrimSuffix(project, "}") + `,"priority":"LOW"}`, s.Director},
		{"escaped duplicate", "POST", "/api/projects", strings.TrimSuffix(project, "}") + `,"pr\u0069ority":"LOW"}`, s.Director},
		{"server project field", "POST", "/api/projects", strings.TrimSuffix(project, "}") + `,"status":"PLANNING"}`, s.Director},
		{"NUL text", "POST", "/api/projects", strings.Replace(project, "Dự án tổng hợp", `Dự\u0000án`, 1), s.Director},
		{"invalid UTF8", "POST", "/api/projects", strings.Replace(project, "Dự án tổng hợp", string([]byte{0xff}), 1), s.Director},
		{"lone surrogate", "POST", "/api/projects", strings.Replace(project, "Dự án tổng hợp", `\ud800`, 1), s.Director},
		{"second JSON value", "POST", "/api/projects", project + `{}`, s.Director},
		{"invalid calendar date", "POST", "/api/projects", strings.Replace(project, "2026-12-01", "2026-02-30", 1), s.Director},
		{"nested before duplicate", "PATCH", path, fmt.Sprintf(`{"expected_before_values":{"technical_lead_employee_id":null,"technical_lead_employee_id":%d},"changes":{"technical_lead_employee_id":%d}}`, s.Lead.EmployeeID, s.PM.EmployeeID), s.PM},
		{"null appointed lead", "PATCH", path, `{"expected_before_values":{"technical_lead_employee_id":null},"changes":{"technical_lead_employee_id":null}}`, s.PM},
		{"group incomplete before", "PATCH", groupPath, `{"expected_before_values":{"group_name":"Nhóm mẫu"},"changes":{"group_name":"Mới","description":null}}`, s.Lead},
		{"nested mandatory duplicate", "POST", path + "/tasks", strings.Replace(create, `"is_mandatory":false`, `"is_mandatory":false,"is_mandatory":true`, 1), s.Lead},
		{"nested escaped duplicate", "POST", path + "/tasks", strings.Replace(create, `"weight":3`, `"weight":3,"w\u0065ight":4`, 1), s.Lead},
		{"mandatory null", "POST", path + "/tasks", strings.Replace(create, `"is_mandatory":false`, `"is_mandatory":null`, 1), s.Lead},
		{"mandatory missing", "POST", path + "/tasks", strings.Replace(create, `,"is_mandatory":false`, "", 1), s.Lead},
		{"numeric estimate", "POST", path + "/tasks", strings.Replace(create, `"estimate_hours":"1.50"`, `"estimate_hours":1.50`, 1), s.Lead},
		{"estimate extra decimal", "POST", path + "/tasks", strings.Replace(create, `"estimate_hours":"1.50"`, `"estimate_hours":"1.501"`, 1), s.Lead},
		{"fractional weight", "POST", path + "/tasks", strings.Replace(create, `"weight":3`, `"weight":3.1`, 1), s.Lead},
		{"server requirement ID", "POST", path + "/tasks", strings.Replace(create, `"weight":3`, `"weight":3,"task_req_id":1`, 1), s.Lead},
		{"task without whole before", "PATCH", taskPath, `{"expected_before_values":{"task_name":"Công việc mẫu"},"changes":` + create + `}`, s.Lead},
		{"task date in patch", "PATCH", taskPath, `{"expected_before_values":` + create + `,"changes":` + strings.TrimSuffix(create, "}") + `,"planned_start_date":null}}`, s.Lead},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pcaHTTPCall(t, h, tc.actor, tc.method, tc.path, tc.body, 0, 400, "VALIDATION_ERROR")
			if pstHTTPStoredState(t, f) != before {
				t.Fatal("input lỗi làm đổi dữ liệu setup hoặc audit/history")
			}
		})
	}
	for _, target := range []struct {
		actor authdb.Account
		path  string
	}{
		{s.Director, "/api/projects"}, {s.Director, "/api/project-manager-candidates"},
		{s.PM, path + "/technical-lead-candidates"}, {s.PM, path + "/task-groups"}, {s.PM, path + "/tasks"},
	} {
		for _, query := range []string{"q=a&q=b", "q=a&%71=b", "page=0", "page=2147483648", "page_size=101", "q=%ff", "q=%00", "actor_id=1", "q=" + url.QueryEscape(strings.Repeat("界", 151))} {
			pcaHTTPCall(t, h, target.actor, "GET", target.path+"?"+query, "", 0, 400, "VALIDATION_ERROR")
		}
	}
	for _, target := range []string{path, taskPath} {
		pcaHTTPCall(t, h, s.PM, "GET", target+"?page=1", "", 0, 400, "VALIDATION_ERROR")
	}
	for _, invalidID := range []string{"0", "-1", "2147483648", "x"} {
		pcaHTTPCall(t, h, s.Director, "GET", "/api/projects/"+invalidID, "", 0, 400, "VALIDATION_ERROR")
		pcaHTTPCall(t, h, s.PM, "GET", "/api/tasks/"+invalidID, "", 0, 400, "VALIDATION_ERROR")
	}
	if pstHTTPStoredState(t, f) != before {
		t.Fatal("query hoặc ID lỗi làm đổi dữ liệu")
	}
}

func TestProjectSetupHTTPPostgresBodyMediaAndMutationProtection(t *testing.T) {
	s := pstHTTPStructureFixture(t)
	f, h := s.Fixture, s.Handler
	path := fmt.Sprintf("/api/projects/%d", s.Project)
	spec := pstHTTPTaskSpec(s.Group, s.Skill)
	w := pcaHTTPCall(t, h, s.Lead, "POST", path+"/tasks", pstHTTPJSON(t, spec), 0, 201, "")
	task := pstHTTPObject(t, w, pstTaskDetailKeys)
	taskPath := fmt.Sprintf("/api/tasks/%d", int(task["task_id"].(float64)))
	authdb.Require(t, "snapshot task cho boundary", json.Unmarshal(w.Body.Bytes(), &spec))
	group := st.GroupValues{Name: "Nhóm mẫu"}
	newTask := spec
	newTask.Code = "LIMIT-TASK"
	mutations := []struct {
		actor                authdb.Account
		method, target, body string
		status               int
	}{
		{s.Director, "POST", "/api/projects", pstHTTPCreateBody(s.PM.EmployeeID, "LIMIT-PROJECT"), 201},
		{s.PM, "PATCH", path, pstHTTPAppointBody(&s.Lead.EmployeeID, s.Lead.EmployeeID), 200},
		{s.Lead, "POST", path + "/task-groups", `{"group_name":"Nhóm boundary"}`, 201},
		{s.Lead, "PATCH", fmt.Sprintf("/api/task-groups/%d", s.Group), pstHTTPJSON(t, map[string]any{"expected_before_values": group, "changes": group}), 200},
		{s.Lead, "POST", path + "/tasks", pstHTTPJSON(t, newTask), 201},
		{s.Lead, "PATCH", taskPath, pstHTTPJSON(t, map[string]any{"expected_before_values": spec, "changes": spec}), 200},
	}
	before := pstHTTPStoredState(t, f)
	for _, mutation := range mutations {
		for _, tc := range []struct {
			name   string
			edit   func(*http.Request)
			status int
			code   string
		}{
			{"missing Origin", func(r *http.Request) { r.Header.Del("Origin") }, 403, "FORBIDDEN"},
			{"cross Origin", func(r *http.Request) { r.Header.Set("Origin", "https://other.example.invalid") }, 403, "FORBIDDEN"},
			{"missing CSRF", func(r *http.Request) { r.Header.Del(csrfHeaderName) }, 403, "FORBIDDEN"},
			{"wrong CSRF", func(r *http.Request) { r.Header.Set(csrfHeaderName, "invalid") }, 403, "FORBIDDEN"},
			{"wrong media", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415, "UNSUPPORTED_MEDIA_TYPE"},
			{"duplicate media", func(r *http.Request) { r.Header.Add("Content-Type", "application/json") }, 415, "UNSUPPORTED_MEDIA_TYPE"},
			{"encoded body", func(r *http.Request) { r.Header.Set("Content-Encoding", "gzip") }, 415, "UNSUPPORTED_MEDIA_TYPE"},
		} {
			t.Run(mutation.method+mutation.target+tc.name, func(t *testing.T) {
				r := pcaIntegrationRequest(mutation.actor, mutation.method, mutation.target, mutation.body, 0)
				tc.edit(r)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				assertCatalogHTTP(t, w, tc.status, tc.code)
				if pstHTTPStoredState(t, f) != before {
					t.Fatal("bảo vệ HTTP lỗi làm đổi dữ liệu PG")
				}
			})
		}
	}
	for _, mutation := range mutations {
		// Đọc số byte thật dù request không có Content-Length; kiểm 413 trước lần ghi hợp lệ.
		for _, size := range []int{65537, 65536} {
			body := mutation.body + strings.Repeat(" ", size-len(mutation.body))
			r := pcaIntegrationRequest(mutation.actor, mutation.method, mutation.target, body, 0)
			r.ContentLength = -1
			r.Header.Del("Content-Length")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if size == 65537 {
				assertCatalogHTTP(t, w, 413, "PAYLOAD_TOO_LARGE")
				if pstHTTPStoredState(t, f) != before {
					t.Fatal("body 65537 byte làm đổi dữ liệu")
				}
			} else {
				assertCatalogHTTP(t, w, mutation.status, "")
				before = pstHTTPStoredState(t, f)
			}
		}
	}
	if pcaHTTPCount(t, f, `SELECT count(*) FROM projects`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM task_groups`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM tasks`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM task_requirements`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events`) != 3 || pcaHTTPCount(t, f, `SELECT count(*) FROM project_status_history`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM task_status_history`) != 2 {
		t.Fatal("boundary hoặc no-op làm sai số lần ghi")
	}
}

func TestProjectSetupHTTPPostgresAllThirteenRoutesRespectSessionGate(t *testing.T) {
	s := pstHTTPStructureFixture(t)
	f, h := s.Fixture, s.Handler
	limited := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "pst-gate-limited@example.invalid", Roles: []string{"DIRECTOR", "ADMIN", "HR"}, MustChangePassword: true})
	path := fmt.Sprintf("/api/projects/%d", s.Project)
	spec := pstHTTPTaskSpec(s.Group, s.Skill)
	w := pcaHTTPCall(t, h, s.Lead, "POST", path+"/tasks", pstHTTPJSON(t, spec), 0, 201, "")
	taskID := int(pstHTTPObject(t, w, pstTaskDetailKeys)["task_id"].(float64))
	authdb.Require(t, "snapshot task cho session gate", json.Unmarshal(w.Body.Bytes(), &spec))
	group := st.GroupValues{Name: "Nhóm mẫu"}
	before := pstHTTPStoredState(t, f)
	for _, route := range []struct{ method, path, body string }{
		{"GET", "/api/projects", ""}, {"POST", "/api/projects", pstHTTPCreateBody(s.PM.EmployeeID, "GATE")},
		{"GET", path, ""}, {"PATCH", path, pstHTTPAppointBody(&s.Lead.EmployeeID, s.PM.EmployeeID)},
		{"GET", "/api/project-manager-candidates", ""}, {"GET", path + "/technical-lead-candidates", ""},
		{"GET", path + "/task-groups", ""}, {"POST", path + "/task-groups", `{"group_name":"Từ chối"}`},
		{"PATCH", fmt.Sprintf("/api/task-groups/%d", s.Group), pstHTTPJSON(t, map[string]any{"expected_before_values": group, "changes": group})},
		{"GET", path + "/tasks", ""}, {"POST", path + "/tasks", pstHTTPJSON(t, spec)},
		{"GET", fmt.Sprintf("/api/tasks/%d", taskID), ""},
		{"PATCH", fmt.Sprintf("/api/tasks/%d", taskID), pstHTTPJSON(t, map[string]any{"expected_before_values": spec, "changes": spec})},
	} {
		pcaHTTPCall(t, h, limited, route.method, route.path, route.body, 0, 403, "PASSWORD_CHANGE_REQUIRED")
		r := pcaIntegrationRequest(s.Director, route.method, route.path, route.body, 0)
		r.Header.Del("Cookie")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		assertCatalogHTTP(t, w, 401, "UNAUTHENTICATED")
	}
	if pstHTTPStoredState(t, f) != before {
		t.Fatal("phiên thiếu/hạn chế làm đổi dữ liệu")
	}
	pcaHTTPExec(t, f, `DELETE FROM user_roles WHERE user_id=$1 AND role_code='DIRECTOR'`, s.Director.UserID)
	pcaHTTPCall(t, h, s.Director, "GET", "/api/project-manager-candidates", "", 0, 403, "FORBIDDEN")
	pcaHTTPCall(t, h, s.Director, "POST", "/api/projects", pstHTTPCreateBody(s.PM.EmployeeID, "LOST-ROLE"), 0, 403, "FORBIDDEN")
	pcaHTTPExec(t, f, `UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE user_id=$1`, s.PM.UserID)
	pcaHTTPCall(t, h, s.PM, "GET", path, "", 0, 401, "UNAUTHENTICATED")
	if pstHTTPStoredState(t, f) != before {
		t.Fatal("mất role/phiên làm đổi setup")
	}
}

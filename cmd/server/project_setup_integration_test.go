//go:build integration

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
)

func TestProjectSetupApplicationCompositionAndRealChunkedLimits(t *testing.T) {
	a := newAuthApp(t)
	f := a.fixture
	director := f.AddAccount(t, authdb.AccountOptions{Email: "composition-pst-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "composition-pst-pm@example.invalid", Roles: []string{"HR"}})
	f.AddAccount(t, authdb.AccountOptions{Email: "composition-pst-admin@example.invalid", Roles: []string{"ADMIN"}})
	directorCookie := a.login(t, "composition-pst-director@example.invalid", authdb.FixturePassword, nil)
	pmCookie := a.login(t, "composition-pst-pm@example.invalid", authdb.FixturePassword, nil)
	adminCookie := a.login(t, "composition-pst-admin@example.invalid", authdb.FixturePassword, nil)
	directorCSRF, pmCSRF := a.csrf(t, directorCookie), a.csrf(t, pmCookie)
	catalogCall(t, a, "GET", "/api/project-manager-candidates?q="+pm.EmployeeCode, directorCookie, "", nil, 200)
	projectBody := map[string]any{"project_code": "COMPOSITION", "project_name": "Dự án composition", "pm_employee_id": pm.EmployeeID, "start_date": "2026-12-01", "planned_end_date": "2026-12-31", "priority": "HIGH"}
	_, raw := catalogCall(t, a, "POST", "/api/projects", directorCookie, directorCSRF, projectBody, 201)
	var project struct {
		ID int `json:"project_id"`
		PM struct {
			EmployeeID int `json:"employee_id"`
		} `json:"pm"`
	}
	authdb.Require(t, "đọc project qua composition", json.Unmarshal(raw, &project))
	if project.ID < 1 || project.PM.EmployeeID != pm.EmployeeID || pm.EmployeeID == pm.UserID {
		t.Fatal("composition trộn user và employee")
	}
	path := fmt.Sprintf("/api/projects/%d", project.ID)
	catalogCall(t, a, "GET", "/api/projects", directorCookie, "", nil, 200)
	catalogCall(t, a, "GET", path, directorCookie, "", nil, 200)
	_, raw = catalogCall(t, a, "GET", path, adminCookie, "", nil, 404)
	assertErrorCode(t, raw, "NOT_FOUND")
	catalogCall(t, a, "GET", path+"/technical-lead-candidates", pmCookie, "", nil, 200)
	// PM tự kiêm PTCM; role HR không tự cấp quyền sửa cấu trúc.
	appoint := map[string]any{"expected_before_values": map[string]any{"technical_lead_employee_id": nil}, "changes": map[string]any{"technical_lead_employee_id": pm.EmployeeID}}
	catalogCall(t, a, "PATCH", path, pmCookie, pmCSRF, appoint, 200)
	_, raw = catalogCall(t, a, "POST", path+"/task-groups", pmCookie, pmCSRF, map[string]any{"group_name": "Nhóm composition", "description": nil}, 201)
	var group struct {
		ID int `json:"task_group_id"`
	}
	authdb.Require(t, "đọc nhóm composition", json.Unmarshal(raw, &group))
	catalogCall(t, a, "GET", path+"/task-groups", pmCookie, "", nil, 200)
	groupBefore := st.GroupValues{Name: "Nhóm composition"}
	groupChanges := st.GroupValues{Name: "Nhóm composition mới"}
	catalogCall(t, a, "PATCH", fmt.Sprintf("/api/task-groups/%d", group.ID), pmCookie, pmCSRF, map[string]any{"expected_before_values": groupBefore, "changes": groupChanges}, 200)
	var category, skill int
	authdb.Require(t, "danh mục kỹ năng tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name) VALUES('Composition skill') RETURNING category_id`).Scan(&category))
	authdb.Require(t, "kỹ năng tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skills(category_id,skill_name) VALUES($1,'Composition skill') RETURNING skill_id`, category).Scan(&skill))
	spec := st.Spec{GroupID: group.ID, Code: "COMP-TASK", Name: "Task composition", Description: "Đầu ra mẫu", Criteria: "Tiêu chí mẫu", Estimate: "2", Priority: "LOW", Requirements: []st.RequirementValue{{SkillID: skill, Level: "BASIC", Weight: 1, Mandatory: false}}}
	_, raw = catalogCall(t, a, "POST", path+"/tasks", pmCookie, pmCSRF, spec, 201)
	var task struct {
		ID int `json:"task_id"`
	}
	authdb.Require(t, "đọc task composition", json.Unmarshal(raw, &task))
	authdb.Require(t, "snapshot task composition", json.Unmarshal(raw, &spec))
	taskPath := fmt.Sprintf("/api/tasks/%d", task.ID)
	catalogCall(t, a, "GET", path+"/tasks", pmCookie, "", nil, 200)
	catalogCall(t, a, "GET", taskPath, pmCookie, "", nil, 200)
	changed := spec
	changed.Name = "Task composition mới"
	catalogCall(t, a, "PATCH", taskPath, pmCookie, pmCSRF, map[string]any{"expected_before_values": spec, "changes": changed}, 200)
	var projectHistory, taskHistory, audit int
	authdb.Require(t, "history project actor thật", f.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM project_status_history WHERE project_id=$1 AND actor_id=$2`, project.ID, director.UserID).Scan(&projectHistory))
	authdb.Require(t, "history task actor thật", f.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM task_status_history WHERE task_id=$1 AND actor_id=$2`, task.ID, pm.UserID).Scan(&taskHistory))
	authdb.Require(t, "audit xuyên composition", f.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM audit_events WHERE actor_id=$1`, pm.UserID).Scan(&audit))
	if projectHistory != 1 || taskHistory != 1 || audit != 4 {
		t.Fatal("13 route composition thiếu history/audit đúng actor")
	}

	projectBody["project_code"] = "CHUNKED"
	encodedProject, err := json.Marshal(projectBody)
	authdb.Require(t, "payload boundary composition", err)
	for _, endpoint := range []struct {
		path, body, token string
		cookie            *http.Cookie
		limit             int
	}{
		{"/api/projects", string(encodedProject), directorCSRF, directorCookie, 65536},
		{"/api/departments", `{"name":"Department chunked"}`, pmCSRF, pmCookie, 8192},
	} {
		for _, extra := range []int{1, 0} {
			payload := endpoint.body + strings.Repeat(" ", endpoint.limit+extra-len(endpoint.body))
			req, err := http.NewRequestWithContext(t.Context(), "POST", a.server.URL+endpoint.path, strings.NewReader(payload))
			authdb.Require(t, "request không Content-Length", err)
			req.ContentLength = -1
			req.AddCookie(endpoint.cookie)
			req.Header.Set("Origin", testOrigin)
			req.Header.Set("X-CSRF-Token", endpoint.token)
			req.Header.Set("Content-Type", "application/json")
			response, err := a.server.Client().Do(req)
			authdb.Require(t, "HTTP chunked qua socket thật", err)
			body, err := io.ReadAll(response.Body)
			response.Body.Close()
			authdb.Require(t, "đọc response chunked", err)
			expected := 201
			if extra == 1 {
				expected = 413
				assertErrorCode(t, body, "PAYLOAD_TOO_LARGE")
			}
			if response.StatusCode != expected || response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("Set-Cookie") != "" {
				t.Fatalf("boundary %s trả HTTP %d, cần %d", endpoint.path, response.StatusCode, expected)
			}
			var count int
			if endpoint.path == "/api/projects" {
				authdb.Require(t, "đếm project sau chunked", f.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM projects WHERE project_code='CHUNKED'`).Scan(&count))
			} else {
				authdb.Require(t, "đếm danh mục sau chunked", f.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM departments WHERE department_name='Department chunked'`).Scan(&count))
			}
			if (extra == 1 && count != 0) || (extra == 0 && count != 1) {
				t.Fatal("body quá giới hạn ghi dữ liệu hoặc body hợp lệ không persist")
			}
		}
	}
}

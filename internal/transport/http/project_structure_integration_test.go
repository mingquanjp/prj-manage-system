//go:build integration

package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
)

type pstHTTPSetup struct {
	Fixture            *authdb.Fixture
	Handler            http.Handler
	Director, PM, Lead authdb.Account
	Project, Group     int
	Skill              int
}

func pstHTTPStructureFixture(t *testing.T) pstHTTPSetup {
	t.Helper()
	f := authdb.NewFixture(t)
	s := pstHTTPSetup{Fixture: f, Handler: pstIntegrationRouter(t, f)}
	s.Director = pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "structure-director@example.invalid", Roles: []string{"DIRECTOR"}})
	s.PM = pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "structure-pm@example.invalid"})
	s.Lead = pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "structure-lead@example.invalid"})
	s.Project = pstHTTPCreate(t, s.Handler, s.Director, s.PM.EmployeeID, "STRUCTURE")
	path := fmt.Sprintf("/api/projects/%d", s.Project)
	pcaHTTPCall(t, s.Handler, s.PM, "PATCH", path, pstHTTPAppointBody(nil, s.Lead.EmployeeID), 0, 200, "")
	w := pcaHTTPCall(t, s.Handler, s.Lead, "POST", path+"/task-groups", `{"group_name":"Nhóm mẫu"}`, 0, 201, "")
	s.Group = int(pstHTTPObject(t, w, "task_group_id project_id group_name description")["task_group_id"].(float64))
	s.Skill = pstHTTPSkill(t, f, "Kỹ năng mẫu")
	return s
}

func TestProjectStructureHTTPPostgresResourceRightsAndTypedConflicts(t *testing.T) {
	s := pstHTTPStructureFixture(t)
	f, h := s.Fixture, s.Handler
	path := fmt.Sprintf("/api/projects/%d", s.Project)
	groupPath := fmt.Sprintf("/api/task-groups/%d", s.Group)
	spec := pstHTTPTaskSpec(s.Group, s.Skill)
	w := pcaHTTPCall(t, h, s.Lead, "POST", path+"/tasks", pstHTTPJSON(t, spec), 0, 201, "")
	task := pstHTTPObject(t, w, pstTaskDetailKeys)
	taskID := int(task["task_id"].(float64))
	taskPath := fmt.Sprintf("/api/tasks/%d", taskID)
	authdb.Require(t, "snapshot task HTTP", json.Unmarshal(w.Body.Bytes(), &spec))
	taskPatch := pstHTTPJSON(t, map[string]any{"expected_before_values": spec, "changes": spec})
	groupValues := st.GroupValues{Name: "Nhóm mẫu"}
	groupPatch := pstHTTPJSON(t, map[string]any{"expected_before_values": groupValues, "changes": groupValues})
	outsider := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "structure-admin-hr@example.invalid", Roles: []string{"ADMIN", "HR"}})
	w = pcaHTTPCall(t, h, outsider, "GET", "/api/projects", "", 0, 200, "")
	page := pstHTTPObject(t, w, "items total page page_size can_create_project")
	if page["total"] != float64(0) || page["can_create_project"] != false || len(page["items"].([]any)) != 0 {
		t.Fatal("ADMIN/HR mở quyền danh sách dự án")
	}
	for _, actor := range []authdb.Account{outsider, s.PM, s.Lead} {
		pcaHTTPCall(t, h, actor, "POST", "/api/projects", pstHTTPCreateBody(s.PM.EmployeeID, "DENIED"), 0, 403, "FORBIDDEN")
		pcaHTTPCall(t, h, actor, "GET", "/api/project-manager-candidates", "", 0, 403, "FORBIDDEN")
	}
	for _, suffix := range []string{"", "/task-groups", "/tasks", "/technical-lead-candidates"} {
		pcaHTTPCall(t, h, outsider, "GET", path+suffix, "", 0, 404, "NOT_FOUND")
		pcaHTTPCall(t, h, outsider, "GET", "/api/projects/2147483647"+suffix, "", 0, 404, "NOT_FOUND")
	}
	for _, actor := range []authdb.Account{s.Director, outsider} {
		pcaHTTPCall(t, h, actor, "GET", path+"/tasks", "", 0, 404, "NOT_FOUND")
		pcaHTTPCall(t, h, actor, "GET", taskPath, "", 0, 404, "NOT_FOUND")
		pcaHTTPCall(t, h, actor, "PATCH", groupPath, groupPatch, 0, 404, "NOT_FOUND")
		pcaHTTPCall(t, h, actor, "PATCH", taskPath, taskPatch, 0, 404, "NOT_FOUND")
	}
	pcaHTTPCall(t, h, s.Director, "PATCH", path, pstHTTPAppointBody(&s.Lead.EmployeeID, s.PM.EmployeeID), 0, 403, "FORBIDDEN")
	pcaHTTPCall(t, h, s.Director, "GET", path+"/technical-lead-candidates", "", 0, 403, "FORBIDDEN")
	pcaHTTPCall(t, h, s.PM, "POST", path+"/task-groups", `{"group_name":"Từ chối"}`, 0, 403, "FORBIDDEN")
	pcaHTTPCall(t, h, s.PM, "PATCH", groupPath, groupPatch, 0, 403, "FORBIDDEN")
	pcaHTTPCall(t, h, s.PM, "POST", path+"/tasks", pstHTTPJSON(t, spec), 0, 403, "FORBIDDEN")
	pcaHTTPCall(t, h, s.PM, "PATCH", taskPath, taskPatch, 0, 403, "FORBIDDEN")
	clientCode := strings.TrimSuffix(pstHTTPJSON(t, spec), "}") + `,"task_code":"CLIENT-1"}`
	pcaHTTPCall(t, h, s.Lead, "POST", path+"/tasks", clientCode, 0, 400, "VALIDATION_ERROR")
	badReference := spec
	badReference.Requirements = []st.RequirementValue{{SkillID: 2147483647, Level: "BASIC", Weight: 1, Mandatory: false}}

	pcaHTTPCall(t, h, s.Lead, "POST", path+"/tasks", pstHTTPJSON(t, badReference), 0, 409, "REFERENCE_CONFLICT")
	pcaHTTPCall(t, h, s.PM, "PATCH", path, pstHTTPAppointBody(nil, s.PM.EmployeeID), 0, 409, "STALE_DATA")
	inactive := f.AddAccount(t, authdb.AccountOptions{Email: "structure-inactive@example.invalid", EmploymentStatus: "INACTIVE"})
	pcaHTTPCall(t, h, s.Director, "POST", "/api/projects", pstHTTPCreateBody(inactive.EmployeeID, "INACTIVE-PM"), 0, 409, "TARGET_INELIGIBLE")
	pcaHTTPCall(t, h, s.PM, "PATCH", path, pstHTTPAppointBody(&s.Lead.EmployeeID, inactive.EmployeeID), 0, 409, "TARGET_INELIGIBLE")

	other := pstHTTPCreate(t, h, s.Director, s.PM.EmployeeID, "OTHER")
	otherPath := fmt.Sprintf("/api/projects/%d", other)
	pcaHTTPCall(t, h, s.PM, "PATCH", otherPath, pstHTTPAppointBody(nil, s.Lead.EmployeeID), 0, 200, "")
	w = pcaHTTPCall(t, h, s.Lead, "POST", otherPath+"/task-groups", `{"group_name":"Nhóm khác dự án"}`, 0, 201, "")
	foreignGroup := int(pstHTTPObject(t, w, "task_group_id project_id group_name description")["task_group_id"].(float64))
	badReference = spec
	badReference.GroupID = foreignGroup

	pcaHTTPCall(t, h, s.Lead, "POST", path+"/tasks", pstHTTPJSON(t, badReference), 0, 409, "REFERENCE_CONFLICT")
	pcaHTTPCall(t, h, s.PM, "GET", fmt.Sprintf("%s/tasks?group_id=%d", path, foreignGroup), "", 0, 404, "NOT_FOUND")
	// Dấu mốc và assignee là fixture guard; không chứng minh luồng phân công thật.
	pcaHTTPExec(t, f, `UPDATE tasks SET status='IN_PROGRESS',current_assignee_id=$2 WHERE task_id=$1`, taskID, s.PM.EmployeeID)
	pcaHTTPCall(t, h, s.PM, "PATCH", path, pstHTTPAppointBody(&s.Lead.EmployeeID, s.PM.EmployeeID), 0, 409, "RESPONSIBILITY_CONFLICT")
	pcaHTTPExec(t, f, `UPDATE tasks SET status='PENDING_ASSIGNMENT',current_assignee_id=NULL,first_assigned_at=clock_timestamp() WHERE task_id=$1`, taskID)
	w = pcaHTTPCall(t, h, s.PM, "GET", taskPath, "", 0, 200, "")
	if pstHTTPObject(t, w, pstTaskDetailKeys)["spec_frozen"] != true {
		t.Fatal("GET không phản ánh dấu mốc khóa đặc tả")
	}
	pcaHTTPCall(t, h, s.Lead, "PATCH", taskPath, taskPatch, 0, 409, "SPEC_FROZEN")
	pcaHTTPExec(t, f, `UPDATE tasks SET first_assigned_at=NULL WHERE task_id=$1`, taskID)
	pcaHTTPExec(t, f, `UPDATE projects SET status='CLOSED' WHERE project_id=$1`, s.Project)
	pcaHTTPCall(t, h, s.Lead, "PATCH", taskPath, taskPatch, 0, 409, "PROJECT_NOT_EDITABLE")
	pcaHTTPCall(t, h, s.Lead, "PATCH", groupPath, groupPatch, 0, 409, "PROJECT_NOT_EDITABLE")
	pcaHTTPCall(t, h, s.PM, "PATCH", path, pstHTTPAppointBody(&s.Lead.EmployeeID, s.Lead.EmployeeID), 0, 409, "PROJECT_NOT_EDITABLE")
	pcaHTTPCall(t, h, s.PM, "GET", path+"/technical-lead-candidates", "", 0, 409, "PROJECT_NOT_EDITABLE")
	pcaHTTPCall(t, h, s.PM, "GET", path+"/tasks", "", 0, 200, "")
	if pcaHTTPCount(t, f, `SELECT count(*) FROM projects`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM task_groups`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM tasks`) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM task_requirements`) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM project_status_history`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM task_status_history`) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events`) != 4 {
		t.Fatal("mutation bị từ chối làm đổi row hoặc history/audit")
	}
	pcaHTTPExec(t, f, `UPDATE projects SET status='PLANNING' WHERE project_id=$1`, s.Project)
	// Trách nhiệm mới có hiệu lực ở request kế tiếp; role không giữ quyền PTCM cũ.
	pcaHTTPCall(t, h, s.PM, "PATCH", path, pstHTTPAppointBody(&s.Lead.EmployeeID, s.PM.EmployeeID), 0, 200, "")
	pcaHTTPCall(t, h, s.Lead, "GET", path, "", 0, 404, "NOT_FOUND")
	pcaHTTPCall(t, h, s.Lead, "GET", taskPath, "", 0, 404, "NOT_FOUND")
	pcaHTTPCall(t, h, s.Lead, "PATCH", taskPath, taskPatch, 0, 404, "NOT_FOUND")
	pcaHTTPCall(t, h, s.PM, "PATCH", taskPath, taskPatch, 0, 200, "")
}

func TestProjectSetupHTTPPostgresTimeoutUnknownCommitAndRollback(t *testing.T) {
	t.Run("read timeout", func(t *testing.T) {
		s := pstHTTPStructureFixture(t)
		pool := s.Fixture.DB.Pool(t)
		defer pool.Close()
		locker := s.Fixture.DB.Connect(t)
		tx, err := locker.Begin(t.Context())
		authdb.Require(t, "mở barrier timeout PST", err)
		defer tx.Rollback(t.Context())
		_, err = tx.Exec(t.Context(), `LOCK TABLE task_groups IN ACCESS EXCLUSIVE MODE`)
		authdb.Require(t, "khóa projection nhóm trước request", err)
		h := pstIntegrationRouterDB(t, s.Fixture, pool, 100*time.Millisecond)
		pcaHTTPCall(t, h, s.PM, "GET", fmt.Sprintf("/api/projects/%d/task-groups", s.Project), "", 0, 503, "SERVICE_UNAVAILABLE")
	})
	t.Run("project commit reply lost", func(t *testing.T) {
		f := authdb.NewFixture(t)
		director := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "lost-project-director@example.invalid", Roles: []string{"DIRECTOR"}})
		pm := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "lost-project-pm@example.invalid"})
		// Wrapper chỉ làm mất phản hồi sau Commit PG thật; không phải outage vật lý.
		h := pstIntegrationRouterDB(t, f, accountHTTPLostReplyDB{f.DB.Conn}, 5*time.Second)
		w := pcaHTTPCall(t, h, director, "POST", "/api/projects", pstHTTPCreateBody(pm.EmployeeID, "LOST-PROJECT"), 0, 503, "COMMIT_OUTCOME_UNKNOWN")
		if strings.Contains(w.Body.String(), "project_id") || strings.Contains(w.Body.String(), "LOST-PROJECT") {
			t.Fatal("commit chưa rõ trả success hoặc dữ liệu dự án")
		}
		if pcaHTTPCount(t, f, `SELECT count(*) FROM projects WHERE project_code='LOST-PROJECT'`) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM project_status_history`) != 1 {
			t.Fatal("unknown commit không nguyên tử hoặc tự retry")
		}
		w = pcaHTTPCall(t, pstIntegrationRouter(t, f), pm, "GET", "/api/projects?q=LOST-PROJECT", "", 0, 200, "")
		if pstHTTPObject(t, w, "items total page page_size can_create_project")["total"] != float64(1) {
			t.Fatal("GET không đối soát project đã commit")
		}
	})
	t.Run("task commit reply lost", func(t *testing.T) {
		s := pstHTTPStructureFixture(t)
		h := pstIntegrationRouterDB(t, s.Fixture, accountHTTPLostReplyDB{s.Fixture.DB.Conn}, 5*time.Second)
		path := fmt.Sprintf("/api/projects/%d/tasks", s.Project)
		pcaHTTPCall(t, h, s.Lead, "POST", path, pstHTTPJSON(t, pstHTTPTaskSpec(s.Group, s.Skill)), 0, 503, "COMMIT_OUTCOME_UNKNOWN")
		for _, table := range []string{"tasks", "task_requirements", "task_status_history"} {
			if pcaHTTPCount(t, s.Fixture, "SELECT count(*) FROM "+table) != 1 {
				t.Fatal("unknown task commit mất dữ liệu hoặc tự retry")
			}
		}
		w := pcaHTTPCall(t, s.Handler, s.PM, "GET", path, "", 0, 200, "")
		if pstHTTPObject(t, w, "items total page page_size")["total"] != float64(1) {
			t.Fatal("GET không đối soát task đã commit")
		}
	})
	t.Run("task history fault", func(t *testing.T) {
		s := pstHTTPStructureFixture(t)
		// Trigger chặn history trong transaction thật để kiểm rollback toàn bộ task.
		pcaHTTPExec(t, s.Fixture, `CREATE FUNCTION pst_http_history_fault() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'controlled history fault' USING ERRCODE='23514'; END$$`)
		pcaHTTPExec(t, s.Fixture, `CREATE TRIGGER pst_http_history_fault BEFORE INSERT ON task_status_history FOR EACH ROW EXECUTE FUNCTION pst_http_history_fault()`)
		pcaHTTPCall(t, s.Handler, s.Lead, "POST", fmt.Sprintf("/api/projects/%d/tasks", s.Project), pstHTTPJSON(t, pstHTTPTaskSpec(s.Group, s.Skill)), 0, 500, "INTERNAL_ERROR")
		for _, table := range []string{"tasks", "task_requirements", "task_status_history"} {
			if pcaHTTPCount(t, s.Fixture, "SELECT count(*) FROM "+table) != 0 {
				t.Fatal("history lỗi để lại task hoặc requirements")
			}
		}
	})
	t.Run("group audit fault", func(t *testing.T) {
		s := pstHTTPStructureFixture(t)
		pcaHTTPExec(t, s.Fixture, `CREATE FUNCTION pst_http_audit_fault() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'controlled audit fault' USING ERRCODE='23514'; END$$`)
		pcaHTTPExec(t, s.Fixture, `CREATE TRIGGER pst_http_audit_fault BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION pst_http_audit_fault()`)
		pcaHTTPCall(t, s.Handler, s.Lead, "POST", fmt.Sprintf("/api/projects/%d/task-groups", s.Project), `{"group_name":"Không được lưu"}`, 0, 500, "INTERNAL_ERROR")
		if pcaHTTPCount(t, s.Fixture, `SELECT count(*) FROM task_groups`) != 1 || pcaHTTPCount(t, s.Fixture, `SELECT count(*) FROM audit_events`) != 2 {
			t.Fatal("audit lỗi để lại nhóm hoặc sự kiện nửa chừng")
		}
	})
}

func TestProjectStructureHTTPAutomaticTaskCode(t *testing.T) {
	s := pstHTTPStructureFixture(t)
	path := fmt.Sprintf("/api/projects/%d/tasks", s.Project)
	spec := pstHTTPTaskSpec(s.Group, s.Skill)
	body := pstHTTPJSON(t, spec)
	w := pcaHTTPCall(t, s.Handler, s.Lead, "POST", path, body, 0, 201, "")
	task := pstHTTPObject(t, w, pstTaskDetailKeys)
	if task["task_code"] != "STRUCTURE-1" {
		t.Fatal("HTTP không trả mã server cấp")
	}
	taskPath := fmt.Sprintf("/api/tasks/%d", int(task["task_id"].(float64)))
	injected := strings.TrimSuffix(body, "}") + `,"task_code":"CLIENT-1"}`
	pcaHTTPCall(t, s.Handler, s.Lead, "POST", path, injected, 0, 400, "VALIDATION_ERROR")
	for _, patch := range []string{
		`{"expected_before_values":` + body + `,"changes":` + injected + `}`,
		`{"expected_before_values":` + injected + `,"changes":` + body + `}`,
	} {
		pcaHTTPCall(t, s.Handler, s.Lead, "PATCH", taskPath, patch, 0, 400, "VALIDATION_ERROR")
	}
	w = pcaHTTPCall(t, s.Handler, s.Lead, "GET", taskPath, "", 0, 200, "")
	if pstHTTPObject(t, w, pstTaskDetailKeys)["task_code"] != "STRUCTURE-1" {
		t.Fatal("input bị từ chối vẫn đổi mã")
	}
	w = pcaHTTPCall(t, s.Handler, s.Lead, "POST", path, body, 0, 201, "")
	if pstHTTPObject(t, w, pstTaskDetailKeys)["task_code"] != "STRUCTURE-2" {
		t.Fatal("input lỗi vẫn tiêu thụ mã")
	}
}

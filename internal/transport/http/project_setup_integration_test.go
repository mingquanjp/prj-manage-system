//go:build integration

package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	"ai-staffing/internal/service/auth"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
	"github.com/jackc/pgx/v5"
)

func pstIntegrationRouter(t *testing.T, f *authdb.Fixture) http.Handler {
	t.Helper()
	return pstIntegrationRouterDB(t, f, f.DB.Conn, 5*time.Second)
}

func pstIntegrationRouterDB(t *testing.T, f *authdb.Fixture, db interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}, timeout time.Duration) http.Handler {
	t.Helper()
	clock := csrfTestClock{time.Now().UTC()}
	sessions := postgres.NewAuthRepository(f.DB.Conn, clock)
	projects, err := postgres.NewProjectRepository(db, timeout)
	authdb.Require(t, "dựng adapter dự án thật", err)
	structure, err := postgres.NewProjectStructureRepository(db, timeout)
	authdb.Require(t, "dựng adapter nhóm và task thật", err)
	h, err := NewAuthRouter(fakeHealth{}, "dev", loginTestOrigin, AuthServices{
		Sessions: auth.NewService(sessions, clock), Login: auth.NewLoginService(sessions, clock, 8*time.Hour),
		PasswordChange: auth.NewPasswordChangeService(sessions, clock), Clock: clock,
		ProjectSetup: ps.NewService(projects), ProjectStructure: st.NewService(structure),
	})
	authdb.Require(t, "dựng HTTP PST với phiên và PostgreSQL thật", err)
	return h
}

func pstHTTPJSON(t *testing.T, body any) string {
	t.Helper()
	raw, err := json.Marshal(body)
	authdb.Require(t, "mã hóa payload PST tổng hợp", err)
	return string(raw)
}

func pstHTTPObject(t *testing.T, w *httptest.ResponseRecorder, keys string) map[string]any {
	t.Helper()
	var body map[string]any
	authdb.Require(t, "đọc DTO PST", json.Unmarshal(w.Body.Bytes(), &body))
	pstHTTPKeys(t, body, keys)
	return body
}

func pstHTTPKeys(t *testing.T, object map[string]any, keys string) {
	t.Helper()
	allowed := strings.Fields(keys)
	if len(object) != len(allowed) {
		t.Fatal("DTO PST không đúng projection canonical")
	}
	for _, key := range allowed {
		if _, exists := object[key]; !exists {
			t.Fatalf("DTO PST thiếu trường %s", key)
		}
	}
}

const pstProjectInfoKeys = "project_id project_code project_name description note start_date planned_end_date original_start_date original_end_date priority status pm technical_lead progress permissions"
const pstProjectSummaryKeys = "project_id project_code project_name start_date planned_end_date priority status pm technical_lead progress permissions"
const pstTaskSummaryKeys = "task_id project_id task_group_id group_name task_code task_name estimate_hours priority status planned_start_date planned_end_date spec_frozen"
const pstTaskDetailKeys = pstTaskSummaryKeys + " description acceptance_criteria original_start_date original_end_date first_assigned_at requirements"

func pstHTTPCreateBody(pm int, code string) string {
	return fmt.Sprintf(`{"project_code":%q,"project_name":" Dự án tổng hợp ","pm_employee_id":%d,"start_date":"2026-12-01","planned_end_date":"2026-12-31","priority":"HIGH","description":"\u3000Mô tả dự án\u00a0","note":"\u3000"}`, code, pm)
}

func pstHTTPCreate(t *testing.T, h http.Handler, director authdb.Account, pm int, code string) int {
	t.Helper()
	w := pcaHTTPCall(t, h, director, "POST", "/api/projects", pstHTTPCreateBody(pm, code), 0, 201, "")
	return int(pstHTTPObject(t, w, pstProjectInfoKeys)["project_id"].(float64))
}

func pstHTTPAppointBody(before *int, employee int) string {
	old := "null"
	if before != nil {
		old = fmt.Sprint(*before)
	}
	return fmt.Sprintf(`{"expected_before_values":{"technical_lead_employee_id":%s},"changes":{"technical_lead_employee_id":%d}}`, old, employee)
}

func pstHTTPSkill(t *testing.T, f *authdb.Fixture, name string) int {
	t.Helper()
	var category, skill int
	authdb.Require(t, "tạo danh mục kỹ năng tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name) VALUES($1) RETURNING category_id`, name).Scan(&category))
	authdb.Require(t, "tạo kỹ năng tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skills(category_id,skill_name) VALUES($1,$2) RETURNING skill_id`, category, name).Scan(&skill))
	return skill
}

func pstHTTPTaskSpec(group, skill int) st.Spec {
	return st.Spec{GroupID: group, Code: "TASK%_", Name: "Công việc mẫu", Description: "Đầu ra kiểm được", Criteria: "Tiêu chí nghiệm thu", Estimate: "1.5", Priority: "HIGH", Requirements: []st.RequirementValue{{SkillID: skill, Level: "INTERMEDIATE", Weight: 3, Mandatory: false}}}
}

func TestProjectSetupHTTPPostgresDirectorPMLeadAndCanonicalDTO(t *testing.T) {
	f := authdb.NewFixture(t)
	director := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "pst-http-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "pst-http-pm@example.invalid"})
	lead := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "pst-http-lead@example.invalid"})
	// Ứng viên đủ điều kiện không cần có phiên đăng nhập đang mở.
	unlogged := f.AddAccount(t, authdb.AccountOptions{Email: "pst-http-unlogged@example.invalid"})
	h := pstIntegrationRouter(t, f)
	w := pcaHTTPCall(t, h, director, "GET", "/api/project-manager-candidates?q="+unlogged.EmployeeCode, "", 0, 200, "")
	page := pstHTTPObject(t, w, "items total page page_size")
	items := page["items"].([]any)
	if page["total"] != float64(1) || len(items) != 1 {
		t.Fatal("picker không giữ người hợp lệ chưa có phiên")
	}
	candidate := items[0].(map[string]any)
	pstHTTPKeys(t, candidate, "employee_id employee_code fullname position_name department_name job_level_name")
	if candidate["employee_id"] != float64(unlogged.EmployeeID) || candidate["department_name"] != nil || candidate["job_level_name"] != nil {
		t.Fatal("picker nhầm user/employee hoặc làm mất nullable label")
	}

	w = pcaHTTPCall(t, h, director, "POST", "/api/projects", pstHTTPCreateBody(pm.EmployeeID, "\u3000PST%_\u3000"), 0, 201, "")
	project := pstHTTPObject(t, w, pstProjectInfoKeys)
	id := int(project["project_id"].(float64))
	path := fmt.Sprintf("/api/projects/%d", id)
	if project["project_code"] != "PST%_" || project["project_name"] != "Dự án tổng hợp" || project["description"] != "Mô tả dự án" || project["note"] != nil || project["technical_lead"] != nil || project["status"] != "PLANNING" || project["original_start_date"] != "2026-12-01" || project["original_end_date"] != "2026-12-31" {
		t.Fatal("project create không chuẩn hóa hoặc chụp ngày gốc")
	}
	pmLabel := project["pm"].(map[string]any)
	pstHTTPKeys(t, pmLabel, "employee_id employee_code fullname")
	pstHTTPKeys(t, project["progress"].(map[string]any), "done_or_closed total_effective percent")
	pstHTTPKeys(t, project["permissions"].(map[string]any), "appoint_technical_lead read_structure edit_structure")
	if pmLabel["employee_id"] != float64(pm.EmployeeID) || pm.EmployeeID == pm.UserID || project["progress"].(map[string]any)["percent"] != nil || project["permissions"].(map[string]any)["read_structure"] != false {
		t.Fatal("project projection mở nhầm cấu trúc hoặc trộn định danh")
	}
	if pcaHTTPCount(t, f, `SELECT count(*) FROM project_status_history WHERE project_id=$1 AND actor_id=$2 AND old_status IS NULL AND new_status='PLANNING'`, id, director.UserID) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events`) != 0 {
		t.Fatal("tạo project thiếu history hoặc ghi trùng audit")
	}
	pcaHTTPCall(t, h, director, "POST", "/api/projects", pstHTTPCreateBody(pm.EmployeeID, "PST%_"), 0, 409, "PROJECT_CODE_CONFLICT")
	w = pcaHTTPCall(t, h, director, "GET", "/api/projects?q=%25_&status=PLANNING", "", 0, 200, "")
	page = pstHTTPObject(t, w, "items total page page_size can_create_project")
	if page["total"] != float64(1) || page["can_create_project"] != true {
		t.Fatal("project list sai tìm literal hoặc quyền collection")
	}
	pstHTTPKeys(t, page["items"].([]any)[0].(map[string]any), pstProjectSummaryKeys)
	w = pcaHTTPCall(t, h, pm, "GET", path+"/technical-lead-candidates?q="+lead.EmployeeCode, "", 0, 200, "")
	page = pstHTTPObject(t, w, "items total page page_size")
	if page["total"] != float64(1) {
		t.Fatal("PM không lấy được ứng viên PTCM")
	}
	pcaHTTPCall(t, h, pm, "PATCH", path, pstHTTPAppointBody(nil, lead.EmployeeID), 0, 200, "")
	pcaHTTPCall(t, h, pm, "PATCH", path, pstHTTPAppointBody(&lead.EmployeeID, lead.EmployeeID), 0, 200, "")
	if pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events WHERE operation='PROJECT_TECHNICAL_LEAD_CHANGED' AND actor_id=$1`, pm.UserID) != 1 {
		t.Fatal("no-op chỉ định PTCM ghi thêm audit")
	}
	for _, actor := range []authdb.Account{director, pm, lead} {
		w = pcaHTTPCall(t, h, actor, "GET", path, "", 0, 200, "")
		info := pstHTTPObject(t, w, pstProjectInfoKeys)
		permissions := info["permissions"].(map[string]any)
		if permissions["read_structure"] != (actor != director) || permissions["appoint_technical_lead"] != (actor == pm) || permissions["edit_structure"] != (actor == lead) {
			t.Fatal("capability không theo trách nhiệm hiện hành")
		}
	}

	w = pcaHTTPCall(t, h, lead, "POST", path+"/task-groups", `{"group_name":"\u3000Nhóm %_\u00a0","description":"\u3000"}`, 0, 201, "")
	group := pstHTTPObject(t, w, "task_group_id project_id group_name description")
	groupID := int(group["task_group_id"].(float64))
	if group["group_name"] != "Nhóm %_" || group["description"] != nil || group["project_id"] != float64(id) {
		t.Fatal("nhóm không chuẩn hóa hoặc sai project")
	}
	groupPath := fmt.Sprintf("/api/task-groups/%d", groupID)
	before := st.GroupValues{Name: "Nhóm %_"}
	noop := map[string]any{"expected_before_values": before, "changes": before}
	pcaHTTPCall(t, h, lead, "PATCH", groupPath, pstHTTPJSON(t, noop), 0, 200, "")
	changedGroup := st.GroupValues{Name: "Nhóm đã sửa %_"}
	patchGroup := pstHTTPJSON(t, map[string]any{"expected_before_values": before, "changes": changedGroup})
	w = pcaHTTPCall(t, h, lead, "PATCH", groupPath, patchGroup, 0, 200, "")
	if pstHTTPObject(t, w, "task_group_id project_id group_name description")["task_group_id"] != float64(groupID) {
		t.Fatal("đổi tên nhóm làm mất ID")
	}
	pcaHTTPCall(t, h, lead, "PATCH", groupPath, patchGroup, 0, 409, "STALE_DATA")
	pcaHTTPCall(t, h, lead, "POST", path+"/task-groups", `{"group_name":"Nhóm đã sửa %_"}`, 0, 409, "GROUP_NAME_CONFLICT")
	w = pcaHTTPCall(t, h, pm, "GET", path+"/task-groups?q=%25_&page=2&page_size=1", "", 0, 200, "")
	page = pstHTTPObject(t, w, "items total page page_size")
	if page["total"] != float64(1) || len(page["items"].([]any)) != 0 || page["page"] != float64(2) {
		t.Fatal("trang nhóm rỗng mất total hoặc tìm thành wildcard")
	}

	skill := pstHTTPSkill(t, f, "Kỹ năng A")
	secondSkill := pstHTTPSkill(t, f, "Kỹ năng B")
	spec := pstHTTPTaskSpec(groupID, skill)
	spec.Requirements = append(spec.Requirements, st.RequirementValue{SkillID: secondSkill, Level: "EXPERT", Weight: 5, Mandatory: true})
	create := struct {
		st.Spec
		Start string `json:"planned_start_date"`
		End   string `json:"planned_end_date"`
	}{spec, "2026-12-02", "2026-12-20"}
	w = pcaHTTPCall(t, h, lead, "POST", path+"/tasks", pstHTTPJSON(t, create), 0, 201, "")
	task := pstHTTPObject(t, w, pstTaskDetailKeys)
	taskID := int(task["task_id"].(float64))
	taskPath := fmt.Sprintf("/api/tasks/%d", taskID)
	if task["estimate_hours"] != "1.50" || task["status"] != "PENDING_ASSIGNMENT" || task["spec_frozen"] != false || task["first_assigned_at"] != nil || task["original_start_date"] != create.Start || task["original_end_date"] != create.End {
		t.Fatal("task create mất decimal, trạng thái hoặc ngày gốc")
	}
	requirements := task["requirements"].([]any)
	for _, requirement := range requirements {
		pstHTTPKeys(t, requirement.(map[string]any), "task_req_id skill_id skill_name category_id category_name required_level weight is_mandatory")
	}
	if len(requirements) != 2 || requirements[0].(map[string]any)["is_mandatory"] != false || requirements[1].(map[string]any)["is_mandatory"] != true {
		t.Fatal("requirement không giữ false tường minh hoặc thứ tự canonical")
	}
	oldRequirementID := requirements[0].(map[string]any)["task_req_id"]
	var snapshot st.Spec
	authdb.Require(t, "đọc whole before từ GET DTO", json.Unmarshal(w.Body.Bytes(), &snapshot))
	reordered := snapshot
	reordered.Requirements = []st.RequirementValue{snapshot.Requirements[1], snapshot.Requirements[0]}
	pcaHTTPCall(t, h, lead, "PATCH", taskPath, pstHTTPJSON(t, map[string]any{"expected_before_values": reordered, "changes": snapshot}), 0, 200, "")
	changes := snapshot
	changes.Name = "Công việc đã sửa"
	changes.Estimate = "2.5"
	changes.Requirements = append([]st.RequirementValue(nil), snapshot.Requirements[:1]...)
	changes.Requirements[0].Weight = 4
	patchTask := pstHTTPJSON(t, map[string]any{"expected_before_values": snapshot, "changes": changes})
	w = pcaHTTPCall(t, h, lead, "PATCH", taskPath, patchTask, 0, 200, "")
	task = pstHTTPObject(t, w, pstTaskDetailKeys)
	requirements = task["requirements"].([]any)
	if task["task_id"] != float64(taskID) || task["estimate_hours"] != "2.50" || len(requirements) != 1 || requirements[0].(map[string]any)["task_req_id"] != oldRequirementID || requirements[0].(map[string]any)["weight"] != float64(4) {
		t.Fatal("sửa task mất ID requirement còn lại hoặc decimal")
	}
	pcaHTTPCall(t, h, lead, "PATCH", taskPath, patchTask, 0, 409, "STALE_DATA")
	w = pcaHTTPCall(t, h, pm, "GET", taskPath, "", 0, 200, "")
	reloaded := pstHTTPObject(t, w, pstTaskDetailKeys)
	if reloaded["task_name"] != changes.Name || reloaded["original_start_date"] != create.Start {
		t.Fatal("reload không giữ đặc tả và ngày gốc")
	}
	w = pcaHTTPCall(t, h, pm, "GET", fmt.Sprintf("%s/tasks?group_id=%d&status=PENDING_ASSIGNMENT&q=%%25_", path, groupID), "", 0, 200, "")
	page = pstHTTPObject(t, w, "items total page page_size")
	if page["total"] != float64(1) || len(page["items"].([]any)) != 1 {
		t.Fatal("lọc task/count không đúng")
	}
	pstHTTPKeys(t, page["items"].([]any)[0].(map[string]any), pstTaskSummaryKeys)
	if pcaHTTPCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1 AND actor_id=$2 AND old_status IS NULL AND new_status='PENDING_ASSIGNMENT'`, taskID, lead.UserID) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events WHERE entity_type='TASK' AND operation='TASK_SPEC_UPDATED' AND actor_id=$1`, lead.UserID) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events WHERE entity_type='TASK_GROUP'`) != 2 {
		t.Fatal("history/audit sai actor, trùng no-op hoặc thiếu ghi nhận")
	}
	if pcaHTTPCount(t, f, `SELECT count(*) FROM notifications`) != 0 || pcaHTTPCount(t, f, `SELECT count(*) FROM assignments`) != 0 {
		t.Fatal("setup tạo notification hoặc assignment ngoài phạm vi")
	}
}

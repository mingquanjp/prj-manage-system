//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	pst "ai-staffing/internal/service/projectsetup"
	"ai-staffing/internal/testutil/authdb"
	"github.com/jackc/pgx/v5"
)

func projectService(t *testing.T, db interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}) *pst.Service {
	t.Helper()
	r, e := postgres.NewProjectRepository(db, 10*time.Second)
	authdb.Require(t, "khởi tạo adapter dự án", e)
	return pst.NewService(r)
}
func projectCommand(actor, pm int, code string) pst.CreateCommand {
	return pst.CreateCommand{ActorID: actor, PMEmployeeID: pm, Code: code, Name: "Dự án " + code, StartDate: "2026-12-01", EndDate: "2026-12-31", Priority: "MEDIUM"}
}
func projectCreate(t *testing.T, s *pst.Service, actor, pm int, code string) pst.Info {
	t.Helper()
	p, e := s.Create(t.Context(), projectCommand(actor, pm, code))
	authdb.Require(t, "tạo dự án fixture qua adapter", e)
	return p
}
func projectError(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("muốn lỗi %v; không in lỗi DB thô", want)
	}
}
func projectExec(t *testing.T, f *authdb.Fixture, sql string, args ...any) {
	t.Helper()
	_, e := f.DB.Conn.Exec(t.Context(), sql, args...)
	authdb.Require(t, "ghi dữ liệu tổng hợp", e)
}
func projectTask(t *testing.T, f *authdb.Fixture, project int, code, status string, assignee *int) int {
	t.Helper()
	ctx := t.Context()
	var group, task int
	authdb.Require(t, "nhóm fixture", f.DB.Conn.QueryRow(ctx, `INSERT INTO task_groups(project_id,group_name)VALUES($1,$2)RETURNING task_group_id`, project, code).Scan(&group))
	// Fixture chỉ kiểm progress/guard trách nhiệm; không thay adapter assignment hoặc task runtime.
	authdb.Require(t, "task fixture", f.DB.Conn.QueryRow(ctx, `INSERT INTO tasks(project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours,status,current_assignee_id)
 VALUES($1,$2,$3,$3,'Đầu ra','Tiêu chí',1,$4,$5)RETURNING task_id`, project, group, code, status, assignee).Scan(&task))
	return task
}
func TestProjectCreateVisibilityCandidatesAndProgress(t *testing.T) {
	f := authdb.NewFixture(t)
	ctx := t.Context()
	s := projectService(t, f.DB.Conn)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "pst-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "pst-pm@example.invalid"})
	lead := f.AddAccount(t, authdb.AccountOptions{Email: "pst-lead@example.invalid"})
	outsider := f.AddAccount(t, authdb.AccountOptions{Email: "pst-outsider@example.invalid", Roles: []string{"ADMIN", "HR"}})
	limited := f.AddAccount(t, authdb.AccountOptions{Email: "pst-limited@example.invalid", MustChangePassword: true})
	inactive := f.AddAccount(t, authdb.AccountOptions{Email: "pst-inactive@example.invalid", EmploymentStatus: "INACTIVE"})
	// Chỉ nới fixture để tái hiện projection legacy; schema sản phẩm vẫn bắt position.
	projectExec(t, f, `ALTER TABLE employees ALTER COLUMN position_id DROP NOT NULL`)
	projectExec(t, f, `UPDATE employees SET position_id=NULL WHERE employee_id=$1`, lead.EmployeeID)
	note := " \u3000 "
	desc := " \u00a0Thông tin dự án\u3000"
	cmd := projectCommand(director.UserID, pm.EmployeeID, "\u3000Code%_\\\u3000")
	cmd.Description = &desc
	cmd.Note = &note
	p, e := s.Create(ctx, cmd)
	authdb.Require(t, "Giám đốc tạo cùng PM khác", e)
	if p.Code != "Code%_\\" || p.Status != "PLANNING" || p.TechnicalLead != nil || p.PM.EmployeeID != pm.EmployeeID || p.PM.EmployeeID == pm.UserID || p.Description == nil || *p.Description != "Thông tin dự án" || p.Note != nil || p.OriginalStartDate != cmd.StartDate || p.OriginalEndDate != cmd.EndDate || p.Progress.Percent != nil || p.Permissions.ReadStructure || p.Permissions.AppointTechnicalLead {
		t.Fatal("project create/projection sai")
	}
	var actor int
	var old *string
	authdb.Require(t, "initial history actor user_id", f.DB.Conn.QueryRow(ctx, `SELECT actor_id,old_status::text FROM project_status_history WHERE project_id=$1`, p.ID).Scan(&actor, &old))
	if actor != director.UserID || old != nil || catalogCount(t, f, `SELECT count(*) FROM audit_events`) != 0 {
		t.Fatal("history hoặc audit create sai")
	}
	for _, a := range []authdb.Account{pm, outsider} {
		_, e = s.Create(ctx, projectCommand(a.UserID, pm.EmployeeID, "denied"))
		projectError(t, e, pst.ErrForbidden)
	}
	_, e = s.Create(ctx, projectCommand(director.UserID, limited.EmployeeID, "limited"))
	projectError(t, e, pst.ErrTargetIneligible)
	_, e = s.Create(ctx, projectCommand(director.UserID, inactive.EmployeeID, "inactive"))
	projectError(t, e, pst.ErrTargetIneligible)
	_, e = s.Create(ctx, projectCommand(outsider.UserID, 2147483647, "hidden"))
	projectError(t, e, pst.ErrForbidden)
	_, e = s.Detail(ctx, pst.DetailQuery{ActorID: outsider.UserID, ProjectID: p.ID})
	projectError(t, e, pst.ErrNotFound)
	page, e := s.List(ctx, pst.ListQuery{ActorID: outsider.UserID})
	authdb.Require(t, "list outsider", e)
	if page.Total != 0 || page.CanCreateProject || len(page.Items) != 0 {
		t.Fatal("ADMIN/HR bypass")
	}
	_, e = s.Candidates(ctx, pst.CandidateQuery{ListQuery: pst.ListQuery{ActorID: pm.UserID}})
	projectError(t, e, pst.ErrForbidden)
	candidates, e := s.Candidates(ctx, pst.CandidateQuery{ListQuery: pst.ListQuery{ActorID: director.UserID}})
	authdb.Require(t, "PM picker normal", e)
	if candidates.Total != 4 || len(candidates.Items) != 4 {
		t.Fatal("picker eligibility/count sai")
	}
	found := false
	for _, c := range candidates.Items {
		if c.EmployeeID == lead.EmployeeID {
			found = true
			if c.PositionName != nil || c.DepartmentName != nil || c.JobLevelName != nil {
				t.Fatal("nullable legacy projection sai")
			}
		}
	}
	if !found {
		t.Fatal("loại nhầm candidate legacy")
	}
	encoded, _ := json.Marshal(candidates)
	for _, secret := range []string{"email", "password", "phone", "address", "pst-lead@example.invalid"} {
		if strings.Contains(strings.ToLower(string(encoded)), secret) {
			t.Fatal("picker lộ dữ liệu ngoài projection")
		}
	}
	for _, q := range []string{"%", "_", "\\", "CODE%_\\"} {
		page, e = s.List(ctx, pst.ListQuery{ActorID: director.UserID, Query: q})
		authdb.Require(t, "literal query", e)
		if page.Total != 1 || len(page.Items) != 1 {
			t.Fatal("query không literal")
		}
	}
	_, e = s.Appoint(ctx, pst.AppointCommand{ActorID: pm.UserID, ProjectID: p.ID, EmployeeID: lead.EmployeeID})
	authdb.Require(t, "PM chỉ định PTCM", e)
	for _, a := range []authdb.Account{pm, lead, director} {
		info, e := s.Detail(ctx, pst.DetailQuery{ActorID: a.UserID, ProjectID: p.ID})
		authdb.Require(t, "đọc đúng responsibility", e)
		if info.Permissions.ReadStructure != (a == pm || a == lead) || info.Permissions.EditStructure != (a == lead) || info.Permissions.AppointTechnicalLead != (a == pm) {
			t.Fatal("capability sai")
		}
	}
	for i, status := range []string{"DONE", "CLOSED", "IN_PROGRESS", "CANCELLED"} {
		projectTask(t, f, p.ID, string(rune('A'+i)), status, nil)
	}
	info, e := s.Detail(ctx, pst.DetailQuery{ActorID: director.UserID, ProjectID: p.ID})
	authdb.Require(t, "progress tổng hợp", e)
	if info.Progress.DoneOrClosed != 2 || info.Progress.TotalEffective != 3 || info.Progress.Percent == nil || *info.Progress.Percent != 66 {
		t.Fatal("progress phải floor và loại CANCELLED")
	}
	projectCreate(t, s, director.UserID, pm.EmployeeID, "code%_\\")
	page, e = s.List(ctx, pst.ListQuery{ActorID: director.UserID})
	authdb.Require(t, "code case sensitive", e)
	if page.Total != 2 {
		t.Fatal("code phải phân biệt hoa thường")
	}
	_, e = s.Detail(ctx, pst.DetailQuery{ActorID: limited.UserID, ProjectID: p.ID})
	projectError(t, e, pst.ErrPasswordChangeRequired)
}
func TestProjectAppointNoopStaleStateAndResponsibility(t *testing.T) {
	f := authdb.NewFixture(t)
	ctx := t.Context()
	s := projectService(t, f.DB.Conn)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "appoint-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "appoint-pm@example.invalid"})
	other := f.AddAccount(t, authdb.AccountOptions{Email: "appoint-other@example.invalid"})
	outsider := f.AddAccount(t, authdb.AccountOptions{Email: "appoint-admin@example.invalid", Roles: []string{"ADMIN"}})
	p := projectCreate(t, s, director.UserID, pm.EmployeeID, "APPOINT")
	for _, tc := range []struct {
		actor int
		want  error
	}{{director.UserID, pst.ErrForbidden}, {outsider.UserID, pst.ErrNotFound}} {
		_, e := s.Appoint(ctx, pst.AppointCommand{ActorID: tc.actor, ProjectID: p.ID, EmployeeID: 2147483647})
		projectError(t, e, tc.want)
	}
	cmd := pst.AppointCommand{ActorID: pm.UserID, ProjectID: p.ID, EmployeeID: pm.EmployeeID}
	got, e := s.Appoint(ctx, cmd)
	authdb.Require(t, "PM tự chọn làm PTCM", e)
	if got.TechnicalLead == nil || got.TechnicalLead.EmployeeID != pm.EmployeeID {
		t.Fatal("self appoint sai")
	}
	cmd.ExpectedEmployeeID = &pm.EmployeeID
	_, e = s.Appoint(ctx, cmd)
	authdb.Require(t, "no-op", e)
	if catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE operation='PROJECT_TECHNICAL_LEAD_CHANGED'`) != 1 {
		t.Fatal("no-op sinh audit")
	}
	cmd.EmployeeID = other.EmployeeID
	cmd.ExpectedEmployeeID = nil
	_, e = s.Appoint(ctx, cmd)
	projectError(t, e, pst.ErrStale)
	cmd.ExpectedEmployeeID = &pm.EmployeeID
	got, e = s.Appoint(ctx, cmd)
	authdb.Require(t, "replace", e)
	if got.PM.EmployeeID != pm.EmployeeID || got.TechnicalLead.EmployeeID != other.EmployeeID {
		t.Fatal("replace đổi PM")
	}
	_, e = s.Appoint(ctx, cmd)
	projectError(t, e, pst.ErrStale)
	cmd.ExpectedEmployeeID = &other.EmployeeID
	task := projectTask(t, f, p.ID, "OPEN", "IN_PROGRESS", &other.EmployeeID)
	_, e = s.Appoint(ctx, cmd)
	projectError(t, e, pst.ErrResponsibilityConflict)
	picker, e := s.Candidates(ctx, pst.CandidateQuery{ListQuery: pst.ListQuery{ActorID: pm.UserID}, ProjectID: p.ID})
	authdb.Require(t, "PTCM picker guard", e)
	for _, c := range picker.Items {
		if c.EmployeeID == other.EmployeeID {
			t.Fatal("picker chứa người có task mở")
		}
	}
	projectExec(t, f, `UPDATE tasks SET status='CLOSED' WHERE task_id=$1`, task)
	_, e = s.Appoint(ctx, cmd)
	authdb.Require(t, "task closed không có assignmentlegacy", e)
	projectExec(t, f, `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type)VALUES($1,$2,$3,'MANUAL')`, task, other.EmployeeID, pm.EmployeeID)
	_, e = s.Appoint(ctx, cmd)
	authdb.Require(t, "đóng góp task CLOSED không chặn PTCM", e)
	for _, status := range []string{"COMPLETED", "CLOSED", "CANCELLED"} {
		projectExec(t, f, `UPDATE projects SET status=$2 WHERE project_id=$1`, p.ID, status)
		_, e = s.Appoint(ctx, cmd)
		projectError(t, e, pst.ErrProjectNotEditable)
		_, e = s.Candidates(ctx, pst.CandidateQuery{ListQuery: pst.ListQuery{ActorID: pm.UserID}, ProjectID: p.ID})
		projectError(t, e, pst.ErrProjectNotEditable)
	}
	projectExec(t, f, `UPDATE projects SET status='IN_PROGRESS' WHERE project_id=$1`, p.ID)
	cmd.EmployeeID = pm.EmployeeID
	_, e = s.Appoint(ctx, cmd)
	authdb.Require(t, "open IN_PROGRESS", e)
	var before, after map[string]any
	var who int
	authdb.Require(t, "audit projection", f.DB.Conn.QueryRow(ctx, `SELECT actor_id,before_values,after_values FROM audit_events WHERE entity_type='PROJECT' AND entity_id=$1 ORDER BY audit_id LIMIT 1`, p.ID).Scan(&who, &before, &after))
	if who != pm.UserID || len(before) != 1 || len(after) != 1 || before["technical_lead_employee_id"] != nil || int(after["technical_lead_employee_id"].(float64)) != pm.EmployeeID {
		t.Fatal("auditactor/allowlist sai")
	}
}
func TestProjectListStatusAndReadSnapshot(t *testing.T) {
	f := authdb.NewFixture(t)
	ctx := t.Context()
	s := projectService(t, f.DB.Conn)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "snapshot-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "snapshot-pm@example.invalid"})
	p1 := projectCreate(t, s, director.UserID, pm.EmployeeID, "ONE")
	p2 := projectCreate(t, s, director.UserID, pm.EmployeeID, "TWO")
	projectExec(t, f, `UPDATE projects SET status='CLOSED' WHERE project_id=$1`, p2.ID)
	for _, pageNumber := range []int{1, 999} {
		page, e := s.List(ctx, pst.ListQuery{ActorID: director.UserID, Status: "CLOSED", Page: pageNumber})
		authdb.Require(t, "filter status", e)
		if page.Total != 1 || page.Page != pageNumber || (pageNumber == 1 && (len(page.Items) != 1 || page.Items[0].ID != p2.ID)) || (pageNumber == 999 && len(page.Items) != 0) {
			t.Fatal("status/count/page mismatch")
		}
	}
	worker := f.DB.Connect(t)
	hooked := projectService(t, catalogHookDB{db: f.DB.Conn, hook: func() {
		_, e := worker.Exec(ctx, `UPDATE projects SET project_name='After snapshot',status='CANCELLED' WHERE project_id=$1`, p1.ID)
		authdb.Require(t, "mutation giữa count/items", e)
		_, e = worker.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1`, director.UserID)
		authdb.Require(t, "quyền đổi ngoài snapshot", e)
	}})
	page, e := hooked.List(ctx, pst.ListQuery{ActorID: director.UserID, Status: "PLANNING"})
	authdb.Require(t, "project repeatable read", e)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != p1.ID || page.Items[0].Name == "After snapshot" || !page.CanCreateProject {
		t.Fatal("actor/count/items khác snapshot")
	}
	page, e = s.List(ctx, pst.ListQuery{ActorID: director.UserID})
	authdb.Require(t, "quyền mới có hiệu lực", e)
	if page.Total != 0 || page.CanCreateProject {
		t.Fatal("role mới chưa được kiểm")
	}
	projectExec(t, f, `UPDATE projects SET status='PLANNING' WHERE project_id=$1`, p1.ID)
	// Picker giữ count, labels và eligibility của cùng snapshot dù candidate đổi flags.
	hooked = projectService(t, catalogHookDB{db: f.DB.Conn, hook: func() {
		_, e := worker.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, pm.UserID)
		authdb.Require(t, "đổi eligibility giữa count/items", e)
	}})
	pageCandidates, e := hooked.Candidates(ctx, pst.CandidateQuery{ListQuery: pst.ListQuery{ActorID: pm.UserID}, ProjectID: p1.ID})
	authdb.Require(t, "picker snapshot", e)
	if pageCandidates.Total != 2 || len(pageCandidates.Items) != 2 {
		t.Fatal("picker count/items khác snapshot")
	}
}

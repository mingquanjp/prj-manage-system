//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
)

func structureService(t *testing.T, db accountBeginner) *st.Service {
	t.Helper()
	r, e := postgres.NewProjectStructureRepository(db, 10*time.Second)
	authdb.Require(t, "khởi tạo structure", e)
	return st.NewService(r)
}
func structureError(t *testing.T, e, want error) {
	t.Helper()
	if !errors.Is(e, want) {
		t.Fatalf("phân loại sai, muốn %v; không in lỗi DB thô", want)
	}
}
func structureFixture(t *testing.T) (*authdb.Fixture, authdb.Account, authdb.Account, int, int) {
	t.Helper()
	f := authdb.NewFixture(t)
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "pst-pm@example.invalid"})
	lead := f.AddAccount(t, authdb.AccountOptions{Email: "pst-lead@example.invalid"})
	var project int
	authdb.Require(t, "dự án tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO projects(project_code,project_name,start_date,planned_end_date,original_start_date,original_end_date,priority,pm_employee_id,technical_lead_employee_id) VALUES('P01','Dự án mẫu','2026-01-01','2027-12-31','2026-01-01','2027-12-31','MEDIUM',$1,$2) RETURNING project_id`, pm.EmployeeID, lead.EmployeeID).Scan(&project))
	group, e := structureService(t, f.DB.Conn).CreateGroup(t.Context(), st.GroupCommand{ActorID: lead.UserID, ProjectID: project, Changes: st.GroupValues{Name: "Nhóm mẫu"}})
	authdb.Require(t, "nhóm mẫu", e)
	return f, pm, lead, project, group.ID
}
func structureSkill(t *testing.T, f *authdb.Fixture, name string) int {
	t.Helper()
	var cat, skill int
	authdb.Require(t, "nhóm kỹ năng fixture", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name) VALUES($1) RETURNING category_id`, name).Scan(&cat))
	authdb.Require(t, "kỹ năng fixture", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skills(category_id,skill_name) VALUES($1,$2) RETURNING skill_id`, cat, name).Scan(&skill))
	return skill
}
func structureInput(actor, project, group, skill int) st.TaskCommand {
	return st.TaskCommand{ActorID: actor, ProjectID: project, Changes: st.Spec{GroupID: group, Name: "Công việc mẫu", Description: "Đầu ra kiểm được", Criteria: "Tiêu chí nghiệm thu", Estimate: "1.5", Priority: "HIGH", Requirements: []st.RequirementValue{{SkillID: skill, Level: "INTERMEDIATE", Weight: 3, Mandatory: false}}}}
}
func structureSpec(d st.TaskDetail) st.Spec {
	out := st.Spec{GroupID: d.GroupID, Name: d.Name, Description: d.Description, Criteria: d.Criteria, Estimate: d.Estimate, Priority: d.Priority}
	for _, r := range d.Requirements {
		out.Requirements = append(out.Requirements, r.RequirementValue)
	}
	return out
}
func structureUpdate(actor int, d st.TaskDetail) st.TaskCommand {
	spec := structureSpec(d)
	changed := spec
	changed.Requirements = append([]st.RequirementValue(nil), spec.Requirements...)
	return st.TaskCommand{ActorID: actor, ID: d.ID, Before: spec, Changes: changed}
}
func TestProjectStructureCreateEditAndIdentity(t *testing.T) {
	f, pm, lead, project, group := structureFixture(t)
	ctx := t.Context()
	s := structureService(t, f.DB.Conn)
	skill := structureSkill(t, f, "Kỹ năng A")
	second := structureSkill(t, f, "Kỹ năng B")
	cmd := structureInput(lead.UserID, project, group, skill)
	start, end := "2026-06-01", "2026-06-30"
	cmd.StartDate = &start
	cmd.EndDate = &end
	cmd.Changes.Requirements = append(cmd.Changes.Requirements, st.RequirementValue{SkillID: second, Level: "EXPERT", Weight: 5, Mandatory: true})
	d, e := s.CreateTask(ctx, cmd)
	authdb.Require(t, "tạo task và requirements", e)
	if d.Estimate != "1.50" || d.Status != "PENDING_ASSIGNMENT" || d.SpecFrozen || d.ProjectID != project || d.OriginalStartDate == nil || *d.OriginalStartDate != start || len(d.Requirements) != 2 {
		t.Fatal("projection sau tạo sai")
	}
	if catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1 AND actor_id=$2 AND old_status IS NULL AND new_status='PENDING_ASSIGNMENT'`, d.ID, lead.UserID) != 1 || catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE entity_type='TASK'`) != 0 {
		t.Fatal("lịch sử tạo/audit trùng")
	}
	got, e := s.Task(ctx, st.Query{ActorID: pm.UserID, ID: d.ID})
	authdb.Require(t, "PM đọc item không cần project client", e)
	if !reflect.DeepEqual(got, d) {
		t.Fatal("reload không giữ dữ liệu")
	}
	up := structureUpdate(lead.UserID, d)
	up.Before.Requirements[0], up.Before.Requirements[1] = up.Before.Requirements[1], up.Before.Requirements[0]
	up.Changes.Estimate = "1.50"
	_, e = s.UpdateTask(ctx, up)
	authdb.Require(t, "no-op không phụ thuộc thứ tự requirements", e)
	if catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE entity_type='TASK'`) != 0 {
		t.Fatal("no-op có audit")
	}
	oldID := d.Requirements[0].ID
	up = structureUpdate(lead.UserID, d)
	up.Changes.Name = "Tên mới"
	up.Changes.Requirements = up.Changes.Requirements[:1]
	up.Changes.Requirements[0].Weight = 4
	changed, e := s.UpdateTask(ctx, up)
	authdb.Require(t, "sửa đặc tả", e)
	if changed.ID != d.ID || changed.Requirements[0].ID != oldID || changed.Requirements[0].Weight != 4 || len(changed.Requirements) != 1 {
		t.Fatal("mất ID requirements còn lại")
	}
	_, e = s.UpdateTask(ctx, up)
	structureError(t, e, ps.ErrStale)
	if catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE entity_type='TASK' AND operation='TASK_SPEC_UPDATED' AND actor_id=$1`, lead.UserID) != 1 {
		t.Fatal("audit sửa thiếu/sai actor")
	}
	if catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1`, d.ID) != 1 {
		t.Fatal("sửa spec làm lịch sử trạng thái")
	}
	// Chỉ viết dữ liệu assignment tổng hợp để kiểm guard, không mô phỏng adapter phân công.
	_, e = f.DB.Conn.Exec(ctx, `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type) VALUES($1,$2,$3,'MANUAL')`, d.ID, pm.EmployeeID, lead.EmployeeID)
	authdb.Require(t, "fixture từng phân công", e)
	frozen, e := s.Task(ctx, st.Query{ActorID: lead.UserID, ID: d.ID})
	authdb.Require(t, "đọc frozen", e)
	if !frozen.SpecFrozen {
		t.Fatal("assignment history không khóa spec")
	}
	_, e = s.UpdateTask(ctx, structureUpdate(lead.UserID, changed))
	structureError(t, e, ps.ErrSpecFrozen)
}
func TestProjectStructureRightsFiltersAndReferences(t *testing.T) {
	f, pm, lead, project, group := structureFixture(t)
	ctx := t.Context()
	s := structureService(t, f.DB.Conn)
	skill := structureSkill(t, f, "Kỹ năng %_")
	for _, role := range []string{"DIRECTOR", "ADMIN", "HR", ""} {
		roles := []string{}
		if role != "" {
			roles = append(roles, role)
		}
		a := f.AddAccount(t, authdb.AccountOptions{Email: fmt.Sprintf("%s-reader@example.invalid", strings.ToLower(role)), Roles: roles})
		_, e := s.Groups(ctx, st.Query{ActorID: a.UserID, ProjectID: project})
		structureError(t, e, ps.ErrNotFound)
		_, e = s.CreateGroup(ctx, st.GroupCommand{ActorID: a.UserID, ProjectID: project, Changes: st.GroupValues{Name: "Từ chối"}})
		structureError(t, e, ps.ErrNotFound)
	}
	_, e := s.CreateGroup(ctx, st.GroupCommand{ActorID: pm.UserID, ProjectID: project, Changes: st.GroupValues{Name: "Từ chối PM"}})
	structureError(t, e, ps.ErrForbidden)
	g, e := s.CreateGroup(ctx, st.GroupCommand{ActorID: lead.UserID, ProjectID: project, Changes: st.GroupValues{Name: "Literal %_\\", Description: nil}})
	authdb.Require(t, "tên literal", e)
	page, e := s.Groups(ctx, st.Query{ActorID: pm.UserID, ProjectID: project, Search: "%_", Page: 2, PageSize: 1})
	authdb.Require(t, "page rỗng đúng total", e)
	if page.Total != 1 || len(page.Items) != 0 {
		t.Fatal("literal/total sai")
	}
	duplicate := st.GroupCommand{ActorID: lead.UserID, ProjectID: project, Changes: g.GroupValues}
	_, e = s.CreateGroup(ctx, duplicate)
	structureError(t, e, ps.ErrGroupNameConflict)
	patch := st.GroupCommand{ActorID: lead.UserID, ID: g.ID, Before: g.GroupValues, Changes: g.GroupValues}
	patch.Changes.Name = "Tên nhóm mới"
	g2, e := s.UpdateGroup(ctx, patch)
	authdb.Require(t, "sửa nhóm qua ID", e)
	if g2.ID != g.ID {
		t.Fatal("rename đổi ID")
	}
	_, e = s.UpdateGroup(ctx, patch)
	structureError(t, e, ps.ErrStale)
	a := structureInput(lead.UserID, project, group, skill)
	a.Changes.Name = "T%_1"

	d, e := s.CreateTask(ctx, a)
	authdb.Require(t, "tạo task literal", e)

	a.Changes.Name = "Tên thứ hai"
	d2, e := s.CreateTask(ctx, a)
	authdb.Require(t, "tạo task thứ hai", e)
	_, e = f.DB.Conn.Exec(ctx, `UPDATE tasks SET status='DONE' WHERE task_id=$1`, d2.ID)
	authdb.Require(t, "fixture trạng thái kết thúc", e)
	tp, e := s.Tasks(ctx, st.Query{ActorID: pm.UserID, ProjectID: project, Status: "DONE", Page: 2, PageSize: 1})
	authdb.Require(t, "lọcstatus page rỗng", e)
	if tp.Total != 1 || len(tp.Items) != 0 {
		t.Fatal("status/count snapshot sai")
	}
	tp, e = s.Tasks(ctx, st.Query{ActorID: lead.UserID, ProjectID: project, Search: "%_"})
	authdb.Require(t, "task literal", e)
	if tp.Total != 1 || tp.Items[0].ID != d.ID {
		t.Fatal("tìm ký tự thành wildcard")
	}
	_, e = s.CreateTask(ctx, a)
	authdb.Require(t, "cùng tên được cấp mã riêng", e)
	var other int
	authdb.Require(t, "dự án khác", f.DB.Conn.QueryRow(ctx, `INSERT INTO projects(project_code,project_name,start_date,planned_end_date,original_start_date,original_end_date,pm_employee_id,technical_lead_employee_id) VALUES('P02','Khác','2026-01-01','2027-01-01','2026-01-01','2027-01-01',$1,$2) RETURNING project_id`, pm.EmployeeID, lead.EmployeeID).Scan(&other))
	foreign, e := s.CreateGroup(ctx, st.GroupCommand{ActorID: lead.UserID, ProjectID: other, Changes: st.GroupValues{Name: "Nhóm khác"}})
	authdb.Require(t, "nhóm khác project", e)
	_, e = s.Tasks(ctx, st.Query{ActorID: lead.UserID, ProjectID: project, GroupID: foreign.ID})
	structureError(t, e, ps.ErrNotFound)
	bad := structureInput(lead.UserID, project, foreign.ID, skill)
	_, e = s.CreateTask(ctx, bad)
	structureError(t, e, ps.ErrReferenceConflict)
	bad = structureInput(lead.UserID, project, group, 2147483647)
	_, e = s.CreateTask(ctx, bad)
	structureError(t, e, ps.ErrReferenceConflict)
	dates := [2]string{"2025-12-31", "2026-02-01"}
	bad = structureInput(lead.UserID, project, group, skill)
	bad.StartDate = &dates[0]
	bad.EndDate = &dates[1]
	_, e = s.CreateTask(ctx, bad)
	structureError(t, e, ps.ErrValidation)
	_, e = f.DB.Conn.Exec(ctx, `UPDATE projects SET status='CLOSED' WHERE project_id=$1`, project)
	authdb.Require(t, "đóng dự án fixture", e)
	_, e = s.UpdateGroup(ctx, st.GroupCommand{ActorID: lead.UserID, ID: g2.ID, Before: g2.GroupValues, Changes: g2.GroupValues})
	structureError(t, e, ps.ErrProjectNotEditable)
	_, e = s.UpdateTask(ctx, structureUpdate(lead.UserID, d))
	structureError(t, e, ps.ErrProjectNotEditable)
	_, e = s.Tasks(ctx, st.Query{ActorID: pm.UserID, ProjectID: project})
	authdb.Require(t, "đóng vẫn đọc", e)
	_, e = f.DB.Conn.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, lead.UserID)
	authdb.Require(t, "cổng đổi mật khẩu", e)
	_, e = s.Tasks(ctx, st.Query{ActorID: lead.UserID, ProjectID: project})
	structureError(t, e, ps.ErrPasswordChangeRequired)
}
func TestProjectStructureAtomicWritesAndCommit(t *testing.T) {
	for _, target := range []string{"tasks", "task_requirements", "task_status_history", "audit_events"} {
		t.Run(target, func(t *testing.T) {
			f, _, lead, project, group := structureFixture(t)
			ctx := t.Context()
			s := structureService(t, f.DB.Conn)
			skill := structureSkill(t, f, "Fault skill")
			// Trigger fault nằm trong transaction PG thật; không thay thế phép kiểm outage vật lý.
			_, e := f.DB.Conn.Exec(ctx, fmt.Sprintf(`CREATE FUNCTION pst_structure_fault() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'controlled fault' USING ERRCODE='23514'; END$$; CREATE TRIGGER pst_structure_fault BEFORE INSERT OR UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION pst_structure_fault()`, target))
			authdb.Require(t, "cài fault", e)
			if target == "audit_events" {
				_, e = s.CreateGroup(ctx, st.GroupCommand{ActorID: lead.UserID, ProjectID: project, Changes: st.GroupValues{Name: "Không lưu"}})
				structureError(t, e, ps.ErrPersistence)
				if catalogCount(t, f, `SELECT count(*) FROM task_groups WHERE group_name='Không lưu'`) != 0 {
					t.Fatal("group lưu thiếu audit")
				}
			} else {
				_, e = s.CreateTask(ctx, structureInput(lead.UserID, project, group, skill))
				structureError(t, e, ps.ErrPersistence)
				for _, table := range []string{"tasks", "task_requirements", "task_status_history"} {
					if catalogCount(t, f, "SELECT count(*) FROM "+table) != 0 {
						t.Fatal("write lỗi không rollback")
					}
				}
			}
			if catalogCount(t, f, `SELECT next_task_number FROM projects WHERE project_id=$1`, project) != 1 {
				t.Fatal("write lỗi vẫn tiêu thụ mã công việc")
			}
		})
	}
	for _, mode := range []string{"rollback", "lost reply", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			f, _, lead, project, group := structureFixture(t)
			skill := structureSkill(t, f, "Commit skill")
			var db accountBeginner = f.DB.Conn
			if mode == "rollback" {
				db = accountCommitRollbackDB{f.DB.Conn}
			}
			if mode == "lost reply" {
				db = catalogHookDB{db: f.DB.Conn, commitLost: true}
			}
			ctx := t.Context()
			if mode == "cancel" {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			_, e := structureService(t, db).CreateTask(ctx, structureInput(lead.UserID, project, group, skill))
			if mode == "lost reply" {
				structureError(t, e, ps.ErrCommitUnknown)
				if catalogCount(t, f, `SELECT count(*) FROM tasks`) != 1 {
					t.Fatal("lost reply không có commit thật")
				}
			} else if mode == "cancel" {
				structureError(t, e, context.Canceled)
				fresh := f.DB.Connect(t)
				var count int
				authdb.Require(t, "đối soát cancel bằng connection mới", fresh.QueryRow(t.Context(), `SELECT count(*) FROM tasks`).Scan(&count))
				if count != 0 {
					t.Fatal("caller cancel vẫn lưu task")
				}
			} else {
				structureError(t, e, ps.ErrPersistence)
				if catalogCount(t, f, `SELECT count(*) FROM tasks`) != 0 {
					t.Fatal("known rollback vẫn lưu")
				}
			}
		})
	}
}

func TestProjectStructureUpdateRollbackAtEveryWrite(t *testing.T) {
	for _, point := range []struct{ name, table, event string }{
		{"task", "tasks", "UPDATE"}, {"remove requirement", "task_requirements", "DELETE"}, {"change requirement", "task_requirements", "UPDATE"}, {"add requirement", "task_requirements", "INSERT"}, {"task audit", "audit_events", "INSERT"},
	} {
		t.Run(point.name, func(t *testing.T) {
			f, _, lead, project, group := structureFixture(t)
			ctx := t.Context()
			s := structureService(t, f.DB.Conn)
			a, b, c := structureSkill(t, f, "First"), structureSkill(t, f, "Second"), structureSkill(t, f, "Third")
			cmd := structureInput(lead.UserID, project, group, a)
			cmd.Changes.Requirements = append(cmd.Changes.Requirements, st.RequirementValue{SkillID: b, Level: "BASIC", Weight: 1})
			before, e := s.CreateTask(ctx, cmd)
			authdb.Require(t, "task trước fault update", e)
			_, e = f.DB.Conn.Exec(ctx, fmt.Sprintf(`CREATE FUNCTION pst_update_fault() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'controlled update fault' USING ERRCODE='23514'; END$$; CREATE TRIGGER pst_update_fault BEFORE %s ON %s FOR EACH ROW EXECUTE FUNCTION pst_update_fault()`, point.event, point.table))
			authdb.Require(t, "cài fault từng bước update", e)
			patch := structureUpdate(lead.UserID, before)
			patch.Changes.Name = "Không lưu"
			patch.Changes.Requirements = []st.RequirementValue{{SkillID: a, Level: "EXPERT", Weight: 5, Mandatory: true}, {SkillID: c, Level: "BASIC", Weight: 2}}
			_, e = s.UpdateTask(ctx, patch)
			structureError(t, e, ps.ErrPersistence)
			after, e := s.Task(ctx, st.Query{ActorID: lead.UserID, ID: before.ID})
			authdb.Require(t, "đối soát sau rollback update", e)
			if !reflect.DeepEqual(before, after) || catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE operation='TASK_SPEC_UPDATED'`) != 0 {
				t.Fatal("update bị lưu nửa chừng")
			}
		})
	}
	for _, table := range []string{"task_groups", "audit_events"} {
		t.Run("group "+table, func(t *testing.T) {
			f, _, lead, project, group := structureFixture(t)
			ctx := t.Context()
			s := structureService(t, f.DB.Conn)
			page, e := s.Groups(ctx, st.Query{ActorID: lead.UserID, ProjectID: project})
			authdb.Require(t, "đọc nhóm trước fault", e)
			before := page.Items[0]
			auditBefore := catalogCount(t, f, `SELECT count(*) FROM audit_events`)
			_, e = s.UpdateGroup(ctx, st.GroupCommand{ActorID: lead.UserID, ID: group, Before: before.GroupValues, Changes: before.GroupValues})
			authdb.Require(t, "group no-op", e)
			if catalogCount(t, f, `SELECT count(*) FROM audit_events`) != auditBefore {
				t.Fatal("group no-op sinh audit")
			}
			_, e = f.DB.Conn.Exec(ctx, fmt.Sprintf(`CREATE FUNCTION pst_group_fault() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'controlled group fault' USING ERRCODE='23514'; END$$; CREATE TRIGGER pst_group_fault BEFORE INSERT OR UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION pst_group_fault()`, table))
			authdb.Require(t, "cài fault nhóm", e)
			patch := st.GroupCommand{ActorID: lead.UserID, ID: group, Before: before.GroupValues, Changes: st.GroupValues{Name: "Không lưu nhóm"}}
			_, e = s.UpdateGroup(ctx, patch)
			structureError(t, e, ps.ErrPersistence)
			page, e = s.Groups(ctx, st.Query{ActorID: lead.UserID, ProjectID: project})
			authdb.Require(t, "đối soát nhóm", e)
			if !reflect.DeepEqual(page.Items[0], before) || catalogCount(t, f, `SELECT count(*) FROM audit_events`) != auditBefore {
				t.Fatal("group/audit không nguyên tử")
			}
		})
	}
}
func TestProjectStructureFrozenAndCatalogLabels(t *testing.T) {
	f, _, lead, project, group := structureFixture(t)
	ctx := t.Context()
	s := structureService(t, f.DB.Conn)
	skill := structureSkill(t, f, "Tên trước")
	d, e := s.CreateTask(ctx, structureInput(lead.UserID, project, group, skill))
	authdb.Require(t, "tạo task", e)
	_, e = f.DB.Conn.Exec(ctx, `UPDATE skills SET skill_name='Tên hiện hành' WHERE skill_id=$1`, skill)
	authdb.Require(t, "đổi nhãn danh mục", e)
	unchanged, e := s.UpdateTask(ctx, structureUpdate(lead.UserID, d))
	authdb.Require(t, "đổi nhãn không stale đặc tả", e)
	if unchanged.Requirements[0].SkillName != "Tên hiện hành" || unchanged.Requirements[0].ID != d.Requirements[0].ID {
		t.Fatal("projection nhãn/ID không đúng")
	}
	_, e = f.DB.Conn.Exec(ctx, `UPDATE tasks SET first_assigned_at=now() WHERE task_id=$1`, d.ID)
	authdb.Require(t, "mốc giao đầu", e)
	frozen, e := s.Task(ctx, st.Query{ActorID: lead.UserID, ID: d.ID})
	authdb.Require(t, "đọc mốc giao đầu", e)
	if !frozen.SpecFrozen {
		t.Fatal("mốc đầu không khóa spec")
	}
	_, e = s.UpdateTask(ctx, structureUpdate(lead.UserID, d))
	structureError(t, e, ps.ErrSpecFrozen)
	_, e = f.DB.Conn.Exec(ctx, `UPDATE tasks SET first_assigned_at=NULL,status='ASSIGNED' WHERE task_id=$1`, d.ID)
	authdb.Require(t, "trạng thái chưa cho sửa", e)
	_, e = s.UpdateTask(ctx, structureUpdate(lead.UserID, d))
	structureError(t, e, ps.ErrSpecFrozen)
}

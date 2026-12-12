//go:build integration

package postgres_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	"ai-staffing/internal/testutil/authdb"
)

func masReadService(t *testing.T, db accountBeginner) *ma.ReadService {
	t.Helper()
	r, err := postgres.NewManualAssignmentReadRepository(db, 10*time.Second)
	authdb.Require(t, "khởi tạo adapter tra cứu phân công", err)
	s, err := ma.NewReadService(r)
	authdb.Require(t, "khởi tạo use case tra cứu", err)
	return s
}
func masReadTask(t *testing.T, f *authdb.Fixture, lead authdb.Account, project, group, skill int, code string, mandatory bool) int {
	t.Helper()
	input := structureInput(lead.UserID, project, group, skill)
	input.Changes.Code = code
	input.Changes.Requirements[0].Mandatory = mandatory
	task, err := structureService(t, f.DB.Conn).CreateTask(t.Context(), input)
	authdb.Require(t, "tạo task qua adapter PST", err)
	return task.ID
}
func masReadDraft(t *testing.T, s *ma.ReadService, actor, project, task, employee int) ma.DraftItem {
	t.Helper()
	ctx, err := s.Context(t.Context(), ma.TaskQuery{ActorID: actor, ProjectID: project, TaskID: task})
	authdb.Require(t, "đọc context task", err)
	page, err := s.Candidates(t.Context(), ma.CandidateQuery{DirectoryQuery: ma.DirectoryQuery{ActorID: actor}, ProjectID: project, TaskID: task, EmployeeID: employee})
	authdb.Require(t, "lookup ứng viên exact", err)
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatal("không tìm thấy ứng viên fixture")
	}
	return ma.DraftItem{TaskID: task, EmployeeID: employee, SpecFingerprint: ctx.SpecFingerprint, SkillFingerprint: page.Items[0].SkillFingerprint}
}
func masReadOfficial(t *testing.T, f *authdb.Fixture, employee, skill, actor int, level string, years *string) {
	t.Helper()
	projectExec(t, f, `INSERT INTO public.employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at) VALUES($1,$2,$3,$4,'Ghi chú riêng không được trả',$5,clock_timestamp())`, employee, skill, level, years, actor)
}
func masReadWant(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("muốn lỗi %v; không in lỗi DB thô", want)
	}
}

func TestManualAssignmentDirectoryRightsFiltersAndLegacy(t *testing.T) {
	f, pm, lead, project, _ := structureFixture(t)
	s := masReadService(t, f.DB.Conn)
	ctx := t.Context()
	target := f.AddAccount(t, authdb.AccountOptions{Email: "directory-target@example.invalid"})
	director := f.AddAccount(t, authdb.AccountOptions{Email: "directory-director@example.invalid", Roles: []string{"DIRECTOR", "ADMIN", "HR"}})
	limited := f.AddAccount(t, authdb.AccountOptions{Email: "directory-limited@example.invalid", MustChangePassword: true})
	inactive := f.AddAccount(t, authdb.AccountOptions{Email: "directory-inactive@example.invalid", EmploymentStatus: "INACTIVE"})
	_ = limited
	_ = inactive
	// Chỉ nới fixture để tái hiện công tác legacy NULL, không đổi schema sản phẩm.
	projectExec(t, f, `ALTER TABLE public.employees ALTER COLUMN position_id DROP NOT NULL`)
	projectExec(t, f, `UPDATE public.employees SET fullname='Tên%_\\',position_id=NULL WHERE employee_id=$1`, target.EmployeeID)
	skill := structureSkill(t, f, "Năng lực tra cứu")
	legacy := "999.9"
	zero := "0.0"
	masReadOfficial(t, f, target.EmployeeID, skill, lead.UserID, "ADVANCED", &legacy)
	masReadOfficial(t, f, pm.EmployeeID, skill, lead.UserID, "BASIC", nil)
	masReadOfficial(t, f, lead.EmployeeID, skill, lead.UserID, "INTERMEDIATE", &zero)
	for _, actor := range []authdb.Account{pm, lead} {
		page, err := s.Directory(ctx, ma.DirectoryQuery{ActorID: actor.UserID})
		authdb.Require(t, "trách nhiệm được đọc directory", err)
		if page.Total != 4 || len(page.Items) != 4 {
			t.Fatalf("directory eligibility sai: %d", page.Total)
		}
	}
	_, err := s.Directory(ctx, ma.DirectoryQuery{ActorID: director.UserID})
	masReadWant(t, err, ma.ErrForbidden)
	projectExec(t, f, `UPDATE public.projects SET status='CLOSED' WHERE project_id=$1`, project)
	page, err := s.Directory(ctx, ma.DirectoryQuery{ActorID: lead.UserID, Search: "%_\\"})
	authdb.Require(t, "literal không phụ thuộc trạng thái dự án", err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Person.EmployeeID != target.EmployeeID || page.Items[0].Person.Position != nil {
		t.Fatal("literal hoặc nullable projection sai")
	}
	minimum := "0"
	page, err = s.Directory(ctx, ma.DirectoryQuery{ActorID: pm.UserID, SkillID: skill, MinYears: &minimum})
	authdb.Require(t, "lọc min0 không lấy NULL", err)
	if page.Total != 2 {
		t.Fatal("NULL bị coi là 0")
	}
	minimum = "60"
	page, err = s.Directory(ctx, ma.DirectoryQuery{ActorID: pm.UserID, SkillID: skill, MinYears: &minimum, MinLevel: "INTERMEDIATE"})
	authdb.Require(t, "years lịch sử được đọc", err)
	if page.Total != 1 || page.Items[0].Person.EmployeeID != target.EmployeeID {
		t.Fatal("cắt years lịch sử")
	}
	page, err = s.Directory(ctx, ma.DirectoryQuery{ActorID: pm.UserID, Page: 999})
	authdb.Require(t, "trang rỗng", err)
	if page.Total != 4 || len(page.Items) != 0 {
		t.Fatal("total mất ở trang rỗng")
	}
	for i := 0; i < 21; i++ {
		id := structureSkill(t, f, fmt.Sprintf("Kỹ năng trang %02d", i))
		masReadOfficial(t, f, target.EmployeeID, id, lead.UserID, "BASIC", nil)
	}
	detail, err := s.Personnel(ctx, ma.DetailQuery{ActorID: lead.UserID, EmployeeID: target.EmployeeID, Page: 2, PageSize: 20})
	authdb.Require(t, "chi tiết skills trang2", err)
	if detail.Skills.Total != 22 || len(detail.Skills.Items) != 2 || detail.Person.Position != nil || detail.CVAvailable || detail.ExecutionHistoryAvailable {
		t.Fatal("detail/page/availability sai")
	}
	detail, err = s.Personnel(ctx, ma.DetailQuery{ActorID: lead.UserID, EmployeeID: target.EmployeeID})
	authdb.Require(t, "đọc năm lịch sử", err)
	if detail.Skills.Items[0].YearsExperience == nil || *detail.Skills.Items[0].YearsExperience != "999.9" {
		t.Fatal("đổi năm lịch sử")
	}
	encoded, _ := json.Marshal(detail)
	for _, private := range []string{"@example.invalid", "Ghi chú riêng", "password", "address", "email", "phone", "UserID"} {
		if strings.Contains(string(encoded), private) {
			t.Fatalf("projection lộ %s", private)
		}
	}
	projectExec(t, f, `UPDATE public.users SET must_change_password=true WHERE user_id=$1`, lead.UserID)
	_, err = s.Directory(ctx, ma.DirectoryQuery{ActorID: lead.UserID})
	masReadWant(t, err, ma.ErrPasswordChangeRequired)
	_, err = s.Personnel(ctx, ma.DetailQuery{ActorID: lead.UserID, EmployeeID: target.EmployeeID})
	masReadWant(t, err, ma.ErrPasswordChangeRequired)
}

func TestManualAssignmentContextCandidatesAndSnapshot(t *testing.T) {
	f, pm, lead, project, group := structureFixture(t)
	ctx := t.Context()
	s := masReadService(t, f.DB.Conn)
	skill := structureSkill(t, f, "Kỹ năng task")
	task := masReadTask(t, f, lead, project, group, skill, "FIRST", true)
	target := f.AddAccount(t, authdb.AccountOptions{Email: "candidate-target@example.invalid"})
	for i := 0; i < 21; i++ {
		f.AddAccount(t, authdb.AccountOptions{Email: fmt.Sprintf("candidate-%02d@example.invalid", i)})
	}
	last := f.AddAccount(t, authdb.AccountOptions{Email: "candidate-last@example.invalid"})
	// Context/candidates chỉ có PTCM; PM đọc project không đồng nghĩa được chọn người.
	_, err := s.Context(ctx, ma.TaskQuery{ActorID: pm.UserID, ProjectID: project, TaskID: task})
	masReadWant(t, err, ma.ErrForbidden)
	outsider := f.AddAccount(t, authdb.AccountOptions{Email: "candidate-outsider@example.invalid", Roles: []string{"ADMIN"}})
	_, err = s.Context(ctx, ma.TaskQuery{ActorID: outsider.UserID, ProjectID: project, TaskID: task})
	masReadWant(t, err, ma.ErrNotFound)
	q := ma.CandidateQuery{DirectoryQuery: ma.DirectoryQuery{ActorID: lead.UserID}, ProjectID: project, TaskID: task, EmployeeID: last.EmployeeID}
	page, err := s.Candidates(ctx, q)
	authdb.Require(t, "lookup ngoài trang", err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Person.EmployeeID != last.EmployeeID || !page.Items[0].RequiresOverride || page.Items[0].Skills[0].OfficialLevel != nil {
		t.Fatal("lookup exact/absence/mandatory sai")
	}
	old := page.Items[0].SkillFingerprint
	masReadOfficial(t, f, last.EmployeeID, skill, lead.UserID, "INTERMEDIATE", nil)
	page, err = s.Candidates(ctx, q)
	authdb.Require(t, "official đã có", err)
	if page.Items[0].RequiresOverride || old == page.Items[0].SkillFingerprint {
		t.Fatal("absence hash không thay")
	}
	q.EmployeeID = lead.EmployeeID
	page, err = s.Candidates(ctx, q)
	authdb.Require(t, "PTCM không làm ứng viên cùng dự án", err)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatal("PTCM tự làm cùng dự án")
	}
	q.EmployeeID = pm.EmployeeID
	page, err = s.Candidates(ctx, q)
	authdb.Require(t, "PM khác PTCM được nhận việc", err)
	if page.Total != 1 {
		t.Fatal("loại nhầm PM")
	}
	before, err := s.Context(ctx, ma.TaskQuery{ActorID: lead.UserID, ProjectID: project, TaskID: task})
	authdb.Require(t, "context trước", err)
	projectExec(t, f, `UPDATE public.skills SET skill_name='Nhãn mới' WHERE skill_id=$1`, skill)
	after, err := s.Context(ctx, ma.TaskQuery{ActorID: lead.UserID, ProjectID: project, TaskID: task})
	authdb.Require(t, "context đổi nhãn", err)
	if before.SpecFingerprint != after.SpecFingerprint {
		t.Fatal("nhãn làm stale")
	}
	worker := f.DB.Connect(t)
	countChanged := false
	hooked := masReadService(t, catalogHookDB{db: f.DB.Conn, afterRow: func(sql string) {
		if countChanged || !strings.HasPrefix(sql, "SELECT count(*) FROM public.employees") {
			return
		}
		countChanged = true
		_, e := worker.Exec(ctx, `UPDATE public.users SET must_change_password=true WHERE user_id=$1`, target.UserID)
		authdb.Require(t, "đổi eligibility sau count", e)
		_, e = worker.Exec(ctx, `UPDATE public.projects SET technical_lead_employee_id=NULL WHERE project_id=$1`, project)
		authdb.Require(t, "đổi quyền sau count", e)
	}})
	q.EmployeeID = target.EmployeeID
	page, err = hooked.Candidates(ctx, q)
	authdb.Require(t, "candidate snapshot count/items/quyền", err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Person.EmployeeID != target.EmployeeID {
		t.Fatal("snapshot count/items lệch")
	}
	_, err = s.Candidates(ctx, q)
	masReadWant(t, err, ma.ErrNotFound)
	projectExec(t, f, `UPDATE public.projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, lead.EmployeeID, project)
	projectExec(t, f, `UPDATE public.tasks SET first_assigned_at=clock_timestamp() WHERE task_id=$1`, task)
	after, err = s.Context(ctx, ma.TaskQuery{ActorID: lead.UserID, ProjectID: project, TaskID: task})
	authdb.Require(t, "context frozen vẫn đọc", err)
	if after.CanAssign || after.BlockedReason == nil || *after.BlockedReason != "SPEC_FROZEN" {
		t.Fatal("frozen context sai")
	}
	_, err = s.Candidates(ctx, q)
	masReadWant(t, err, ma.ErrSpecFrozen)
}

func TestManualAssignmentPreviewExactLoadsAndStale(t *testing.T) {
	f, pm, lead, project, group := structureFixture(t)
	ctx := t.Context()
	s := masReadService(t, f.DB.Conn)
	target := f.AddAccount(t, authdb.AccountOptions{Email: "preview-target@example.invalid"})
	other := f.AddAccount(t, authdb.AccountOptions{Email: "preview-other@example.invalid"})
	skill := structureSkill(t, f, "Kỹ năng preview")
	task1 := masReadTask(t, f, lead, project, group, skill, "NEW1", true)
	task2 := masReadTask(t, f, lead, project, group, skill, "NEW2", false)
	item1 := masReadDraft(t, s, lead.UserID, project, task1, target.EmployeeID)
	item2 := masReadDraft(t, s, lead.UserID, project, task2, target.EmployeeID)
	// Dữ liệu dựng trực tiếp chỉ kiểm tổng tải; không thay bằng chứng adapter confirm.
	for _, status := range []string{"ASSIGNED", "IN_PROGRESS", "PAUSED", "PENDING_REVIEW", "DONE", "CANCELLED"} {
		projectTask(t, f, project, "LOAD-"+status, status, &target.EmployeeID)
	}
	var openProject, closedProject int
	for _, pair := range []struct {
		code, status string
		out          *int
	}{{"LOAD-OPEN", "IN_PROGRESS", &openProject}, {"LOAD-CLOSED", "CLOSED", &closedProject}} {
		authdb.Require(t, "dự án tổng hợp tải", f.DB.Conn.QueryRow(ctx, `INSERT INTO public.projects(project_code,project_name,start_date,planned_end_date,original_start_date,original_end_date,pm_employee_id,status) VALUES($1,$1,'2026-01-01','2027-12-31','2026-01-01','2027-12-31',$2,$3) RETURNING project_id`, pair.code, pm.EmployeeID, pair.status).Scan(pair.out))
	}
	for _, code := range []string{"LARGE1", "LARGE2"} {
		id := projectTask(t, f, openProject, code, "ASSIGNED", &target.EmployeeID)
		projectExec(t, f, `UPDATE public.tasks SET estimate_hours=99999999.99 WHERE task_id=$1`, id)
	}
	projectTask(t, f, closedProject, "IGNORE-CLOSED", "ASSIGNED", &target.EmployeeID)
	in := ma.PreviewInput{ActorID: lead.UserID, ProjectID: project, Items: []ma.DraftItem{item1, item2}}
	beforeKeys := catalogCount(t, f, `SELECT count(*) FROM public.idempotency_records`)
	beforeAssignments := catalogCount(t, f, `SELECT count(*) FROM public.assignments`)
	beforeNotifications := catalogCount(t, f, `SELECT count(*) FROM public.notifications`)
	out, err := s.Preview(ctx, in)
	authdb.Require(t, "preview nhiều task cùng người", err)
	if len(out.People) != 1 || len(out.Items) != 2 || out.People[0].CurrentLoad.OpenTaskCount != 6 || out.People[0].CurrentLoad.EstimateHours != "200000003.98" || out.People[0].AddedEstimateHours != "3.00" || out.People[0].ProjectedLoad.EstimateHours != "200000006.98" || out.People[0].ProjectedLoad.OpenProjectCount != 2 || !out.Items[0].RequiresOverride || out.Items[0].OverrideReasonProvided {
		t.Fatal("preview cộng tải hoặc mandatory warning sai")
	}
	if beforeKeys != catalogCount(t, f, `SELECT count(*) FROM public.idempotency_records`) || beforeAssignments != catalogCount(t, f, `SELECT count(*) FROM public.assignments`) || beforeNotifications != catalogCount(t, f, `SELECT count(*) FROM public.notifications`) {
		t.Fatal("preview ghi nghiệp vụ")
	}
	item2.EmployeeID = other.EmployeeID
	c, err := s.Candidates(ctx, ma.CandidateQuery{DirectoryQuery: ma.DirectoryQuery{ActorID: lead.UserID}, ProjectID: project, TaskID: task2, EmployeeID: other.EmployeeID})
	authdb.Require(t, "đọc candidate thứ2", err)
	item2.SkillFingerprint = c.Items[0].SkillFingerprint
	out, err = s.Preview(ctx, ma.PreviewInput{ActorID: lead.UserID, ProjectID: project, Items: []ma.DraftItem{item1, item2}})
	authdb.Require(t, "preview hai người", err)
	if len(out.People) != 2 || out.People[1].ProjectedLoad.OpenProjectCount != 1 {
		t.Fatal("project mới phải cộng một")
	}
	masReadOfficial(t, f, target.EmployeeID, skill, lead.UserID, "BASIC", nil)
	_, err = s.Preview(ctx, in)
	masReadWant(t, err, ma.ErrStale)
	in.Items[0] = masReadDraft(t, s, lead.UserID, project, task1, target.EmployeeID)
	projectExec(t, f, `UPDATE public.tasks SET acceptance_criteria='Tiêu chí mới' WHERE task_id=$1`, task1)
	_, err = s.Preview(ctx, in)
	masReadWant(t, err, ma.ErrStale)
	// ID ngoài project được trả chung trước lỗi stale của dòng trước.
	in.Items = append(in.Items, ma.DraftItem{TaskID: 2147483647, EmployeeID: target.EmployeeID, SpecFingerprint: strings.Repeat("a", 64), SkillFingerprint: strings.Repeat("b", 64)})
	_, err = s.Preview(ctx, in)
	masReadWant(t, err, ma.ErrNotFound)
}

func TestManualAssignmentDirectoryAndPersonnelSnapshot(t *testing.T) {
	f, _, lead, project, _ := structureFixture(t)
	ctx := t.Context()
	s := masReadService(t, f.DB.Conn)
	target := f.AddAccount(t, authdb.AccountOptions{Email: "snapshot-person@example.invalid"})
	skill := structureSkill(t, f, "Kỹ năng snapshot")
	masReadOfficial(t, f, target.EmployeeID, skill, lead.UserID, "BASIC", nil)
	worker := f.DB.Connect(t)
	changed := false
	hooked := masReadService(t, catalogHookDB{db: f.DB.Conn, afterRow: func(sql string) {
		if changed || !strings.HasPrefix(sql, "SELECT count(*) FROM public.employees") {
			return
		}
		changed = true
		_, e := worker.Exec(ctx, `UPDATE public.employees SET fullname='Nhãn mới ngoài snapshot' WHERE employee_id=$1`, target.EmployeeID)
		authdb.Require(t, "đổi nhãn sau count", e)
		_, e = worker.Exec(ctx, `UPDATE public.users SET must_change_password=true WHERE user_id=$1`, target.UserID)
		authdb.Require(t, "đổi eligibility sau count", e)
		_, e = worker.Exec(ctx, `UPDATE public.projects SET technical_lead_employee_id=NULL WHERE project_id=$1`, project)
		authdb.Require(t, "thu trách nhiệm sau count", e)
	}})
	page, err := hooked.Directory(ctx, ma.DirectoryQuery{ActorID: lead.UserID, Search: target.EmployeeCode})
	authdb.Require(t, "directory snapshot sau count", err)
	if !changed || page.Total != 1 || len(page.Items) != 1 || page.Items[0].Person.Fullname != target.Fullname {
		t.Fatal("directory count/items/permission khác snapshot")
	}
	_, err = s.Directory(ctx, ma.DirectoryQuery{ActorID: lead.UserID})
	masReadWant(t, err, ma.ErrForbidden)
	projectExec(t, f, `UPDATE public.projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, lead.EmployeeID, project)
	projectExec(t, f, `UPDATE public.users SET must_change_password=false WHERE user_id=$1`, target.UserID)
	changed = false
	hooked = masReadService(t, catalogHookDB{db: f.DB.Conn, afterRow: func(sql string) {
		if changed || !strings.HasPrefix(sql, "SELECT count(*) FROM public.employee_skills") {
			return
		}
		changed = true
		_, e := worker.Exec(ctx, `UPDATE public.employee_skills SET proficiency_level='EXPERT' WHERE employee_id=$1 AND skill_id=$2`, target.EmployeeID, skill)
		authdb.Require(t, "đổi official sau count", e)
	}})
	detail, err := hooked.Personnel(ctx, ma.DetailQuery{ActorID: lead.UserID, EmployeeID: target.EmployeeID})
	authdb.Require(t, "personnel skill snapshot", err)
	if !changed || detail.Skills.Total != 1 || len(detail.Skills.Items) != 1 || detail.Skills.Items[0].Level != "BASIC" {
		t.Fatal("detail kỹ năng khác snapshot")
	}
	detail, err = s.Personnel(ctx, ma.DetailQuery{ActorID: lead.UserID, EmployeeID: target.EmployeeID})
	authdb.Require(t, "official mới sau snapshot", err)
	if detail.Skills.Items[0].Level != "EXPERT" {
		t.Fatal("snapshot giữ quá phạm vi thao tác")
	}
}

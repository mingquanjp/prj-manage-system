//go:build integration

package postgres_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	"ai-staffing/internal/testutil/authdb"
)

func masOwnService(t *testing.T, db accountBeginner) *ma.MyTasksService {
	t.Helper()
	repo, err := postgres.NewMyTasksRepository(db, 10*time.Second)
	authdb.Require(t, "adapter chính chủ", err)
	service, err := ma.NewMyTasksService(repo)
	authdb.Require(t, "service chính chủ", err)
	return service
}
func TestMASMyTasksActualConfirmAndProjection(t *testing.T) {
	f, lead, target, _, in := masConfirmFixture(t, 3)
	ctx := t.Context()
	assigned, err := masConfirmService(t, f.DB.Conn).Confirm(ctx, in)
	authdb.Require(t, "phân công bằng adapter thật", err)
	s := masOwnService(t, f.DB.Conn)
	projectExec(t, f, `UPDATE projects SET note='private-project-note' WHERE project_id=$1`, in.ProjectID)
	projectExec(t, f, `UPDATE tasks SET task_name='Tên%_\ riêng' WHERE task_id=$1`, in.Items[0].TaskID)
	// Nới riêng fixture cho vị trí legacy NULL; schema sản phẩm giữ nguyên.
	projectExec(t, f, `ALTER TABLE employees ALTER COLUMN position_id DROP NOT NULL`)
	projectExec(t, f, `UPDATE employees SET position_id=NULL WHERE employee_id=$1`, lead.EmployeeID)
	page, err := s.ListMyTasks(ctx, ma.MyTaskQuery{ActorID: target.UserID, PageSize: 2})
	authdb.Require(t, "list chính chủ trước Start", err)
	if page.Total != 3 || len(page.Items) != 2 || page.Items[0].ProjectStatus != "PLANNING" || page.Items[0].TaskStatus != "ASSIGNED" {
		t.Fatal("sai list/page/trạng thái trước Start")
	}
	page, err = s.ListMyTasks(ctx, ma.MyTaskQuery{ActorID: target.UserID, Page: 2, PageSize: 2})
	authdb.Require(t, "trang cuối", err)
	if page.Total != 3 || len(page.Items) != 1 {
		t.Fatal("mất total/trang cuối")
	}
	page, err = s.ListMyTasks(ctx, ma.MyTaskQuery{ActorID: target.UserID, Page: 999})
	authdb.Require(t, "trang rỗng", err)
	if page.Total != 3 || len(page.Items) != 0 {
		t.Fatal("trang rỗng mất total")
	}
	page, err = s.ListMyTasks(ctx, ma.MyTaskQuery{ActorID: target.UserID, Search: "%_\\", ProjectID: in.ProjectID, Status: "ASSIGNED"})
	authdb.Require(t, "lọc literal kết hợp", err)
	if page.Total != 1 || page.Items[0].TaskID != in.Items[0].TaskID {
		t.Fatal("wildcard bị coi là mẫu SQL")
	}
	page, err = s.ListMyTasks(ctx, ma.MyTaskQuery{ActorID: target.UserID, ProjectID: 2147483647})
	authdb.Require(t, "không mở dự án ngoài quyền từ filter", err)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatal("filter trả việc ngoài project")
	}
	detail, err := s.MyTask(ctx, ma.OwnTaskQuery{ActorID: target.UserID, TaskID: in.Items[0].TaskID})
	authdb.Require(t, "detail chính chủ", err)
	if detail.Summary.AssignmentID != assigned.Items[0].AssignmentID || !detail.Summary.AssignedAt.Equal(assigned.Items[0].AssignedAt) || detail.Spec.TaskID != in.Items[0].TaskID || len(detail.Spec.Requirements) != 1 || detail.AssignedBy.EmployeeID != lead.EmployeeID || detail.AssignedBy.Position != nil || detail.ExecutionAvailable {
		t.Fatal("detail thiếu/sai dữ liệu hoặc mở execution")
	}
	raw, err := json.Marshal(detail)
	authdb.Require(t, "serialize projection", err)
	for _, forbidden := range []string{"private-project-note", "@example.invalid", "email", "phone", "address", "user_id", "password"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatal("projection mở dữ liệu ngoài mục đích")
		}
	}
	_, err = masStartService(t, f.DB.Conn).Start(ctx, masStartInput(t, f, in.ProjectID))
	authdb.Require(t, "PM Start bằng adapter thật", err)
	detail, err = s.MyTask(ctx, ma.OwnTaskQuery{ActorID: target.UserID, TaskID: in.Items[0].TaskID})
	authdb.Require(t, "đọc sau Start", err)
	if detail.Summary.ProjectStatus != "IN_PROGRESS" || detail.Summary.TaskStatus != "ASSIGNED" || detail.ExecutionAvailable {
		t.Fatal("Start project làm đổi task hoặc mở execution")
	}
	// Enum đọc giữ tương thích; thay trạng thái bằng writer kiểm soát không chứng minh execution.
	projectExec(t, f, `UPDATE tasks SET status='DONE' WHERE task_id=$1`, in.Items[0].TaskID)
	page, err = s.ListMyTasks(ctx, ma.MyTaskQuery{ActorID: target.UserID})
	authdb.Require(t, "đọc terminal còn lượt giao hợp lệ", err)
	if page.Total != 3 || page.Items[0].TaskStatus != "DONE" {
		t.Fatal("mặc định lọc mất trạng thái đọc hợp lệ")
	}
	if catalogCount(t, f, `SELECT count(*) FROM assignments`) != 3 || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 3 || catalogCount(t, f, `SELECT count(*) FROM work_logs`) != 0 {
		t.Fatal("GET tạo thêm tác động")
	}
}

func TestMASMyTasksCurrentOwnershipAndSession(t *testing.T) {
	f, _, target, _, in := masConfirmFixture(t, 1)
	_, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), in)
	authdb.Require(t, "phân công thật", err)
	s := masOwnService(t, f.DB.Conn)
	task := in.Items[0].TaskID
	outsider := f.AddAccount(t, authdb.AccountOptions{Email: "own-admin@example.invalid", Roles: []string{"DIRECTOR", "ADMIN", "HR"}})
	_, err = s.MyTask(t.Context(), ma.OwnTaskQuery{ActorID: outsider.UserID, TaskID: task})
	masReadWant(t, err, ma.ErrNotFound)
	page, err := s.ListMyTasks(t.Context(), ma.MyTaskQuery{ActorID: outsider.UserID})
	authdb.Require(t, "người không có việc", err)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatal("role mở việc người khác")
	}
	_, err = s.MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: 2147483647})
	masReadWant(t, err, ma.ErrNotFound)
	projectExec(t, f, `UPDATE tasks SET current_assignee_id=$1 WHERE task_id=$2`, outsider.EmployeeID, task)
	_, err = s.MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: task})
	masReadWant(t, err, ma.ErrNotFound)
	page, err = s.ListMyTasks(t.Context(), ma.MyTaskQuery{ActorID: target.UserID})
	authdb.Require(t, "list bỏ projection lệch", err)
	if page.Total != 0 {
		t.Fatal("current assignee lệch vẫn đọc")
	}
	projectExec(t, f, `UPDATE tasks SET current_assignee_id=$1 WHERE task_id=$2`, target.EmployeeID, task)
	projectExec(t, f, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$1,end_reason='Kết thúc kiểm quyền' WHERE task_id=$2`, outsider.UserID, task)
	_, err = s.MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: task})
	masReadWant(t, err, ma.ErrNotFound)
	newUser := f.AddAccount(t, authdb.AccountOptions{Email: "own-relinked@example.invalid", WithoutEmployee: true}).UserID
	for _, mode := range []string{"limited", "locked", "inactive", "linkage"} {
		projectExec(t, f, `UPDATE users SET status='ACTIVE',must_change_password=false WHERE user_id=$1`, target.UserID)
		projectExec(t, f, `UPDATE employees SET employment_status='ACTIVE' WHERE employee_id=$1`, target.EmployeeID)
		want := ma.ErrUnauthenticated
		switch mode {
		case "limited":
			projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, target.UserID)
			want = ma.ErrPasswordChangeRequired
		case "locked":
			projectExec(t, f, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, target.UserID)
		case "inactive":
			projectExec(t, f, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, target.EmployeeID)
		case "linkage":
			projectExec(t, f, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, newUser, target.EmployeeID)
		}
		_, err = s.ListMyTasks(t.Context(), ma.MyTaskQuery{ActorID: target.UserID})
		masReadWant(t, err, want)
		_, err = s.MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: task})
		masReadWant(t, err, want)
	}
}

func TestMASMyTasksReadSnapshot(t *testing.T) {
	f, _, target, _, in := masConfirmFixture(t, 1)
	_, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), in)
	authdb.Require(t, "phân công thật", err)
	worker := f.DB.Connect(t)
	// Writer thứ hai đổi phiên và lượt giao sau count, trước items; không kiểm adapter thu hồi.
	hook := catalogHookDB{db: f.DB.Conn, hook: func() {
		_, e := worker.Exec(t.Context(), `UPDATE users SET must_change_password=true WHERE user_id=$1`, target.UserID)
		authdb.Require(t, "đổi quyền giữa snapshot", e)
		_, e = worker.Exec(t.Context(), `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$1,end_reason='Hết lượt' WHERE task_id=$2`, target.UserID, in.Items[0].TaskID)
		authdb.Require(t, "kết thúc lượt giữa snapshot", e)
	}}
	page, err := masOwnService(t, hook).ListMyTasks(t.Context(), ma.MyTaskQuery{ActorID: target.UserID})
	authdb.Require(t, "list giữ snapshot", err)
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatal("count/items ghép khác snapshot")
	}
	_, err = masOwnService(t, f.DB.Conn).ListMyTasks(t.Context(), ma.MyTaskQuery{ActorID: target.UserID})
	masReadWant(t, err, ma.ErrPasswordChangeRequired)
	projectExec(t, f, `UPDATE users SET must_change_password=false WHERE user_id=$1`, target.UserID)
	page, err = masOwnService(t, f.DB.Conn).ListMyTasks(t.Context(), ma.MyTaskQuery{ActorID: target.UserID})
	authdb.Require(t, "đọc sau writer", err)
	if page.Total != 0 {
		t.Fatal("lượt đã hết vẫn đọc")
	}
}

func TestMASMyTaskDetailSnapshot(t *testing.T) {
	f, lead, target, _, in := masConfirmFixture(t, 1)
	_, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), in)
	authdb.Require(t, "phân công thật", err)
	worker := f.DB.Connect(t)
	changed := false
	// Writer chạy sau summary có quyền; detail phải giữ cả requirements/người giao từ snapshot đó.
	hook := catalogHookDB{db: f.DB.Conn, afterRow: func(query string) {
		if changed || !strings.HasPrefix(query, "SELECT t.task_id,t.task_code,t.task_name,p.project_id") {
			return
		}
		changed = true
		_, e := worker.Exec(t.Context(), `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$1,end_reason='Kết thúc giữa snapshot' WHERE task_id=$2`, target.UserID, in.Items[0].TaskID)
		authdb.Require(t, "đổi lượt giao sau summary", e)
		_, e = worker.Exec(t.Context(), `UPDATE task_requirements SET required_level='EXPERT' WHERE task_id=$1`, in.Items[0].TaskID)
		authdb.Require(t, "đổi requirement sau summary", e)
		_, e = worker.Exec(t.Context(), `UPDATE employees SET fullname='Tên người giao mới' WHERE employee_id=$1`, lead.EmployeeID)
		authdb.Require(t, "đổi người giao sau summary", e)
	}}
	detail, err := masOwnService(t, hook).MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: in.Items[0].TaskID})
	authdb.Require(t, "detail snapshot", err)
	if !changed || detail.Spec.Requirements[0].RequiredLevel != "INTERMEDIATE" || detail.AssignedBy.Fullname == "Tên người giao mới" {
		t.Fatal("detail ghép dữ liệu snapshot mới")
	}
	_, err = masOwnService(t, f.DB.Conn).MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: in.Items[0].TaskID})
	masReadWant(t, err, ma.ErrNotFound)
}

func TestMASMyTaskKeepsHistoricalAssignerAfterUserRelink(t *testing.T) {
	f, lead, target, _, in := masConfirmFixture(t, 1)
	assigned, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), in)
	authdb.Require(t, "phân công thật trước đổi liên kết người giao", err)
	// Schema yêu cầu user_id NOT NULL; đổi sang user hợp lệ để giữ đúng FK và employee lịch sử.
	assignerUser := f.AddAccount(t, authdb.AccountOptions{Email: "historical-assigner@example.invalid", WithoutEmployee: true}).UserID
	ownerUser := f.AddAccount(t, authdb.AccountOptions{Email: "historical-owner@example.invalid", WithoutEmployee: true}).UserID
	projectExec(t, f, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, assignerUser, lead.EmployeeID)
	detail, err := masOwnService(t, f.DB.Conn).MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: in.Items[0].TaskID})
	authdb.Require(t, "chính chủ vẫn đọc được lượt giao", err)
	if detail.AssignedBy.EmployeeID != lead.EmployeeID || detail.Summary.AssignmentID != assigned.Items[0].AssignmentID || !detail.Summary.AssignedAt.Equal(assigned.Items[0].AssignedAt) {
		t.Fatal("mất hoặc đổi tham chiếu lịch sử người giao")
	}
	projectExec(t, f, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, ownerUser, target.EmployeeID)
	_, err = masOwnService(t, f.DB.Conn).MyTask(t.Context(), ma.OwnTaskQuery{ActorID: target.UserID, TaskID: in.Items[0].TaskID})
	masReadWant(t, err, ma.ErrUnauthenticated)
}

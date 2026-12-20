//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func executionTransitions(t *testing.T, db accountBeginner) *te.TransitionService {
	t.Helper()
	r, e := postgres.NewTaskExecutionTransitionRepository(db, 10*time.Second)
	authdb.Require(t, "adapter transition", e)
	s, e := te.NewTransitionService(r)
	authdb.Require(t, "service transition", e)
	return s
}
func executionReads(t *testing.T, db accountBeginner) *te.ReadService {
	t.Helper()
	r, e := postgres.NewTaskExecutionReadRepository(db, 10*time.Second)
	authdb.Require(t, "adapter read", e)
	s, e := te.NewReadService(r)
	authdb.Require(t, "service read", e)
	return s
}
func executionInput(x executionFixture) te.TransitionInput {
	return te.TransitionInput{ActorID: x.Worker.UserID, TaskID: x.TaskID, ExpectedState: te.ExpectedState{ExpectedAssignmentID: x.AssignmentID, ExpectedStatusHistoryID: x.HistoryID}}
}
func TestExecutionTransitionsActualAndABA(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	s := executionTransitions(t, f.DB.Conn)
	reads := executionReads(t, f.DB.Conn)
	get, e := reads.Execution(t.Context(), te.OwnTaskQuery{ActorID: x.Worker.UserID, TaskID: x.TaskID})
	authdb.Require(t, "execution bản đầu", e)
	if get.AssignedBy.EmployeeID != x.Lead.EmployeeID || get.LastStatusHistoryID != x.HistoryID || len(get.Spec.Requirements) != 1 || get.Spec.Requirements[0].CategoryName == "" || len(get.AllowedActions) != 1 || get.AllowedActions[0] != "START" {
		t.Fatal("projection thiếu dữ liệu canonical")
	}
	in := executionInput(x)
	started, e := s.Start(t.Context(), in)
	authdb.Require(t, "Start thật", e)
	_, e = s.Start(t.Context(), in)
	structureError(t, e, te.ErrStaleTask)
	in.ExpectedStatusHistoryID = started.StatusHistoryID
	in.Reason = "\u2003Chờ dữ liệu\u2003"
	paused, e := s.Pause(t.Context(), in)
	authdb.Require(t, "Pause thật", e)
	var reason string
	var actor int
	var stamp time.Time
	authdb.Require(t, "history Pause", f.DB.Conn.QueryRow(t.Context(), `SELECT reason,actor_id,occurred_at FROM task_status_history WHERE history_id=$1`, paused.StatusHistoryID).Scan(&reason, &actor, &stamp))
	if reason != "Chờ dữ liệu" || actor != x.Worker.UserID || !stamp.Equal(paused.OccurredAt) {
		t.Fatal("history sai actor/reason/thời điểm")
	}
	in.ExpectedStatusHistoryID = paused.StatusHistoryID
	in.Reason = ""
	resumed, e := s.Resume(t.Context(), in)
	authdb.Require(t, "Resume thật", e)
	in.ExpectedStatusHistoryID = started.StatusHistoryID
	in.Reason = "Lệnh từ bản cũ"
	_, e = s.Pause(t.Context(), in)
	structureError(t, e, te.ErrStaleTask)
	in.ExpectedStatusHistoryID = resumed.StatusHistoryID
	in.Reason = ""
	_, e = s.Start(t.Context(), in)
	structureError(t, e, te.ErrInvalidTaskState)
	if catalogCount(t, f, `SELECT count(*) FROM work_logs`) != 0 || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 1 || catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1`, x.TaskID) != 5 {
		t.Fatal("transition phát sinh log/noti hoặc history không đúng")
	}
}
func TestExecutionTransitionRightsAndOrder(t *testing.T) {
	for _, mode := range []string{"PM", "lead", "admin", "director", "HR", "limited", "locked", "inactive", "actor missing", "PTCM self", "planning", "closed", "stale assignment", "stale history"} {
		t.Run(mode, func(t *testing.T) {
			x := executionAssignedFixture(t, 0)
			f := x.Fixture
			in := executionInput(x)
			want := te.ErrNotFound
			switch mode {
			case "PM":
				in.ActorID = x.PM.UserID
			case "lead":
				in.ActorID = x.Lead.UserID
			case "admin", "director", "HR":
				role := "ADMIN"
				if mode == "director" {
					role = "DIRECTOR"
				}
				if mode == "HR" {
					role = "HR"
				}
				in.ActorID = f.AddAccount(t, authdb.AccountOptions{Email: "outside@example.invalid", Roles: []string{role}}).UserID
			case "limited":
				projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, in.ActorID)
				want = te.ErrPasswordChangeRequired
			case "locked":
				projectExec(t, f, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, in.ActorID)
				want = te.ErrUnauthenticated
			case "inactive":
				projectExec(t, f, `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`, in.ActorID)
				want = te.ErrUnauthenticated
			case "actor missing":
				in.ActorID = 2000000000
				want = te.ErrUnauthenticated
			case "PTCM self":
				projectExec(t, f, `UPDATE projects SET technical_lead_employee_id=$2 WHERE project_id=$1`, x.ProjectID, x.Worker.EmployeeID)
				want = te.ErrForbidden
			case "planning", "closed":
				status := "PLANNING"
				if mode == "closed" {
					status = "CLOSED"
				}
				projectExec(t, f, `UPDATE projects SET status=$2::project_status WHERE project_id=$1`, x.ProjectID, status)
				in.ExpectedStatusHistoryID++
				want = te.ErrInvalidProjectState
			case "stale assignment":
				in.ExpectedAssignmentID++
				want = te.ErrStaleTask
			case "stale history":
				in.ExpectedStatusHistoryID++
				want = te.ErrStaleTask
			}
			_, e := executionTransitions(t, f.DB.Conn).Start(t.Context(), in)
			structureError(t, e, want)
			if catalogCount(t, f, `SELECT count(*) FROM tasks WHERE task_id=$1 AND status='ASSIGNED'`, x.TaskID) != 1 {
				t.Fatal("lỗi quyền/trạng thái vẫn ghi")
			}
		})
	}
}
func TestExecutionReadPlanningAndEndedOwnProjection(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	s := executionReads(t, f.DB.Conn)
	projectExec(t, f, `UPDATE projects SET status='PLANNING' WHERE project_id=$1`, x.ProjectID)
	v, e := s.Execution(t.Context(), te.OwnTaskQuery{ActorID: x.Worker.UserID, TaskID: x.TaskID})
	authdb.Require(t, "đọc PLANNING", e)
	if len(v.AllowedActions) != 0 {
		t.Fatal("PLANNING vẫn cho action")
	}
	// Writer chỉ dựng lượt kết thúc để kiểm projection; không chứng minh adapter nghiệm thu.
	projectExec(t, f, `UPDATE tasks SET status='DONE',accepted_at=clock_timestamp() WHERE task_id=$1`, x.TaskID)
	projectExec(t, f, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$2,end_reason='DONE' WHERE assignment_id=$1`, x.AssignmentID, x.Lead.UserID)
	_, e = s.Execution(t.Context(), te.OwnTaskQuery{ActorID: x.Worker.UserID, TaskID: x.TaskID})
	structureError(t, e, te.ErrNotFound)
	q := te.ContributionQuery{ActorID: x.Worker.UserID, TaskID: x.TaskID}
	page, e := s.ListContributions(t.Context(), q)
	authdb.Require(t, "đóng góp own", e)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].AssignmentID != x.AssignmentID {
		t.Fatal(page)
	}
	q.Page = 2
	page, e = s.ListContributions(t.Context(), q)
	authdb.Require(t, "trang rỗng", e)
	if page.Total != 1 || page.Items == nil || len(page.Items) != 0 {
		t.Fatal(page)
	}
	detail, e := s.Contribution(t.Context(), te.ContributionDetailQuery{ActorID: x.Worker.UserID, AssignmentID: x.AssignmentID})
	authdb.Require(t, "chi tiết đóng góp", e)
	if detail.AssignedBy.EmployeeID != x.Lead.EmployeeID || detail.EndedBy.EmployeeID != x.Lead.EmployeeID || detail.Spec.EstimateHours == "" {
		t.Fatal(detail)
	}
	_, e = s.Contribution(t.Context(), te.ContributionDetailQuery{ActorID: x.PM.UserID, AssignmentID: x.AssignmentID})
	structureError(t, e, te.ErrNotFound)
	q = te.ContributionQuery{ActorID: x.PM.UserID}
	page, e = s.ListContributions(t.Context(), q)
	authdb.Require(t, "người ngoài có trang rỗng", e)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatal("lộ lượt người khác")
	}
	projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, x.Worker.UserID)
	_, e = s.Contribution(t.Context(), te.ContributionDetailQuery{ActorID: x.Worker.UserID, AssignmentID: x.AssignmentID})
	structureError(t, e, te.ErrPasswordChangeRequired)
}
func TestExecutionTransitionConcurrentTabs(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	first, second := f.DB.Connect(t), f.DB.Connect(t)
	block, release, entered := catalogBarrier(t, ctx)
	a, b := make(chan error, 1), make(chan error, 1)
	in := executionInput(x)
	go func() {
		_, e := executionTransitions(t, catalogHookDB{db: first, beforeCommit: block}).Start(ctx, in)
		a <- e
	}()
	waitCatalogSignal(t, ctx, entered)
	observer, e := f.DB.Conn.Begin(ctx)
	authdb.Require(t, "observer", e)
	defer observer.Rollback(context.Background())
	go func() { _, e := executionTransitions(t, second).Start(ctx, in); b <- e }()
	waitForAuthLock(t, ctx, observer, first.PgConn().PID(), second.PgConn().PID())
	release()
	authdb.Require(t, "tab thứ nhất", catalogResult(t, ctx, a))
	structureError(t, catalogResult(t, ctx, b), te.ErrStaleTask)
	if catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1 AND new_status='IN_PROGRESS'`, x.TaskID) != 1 {
		t.Fatal("hai tab nhân history")
	}
}
func TestExecutionTransitionWriteRollback(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	projectExec(t, f, `CREATE FUNCTION tex_fail_history() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RAISE EXCEPTION ''controlled history failure''; END'`)
	projectExec(t, f, `CREATE TRIGGER tex_fail_history BEFORE INSERT ON task_status_history FOR EACH ROW EXECUTE FUNCTION tex_fail_history()`)
	_, e := executionTransitions(t, f.DB.Conn).Start(t.Context(), executionInput(x))
	structureError(t, e, te.ErrPersistence)
	if catalogCount(t, f, `SELECT count(*) FROM tasks WHERE task_id=$1 AND status='ASSIGNED'`, x.TaskID) != 1 || catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1`, x.TaskID) != 2 {
		t.Fatal("history failure không rollback task")
	}
}

func TestExecutionTransitionCommitOutcome(t *testing.T) {
	for _, mode := range []string{"rollback", "lost", "deferred", "task write"} {
		t.Run(mode, func(t *testing.T) {
			x := executionAssignedFixture(t, 0)
			f := x.Fixture
			var db accountBeginner = f.DB.Conn
			unknown := false
			switch mode {
			case "rollback":
				db = accountCommitRollbackDB{f.DB.Conn}
			case "lost":
				db = catalogHookDB{db: f.DB.Conn, commitLost: true}
				unknown = true
			case "deferred":
				projectExec(t, f, `CREATE FUNCTION tex_deferred_fail() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RAISE EXCEPTION ''controlled deferred failure'' USING ERRCODE=''23514''; END'; CREATE CONSTRAINT TRIGGER tex_deferred_fail AFTER INSERT ON task_status_history DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION tex_deferred_fail()`)
			case "task write":
				projectExec(t, f, `CREATE FUNCTION tex_task_fail() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RAISE EXCEPTION ''controlled task failure''; END'; CREATE TRIGGER tex_task_fail BEFORE UPDATE ON tasks FOR EACH ROW EXECUTE FUNCTION tex_task_fail()`)
			}
			got, e := executionTransitions(t, db).Start(t.Context(), executionInput(x))
			if e == nil || got.TaskID != 0 || errors.Is(e, te.ErrCommitUnknown) != unknown {
				t.Fatal("fault thành success hoặc sai outcome", e)
			}
			want := 0
			if unknown {
				want = 1
			}
			if catalogCount(t, f, `SELECT count(*) FROM tasks WHERE task_id=$1 AND status='IN_PROGRESS'`, x.TaskID) != want || catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1 AND new_status='IN_PROGRESS'`, x.TaskID) != want {
				t.Fatal("commit fault không nguyên tử hoặc retry")
			}
		})
	}
}
func TestExecutionTransitionRechecksActorUnderLock(t *testing.T) {
	for _, mode := range []string{"limited", "locked", "inactive"} {
		t.Run(mode, func(t *testing.T) {
			x := executionAssignedFixture(t, 0)
			f := x.Fixture
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			holder, waiter := f.DB.Connect(t), f.DB.Connect(t)
			tx, e := holder.Begin(ctx)
			authdb.Require(t, "giữ actor trước transition", e)
			defer tx.Rollback(context.Background())
			query := `UPDATE users SET must_change_password=true WHERE user_id=$1`
			want := te.ErrPasswordChangeRequired
			if mode == "locked" {
				query = `UPDATE users SET status='LOCKED' WHERE user_id=$1`
				want = te.ErrUnauthenticated
			}
			if mode == "inactive" {
				query = `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`
				want = te.ErrUnauthenticated
			}
			_, e = tx.Exec(ctx, query, x.Worker.UserID)
			authdb.Require(t, "đổi điều kiện actor dưới khóa", e)
			done := make(chan error, 1)
			go func() { _, err := executionTransitions(t, waiter).Start(ctx, executionInput(x)); done <- err }()
			observer, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer", e)
			defer observer.Rollback(context.Background())
			waitForAuthLock(t, ctx, observer, holder.PgConn().PID(), waiter.PgConn().PID())
			authdb.Require(t, "commit thay điều kiện actor", tx.Commit(ctx))
			structureError(t, catalogResult(t, ctx, done), want)
		})
	}
}
func TestExecutionContributionSnapshot(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	task, e := structureService(t, f.DB.Conn).CreateTask(t.Context(), structureInput(x.Lead.UserID, x.ProjectID, x.GroupID, x.SkillID))
	authdb.Require(t, "task thứ hai qua PST", e)
	draft := ma.ConfirmInput{ActorID: x.Lead.UserID, ProjectID: x.ProjectID, Key: "22222222-2222-4222-8222-222222222222", Items: []ma.DraftItem{masConfirmDraft(t, f, x.Lead.UserID, x.ProjectID, task.ID, x.Worker.EmployeeID)}}
	assigned, e := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
	authdb.Require(t, "lượt thứ hai qua MAS", e)
	// Writer chỉ dựng lượt kết thúc để kiểm snapshot; không kiểm adapter nghiệm thu.
	projectExec(t, f, `UPDATE tasks SET status='DONE',accepted_at=clock_timestamp() WHERE task_id=$1`, x.TaskID)
	projectExec(t, f, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$2,end_reason='DONE' WHERE assignment_id=$1`, x.AssignmentID, x.Lead.UserID)
	writer := f.DB.Connect(t)
	changed := false
	db := catalogHookDB{db: f.DB.Conn, afterRow: func(sql string) {
		if !changed && strings.Contains(sql, "SELECT count(*)") {
			changed = true
			tx, err := writer.Begin(t.Context())
			authdb.Require(t, "writer sau count", err)
			defer tx.Rollback(context.Background())
			_, err = tx.Exec(t.Context(), `UPDATE tasks SET status='DONE',accepted_at=clock_timestamp() WHERE task_id=$1`, task.ID)
			authdb.Require(t, "kết thúc task thứ hai", err)
			_, err = tx.Exec(t.Context(), `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$2,end_reason='DONE' WHERE assignment_id=$1`, assigned.Items[0].AssignmentID, x.Lead.UserID)
			authdb.Require(t, "kết thúc lượt thứ hai", err)
			_, err = tx.Exec(t.Context(), `UPDATE users SET must_change_password=true WHERE user_id=$1`, x.Worker.UserID)
			authdb.Require(t, "đổi cờ actor cùng transaction", err)
			authdb.Require(t, "commit thay dữ liệu giữa count và items", tx.Commit(t.Context()))
		}
	}}
	page, e := executionReads(t, db).ListContributions(t.Context(), te.ContributionQuery{ActorID: x.Worker.UserID})
	authdb.Require(t, "đếm/trang cùng snapshot", e)
	if !changed || page.Total != 1 || len(page.Items) != 1 || page.Items[0].AssignmentID != x.AssignmentID {
		t.Fatal("count/items bị trộn snapshot", page)
	}
	_, e = executionReads(t, f.DB.Conn).ListContributions(t.Context(), te.ContributionQuery{ActorID: x.Worker.UserID})
	structureError(t, e, te.ErrPasswordChangeRequired)
	projectExec(t, f, `UPDATE users SET must_change_password=false WHERE user_id=$1`, x.Worker.UserID)
	page, e = executionReads(t, f.DB.Conn).ListContributions(t.Context(), te.ContributionQuery{ActorID: x.Worker.UserID})
	authdb.Require(t, "snapshot mới thấy cả hai lượt", e)
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatal("writer không tạo tình huống đổi tập kết quả", page)
	}
}

func TestExecutionEndedProjectionDoesNotExposeLaterAssignee(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	s := executionReads(t, f.DB.Conn)
	next := f.AddAccount(t, authdb.AccountOptions{Email: "later-worker@example.invalid"})
	newLead := f.AddAccount(t, authdb.AccountOptions{Email: "later-lead@example.invalid"})
	// Writer dựng giao lại vì đợt này chưa có adapter reassign; chỉ kiểm ranh giới projection.
	projectExec(t, f, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$2,end_reason='REASSIGNED' WHERE assignment_id=$1`, x.AssignmentID, x.Lead.UserID)
	projectExec(t, f, `UPDATE tasks SET current_assignee_id=$2 WHERE task_id=$1`, x.TaskID, next.EmployeeID)
	projectExec(t, f, `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type) VALUES($1,$2,$3,'MANUAL')`, x.TaskID, next.EmployeeID, x.Lead.EmployeeID)
	projectExec(t, f, `UPDATE projects SET technical_lead_employee_id=$2 WHERE project_id=$1`, x.ProjectID, newLead.EmployeeID)
	_, e := s.Execution(t.Context(), te.OwnTaskQuery{ActorID: x.Worker.UserID, TaskID: x.TaskID})
	structureError(t, e, te.ErrNotFound)
	v, e := s.Execution(t.Context(), te.OwnTaskQuery{ActorID: next.UserID, TaskID: x.TaskID})
	authdb.Require(t, "lượt hiện hành của người sau", e)
	if v.AssignedBy.EmployeeID != x.Lead.EmployeeID || v.AssignedBy.EmployeeID == newLead.EmployeeID {
		t.Fatal("người giao bị suy từ PTCM hiện hành")
	}
	d, e := s.Contribution(t.Context(), te.ContributionDetailQuery{ActorID: x.Worker.UserID, AssignmentID: x.AssignmentID})
	authdb.Require(t, "đóng góp người trước", e)
	if d.Contribution.AssignmentID != x.AssignmentID || d.Contribution.EndReason != "REASSIGNED" || d.AssignedBy.EmployeeID != x.Lead.EmployeeID {
		t.Fatal(d)
	}
	_, e = s.Contribution(t.Context(), te.ContributionDetailQuery{ActorID: next.UserID, AssignmentID: x.AssignmentID})
	structureError(t, e, te.ErrNotFound)
	page, e := s.ListContributions(t.Context(), te.ContributionQuery{ActorID: x.Worker.UserID, TaskID: x.TaskID})
	authdb.Require(t, "danh sách chỉ lượt trước", e)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].AssignmentID != x.AssignmentID {
		t.Fatal(page)
	}
}

func TestExecutionSeveralTasksInProgress(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	task, e := structureService(t, f.DB.Conn).CreateTask(t.Context(), structureInput(x.Lead.UserID, x.ProjectID, x.GroupID, x.SkillID))
	authdb.Require(t, "task thứ hai qua PST", e)
	draft := ma.ConfirmInput{ActorID: x.Lead.UserID, ProjectID: x.ProjectID, Key: "22222222-2222-4222-8222-222222222222", Items: []ma.DraftItem{masConfirmDraft(t, f, x.Lead.UserID, x.ProjectID, task.ID, x.Worker.EmployeeID)}}
	assigned, e := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
	authdb.Require(t, "giao task thứ hai qua MAS", e)
	s := executionTransitions(t, f.DB.Conn)
	_, e = s.Start(t.Context(), executionInput(x))
	authdb.Require(t, "Start task thứ nhất", e)
	detail, e := executionReads(t, f.DB.Conn).Execution(t.Context(), te.OwnTaskQuery{ActorID: x.Worker.UserID, TaskID: task.ID})
	authdb.Require(t, "bản đọc task thứ hai", e)
	_, e = s.Start(t.Context(), te.TransitionInput{ActorID: x.Worker.UserID, TaskID: task.ID, ExpectedState: te.ExpectedState{ExpectedAssignmentID: assigned.Items[0].AssignmentID, ExpectedStatusHistoryID: detail.LastStatusHistoryID}})
	authdb.Require(t, "Start task thứ hai khi task đầu đang làm", e)
	if catalogCount(t, f, `SELECT count(*) FROM tasks WHERE current_assignee_id=$1 AND status='IN_PROGRESS'`, x.Worker.EmployeeID) != 2 || catalogCount(t, f, `SELECT count(*) FROM work_logs`) != 0 {
		t.Fatal("tự hạn chế một task hoặc tạo giờ")
	}
}

func TestExecutionTransitionTimeoutAndCallerCancelBeforeCommit(t *testing.T) {
	for _, mode := range []string{"timeout", "caller cancel"} {
		t.Run(mode, func(t *testing.T) {
			x := executionAssignedFixture(t, 0)
			f := x.Fixture
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			holder, waiter := f.DB.Connect(t), f.DB.Connect(t)
			lock, e := holder.Begin(ctx)
			authdb.Require(t, "transaction giữ actor", e)
			defer lock.Rollback(context.Background())
			_, e = lock.Exec(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, x.Worker.UserID)
			authdb.Require(t, "khóa actor trước transition", e)
			timeout := 10 * time.Second
			if mode == "timeout" {
				timeout = 500 * time.Millisecond
			}
			repo, e := postgres.NewTaskExecutionTransitionRepository(waiter, timeout)
			authdb.Require(t, "adapter có timeout", e)
			service, e := te.NewTransitionService(repo)
			authdb.Require(t, "service kiểm hủy trước commit", e)
			caller, stop := context.WithCancel(ctx)
			defer stop()
			type result struct {
				out te.TransitionResult
				err error
			}
			done := make(chan result, 1)
			go func() { out, err := service.Start(caller, executionInput(x)); done <- result{out, err} }()
			observer, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer đợi actor lock", e)
			defer observer.Rollback(context.Background())
			waitForAuthLock(t, ctx, observer, holder.PgConn().PID(), waiter.PgConn().PID())
			if mode == "caller cancel" {
				stop()
			}
			var got result
			select {
			case got = <-done:
			case <-ctx.Done():
				t.Fatal("transition không kết thúc sau timeout/cancel")
			}
			want := te.ErrUnavailable
			if mode == "caller cancel" {
				want = context.Canceled
			}
			if got.out.TaskID != 0 || !errors.Is(got.err, want) || errors.Is(got.err, te.ErrCommitUnknown) {
				t.Fatal("sai phân loại lỗi trước commit", got)
			}
			authdb.Require(t, "nhả actor lock", lock.Rollback(ctx))
			if catalogCount(t, f, `SELECT count(*) FROM tasks WHERE task_id=$1 AND status='ASSIGNED'`, x.TaskID) != 1 || catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE task_id=$1`, x.TaskID) != 2 {
				t.Fatal("hủy trước commit để lại ghi dở")
			}
		})
	}
}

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
	"ai-staffing/internal/testutil/authdb"
)

func masStartService(t *testing.T, db accountBeginner) *ma.StartService {
	t.Helper()
	repo, err := postgres.NewManualAssignmentStartRepository(db, 10*time.Second)
	authdb.Require(t, "adapter PM Start", err)
	service, err := ma.NewStartService(repo)
	authdb.Require(t, "service PM Start", err)
	return service
}
func masPMUser(t *testing.T, f *authdb.Fixture, project int) int {
	t.Helper()
	var user int
	authdb.Require(t, "PM hiện hành", f.DB.Conn.QueryRow(t.Context(), `SELECT u.user_id FROM projects p JOIN employees e ON e.employee_id=p.pm_employee_id JOIN users u ON u.user_id=e.user_id WHERE project_id=$1`, project).Scan(&user))
	return user
}
func masStartInput(t *testing.T, f *authdb.Fixture, project int) ma.StartInput {
	t.Helper()
	return ma.StartInput{ActorID: masPMUser(t, f, project), ProjectID: project, ExpectedStatus: "PLANNING"}
}
func TestMASProjectStartAfterActualConfirm(t *testing.T) {
	f, _, _, _, draft := masConfirmFixture(t, 1)
	in := masStartInput(t, f, draft.ProjectID)
	s := masStartService(t, f.DB.Conn)
	_, err := s.Start(t.Context(), in)
	structureError(t, err, ma.ErrNoAssignedTasks)
	assigned, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
	authdb.Require(t, "giao việc qua adapter thật", err)
	got, err := s.Start(t.Context(), in)
	authdb.Require(t, "PM Start sau confirm", err)
	if got.ProjectID != in.ProjectID || got.Status != "IN_PROGRESS" || got.StartedAt.IsZero() {
		t.Fatal("kết quả Start sai")
	}
	var actor int
	var at time.Time
	authdb.Require(t, "lịch sử Start", f.DB.Conn.QueryRow(t.Context(), `SELECT actor_id,occurred_at FROM project_status_history WHERE project_id=$1 AND old_status='PLANNING' AND new_status='IN_PROGRESS'`, in.ProjectID).Scan(&actor, &at))
	if actor != in.ActorID || !at.Equal(got.StartedAt) {
		t.Fatal("history sai actor hoặc thời điểm")
	}
	if catalogCount(t, f, `SELECT count(*) FROM tasks WHERE project_id=$1 AND status='ASSIGNED'`, in.ProjectID) != 1 || catalogCount(t, f, `SELECT count(*) FROM assignments WHERE assignment_id=$1 AND ended_at IS NULL`, assigned.Items[0].AssignmentID) != 1 || catalogCount(t, f, `SELECT count(*) FROM work_logs`) != 0 || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 1 {
		t.Fatal("Start đổi task/lượt giao hoặc phát sinh tác động khác")
	}
	_, err = s.Start(t.Context(), in)
	structureError(t, err, ma.ErrProjectAlreadyStarted)
	if catalogCount(t, f, `SELECT count(*) FROM project_status_history WHERE project_id=$1 AND new_status='IN_PROGRESS'`, in.ProjectID) != 1 {
		t.Fatal("Start lặp nhân history")
	}
}
func TestMASProjectStartRightsAndState(t *testing.T) {
	for _, mode := range []string{"lead", "director", "admin", "limited", "inactive", "locked", "missing actor", "completed", "closed", "cancelled", "fake assigned", "ended assignment", "mismatched assignee", "PM and lead"} {
		t.Run(mode, func(t *testing.T) {
			f, lead, target, _, draft := masConfirmFixture(t, 1)
			in := masStartInput(t, f, draft.ProjectID)
			_, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
			authdb.Require(t, "confirm cho điều kiện Start", err)
			want := error(nil)
			switch mode {
			case "lead":
				in.ActorID = lead.UserID
				want = ma.ErrForbidden
			case "director":
				in.ActorID = f.AddAccount(t, authdb.AccountOptions{Email: "start-director@example.invalid", Roles: []string{"DIRECTOR"}}).UserID
				want = ma.ErrForbidden
			case "admin":
				in.ActorID = f.AddAccount(t, authdb.AccountOptions{Email: "start-admin@example.invalid", Roles: []string{"ADMIN"}}).UserID
				want = ma.ErrNotFound
			case "limited":
				projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, in.ActorID)
				want = ma.ErrPasswordChangeRequired
			case "inactive":
				projectExec(t, f, `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`, in.ActorID)
				want = ma.ErrUnauthenticated
			case "locked":
				projectExec(t, f, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, in.ActorID)
				want = ma.ErrUnauthenticated
			case "missing actor":
				in.ActorID = 2000000000
				want = ma.ErrUnauthenticated
			case "completed", "closed", "cancelled":
				status := "COMPLETED"
				if mode == "closed" {
					status = "CLOSED"
				}
				if mode == "cancelled" {
					status = "CANCELLED"
				}
				projectExec(t, f, `UPDATE projects SET status=$1 WHERE project_id=$2`, status, in.ProjectID)
				want = ma.ErrProjectNotEditable
			case "fake assigned":
				projectExec(t, f, `DELETE FROM assignments`)
				want = ma.ErrNoAssignedTasks
			case "ended assignment":
				projectExec(t, f, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$1,end_reason='Kết thúc tổng hợp'`, in.ActorID)
				want = ma.ErrNoAssignedTasks
			case "mismatched assignee":
				projectExec(t, f, `UPDATE tasks SET current_assignee_id=$1 WHERE task_id=$2`, lead.EmployeeID, draft.Items[0].TaskID)
				want = ma.ErrNoAssignedTasks
			case "PM and lead":
				projectExec(t, f, `UPDATE projects SET technical_lead_employee_id=pm_employee_id WHERE project_id=$1`, in.ProjectID)
			}
			// Target locked không thay điều kiện phiên của PM hoặc làm biến mất lượt giao đã có.
			projectExec(t, f, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, target.UserID)
			got, err := masStartService(t, f.DB.Conn).Start(t.Context(), in)
			if want == nil {
				authdb.Require(t, "PM có quyền Start", err)
				if got.Status != "IN_PROGRESS" {
					t.Fatal("Start không đổi trạng thái")
				}
			} else {
				structureError(t, err, want)
				if got.ProjectID != 0 || catalogCount(t, f, `SELECT count(*) FROM project_status_history WHERE new_status='IN_PROGRESS'`) != 0 {
					t.Fatal("Start lỗi có kết quả hoặc history")
				}
			}
		})
	}
}
func TestMASProjectStartFaultsAndCommitOutcome(t *testing.T) {
	for _, mode := range []string{"projects", "project_status_history", "rollback", "lost", "fatal", "statement unknown", "deferred"} {
		t.Run(mode, func(t *testing.T) {
			f, _, _, _, draft := masConfirmFixture(t, 1)
			in := masStartInput(t, f, draft.ProjectID)
			_, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
			authdb.Require(t, "confirm thật trước fault", err)
			var db accountBeginner = f.DB.Conn
			unknown := false
			switch mode {
			case "projects", "project_status_history":
				projectExec(t, f, `CREATE FUNCTION public.mas_start_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic Start failure' USING ERRCODE='23514'; END $$; CREATE TRIGGER mas_start_fail BEFORE INSERT OR UPDATE ON public.`+mode+` FOR EACH ROW EXECUTE FUNCTION public.mas_start_fail()`)
			case "rollback":
				db = accountCommitRollbackDB{f.DB.Conn}
			case "lost":
				db = catalogHookDB{db: f.DB.Conn, commitLost: true}
				unknown = true
			case "fatal":
				db = accountCommitFatalDB{f.DB.Conn}
				unknown = true
			case "statement unknown":
				db = accountCommitStatementUnknownDB{f.DB.Conn}
				unknown = true
			case "deferred":
				projectExec(t, f, `CREATE FUNCTION public.mas_start_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic deferred Start failure' USING ERRCODE='23514'; END $$; CREATE CONSTRAINT TRIGGER mas_start_fail AFTER INSERT ON public.project_status_history DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.mas_start_fail()`)
			}
			got, err := masStartService(t, db).Start(t.Context(), in)
			if err == nil || got.ProjectID != 0 || errors.Is(err, ma.ErrCommitUnknown) != unknown {
				t.Fatal("Start fault trả thành công hoặc sai commit outcome")
			}
			want := 0
			if unknown {
				want = 1
			}
			if catalogCount(t, f, `SELECT count(*) FROM projects WHERE project_id=$1 AND status='IN_PROGRESS'`, in.ProjectID) != want || catalogCount(t, f, `SELECT count(*) FROM project_status_history WHERE new_status='IN_PROGRESS'`) != want || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 1 {
				t.Fatal("project/history không nguyên tử hoặc tự retry")
			}
		})
	}
}

func TestMASProjectStartConcurrent(t *testing.T) {
	f, _, _, _, draft := masConfirmFixture(t, 1)
	in := masStartInput(t, f, draft.ProjectID)
	_, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
	authdb.Require(t, "confirm thật trước race Start", err)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	first, second := f.DB.Connect(t), f.DB.Connect(t)
	block, release, entered := catalogBarrier(t, ctx)
	firstDone, secondDone := make(chan error, 1), make(chan error, 1)
	go func() {
		_, e := masStartService(t, catalogHookDB{db: first, beforeCommit: block}).Start(ctx, in)
		firstDone <- e
	}()
	waitCatalogSignal(t, ctx, entered)
	go func() { _, e := masStartService(t, second).Start(ctx, in); secondDone <- e }()
	observer, e := f.DB.Conn.Begin(ctx)
	authdb.Require(t, "observer race Start", e)
	defer observer.Rollback(context.Background())
	waitForAuthLock(t, ctx, observer, first.PgConn().PID(), second.PgConn().PID())
	release()
	authdb.Require(t, "Start thắng", catalogResult(t, ctx, firstDone))
	structureError(t, catalogResult(t, ctx, secondDone), ma.ErrProjectAlreadyStarted)
	if catalogCount(t, f, `SELECT count(*) FROM project_status_history WHERE new_status='IN_PROGRESS'`) != 1 {
		t.Fatal("hai Start nhân history")
	}
}

func TestMASProjectStartRacesActualConfirm(t *testing.T) {
	for _, confirmFirst := range []bool{false, true} {
		name := "Start trước"
		if confirmFirst {
			name = "Confirm trước"
		}
		t.Run(name, func(t *testing.T) {
			f, _, _, _, draft := masConfirmFixture(t, 1)
			in := masStartInput(t, f, draft.ProjectID)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			first, second := f.DB.Connect(t), f.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			var startDB, confirmDB accountBeginner = first, second
			if confirmFirst {
				confirmDB = catalogHookDB{db: second, beforeCommit: block}
			} else {
				startDB = catalogHookDB{db: first, afterRow: func(sql string) {
					if strings.Contains(sql, "FROM public.projects") && strings.Contains(sql, "FOR UPDATE") {
						block()
					}
				}}
			}
			startDone, confirmDone := make(chan error, 1), make(chan error, 1)
			start := func() { _, e := masStartService(t, startDB).Start(ctx, in); startDone <- e }
			confirm := func() { _, e := masConfirmService(t, confirmDB).Confirm(ctx, draft); confirmDone <- e }
			holder, waiter := first.PgConn().PID(), second.PgConn().PID()
			if confirmFirst {
				holder, waiter = waiter, holder
				go confirm()
			} else {
				go start()
			}
			waitCatalogSignal(t, ctx, entered)
			observer, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer Confirm/Start", e)
			defer observer.Rollback(context.Background())
			if confirmFirst {
				go start()
			} else {
				go confirm()
			}
			waitForAuthLock(t, ctx, observer, holder, waiter)
			release()
			authdb.Require(t, "Confirm thật cạnh tranh Start", catalogResult(t, ctx, confirmDone))
			err := catalogResult(t, ctx, startDone)
			want := 0
			if confirmFirst {
				authdb.Require(t, "Start thấy Confirm đã commit", err)
				want = 1
			} else {
				structureError(t, err, ma.ErrNoAssignedTasks)
			}
			if catalogCount(t, f, `SELECT count(*) FROM project_status_history WHERE new_status='IN_PROGRESS'`) != want || catalogCount(t, f, `SELECT count(*) FROM tasks WHERE status='ASSIGNED'`) != 1 || catalogCount(t, f, `SELECT count(*) FROM assignments`) != 1 {
				t.Fatal("race Start/Confirm làm mất hoặc nhân tác động")
			}
		})
	}
}

func TestMASProjectStartRechecksRightsAndTimeout(t *testing.T) {
	for _, mode := range []string{"limited", "locked", "employee inactive", "actor linkage", "PM changed", "timeout", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			f, lead, _, _, draft := masConfirmFixture(t, 1)
			in := masStartInput(t, f, draft.ProjectID)
			_, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
			authdb.Require(t, "Confirm trước kiểm quyền Start", err)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			holder, worker := f.DB.Connect(t), f.DB.Connect(t)
			newUser := 0
			if mode == "actor linkage" {
				newUser = f.AddAccount(t, authdb.AccountOptions{WithoutEmployee: true}).UserID
			}
			tx, err := holder.Begin(ctx)
			authdb.Require(t, "transaction đổi quyền kiểm soát", err)
			defer tx.Rollback(context.Background())
			var id int
			authdb.Require(t, "khóa actor trước Start", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, in.ActorID).Scan(&id))
			timeout := 10 * time.Second
			if mode == "timeout" {
				timeout = 250 * time.Millisecond
			}
			repo, err := postgres.NewManualAssignmentStartRepository(worker, timeout)
			authdb.Require(t, "adapter Start recheck", err)
			service, err := ma.NewStartService(repo)
			authdb.Require(t, "service Start recheck", err)
			runctx, stop := context.WithCancel(ctx)
			defer stop()
			done := make(chan error, 1)
			go func() { _, e := service.Start(runctx, in); done <- e }()
			waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
			want := ma.ErrUnauthenticated
			// Writer chỉ kiểm recheck quyền; không thay bằng chứng adapter đổi PM.
			switch mode {
			case "limited":
				_, err = tx.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, in.ActorID)
				want = ma.ErrPasswordChangeRequired
			case "locked":
				_, err = tx.Exec(ctx, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, in.ActorID)
			case "employee inactive":
				_, err = tx.Exec(ctx, `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`, in.ActorID)
			case "actor linkage":
				_, err = tx.Exec(ctx, `UPDATE employees SET user_id=$1 WHERE user_id=$2`, newUser, in.ActorID)
			case "PM changed":
				_, err = tx.Exec(ctx, `UPDATE projects SET pm_employee_id=$1 WHERE project_id=$2`, lead.EmployeeID, in.ProjectID)
				want = ma.ErrNotFound
			case "timeout":
				want = ma.ErrUnavailable
			case "cancel":
				stop()
				want = context.Canceled
			}
			if mode != "timeout" && mode != "cancel" {
				authdb.Require(t, "đổi quyền dưới khóa", err)
				authdb.Require(t, "commit đổi quyền kiểm soát", tx.Commit(ctx))
			}
			structureError(t, catalogResult(t, ctx, done), want)
			if mode == "timeout" || mode == "cancel" {
				authdb.Require(t, "nhả actor sau hủy", tx.Rollback(ctx))
			}
			if catalogCount(t, f, `SELECT count(*) FROM project_status_history WHERE new_status='IN_PROGRESS'`) != 0 || catalogCount(t, f, `SELECT count(*) FROM projects WHERE status='IN_PROGRESS'`) != 0 {
				t.Fatal("quyền lỗi/timeout vẫn Start dự án")
			}
		})
	}
}

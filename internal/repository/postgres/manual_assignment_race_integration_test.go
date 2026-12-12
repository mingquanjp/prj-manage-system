//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	sk "ai-staffing/internal/service/skillchange"
	"ai-staffing/internal/testutil/authdb"
	"github.com/jackc/pgx/v5"
)

func TestMASConfirmRacesActualAdapters(t *testing.T) {
	for _, mode := range []string{"same key", "different key", "cross project", "PST appoint", "PST edit", "MSK approve"} {
		for _, confirmFirst := range []bool{false, true} {
			name := mode + "/other first"
			if confirmFirst {
				name = mode + "/confirm first"
			}
			t.Run(name, func(t *testing.T) {
				f, lead, target, skill, in := masConfirmFixture(t, 1)
				ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
				defer cancel()
				firstConn, secondConn := f.DB.Connect(t), f.DB.Connect(t)
				block, release, entered := catalogBarrier(t, ctx)
				var confirmDB, otherDB accountBeginner = firstConn, secondConn
				if confirmFirst {
					confirmDB = catalogHookDB{db: firstConn, beforeCommit: block}
				} else {
					otherDB = catalogHookDB{db: secondConn, beforeCommit: block}
				}
				confirmDone, otherDone := make(chan error, 1), make(chan error, 1)
				confirm := func() { _, e := masConfirmService(t, confirmDB).Confirm(ctx, in); confirmDone <- e }
				var other func()
				wantConfirm, wantOther := error(nil), error(nil)
				switch mode {
				case "same key":
					other = func() { _, e := masConfirmService(t, otherDB).Confirm(ctx, in); otherDone <- e }
				case "different key":
					otherIn := in
					otherIn.Key = "22222222-2222-4222-8222-222222222222"
					other = func() { _, e := masConfirmService(t, otherDB).Confirm(ctx, otherIn); otherDone <- e }
					if confirmFirst {
						wantOther = ma.ErrTaskAlreadyAssigned
					} else {
						wantConfirm = ma.ErrTaskAlreadyAssigned
					}
				case "cross project":
					pm := f.AddAccount(t, authdb.AccountOptions{Email: "cross-pm@example.invalid"})
					otherLead := f.AddAccount(t, authdb.AccountOptions{Email: "cross-lead@example.invalid"})
					director := f.AddAccount(t, authdb.AccountOptions{Email: "cross-director@example.invalid", Roles: []string{"DIRECTOR"}})
					p := projectCreate(t, projectService(t, f.DB.Conn), director.UserID, pm.EmployeeID, "CROSS")
					_, e := projectService(t, f.DB.Conn).Appoint(ctx, ps.AppointCommand{ActorID: pm.UserID, ProjectID: p.ID, EmployeeID: otherLead.EmployeeID})
					authdb.Require(t, "chỉ định PTCM project thứ hai", e)
					g, e := structureService(t, f.DB.Conn).CreateGroup(ctx, st.GroupCommand{ActorID: otherLead.UserID, ProjectID: p.ID, Changes: st.GroupValues{Name: "Nhóm hai"}})
					authdb.Require(t, "nhóm project thứ hai", e)
					cmd := structureInput(otherLead.UserID, p.ID, g.ID, skill)
					d, e := structureService(t, f.DB.Conn).CreateTask(ctx, cmd)
					authdb.Require(t, "task project thứ hai", e)
					draft := masConfirmDraft(t, f, otherLead.UserID, p.ID, d.ID, target.EmployeeID)
					otherIn := ma.ConfirmInput{ActorID: otherLead.UserID, ProjectID: p.ID, Key: in.Key, Items: []ma.DraftItem{draft}}
					other = func() { _, e := masConfirmService(t, otherDB).Confirm(ctx, otherIn); otherDone <- e }
				case "PST appoint":
					var pmUser int
					authdb.Require(t, "PM user hiện hành", f.DB.Conn.QueryRow(ctx, `SELECT u.user_id FROM projects p JOIN employees e ON e.employee_id=p.pm_employee_id JOIN users u ON u.user_id=e.user_id WHERE project_id=$1`, in.ProjectID).Scan(&pmUser))
					other = func() {
						_, e := projectService(t, otherDB).Appoint(ctx, ps.AppointCommand{ActorID: pmUser, ProjectID: in.ProjectID, EmployeeID: target.EmployeeID, ExpectedEmployeeID: &lead.EmployeeID})
						otherDone <- e
					}
					if confirmFirst {
						wantOther = ps.ErrResponsibilityConflict
					} else {
						wantConfirm = ma.ErrNotFound
					}
				case "PST edit":
					d, e := structureService(t, f.DB.Conn).Task(ctx, st.Query{ActorID: lead.UserID, ID: in.Items[0].TaskID})
					authdb.Require(t, "read spec trước race", e)
					cmd := structureUpdate(lead.UserID, d)
					cmd.Changes.Name = "Đặc tả mới"
					other = func() { _, e := structureService(t, otherDB).UpdateTask(ctx, cmd); otherDone <- e }
					if confirmFirst {
						wantOther = ps.ErrSpecFrozen
					} else {
						wantConfirm = ma.ErrStale
					}
				case "MSK approve":
					director := f.AddAccount(t, authdb.AccountOptions{Email: "approve-director@example.invalid", Roles: []string{"DIRECTOR"}})
					pending, e := skillChangeService(t, f.DB.Conn).Submit(ctx, skillChangeInput(target, skill, 1))
					authdb.Require(t, "submit qua adapter MSK thật", e)
					other = func() {
						_, e := skillChangeService(t, otherDB).Approve(ctx, sk.DecisionInput{ActorID: director.UserID, RequestID: pending.RequestID, ExpectedVersion: 1, Reason: "Công nhận kỹ năng"})
						otherDone <- e
					}
					if !confirmFirst {
						wantConfirm = ma.ErrStale
					}
				}
				holder, waiter := firstConn.PgConn().PID(), secondConn.PgConn().PID()
				if confirmFirst {
					go confirm()
				} else {
					holder, waiter = waiter, holder
					go other()
				}
				waitCatalogSignal(t, ctx, entered)
				observer, e := f.DB.Conn.Begin(ctx)
				authdb.Require(t, "observer race hai adapter", e)
				defer observer.Rollback(context.Background())
				if confirmFirst {
					go other()
				} else {
					go confirm()
				}
				waitForAuthLock(t, ctx, observer, holder, waiter)
				release()
				e1, e2 := catalogResult(t, ctx, confirmDone), catalogResult(t, ctx, otherDone)
				if wantConfirm == nil {
					authdb.Require(t, "confirm race", e1)
				} else {
					structureError(t, e1, wantConfirm)
				}
				if wantOther == nil {
					authdb.Require(t, "adapter đối ứng", e2)
				} else {
					structureError(t, e2, wantOther)
				}
				authdb.Require(t, "đóng observer", observer.Rollback(ctx))
				wantAssignments := 1
				if mode == "cross project" {
					wantAssignments = 2
				}
				if mode == "PST appoint" && !confirmFirst || mode == "PST edit" && !confirmFirst || mode == "MSK approve" && !confirmFirst {
					wantAssignments = 0
				}
				if catalogCount(t, f, `SELECT count(*) FROM assignments`) != wantAssignments || catalogCount(t, f, `SELECT count(*) FROM notifications WHERE notification_type='TASK_ASSIGNED'`) != wantAssignments {
					t.Fatal("race mất/nhân tác động")
				}
			})
		}
	}
}

// Barrier ở ledger giữ actor lock để kiểm cả trường hợp lookup đi trước confirm.
type masLedgerBarrierDB struct {
	db    accountBeginner
	block func()
}

func (d masLedgerBarrierDB) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	tx, e := d.db.BeginTx(ctx, options)
	if e != nil {
		return nil, e
	}
	return masLedgerBarrierTx{Tx: tx, block: d.block}, nil
}

type masLedgerBarrierTx struct {
	pgx.Tx
	block func()
}

func (tx masLedgerBarrierTx) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if strings.Contains(query, "FROM public.idempotency_records") {
		tx.block()
	}
	return tx.Tx.QueryRow(ctx, query, args...)
}
func TestMASResultWaitsConfirmOrRemainsUnknown(t *testing.T) {
	for _, confirmFirst := range []bool{false, true} {
		name := "lookup first"
		if confirmFirst {
			name = "confirm first"
		}
		t.Run(name, func(t *testing.T) {
			f, _, _, _, in := masConfirmFixture(t, 1)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			first, second := f.DB.Connect(t), f.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			var confirmDB, lookupDB accountBeginner = first, second
			if confirmFirst {
				confirmDB = catalogHookDB{db: first, beforeCommit: block}
			} else {
				lookupDB = masLedgerBarrierDB{db: second, block: block}
			}
			confirmDone, lookupDone := make(chan error, 1), make(chan error, 1)
			confirm := func() { _, e := masConfirmService(t, confirmDB).Confirm(ctx, in); confirmDone <- e }
			lookup := func() {
				_, e := masConfirmService(t, lookupDB).Result(ctx, ma.ResultQuery{ActorID: in.ActorID, ProjectID: in.ProjectID, Key: in.Key})
				lookupDone <- e
			}
			holder, waiter := first.PgConn().PID(), second.PgConn().PID()
			if confirmFirst {
				go confirm()
			} else {
				holder, waiter = waiter, holder
				go lookup()
			}
			waitCatalogSignal(t, ctx, entered)
			observer, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer lookup", e)
			defer observer.Rollback(context.Background())
			if confirmFirst {
				go lookup()
			} else {
				go confirm()
			}
			waitForAuthLock(t, ctx, observer, holder, waiter)
			release()
			authdb.Require(t, "confirm sau lookup race", catalogResult(t, ctx, confirmDone))
			e = catalogResult(t, ctx, lookupDone)
			if confirmFirst {
				authdb.Require(t, "lookup thấy commit sau khóa actor", e)
			} else {
				structureError(t, e, ma.ErrResultNotFound)
			}
			authdb.Require(t, "đóng observer lookup", observer.Rollback(ctx))
			if catalogCount(t, f, `SELECT count(*) FROM assignments`) != 1 {
				t.Fatal("lookup ghi/retry mutation")
			}
		})
	}
}
func TestMASConfirmRechecksActorTargetAndTimeout(t *testing.T) {
	for _, mode := range []string{"actor limited", "actor locked", "target limited", "target inactive", "target linkage", "timeout", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			f, lead, target, _, in := masConfirmFixture(t, 1)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			newUser := 0
			if mode == "target linkage" {
				newUser = f.AddAccount(t, authdb.AccountOptions{WithoutEmployee: true}).UserID
			}
			holder, worker := f.DB.Connect(t), f.DB.Connect(t)
			tx, e := holder.Begin(ctx)
			authdb.Require(t, "khóa đối ứng", e)
			defer tx.Rollback(context.Background())
			userID := target.UserID
			if strings.HasPrefix(mode, "actor") || mode == "timeout" || mode == "cancel" {
				userID = lead.UserID
			}
			var id int
			authdb.Require(t, "khóa user trước mutation", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, userID).Scan(&id))
			timeout := 10 * time.Second
			if mode == "timeout" {
				timeout = 250 * time.Millisecond
			}
			repo, e := postgres.NewManualAssignmentRepository(worker, timeout)
			authdb.Require(t, "adapter kiểm recheck", e)
			done := make(chan error, 1)
			runctx, stop := context.WithCancel(ctx)
			defer stop()
			go func() { _, e := ma.NewConfirmService(repo).Confirm(runctx, in); done <- e }()
			waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
			want := ma.ErrTargetIneligible
			switch mode {
			case "actor limited":
				_, e = tx.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, lead.UserID)
				want = ma.ErrPasswordChangeRequired
			case "actor locked":
				_, e = tx.Exec(ctx, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, lead.UserID)
				want = ma.ErrUnauthenticated
			case "target limited":
				_, e = tx.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, target.UserID)
			case "target inactive":
				_, e = tx.Exec(ctx, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, target.EmployeeID)
			case "target linkage":
				_, e = tx.Exec(ctx, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, newUser, target.EmployeeID)
			case "timeout":
				want = ma.ErrUnavailable
			case "cancel":
				stop()
				want = context.Canceled
			}
			if mode != "timeout" && mode != "cancel" {
				authdb.Require(t, "đổi điều kiện dưới khóa", e)
				authdb.Require(t, "commit đổi điều kiện", tx.Commit(ctx))
			}
			structureError(t, catalogResult(t, ctx, done), want)
			if mode == "timeout" || mode == "cancel" {
				authdb.Require(t, "nhả khóa sau hủy", tx.Rollback(ctx))
			}
			masAssertNoWrites(t, f)
		})
	}
}

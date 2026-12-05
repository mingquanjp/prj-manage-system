//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	pst "ai-staffing/internal/service/projectsetup"
	"ai-staffing/internal/testutil/authdb"
)

func TestProjectConcurrentCodeAndAppointStale(t *testing.T) {
	f := authdb.NewFixture(t)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "race-director@example.invalid", Roles: []string{"DIRECTOR"}})
	director2 := f.AddAccount(t, authdb.AccountOptions{Email: "race-director2@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "race-pm@example.invalid"})
	pm2 := f.AddAccount(t, authdb.AccountOptions{Email: "race-pm2@example.invalid"})
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	c1, c2 := f.DB.Connect(t), f.DB.Connect(t)
	block, release, entered := catalogBarrier(t, ctx)
	s1 := projectService(t, catalogHookDB{db: c1, beforeCommit: block})
	s2 := projectService(t, c2)
	first, second := make(chan error, 1), make(chan error, 1)
	// Hai bộ participants khác nhau để lần hai thực sự đợi unique code tại PostgreSQL.
	go func() { _, e := s1.Create(ctx, projectCommand(director.UserID, pm.EmployeeID, "UNIQUE")); first <- e }()
	waitCatalogSignal(t, ctx, entered)
	go func() {
		_, e := s2.Create(ctx, projectCommand(director2.UserID, pm2.EmployeeID, "UNIQUE"))
		second <- e
	}()
	observer, e := f.DB.Conn.Begin(ctx)
	authdb.Require(t, "observer code race", e)
	defer observer.Rollback(context.Background())
	waitForAuthLock(t, ctx, observer, c1.PgConn().PID(), c2.PgConn().PID())
	release()
	authdb.Require(t, "winner create", catalogResult(t, ctx, first))
	projectError(t, catalogResult(t, ctx, second), pst.ErrProjectCodeConflict)
	authdb.Require(t, "kết thúc observer", observer.Rollback(ctx))
	if catalogCount(t, f, `SELECT count(*) FROM projects`) != 1 || catalogCount(t, f, `SELECT count(*) FROM project_status_history`) != 1 {
		t.Fatal("unique race tạo trùng history/project")
	}
	page, e := s2.List(ctx, pst.ListQuery{ActorID: director.UserID})
	authdb.Require(t, "đối soát winner", e)
	id := page.Items[0].ID
	block, release, entered = catalogBarrier(t, ctx)
	s1 = projectService(t, catalogHookDB{db: c1, beforeCommit: block})
	go func() {
		_, e := s1.Appoint(ctx, pst.AppointCommand{ActorID: pm.UserID, ProjectID: id, EmployeeID: pm.EmployeeID})
		first <- e
	}()
	waitCatalogSignal(t, ctx, entered)
	go func() {
		_, e := s2.Appoint(ctx, pst.AppointCommand{ActorID: pm.UserID, ProjectID: id, EmployeeID: pm2.EmployeeID})
		second <- e
	}()
	observer, e = f.DB.Conn.Begin(ctx)
	authdb.Require(t, "observer stale", e)
	defer observer.Rollback(context.Background())
	waitForAuthLock(t, ctx, observer, c1.PgConn().PID(), c2.PgConn().PID())
	release()
	authdb.Require(t, "appoint winner", catalogResult(t, ctx, first))
	projectError(t, catalogResult(t, ctx, second), pst.ErrStale)
	authdb.Require(t, "đóng observer stale", observer.Rollback(ctx))
	if catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE operation='PROJECT_TECHNICAL_LEAD_CHANGED'`) != 1 {
		t.Fatal("appoint hai tab audit trùng")
	}
}
func TestProjectCurrentActorAndCandidateUnderLocks(t *testing.T) {
	for _, tc := range []struct {
		name, sql string
		candidate bool
		want      error
	}{
		{"actor role", `DELETE FROM user_roles WHERE user_id=$1`, false, pst.ErrForbidden},
		{"actor locked", `UPDATE users SET status='LOCKED' WHERE user_id=$1`, false, pst.ErrUnauthenticated},
		{"actor limited", `UPDATE users SET must_change_password=true WHERE user_id=$1`, false, pst.ErrPasswordChangeRequired},
		{"actor employee inactive", `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`, false, pst.ErrUnauthenticated},
		{"candidate locked", `UPDATE users SET status='LOCKED' WHERE user_id=$1`, true, pst.ErrTargetIneligible},
		{"candidate limited", `UPDATE users SET must_change_password=true WHERE user_id=$1`, true, pst.ErrTargetIneligible},
		{"candidate inactive", `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`, true, pst.ErrTargetIneligible},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := authdb.NewFixture(t)
			director := f.AddAccount(t, authdb.AccountOptions{Email: "recheck-director@example.invalid", Roles: []string{"DIRECTOR"}})
			pm := f.AddAccount(t, authdb.AccountOptions{Email: "recheck-pm@example.invalid"})
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			tx, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "writer fixture", e)
			defer tx.Rollback(context.Background())
			target := director.UserID
			if tc.candidate {
				target = pm.UserID
			}
			var id int
			authdb.Require(t, "khóa user", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, target).Scan(&id))
			worker := f.DB.Connect(t)
			s := projectService(t, worker)
			done := make(chan error, 1)
			go func() {
				p, e := s.Create(ctx, projectCommand(director.UserID, pm.EmployeeID, "RECHECK"))
				if p.ID != 0 {
					done <- fmt.Errorf("synthetic unexpected project")
					return
				}
				done <- e
			}()
			waitForAuthLock(t, ctx, tx, f.DB.Conn.PgConn().PID(), worker.PgConn().PID())
			_, e = tx.Exec(ctx, tc.sql, target)
			authdb.Require(t, "thay quyền/flag dưới khóa", e)
			authdb.Require(t, "commit writer", tx.Commit(ctx))
			projectError(t, catalogResult(t, ctx, done), tc.want)
			if catalogCount(t, f, `SELECT count(*) FROM projects`) != 0 || catalogCount(t, f, `SELECT count(*) FROM project_status_history`) != 0 {
				t.Fatal("dùng snapshot quyền cũ để ghi")
			}
		})
	}
}
func TestProjectParticipantLinkageAndPMRecheck(t *testing.T) {
	for _, mode := range []string{"actor linkage", "candidate linkage", "PM pointer"} {
		t.Run(mode, func(t *testing.T) {
			f := authdb.NewFixture(t)
			director := f.AddAccount(t, authdb.AccountOptions{Email: "link-director@example.invalid", Roles: []string{"DIRECTOR"}})
			pm := f.AddAccount(t, authdb.AccountOptions{Email: "link-pm@example.invalid"})
			other := f.AddAccount(t, authdb.AccountOptions{Email: "link-other@example.invalid"})
			spare := f.AddAccount(t, authdb.AccountOptions{Email: "link-spare@example.invalid", WithoutEmployee: true})
			s := projectService(t, f.DB.Conn)
			p := projectCreate(t, s, director.UserID, pm.EmployeeID, "LINK")
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			tx, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "writer linkage", e)
			defer tx.Rollback(context.Background())
			var id int
			lockUser := director.UserID
			if mode == "PM pointer" {
				lockUser = pm.UserID
			}
			authdb.Require(t, "khóa user theo giao thức", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, lockUser).Scan(&id))
			worker := f.DB.Connect(t)
			ws := projectService(t, worker)
			done := make(chan error, 1)
			go func() {
				var e error
				if mode == "PM pointer" {
					_, e = ws.Appoint(ctx, pst.AppointCommand{ActorID: pm.UserID, ProjectID: p.ID, EmployeeID: other.EmployeeID})
				} else {
					_, e = ws.Create(ctx, projectCommand(director.UserID, pm.EmployeeID, "MUST-NOT-EXIST"))
				}
				done <- e
			}()
			waitForAuthLock(t, ctx, tx, f.DB.Conn.PgConn().PID(), worker.PgConn().PID())
			want := pst.ErrTargetIneligible
			switch mode {
			case "actor linkage":
				_, e = tx.Exec(ctx, `UPDATE employees SET user_id=$2 WHERE employee_id=$1`, director.EmployeeID, spare.UserID)
				want = pst.ErrUnauthenticated
			case "candidate linkage":
				_, e = tx.Exec(ctx, `UPDATE employees SET user_id=$2 WHERE employee_id=$1`, pm.EmployeeID, spare.UserID)
			case "PM pointer":
				_, e = tx.Exec(ctx, `UPDATE projects SET pm_employee_id=$2 WHERE project_id=$1`, p.ID, other.EmployeeID)
				want = pst.ErrNotFound
			}
			authdb.Require(t, "thay linkage/responsibility fixture", e)
			authdb.Require(t, "nhả khóa", tx.Commit(ctx))
			projectError(t, catalogResult(t, ctx, done), want)
			if catalogCount(t, f, `SELECT count(*) FROM projects`) != 1 || catalogCount(t, f, `SELECT count(*) FROM audit_events`) != 0 {
				t.Fatal("linkage/PM cũ vẫn cho ghi")
			}
		})
	}
}
func TestProjectLockTimeoutAndCallerCancellation(t *testing.T) {
	f := authdb.NewFixture(t)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "timeout-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "timeout-pm@example.invalid"})
	tx, e := f.DB.Conn.Begin(t.Context())
	authdb.Require(t, "giữ khóa actor", e)
	defer tx.Rollback(context.Background())
	var id int
	authdb.Require(t, "khóa actor", tx.QueryRow(t.Context(), `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, director.UserID).Scan(&id))
	worker := f.DB.Connect(t)
	r, e := postgres.NewProjectRepository(worker, 60*time.Millisecond)
	authdb.Require(t, "repo timeout", e)
	p, e := r.Create(t.Context(), projectCommand(director.UserID, pm.EmployeeID, "TIMEOUT"))
	projectError(t, e, pst.ErrUnavailable)
	if p.ID != 0 || errors.Is(e, pst.ErrCommitUnknown) {
		t.Fatal("timeout trước commit thành success/unknown")
	}
	authdb.Require(t, "nhả khóa", tx.Rollback(t.Context()))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p, e = projectService(t, f.DB.Connect(t)).Create(ctx, projectCommand(director.UserID, pm.EmployeeID, "CANCEL"))
	projectError(t, e, context.Canceled)
	if p.ID != 0 || errors.Is(e, pst.ErrPersistence) || errors.Is(e, pst.ErrCommitUnknown) {
		t.Fatal("caller cancel bị đổi thành lỗi DB/unknown")
	}
	if catalogCount(t, f, `SELECT count(*) FROM projects`) != 0 {
		t.Fatal("timeout/cancel lưu project")
	}
}

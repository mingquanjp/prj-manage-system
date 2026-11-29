//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	sc "ai-staffing/internal/service/skillcatalog"
	sk "ai-staffing/internal/service/skillchange"
	"ai-staffing/internal/testutil/authdb"
)

type skillChangeResult struct {
	detail sk.Detail
	err    error
}

func receiveSkillChange(t *testing.T, ctx context.Context, ch <-chan skillChangeResult) skillChangeResult {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-ctx.Done():
		t.Fatal("race kỹ năng không kết thúc")
		return skillChangeResult{}
	}
}
func TestSkillChangeConcurrentKeyAndPending(t *testing.T) {
	for _, mode := range []string{"same key", "different key", "rollback first"} {
		t.Run(mode, func(t *testing.T) {
			f, a, _, skill := skillChangeFixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			c1, c2 := f.DB.Connect(t), f.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			var firstDB accountBeginner = catalogHookDB{db: c1, beforeCommit: block}
			if mode == "rollback first" {
				firstDB = catalogHookDB{db: accountCommitRollbackDB{c1}, beforeCommit: block}
			}
			s1, s2 := skillChangeService(t, firstDB), skillChangeService(t, c2)
			in1 := skillChangeInput(a, skill.ID, 1)
			in2 := in1
			if mode == "different key" {
				in2 = skillChangeInput(a, skill.ID, 2)
			}
			first, second := make(chan skillChangeResult, 1), make(chan skillChangeResult, 1)
			go func() { d, e := s1.Submit(ctx, in1); first <- skillChangeResult{d, e} }()
			waitCatalogSignal(t, ctx, entered)
			observer, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer race key", e)
			defer observer.Rollback(context.Background())
			go func() { d, e := s2.Submit(ctx, in2); second <- skillChangeResult{d, e} }()
			waitForAuthLock(t, ctx, observer, c1.PgConn().PID(), c2.PgConn().PID())
			release()
			r1, r2 := receiveSkillChange(t, ctx, first), receiveSkillChange(t, ctx, second)
			if mode == "rollback first" {
				skillChangeError(t, r1.err, sk.ErrPersistence)
				authdb.Require(t, "follower sau rollback", r2.err)
			} else {
				authdb.Require(t, "writer đầu", r1.err)
				if mode == "different key" {
					skillChangeError(t, r2.err, sk.ErrPendingExists)
				} else {
					authdb.Require(t, "follower replay", r2.err)
					if r1.detail.RequestID != r2.detail.RequestID {
						t.Fatal("cùng key tạo hai request")
					}
				}
			}
			authdb.Require(t, "đóng observer", observer.Rollback(ctx))
			for _, table := range []string{"employee_skill_change_requests", "idempotency_records", "notifications"} {
				if catalogCount(t, f, "SELECT count(*) FROM "+table) != 1 {
					t.Fatal("race tạo nhiều hoặc thiếu tác động")
				}
			}
			if catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 {
				t.Fatal("pending sửa official")
			}
		})
	}
}
func TestSkillChangeRaceActualCatalogDelete(t *testing.T) {
	for _, submitFirst := range []bool{true, false} {
		name := "delete before submit"
		if submitFirst {
			name = "submit before delete"
		}
		t.Run(name, func(t *testing.T) {
			f, a, director, skill := skillChangeFixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			c1, c2 := f.DB.Connect(t), f.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			submitDB, deleteDB := accountBeginner(c1), accountBeginner(c2)
			if submitFirst {
				submitDB = catalogHookDB{db: c1, beforeCommit: block}
			} else {
				deleteDB = catalogHookDB{db: c2, beforeCommit: block}
			}
			submit := skillChangeService(t, submitDB)
			catalog := skillCatalogService(t, deleteDB)
			submitResult := make(chan skillChangeResult, 1)
			deleteResult := make(chan error, 1)
			send := func() {
				d, e := submit.Submit(ctx, skillChangeInput(a, skill.ID, 1))
				submitResult <- skillChangeResult{d, e}
			}
			remove := func() {
				deleteResult <- catalog.Delete(ctx, sc.Command{ActorID: director.UserID, Kind: sc.Skills, ID: skill.ID, ExpectedBefore: sc.Before{Name: skill.Name, CategoryID: skill.Category.ID}})
			}
			holderPID, waiterPID := c1.PgConn().PID(), c2.PgConn().PID()
			if submitFirst {
				go send()
			} else {
				holderPID, waiterPID = c2.PgConn().PID(), c1.PgConn().PID()
				go remove()
			}
			waitCatalogSignal(t, ctx, entered)
			observer, e := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer delete/submit", e)
			defer observer.Rollback(context.Background())
			if submitFirst {
				go remove()
			} else {
				go send()
			}
			waitForAuthLock(t, ctx, observer, holderPID, waiterPID)
			release()
			sent := receiveSkillChange(t, ctx, submitResult)
			var removed error
			select {
			case removed = <-deleteResult:
			case <-ctx.Done():
				t.Fatal("delete không kết thúc")
			}
			authdb.Require(t, "đóng observer delete/submit", observer.Rollback(ctx))
			if submitFirst {
				authdb.Require(t, "submit thắng", sent.err)
				skillCatalogRequireError(t, removed, sc.ErrCatalogInUse)
				if catalogCount(t, f, `SELECT count(*) FROM skills WHERE skill_id=$1`, skill.ID) != 1 || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`) != 1 {
					t.Fatal("mất catalog đang được request tham chiếu")
				}
			} else {
				authdb.Require(t, "delete thắng", removed)
				skillChangeError(t, sent.err, sk.ErrNotFound)
				skillChangeNoWrites(t, f)
				if catalogCount(t, f, `SELECT count(*) FROM skills WHERE skill_id=$1`, skill.ID) != 0 {
					t.Fatal("delete không giữ kết quả")
				}
			}
		})
	}
}
func TestSkillChangeActorAndRecipientRecheck(t *testing.T) {
	for _, subject := range []string{"actor", "recipient"} {
		for _, change := range []string{"locked", "limited", "inactive", "role"} {
			if subject == "actor" && change == "role" {
				continue
			}
			t.Run(subject+" "+change, func(t *testing.T) {
				f, a, director, skill := skillChangeFixture(t)
				id := a.UserID
				if subject == "recipient" {
					id = director.UserID
				}
				ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
				defer cancel()
				holder := f.DB.Connect(t)
				tx, e := holder.Begin(ctx)
				authdb.Require(t, "tx recheck", e)
				defer tx.Rollback(context.Background())
				var locked int
				authdb.Require(t, "khóa user", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, id).Scan(&locked))
				worker := f.DB.Connect(t)
				done := make(chan skillChangeResult, 1)
				go func() {
					d, e := skillChangeService(t, worker).Submit(ctx, skillChangeInput(a, skill.ID, 1))
					done <- skillChangeResult{d, e}
				}()
				waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
				authdb.Require(t, "khóa employee sau user", tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE user_id=$1 FOR UPDATE`, id).Scan(&locked))
				sql := `UPDATE users SET status='LOCKED' WHERE user_id=$1`
				want := sk.ErrUnauthenticated
				switch change {
				case "limited":
					sql = `UPDATE users SET must_change_password=true WHERE user_id=$1`
					want = sk.ErrPasswordChangeRequired
				case "inactive":
					sql = `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`
				case "role":
					sql = `DELETE FROM user_roles WHERE user_id=$1 AND role_code='DIRECTOR'`
				}
				_, e = tx.Exec(ctx, sql, id)
				authdb.Require(t, "đổi điều kiện dưới khóa", e)
				authdb.Require(t, "commit recheck writer", tx.Commit(ctx))
				r := receiveSkillChange(t, ctx, done)
				if subject == "actor" {
					skillChangeError(t, r.err, want)
					skillChangeNoWrites(t, f)
				} else {
					authdb.Require(t, "không có Director vẫn ghi hàng chờ", r.err)
					if catalogCount(t, f, `SELECT count(*) FROM notifications`) != 0 || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`) != 1 {
						t.Fatal("recipient không được recheck")
					}
				}
			})
		}
	}
}
func TestSkillChangeDirectorActorAndRecipientSnapshot(t *testing.T) {
	f, a, director, skill := skillChangeFixture(t)
	pcExec(t, f, `INSERT INTO user_roles(user_id,role_code) VALUES($1,'DIRECTOR'),($1,'HR')`, a.UserID)
	s := skillChangeService(t, f.DB.Conn)
	d, e := s.Submit(t.Context(), skillChangeInput(a, skill.ID, 1))
	authdb.Require(t, "actor cũng Director", e)
	if catalogCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1`, a.UserID) != 0 || catalogCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1`, director.UserID) != 1 {
		t.Fatal("actor tự nhận hoặc nhiều role nhân notification")
	}
	_, e = s.Read(t.Context(), sk.DetailQuery{ActorID: a.UserID, RequestID: d.RequestID, Scope: "review"})
	authdb.Require(t, "Director đọc request của chính mình", e)
	// Không có Director tại snapshot: grant trong lúc actor đang chờ không mở rộng tập khóa.
	f2, b, old, skill2 := skillChangeFixture(t)
	pcExec(t, f2, `DELETE FROM user_roles WHERE user_id=$1 AND role_code='DIRECTOR'`, old.UserID)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	holder := f2.DB.Connect(t)
	tx, e := holder.Begin(ctx)
	authdb.Require(t, "khóa actor cho snapshot", e)
	defer tx.Rollback(context.Background())
	var id int
	authdb.Require(t, "user actor", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, b.UserID).Scan(&id))
	worker := f2.DB.Connect(t)
	done := make(chan skillChangeResult, 1)
	go func() {
		d, e := skillChangeService(t, worker).Submit(ctx, skillChangeInput(b, skill2.ID, 1))
		done <- skillChangeResult{d, e}
	}()
	waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
	newDirector := f2.AddAccount(t, authdb.AccountOptions{Email: "new-director@example.invalid", Roles: []string{"DIRECTOR"}})
	authdb.Require(t, "nhả actor", tx.Commit(ctx))
	authdb.Require(t, "submit snapshot cũ", receiveSkillChange(t, ctx, done).err)
	if catalogCount(t, f2, `SELECT count(*) FROM notifications`) != 0 {
		t.Fatal("đã mở rộng recipient sau snapshot")
	}
	p, e := skillChangeService(t, f2.DB.Conn).List(ctx, sk.ListQuery{ActorID: newDirector.UserID, Scope: "review"})
	authdb.Require(t, "Director mới đọc queue", e)
	if p.Total != 1 {
		t.Fatal("queue thiếu khi không có notification")
	}
}
func TestSkillChangeActorLinkageRecheck(t *testing.T) {
	f, a, _, skill := skillChangeFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	holder := f.DB.Connect(t)
	tx, e := holder.Begin(ctx)
	authdb.Require(t, "tx linkage", e)
	defer tx.Rollback(context.Background())
	var id int
	authdb.Require(t, "khóa actor", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, a.UserID).Scan(&id))
	worker := f.DB.Connect(t)
	done := make(chan skillChangeResult, 1)
	go func() {
		d, e := skillChangeService(t, worker).Submit(ctx, skillChangeInput(a, skill.ID, 1))
		done <- skillChangeResult{d, e}
	}()
	waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
	// Dùng user dự phòng không có employee; chỉ kiểm linkage bị đổi sau snapshot.
	other := f.AddAccount(t, authdb.AccountOptions{Email: "new-owner@example.invalid", WithoutEmployee: true})
	authdb.Require(t, "khóa user mới trước employee", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, other.UserID).Scan(&id))
	authdb.Require(t, "khóa employee", tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE employee_id=$1 FOR UPDATE`, a.EmployeeID).Scan(&id))
	_, e = tx.Exec(ctx, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, other.UserID, a.EmployeeID)
	authdb.Require(t, "đổi linkage", e)
	authdb.Require(t, "commit linkage", tx.Commit(ctx))
	r := receiveSkillChange(t, ctx, done)
	if !errors.Is(r.err, sk.ErrUnauthenticated) {
		t.Fatal("actor linkage đổi vẫn gửi")
	}
	skillChangeNoWrites(t, f)
}

func TestSkillChangeRealPGLockTimeout(t *testing.T) {
	f, a, _, skill := skillChangeFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	holder := f.DB.Connect(t)
	tx, e := holder.Begin(ctx)
	authdb.Require(t, "tx giữ actor", e)
	defer tx.Rollback(context.Background())
	var id int
	authdb.Require(t, "khóa actor trước submit", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, a.UserID).Scan(&id))
	worker := f.DB.Connect(t)
	repo, e := postgres.NewSkillChangeRepository(worker, 500*time.Millisecond)
	authdb.Require(t, "adapter với hạn chờ kiểm soát", e)
	done := make(chan skillChangeResult, 1)
	go func() {
		d, e := sk.NewService(repo).Submit(ctx, skillChangeInput(a, skill.ID, 1))
		done <- skillChangeResult{d, e}
	}()
	waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
	result := receiveSkillChange(t, ctx, done)
	skillChangeError(t, result.err, sk.ErrUnavailable)
	if errors.Is(result.err, sk.ErrUnauthenticated) || errors.Is(result.err, sk.ErrCommitUnknown) || result.detail.RequestID != 0 {
		t.Fatal("timeout trước ghi bị giả thành mất phiên/kết quả commit")
	}
	authdb.Require(t, "nhả khóa sau timeout", tx.Rollback(ctx))
	skillChangeNoWrites(t, f)
}

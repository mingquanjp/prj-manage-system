//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	sk "ai-staffing/internal/service/skillchange"
	"ai-staffing/internal/testutil/authdb"
)

func TestSkillChangeDecisionConcurrentSingleWinner(t *testing.T) {
	for _, mode := range []string{"approve-approve", "approve-reject", "reject-approve"} {
		t.Run(mode, func(t *testing.T) {
			f, employee, director, skill := skillChangeFixture(t)
			other := f.AddAccount(t, authdb.AccountOptions{Email: "second-director@example.invalid", Roles: []string{"DIRECTOR"}})
			pending := skillDecisionPending(t, f, employee, skill.ID)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			c1, c2 := f.DB.Connect(t), f.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			s1, s2 := skillChangeService(t, catalogHookDB{db: c1, beforeCommit: block}), skillChangeService(t, c2)
			first, second := make(chan skillChangeResult, 1), make(chan skillChangeResult, 1)
			go func() {
				in := skillDecisionInput(director.UserID, pending.RequestID)
				var d sk.Detail
				var err error
				if mode == "reject-approve" {
					d, err = s1.Reject(ctx, in)
				} else {
					d, err = s1.Approve(ctx, in)
				}
				first <- skillChangeResult{d, err}
			}()
			waitCatalogSignal(t, ctx, entered)
			observer, err := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer quyết định", err)
			defer observer.Rollback(context.Background())
			go func() {
				in := skillDecisionInput(other.UserID, pending.RequestID)
				var d sk.Detail
				var err error
				if mode == "approve-reject" {
					d, err = s2.Reject(ctx, in)
				} else {
					d, err = s2.Approve(ctx, in)
				}
				second <- skillChangeResult{d, err}
			}()
			waitForAuthLock(t, ctx, observer, c1.PgConn().PID(), c2.PgConn().PID())
			release()
			one, two := receiveSkillChange(t, ctx, first), receiveSkillChange(t, ctx, second)
			authdb.Require(t, "quyết định thắng", one.err)
			skillChangeError(t, two.err, sk.ErrAlreadyResolved)
			authdb.Require(t, "đóng observer", observer.Rollback(ctx))
			wantStatus, wantOfficial := "APPROVED", 1
			if mode == "reject-approve" {
				wantStatus, wantOfficial = "REJECTED", 0
			}
			if one.detail.Status != wantStatus || two.detail.RequestID != 0 || skillDecisionCount(t, f) != 1 || catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != wantOfficial || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests WHERE request_id=$1 AND resolved_by=$2`, pending.RequestID, director.UserID) != 1 {
				t.Fatal("race quyết định có nhiều người thắng hoặc official sai")
			}
		})
	}
}

func TestSkillChangeDecisionActorRecheckAfterLock(t *testing.T) {
	for _, change := range []struct {
		name, sql string
		want      error
	}{
		{"role", `DELETE FROM user_roles WHERE user_id=$1 AND role_code='DIRECTOR'`, sk.ErrForbidden},
		{"locked", `UPDATE users SET status='LOCKED' WHERE user_id=$1`, sk.ErrUnauthenticated},
		{"inactive", `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`, sk.ErrUnauthenticated},
		{"limited", `UPDATE users SET must_change_password=true WHERE user_id=$1`, sk.ErrPasswordChangeRequired},
	} {
		for _, reject := range []bool{false, true} {
			name := change.name + "/approve"
			if reject {
				name = change.name + "/reject"
			}
			t.Run(name, func(t *testing.T) {
				f, employee, director, skill := skillChangeFixture(t)
				pending := skillDecisionPending(t, f, employee, skill.ID)
				ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
				defer cancel()
				holder := f.DB.Connect(t)
				tx, err := holder.Begin(ctx)
				authdb.Require(t, "tx thay điều kiện actor", err)
				defer tx.Rollback(context.Background())
				var id int
				authdb.Require(t, "khóa user actor", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, director.UserID).Scan(&id))
				worker := f.DB.Connect(t)
				s := skillChangeService(t, worker)
				done := make(chan skillChangeResult, 1)
				go func() {
					in := skillDecisionInput(director.UserID, pending.RequestID)
					var d sk.Detail
					var err error
					if reject {
						d, err = s.Reject(ctx, in)
					} else {
						d, err = s.Approve(ctx, in)
					}
					done <- skillChangeResult{d, err}
				}()
				waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
				authdb.Require(t, "khóa employee actor sau user", tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE user_id=$1 FOR UPDATE`, director.UserID).Scan(&id))
				_, err = tx.Exec(ctx, change.sql, director.UserID)
				authdb.Require(t, "đổi role/cờ/trạng thái", err)
				authdb.Require(t, "commit điều kiện actor", tx.Commit(ctx))
				result := receiveSkillChange(t, ctx, done)
				skillChangeError(t, result.err, change.want)
				if result.detail.RequestID != 0 || skillDecisionCount(t, f) != 0 || catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests WHERE request_id=$1 AND status='PENDING'`, pending.RequestID) != 1 {
					t.Fatal("actor đổi trong lúc chờ khóa vẫn quyết định")
				}
			})
		}
	}
}

func TestSkillChangeDecisionTargetRecheckAfterLock(t *testing.T) {
	for _, change := range []struct {
		name, sql string
	}{
		{"inactive", `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`},
		{"locked", `UPDATE users SET status='LOCKED' WHERE user_id=$1`},
		{"limited", `UPDATE users SET must_change_password=true WHERE user_id=$1`},
	} {
		for _, reject := range []bool{false, true} {
			name := change.name + "/approve"
			if reject {
				name = change.name + "/reject"
			}
			t.Run(name, func(t *testing.T) {
				f, employee, director, skill := skillChangeFixture(t)
				pending := skillDecisionPending(t, f, employee, skill.ID)
				ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
				defer cancel()
				holder := f.DB.Connect(t)
				tx, err := holder.Begin(ctx)
				authdb.Require(t, "tx đổi điều kiện target", err)
				defer tx.Rollback(context.Background())
				var id int
				authdb.Require(t, "khóa user target", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, employee.UserID).Scan(&id))
				worker := f.DB.Connect(t)
				done := make(chan skillChangeResult, 1)
				go func() {
					s := skillChangeService(t, worker)
					in := skillDecisionInput(director.UserID, pending.RequestID)
					var d sk.Detail
					var err error
					if reject {
						d, err = s.Reject(ctx, in)
					} else {
						d, err = s.Approve(ctx, in)
					}
					done <- skillChangeResult{d, err}
				}()
				waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
				authdb.Require(t, "khóa employee target sau user", tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE user_id=$1 FOR UPDATE`, employee.UserID).Scan(&id))
				_, err = tx.Exec(ctx, change.sql, employee.UserID)
				authdb.Require(t, "đổi điều kiện target sau snapshot", err)
				authdb.Require(t, "commit điều kiện target", tx.Commit(ctx))
				result := receiveSkillChange(t, ctx, done)
				wantStatus, wantCount, wantOfficial := "APPROVED", 1, 1
				if reject {
					wantStatus, wantOfficial = "REJECTED", 0
				}
				if change.name == "inactive" && !reject {
					skillChangeError(t, result.err, sk.ErrTargetInactive)
					wantStatus, wantCount, wantOfficial = "PENDING", 0, 0
					if result.detail.RequestID != 0 {
						t.Fatal("target inactive trả kết quả thành công")
					}
				} else {
					authdb.Require(t, "quyết định sau thay đổi target", result.err)
				}
				if skillDecisionCount(t, f) != wantCount || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests WHERE request_id=$1 AND status=$2`, pending.RequestID, wantStatus) != 1 || catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != wantOfficial || catalogCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND resource_id=$2 AND notification_type IN ('SKILL_CHANGE_APPROVED','SKILL_CHANGE_REJECTED')`, employee.UserID, pending.RequestID) != wantCount {
					t.Fatal("thay đổi target trong lúc chờ làm sai official/terminal/owner notification")
				}
				if change.name == "inactive" && catalogCount(t, f, `SELECT count(*) FROM employees WHERE employee_id=$1 AND employment_status='INACTIVE'`, employee.EmployeeID) != 1 {
					t.Fatal("quyết định tự kích hoạt target")
				}
				if change.name == "locked" && catalogCount(t, f, `SELECT count(*) FROM users WHERE user_id=$1 AND status='LOCKED'`, employee.UserID) != 1 {
					t.Fatal("quyết định tự mở khóa target")
				}
				if change.name == "limited" && catalogCount(t, f, `SELECT count(*) FROM users WHERE user_id=$1 AND must_change_password`, employee.UserID) != 1 {
					t.Fatal("quyết định tự bỏ cờ đổi mật khẩu target")
				}
			})
		}
	}
}

func TestSkillChangeDecisionLinkageRecheckAfterLock(t *testing.T) {
	for _, subject := range []string{"actor", "target"} {
		t.Run(subject, func(t *testing.T) {
			f, employee, director, skill := skillChangeFixture(t)
			pending := skillDecisionPending(t, f, employee, skill.ID)
			changed := director
			want := sk.ErrUnauthenticated
			if subject == "target" {
				changed, want = employee, sk.ErrPersistence
			}
			other := f.AddAccount(t, authdb.AccountOptions{Email: "new-link@example.invalid", WithoutEmployee: true})
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			holder := f.DB.Connect(t)
			tx, err := holder.Begin(ctx)
			authdb.Require(t, "tx linkage quyết định", err)
			defer tx.Rollback(context.Background())
			var id int
			authdb.Require(t, "khóa user linkage", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, changed.UserID).Scan(&id))
			worker := f.DB.Connect(t)
			done := make(chan skillChangeResult, 1)
			go func() {
				d, err := skillChangeService(t, worker).Approve(ctx, skillDecisionInput(director.UserID, pending.RequestID))
				done <- skillChangeResult{d, err}
			}()
			waitForAuthLock(t, ctx, tx, holder.PgConn().PID(), worker.PgConn().PID())
			authdb.Require(t, "khóa user mới trước employee", tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, other.UserID).Scan(&id))
			authdb.Require(t, "khóa employee linkage", tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE employee_id=$1 FOR UPDATE`, changed.EmployeeID).Scan(&id))
			_, err = tx.Exec(ctx, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, other.UserID, changed.EmployeeID)
			authdb.Require(t, "đổi linkage sau snapshot", err)
			authdb.Require(t, "commit linkage", tx.Commit(ctx))
			result := receiveSkillChange(t, ctx, done)
			skillChangeError(t, result.err, want)
			if result.detail.RequestID != 0 || skillDecisionCount(t, f) != 0 || catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 {
				t.Fatal("linkage đổi vẫn ghi official hoặc đổi owner thông báo")
			}
		})
	}
}

func TestSkillChangeDecisionAndSubmitShareLockOrder(t *testing.T) {
	for _, mode := range []string{"approve before submit", "reject before submit", "replay before approve"} {
		t.Run(mode, func(t *testing.T) {
			f, employee, director, skill := skillChangeFixture(t)
			pending := skillDecisionPending(t, f, employee, skill.ID)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			c1, c2 := f.DB.Connect(t), f.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			s1, s2 := skillChangeService(t, catalogHookDB{db: c1, beforeCommit: block}), skillChangeService(t, c2)
			first, second := make(chan skillChangeResult, 1), make(chan skillChangeResult, 1)
			go func() {
				var d sk.Detail
				var err error
				if mode == "replay before approve" {
					d, err = s1.Submit(ctx, skillChangeInput(employee, skill.ID, 1))
				} else if mode == "reject before submit" {
					d, err = s1.Reject(ctx, skillDecisionInput(director.UserID, pending.RequestID))
				} else {
					d, err = s1.Approve(ctx, skillDecisionInput(director.UserID, pending.RequestID))
				}
				first <- skillChangeResult{d, err}
			}()
			waitCatalogSignal(t, ctx, entered)
			observer, err := f.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer submit/decision", err)
			defer observer.Rollback(context.Background())
			go func() {
				var d sk.Detail
				var err error
				if mode == "replay before approve" {
					d, err = s2.Approve(ctx, skillDecisionInput(director.UserID, pending.RequestID))
				} else {
					d, err = s2.Submit(ctx, skillChangeInput(employee, skill.ID, 2))
				}
				second <- skillChangeResult{d, err}
			}()
			waitForAuthLock(t, ctx, observer, c1.PgConn().PID(), c2.PgConn().PID())
			release()
			one, two := receiveSkillChange(t, ctx, first), receiveSkillChange(t, ctx, second)
			authdb.Require(t, "adapter giữ khóa", one.err)
			authdb.Require(t, "đóng observer submit/decision", observer.Rollback(ctx))
			wantRequests, wantOfficial := 1, 1
			if mode == "approve before submit" {
				skillChangeError(t, two.err, sk.ErrStale)
			} else {
				authdb.Require(t, "adapter tiếp sau", two.err)
				if mode == "reject before submit" {
					wantRequests, wantOfficial = 2, 0
					if two.detail.Status != "PENDING" || two.detail.Current != nil {
						t.Fatal("submit sau reject không tạo ADD pending")
					}
				}
			}
			if skillDecisionCount(t, f) != 1 || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`) != wantRequests || catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != wantOfficial {
				t.Fatal("submit/decision không giữ thứ tự khóa hoặc official")
			}
		})
	}
}

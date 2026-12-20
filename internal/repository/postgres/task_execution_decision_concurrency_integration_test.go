//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ps "ai-staffing/internal/service/projectsetup"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func texReviewPending(t *testing.T) (executionFixture, te.SubmitOutcome) {
	t.Helper()
	f := executionAssignedFixture(t, 0)
	started := texFlowStart(t, f)
	out, err := texFlowSubmissions(t, f.Fixture.DB.Conn).Submit(t.Context(), texFlowSubmitInput(f, started))
	authdb.Require(t, "nộp qua adapter thật trước quyết định", err)
	return f, out
}
func texReviewService(t *testing.T, db accountBeginner, timeout time.Duration) *te.DecisionService {
	t.Helper()
	repo, err := postgres.NewTaskDecisionRepository(db, timeout)
	authdb.Require(t, "adapter nghiệm thu", err)
	service, err := te.NewDecisionService(repo)
	authdb.Require(t, "service nghiệm thu", err)
	return service
}

func TestTaskDecisionConcurrentCommands(t *testing.T) {
	for _, mode := range []string{"accept accept", "accept return", "return accept"} {
		t.Run(mode, func(t *testing.T) {
			f, pending := texReviewPending(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			first, second := f.Fixture.DB.Connect(t), f.Fixture.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			s1 := texReviewService(t, catalogHookDB{db: first, beforeCommit: block}, 10*time.Second)
			s2 := texReviewService(t, second, 10*time.Second)
			call := func(s *te.DecisionService, accept bool) error {
				if accept {
					_, err := s.Accept(ctx, te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID})
					return err
				}
				_, err := s.RequestChanges(ctx, te.RequestChangesInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID, Reason: "Bổ sung đầu ra theo tiêu chí"})
				return err
			}
			done1, done2 := make(chan error, 1), make(chan error, 1)
			firstAccept := mode != "return accept"
			secondAccept := mode != "accept return"
			go func() { done1 <- call(s1, firstAccept) }()
			waitCatalogSignal(t, ctx, entered)
			go func() { done2 <- call(s2, secondAccept) }()
			observer, err := f.Fixture.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer hai quyết định", err)
			defer observer.Rollback(context.Background())
			// Barrier giữ transaction thật; xác nhận lệnh sau đợi khóa trước khi nhả.
			waitForAuthLock(t, ctx, observer, first.PgConn().PID(), second.PgConn().PID())
			release()
			authdb.Require(t, "quyết định lấy khóa trước", catalogResult(t, ctx, done1))
			structureError(t, catalogResult(t, ctx, done2), te.ErrAlreadyReviewed)
			want := "REJECTED"
			if firstAccept {
				want = "ACCEPTED"
			}
			texReviewAssertWrites(t, f, pending.Receipt.SubmissionID, want)
		})
	}
}

func TestTaskDecisionRechecksParticipants(t *testing.T) {
	for _, mode := range []string{"actor limited", "actor locked", "actor inactive", "caller canceled", "timeout", "PTCM changed", "recipient linkage"} {
		t.Run(mode, func(t *testing.T) {
			f, pending := texReviewPending(t)
			var next authdb.Account
			if mode == "PTCM changed" || mode == "recipient linkage" {
				next = f.Fixture.AddAccount(t, authdb.AccountOptions{Email: "next-review-participant@example.invalid", WithoutEmployee: mode == "recipient linkage"})
			}
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			holder, err := f.Fixture.DB.Conn.Begin(ctx)
			authdb.Require(t, "transaction chặn reviewer", err)
			defer holder.Rollback(context.Background())
			var id int
			authdb.Require(t, "giữ khóa actor", holder.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, f.Lead.UserID).Scan(&id))
			worker := f.Fixture.DB.Connect(t)
			timeout := 10 * time.Second
			if mode == "timeout" {
				timeout = 80 * time.Millisecond
			}
			s := texReviewService(t, worker, timeout)
			in := te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID}
			if mode == "timeout" {
				out, e := s.Accept(ctx, in)
				if !errors.Is(e, te.ErrUnavailable) || errors.Is(e, te.ErrCommitUnknown) || out.SubmissionID != 0 {
					t.Fatal("timeout bị phân loại sai", e)
				}
				authdb.Require(t, "nhả khóa timeout", holder.Rollback(ctx))
				texReviewAssertWrites(t, f, pending.Receipt.SubmissionID, "")
				return
			}
			callCtx, stop := context.WithCancel(ctx)
			defer stop()
			done := make(chan error, 1)
			go func() { _, e := s.Accept(callCtx, in); done <- e }()
			waitForAuthLock(t, ctx, holder, f.Fixture.DB.Conn.PgConn().PID(), worker.PgConn().PID())
			var want error
			switch mode {
			case "actor limited":
				_, err = holder.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, f.Lead.UserID)
				want = te.ErrPasswordChangeRequired
			case "actor locked":
				_, err = holder.Exec(ctx, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, f.Lead.UserID)
				want = te.ErrUnauthenticated
			case "actor inactive":
				_, err = holder.Exec(ctx, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, f.Lead.EmployeeID)
				want = te.ErrUnauthenticated
			case "caller canceled":
				stop()
				want = context.Canceled
			case "PTCM changed":
				_, err = holder.Exec(ctx, `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, next.EmployeeID, f.ProjectID)
				want = te.ErrNotFound
			case "recipient linkage":
				// Chuyển liên kết là fault dữ liệu có kiểm soát, không mô tả thành API chuyển tài khoản.
				_, err = holder.Exec(ctx, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, next.UserID, f.Worker.EmployeeID)
				want = te.ErrReferenceConflict
			}
			authdb.Require(t, "thay dữ liệu dưới khóa", err)
			authdb.Require(t, "lưu thay đổi cạnh tranh", holder.Commit(ctx))
			err = catalogResult(t, ctx, done)
			if !errors.Is(err, want) || errors.Is(err, te.ErrCommitUnknown) {
				t.Fatalf("muốn %v, nhận %v", want, err)
			}
			texReviewAssertWrites(t, f, pending.Receipt.SubmissionID, "")
		})
	}
}

func TestTaskDecisionRechecksActualAppoint(t *testing.T) {
	f, pending := texReviewPending(t)
	next := f.Fixture.AddAccount(t, authdb.AccountOptions{Email: "actual-next-reviewer@example.invalid"})
	writer := f.Fixture.DB.Connect(t)
	changed := false
	db := catalogHookDB{db: f.Fixture.DB.Conn, afterRow: func(query string) {
		if changed || !strings.Contains(query, "SELECT t.project_id,s.task_id,s.assignment_id") {
			return
		}
		changed = true
		// Appoint commit sau snapshot participant, trong khi transaction quyết định còn mở.
		_, err := projectService(t, writer).Appoint(t.Context(), ps.AppointCommand{ActorID: f.PM.UserID, ProjectID: f.ProjectID, EmployeeID: next.EmployeeID, ExpectedEmployeeID: &f.Lead.EmployeeID})
		authdb.Require(t, "đổi PTCM qua adapter thật", err)
	}}
	_, err := texReviewService(t, db, 10*time.Second).Accept(t.Context(), te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID})
	structureError(t, err, te.ErrNotFound)
	if !changed {
		t.Fatal("không chạy được Appoint sau snapshot")
	}
	texReviewAssertWrites(t, f, pending.Receipt.SubmissionID, "")
}

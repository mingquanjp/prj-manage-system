//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func texSubmissionWrites(t *testing.T, f executionFixture, want int) {
	t.Helper()
	for _, sql := range []string{`SELECT count(*) FROM task_submissions`, `SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED'`, `SELECT count(*) FROM idempotency_records WHERE operation LIKE 'TEX_SUBMIT:%'`, `SELECT count(*) FROM task_status_history WHERE new_status='PENDING_REVIEW'`} {
		if got := catalogCount(t, f.Fixture, sql); got != want {
			t.Fatalf("tác động ghi %d, muốn %d", got, want)
		}
	}
	var state string
	authdb.Require(t, "trạng thái đồng bộ", f.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT status::text FROM tasks WHERE task_id=$1`, f.TaskID).Scan(&state))
	if want == 0 && state != "IN_PROGRESS" || want == 1 && state != "PENDING_REVIEW" {
		t.Fatal(state)
	}
}
func TestTaskSubmissionCommitOutcomes(t *testing.T) {
	for _, mode := range []string{"known rollback", "deferred rejection", "reply lost", "fatal reply", "statement unknown"} {
		t.Run(mode, func(t *testing.T) {
			f := executionInProgressFixture(t)
			in := texSubmitInput(f)
			var db accountBeginner = f.Fixture.DB.Conn
			switch mode {
			case "known rollback":
				db = accountCommitRollbackDB{f.Fixture.DB.Conn}
			case "reply lost":
				db = catalogHookDB{db: f.Fixture.DB.Conn, commitLost: true}
			case "fatal reply":
				db = accountCommitFatalDB{f.Fixture.DB.Conn}
			case "statement unknown":
				db = accountCommitStatementUnknownDB{f.Fixture.DB.Conn}
			case "deferred rejection":
				projectExec(t, f.Fixture, `CREATE FUNCTION tex_commit_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'controlled commit fault' USING ERRCODE='23514'; END $$;CREATE CONSTRAINT TRIGGER tex_commit_fail AFTER INSERT ON task_submissions DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION tex_commit_fail()`)
			}
			// Wrapper giữ commit PostgreSQL thật và chỉ thay phản hồi; không suy mọi mất mạng đều tương đương.
			out, err := texSubmitServiceDB(t, db).Submit(t.Context(), in)
			if out.Receipt.SubmissionID != 0 {
				t.Fatal("trả success khi commit lỗi")
			}
			unknown := mode == "reply lost" || mode == "fatal reply" || mode == "statement unknown"
			if unknown {
				if !errors.Is(err, te.ErrCommitUnknown) {
					t.Fatal(err)
				}
				texSubmissionWrites(t, f, 1)
				svc, _ := texSubmissionServices(t, f)
				receipt, e := svc.Lookup(t.Context(), te.LookupInput{ActorID: in.ActorID, TaskID: in.TaskID, Key: in.Key})
				authdb.Require(t, "đối soát sau commit unknown", e)
				if receipt.SubmissionID == 0 {
					t.Fatal(receipt)
				}
			} else {
				if !errors.Is(err, te.ErrPersistence) || errors.Is(err, te.ErrCommitUnknown) {
					t.Fatal(err)
				}
				texSubmissionWrites(t, f, 0)
			}
		})
	}
}
func TestTaskSubmissionTimeoutCancellationAndParticipantChange(t *testing.T) {
	for _, mode := range []string{"timeout", "caller canceled", "actor limited", "recipient pointer"} {
		t.Run(mode, func(t *testing.T) {
			f := executionInProgressFixture(t)
			in := texSubmitInput(f)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			var other authdb.Account
			if mode == "recipient pointer" {
				other = f.Fixture.AddAccount(t, authdb.AccountOptions{Email: "pointer-new@example.invalid"})
			}
			holder, err := f.Fixture.DB.Conn.Begin(ctx)
			authdb.Require(t, "holder", err)
			defer holder.Rollback(context.Background())
			var id int
			authdb.Require(t, "actor lock", holder.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, f.Worker.UserID).Scan(&id))
			worker := f.Fixture.DB.Connect(t)
			timeout := 10 * time.Second
			if mode == "timeout" {
				timeout = 60 * time.Millisecond
			}
			repo, err := postgres.NewTaskSubmissionRepository(worker, timeout)
			authdb.Require(t, "repo", err)
			svc, err := te.NewSubmissionService(repo)
			authdb.Require(t, "service", err)
			if mode == "timeout" {
				out, e := svc.Submit(ctx, in)
				if !errors.Is(e, te.ErrUnavailable) || errors.Is(e, te.ErrCommitUnknown) || out.Receipt.SubmissionID != 0 {
					t.Fatal(e)
				}
				authdb.Require(t, "nhả holder", holder.Rollback(ctx))
				texSubmissionWrites(t, f, 0)
				return
			}
			callCtx, stop := context.WithCancel(ctx)
			defer stop()
			done := make(chan error, 1)
			go func() { _, e := svc.Submit(callCtx, in); done <- e }()
			waitForAuthLock(t, ctx, holder, f.Fixture.DB.Conn.PgConn().PID(), worker.PgConn().PID())
			var want error
			switch mode {
			case "caller canceled":
				stop()
				want = context.Canceled
			case "actor limited":
				_, err = holder.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, f.Worker.UserID)
				want = te.ErrPasswordChangeRequired
			case "recipient pointer":
				_, err = holder.Exec(ctx, `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, other.EmployeeID, f.ProjectID)
				want = te.ErrReferenceConflict
			}
			authdb.Require(t, "thay participant", err)
			authdb.Require(t, "nhả holder", holder.Commit(ctx))
			err = catalogResult(t, ctx, done)
			if !errors.Is(err, want) || errors.Is(err, te.ErrCommitUnknown) {
				t.Fatalf("want %v, got %v", want, err)
			}
			texSubmissionWrites(t, f, 0)
		})
	}
}

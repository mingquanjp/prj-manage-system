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

func texSubmitServiceDB(t *testing.T, db accountBeginner) *te.SubmissionService {
	t.Helper()
	r, err := postgres.NewTaskSubmissionRepository(db, 10*time.Second)
	authdb.Require(t, "repository concurrency", err)
	s, err := te.NewSubmissionService(r)
	authdb.Require(t, "service concurrency", err)
	return s
}
func TestTaskSubmissionConcurrentKeysAndLookup(t *testing.T) {
	for _, mode := range []string{"same key", "different key", "lookup"} {
		t.Run(mode, func(t *testing.T) {
			f := executionInProgressFixture(t)
			in := texSubmitInput(f)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			first, second := f.Fixture.DB.Connect(t), f.Fixture.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			svc1 := texSubmitServiceDB(t, catalogHookDB{db: first, beforeCommit: block})
			svc2 := texSubmitServiceDB(t, second)
			done1, done2 := make(chan error, 1), make(chan error, 1)
			go func() { _, err := svc1.Submit(ctx, in); done1 <- err }()
			waitCatalogSignal(t, ctx, entered)
			observer, err := f.Fixture.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer submit", err)
			defer observer.Rollback(context.Background())
			go func() {
				if mode == "lookup" {
					receipt, e := svc2.Lookup(ctx, te.LookupInput{ActorID: in.ActorID, TaskID: in.TaskID, Key: in.Key})
					if e == nil && receipt.SubmissionID == 0 {
						e = te.ErrPersistence
					}
					done2 <- e
					return
				}
				other := in
				if mode == "different key" {
					other.Key = "22222222-2222-4222-8222-222222222222"
				}
				out, e := svc2.Submit(ctx, other)
				if mode == "same key" && e == nil && !out.IdempotentReplay {
					e = te.ErrPersistence
				}
				done2 <- e
			}()
			waitForAuthLock(t, ctx, observer, first.PgConn().PID(), second.PgConn().PID())
			release()
			authdb.Require(t, "submit đầu", catalogResult(t, ctx, done1))
			err = catalogResult(t, ctx, done2)
			if mode == "different key" {
				if !errors.Is(err, te.ErrStaleTask) {
					t.Fatal(err)
				}
			} else {
				authdb.Require(t, "submit/lookup chờ", err)
			}
			if catalogCount(t, f.Fixture, `SELECT count(*) FROM task_submissions`) != 1 || catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED'`) != 1 {
				t.Fatal("nhân submission/noti")
			}
		})
	}
}

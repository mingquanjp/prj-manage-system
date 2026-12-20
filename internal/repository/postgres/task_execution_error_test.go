package postgres

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	te "ai-staffing/internal/service/taskexecution"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestExecutionErrorSources(t *testing.T) {
	for _, code := range []string{"57014", "08006", "53300", "57P01"} {
		e := texError(errors.Join(context.Canceled, &pgconn.PgError{Code: code}))
		if !errors.Is(e, te.ErrUnavailable) || errors.Is(e, context.Canceled) {
			t.Fatal(code, e)
		}
	}
	if !errors.Is(texError(context.Canceled), context.Canceled) {
		t.Fatal("mất caller cancellation")
	}
	if !errors.Is(texCommitError(context.Canceled), te.ErrCommitUnknown) {
		t.Fatal("commit hủy không chứng minh rollback")
	}
	e := texError(&pgconn.PgError{Code: "42601"})
	if !errors.Is(e, te.ErrPersistence) {
		t.Fatal(e)
	}
}

func TestExecutionReadPreservesDriverFailureAtAccessBoundary(t *testing.T) {
	for _, stage := range []string{"actor", "task"} {
		for _, code := range []string{"57014", "08006", "53300", "57P01"} {
			t.Run(stage+"/"+code, func(t *testing.T) {
				tx := &masBoundaryErrorTx{failProject: stage == "task", failure: errors.Join(context.Canceled, &pgconn.PgError{Code: code})}
				repo, err := NewTaskExecutionReadRepository(masBoundaryErrorDB{tx: tx}, time.Second)
				if err != nil {
					t.Fatal(err)
				}
				_, err = repo.Execution(t.Context(), te.OwnTaskQuery{ActorID: 10, TaskID: 2})
				if !tx.injected || !errors.Is(err, te.ErrUnavailable) || errors.Is(err, context.Canceled) {
					t.Fatal("lỗi DB bị che thành hủy/quyền", err)
				}
			})
		}
	}
}

func TestExecutionForeignKeyReferenceConflict(t *testing.T) {
	fk := &pgconn.PgError{Code: "23503"}
	for _, err := range []error{fk, fmt.Errorf("driver wrapper: %w", fk), errors.Join(context.Canceled, fk)} {
		if !errors.Is(texError(err), te.ErrReferenceConflict) {
			t.Fatal(texError(err))
		}
	}
}

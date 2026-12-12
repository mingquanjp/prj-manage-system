package postgres

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestMASErrorKeepsCancellationSeparateFromDatabaseFailure(t *testing.T) {
	if !errors.Is(masError(context.Canceled), context.Canceled) {
		t.Fatal("mất cancellation của caller")
	}
	for _, code := range []string{"57014", "55P03", "40P01", "40001", "08006"} {
		err := masError(errors.Join(context.Canceled, &pgconn.PgError{Code: code, Severity: "ERROR"}))
		if !errors.Is(err, ma.ErrUnavailable) || errors.Is(err, context.Canceled) {
			t.Fatalf("DB %s bị coi là request hủy", code)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := context.Canceled
	masDeadline(ctx, &err)
	if errors.Is(err, ma.ErrUnavailable) {
		t.Fatal("caller cancel bị coi là DB unavailable")
	}
	ctx, cancel = context.WithDeadlineCause(context.Background(), time.Now().Add(-time.Second), ma.ErrUnavailable)
	defer cancel()
	err = context.DeadlineExceeded
	masDeadline(ctx, &err)
	if !errors.Is(err, ma.ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("repository deadline mất nguồn lỗi")
	}
}

func TestMASCommitClassificationDoesNotInventRollback(t *testing.T) {
	for _, failure := range []error{pgx.ErrTxCommitRollback, &pgconn.PgError{Code: "23514", Severity: "ERROR"}, &pgconn.PgError{Code: "40001", Severity: "ERROR"}} {
		if errors.Is(masCommitError(failure), ma.ErrCommitUnknown) {
			t.Fatal("rollback xác định bị gọi chưa rõ")
		}
	}
	for _, failure := range []error{io.EOF, context.Canceled, context.DeadlineExceeded, &pgconn.PgError{Code: "08007", Severity: "ERROR"}, &pgconn.PgError{Code: "57P01", Severity: "FATAL"}} {
		if !errors.Is(masCommitError(failure), ma.ErrCommitUnknown) {
			t.Fatal("mất xác nhận commit bị gọi rollback")
		}
	}
}

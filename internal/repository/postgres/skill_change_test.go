package postgres

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	sk "ai-staffing/internal/service/skillchange"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSkillChangeCommitClassification(t *testing.T) {
	for _, tc := range []struct {
		input, want error
		unknown     bool
	}{
		{pgx.ErrTxCommitRollback, sk.ErrPersistence, false},
		{&pgconn.PgError{Code: "23514", Severity: "ERROR"}, sk.ErrPersistence, false},
		{&pgconn.PgError{Code: "40P01", Severity: "ERROR"}, sk.ErrUnavailable, false},
		{io.ErrUnexpectedEOF, sk.ErrUnavailable, true},
		{&pgconn.PgError{Code: "08006", Severity: "FATAL"}, sk.ErrUnavailable, true},
		{&pgconn.PgError{Code: "40003", Severity: "ERROR"}, sk.ErrPersistence, true},
	} {
		err := skillChangeCommitError(tc.input)
		if !errors.Is(err, tc.want) || errors.Is(err, sk.ErrCommitUnknown) != tc.unknown {
			t.Fatal("phân loại commit sai nguồn")
		}
	}
}
func TestSkillChangeConstraintMappingAndTimeout(t *testing.T) {
	if !errors.Is(skillChangeError(&pgconn.PgError{Code: "23505", ConstraintName: "uq_msk_pending"}), sk.ErrPendingExists) {
		t.Fatal("partial unique không được map pending")
	}
	for _, name := range []string{"other_unique", "uq_idempotency_actor_operation_key"} {
		if !errors.Is(skillChangeError(&pgconn.PgError{Code: "23505", ConstraintName: name}), sk.ErrPersistence) {
			t.Fatal("constraint lạ bị gọi pending")
		}
	}
	if _, err := NewSkillChangeRepository(nil, time.Second); !errors.Is(err, sk.ErrValidation) {
		t.Fatal("constructor nhận DB thiếu")
	}
	r, err := NewSkillChangeRepository(catalogDeadlineDB{}, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.Official(t.Context(), sk.OfficialQuery{ActorID: 1, EmployeeID: 2})
	if !errors.Is(err, sk.ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("timeout nội bộ bị mất nguồn unavailable")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = r.List(ctx, sk.ListQuery{ActorID: 1})
	if !errors.Is(err, context.Canceled) || errors.Is(err, sk.ErrUnauthenticated) {
		t.Fatal("cancel bị giả thành mất phiên")
	}
}

func TestSkillChangeDecisionTimeoutAndCancellation(t *testing.T) {
	r, err := NewSkillChangeRepository(catalogDeadlineDB{}, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	in := sk.DecisionInput{ActorID: 1, RequestID: 2, ExpectedVersion: 1, Reason: "Lý do"}
	for _, decide := range []func(context.Context, sk.DecisionInput) (sk.Detail, error){r.Approve, r.Reject} {
		d, err := decide(t.Context(), in)
		if !errors.Is(err, sk.ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, sk.ErrCommitUnknown) || d.RequestID != 0 {
			t.Fatal("timeout trước transaction không phải commit chưa rõ hoặc thành công")
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		d, err = decide(ctx, in)
		if !errors.Is(err, context.Canceled) || errors.Is(err, sk.ErrUnauthenticated) || errors.Is(err, sk.ErrCommitUnknown) || d.RequestID != 0 {
			t.Fatal("request hủy trước transaction bị sai phân loại")
		}
	}
}

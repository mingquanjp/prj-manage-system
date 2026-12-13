package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	org "ai-staffing/internal/service/organization"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type catalogDeadlineDB struct{}

func (catalogDeadlineDB) BeginTx(ctx context.Context, _ pgx.TxOptions) (pgx.Tx, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
func TestCatalogRepositoryTimeout(t *testing.T) {
	r, err := NewCatalogRepository(catalogDeadlineDB{}, time.Millisecond)
	if err != nil {
		t.Fatal("constructor")
	}
	for _, write := range []bool{false, true} {
		var err error
		if write {
			_, err = r.CreateCatalog(t.Context(), org.CatalogCommand{ActorID: 1, Kind: org.Departments, Name: "name"})
		} else {
			_, err = r.ListCatalog(t.Context(), org.ListCatalogQuery{ActorID: 1, Kind: org.Departments, Page: 1, PageSize: 20})
		}
		if !errors.Is(err, org.ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("timeout nội bộ phải là lỗi tạm thời")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = r.CreateCatalog(ctx, org.CatalogCommand{ActorID: 1, Kind: org.Departments, Name: "name"})
	if !errors.Is(err, context.Canceled) || errors.Is(err, org.ErrUnavailable) {
		t.Fatal("caller cancel phải giữ nguyên")
	}
	if _, err = NewCatalogRepository(catalogDeadlineDB{}, 0); !errors.Is(err, org.ErrValidation) {
		t.Fatal("timeout phải hữu hạn và dương")
	}
}
func TestCatalogPersistenceClassification(t *testing.T) {
	spec, _ := catalogSpecification(org.Departments)
	for _, tc := range []struct{ err, want error }{
		{&pgconn.PgError{Code: "23505", ConstraintName: spec.unique}, org.ErrDuplicateName},
		{&pgconn.PgError{Code: "23505", ConstraintName: "other"}, org.ErrPersistence},
		{&pgconn.PgError{Code: "23503", ConstraintName: spec.fk}, org.ErrCatalogInUse},
		{&pgconn.PgError{Code: "23503", ConstraintName: "audit_events_actor_id_fkey"}, org.ErrPersistence},
		{&pgconn.PgError{Code: "55P03"}, org.ErrUnavailable},
		{&pgconn.PgError{Code: "40P01"}, org.ErrUnavailable},
		{&pgconn.PgError{Code: "57014"}, org.ErrUnavailable},
		{io.ErrUnexpectedEOF, org.ErrUnavailable},
	} {
		if !errors.Is(catalogError(tc.err, spec), tc.want) {
			t.Fatal("SQLSTATE/constraint map sai")
		}
	}
}

func TestCatalogCancellationPreservesStorageFailure(t *testing.T) {
	spec, _ := catalogSpecification(org.Departments)
	for _, tc := range []struct {
		name string
		err  error
		want error
	}{
		{"hủy thuần", context.Canceled, context.Canceled},
		{"hủy được bọc", fmt.Errorf("driver: %w", context.Canceled), context.Canceled},
		{"network chỉ bọc hủy", &net.OpError{Op: "read", Net: "tcp", Err: context.Canceled}, context.Canceled},
		{"network bọc hủy lồng nhau", fmt.Errorf("driver: %w", &net.OpError{Op: "read", Net: "tcp", Err: fmt.Errorf("socket: %w", context.Canceled)}), context.Canceled},
		{"network bọc timeout", &net.OpError{Op: "read", Net: "tcp", Err: context.DeadlineExceeded}, context.DeadlineExceeded},
		{"network bọc lỗi SQL ghép hủy", &net.OpError{Op: "read", Net: "tcp", Err: errors.Join(context.Canceled, &pgconn.PgError{Code: "23514"})}, org.ErrPersistence},
		{"network bọc EOF ghép hủy", fmt.Errorf("driver: %w", &net.OpError{Op: "read", Net: "tcp", Err: errors.Join(context.Canceled, io.ErrUnexpectedEOF)}), org.ErrUnavailable},
		{"lỗi SQL ghép hủy", errors.Join(context.Canceled, &pgconn.PgError{Code: "23514"}), org.ErrPersistence},
		{"mất kết nối SQL ghép hủy", errors.Join(context.Canceled, &pgconn.PgError{Code: "08006"}), org.ErrUnavailable},
		{"server dừng ghép hủy", errors.Join(context.Canceled, &pgconn.PgError{Code: "57P01"}), org.ErrUnavailable},
		{"giới hạn kết nối ghép hủy", errors.Join(context.Canceled, &pgconn.PgError{Code: "53300"}), org.ErrUnavailable},
		{"EOF ghép hủy", errors.Join(context.Canceled, io.ErrUnexpectedEOF), org.ErrUnavailable},
		{"network ghép hủy", errors.Join(context.Canceled, &net.OpError{Op: "read", Net: "tcp", Err: io.ErrUnexpectedEOF}), org.ErrUnavailable},
		{"lỗi lưu khác ghép hủy", errors.Join(context.Canceled, errors.New("storage failure")), org.ErrPersistence},
		{"timeout ghép hủy", errors.Join(context.Canceled, context.DeadlineExceeded), context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := catalogError(tc.err, spec)
			if !errors.Is(got, tc.want) {
				t.Fatalf("phân loại = %v, muốn %v", got, tc.want)
			}
			if tc.want != context.Canceled && errors.Is(got, context.Canceled) {
				t.Fatal("lỗi DB hoặc timeout không được thành request hủy")
			}
			committed := catalogCommitError(tc.err, spec)
			if !errors.Is(committed, org.ErrCommitUnknown) || !errors.Is(committed, tc.want) {
				t.Fatal("mất xác nhận commit phải giữ kiểu kết quả chưa rõ")
			}
		})
	}
}

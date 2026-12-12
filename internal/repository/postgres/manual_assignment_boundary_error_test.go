package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DB giả chỉ đưa lỗi driver vào đúng phép đọc; không thay bằng chứng transaction PostgreSQL.
type masBoundaryErrorDB struct{ tx *masBoundaryErrorTx }

func (db masBoundaryErrorDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return db.tx, nil
}

type masBoundaryErrorTx struct {
	pgx.Tx
	failProject bool
	failure     error
	injected    bool
}

func (tx *masBoundaryErrorTx) Rollback(context.Context) error { return nil }
func (tx *masBoundaryErrorTx) QueryRow(_ context.Context, query string, _ ...any) pgx.Row {
	actorQuery := strings.Contains(query, "FROM public.users u JOIN public.employees e")
	if actorQuery && tx.failProject {
		return masBoundaryActorRow{}
	}
	tx.injected = true
	return masBoundaryErrorRow{failure: tx.failure}
}

type masBoundaryErrorRow struct{ failure error }

func (r masBoundaryErrorRow) Scan(...any) error { return r.failure }

type masBoundaryActorRow struct{}

func (masBoundaryActorRow) Scan(dest ...any) error {
	*dest[0].(*int) = 10
	*dest[1].(*int) = 20
	*dest[2].(*bool) = true
	*dest[3].(*bool) = true
	*dest[4].(*bool) = false
	*dest[5].(*bool) = false
	return nil
}
func TestMASReadPreservesDriverFailureAtAccessBoundary(t *testing.T) {
	for _, operation := range []string{"actor", "project"} {
		for _, code := range []string{"08006", "53300", "57P01"} {
			t.Run(operation+"/"+code, func(t *testing.T) {
				tx := &masBoundaryErrorTx{failProject: operation == "project", failure: errors.Join(context.Canceled, &pgconn.PgError{Code: code, Severity: "ERROR"})}
				repo, err := NewManualAssignmentReadRepository(masBoundaryErrorDB{tx: tx}, time.Second)
				if err != nil {
					t.Fatal(err)
				}
				_, err = repo.Context(t.Context(), ma.TaskQuery{ActorID: 10, ProjectID: 1, TaskID: 2})
				if !tx.injected || !errors.Is(err, ma.ErrUnavailable) || errors.Is(err, context.Canceled) {
					t.Fatal("lỗi driver ở phép đọc quyền bị mất nguồn hoặc coi là request hủy")
				}
			})
		}
	}
}

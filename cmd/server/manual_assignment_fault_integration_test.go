//go:build integration

package main

import (
	"context"
	"io"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	"ai-staffing/internal/service/auth"
	ma "ai-staffing/internal/service/manualassignment"
	"ai-staffing/internal/testutil/authdb"
	httptransport "ai-staffing/internal/transport/http"
	"github.com/jackc/pgx/v5"
)

// Commit PG thật rồi trả lỗi biên driver, không mô tả thành cắt mạng vật lý.
type masHTTPCommitDB struct {
	*pgx.Conn
	commits atomic.Int32
}

func (db *masHTTPCommitDB) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	tx, e := db.Conn.BeginTx(ctx, opts)
	if e != nil {
		return nil, e
	}
	return &masHTTPCommitTx{Tx: tx, db: db}, nil
}

type masHTTPCommitTx struct {
	pgx.Tx
	db *masHTTPCommitDB
}

func (tx *masHTTPCommitTx) Commit(ctx context.Context) error {
	if e := tx.Tx.Commit(ctx); e != nil {
		return e
	}
	tx.db.commits.Add(1)
	return io.ErrUnexpectedEOF
}

func TestMASApplicationPostgresCommitUnknownAndReconciliation(t *testing.T) {
	for _, operation := range []string{"confirm", "start"} {
		t.Run(operation, func(t *testing.T) {
			x := newMASHTTPFixture(t, 1)
			a := x.app
			payload := masHTTPJSON(t, x.items)
			if operation == "start" {
				masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, payload, 201, nil)
			}
			db := &masHTTPCommitDB{Conn: a.fixture.DB.Connect(t)}
			authRepository := postgres.NewAuthRepository(a.fixture.DB.Pool(t), a.clock)
			services := httptransport.AuthServices{Sessions: auth.NewService(authRepository, a.clock), Login: auth.NewLoginService(authRepository, a.clock, 8*time.Hour), PasswordChange: auth.NewPasswordChangeService(authRepository, a.clock), Clock: a.clock}
			if operation == "confirm" {
				repo, e := postgres.NewManualAssignmentRepository(db, 10*time.Second)
				authdb.Require(t, "confirm fault adapter", e)
				services.ManualAssignments = ma.NewConfirmService(repo)
			} else {
				repo, e := postgres.NewManualAssignmentStartRepository(db, 10*time.Second)
				authdb.Require(t, "Start fault adapter", e)
				services.ManualAssignmentStart, e = ma.NewStartService(repo)
				authdb.Require(t, "Start fault service", e)
			}
			handler, e := httptransport.NewAuthRouter(a.fixture.DB.Pool(t), "dev", testOrigin, services)
			authdb.Require(t, "router với fault commit kiểm soát", e)
			faultServer := httptest.NewServer(handler)
			defer faultServer.Close()
			productionServer := a.server
			a.server = faultServer
			var raw []byte
			if operation == "confirm" {
				raw = masHTTPCall(t, a, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, payload, 503, nil)
			} else {
				raw = masHTTPCall(t, a, "POST", x.path("/start"), x.pmCookie, x.pmToken, "", `{"expected_status":"PLANNING"}`, 503, nil)
			}
			assertErrorCode(t, raw, "COMMIT_OUTCOME_UNKNOWN")
			if db.commits.Load() != 1 {
				t.Fatal("mutation bị retry khi commit chưa rõ")
			}
			a.server = productionServer
			if operation == "confirm" {
				masHTTPCall(t, a, "POST", x.path("/assignment-results"), x.leadCookie, x.token, "", `{"idempotency_key":"`+masHTTPKey+`"}`, 200, nil)
			} else {
				catalogCall(t, a, "GET", x.path(""), x.pmCookie, "", nil, 200)
			}
			var n int
			sql := `SELECT count(*) FROM assignments`
			if operation == "start" {
				sql = `SELECT count(*) FROM project_status_history WHERE new_status='IN_PROGRESS'`
			}
			authdb.Require(t, "đối soát commit thật", a.fixture.DB.Conn.QueryRow(t.Context(), sql).Scan(&n))
			if n != 1 {
				t.Fatal("commit không nguyên tử hoặc nhân tác động")
			}
		})
	}
}

func TestMASApplicationPostgresDatabaseTimeout(t *testing.T) {
	x := newMASHTTPFixture(t, 1)
	a := x.app
	blocker, e := a.fixture.DB.Conn.Begin(t.Context())
	authdb.Require(t, "mở khóa kiểm timeout", e)
	defer blocker.Rollback(t.Context())
	_, e = blocker.Exec(t.Context(), `LOCK TABLE tasks IN ACCESS EXCLUSIVE MODE`)
	authdb.Require(t, "khóa PG gây timeout thực", e)
	_, raw := catalogCall(t, a, "GET", x.path("/tasks/"+strconv.Itoa(x.tasks[0])+"/assignment-context"), x.leadCookie, "", nil, 503)
	assertErrorCode(t, raw, "SERVICE_UNAVAILABLE")
	authdb.Require(t, "nhả khóa timeout", blocker.Rollback(t.Context()))
	masHTTPNoAssignments(t, x)
}

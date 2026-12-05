//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	pst "ai-staffing/internal/service/projectsetup"
	"ai-staffing/internal/testutil/authdb"
	"github.com/jackc/pgx/v5"
)

func TestProjectWriteFaultsRollbackAtomically(t *testing.T) {
	for _, table := range []string{"projects", "project_status_history"} {
		t.Run("create/"+table, func(t *testing.T) {
			f := authdb.NewFixture(t)
			director := f.AddAccount(t, authdb.AccountOptions{Email: "fault-director@example.invalid", Roles: []string{"DIRECTOR"}})
			pm := f.AddAccount(t, authdb.AccountOptions{Email: "fault-pm@example.invalid"})
			// Trigger trên DB case chặn đúng write để kiểm rollback, không mô phỏng outage vật lý.
			projectExec(t, f, `CREATE FUNCTION public.pst_test_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic write failure' USING ERRCODE='23514'; END $$;
 CREATE TRIGGER pst_test_fault BEFORE INSERT ON public.`+table+` FOR EACH ROW EXECUTE FUNCTION public.pst_test_fault()`)
			p, e := projectService(t, f.DB.Conn).Create(t.Context(), projectCommand(director.UserID, pm.EmployeeID, "FAULT"))
			projectError(t, e, pst.ErrPersistence)
			if p.ID != 0 || errors.Is(e, pst.ErrCommitUnknown) || catalogCount(t, f, `SELECT count(*) FROM projects`) != 0 || catalogCount(t, f, `SELECT count(*) FROM project_status_history`) != 0 {
				t.Fatal("lỗi write tạo nửa project/history")
			}
		})
	}
	for _, table := range []string{"projects", "audit_events"} {
		t.Run("appoint/"+table, func(t *testing.T) {
			f := authdb.NewFixture(t)
			director := f.AddAccount(t, authdb.AccountOptions{Email: "appoint-fault-director@example.invalid", Roles: []string{"DIRECTOR"}})
			pm := f.AddAccount(t, authdb.AccountOptions{Email: "appoint-fault-pm@example.invalid"})
			s := projectService(t, f.DB.Conn)
			p := projectCreate(t, s, director.UserID, pm.EmployeeID, "APPOINT-FAULT")
			event := "INSERT"
			if table == "projects" {
				event = "UPDATE"
			}
			projectExec(t, f, `CREATE FUNCTION public.pst_test_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic write failure' USING ERRCODE='23514'; END $$;
 CREATE TRIGGER pst_test_fault BEFORE `+event+` ON public.`+table+` FOR EACH ROW EXECUTE FUNCTION public.pst_test_fault()`)
			got, e := s.Appoint(t.Context(), pst.AppointCommand{ActorID: pm.UserID, ProjectID: p.ID, EmployeeID: pm.EmployeeID})
			projectError(t, e, pst.ErrPersistence)
			var lead *int
			authdb.Require(t, "đối soát sau lỗi", f.DB.Conn.QueryRow(t.Context(), `SELECT technical_lead_employee_id FROM projects WHERE project_id=$1`, p.ID).Scan(&lead))
			if got.ID != 0 || lead != nil || catalogCount(t, f, `SELECT count(*) FROM audit_events`) != 0 || catalogCount(t, f, `SELECT count(*) FROM project_status_history`) != 1 {
				t.Fatal("lỗi audit/update vẫn đổi pointer hoặc history")
			}
		})
	}
}
func TestProjectCommitOutcomesAndNoRetry(t *testing.T) {
	for _, operation := range []string{"create", "appoint"} {
		for _, mode := range []string{"known rollback", "deferred rejection", "reply lost", "fatal reply", "statement unknown"} {
			t.Run(operation+"/"+mode, func(t *testing.T) {
				f := authdb.NewFixture(t)
				director := f.AddAccount(t, authdb.AccountOptions{Email: "commit-director@example.invalid", Roles: []string{"DIRECTOR"}})
				pm := f.AddAccount(t, authdb.AccountOptions{Email: "commit-pm@example.invalid"})
				var db interface {
					BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
				} = f.DB.Conn
				var existing pst.Info
				if operation == "appoint" {
					existing = projectCreate(t, projectService(t, f.DB.Conn), director.UserID, pm.EmployeeID, "COMMIT-BASE")
				}
				switch mode {
				case "known rollback":
					db = accountCommitRollbackDB{f.DB.Conn}
				case "reply lost":
					db = catalogHookDB{db: f.DB.Conn, commitLost: true}
				case "fatal reply":
					db = accountCommitFatalDB{f.DB.Conn}
				case "statement unknown":
					db = accountCommitStatementUnknownDB{f.DB.Conn}
				case "deferred rejection":
					table := "project_status_history"
					if operation == "appoint" {
						table = "audit_events"
					}
					projectExec(t, f, `CREATE FUNCTION public.pst_test_commit_failure() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic deferred failure' USING ERRCODE='23514'; END $$;
 CREATE CONSTRAINT TRIGGER pst_test_commit_failure AFTER INSERT ON public.`+table+` DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.pst_test_commit_failure()`)
				}
				s := projectService(t, db)
				var got pst.Info
				var e error
				if operation == "create" {
					got, e = s.Create(t.Context(), projectCommand(director.UserID, pm.EmployeeID, "COMMIT"))
				} else {
					got, e = s.Appoint(t.Context(), pst.AppointCommand{ActorID: pm.UserID, ProjectID: existing.ID, EmployeeID: pm.EmployeeID})
				}
				unknown := mode == "reply lost" || mode == "fatal reply" || mode == "statement unknown"
				if unknown {
					projectError(t, e, pst.ErrCommitUnknown)
				} else {
					projectError(t, e, pst.ErrPersistence)
					if errors.Is(e, pst.ErrCommitUnknown) {
						t.Fatal("rollback đã biết thành unknown")
					}
				}
				if got.ID != 0 {
					t.Fatal("commit lỗi trả thành công giả")
				}
				projects := catalogCount(t, f, `SELECT count(*) FROM projects`)
				history := catalogCount(t, f, `SELECT count(*) FROM project_status_history`)
				audit := catalogCount(t, f, `SELECT count(*) FROM audit_events`)
				if operation == "create" {
					want := 0
					if unknown {
						want = 1
					}
					if projects != want || history != want || audit != 0 {
						t.Fatal("create commit outcome/persistence/retry sai")
					}
				} else {
					var lead *int
					authdb.Require(t, "read pointer sau commit", f.DB.Conn.QueryRow(t.Context(), `SELECT technical_lead_employee_id FROM projects WHERE project_id=$1`, existing.ID).Scan(&lead))
					if projects != 1 || history != 1 || (unknown && (lead == nil || *lead != pm.EmployeeID || audit != 1)) || (!unknown && (lead != nil || audit != 0)) {
						t.Fatal("appoint commit outcome/persistence/retry sai")
					}
				}
			})
		}
	}
}

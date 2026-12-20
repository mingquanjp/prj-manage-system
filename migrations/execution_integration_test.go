//go:build integration

package migrations_test

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/testutil/authdb"
	"ai-staffing/migrations"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5/stdlib"
)

func executionLegacy(t *testing.T) (*authdb.Case, *authdb.Migrator) {
	t.Helper()
	db, m := masLegacy(t)
	authdb.Require(t, "nâng MAS lịch sử", m.Migrate(migrations.MASVersion))
	authdb.Require(t, "nâng head10", m.Migrate(migrations.TaskCodeVersion))
	return db, m
}

// Writer này dựng dữ liệu hợp lệ để kiểm migration, không chứng minh adapter confirm/Start.
const executionAssignedFixture = masManualInsert + `;
 UPDATE task_status_history SET occurred_at='2026-12-11T08:00:00Z';
 UPDATE project_status_history SET occurred_at='2026-12-11T08:00:00Z';
 UPDATE tasks SET status='ASSIGNED',current_assignee_id=201,first_assigned_at='2026-12-12T08:00:00Z' WHERE task_id=1;
 INSERT INTO task_status_history(task_id,actor_id,old_status,new_status,occurred_at)
 VALUES(1,102,'PENDING_ASSIGNMENT','ASSIGNED','2026-12-12T08:00:00Z');
 UPDATE projects SET status='IN_PROGRESS' WHERE project_id=1;
 INSERT INTO project_status_history(project_id,actor_id,old_status,new_status)
 VALUES(1,101,'PLANNING','IN_PROGRESS');
 INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference)
 VALUES(102,'MANUAL_ASSIGN:1','synthetic-execution-mas-key',decode(repeat('ab',32),'hex'),'{"assignment_id":1}');
 INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message)
 VALUES(101,'TASK_ASSIGNED','TASK',1,'Có công việc được giao');`

const executionSubmissionInsert = `INSERT INTO task_submissions(assignment_id,task_id,employee_id,submitted_by,submitted_at,result_summary,log_snapshot)
 VALUES(1,1,201,101,'2026-12-13T08:00:00Z','Kết quả tổng hợp','{"schema_version":2,"logs":[]}')`

const executionUpdatedAtDrift = `CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN NEW.updated_at=clock_timestamp(); RETURN NEW; END$$`

func TestExecutionEmptyUpgradeAndDownUp(t *testing.T) {
	db := authdb.NewCase(t)
	m := db.OpenMigrator(t, migrations.FS)
	authdb.Require(t, "head10 rỗng", m.Migrate(migrations.TaskCodeVersion))
	before := executionSchemaSnapshot(t, db)
	authdb.Require(t, "nâng TEX rỗng", m.Migrate(migrations.ExecutionVersion))
	head(t, m, migrations.ExecutionVersion)
	assertExecutionPresent(t, db)
	if !errors.Is(m.Migrate(migrations.ExecutionVersion), migrate.ErrNoChange) {
		t.Fatal("up lặp phải không thay đổi")
	}
	authdb.Require(t, "down TEX rỗng", m.Steps(-1))
	head(t, m, migrations.TaskCodeVersion)
	sameJSON(t, before, executionSchemaSnapshot(t, db))
	authdb.Require(t, "up TEX lại", m.Migrate(migrations.ExecutionVersion))
	assertExecutionPresent(t, db)
}

func TestExecutionPreservesHistoricalDomainsMASAndIdentity(t *testing.T) {
	db, m := executionLegacy(t)
	exec(t, db.Conn, executionAssignedFixture)
	exec(t, db.Conn, `UPDATE projects SET next_task_number=47 WHERE project_id=1;
 SELECT setval(pg_get_serial_sequence('tasks','task_id'),81,false);
 SELECT setval(pg_get_serial_sequence('assignments','assignment_id'),61,false);
 SELECT setval(pg_get_serial_sequence('work_logs','timelog_id'),73,false)`)
	before, schema, sequences := executionDataSnapshot(t, db), executionSchemaSnapshot(t, db), executionSequenceSnapshot(t, db)
	authdb.Require(t, "nâng TEX giữ MAS đã Start", m.Migrate(migrations.ExecutionVersion))
	sameJSON(t, before, executionDataSnapshot(t, db))
	sameJSON(t, sequences, executionSequenceSnapshot(t, db))
	assertExecutionPresent(t, db)
	var linked bool
	authdb.Require(t, "liên kết user khác employee và counter", db.Conn.QueryRow(t.Context(), `SELECT
 EXISTS(SELECT 1 FROM assignments a JOIN employees e USING(employee_id) JOIN tasks t USING(task_id)
 WHERE a.assignment_id=1 AND a.employee_id=201 AND e.user_id=101 AND a.assigned_by_employee_id=202
 AND a.ended_at IS NULL AND t.status='ASSIGNED' AND t.current_assignee_id=201)
 AND EXISTS(SELECT 1 FROM projects WHERE project_id=1 AND status='IN_PROGRESS' AND next_task_number=47)`).Scan(&linked))
	if !linked {
		t.Fatal("migration làm đổi liên kết MAS hoặc counter")
	}
	authdb.Require(t, "down giữ assignment MAS đang mở", m.Steps(-1))
	sameJSON(t, before, executionDataSnapshot(t, db))
	sameJSON(t, schema, executionSchemaSnapshot(t, db))
	sameJSON(t, sequences, executionSequenceSnapshot(t, db))
	authdb.Require(t, "up lại giữ dữ liệu cũ", m.Migrate(migrations.ExecutionVersion))
	sameJSON(t, before, executionDataSnapshot(t, db))
	var taskID, assignmentID, logID int
	authdb.Require(t, "identity task cấp tiếp", db.Conn.QueryRow(t.Context(), `INSERT INTO tasks(project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours)
 VALUES(1,1,'PST-1-47','Task mới','Nội dung','Tiêu chí',1) RETURNING task_id`).Scan(&taskID))
	authdb.Require(t, "identity assignment cấp tiếp", db.Conn.QueryRow(t.Context(), `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type)
 VALUES($1,201,202,'MANUAL') RETURNING assignment_id`, taskID).Scan(&assignmentID))
	// Nhật ký được ghi trực tiếp để kiểm schema/identity, không kiểm CRUD effort.
	authdb.Require(t, "identity log cấp tiếp", db.Conn.QueryRow(t.Context(), `INSERT INTO work_logs(assignment_id,work_date,duration_minutes,description)
 VALUES(1,'2026-12-13',1,'Nội dung') RETURNING timelog_id`).Scan(&logID))
	if taskID != 81 || assignmentID != 61 || logID != 73 {
		t.Fatal("identity cũ không được giữ nguyên qua down/up")
	}
}

func TestExecutionSubmissionAndLogConstraints(t *testing.T) {
	db, m := executionLegacy(t)
	exec(t, db.Conn, executionAssignedFixture)
	authdb.Require(t, "nâng TEX cho CHECK", m.Migrate(migrations.ExecutionVersion))
	exec(t, db.Conn, executionSubmissionInsert)
	for _, tc := range []struct{ name, sql, state string }{
		{"summary SQL NULL", `UPDATE task_submissions SET result_summary=NULL`, "23502"},
		{"summary blank Unicode", `UPDATE task_submissions SET result_summary=U&'\00a0\3000'`, "23514"},
		{"summary too long", `UPDATE task_submissions SET result_summary=repeat('ế',2001)`, "23514"},
		{"snapshot SQL NULL", `UPDATE task_submissions SET log_snapshot=NULL`, "23502"},
		{"links SQL NULL", `UPDATE task_submissions SET evidence_links=NULL`, "23502"},
		{"assignment tuple", `UPDATE task_submissions SET employee_id=202`, "23503"},
		{"submitted_by is user", `UPDATE task_submissions SET submitted_by=201`, "23503"},
		{"review result alone", `UPDATE task_submissions SET review_result='ACCEPTED'`, "23514"},
		{"reviewer alone", `UPDATE task_submissions SET reviewed_by_employee_id=202`, "23514"},
		{"review time alone", `UPDATE task_submissions SET reviewed_at=now()`, "23514"},
		{"review comment alone", `UPDATE task_submissions SET review_comment='Nhận xét'`, "23514"},
		{"review result invalid", `UPDATE task_submissions SET review_result='OTHER',reviewed_by_employee_id=202,reviewed_at=now()`, "23514"},
		{"rejection needs comment", `UPDATE task_submissions SET review_result='REJECTED',reviewed_by_employee_id=202,reviewed_at=now()`, "23514"},
		{"rejection blank", `UPDATE task_submissions SET review_result='REJECTED',reviewed_by_employee_id=202,reviewed_at=now(),review_comment=U&'\3000'`, "23514"},
		{"review before submission", `UPDATE task_submissions SET review_result='ACCEPTED',reviewed_by_employee_id=202,reviewed_at='2026-12-12'`, "23514"},
		{"review comment too long", `UPDATE task_submissions SET review_result='ACCEPTED',reviewed_by_employee_id=202,reviewed_at=now(),review_comment=repeat('ế',2001)`, "23514"},
		{"reviewer is employee", `UPDATE task_submissions SET review_result='ACCEPTED',reviewed_by_employee_id=102,reviewed_at=now()`, "23503"},
		{"no cascade assignment", `DELETE FROM assignments WHERE assignment_id=1`, "23503"},
	} {
		t.Run(tc.name, func(t *testing.T) { expectState(t, db.Conn, tc.state, tc.sql) })
	}
	for _, raw := range []string{`null`, `{}`, `[1]`, `[null]`, `["ftp://example.com"]`, `["/relative"]`, `["https://user:password@example.com"]`, `["https://"]`, `["https://example.com/a b"]`, `["https://example.com/\n"]`} {
		expectState(t, db.Conn, "23514", `UPDATE task_submissions SET evidence_links=$1::jsonb`, raw)
	}
	links := make([]string, 11)
	for i := range links {
		links[i] = "https://example.com"
	}
	raw, err := json.Marshal(links)
	authdb.Require(t, "mã hóa links fixture", err)
	expectState(t, db.Conn, "23514", `UPDATE task_submissions SET evidence_links=$1::jsonb`, string(raw))
	expectState(t, db.Conn, "23514", `UPDATE task_submissions SET evidence_links=jsonb_build_array('https://example.com/'||repeat('a',2049))`)
	exec(t, db.Conn, `UPDATE task_submissions SET evidence_links='["https://example.com/a?q=1","http://example.com","http://[fe80::1%25en0]/a","https://example.com:/a"]',result_summary=repeat('ế',2000)`)
	validLog := map[string]any{"timelog_id": 1, "assignment_id": 1, "work_date": "2026-12-13", "duration_minutes": 1440, "description": "Nội dung", "over_daily_limit_reason": nil}
	snapshot := func(log any) string {
		b, e := json.Marshal(map[string]any{"schema_version": 2, "logs": []any{log}})
		authdb.Require(t, "mã hóa snapshot fixture", e)
		return string(b)
	}
	exec(t, db.Conn, `UPDATE task_submissions SET log_snapshot=$1::jsonb`, snapshot(validLog))
	for _, raw := range []string{`null`, `[]`, `{}`, `{"schema_version":null,"logs":[]}`, `{"schema_version":"2","logs":[]}`, `{"schema_version":1,"logs":[]}`, `{"schema_version":2,"logs":null}`, `{"schema_version":2,"logs":{}}`, `{"schema_version":2,"logs":[null]}`, `{"schema_version":2,"logs":[],"total_minutes":0}`} {
		expectState(t, db.Conn, "23514", `UPDATE task_submissions SET log_snapshot=$1::jsonb`, raw)
	}
	for _, field := range []string{"timelog_id", "assignment_id", "work_date", "duration_minutes", "description", "over_daily_limit_reason"} {
		broken := map[string]any{}
		for k, v := range validLog {
			broken[k] = v
		}
		delete(broken, field)
		expectState(t, db.Conn, "23514", `UPDATE task_submissions SET log_snapshot=$1::jsonb`, snapshot(broken))
	}
	for _, tc := range []struct {
		field string
		value any
	}{
		{"timelog_id", nil}, {"timelog_id", "1"}, {"timelog_id", 0}, {"timelog_id", 1.5},
		{"assignment_id", 2}, {"assignment_id", nil}, {"work_date", nil}, {"work_date", "2026-02-30"}, {"work_date", "2026-2-03"}, {"work_date", 20261213},
		{"duration_minutes", nil}, {"duration_minutes", "1"}, {"duration_minutes", 0}, {"duration_minutes", 1441}, {"duration_minutes", 1.5},
		{"description", nil}, {"description", 12}, {"description", "\u3000"}, {"over_daily_limit_reason", 12}, {"source", "SYSTEM"},
	} {
		broken := map[string]any{}
		for k, v := range validLog {
			broken[k] = v
		}
		broken[tc.field] = tc.value
		expectState(t, db.Conn, "23514", `UPDATE task_submissions SET log_snapshot=$1::jsonb`, snapshot(broken))
	}
	exec(t, db.Conn, `UPDATE task_submissions SET review_result='REJECTED',reviewed_by_employee_id=202,reviewed_at=submitted_at,review_comment=repeat('ế',2000)`)
	// Nhiều lần nộp chưa kết luận được giữ để lưu lịch sử task bị hủy về sau.
	exec(t, db.Conn, executionSubmissionInsert+`;`+executionSubmissionInsert)
	exec(t, db.Conn, `UPDATE task_submissions SET review_result='ACCEPTED',reviewed_by_employee_id=202,reviewed_at=submitted_at,review_comment=NULL WHERE submission_id=2`)
	expectState(t, db.Conn, "23505", `UPDATE task_submissions SET review_result='ACCEPTED',reviewed_by_employee_id=202,reviewed_at=submitted_at WHERE submission_id=3`)
	exec(t, db.Conn, `INSERT INTO work_logs(assignment_id,work_date,duration_minutes,description) VALUES(1,'2026-12-13',1,'Nội dung')`)
	for _, tc := range []struct{ sql, state string }{
		{`UPDATE work_logs SET duration_minutes=0`, "23514"}, {`UPDATE work_logs SET duration_minutes=1441`, "23514"},
		{`UPDATE work_logs SET description=U&'\00a0\3000'`, "23514"}, {`UPDATE work_logs SET description=NULL`, "23502"},
		{`UPDATE work_logs SET assignment_id=999`, "23503"}, {`UPDATE work_logs SET work_date=NULL`, "23502"},
	} {
		expectState(t, db.Conn, tc.state, tc.sql)
	}
	exec(t, db.Conn, `UPDATE work_logs SET duration_minutes=1440,over_daily_limit_reason='Lý do',deleted_at=now()`)
}

func TestExecutionPreflightRefusesLegacyDriftAndDependenciesBeforeDirty(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"legacy log", `INSERT INTO work_logs(task_id,employee_id,work_date,hours_spent) VALUES(1,201,'2026-12-13',1)`},
		{"foreign submission table", `CREATE TABLE task_submissions(marker int)`},
		{"foreign submission enum", `CREATE TYPE task_submissions AS ENUM('unreviewed')`},
		{"reserved submission composite type", `CREATE TYPE task_submissions AS(marker int)`},
		{"reserved submission array type", `CREATE TYPE _task_submissions AS ENUM('UNREVIEWED')`},
		{"updated_at function drift", executionUpdatedAtDrift},
		{"execution state", `UPDATE tasks SET status='IN_PROGRESS'`},
		{"accepted timestamp", `UPDATE tasks SET accepted_at=now()`},
		{"assignee without assignment", `UPDATE tasks SET current_assignee_id=201`},
		{"first assigned without assignment", `UPDATE tasks SET first_assigned_at=now()`},
		{"assignment without current", masManualInsert},
		{"mismatched assignee", executionAssignedFixture + `UPDATE tasks SET current_assignee_id=202`},
		{"missing assignment history", executionAssignedFixture + `DELETE FROM task_status_history WHERE new_status='ASSIGNED'`},
		{"execution history", `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status) VALUES(1,101,'ASSIGNED','IN_PROGRESS')`},
		{"extra column", `ALTER TABLE work_logs ADD COLUMN unreviewed text`},
		{"different type", `ALTER TABLE work_logs ALTER COLUMN work_note TYPE varchar(500)`},
		{"default drift", `ALTER TABLE work_logs ALTER COLUMN created_at SET DEFAULT clock_timestamp()`},
		{"missing index", `DROP INDEX idx_work_logs_task`},
		{"extra index", `CREATE INDEX tex_unreviewed ON work_logs(created_at)`},
		{"extra constraint", `ALTER TABLE work_logs ADD CHECK(timelog_id>0)`},
		{"view", `CREATE VIEW tex_unreviewed AS SELECT timelog_id FROM work_logs`},
		{"SQL function", `CREATE FUNCTION tex_unreviewed() RETURNS int LANGUAGE sql AS $$ SELECT count(*)::int FROM work_logs $$`},
		{"row type", `CREATE FUNCTION tex_unreviewed() RETURNS work_logs LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$`},
		{"inbound FK", `CREATE TABLE tex_unreviewed(id int REFERENCES work_logs(timelog_id))`},
		{"trigger", `CREATE FUNCTION tex_unreviewed() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$; CREATE TRIGGER tex_unreviewed BEFORE INSERT ON work_logs FOR EACH ROW EXECUTE FUNCTION tex_unreviewed()`},
		{"RLS", `ALTER TABLE work_logs ENABLE ROW LEVEL SECURITY; CREATE POLICY tex_unreviewed ON work_logs USING(true)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m := executionLegacy(t)
			exec(t, db.Conn, tc.sql)
			before, schema := executionDataSnapshot(t, db), executionSchemaSnapshot(t, db)
			err := m.Migrate(migrations.ExecutionVersion)
			if err == nil || !strings.HasPrefix(err.Error(), "TEX:") {
				t.Fatal("preflight phải từ chối bằng lỗi rút gọn trước dirty")
			}
			head(t, m, migrations.TaskCodeVersion)
			sameJSON(t, before, executionDataSnapshot(t, db))
			sameJSON(t, schema, executionSchemaSnapshot(t, db))
		})
	}
}

func TestExecutionPreflightRefusesWrongHeadAndMetadata(t *testing.T) {
	for _, kind := range []string{"wrong head", "dirty", "missing metadata", "extra metadata row", "extra metadata column"} {
		t.Run(kind, func(t *testing.T) {
			db := authdb.NewCase(t)
			m := db.OpenMigrator(t, migrations.FS)
			target := uint(migrations.TaskCodeVersion)
			if kind == "wrong head" {
				target = migrations.MASVersion
			}
			authdb.Require(t, "dựng nguồn kiểm metadata", m.Migrate(target))
			switch kind {
			case "dirty":
				exec(t, db.Conn, `UPDATE schema_migrations SET dirty=true`)
			case "missing metadata":
				exec(t, db.Conn, `ALTER TABLE schema_migrations RENAME TO tex_hidden_metadata`)
			case "extra metadata row":
				exec(t, db.Conn, `INSERT INTO schema_migrations(version,dirty) VALUES(9,false)`)
			case "extra metadata column":
				exec(t, db.Conn, `ALTER TABLE schema_migrations ADD COLUMN unreviewed text`)
			}
			conn := db.Connect(t)
			sqlDB := stdlib.OpenDB(*conn.Config())
			defer sqlDB.Close()
			before := executionSchemaSnapshot(t, db)
			err := migrations.CheckExecution(t.Context(), sqlDB)
			if err == nil || !strings.HasPrefix(err.Error(), "TEX:") {
				t.Fatal("head/metadata không được preflight nhận")
			}
			sameJSON(t, before, executionSchemaSnapshot(t, db))
		})
	}
}

func TestExecutionDownRefusesDataExecutionAndDependencies(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"submission", executionAssignedFixture + executionSubmissionInsert},
		{"log", executionAssignedFixture + `INSERT INTO work_logs(assignment_id,work_date,duration_minutes,description) VALUES(1,'2026-12-13',1,'Nội dung')`},
		{"submit key", `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference) VALUES(101,'TEX_SUBMIT:1','synthetic-tex-key',decode(repeat('ab',32),'hex'),'{}')`},
		{"notification", `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES(101,'TASK_SUBMITTED','TASK_SUBMISSION',1,'Có kết quả công việc chờ nghiệm thu.')`},
		{"execution state", `UPDATE tasks SET status='PAUSED'`},
		{"accepted timestamp", `UPDATE tasks SET accepted_at=now()`},
		{"execution history", `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status) VALUES(1,101,'ASSIGNED','IN_PROGRESS')`},
		{"ended TEX assignment", executionAssignedFixture + `UPDATE assignments SET ended_at='2026-12-13',ended_by=101,end_reason='DONE'`},
		{"extra log column", `ALTER TABLE work_logs ADD COLUMN unreviewed text`},
		{"updated_at function drift", executionUpdatedAtDrift},
		{"external validator consumer", `CREATE TABLE tex_unreviewed(v jsonb CHECK(tex_evidence_links_valid(v)))`},
		{"restored task index name occupied", `CREATE TABLE idx_work_logs_task(marker int)`},
		{"restored employee index name occupied", `CREATE TABLE idx_work_logs_employee(marker int)`},
		{"view", `CREATE VIEW tex_unreviewed AS SELECT submission_id FROM task_submissions`},
		{"row type", `CREATE FUNCTION tex_unreviewed() RETURNS task_submissions LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$`},
		{"inbound FK", `CREATE TABLE tex_unreviewed(id int REFERENCES task_submissions(submission_id))`},
		{"extra index", `CREATE INDEX tex_unreviewed ON task_submissions(submitted_by)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m := executionLegacy(t)
			authdb.Require(t, "nâng TEX trước down", m.Migrate(migrations.ExecutionVersion))
			exec(t, db.Conn, tc.sql)
			before, schema := executionDataSnapshot(t, db), executionSchemaSnapshot(t, db)
			err := m.Steps(-1)
			if err == nil || !strings.HasPrefix(err.Error(), "TEX:") {
				t.Fatal("down phải từ chối trước dirty và giữ dữ liệu")
			}
			head(t, m, migrations.ExecutionVersion)
			sameJSON(t, before, executionDataSnapshot(t, db))
			sameJSON(t, schema, executionSchemaSnapshot(t, db))
		})
	}
}

func TestExecutionDDLFailureRollsBackAndKeepsDirtyMetadata(t *testing.T) {
	for _, direction := range []string{"up", "down"} {
		t.Run(direction, func(t *testing.T) {
			db, m := executionLegacy(t)
			exec(t, db.Conn, executionAssignedFixture)
			target := migrations.ExecutionVersion
			if direction == "down" {
				authdb.Require(t, "nâng TEX trước fault down", m.Migrate(migrations.ExecutionVersion))
				target = migrations.TaskCodeVersion
			}
			m.Close(t)
			before, schema := executionDataSnapshot(t, db), executionSchemaSnapshot(t, db)
			broken := db.OpenMigrator(t, pstFaultSource(t, "000011_task_execution."+direction+".sql", "after DDL"))
			var err error
			if direction == "up" {
				err = broken.Migrate(migrations.ExecutionVersion)
			} else {
				err = broken.Steps(-1)
			}
			if err == nil {
				t.Fatal("fault DDL phải rollback")
			}
			broken.Close(t)
			sameJSON(t, before, executionDataSnapshot(t, db))
			sameJSON(t, schema, executionSchemaSnapshot(t, db))
			assertPCADirty(t, db, target)
			retry := db.OpenMigrator(t, migrations.FS)
			var dirty migrate.ErrDirty
			if !errors.As(retry.Migrate(migrations.ExecutionVersion), &dirty) || dirty.Version != target {
				t.Fatal("dirty phải chặn retry, không force version")
			}
		})
	}
}

func TestExecutionPostPreflightGuardUnderDDL(t *testing.T) {
	for _, direction := range []string{"up", "down"} {
		for _, kind := range []string{"data", "dependency", "function drift"} {
			t.Run(direction+"/"+kind, func(t *testing.T) {
				db, m := executionLegacy(t)
				target := migrations.ExecutionVersion
				if direction == "down" {
					authdb.Require(t, "nâng TEX trước barrier down", m.Migrate(migrations.ExecutionVersion))
					target = migrations.TaskCodeVersion
				}
				m.Close(t)
				blocked := db.OpenMigrator(t, pstFaultSource(t, "000011_task_execution."+direction+".sql", "after preflight"))
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				defer cancel()
				exec(t, db.Conn, `SELECT pg_advisory_lock(638064)`)
				defer db.Conn.Exec(context.Background(), `SELECT pg_advisory_unlock(638064)`)
				result := make(chan error, 1)
				go func() {
					if direction == "up" {
						result <- blocked.Migrate(migrations.ExecutionVersion)
					} else {
						result <- blocked.Steps(-1)
					}
				}()
				// Connection observer chỉ ghi khi migrator đã qua preflight và đang chờ barrier.
				for {
					select {
					case <-result:
						t.Fatal("migration kết thúc trước barrier")
					default:
					}
					var waiting bool
					authdb.Require(t, "barrier DDL TEX", db.Conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE locktype='advisory' AND objid=638064 AND NOT granted)`).Scan(&waiting))
					if waiting {
						break
					}
					if ctx.Err() != nil {
						t.Fatal("migration không tới barrier")
					}
					runtime.Gosched()
				}
				if kind == "function drift" {
					exec(t, db.Conn, executionUpdatedAtDrift)
				} else if kind == "dependency" {
					exec(t, db.Conn, `CREATE VIEW tex_late_dependency AS SELECT timelog_id FROM work_logs`)
				} else if direction == "up" {
					exec(t, db.Conn, `INSERT INTO work_logs(task_id,employee_id,work_date,hours_spent) VALUES(1,201,'2026-12-13',1)`)
				} else {
					exec(t, db.Conn, executionAssignedFixture+executionSubmissionInsert)
				}
				before, schema := executionDataSnapshot(t, db), executionSchemaSnapshot(t, db)
				exec(t, db.Conn, `SELECT pg_advisory_unlock(638064)`)
				select {
				case err := <-result:
					if err == nil {
						t.Fatal("guard DDL phải từ chối thay đổi đến sau preflight")
					}
				case <-ctx.Done():
					t.Fatal("guard DDL không kết thúc")
				}
				blocked.Close(t)
				sameJSON(t, before, executionDataSnapshot(t, db))
				sameJSON(t, schema, executionSchemaSnapshot(t, db))
				assertPCADirty(t, db, target)
			})
		}
	}
}

func executionDataSnapshot(t *testing.T, db *authdb.Case) string {
	t.Helper()
	var projects, submissions string
	authdb.Require(t, "snapshot counter và mã task", db.Conn.QueryRow(t.Context(), `SELECT COALESCE(jsonb_agg(to_jsonb(p) ORDER BY project_id),'[]')::text FROM projects p`).Scan(&projects))
	var present bool
	authdb.Require(t, "kiểm submissions trước snapshot", db.Conn.QueryRow(t.Context(), `SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='task_submissions' AND column_name='submission_id')`).Scan(&present))
	submissions = "[]"
	if present {
		authdb.Require(t, "snapshot submissions trong bộ nhớ", db.Conn.QueryRow(t.Context(), `SELECT COALESCE(jsonb_agg(to_jsonb(s) ORDER BY submission_id),'[]')::text FROM task_submissions s`).Scan(&submissions))
	}
	return "[" + masDataSnapshot(t, db) + "," + projects + "," + submissions + "]"
}

func executionSequenceSnapshot(t *testing.T, db *authdb.Case) string {
	t.Helper()
	var result string
	authdb.Require(t, "snapshot identity cũ", db.Conn.QueryRow(t.Context(), `SELECT jsonb_agg(jsonb_build_array(sequencename,start_value,min_value,max_value,increment_by,cycle,cache_size,last_value) ORDER BY sequencename)::text FROM pg_sequences WHERE schemaname='public' AND sequencename<>'task_submissions_submission_id_seq'`).Scan(&result))
	return result
}

func executionSchemaSnapshot(t *testing.T, db *authdb.Case) string {
	t.Helper()
	var result string
	authdb.Require(t, "snapshot schema TEX", db.Conn.QueryRow(t.Context(), `SELECT jsonb_build_object(
 'relations',(SELECT jsonb_agg(jsonb_build_array(relname,relkind,relrowsecurity,relforcerowsecurity) ORDER BY relname) FROM pg_class WHERE relnamespace='public'::regnamespace AND relname<>'schema_migrations'),
 'columns',(SELECT jsonb_agg(jsonb_build_array(c.relname,a.attname,format_type(a.atttypid,a.atttypmod),a.attnotnull,a.attidentity,pg_get_expr(d.adbin,d.adrelid)) ORDER BY c.relname,a.attname) FROM pg_attribute a JOIN pg_class c ON c.oid=a.attrelid LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum WHERE c.relnamespace='public'::regnamespace AND a.attnum>0 AND NOT a.attisdropped),
 'constraints',(SELECT jsonb_agg(jsonb_build_array(conrelid::regclass::text,conname,pg_get_constraintdef(oid)) ORDER BY conrelid::regclass::text,conname) FROM pg_constraint WHERE connamespace='public'::regnamespace),
 'indexes',(SELECT jsonb_agg(jsonb_build_array(tablename,indexname,indexdef) ORDER BY tablename,indexname) FROM pg_indexes WHERE schemaname='public'),
 'triggers',(SELECT jsonb_agg(pg_get_triggerdef(t.oid) ORDER BY c.relname,t.tgname) FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid WHERE c.relnamespace='public'::regnamespace AND NOT t.tgisinternal),
 'functions',(SELECT jsonb_agg(pg_get_functiondef(oid) ORDER BY proname,oid::regprocedure::text) FROM pg_proc WHERE pronamespace='public'::regnamespace),
 'enums',(SELECT jsonb_agg(jsonb_build_array(t.typname,e.enumlabel,e.enumsortorder) ORDER BY t.typname,e.enumsortorder) FROM pg_enum e JOIN pg_type t ON t.oid=e.enumtypid WHERE t.typnamespace='public'::regnamespace))::text`).Scan(&result))
	return result
}

func assertExecutionPresent(t *testing.T, db *authdb.Case) {
	t.Helper()
	var ok bool
	authdb.Require(t, "metadata TEX head11", db.Conn.QueryRow(t.Context(), `SELECT
 to_regclass('public.task_submissions') IS NOT NULL
 AND (SELECT count(*)=8 FROM information_schema.columns WHERE table_schema='public' AND table_name='work_logs' AND column_name IN('assignment_id','work_date','duration_minutes','description','over_daily_limit_reason','deleted_at','created_at','updated_at'))
 AND NOT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='work_logs' AND column_name IN('task_id','employee_id','hours_spent','work_note','source'))
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='task_submissions'::regclass AND confrelid='assignments'::regclass AND contype='f' AND cardinality(conkey)=3 AND confdeltype='a')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='task_submissions'::regclass AND confrelid='users'::regclass AND contype='f' AND confdeltype='a')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='task_submissions'::regclass AND confrelid='employees'::regclass AND contype='f' AND confdeltype='a')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='task_submissions'::regclass AND contype='u' AND cardinality(conkey)=2)
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='work_logs'::regclass AND confrelid='assignments'::regclass AND contype='f' AND confdeltype='a')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='work_logs'::regclass AND contype='u' AND cardinality(conkey)=2)
 AND EXISTS(SELECT 1 FROM pg_indexes WHERE schemaname='public' AND tablename='work_logs' AND indexdef LIKE '%(assignment_id, work_date)%WHERE (deleted_at IS NULL)')
 AND EXISTS(SELECT 1 FROM pg_indexes WHERE schemaname='public' AND tablename='task_submissions' AND indexdef LIKE '%(task_id, submitted_at DESC, submission_id DESC)%')
 AND EXISTS(SELECT 1 FROM pg_indexes WHERE schemaname='public' AND tablename='task_submissions' AND indexdef LIKE '%(assignment_id, submitted_at DESC, submission_id DESC)%')
 AND EXISTS(SELECT 1 FROM pg_indexes WHERE schemaname='public' AND tablename='task_submissions' AND indexdef LIKE 'CREATE UNIQUE INDEX% (task_id) WHERE%ACCEPTED%')`).Scan(&ok))
	if !ok {
		t.Fatal("schema TEX thiếu cột, kiểu liên kết hoặc index đã chốt")
	}
}

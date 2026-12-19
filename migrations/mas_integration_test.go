//go:build integration

package migrations_test

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/testutil/authdb"
	"ai-staffing/migrations"
	"github.com/golang-migrate/migrate/v4"
)

func masLegacy(t *testing.T) (*authdb.Case, *authdb.Migrator) {
	t.Helper()
	db, m := pstLegacy(t)
	authdb.Require(t, "dựng mốc PST lịch sử", m.Migrate(migrations.PSTVersion))
	exec(t, db.Conn, pstProjectInsert)
	exec(t, db.Conn, pstGroupInsert)
	exec(t, db.Conn, pstTaskInsert)
	exec(t, db.Conn, `INSERT INTO task_requirements(task_id,skill_id,required_level,weight,is_mandatory)
 VALUES(1,21,'ADVANCED',3,true);
 INSERT INTO project_status_history(project_id,actor_id,old_status,new_status) VALUES(1,101,NULL,'PLANNING');
 INSERT INTO task_status_history(task_id,actor_id,old_status,new_status) VALUES(1,101,NULL,'PENDING_ASSIGNMENT');
 INSERT INTO audit_events(actor_id,entity_type,entity_id,operation) VALUES(101,'TASK',1,'TASK_SPEC_UPDATED')`)
	return db, m
}

func TestMASEmptyUpgradeAndHistoricalDownUp(t *testing.T) {
	db := authdb.NewCase(t)
	m := db.OpenMigrator(t, migrations.FS)
	authdb.Require(t, "dựng head8 rỗng", m.Migrate(migrations.PSTVersion))
	before := masSchemaSnapshot(t, db)
	authdb.Require(t, "nâng MAS rỗng", m.Migrate(migrations.MASVersion))
	head(t, m, migrations.MASVersion)
	assertMASPresent(t, db)
	if !errors.Is(m.Migrate(migrations.MASVersion), migrate.ErrNoChange) {
		t.Fatal("up head lặp phải không thay đổi")
	}
	authdb.Require(t, "down MAS rỗng", m.Steps(-1))
	head(t, m, migrations.PSTVersion)
	sameJSON(t, before, masSchemaSnapshot(t, db))
	authdb.Require(t, "up MAS lại", m.Migrate(migrations.MASVersion))
	assertMASPresent(t, db)
}

func TestMASUpgradePreservesPSTAndExistingDomains(t *testing.T) {
	db, m := masLegacy(t)
	before := masDataSnapshot(t, db)
	schema8 := masSchemaSnapshot(t, db)
	authdb.Require(t, "nâng MAS có dữ liệu PST hợp lệ", m.Migrate(migrations.MASVersion))
	head(t, m, migrations.MASVersion)
	assertMASPresent(t, db)
	sameJSON(t, before, masDataSnapshot(t, db))
	assertM2Sequence(t, db, 1, false)
	var linked bool
	authdb.Require(t, "giữ liên kết actor user khác employee", db.Conn.QueryRow(context.Background(), `SELECT
 EXISTS(SELECT 1 FROM projects p JOIN employees e ON e.employee_id=p.pm_employee_id WHERE p.project_id=1 AND e.employee_id=201 AND e.user_id=101)
 AND EXISTS(SELECT 1 FROM project_status_history WHERE project_id=1 AND actor_id=101)
 AND EXISTS(SELECT 1 FROM task_status_history WHERE task_id=1 AND actor_id=101)
 AND EXISTS(SELECT 1 FROM employee_skills WHERE employee_skill_id=31 AND employee_id=201 AND approved_by=102)`).Scan(&linked))
	if !linked {
		t.Fatal("nâng schema phải giữ liên kết và lịch sử actor")
	}
	authdb.Require(t, "down MAS giữ PST pending", m.Steps(-1))
	head(t, m, migrations.PSTVersion)
	sameJSON(t, before, masDataSnapshot(t, db))
	sameJSON(t, schema8, masSchemaSnapshot(t, db))
	authdb.Require(t, "nâng lại MAS giữ dữ liệu", m.Migrate(migrations.MASVersion))
	sameJSON(t, before, masDataSnapshot(t, db))
	assertMASPresent(t, db)
}

const masManualInsert = `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type,assigned_at)
 VALUES(1,201,202,'MANUAL','2026-12-12T08:00:00Z')`

func TestMASAssignmentConstraintsAndForeignKeys(t *testing.T) {
	db, m := masLegacy(t)
	authdb.Require(t, "nâng MAS cho ràng buộc", m.Migrate(migrations.MASVersion))
	exec(t, db.Conn, masManualInsert)
	for _, tc := range []struct{ name, sql, state string }{
		{"one open assignment per task", masManualInsert, "23505"},
		{"legacy AI removed", `UPDATE assignments SET assignment_type='AI'`, "22P02"},
		{"recommended needs run and item", `UPDATE assignments SET assignment_type='RECOMMENDED'`, "23514"},
		{"ended_at alone", `UPDATE assignments SET ended_at='2026-12-12T09:00:00Z'`, "23514"},
		{"ended_by alone", `UPDATE assignments SET ended_by=101`, "23514"},
		{"end_reason alone", `UPDATE assignments SET end_reason='Kết thúc'`, "23514"},
		{"missing reason", `UPDATE assignments SET ended_at='2026-12-12T09:00:00Z',ended_by=101`, "23514"},
		{"missing actor", `UPDATE assignments SET ended_at='2026-12-12T09:00:00Z',end_reason='Kết thúc'`, "23514"},
		{"missing time", `UPDATE assignments SET ended_by=101,end_reason='Kết thúc'`, "23514"},
		{"end before assignment", `UPDATE assignments SET ended_at='2026-12-12T07:00:00Z',ended_by=101,end_reason='Kết thúc'`, "23514"},
		{"blank end reason", `UPDATE assignments SET ended_at='2026-12-12T09:00:00Z',ended_by=101,end_reason=U&'\3000'`, "23514"},
		{"ending actor uses user ID", `UPDATE assignments SET ended_at='2026-12-12T09:00:00Z',ended_by=201,end_reason='Kết thúc'`, "23503"},
		{"adjust reason empty", `UPDATE assignments SET adjust_reason=''`, "23514"},
		{"adjust reason Unicode blank", `UPDATE assignments SET adjust_reason=U&'\00a0\3000'`, "23514"},
		{"adjust reason padding", `UPDATE assignments SET adjust_reason=' Lý do'`, "23514"},
		{"adjust reason too long", `UPDATE assignments SET adjust_reason=repeat('ế',2001)`, "23514"},
		{"employee link", `UPDATE assignments SET employee_id=101`, "23503"},
		{"assigned actor rejects user ID", `UPDATE assignments SET assigned_by_employee_id=101`, "23503"},
		{"task delete preserves assignment", `DELETE FROM tasks WHERE task_id=1`, "23503"},
	} {
		t.Run(tc.name, func(t *testing.T) { expectState(t, db.Conn, tc.state, tc.sql) })
	}
	for _, space := range []string{"", " ", "\t\n", "\u0085", "\u00a0", "\u1680", "\u2000", "\u2028", "\u202f", "\u205f", "\u3000"} {
		expectState(t, db.Conn, "23514", `UPDATE assignments SET ended_at='2026-12-12T09:00:00Z',ended_by=101,end_reason=$1`, space)
	}
	// Schema chỉ yêu cầu lý do kết thúc có nội dung; endpoint kết thúc chưa thuộc MAS.
	longReason := "\u00a0" + strings.Repeat("ế", 2001) + " "
	exec(t, db.Conn, `UPDATE assignments SET adjust_reason=repeat('ế',2000),ended_at='2026-12-12T09:00:00Z',ended_by=101,end_reason=$1`, longReason)
	var reasonKept bool
	authdb.Require(t, "giữ nguyên lý do kết thúc không có trần độ dài", db.Conn.QueryRow(context.Background(), `SELECT end_reason=$1 FROM assignments`, longReason).Scan(&reasonKept))
	if !reasonKept {
		t.Fatal("schema không được tự chuẩn hóa lý do kết thúc")
	}
	exec(t, db.Conn, masManualInsert)
	exec(t, db.Conn, `INSERT INTO tasks(task_id,project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours)
 OVERRIDING SYSTEM VALUE VALUES(2,1,1,'MAS-T2','Công việc thứ hai','Mô tả','Tiêu chí',2);
 INSERT INTO recommendation_runs(run_id,task_id,engine_version,generated_by_employee_id)
 OVERRIDING SYSTEM VALUE VALUES(1,1,'synthetic',202),(2,2,'synthetic',202);
 INSERT INTO recommendation_items(item_id,run_id,employee_id,rank_no,matching_score,skill_score,workload_score,explanation)
 OVERRIDING SYSTEM VALUE VALUES(1,1,201,1,50,50,50,'Tổng hợp'),(2,2,202,1,50,50,50,'Tổng hợp')`)
	for _, tc := range []struct{ name, sql, state string }{
		{"manual cannot reference item", `UPDATE assignments SET item_id=1,run_id=1 WHERE ended_at IS NULL`, "23514"},
		{"run belongs to task", `UPDATE assignments SET assignment_type='RECOMMENDED',run_id=2,item_id=2,employee_id=202 WHERE ended_at IS NULL`, "23503"},
		{"item belongs to run and employee", `UPDATE assignments SET assignment_type='RECOMMENDED',run_id=1,item_id=2 WHERE ended_at IS NULL`, "23503"},
		{"item employee mismatch", `UPDATE assignments SET assignment_type='RECOMMENDED',run_id=1,item_id=1,employee_id=202 WHERE ended_at IS NULL`, "23503"},
	} {
		t.Run(tc.name, func(t *testing.T) { expectState(t, db.Conn, tc.state, tc.sql) })
	}
	exec(t, db.Conn, `UPDATE assignments SET assignment_type='RECOMMENDED',run_id=1,item_id=1 WHERE ended_at IS NULL`)
	expectState(t, db.Conn, "23503", `DELETE FROM recommendation_runs WHERE run_id=1`)
	expectState(t, db.Conn, "23503", `DELETE FROM recommendation_items WHERE item_id=1`)
	exec(t, db.Conn, `INSERT INTO tasks(task_id,project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours)
 OVERRIDING SYSTEM VALUE VALUES(3,1,1,'MAS-T3','Task chỉ có lượt giao','Mô tả','Tiêu chí',1);
 INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type) VALUES(3,201,202,'MANUAL')`)
	// Task này không có requirement/history để FK khác không che hành vi cascade.
	expectState(t, db.Conn, "23503", `DELETE FROM tasks WHERE task_id=3`)
	var kept bool
	authdb.Require(t, "lượt giao giữ lại sau từ chối xóa task", db.Conn.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM assignments WHERE task_id=3)`).Scan(&kept))
	if !kept {
		t.Fatal("xóa task không được cascade lượt giao")
	}
}

func TestMASPreflightRefusesLegacyDriftAndDependenciesBeforeDirty(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"assignment", masManualInsert},
		{"membership", `INSERT INTO project_members(project_id,employee_id,join_source) VALUES(1,201,'MANUAL')`},
		{"worklog", `INSERT INTO work_logs(task_id,employee_id,work_date,hours_spent) VALUES(1,201,'2026-12-12',1)`},
		{"recommendation run", `INSERT INTO recommendation_runs(task_id,engine_version,generated_by_employee_id) VALUES(1,'synthetic',202)`},
		{"recommendation item", `INSERT INTO recommendation_runs(run_id,task_id,engine_version,generated_by_employee_id) OVERRIDING SYSTEM VALUE VALUES(1,1,'synthetic',202);
 INSERT INTO recommendation_items(run_id,employee_id,rank_no,matching_score,skill_score,workload_score,explanation) VALUES(1,201,1,50,50,50,'Tổng hợp')`},
		{"current assignee without assignment", `UPDATE tasks SET current_assignee_id=201`},
		{"first assigned without assignment", `UPDATE tasks SET first_assigned_at=clock_timestamp()`},
		{"accepted without assignment", `UPDATE tasks SET accepted_at=clock_timestamp()`},
		{"task status without assignment", `UPDATE tasks SET status='ASSIGNED'`},
		{"assignment history", `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status) VALUES(1,101,'PENDING_ASSIGNMENT','ASSIGNED')`},
		{"task notification", `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES(101,'TASK_ASSIGNED','TASK',1,'Thông báo tổng hợp')`},
		{"assignment key", `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference) VALUES(101,'MANUAL_ASSIGN:1','synthetic-mas-key',decode(repeat('ef',32),'hex'),'{}')`},
		{"assignment audit", `INSERT INTO audit_events(actor_id,entity_type,entity_id,operation) VALUES(101,'ASSIGNMENT',1,'ASSIGNMENT_CREATED')`},
		{"column", `ALTER TABLE assignments ADD COLUMN unreviewed text`},
		{"type", `ALTER TABLE assignments ALTER COLUMN note TYPE varchar(500)`},
		{"default", `ALTER TABLE assignments ALTER COLUMN assigned_at SET DEFAULT clock_timestamp()`},
		{"missing index", `DROP INDEX idx_assignments_task`},
		{"extra index", `CREATE INDEX mas_unreviewed ON assignments(assigned_at)`},
		{"extra constraint", `ALTER TABLE assignments ADD CHECK(employee_id>0)`},
		{"FK action", `ALTER TABLE assignments DROP CONSTRAINT assignments_task_id_fkey; ALTER TABLE assignments ADD CONSTRAINT assignments_task_id_fkey FOREIGN KEY(task_id) REFERENCES tasks(task_id)`},
		{"view", `CREATE VIEW mas_unreviewed AS SELECT assignment_id FROM assignments`},
		{"member view", `CREATE VIEW mas_unreviewed AS SELECT project_member_id FROM project_members`},
		{"SQL function", `CREATE FUNCTION mas_unreviewed() RETURNS int LANGUAGE sql AS $$ SELECT count(*)::int FROM assignments $$`},
		{"row type", `CREATE FUNCTION mas_unreviewed() RETURNS assignments LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$`},
		{"enum consumer", `CREATE TABLE mas_unreviewed(kind assignment_type)`},
		{"enum array", `CREATE TABLE mas_unreviewed(kinds assignment_type[])`},
		{"enum function", `CREATE FUNCTION mas_unreviewed(assignment_type) RETURNS assignment_type LANGUAGE sql IMMUTABLE AS $$ SELECT $1 $$`},
		{"inbound FK", `CREATE TABLE mas_unreviewed(id int REFERENCES assignments(assignment_id))`},
		{"trigger", `CREATE FUNCTION mas_unreviewed() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$; CREATE TRIGGER mas_unreviewed BEFORE INSERT ON assignments FOR EACH ROW EXECUTE FUNCTION mas_unreviewed()`},
		{"RLS", `ALTER TABLE assignments ENABLE ROW LEVEL SECURITY; CREATE POLICY mas_unreviewed ON assignments USING(true)`},
		{"index name collision", `CREATE INDEX uq_assignments_open_task ON employees(fullname)`},
		{"workload index name collision", `CREATE INDEX idx_tasks_workload ON employees(fullname)`},
		{"constraint index name collision", `CREATE INDEX uq_recommendation_runs_task ON employees(fullname)`},
		{"reserved relation name", `CREATE TABLE uq_assignments_task(marker integer)`},
		{"temporary enum name", `CREATE TYPE mas_assignment_type_old AS ENUM('UNREVIEWED')`},
		{"temporary enum array name", `CREATE TYPE _mas_assignment_type_old AS ENUM('UNREVIEWED')`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m := masLegacy(t)
			exec(t, db.Conn, tc.sql)
			before, schema := masDataSnapshot(t, db), masSchemaSnapshot(t, db)
			err := m.Migrate(migrations.MASVersion)
			if err == nil || !strings.HasPrefix(err.Error(), "MAS:") {
				t.Fatal("preflight phải từ chối bằng lỗi rút gọn trước dirty")
			}
			head(t, m, migrations.PSTVersion)
			sameJSON(t, before, masDataSnapshot(t, db))
			sameJSON(t, schema, masSchemaSnapshot(t, db))
		})
	}
}

func TestMASDownRefusesDataStartAndDependencies(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"assignment", masManualInsert},
		{"key", `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference) VALUES(101,'MANUAL_ASSIGN:1','synthetic-mas-key',decode(repeat('ef',32),'hex'),'{}')`},
		{"notification", `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES(101,'TASK_ASSIGNED','TASK',1,'Thông báo tổng hợp')`},
		{"project started", `UPDATE projects SET status='IN_PROGRESS'`},
		{"project Start history", `INSERT INTO project_status_history(project_id,actor_id,old_status,new_status) VALUES(1,101,'PLANNING','IN_PROGRESS')`},
		{"worklog", `INSERT INTO work_logs(task_id,employee_id,work_date,hours_spent) VALUES(1,201,'2026-12-12',1)`},
		{"recommendation", `INSERT INTO recommendation_runs(task_id,engine_version,generated_by_employee_id) VALUES(1,'synthetic',202)`},
		{"extra column", `ALTER TABLE assignments ADD COLUMN unreviewed text`},
		{"view", `CREATE VIEW mas_unreviewed AS SELECT ended_at FROM assignments`},
		{"enum consumer", `CREATE TABLE mas_unreviewed(kind assignment_type)`},
		{"inbound FK", `CREATE TABLE mas_unreviewed(id int REFERENCES assignments(assignment_id))`},
		{"member index name collision", `CREATE INDEX idx_project_members_employee ON employees(fullname)`},
		{"member identity name collision", `CREATE SEQUENCE project_members_project_member_id_seq`},
		{"reserved member index relation", `CREATE TABLE uq_project_members(marker integer)`},
		{"reserved member row type", `CREATE TYPE project_members AS ENUM('UNREVIEWED')`},
		{"reserved member array type", `CREATE TYPE _project_members AS ENUM('UNREVIEWED')`},
		{"temporary enum name", `CREATE TYPE mas_assignment_type_old AS ENUM('UNREVIEWED')`},
		{"temporary enum array name", `CREATE TYPE _mas_assignment_type_old AS ENUM('UNREVIEWED')`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m := masLegacy(t)
			authdb.Require(t, "nâng MAS", m.Migrate(migrations.MASVersion))
			exec(t, db.Conn, tc.sql)
			before, schema := masDataSnapshot(t, db), masSchemaSnapshot(t, db)
			err := m.Steps(-1)
			if err == nil || !strings.HasPrefix(err.Error(), "MAS:") {
				t.Fatal("down phải từ chối trước dirty và giữ dữ liệu")
			}
			head(t, m, migrations.MASVersion)
			sameJSON(t, before, masDataSnapshot(t, db))
			sameJSON(t, schema, masSchemaSnapshot(t, db))
		})
	}
}

func TestMASDDLFailureRollsBackAndKeepsDirtyMetadata(t *testing.T) {
	for _, direction := range []string{"up", "down"} {
		t.Run(direction, func(t *testing.T) {
			db, m := masLegacy(t)
			target := migrations.MASVersion
			if direction == "down" {
				authdb.Require(t, "nâng MAS trước fault down", m.Migrate(migrations.MASVersion))
				target = migrations.PSTVersion
			}
			m.Close(t)
			before, schema := masDataSnapshot(t, db), masSchemaSnapshot(t, db)
			broken := db.OpenMigrator(t, pstFaultSource(t, "000009_manual_assignment."+direction+".sql", "after DDL"))
			var err error
			if direction == "up" {
				err = broken.Migrate(migrations.MASVersion)
			} else {
				err = broken.Steps(-1)
			}
			if err == nil {
				t.Fatal("fault giữa DDL phải rollback")
			}
			broken.Close(t)
			sameJSON(t, before, masDataSnapshot(t, db))
			sameJSON(t, schema, masSchemaSnapshot(t, db))
			assertPCADirty(t, db, target)
			retry := db.OpenMigrator(t, migrations.FS)
			var dirty migrate.ErrDirty
			if !errors.As(retry.Migrate(migrations.MASVersion), &dirty) || dirty.Version != target {
				t.Fatal("dirty phải chặn retry, không force version")
			}
		})
	}
}

func TestMASPostPreflightGuardUnderDDL(t *testing.T) {
	for _, direction := range []string{"up", "down"} {
		for _, kind := range []string{"data", "dependency"} {
			t.Run(direction+"/"+kind, func(t *testing.T) {
				db, m := masLegacy(t)
				target := migrations.MASVersion
				if direction == "down" {
					authdb.Require(t, "nâng MAS trước guard down", m.Migrate(migrations.MASVersion))
					target = migrations.PSTVersion
				}
				m.Close(t)
				blocked := db.OpenMigrator(t, pstFaultSource(t, "000009_manual_assignment."+direction+".sql", "after preflight"))
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				defer cancel()
				exec(t, db.Conn, `SELECT pg_advisory_lock(638064)`)
				defer db.Conn.Exec(context.Background(), `SELECT pg_advisory_unlock(638064)`)
				result := make(chan error, 1)
				go func() {
					if direction == "up" {
						result <- blocked.Migrate(migrations.MASVersion)
					} else {
						result <- blocked.Steps(-1)
					}
				}()
				// Observer chỉ ghi khi connection migrate đã qua preflight và đang chờ barrier.
				for {
					select {
					case <-result:
						t.Fatal("migration kết thúc trước barrier; chưa kiểm guard DDL")
					default:
					}
					var waiting bool
					authdb.Require(t, "barrier DDL MAS", db.Conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE locktype='advisory' AND objid=638064 AND NOT granted)`).Scan(&waiting))
					if waiting {
						break
					}
					if ctx.Err() != nil {
						t.Fatal("migration không tới barrier")
					}
					runtime.Gosched()
				}
				if kind == "dependency" {
					exec(t, db.Conn, `CREATE VIEW mas_late_dependency AS SELECT assignment_id FROM assignments`)
				} else {
					exec(t, db.Conn, masManualInsert)
				}
				before, schema := masDataSnapshot(t, db), masSchemaSnapshot(t, db)
				exec(t, db.Conn, `SELECT pg_advisory_unlock(638064)`)
				select {
				case err := <-result:
					if err == nil {
						t.Fatal("guard DDL phải từ chối dữ liệu/dependency đến sau preflight")
					}
				case <-ctx.Done():
					t.Fatal("guard DDL không kết thúc")
				}
				blocked.Close(t)
				sameJSON(t, before, masDataSnapshot(t, db))
				sameJSON(t, schema, masSchemaSnapshot(t, db))
				assertPCADirty(t, db, target)
			})
		}
	}
}

func masDataSnapshot(t *testing.T, db *authdb.Case) string {
	t.Helper()
	var members bool
	authdb.Require(t, "kiểm bảng membership lịch sử", db.Conn.QueryRow(context.Background(), `SELECT to_regclass('public.project_members') IS NOT NULL`).Scan(&members))
	membership := `NULL::jsonb`
	if members {
		membership = `(SELECT jsonb_agg(to_jsonb(r) ORDER BY project_member_id) FROM project_members r)`
	}
	var result string
	authdb.Require(t, "snapshot dữ liệu MAS chỉ trong bộ nhớ", db.Conn.QueryRow(context.Background(), `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(r)-'next_task_number' ORDER BY project_id) FROM projects r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY task_group_id) FROM task_groups r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY task_id) FROM tasks r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY task_req_id) FROM task_requirements r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY assignment_id) FROM assignments r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY history_id) FROM task_status_history r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY history_id) FROM project_status_history r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY comment_id) FROM task_comments r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY timelog_id) FROM work_logs r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY run_id) FROM recommendation_runs r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY item_id) FROM recommendation_items r),`+membership+`)::text`).Scan(&result))
	return `[` + result + `,` + mskPreservedSnapshot(t, db, false) + `,` + mskRawSnapshot(t, db) + `]`
}

func masSchemaSnapshot(t *testing.T, db *authdb.Case) string {
	t.Helper()
	var result string
	authdb.Require(t, "snapshot metadata MAS", db.Conn.QueryRow(context.Background(), `WITH target AS (
 SELECT oid FROM pg_class WHERE relnamespace='public'::regnamespace AND relname IN
 ('assignments','project_members','recommendation_runs','recommendation_items','work_logs','tasks'))
 SELECT jsonb_build_object(
 'columns',(SELECT jsonb_agg(jsonb_build_array(a.attrelid::regclass::text,a.attname,format_type(a.atttypid,a.atttypmod),a.attnotnull,a.attidentity,pg_get_expr(d.adbin,d.adrelid)) ORDER BY a.attrelid::regclass::text,a.attname)
 FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum WHERE a.attrelid IN(SELECT oid FROM target) AND a.attnum>0 AND NOT a.attisdropped),
 'constraints',(SELECT jsonb_agg(jsonb_build_array(conrelid::regclass::text,conname,pg_get_constraintdef(oid)) ORDER BY conrelid::regclass::text,conname) FROM pg_constraint WHERE conrelid IN(SELECT oid FROM target)),
 'indexes',(SELECT jsonb_agg(jsonb_build_array(tablename,indexname,indexdef) ORDER BY tablename,indexname) FROM pg_indexes WHERE schemaname='public' AND tablename IN('assignments','project_members','recommendation_runs','recommendation_items','work_logs','tasks')),
 'triggers',(SELECT jsonb_agg(jsonb_build_array(tgrelid::regclass::text,tgname,pg_get_triggerdef(oid)) ORDER BY tgrelid::regclass::text,tgname) FROM pg_trigger WHERE tgrelid IN(SELECT oid FROM target) AND NOT tgisinternal),
 'enum',(SELECT jsonb_agg(enumlabel ORDER BY enumsortorder) FROM pg_enum WHERE enumtypid=to_regtype('public.assignment_type')))::text`).Scan(&result))
	return result
}

func assertMASPresent(t *testing.T, db *authdb.Case) {
	t.Helper()
	var ok bool
	authdb.Require(t, "metadata MAS schema9", db.Conn.QueryRow(context.Background(), `SELECT
 to_regclass('public.project_members') IS NULL
 AND to_regclass('public.task_submissions') IS NULL
 AND (SELECT array_agg(enumlabel::text ORDER BY enumsortorder) FROM pg_enum WHERE enumtypid=to_regtype('public.assignment_type'))=ARRAY['MANUAL','RECOMMENDED']
 AND (SELECT count(*)=6 FROM information_schema.columns WHERE table_schema='public' AND table_name='assignments' AND column_name IN('adjust_reason','run_id','item_id','ended_at','ended_by','end_reason'))
 AND NOT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='assignments' AND column_name IN('matching_score','note','recommendation_item_id'))
 AND EXISTS(SELECT 1 FROM pg_indexes WHERE schemaname='public' AND tablename='assignments' AND indexdef LIKE 'CREATE UNIQUE INDEX% (task_id) WHERE (ended_at IS NULL)')
 AND EXISTS(SELECT 1 FROM pg_indexes WHERE schemaname='public' AND tablename='tasks' AND indexdef LIKE '%(current_assignee_id, status, project_id)')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='public.assignments'::regclass AND confrelid='public.tasks'::regclass AND contype='f' AND confdeltype='a')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='public.assignments'::regclass AND confrelid='public.users'::regclass AND contype='f' AND confdeltype='a')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='public.assignments'::regclass AND confrelid='public.recommendation_runs'::regclass AND contype='f' AND cardinality(conkey)=2 AND confdeltype='a')
 AND EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='public.assignments'::regclass AND confrelid='public.recommendation_items'::regclass AND contype='f' AND cardinality(conkey)=3 AND confdeltype='a')`).Scan(&ok))
	if !ok {
		t.Fatal("schema MAS không đủ type/FK/index/column theo thiết kế")
	}
}

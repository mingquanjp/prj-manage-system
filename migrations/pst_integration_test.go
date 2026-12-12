//go:build integration

package migrations_test

import (
	"context"
	"errors"
	"io/fs"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ai-staffing/internal/testutil/authdb"
	"ai-staffing/migrations"
	"github.com/golang-migrate/migrate/v4"
)

func pstLegacy(t *testing.T) (*authdb.Case, *authdb.Migrator) {
	t.Helper()
	db, m := mskLegacy(t, true)
	authdb.Require(t, "nâng nền có auth/OAP/PCA/MSK", m.Migrate(migrations.MSKVersion))
	m.Close(t)
	exec(t, db.Conn, mskRequestInsert, "UPDATE", mskBasic, mskAdvanced)
	exec(t, db.Conn, `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference)
 VALUES(101,'SKILL_CHANGE_SUBMIT','synthetic-skill-key',decode(repeat('cd',32),'hex'),'{"request_id":1}');
 INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message)
 VALUES(101,'SKILL_CHANGE_SUBMITTED','SKILL_CHANGE_REQUEST',1,'Có đề nghị kỹ năng')`)
	return db, db.OpenMigrator(t, migrations.FS)
}

func TestPSTEmptyDownUpAndHistoricalSchema(t *testing.T) {
	db := authdb.NewCase(t)
	m := db.OpenMigrator(t, migrations.FS)
	authdb.Require(t, "nâng tới mốc MSK", m.Migrate(migrations.MSKVersion))
	before := pstSchemaSnapshot(t, db)
	authdb.Require(t, "nâng PST rỗng", m.Migrate(migrations.PSTVersion))
	head(t, m, migrations.PSTVersion)
	assertPSTPresent(t, db, true)
	assertMSKPresent(t, db, true)
	assertPCAPresent(t, db, true)
	if !errors.Is(m.Migrate(migrations.PSTVersion), migrate.ErrNoChange) {
		t.Fatal("nâng lại tới mốc PST phải không thay đổi")
	}
	authdb.Require(t, "down trên DB case D04 rỗng", m.Steps(-1))
	head(t, m, migrations.MSKVersion)
	assertPSTPresent(t, db, false)
	sameJSON(t, before, pstSchemaSnapshot(t, db))
	authdb.Require(t, "nâng PST lại", m.Migrate(migrations.PSTVersion))
	head(t, m, migrations.PSTVersion)
	assertPSTPresent(t, db, true)
}

func TestPSTUpgradePreservesExistingDomainsAndActorLinkage(t *testing.T) {
	db, m := pstLegacy(t)
	before := mskPreservedSnapshot(t, db, false)
	raw := mskRawSnapshot(t, db)
	authdb.Require(t, "nâng PST khi chỉ các miền trước có dữ liệu", m.Migrate(migrations.PSTVersion))
	head(t, m, migrations.PSTVersion)
	sameJSON(t, before, mskPreservedSnapshot(t, db, false))
	sameJSON(t, raw, mskRawSnapshot(t, db))
	assertM2Sequence(t, db, 1, false)
	exec(t, db.Conn, pstProjectInsert)
	// Actor là user 101; người chịu trách nhiệm là employee 201 của cùng tài khoản.
	exec(t, db.Conn, `INSERT INTO project_status_history(project_id,actor_id,old_status,new_status)
 VALUES(1,101,NULL,'PLANNING')`)
	expectState(t, db.Conn, "23503", `INSERT INTO project_status_history(project_id,actor_id,new_status)
 VALUES(1,201,'IN_PROGRESS')`)
	exec(t, db.Conn, pstGroupInsert)
	exec(t, db.Conn, pstTaskInsert)
	exec(t, db.Conn, `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status)
 VALUES(1,101,NULL,'PENDING_ASSIGNMENT')`)
	expectState(t, db.Conn, "23503", `INSERT INTO task_status_history(task_id,actor_id,new_status)
 VALUES(1,201,'ASSIGNED')`)
	sameJSON(t, before, mskPreservedSnapshot(t, db, false))
	sameJSON(t, raw, mskRawSnapshot(t, db))
}

const pstProjectInsert = `INSERT INTO projects(project_id,project_code,project_name,start_date,planned_end_date,
 original_start_date,original_end_date,pm_employee_id) OVERRIDING SYSTEM VALUE
 VALUES(1,'PST-1','Dự án tổng hợp','2026-12-01','2026-12-31','2026-12-01','2026-12-31',201)`

const pstGroupInsert = `INSERT INTO task_groups(task_group_id,project_id,group_name)
 OVERRIDING SYSTEM VALUE VALUES(1,1,'Nhóm tổng hợp')`

const pstTaskInsert = `INSERT INTO tasks(task_id,project_id,task_group_id,task_code,task_name,description,
 acceptance_criteria,estimate_hours) OVERRIDING SYSTEM VALUE
 VALUES(1,1,1,'PST-T1','Công việc tổng hợp','Mô tả tổng hợp','Tiêu chí tổng hợp',1.25)`

func TestPSTConstraintsDatesUnicodeAndForeignKeys(t *testing.T) {
	db, m := pstLegacy(t)
	authdb.Require(t, "nâng PST", m.Migrate(migrations.PSTVersion))
	assertPSTPresent(t, db, true)
	exec(t, db.Conn, pstProjectInsert)
	exec(t, db.Conn, pstGroupInsert)
	exec(t, db.Conn, pstTaskInsert)
	for _, tc := range []struct{ name, statement, state string }{
		{"project original required", `UPDATE projects SET original_start_date=NULL`, "23502"},
		{"project current date order", `UPDATE projects SET planned_end_date=start_date-1`, "23514"},
		{"project original date order", `UPDATE projects SET original_end_date=original_start_date-1`, "23514"},
		{"technical lead FK", `UPDATE projects SET technical_lead_employee_id=101`, "23503"},
		{"project note padding", `UPDATE projects SET note=' ghi chú'`, "23514"},
		{"project note too long", `UPDATE projects SET note=repeat('ế',5001)`, "23514"},
		{"project description too long", `UPDATE projects SET description=repeat('ế',5001)`, "23514"},
		{"task group required", `UPDATE tasks SET task_group_id=NULL`, "23502"},
		{"task current date incomplete", `UPDATE tasks SET planned_start_date='2026-12-01'`, "23514"},
		{"task current date reverse", `UPDATE tasks SET planned_start_date='2026-12-10',planned_end_date='2026-12-01'`, "23514"},
		{"task original without current", `UPDATE tasks SET original_start_date='2026-12-01',original_end_date='2026-12-02'`, "23514"},
		{"task original incomplete", `UPDATE tasks SET planned_start_date='2026-12-01',planned_end_date='2026-12-02',original_start_date='2026-12-01'`, "23514"},
		{"task original reverse", `UPDATE tasks SET planned_start_date='2026-12-01',planned_end_date='2026-12-02',original_start_date='2026-12-02',original_end_date='2026-12-01'`, "23514"},
		{"estimate zero", `UPDATE tasks SET estimate_hours=0`, "23514"},
		{"estimate negative", `UPDATE tasks SET estimate_hours=-0.01`, "23514"},
		{"description blank", `UPDATE tasks SET description=' '`, "23514"},
		{"criteria required", `UPDATE tasks SET acceptance_criteria=NULL`, "23502"},
		{"criteria blank", `UPDATE tasks SET acceptance_criteria=''`, "23514"},
		{"criteria padding", `UPDATE tasks SET acceptance_criteria='Tiêu chí '`, "23514"},
		{"criteria too long", `UPDATE tasks SET acceptance_criteria=repeat('ế',2001)`, "23514"},
		{"description too long", `UPDATE tasks SET description=repeat('ế',2001)`, "23514"},
		{"group description too long", `UPDATE task_groups SET description=repeat('ế',5001)`, "23514"},
		{"same project history state", `INSERT INTO project_status_history(project_id,actor_id,old_status,new_status) VALUES(1,101,'PLANNING','PLANNING')`, "23514"},
		{"same task history state", `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status) VALUES(1,101,'ASSIGNED','ASSIGNED')`, "23514"},
		{"project history actor required", `INSERT INTO project_status_history(project_id,new_status) VALUES(1,'PLANNING')`, "23502"},
		{"task history actor required", `INSERT INTO task_status_history(task_id,new_status) VALUES(1,'ASSIGNED')`, "23502"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expectState(t, db.Conn, tc.state, tc.statement)
		})
	}
	for _, table := range []struct {
		table, column string
		max           int
	}{
		{"projects", "project_code", 30}, {"projects", "project_name", 150},
		{"task_groups", "group_name", 150}, {"tasks", "task_code", 30}, {"tasks", "task_name", 150},
	} {
		for _, space := range []string{" ", "\t", "\n", "\u0085", "\u00a0", "\u1680", "\u2000", "\u2028", "\u202f", "\u205f", "\u3000"} {
			for _, value := range []string{space, space + "x", "x" + space} {
				expectState(t, db.Conn, "23514", `UPDATE `+table.table+` SET `+table.column+`=$1`, value)
			}
		}
		exec(t, db.Conn, `UPDATE `+table.table+` SET `+table.column+`=$1`, strings.Repeat("ế", table.max))
		expectState(t, db.Conn, "22001", `UPDATE `+table.table+` SET `+table.column+`=$1`, strings.Repeat("ế", table.max+1))
	}
	exec(t, db.Conn, `UPDATE projects SET project_code='PST-1'; UPDATE task_groups SET group_name='Nhóm tổng hợp';
 UPDATE tasks SET task_code='PST-T1';
 INSERT INTO projects(project_id,project_code,project_name,start_date,planned_end_date,original_start_date,original_end_date,pm_employee_id)
 OVERRIDING SYSTEM VALUE VALUES(2,'pst-1','Dự án khác hoa','2026-12-01','2026-12-31','2026-12-01','2026-12-31',201);
 INSERT INTO task_groups(task_group_id,project_id,group_name) OVERRIDING SYSTEM VALUE VALUES(2,2,'Nhóm tổng hợp'),(3,1,'nhóm tổng hợp');
 INSERT INTO tasks(task_id,project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours)
 OVERRIDING SYSTEM VALUE VALUES(2,1,1,'pst-t1','Task khác hoa','Mô tả','Tiêu chí',0.01)`)
	expectState(t, db.Conn, "23505", `UPDATE projects SET project_code='PST-1' WHERE project_id=2`)
	expectState(t, db.Conn, "23505", `UPDATE task_groups SET group_name='Nhóm tổng hợp' WHERE task_group_id=3`)
	expectState(t, db.Conn, "23503", `UPDATE tasks SET task_group_id=2 WHERE task_id=1`)
	exec(t, db.Conn, `UPDATE tasks SET planned_start_date='2026-12-01',planned_end_date='2026-12-02',
 original_start_date='2026-12-01',original_end_date='2026-12-02',first_assigned_at=clock_timestamp(),accepted_at=clock_timestamp()
 WHERE task_id=1;
 INSERT INTO task_requirements(task_id,skill_id,required_level,weight,is_mandatory) VALUES(1,21,'EXPERT',5,true)`)
	for _, weight := range []int{-1, 0, 6} {
		expectState(t, db.Conn, "23514", `UPDATE task_requirements SET weight=$1`, weight)
	}
	expectState(t, db.Conn, "23502", `INSERT INTO task_requirements(task_id,skill_id,required_level,is_mandatory) VALUES(1,22,'BASIC',false)`)
	expectState(t, db.Conn, "23502", `INSERT INTO task_requirements(task_id,skill_id,required_level,weight) VALUES(1,22,'BASIC',1)`)
	expectState(t, db.Conn, "23505", `INSERT INTO task_requirements(task_id,skill_id,required_level,weight,is_mandatory) VALUES(1,21,'BASIC',1,false)`)
	expectState(t, db.Conn, "23503", `DELETE FROM skills WHERE skill_id=21`)
	expectState(t, db.Conn, "23503", `DELETE FROM tasks WHERE task_id=1`)
	expectState(t, db.Conn, "23503", `DELETE FROM task_groups WHERE task_group_id=1`)
	expectState(t, db.Conn, "23503", `DELETE FROM projects WHERE project_id=1`)
	for _, status := range []string{"PAUSED", "CANCELLED"} {
		exec(t, db.Conn, `UPDATE tasks SET status=$1 WHERE task_id=1`, status)
		exec(t, db.Conn, `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status) VALUES(1,101,NULL,$1)`, status)
	}
}

func TestPSTPreflightRefusesDataDriftAndDependenciesBeforeDirty(t *testing.T) {
	for _, tc := range []struct{ name, statement string }{
		{"legacy project", `INSERT INTO projects(project_code,project_name,start_date,planned_end_date,pm_employee_id) VALUES('LEGACY','Dự án cũ','2026-01-01','2026-02-01',201)`},
		{"PST audit", `INSERT INTO audit_events(actor_id,entity_type,entity_id,operation) VALUES(101,'TASK',1,'TASK_SPEC_UPDATED')`},
		{"D04 notification", `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES(101,'TASK_ASSIGNED','TASK',1,'Thông báo tổng hợp')`},
		{"D04 key", `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference) VALUES(101,'PROJECT_CREATE','synthetic-project-key',decode(repeat('ef',32),'hex'),'{"project_id":1}')`},
		{"unexpected submissions", `CREATE TABLE task_submissions(submission_id int)`},
		{"preexisting history", `CREATE TABLE project_status_history(history_id int)`},
		{"extra column", `ALTER TABLE tasks ADD COLUMN unreviewed text`},
		{"column type", `ALTER TABLE tasks ALTER COLUMN task_name TYPE text`},
		{"column default", `ALTER TABLE tasks ALTER COLUMN task_type SET DEFAULT 'UNREVIEWED'`},
		{"missing constraint", `ALTER TABLE tasks DROP CONSTRAINT ck_tasks_estimate`},
		{"changed FK action", `ALTER TABLE task_groups DROP CONSTRAINT task_groups_project_id_fkey; ALTER TABLE task_groups ADD FOREIGN KEY(project_id) REFERENCES projects(project_id)`},
		{"extra check", `ALTER TABLE tasks ADD CHECK(estimate_hours<1000)`},
		{"extra index", `CREATE INDEX pst_dependency ON tasks(task_name)`},
		{"missing index", `DROP INDEX idx_tasks_parent`},
		{"view", `CREATE VIEW pst_dependency AS SELECT parent_task_id FROM tasks`},
		{"SQL function", `CREATE FUNCTION pst_dependency() RETURNS int LANGUAGE sql AS $$ SELECT count(*)::int FROM tasks $$`},
		{"trigger", `CREATE FUNCTION pst_dependency() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$; CREATE TRIGGER pst_dependency BEFORE UPDATE ON projects FOR EACH ROW EXECUTE FUNCTION pst_dependency()`},
		{"policy", `ALTER TABLE tasks ENABLE ROW LEVEL SECURITY; CREATE POLICY pst_dependency ON tasks USING(true)`},
		{"extra inbound FK", `CREATE TABLE pst_dependency(task_id int REFERENCES tasks(task_id))`},
		{"row type function", `CREATE FUNCTION pst_dependency() RETURNS projects LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$`},
		{"enum consumer", `CREATE TABLE pst_dependency(status task_status)`},
		{"text validator implementation", `CREATE OR REPLACE FUNCTION public.msk_text_valid(value text,max_length integer) RETURNS boolean LANGUAGE sql IMMUTABLE AS $$ SELECT true $$`},
		{"enum function signature", `CREATE FUNCTION pst_dependency(task_status) RETURNS task_status LANGUAGE sql IMMUTABLE AS $$ SELECT $1 $$`},
		{"enum array column", `CREATE TABLE pst_dependency(statuses task_status[])`},
		{"enum array function signature", `CREATE FUNCTION pst_dependency(task_status[]) RETURNS task_status[] LANGUAGE sql IMMUTABLE AS $$ SELECT $1 $$`},
		{"history sequence name collision", `CREATE SEQUENCE project_status_history_history_id_seq`},
		{"new index name collision", `CREATE INDEX idx_projects_technical_lead ON employees(fullname)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m := pstLegacy(t)
			exec(t, db.Conn, tc.statement)
			before := pstDataSnapshot(t, db)
			schema := pstSchemaSnapshot(t, db)
			if err := m.Migrate(migrations.PSTVersion); err == nil || !strings.HasPrefix(err.Error(), "PST:") {
				t.Fatal("preflight phải từ chối bằng lỗi đã rút gọn trước dirty")
			}
			head(t, m, migrations.MSKVersion)
			sameJSON(t, before, pstDataSnapshot(t, db))
			sameJSON(t, schema, pstSchemaSnapshot(t, db))
		})
	}
}

func TestPSTLegacyGraphRefusalPreservesEveryDataKind(t *testing.T) {
	db, m := pstLegacy(t)
	exec(t, db.Conn, `INSERT INTO projects(project_id,project_code,project_name,start_date,planned_end_date,pm_employee_id)
 OVERRIDING SYSTEM VALUE VALUES(1,'LEGACY','Dự án cũ','2026-01-01','2026-02-01',201);
 INSERT INTO project_members(project_id,employee_id,join_source) VALUES(1,201,'MANUAL');
 INSERT INTO task_groups(task_group_id,project_id,group_name) OVERRIDING SYSTEM VALUE VALUES(1,1,'Nhóm cũ');
 INSERT INTO tasks(task_id,project_id,task_group_id,task_code,task_name,estimate_hours)
 OVERRIDING SYSTEM VALUE VALUES(1,1,1,'T1','Task cũ',1);
 INSERT INTO task_requirements(task_id,skill_id,required_level,weight) VALUES(1,21,'ADVANCED',1.5);
 INSERT INTO recommendation_runs(run_id,task_id,engine_version,generated_by_employee_id)
 OVERRIDING SYSTEM VALUE VALUES(1,1,'synthetic',201);
 INSERT INTO recommendation_items(item_id,run_id,employee_id,rank_no,matching_score,skill_score,workload_score,explanation)
 OVERRIDING SYSTEM VALUE VALUES(1,1,201,1,50,50,50,'Giải thích cũ');
 INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type,recommendation_item_id)
 VALUES(1,201,202,'MANUAL',1);
 INSERT INTO work_logs(task_id,employee_id,work_date,hours_spent) VALUES(1,201,'2026-01-02',1);
 INSERT INTO task_comments(task_id,employee_id,content) VALUES(1,201,'Bình luận cũ');
 INSERT INTO task_status_history(task_id,changed_by_employee_id,old_status,new_status,change_source,note)
 VALUES(1,202,NULL,'ASSIGNED','MANUAL','Lịch sử cũ')`)
	before := pstDataSnapshot(t, db)
	if m.Migrate(migrations.PSTVersion) == nil {
		t.Fatal("không được tự mapping dự án legacy")
	}
	head(t, m, migrations.MSKVersion)
	sameJSON(t, before, pstDataSnapshot(t, db))
	assertPSTPresent(t, db, false)
}

func TestPSTDownRefusesDataAndUnreviewedDependency(t *testing.T) {
	for _, tc := range []struct{ name, statement string }{
		{"project", pstProjectInsert},
		{"history", pstProjectInsert + `; INSERT INTO project_status_history(project_id,actor_id,new_status) VALUES(1,101,'PLANNING')`},
		{"audit", `INSERT INTO audit_events(actor_id,entity_type,entity_id,operation) VALUES(101,'TASK_GROUP',1,'TASK_GROUP_CREATED')`},
		{"notification", `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES(101,'TASK_ASSIGNED','TASK',1,'Thông báo tổng hợp')`},
		{"key", `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference) VALUES(101,'TASK_CREATE','synthetic-task-key',decode(repeat('ef',32),'hex'),'{"task_id":1}')`},
		{"extra column", `ALTER TABLE tasks ADD COLUMN pst_unreviewed text`},
		{"extra index", `CREATE INDEX pst_dependency ON tasks(acceptance_criteria)`},
		{"view", `CREATE VIEW pst_dependency AS SELECT actor_id FROM project_status_history`},
		{"function", `CREATE FUNCTION pst_dependency() RETURNS int LANGUAGE sql AS $$ SELECT count(*)::int FROM project_status_history $$`},
		{"row type function", `CREATE FUNCTION pst_dependency() RETURNS projects LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$`},
		{"enum consumer", `CREATE TABLE pst_dependency(status task_status)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m := pstLegacy(t)
			authdb.Require(t, "nâng PST", m.Migrate(migrations.PSTVersion))
			exec(t, db.Conn, tc.statement)
			before := pstDataSnapshot(t, db)
			schema := pstSchemaSnapshot(t, db)
			if m.Steps(-1) == nil {
				t.Fatal("down không được xóa dữ liệu hoặc dependency")
			}
			head(t, m, migrations.PSTVersion)
			m.Close(t)
			sameJSON(t, before, pstDataSnapshot(t, db))
			sameJSON(t, schema, pstSchemaSnapshot(t, db))
			assertPSTPresent(t, db, true)
		})
	}
}

func TestPSTDDLFailureAndPostPreflightGuard(t *testing.T) {
	for _, stage := range []string{"after DDL", "after preflight"} {
		t.Run(stage, func(t *testing.T) {
			db, m := pstLegacy(t)
			m.Close(t)
			before := pstDataSnapshot(t, db)
			schema := pstSchemaSnapshot(t, db)
			broken := db.OpenMigrator(t, pstFaultSource(t, "000008_project_setup.up.sql", stage))
			var upErr error
			if stage == "after preflight" {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				exec(t, db.Conn, `SELECT pg_advisory_lock(638064)`)
				defer db.Conn.Exec(context.Background(), `SELECT pg_advisory_unlock(638064)`)
				result := make(chan error, 1)
				go func() { result <- broken.Migrate(migrations.PSTVersion) }()
				// Connection thứ hai chỉ ghi khi PG xác nhận preflight đã qua và DDL đang chờ.
				for {
					var waiting bool
					authdb.Require(t, "barrier DDL", db.Conn.QueryRow(ctx, `SELECT EXISTS(
 SELECT 1 FROM pg_locks WHERE locktype='advisory' AND objid=638064 AND NOT granted)`).Scan(&waiting))
					if waiting {
						break
					}
					if ctx.Err() != nil {
						t.Fatal("migration không tới barrier")
					}
					runtime.Gosched()
				}
				exec(t, db.Conn, `INSERT INTO projects(project_code,project_name,start_date,planned_end_date,pm_employee_id)
 VALUES('LATE','Dự án đến sau preflight','2026-01-01','2026-02-01',201)`)
				before = pstDataSnapshot(t, db)
				exec(t, db.Conn, `SELECT pg_advisory_unlock(638064)`)
				select {
				case upErr = <-result:
				case <-ctx.Done():
					t.Fatal("guard DDL không kết thúc")
				}
			} else {
				upErr = broken.Migrate(migrations.PSTVersion)
			}
			if upErr == nil {
				t.Fatal("fault hoặc guard phải từ chối migration")
			}
			broken.Close(t)
			sameJSON(t, before, pstDataSnapshot(t, db))
			sameJSON(t, schema, pstSchemaSnapshot(t, db))
			assertPSTPresent(t, db, false)
			assertPCADirty(t, db, migrations.PSTVersion)
			retry := db.OpenMigrator(t, migrations.FS)
			var dirty migrate.ErrDirty
			if !errors.As(retry.Migrate(migrations.PSTVersion), &dirty) || dirty.Version != migrations.PSTVersion {
				t.Fatal("DB dirty phải chặn retry, không force version")
			}
		})
	}
}

func TestPSTDownDDLFailureRollsBack(t *testing.T) {
	db, m := pstLegacy(t)
	authdb.Require(t, "nâng PST", m.Migrate(migrations.PSTVersion))
	m.Close(t)
	before := pstDataSnapshot(t, db)
	schema := pstSchemaSnapshot(t, db)
	broken := db.OpenMigrator(t, pstFaultSource(t, "000008_project_setup.down.sql", "after DDL"))
	if broken.Steps(-1) == nil {
		t.Fatal("fault down phải thất bại")
	}
	broken.Close(t)
	sameJSON(t, before, pstDataSnapshot(t, db))
	sameJSON(t, schema, pstSchemaSnapshot(t, db))
	assertPSTPresent(t, db, true)
	assertPCADirty(t, db, migrations.MSKVersion)
}

func TestPSTDownPostPreflightGuard(t *testing.T) {
	db, m := pstLegacy(t)
	authdb.Require(t, "nâng PST", m.Migrate(migrations.PSTVersion))
	m.Close(t)
	schema := pstSchemaSnapshot(t, db)
	blocked := db.OpenMigrator(t, pstFaultSource(t, "000008_project_setup.down.sql", "after preflight"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exec(t, db.Conn, `SELECT pg_advisory_lock(638064)`)
	defer db.Conn.Exec(context.Background(), `SELECT pg_advisory_unlock(638064)`)
	result := make(chan error, 1)
	go func() { result <- blocked.Steps(-1) }()
	// Dữ liệu đến sau preflight phải được guard DDL giữ lại, dù metadata đã dirty.
	for {
		var waiting bool
		authdb.Require(t, "barrier sau preflight down", db.Conn.QueryRow(ctx, `SELECT EXISTS(
 SELECT 1 FROM pg_locks WHERE locktype='advisory' AND objid=638064 AND NOT granted)`).Scan(&waiting))
		if waiting {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("down không tới barrier")
		}
		runtime.Gosched()
	}
	exec(t, db.Conn, pstProjectInsert)
	before := pstDataSnapshot(t, db)
	exec(t, db.Conn, `SELECT pg_advisory_unlock(638064)`)
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("down phải từ chối dữ liệu tới sau preflight")
		}
	case <-ctx.Done():
		t.Fatal("guard down không kết thúc")
	}
	blocked.Close(t)
	sameJSON(t, before, pstDataSnapshot(t, db))
	sameJSON(t, schema, pstSchemaSnapshot(t, db))
	assertPSTPresent(t, db, true)
	assertPCADirty(t, db, migrations.MSKVersion)
}

func pstFaultSource(t *testing.T, filename, stage string) fs.FS {
	t.Helper()
	source := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations.FS, ".")
	authdb.Require(t, "đọc nguồn migration", err)
	found := false
	for _, entry := range entries {
		content, err := fs.ReadFile(migrations.FS, entry.Name())
		authdb.Require(t, "đọc file migration", err)
		if entry.Name() == filename {
			found = true
			if stage == "after DDL" {
				if strings.Count(string(content), "COMMIT;") != 1 {
					t.Fatal("fault cần một transaction DDL")
				}
				content = []byte(strings.Replace(string(content), "COMMIT;", "SELECT 1/0;\nCOMMIT;", 1))
			} else {
				content = []byte("SELECT pg_advisory_lock(638064);\n" + string(content))
			}
		}
		source[entry.Name()] = &fstest.MapFile{Data: content}
	}
	if !found {
		t.Fatal("thiếu migration cần chèn fault")
	}
	return source
}

func pstDataSnapshot(t *testing.T, db *authdb.Case) string {
	t.Helper()
	var hasHistory bool
	authdb.Require(t, "phạm vi lịch sử dự án", db.Conn.QueryRow(context.Background(),
		`SELECT to_regclass('public.project_status_history') IS NOT NULL`).Scan(&hasHistory))
	history := `NULL::jsonb`
	if hasHistory {
		history = `(SELECT jsonb_agg(to_jsonb(r) ORDER BY history_id) FROM project_status_history r)`
	}
	var snapshot string
	authdb.Require(t, "snapshot D04 chỉ trong bộ nhớ", db.Conn.QueryRow(context.Background(), `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY project_id) FROM projects r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY project_member_id) FROM project_members r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY task_group_id) FROM task_groups r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY task_id) FROM tasks r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY task_req_id) FROM task_requirements r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY assignment_id) FROM assignments r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY history_id) FROM task_status_history r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY comment_id) FROM task_comments r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY timelog_id) FROM work_logs r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY run_id) FROM recommendation_runs r),
 (SELECT jsonb_agg(to_jsonb(r) ORDER BY item_id) FROM recommendation_items r),`+history+`)::text`).Scan(&snapshot))
	return `[` + snapshot + `,` + mskPreservedSnapshot(t, db, false) + `,` + mskRawSnapshot(t, db) + `]`
}

func pstSchemaSnapshot(t *testing.T, db *authdb.Case) string {
	t.Helper()
	var snapshot string
	authdb.Require(t, "snapshot metadata D04", db.Conn.QueryRow(context.Background(), `WITH target AS (
 SELECT oid FROM pg_class WHERE relnamespace='public'::regnamespace AND relname IN
 ('projects','task_groups','tasks','task_requirements','task_status_history','project_status_history'))
 SELECT jsonb_build_object(
 'columns',(SELECT jsonb_agg(jsonb_build_array(a.attrelid::regclass::text,a.attname,format_type(a.atttypid,a.atttypmod),
 a.attnotnull,a.attidentity,pg_get_expr(d.adbin,d.adrelid)) ORDER BY a.attrelid::regclass::text,a.attname)
 FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
 WHERE a.attrelid IN (SELECT oid FROM target) AND a.attnum>0 AND NOT a.attisdropped),
 'constraints',(SELECT jsonb_agg(jsonb_build_array(conrelid::regclass::text,conname,pg_get_constraintdef(oid)) ORDER BY conrelid::regclass::text,conname)
 FROM pg_constraint WHERE conrelid IN (SELECT oid FROM target)),
 'indexes',(SELECT jsonb_agg(jsonb_build_array(tablename,indexname,indexdef) ORDER BY tablename,indexname)
 FROM pg_indexes WHERE schemaname='public' AND tablename IN ('projects','task_groups','tasks','task_requirements','task_status_history','project_status_history')),
 'task_enum',(SELECT jsonb_agg(enumlabel ORDER BY enumsortorder) FROM pg_enum WHERE enumtypid=to_regtype('public.task_status')))::text`).Scan(&snapshot))
	return snapshot
}

func assertPSTPresent(t *testing.T, db *authdb.Case, present bool) {
	t.Helper()
	var ok bool
	if present {
		authdb.Require(t, "metadata schema PST", db.Conn.QueryRow(context.Background(), `SELECT
 to_regclass('public.project_status_history') IS NOT NULL
 AND to_regclass('public.task_submissions') IS NULL
 AND (SELECT count(*)=4 FROM information_schema.columns WHERE table_schema='public' AND table_name='projects'
 AND column_name IN ('technical_lead_employee_id','note','original_start_date','original_end_date'))
 AND (SELECT count(*)=5 FROM information_schema.columns WHERE table_schema='public' AND table_name='tasks'
 AND column_name IN ('acceptance_criteria','first_assigned_at','accepted_at','original_start_date','original_end_date'))
 AND NOT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='tasks'
 AND column_name IN ('parent_task_id','task_type','actual_hours'))
 AND (SELECT count(*)=3 FROM information_schema.columns WHERE table_schema='public' AND table_name='task_status_history'
 AND column_name IN ('actor_id','occurred_at','reason'))
 AND NOT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='task_status_history'
 AND column_name IN ('changed_by_employee_id','changed_at','note','change_source'))
 AND (SELECT data_type='smallint' AND is_nullable='NO' AND column_default IS NULL FROM information_schema.columns
 WHERE table_schema='public' AND table_name='task_requirements' AND column_name='weight')
 AND (SELECT is_nullable='NO' AND column_default IS NULL FROM information_schema.columns
 WHERE table_schema='public' AND table_name='task_requirements' AND column_name='is_mandatory')
 AND (SELECT count(*)=1 FROM pg_constraint WHERE contype='f' AND conrelid='public.tasks'::regclass
 AND confrelid='public.task_groups'::regclass AND cardinality(conkey)=2 AND confdeltype='a')
 AND (SELECT count(*)=2 FROM pg_constraint WHERE contype='f' AND conrelid IN
 ('public.project_status_history'::regclass,'public.task_status_history'::regclass) AND confrelid='public.users'::regclass AND confdeltype='a')
 AND (SELECT array_agg(enumlabel::text ORDER BY enumsortorder) FROM pg_enum WHERE enumtypid=to_regtype('public.task_status'))
 = ARRAY['PENDING_ASSIGNMENT','ASSIGNED','IN_PROGRESS','PENDING_REVIEW','DONE','CLOSED','PAUSED','CANCELLED']
 AND to_regtype('public.change_source') IS NOT NULL
 AND (SELECT count(*)=1 FROM pg_indexes WHERE schemaname='public' AND tablename='projects' AND indexdef LIKE '%(technical_lead_employee_id)')
 AND (SELECT count(*)=1 FROM pg_indexes WHERE schemaname='public' AND tablename='project_status_history' AND indexdef LIKE '%(project_id, occurred_at, history_id)')
 AND (SELECT count(*)=1 FROM pg_indexes WHERE schemaname='public' AND tablename='task_status_history' AND indexdef LIKE '%(task_id, occurred_at, history_id)')
 AND (SELECT count(*)=1 FROM pg_indexes WHERE schemaname='public' AND tablename='task_requirements' AND indexdef LIKE '%(skill_id)')`).Scan(&ok))
	} else {
		authdb.Require(t, "schema trước PST", db.Conn.QueryRow(context.Background(), `SELECT
 to_regclass('public.project_status_history') IS NULL
 AND NOT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='projects'
 AND column_name IN ('technical_lead_employee_id','note','original_start_date','original_end_date'))
 AND (SELECT count(*)=3 FROM information_schema.columns WHERE table_schema='public' AND table_name='tasks'
 AND column_name IN ('parent_task_id','task_type','actual_hours'))
 AND (SELECT count(*)=4 FROM information_schema.columns WHERE table_schema='public' AND table_name='task_status_history'
 AND column_name IN ('changed_by_employee_id','changed_at','note','change_source'))
 AND (SELECT array_agg(enumlabel::text ORDER BY enumsortorder) FROM pg_enum WHERE enumtypid=to_regtype('public.task_status'))
 = ARRAY['PENDING_ASSIGNMENT','ASSIGNED','IN_PROGRESS','PENDING_REVIEW','DONE','CLOSED']`).Scan(&ok))
	}
	if !ok {
		t.Fatalf("schema PST không khớp present=%t", present)
	}
}

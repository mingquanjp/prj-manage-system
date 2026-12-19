//go:build integration

package migrations_test

import (
	"testing"

	"ai-staffing/internal/testutil/authdb"
	"ai-staffing/migrations"
)

func TestTaskCodeMigrationEmptyDownUp(t *testing.T) {
	db := authdb.NewCase(t)
	m := db.OpenMigrator(t, migrations.FS)
	authdb.Require(t, "nguồn head9", m.Migrate(migrations.MASVersion))
	before := masSchemaSnapshot(t, db)
	authdb.Require(t, "nâng mã tự động", m.Migrate(migrations.TaskCodeVersion))
	head(t, m, migrations.TaskCodeVersion)
	authdb.Require(t, "down case rỗng", m.Steps(-1))
	sameJSON(t, before, masSchemaSnapshot(t, db))
	authdb.Require(t, "up lại", m.Migrate(migrations.TaskCodeVersion))
}

func TestTaskCodeMigrationPreservesLegacyAndReservesSuffix(t *testing.T) {
	db, m := masLegacy(t)
	authdb.Require(t, "nguồn MAS9", m.Migrate(migrations.MASVersion))
	exec(t, db.Conn, `UPDATE tasks SET task_code='PST-1-7';
 SELECT setval(pg_get_serial_sequence('tasks','task_id'),(SELECT max(task_id) FROM tasks));
 INSERT INTO tasks(project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours)
 VALUES (1,1,'PST-1-007','Mã số có zero','Nội dung','Tiêu chí',1),
 (1,1,'PST-1-99999999999999999999','Mã hậu tố dài','Nội dung','Tiêu chí',1),
 (1,1,'MÃ-CŨ','Mã lịch sử','Nội dung','Tiêu chí',1)`)
	before := masDataSnapshot(t, db)
	authdb.Require(t, "nâng có task cũ", m.Migrate(migrations.TaskCodeVersion))
	sameJSON(t, before, masDataSnapshot(t, db))
	var next int64
	authdb.Require(t, "đọc counter", db.Conn.QueryRow(t.Context(), `SELECT next_task_number FROM projects WHERE project_id=1`).Scan(&next))
	if next != 8 {
		t.Fatal("không giữ chỗ suffix cũ hoặc ép kiểu hậu tố ngoài miền")
	}
	if m.Steps(-1) == nil {
		t.Fatal("hạ schema làm mất mốc mã vẫn được nhận")
	}
	var code string
	authdb.Require(t, "đối soát rollback DDL", db.Conn.QueryRow(t.Context(), `SELECT task_code FROM tasks WHERE task_id=1`).Scan(&code))
	if code != "PST-1-7" {
		t.Fatal("down lỗi làm đổi dữ liệu")
	}
}

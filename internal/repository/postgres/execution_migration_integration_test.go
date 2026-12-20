//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"ai-staffing/internal/service/auth"
	ma "ai-staffing/internal/service/manualassignment"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
	"ai-staffing/migrations"
	"github.com/jackc/pgx/v5"
)

type executionFixture struct {
	Fixture                                                      *authdb.Fixture
	PM, Lead, Worker                                             authdb.Account
	ProjectID, GroupID, SkillID, TaskID, AssignmentID, HistoryID int
}

// executionAssignedFixture dựng PST, MAS và PM Start qua adapter thật; task còn ASSIGNED.
// version=0 dùng head hiện hành, version=10 giữ nguồn nâng cấp TEX lịch sử.
func executionAssignedFixture(t *testing.T, version uint) executionFixture {
	t.Helper()
	var f *authdb.Fixture
	if version == 0 {
		f = authdb.NewFixture(t)
	} else {
		f = authdb.NewFixtureAtVersion(t, version)
	}
	director := f.AddAccount(t, authdb.AccountOptions{Email: "tex-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "tex-pm@example.invalid"})
	lead := f.AddAccount(t, authdb.AccountOptions{Email: "tex-lead@example.invalid"})
	worker := f.AddAccount(t, authdb.AccountOptions{Email: "tex-worker@example.invalid"})
	p := projectCreate(t, projectService(t, f.DB.Conn), director.UserID, pm.EmployeeID, "TEX")
	_, err := projectService(t, f.DB.Conn).Appoint(t.Context(), ps.AppointCommand{ActorID: pm.UserID, ProjectID: p.ID, EmployeeID: lead.EmployeeID})
	authdb.Require(t, "chỉ định PTCM qua adapter PST", err)
	group, err := structureService(t, f.DB.Conn).CreateGroup(t.Context(), st.GroupCommand{ActorID: lead.UserID, ProjectID: p.ID, Changes: st.GroupValues{Name: "Nhóm thực hiện"}})
	authdb.Require(t, "tạo nhóm qua adapter PST", err)
	skill := structureSkill(t, f, "Kỹ năng TEX")
	task, err := structureService(t, f.DB.Conn).CreateTask(t.Context(), structureInput(lead.UserID, p.ID, group.ID, skill))
	authdb.Require(t, "tạo task head nguồn qua adapter PST", err)
	draft := ma.ConfirmInput{ActorID: lead.UserID, ProjectID: p.ID, Key: "11111111-1111-4111-8111-111111111111", Items: []ma.DraftItem{masConfirmDraft(t, f, lead.UserID, p.ID, task.ID, worker.EmployeeID)}}
	assigned, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), draft)
	authdb.Require(t, "xác nhận MAS thật trước nâng TEX", err)
	if len(assigned.Items) != 1 || assigned.Replayed {
		t.Fatal("fixture thiếu lần phân công mới")
	}
	_, err = masStartService(t, f.DB.Conn).Start(t.Context(), ma.StartInput{ActorID: pm.UserID, ProjectID: p.ID, ExpectedStatus: "PLANNING"})
	authdb.Require(t, "PM Start thật trước nâng TEX", err)
	var history int
	authdb.Require(t, "lịch sử MAS mới nhất", f.DB.Conn.QueryRow(t.Context(), `SELECT history_id FROM task_status_history WHERE task_id=$1 ORDER BY occurred_at DESC,history_id DESC LIMIT 1`, task.ID).Scan(&history))
	return executionFixture{Fixture: f, PM: pm, Lead: lead, Worker: worker, ProjectID: p.ID, GroupID: group.ID, SkillID: skill, TaskID: task.ID, AssignmentID: assigned.Items[0].AssignmentID, HistoryID: history}
}

// executionInProgressFixture dựng trạng thái và history cùng transaction bằng writer kiểm soát.
// Fixture đi qua PST/MAS/PM Start thật; không kiểm adapter Task Start.
func executionInProgressFixture(t *testing.T) executionFixture {
	t.Helper()
	f := executionAssignedFixture(t, 0)
	tx, err := f.Fixture.DB.Conn.Begin(t.Context())
	authdb.Require(t, "bắt đầu fixture IN_PROGRESS", err)
	defer tx.Rollback(t.Context())
	tag, err := tx.Exec(t.Context(), `UPDATE tasks SET status='IN_PROGRESS' WHERE task_id=$1 AND status='ASSIGNED' AND current_assignee_id=$2 AND EXISTS(SELECT 1 FROM assignments WHERE assignment_id=$3 AND task_id=$1 AND employee_id=$2 AND ended_at IS NULL)`, f.TaskID, f.Worker.EmployeeID, f.AssignmentID)
	authdb.Require(t, "transition fixture từ assignment MAS", err)
	if tag.RowsAffected() != 1 {
		t.Fatal("fixture IN_PROGRESS không khớp lượt giao")
	}
	authdb.Require(t, "history fixture từ actor chính chủ", tx.QueryRow(t.Context(), `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status) VALUES($1,$2,'ASSIGNED','IN_PROGRESS') RETURNING history_id`, f.TaskID, f.Worker.UserID).Scan(&f.HistoryID))
	authdb.Require(t, "commit fixture IN_PROGRESS", tx.Commit(t.Context()))
	return f
}

func TestExecutionInProgressFixtureContract(t *testing.T) {
	f := executionInProgressFixture(t)
	var valid bool
	authdb.Require(t, "đọc độc lập nguồn fixture T04", f.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT p.status='IN_PROGRESS' AND t.status='IN_PROGRESS' AND t.current_assignee_id=a.employee_id AND a.ended_at IS NULL AND h.actor_id=$5 AND h.old_status='ASSIGNED' AND h.new_status='IN_PROGRESS' AND h.history_id=(SELECT history_id FROM task_status_history WHERE task_id=t.task_id ORDER BY occurred_at DESC,history_id DESC LIMIT 1) FROM projects p JOIN tasks t USING(project_id) JOIN assignments a USING(task_id) JOIN task_status_history h USING(task_id) WHERE p.project_id=$1 AND t.task_id=$2 AND a.assignment_id=$3 AND h.history_id=$4`, f.ProjectID, f.TaskID, f.AssignmentID, f.HistoryID, f.Worker.UserID).Scan(&valid))
	if !valid {
		t.Fatal("fixture T04 thiếu trạng thái/lượt giao/history đúng nguồn")
	}
}

// Các miền cũ dùng writer fixture để kiểm bảo toàn dữ liệu, không thay bằng chứng API PCA/MSK.
func executionOldDomains(t *testing.T, x executionFixture) {
	t.Helper()
	f := x.Fixture
	now := time.Now().UTC()
	f.AddSession(t, x.Worker.UserID, auth.SessionHash{1, 2, 3}, now, now.Add(time.Hour), nil)
	var profileRequest, skillRequest int
	authdb.Require(t, "đề nghị hồ sơ tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO employee_profile_change_requests(employee_id,requested_by,before_values,proposed_values) VALUES($1,$2,'{"schema_version":1,"address":null}','{"schema_version":1,"address":"Địa chỉ tổng hợp"}') RETURNING request_id`, x.Worker.EmployeeID, x.Worker.UserID).Scan(&profileRequest))
	projectExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,approved_by,approved_at) VALUES($1,$2,'BASIC',$3,now())`, x.Worker.EmployeeID, x.SkillID, x.Lead.UserID)
	authdb.Require(t, "đề nghị kỹ năng tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO employee_skill_change_requests(employee_id,skill_id,operation,before_values,proposed_values,explanation,requested_by) VALUES($1,$2,'UPDATE','{"schema_version":1,"proficiency_level":"BASIC","years_experience":null,"note":null}','{"schema_version":1,"proficiency_level":"ADVANCED","years_experience":"4.5","note":"Ghi chú tổng hợp"}','Giải trình tổng hợp',$3) RETURNING request_id`, x.Worker.EmployeeID, x.SkillID, x.Worker.UserID).Scan(&skillRequest))
	for _, request := range []struct {
		operation, notification, resource string
		id                                int
	}{
		{"PROFILE_CHANGE_SUBMIT", "PROFILE_CHANGE_SUBMITTED", "PROFILE_CHANGE_REQUEST", profileRequest},
		{"SKILL_CHANGE_SUBMIT", "SKILL_CHANGE_SUBMITTED", "SKILL_CHANGE_REQUEST", skillRequest},
	} {
		projectExec(t, f, `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference) VALUES($1,$2,'synthetic-old-domain-key',decode(repeat('ab',32),'hex'),jsonb_build_object('request_id',$3::int))`, x.Worker.UserID, request.operation, request.id)
		projectExec(t, f, `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,$2,$3,$4,'Có đề nghị tổng hợp')`, x.Lead.UserID, request.notification, request.resource, request.id)
	}
}

type executionSequence struct {
	name            string
	last, increment int64
	called          bool
}

func TestExecutionMigrationPreservesActualPSTMASAndOldDomains(t *testing.T) {
	f := executionAssignedFixture(t, migrations.TaskCodeVersion)
	executionOldDomains(t, f)
	db := f.Fixture.DB
	// Chỉ giữ bảng có trước TEX, để việc thêm bảng mới không che mất hàng bị sửa ở miền cũ.
	rows, err := db.Conn.Query(t.Context(), `SELECT tablename FROM pg_tables WHERE schemaname='public' AND tablename NOT IN ('schema_migrations','work_logs') ORDER BY tablename`)
	authdb.Require(t, "kiểm kê bảng nguồn head10", err)
	var tables []string
	for rows.Next() {
		var table string
		authdb.Require(t, "tên bảng nguồn", rows.Scan(&table))
		tables = append(tables, table)
	}
	authdb.Require(t, "đọc hết bảng nguồn", rows.Err())
	rows.Close()
	snapshot := func(table string) string {
		t.Helper()
		var data string
		q := `SELECT COALESCE(jsonb_agg(to_jsonb(r) ORDER BY to_jsonb(r)::text),'[]'::jsonb)::text FROM ` + pgx.Identifier{"public", table}.Sanitize() + ` r`
		authdb.Require(t, "snapshot bảng tổng hợp "+table, db.Conn.QueryRow(t.Context(), q).Scan(&data))
		return data
	}
	before := make(map[string]string, len(tables))
	for _, table := range tables {
		before[table] = snapshot(table)
	}
	rows, err = db.Conn.Query(t.Context(), `SELECT sequencename,increment_by FROM pg_sequences WHERE schemaname='public' ORDER BY sequencename`)
	authdb.Require(t, "kiểm kê identity nguồn", err)
	var sequences []executionSequence
	for rows.Next() {
		var s executionSequence
		authdb.Require(t, "identity nguồn", rows.Scan(&s.name, &s.increment))
		sequences = append(sequences, s)
	}
	authdb.Require(t, "đọc hết identity nguồn", rows.Err())
	rows.Close()
	for i := range sequences {
		s := &sequences[i]
		authdb.Require(t, "giá trị identity nguồn", db.Conn.QueryRow(t.Context(), `SELECT last_value,is_called FROM `+pgx.Identifier{"public", s.name}.Sanitize()).Scan(&s.last, &s.called))
	}
	m := db.OpenMigrator(t, migrations.FS)
	authdb.Require(t, "nâng head10 có MAS và PM Start thật lên TEX", m.Migrate(migrations.ExecutionVersion))
	version, dirty, err := m.Version()
	authdb.Require(t, "metadata sau nâng TEX", err)
	if version != migrations.ExecutionVersion || dirty {
		t.Fatal("metadata TEX chưa clean head11")
	}
	for _, table := range tables {
		if snapshot(table) != before[table] {
			t.Fatalf("up TEX đổi dữ liệu bảng %s", table)
		}
	}
	// DB chỉ có các miền cũ nên down/up TEX phải giữ nguyên assignment MAS đang mở.
	authdb.Require(t, "down TEX với MAS đang mở và chưa có dữ liệu TEX", m.Migrate(migrations.TaskCodeVersion))
	for _, table := range tables {
		if snapshot(table) != before[table] {
			t.Fatalf("down TEX đổi dữ liệu bảng %s", table)
		}
	}
	authdb.Require(t, "up TEX lại sau down", m.Migrate(migrations.ExecutionVersion))
	m.Close(t)
	for _, table := range tables {
		if snapshot(table) != before[table] {
			t.Fatalf("migration TEX đổi dữ liệu bảng %s", table)
		}
	}
	for _, s := range sequences {
		var last, next int64
		var called bool
		authdb.Require(t, "identity sau nâng TEX", db.Conn.QueryRow(t.Context(), `SELECT last_value,is_called FROM `+pgx.Identifier{"public", s.name}.Sanitize()).Scan(&last, &called))
		if last != s.last || called != s.called {
			t.Fatalf("migration reset identity %s", s.name)
		}
		want := s.last
		if s.called {
			want += s.increment
		}
		authdb.Require(t, "cấp tiếp identity sau nâng TEX", db.Conn.QueryRow(t.Context(), `SELECT nextval($1::regclass)`, pgx.Identifier{"public", s.name}.Sanitize()).Scan(&next))
		if next != want {
			t.Fatalf("identity %s không cấp tiếp đúng", s.name)
		}
	}
	// Code và counter kiểm bằng adapter sau nâng, ngoài snapshot giữ nguyên mọi giá trị cũ.
	next, err := structureService(t, db.Conn).CreateTask(t.Context(), structureInput(f.Lead.UserID, f.ProjectID, f.GroupID, f.SkillID))
	authdb.Require(t, "PST tiếp tục cấp task sau TEX", err)
	if next.Code != "TEX-2" || next.ID <= f.TaskID {
		t.Fatal("mất mã/counter hoặc identity task sau nâng TEX")
	}
	var counter int64
	authdb.Require(t, "counter dự án sau cấp tiếp", db.Conn.QueryRow(t.Context(), `SELECT next_task_number FROM projects WHERE project_id=$1`, f.ProjectID).Scan(&counter))
	if counter != 3 {
		t.Fatalf("counter sau cấp tiếp phải là 3, nhận %d", counter)
	}
}

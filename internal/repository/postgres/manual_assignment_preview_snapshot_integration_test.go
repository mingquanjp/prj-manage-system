//go:build integration

package postgres_test

import (
	"testing"

	ma "ai-staffing/internal/service/manualassignment"
	"ai-staffing/internal/testutil/authdb"
)

func TestManualAssignmentPreviewSnapshotSkillsAndLoad(t *testing.T) {
	f, _, lead, project, group := structureFixture(t)
	target := f.AddAccount(t, authdb.AccountOptions{Email: "preview-snapshot@example.invalid"})
	skill := structureSkill(t, f, "Kỹ năng snapshot preview")
	task := masReadTask(t, f, lead, project, group, skill, "SNAPSHOT", true)
	reader := masReadService(t, f.DB.Conn)
	draft := masReadDraft(t, reader, lead.UserID, project, task, target.EmployeeID)
	loadTask := projectTask(t, f, project, "LOAD-SNAPSHOT", "ASSIGNED", &target.EmployeeID)
	worker := f.DB.Connect(t)
	// Connection thứ hai ghi sau khi snapshot đọc actor/project/task, trước kỹ năng và tổng tải.
	hooked := masReadService(t, catalogHookDB{db: f.DB.Conn, hook: func() {
		_, err := worker.Exec(t.Context(), `UPDATE tasks SET estimate_hours=50 WHERE task_id=$1`, loadTask)
		authdb.Require(t, "đổi tải giữa snapshot", err)
		_, err = worker.Exec(t.Context(), `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,approved_by,approved_at) VALUES($1,$2,'BASIC',$3,clock_timestamp())`, target.EmployeeID, skill, lead.UserID)
		authdb.Require(t, "thêm official giữa snapshot", err)
	}})
	in := ma.PreviewInput{ActorID: lead.UserID, ProjectID: project, Items: []ma.DraftItem{draft}}
	observed, err := hooked.Preview(t.Context(), in)
	authdb.Require(t, "preview dùng cùng snapshot", err)
	if len(observed.Items) != 1 || len(observed.Items[0].Skills) != 1 || observed.Items[0].Skills[0].OfficialLevel != nil || !observed.Items[0].RequiresOverride || len(observed.People) != 1 || observed.People[0].CurrentLoad.EstimateHours != "1.00" {
		t.Fatal("preview ghép kỹ năng hoặc tải từ snapshot mới")
	}
	current, err := reader.Candidates(t.Context(), ma.CandidateQuery{DirectoryQuery: ma.DirectoryQuery{ActorID: lead.UserID}, ProjectID: project, TaskID: task, EmployeeID: target.EmployeeID})
	authdb.Require(t, "đọc lại sau writer", err)
	if len(current.Items) != 1 || current.Items[0].Skills[0].OfficialLevel == nil || current.Items[0].Load.EstimateHours != "50.00" {
		t.Fatal("writer không lưu trên connection khác")
	}
	_, err = reader.Preview(t.Context(), in)
	masReadWant(t, err, ma.ErrStale)
}

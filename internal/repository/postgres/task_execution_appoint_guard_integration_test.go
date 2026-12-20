//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ps "ai-staffing/internal/service/projectsetup"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func TestTaskReviewAppointGuardOpenAndPastContribution(t *testing.T) {
	x := executionAssignedFixture(t, 0)
	f := x.Fixture
	s := projectService(t, f.DB.Conn)
	command := ps.AppointCommand{ActorID: x.PM.UserID, ProjectID: x.ProjectID, EmployeeID: x.Worker.EmployeeID, ExpectedEmployeeID: &x.Lead.EmployeeID}
	_, err := s.Appoint(t.Context(), command)
	projectError(t, err, ps.ErrResponsibilityConflict)
	// Lượt cũ dựng bằng writer vì chưa có chức năng giao lại; đầu ra task vẫn chưa kết thúc.
	projectExec(t, f, `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type,assigned_at,ended_at,ended_by,end_reason) VALUES($1,$2,$3,'MANUAL',clock_timestamp()-interval '1 hour',clock_timestamp(),$4,'REASSIGNED')`, x.TaskID, x.PM.EmployeeID, x.Lead.EmployeeID, x.Lead.UserID)
	command.EmployeeID = x.PM.EmployeeID
	_, err = s.Appoint(t.Context(), command)
	projectError(t, err, ps.ErrResponsibilityConflict)
	picker, err := s.Candidates(t.Context(), ps.CandidateQuery{ListQuery: ps.ListQuery{ActorID: x.PM.UserID}, ProjectID: x.ProjectID})
	authdb.Require(t, "picker loại task mở và đóng góp cũ", err)
	for _, item := range picker.Items {
		if item.EmployeeID == x.PM.EmployeeID || item.EmployeeID == x.Worker.EmployeeID {
			t.Fatal("picker mở đường chọn người có xung đột")
		}
	}
}

func TestTaskReviewAppointGuardAfterActualAccept(t *testing.T) {
	x, out := queueSubmittedFixture(t)
	f := x.Fixture
	repo, err := postgres.NewTaskDecisionRepository(f.DB.Conn, 10*time.Second)
	authdb.Require(t, "adapter nghiệm thu", err)
	review, err := te.NewDecisionService(repo)
	authdb.Require(t, "service nghiệm thu", err)
	_, err = review.Accept(t.Context(), te.AcceptInput{ActorID: x.Lead.UserID, SubmissionID: out.Receipt.SubmissionID})
	authdb.Require(t, "nghiệm thu thật trước chọn PTCM", err)
	projects := projectService(t, f.DB.Conn)
	picker, err := projects.Candidates(t.Context(), ps.CandidateQuery{ListQuery: ps.ListQuery{ActorID: x.PM.UserID}, ProjectID: x.ProjectID})
	authdb.Require(t, "picker sau DONE", err)
	found := false
	for _, item := range picker.Items {
		if item.EmployeeID == x.Worker.EmployeeID {
			found = true
		}
	}
	if !found {
		t.Fatal("lịch sử DONE vẫn bị loại khỏi picker")
	}
	appointed, err := projects.Appoint(t.Context(), ps.AppointCommand{ActorID: x.PM.UserID, ProjectID: x.ProjectID, EmployeeID: x.Worker.EmployeeID, ExpectedEmployeeID: &x.Lead.EmployeeID})
	authdb.Require(t, "chọn người từng thực hiện task DONE", err)
	if appointed.TechnicalLead == nil || appointed.TechnicalLead.EmployeeID != x.Worker.EmployeeID || catalogCount(t, f, `SELECT count(*) FROM assignments WHERE assignment_id=$1 AND ended_at IS NOT NULL AND end_reason='DONE'`, x.AssignmentID) != 1 {
		t.Fatal("chỉ định mới làm sai đóng góp cũ")
	}
}

//go:build integration

package postgres_test

import (
	"errors"
	"fmt"
	"testing"

	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func TestTaskSubmissionCurrentPermissionAndRecipient(t *testing.T) {
	for _, mode := range []string{"actor limited", "actor locked", "actor inactive", "PTCM self", "recipient inactive", "recipient locked", "recipient absent", "old project", "wrong assignment"} {
		t.Run(mode, func(t *testing.T) {
			f := executionInProgressFixture(t)
			s, _ := texSubmissionServices(t, f)
			in := texSubmitInput(f)
			var want error
			switch mode {
			case "actor limited":
				projectExec(t, f.Fixture, `UPDATE users SET must_change_password=true WHERE user_id=$1`, f.Worker.UserID)
				want = te.ErrPasswordChangeRequired
			case "actor locked":
				projectExec(t, f.Fixture, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, f.Worker.UserID)
				want = te.ErrUnauthenticated
			case "actor inactive":
				projectExec(t, f.Fixture, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, f.Worker.EmployeeID)
				want = te.ErrUnauthenticated
			case "PTCM self":
				projectExec(t, f.Fixture, `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, f.Worker.EmployeeID, f.ProjectID)
				want = te.ErrForbidden
			case "recipient inactive":
				projectExec(t, f.Fixture, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, f.Lead.EmployeeID)
			case "recipient locked":
				projectExec(t, f.Fixture, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, f.Lead.UserID)
			case "recipient absent":
				projectExec(t, f.Fixture, `UPDATE projects SET technical_lead_employee_id=NULL WHERE project_id=$1`, f.ProjectID)
				want = te.ErrReferenceConflict
			case "old project":
				projectExec(t, f.Fixture, `UPDATE projects SET status='PLANNING' WHERE project_id=$1`, f.ProjectID)
				want = te.ErrInvalidProjectState
			case "wrong assignment":
				in.ExpectedAssignmentID = 2147483647
				want = te.ErrNotFound
			}
			_, err := s.Submit(t.Context(), in)
			if want == nil {
				authdb.Require(t, "recipient không chặn", err)
			} else {
				if !errors.Is(err, want) {
					t.Fatalf("want %v got %v", want, err)
				}
				if catalogCount(t, f.Fixture, `SELECT count(*) FROM task_submissions`) != 0 {
					t.Fatal("ghi ngoài quyền")
				}
			}
		})
	}
}
func TestTaskSubmissionProjectionOwnAndReview(t *testing.T) {
	f := executionInProgressFixture(t)
	s, read := texSubmissionServices(t, f)
	out, err := s.Submit(t.Context(), texSubmitInput(f))
	authdb.Require(t, "submit", err)
	for index, roles := range [][]string{{"ADMIN"}, {"HR"}, {"DIRECTOR"}, {"ADMIN", "DIRECTOR"}} {
		a := f.Fixture.AddAccount(t, authdb.AccountOptions{Email: fmt.Sprintf("outside%d@example.invalid", index), Roles: roles})
		_, err = read.Submission(t.Context(), te.SubmissionDetailQuery{ActorID: a.UserID, SubmissionID: out.Receipt.SubmissionID})
		if !errors.Is(err, te.ErrNotFound) {
			t.Fatal(roles, err)
		}
		_, err = s.Lookup(t.Context(), te.LookupInput{ActorID: a.UserID, TaskID: f.TaskID, Key: texSubmitInput(f).Key})
		if !errors.Is(err, te.ErrNotFound) {
			t.Fatal(roles, err)
		}
	}
	// Canonical chỉ mở PTCM hiện hành; mất trách nhiệm không giữ quyền theo URL.
	newLead := f.Fixture.AddAccount(t, authdb.AccountOptions{Email: "replacement@example.invalid"})
	projectExec(t, f.Fixture, `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, newLead.EmployeeID, f.ProjectID)
	_, err = read.Submission(t.Context(), te.SubmissionDetailQuery{ActorID: f.Lead.UserID, SubmissionID: out.Receipt.SubmissionID})
	if !errors.Is(err, te.ErrNotFound) {
		t.Fatal(err)
	}
	detail, err := read.Submission(t.Context(), te.SubmissionDetailQuery{ActorID: newLead.UserID, SubmissionID: out.Receipt.SubmissionID})
	authdb.Require(t, "PTCM mới", err)
	if !detail.CanReview {
		t.Fatal("PTCM hợp lệ không được review")
	}
}

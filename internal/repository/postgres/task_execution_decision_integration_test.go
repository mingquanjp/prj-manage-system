//go:build integration

package postgres_test

import (
	"fmt"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func tex87Decisions(t *testing.T, db accountBeginner) *te.DecisionService {
	t.Helper()
	r, err := postgres.NewTaskDecisionRepository(db, 10*time.Second)
	authdb.Require(t, "adapter quyết định TEX", err)
	s, err := te.NewDecisionService(r)
	authdb.Require(t, "service quyết định TEX", err)
	return s
}
func tex87Pending(t *testing.T) (executionFixture, te.SubmitInput, te.SubmitOutcome) {
	t.Helper()
	f := executionAssignedFixture(t, 0)
	start := texFlowStart(t, f)
	in := texFlowSubmitInput(f, start)
	out, err := texFlowSubmissions(t, f.Fixture.DB.Conn).Submit(t.Context(), in)
	authdb.Require(t, "nộp sau Start thật", err)
	return f, in, out
}

func TestTaskDecisionReturnResubmitAcceptActualAdapters(t *testing.T) {
	f, in, first := tex87Pending(t)
	ctx := t.Context()
	decisions := tex87Decisions(t, f.Fixture.DB.Conn)
	read := masReadService(t, f.Fixture.DB.Conn)
	before, err := read.Personnel(ctx, ma.DetailQuery{ActorID: f.PM.UserID, EmployeeID: f.Worker.EmployeeID})
	authdb.Require(t, "tải trước nghiệm thu", err)
	returned, err := decisions.RequestChanges(ctx, te.RequestChangesInput{ActorID: f.Lead.UserID, SubmissionID: first.Receipt.SubmissionID, Reason: "\u2003Bổ sung trường hợp còn thiếu\u2003"})
	authdb.Require(t, "trả sửa thật", err)
	if returned.TaskStatus != "IN_PROGRESS" || returned.Review.Result != "REJECTED" || returned.Review.Comment == nil || *returned.Review.Comment != "Bổ sung trường hợp còn thiếu" {
		t.Fatal("trả sửa sai kết luận")
	}
	if catalogCount(t, f.Fixture, `SELECT count(*) FROM assignments WHERE assignment_id=$1 AND ended_at IS NULL`, f.AssignmentID) != 1 || catalogCount(t, f.Fixture, `SELECT count(*) FROM tasks WHERE task_id=$1 AND accepted_at IS NULL`, f.TaskID) != 1 {
		t.Fatal("trả sửa làm đóng lượt")
	}
	submit := texFlowSubmissions(t, f.Fixture.DB.Conn)
	replay, err := submit.Submit(ctx, in)
	authdb.Require(t, "replay sau trả sửa thật", err)
	requireTaskSubmissionReceipt(t, replay.Receipt, first.Receipt)
	if !replay.IdempotentReplay {
		t.Fatal("replay tạo lần nộp mới")
	}
	authdb.Require(t, "bản trạng thái sau trả sửa", f.Fixture.DB.Conn.QueryRow(ctx, `SELECT history_id FROM task_status_history WHERE task_id=$1 ORDER BY occurred_at DESC,history_id DESC LIMIT 1`, f.TaskID).Scan(&in.ExpectedStatusHistoryID))
	in.Key = "76295821-1000-4000-8000-000000000002"
	second, err := submit.Submit(ctx, in)
	authdb.Require(t, "nộp lại thật", err)
	if second.Receipt.SubmissionID == first.Receipt.SubmissionID {
		t.Fatal("nộp lại sửa lần cũ")
	}
	auditBefore := catalogCount(t, f.Fixture, `SELECT count(*) FROM audit_events`)
	accepted, err := decisions.Accept(ctx, te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: second.Receipt.SubmissionID})
	authdb.Require(t, "nghiệm thu thật", err)
	if accepted.TaskStatus != "DONE" || accepted.Review.Result != "ACCEPTED" || accepted.Review.Comment != nil || accepted.Review.ReviewedBy.EmployeeID != f.Lead.EmployeeID {
		t.Fatal("kết quả nghiệm thu sai")
	}
	var acceptedAt, endedAt, reviewedAt, historyAt time.Time
	var endedBy, current int
	var reason, projectStatus string
	authdb.Require(t, "đối chiếu transaction độc lập", f.Fixture.DB.Conn.QueryRow(ctx, `SELECT t.accepted_at,t.current_assignee_id,a.ended_at,a.ended_by,a.end_reason,s.reviewed_at,h.occurred_at,p.status::text FROM tasks t JOIN projects p ON p.project_id=t.project_id JOIN assignments a ON a.task_id=t.task_id JOIN task_submissions s ON s.submission_id=$2 JOIN task_status_history h ON h.task_id=t.task_id AND h.new_status='DONE' WHERE t.task_id=$1`, f.TaskID, second.Receipt.SubmissionID).Scan(&acceptedAt, &current, &endedAt, &endedBy, &reason, &reviewedAt, &historyAt, &projectStatus))
	if !acceptedAt.Equal(endedAt) || !acceptedAt.Equal(reviewedAt) || !acceptedAt.Equal(historyAt) || !acceptedAt.Equal(accepted.Review.ReviewedAt) || endedBy != f.Lead.UserID || current != f.Worker.EmployeeID || reason != "DONE" || projectStatus != "IN_PROGRESS" {
		t.Fatal("nghiệm thu sai thời điểm/actor hoặc thay trạng thái dự án")
	}
	after, err := read.Personnel(ctx, ma.DetailQuery{ActorID: f.PM.UserID, EmployeeID: f.Worker.EmployeeID})
	authdb.Require(t, "tải sau nghiệm thu", err)
	if before.Load.OpenTaskCount != 1 || after.Load.OpenTaskCount != 0 || after.Load.EstimateHours != "0.00" || after.Load.OpenProjectCount != 0 {
		t.Fatal("DONE chưa giảm tải qua adapter MAS")
	}
	contributions := executionReads(t, f.Fixture.DB.Conn)
	page, err := contributions.ListContributions(ctx, te.ContributionQuery{ActorID: f.Worker.UserID, TaskID: f.TaskID})
	authdb.Require(t, "đóng góp sau kết thúc thật", err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].AssignmentID != f.AssignmentID {
		t.Fatal("mất đóng góp sau DONE")
	}
	_, err = contributions.Contribution(ctx, te.ContributionDetailQuery{ActorID: f.Worker.UserID, AssignmentID: f.AssignmentID})
	authdb.Require(t, "chi tiết đóng góp sau DONE", err)
	replay, err = submit.Submit(ctx, in)
	authdb.Require(t, "replay sau nghiệm thu thật", err)
	requireTaskSubmissionReceipt(t, replay.Receipt, second.Receipt)
	if !replay.IdempotentReplay {
		t.Fatal("replay terminal không giữ flag")
	}
	_, sr := texSubmissionServices(t, f)
	for _, actor := range []int{f.Worker.UserID, f.Lead.UserID} {
		detail, e := sr.Submission(ctx, te.SubmissionDetailQuery{ActorID: actor, SubmissionID: first.Receipt.SubmissionID})
		authdb.Require(t, "lần trả sửa vẫn chỉ đọc", e)
		if detail.Review == nil || detail.Review.Result != "REJECTED" || detail.CanReview || len(detail.LogSnapshot.Logs) != 0 {
			t.Fatal("lịch sử cũ bị đổi hoặc nhật ký giả")
		}
	}
	_, err = decisions.RequestChanges(ctx, te.RequestChangesInput{ActorID: f.Lead.UserID, SubmissionID: second.Receipt.SubmissionID, Reason: "Lệnh từ tab cũ"})
	structureError(t, err, te.ErrAlreadyReviewed)
	projectExec(t, f.Fixture, `UPDATE projects SET status='PLANNING' WHERE project_id=$1`, f.ProjectID)
	_, err = decisions.Accept(ctx, te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: second.Receipt.SubmissionID})
	structureError(t, err, te.ErrAlreadyReviewed)
	if catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE notification_type='TASK_CHANGES_REQUESTED' AND recipient_id=$1 AND resource_id=$2`, f.Worker.UserID, first.Receipt.SubmissionID) != 1 || catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE notification_type='TASK_ACCEPTED' AND recipient_id=$1 AND resource_id=$2`, f.Worker.UserID, second.Receipt.SubmissionID) != 1 || catalogCount(t, f.Fixture, `SELECT count(*) FROM audit_events`) != auditBefore || catalogCount(t, f.Fixture, `SELECT count(*) FROM work_logs`) != 0 {
		t.Fatal("nhân thông báo, audit hoặc giờ giả")
	}
}

func TestTaskDecisionPermissionAndStale(t *testing.T) {
	for _, mode := range []string{"PM", "ADMIN", "HR", "DIRECTOR", "combined", "actor limited", "actor locked", "actor inactive", "self current", "self old", "project planning", "stale state", "stale assignment", "missing"} {
		t.Run(mode, func(t *testing.T) {
			f, _, pending := tex87Pending(t)
			actor := f.Lead.UserID
			want := te.ErrNotFound
			switch mode {
			case "PM":
				actor = f.PM.UserID
			case "ADMIN", "HR", "DIRECTOR", "combined":
				roles := []string{mode}
				if mode == "combined" {
					roles = []string{"ADMIN", "HR", "DIRECTOR"}
				}
				actor = f.Fixture.AddAccount(t, authdb.AccountOptions{Email: fmt.Sprintf("outside-%s@example.invalid", mode), Roles: roles}).UserID
			case "actor limited":
				projectExec(t, f.Fixture, `UPDATE users SET must_change_password=true WHERE user_id=$1`, actor)
				want = te.ErrPasswordChangeRequired
			case "actor locked":
				projectExec(t, f.Fixture, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, actor)
				want = te.ErrUnauthenticated
			case "actor inactive":
				projectExec(t, f.Fixture, `UPDATE employees SET employment_status='INACTIVE' WHERE user_id=$1`, actor)
				want = te.ErrUnauthenticated
			case "self current":
				actor = f.Worker.UserID
				projectExec(t, f.Fixture, `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, f.Worker.EmployeeID, f.ProjectID)
				want = te.ErrForbidden
			case "self old":
				// Lượt cũ chỉ là fixture để kiểm mọi đóng góp, không chứng minh chức năng giao lại.
				projectExec(t, f.Fixture, `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type,assigned_at,ended_at,ended_by,end_reason) VALUES($1,$2,$3,'MANUAL',clock_timestamp(),clock_timestamp(),$4,'Đã bàn giao')`, f.TaskID, f.Lead.EmployeeID, f.PM.EmployeeID, f.PM.UserID)
				want = te.ErrForbidden
			case "project planning":
				projectExec(t, f.Fixture, `UPDATE projects SET status='PLANNING' WHERE project_id=$1`, f.ProjectID)
				want = te.ErrInvalidProjectState
			case "stale state":
				projectExec(t, f.Fixture, `UPDATE tasks SET status='PAUSED' WHERE task_id=$1`, f.TaskID)
				want = te.ErrStaleSubmission
			case "stale assignment":
				projectExec(t, f.Fixture, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$2,end_reason='Fixture kết thúc' WHERE assignment_id=$1`, f.AssignmentID, f.Lead.UserID)
				want = te.ErrStaleSubmission
			case "missing":
				pending.Receipt.SubmissionID = 2147483647
			}
			s := tex87Decisions(t, f.Fixture.DB.Conn)
			_, err := s.Accept(t.Context(), te.AcceptInput{ActorID: actor, SubmissionID: pending.Receipt.SubmissionID})
			structureError(t, err, want)
			_, err = s.RequestChanges(t.Context(), te.RequestChangesInput{ActorID: actor, SubmissionID: pending.Receipt.SubmissionID, Reason: "Bổ sung tiêu chí"})
			structureError(t, err, want)
			if catalogCount(t, f.Fixture, `SELECT count(*) FROM task_submissions WHERE review_result IS NOT NULL`) != 0 || catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE notification_type IN('TASK_ACCEPTED','TASK_CHANGES_REQUESTED')`) != 0 {
				t.Fatal("quyết định ngoài quyền hoặc stale vẫn ghi")
			}
		})
	}
}

func TestTaskDecisionRecipientStatusDoesNotBlock(t *testing.T) {
	for _, accept := range []bool{true, false} {
		for _, state := range []string{"locked", "limited", "inactive"} {
			t.Run(fmt.Sprintf("%t-%s", accept, state), func(t *testing.T) {
				f, _, out := tex87Pending(t)
				switch state {
				case "locked":
					projectExec(t, f.Fixture, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, f.Worker.UserID)
				case "limited":
					projectExec(t, f.Fixture, `UPDATE users SET must_change_password=true WHERE user_id=$1`, f.Worker.UserID)
				case "inactive":
					projectExec(t, f.Fixture, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, f.Worker.EmployeeID)
				}
				s := tex87Decisions(t, f.Fixture.DB.Conn)
				var err error
				if accept {
					_, err = s.Accept(t.Context(), te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: out.Receipt.SubmissionID})
				} else {
					_, err = s.RequestChanges(t.Context(), te.RequestChangesInput{ActorID: f.Lead.UserID, SubmissionID: out.Receipt.SubmissionID, Reason: "Bổ sung đầu ra"})
				}
				authdb.Require(t, "quyền actor không phụ thuộc trạng thái người nhận", err)
				if catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND notification_type IN('TASK_ACCEPTED','TASK_CHANGES_REQUESTED')`, f.Worker.UserID) != 1 {
					t.Fatal("mất thông báo người nhận")
				}
			})
		}
	}
}

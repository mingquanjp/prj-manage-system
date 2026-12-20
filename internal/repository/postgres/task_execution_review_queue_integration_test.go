//go:build integration

package postgres_test

import (
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func executionReviewQueue(t *testing.T, db accountBeginner) *te.ReviewQueueService {
	t.Helper()
	r, err := postgres.NewTaskReviewQueueRepository(db, 10*time.Second)
	authdb.Require(t, "adapter hàng chờ", err)
	s, err := te.NewReviewQueueService(r)
	authdb.Require(t, "service hàng chờ", err)
	return s
}
func queueSubmittedFixture(t *testing.T) (executionFixture, te.SubmitOutcome) {
	t.Helper()
	x := executionAssignedFixture(t, 0)
	started, err := executionTransitions(t, x.Fixture.DB.Conn).Start(t.Context(), executionInput(x))
	authdb.Require(t, "Start thật trước hàng chờ", err)
	x.HistoryID = started.StatusHistoryID
	submit, _ := texSubmissionServices(t, x)
	out, err := submit.Submit(t.Context(), texSubmitInput(x))
	authdb.Require(t, "Submit thật trước hàng chờ", err)
	return x, out
}
func TestTaskReviewQueueFiltersAndPermissions(t *testing.T) {
	x, out := queueSubmittedFixture(t)
	f := x.Fixture
	s := executionReviewQueue(t, f.DB.Conn)
	projectExec(t, f, `UPDATE tasks SET task_name='Đầu ra %_\\ tham chiếu' WHERE task_id=$1`, x.TaskID)
	q := te.ReviewQueueQuery{ActorID: x.Lead.UserID, ProjectID: x.ProjectID, Query: "\u2003%_\\\u2003", TaskID: x.TaskID}
	page, err := s.ListReviews(t.Context(), q)
	authdb.Require(t, "tìm literal hàng chờ", err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].SubmissionID != out.Receipt.SubmissionID || page.Items[0].SubmittedBy.EmployeeID != x.Worker.EmployeeID || page.Items[0].AssignmentID != x.AssignmentID {
		t.Fatal("projection hàng chờ không đúng")
	}
	q.Page = 2
	page, err = s.ListReviews(t.Context(), q)
	authdb.Require(t, "trang rỗng", err)
	if page.Total != 1 || page.Items == nil || len(page.Items) != 0 {
		t.Fatal(page)
	}
	q.Page = 1
	q.Query = "Không có"
	page, err = s.ListReviews(t.Context(), q)
	authdb.Require(t, "tìm không khớp", err)
	if page.Total != 0 {
		t.Fatal(page)
	}
	q.Query = ""
	q.TaskID = 2147483647
	page, err = s.ListReviews(t.Context(), q)
	authdb.Require(t, "task không thuộc hàng chờ", err)
	if page.Total != 0 {
		t.Fatal(page)
	}
	q.TaskID = 0
	for _, actor := range []int{x.Worker.UserID, x.PM.UserID, f.AddAccount(t, authdb.AccountOptions{Email: "queue-admin@example.invalid", Roles: []string{"ADMIN", "DIRECTOR", "HR"}}).UserID} {
		q.ActorID = actor
		_, err = s.ListReviews(t.Context(), q)
		structureError(t, err, te.ErrNotFound)
	}
	q.ActorID = x.Lead.UserID
	projectExec(t, f, `UPDATE projects SET status='PLANNING' WHERE project_id=$1`, x.ProjectID)
	_, err = s.ListReviews(t.Context(), q)
	structureError(t, err, te.ErrInvalidProjectState)
	q.ActorID = x.PM.UserID
	_, err = s.ListReviews(t.Context(), q)
	structureError(t, err, te.ErrNotFound)
	projectExec(t, f, `UPDATE projects SET status='IN_PROGRESS' WHERE project_id=$1`, x.ProjectID)
	q.ActorID = x.Lead.UserID
	projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, q.ActorID)
	_, err = s.ListReviews(t.Context(), q)
	structureError(t, err, te.ErrPasswordChangeRequired)
	projectExec(t, f, `UPDATE users SET must_change_password=false,status='LOCKED' WHERE user_id=$1`, q.ActorID)
	_, err = s.ListReviews(t.Context(), q)
	structureError(t, err, te.ErrUnauthenticated)
}
func TestTaskReviewQueueSnapshot(t *testing.T) {
	x, out := queueSubmittedFixture(t)
	f := x.Fixture
	writer := f.DB.Connect(t)
	changed := false
	db := catalogHookDB{db: f.DB.Conn, afterRow: func(sql string) {
		if !changed && strings.Contains(sql, "SELECT count(*)") {
			changed = true
			tx, err := writer.Begin(t.Context())
			authdb.Require(t, "writer sau count", err)
			defer tx.Rollback(t.Context())
			// Writer cô lập thay đổi tập hàng chờ và quyền giữa count/items; không kiểm adapter trả sửa.
			_, err = tx.Exec(t.Context(), `UPDATE task_submissions SET review_result='REJECTED',reviewed_by_employee_id=$1,reviewed_at=clock_timestamp(),review_comment='Bổ sung tiêu chí' WHERE submission_id=$2`, x.Lead.EmployeeID, out.Receipt.SubmissionID)
			authdb.Require(t, "fixture kết luận", err)
			_, err = tx.Exec(t.Context(), `UPDATE tasks SET status='IN_PROGRESS' WHERE task_id=$1`, x.TaskID)
			authdb.Require(t, "fixture trả task", err)
			_, err = tx.Exec(t.Context(), `UPDATE users SET must_change_password=true WHERE user_id=$1`, x.Lead.UserID)
			authdb.Require(t, "đổi cờ trong writer", err)
			authdb.Require(t, "commit writer", tx.Commit(t.Context()))
		}
	}}
	q := te.ReviewQueueQuery{ActorID: x.Lead.UserID, ProjectID: x.ProjectID}
	page, err := executionReviewQueue(t, db).ListReviews(t.Context(), q)
	authdb.Require(t, "hàng chờ snapshot trước writer", err)
	if !changed || page.Total != 1 || len(page.Items) != 1 || page.Items[0].SubmissionID != out.Receipt.SubmissionID {
		t.Fatal("trộn snapshot quyền/count/items")
	}
	_, err = executionReviewQueue(t, f.DB.Conn).ListReviews(t.Context(), q)
	structureError(t, err, te.ErrPasswordChangeRequired)
	projectExec(t, f, `UPDATE users SET must_change_password=false WHERE user_id=$1`, x.Lead.UserID)
	page, err = executionReviewQueue(t, f.DB.Conn).ListReviews(t.Context(), q)
	authdb.Require(t, "snapshot sau writer", err)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatal("lần đã kết luận còn trong hàng chờ")
	}
}

func TestTaskReviewQueueOrderingAndCurrentAssignment(t *testing.T) {
	x, first := queueSubmittedFixture(t)
	f := x.Fixture
	task, err := structureService(t, f.DB.Conn).CreateTask(t.Context(), structureInput(x.Lead.UserID, x.ProjectID, x.GroupID, x.SkillID))
	authdb.Require(t, "task thứ hai PST", err)
	assigned, err := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), ma.ConfirmInput{ActorID: x.Lead.UserID, ProjectID: x.ProjectID, Key: "22222222-2222-4222-8222-222222222222", Items: []ma.DraftItem{masConfirmDraft(t, f, x.Lead.UserID, x.ProjectID, task.ID, x.Worker.EmployeeID)}})
	authdb.Require(t, "giao task thứ hai thật", err)
	detail, err := executionReads(t, f.DB.Conn).Execution(t.Context(), te.OwnTaskQuery{ActorID: x.Worker.UserID, TaskID: task.ID})
	authdb.Require(t, "bản đọc task thứ hai", err)
	started, err := executionTransitions(t, f.DB.Conn).Start(t.Context(), te.TransitionInput{ActorID: x.Worker.UserID, TaskID: task.ID, ExpectedState: te.ExpectedState{ExpectedAssignmentID: assigned.Items[0].AssignmentID, ExpectedStatusHistoryID: detail.LastStatusHistoryID}})
	authdb.Require(t, "Start task thứ hai", err)
	submit, _ := texSubmissionServices(t, x)
	input := texSubmitInput(x)
	input.TaskID = task.ID
	input.ExpectedAssignmentID = assigned.Items[0].AssignmentID
	input.ExpectedStatusHistoryID = started.StatusHistoryID
	second, err := submit.Submit(t.Context(), input)
	authdb.Require(t, "Submit task thứ hai", err)
	// Cố định cùng timestamp để chứng minh ID là khóa sắp xếp phụ, không phụ thuộc đồng hồ.
	projectExec(t, f, `UPDATE task_submissions SET submitted_at=$1 WHERE submission_id=$2`, first.Receipt.SubmittedAt, second.Receipt.SubmissionID)
	q := te.ReviewQueueQuery{ActorID: x.Lead.UserID, ProjectID: x.ProjectID, PageSize: 1}
	page, err := executionReviewQueue(t, f.DB.Conn).ListReviews(t.Context(), q)
	authdb.Require(t, "trang đầu cùng timestamp", err)
	if page.Total != 2 || len(page.Items) != 1 || page.Items[0].SubmissionID != first.Receipt.SubmissionID {
		t.Fatal("thứ tự đầu sai")
	}
	q.Page = 2
	page, err = executionReviewQueue(t, f.DB.Conn).ListReviews(t.Context(), q)
	authdb.Require(t, "trang hai cùng timestamp", err)
	if page.Total != 2 || len(page.Items) != 1 || page.Items[0].SubmissionID != second.Receipt.SubmissionID {
		t.Fatal("thứ tự sau sai")
	}
	// Writer tạo lần nộp không còn thuộc lượt mở; chỉ kiểm điều kiện hàng chờ.
	projectExec(t, f, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$2,end_reason='REASSIGNED' WHERE assignment_id=$1`, x.AssignmentID, x.Lead.UserID)
	q.Page = 1
	page, err = executionReviewQueue(t, f.DB.Conn).ListReviews(t.Context(), q)
	authdb.Require(t, "loại lượt đã kết thúc", err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].TaskID != task.ID {
		t.Fatal("hàng chờ chứa lượt đã kết thúc")
	}
	projectExec(t, f, `UPDATE tasks SET current_assignee_id=$2 WHERE task_id=$1`, task.ID, x.PM.EmployeeID)
	page, err = executionReviewQueue(t, f.DB.Conn).ListReviews(t.Context(), q)
	authdb.Require(t, "loại lượt lệch người hiện hành", err)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatal("hàng chờ chứa lượt lệch current assignee")
	}
}

//go:build integration

package postgres_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func texSubmissionServices(t *testing.T, f executionFixture) (*te.SubmissionService, *te.SubmissionReadService) {
	t.Helper()
	r, err := postgres.NewTaskSubmissionRepository(f.Fixture.DB.Conn, 5*time.Second)
	authdb.Require(t, "repository nộp", err)
	s, err := te.NewSubmissionService(r)
	authdb.Require(t, "service nộp", err)
	read, err := te.NewSubmissionReadService(r)
	authdb.Require(t, "service đọc", err)
	return s, read
}
func texSubmitInput(f executionFixture) te.SubmitInput {
	return te.SubmitInput{ActorID: f.Worker.UserID, TaskID: f.TaskID, ExpectedAssignmentID: f.AssignmentID, ExpectedStatusHistoryID: f.HistoryID, Key: "11111111-1111-4111-8111-111111111111", ResultSummary: " Kết quả tổng hợp ", EvidenceLinks: []string{" https://example.invalid/pr/1 "}}
}

func requireTaskSubmissionReceipt(t *testing.T, got, want te.Receipt) {
	t.Helper()
	// PG và JSON có thể giữ Location khác nhau cho cùng thời điểm.
	if got.SubmissionID != want.SubmissionID || got.TaskID != want.TaskID || got.AssignmentID != want.AssignmentID || !got.SubmittedAt.Equal(want.SubmittedAt) {
		t.Fatal("Biên nhận không giữ nguyên định danh hoặc thời điểm nộp")
	}
}

func TestTaskSubmissionPersistenceReplayAndRead(t *testing.T) {
	f := executionInProgressFixture(t)
	s, read := texSubmissionServices(t, f)
	in := texSubmitInput(f)
	_, err := s.Lookup(t.Context(), te.LookupInput{ActorID: in.ActorID, TaskID: in.TaskID, Key: in.Key})
	if !errors.Is(err, te.ErrResultNotFound) {
		t.Fatal(err)
	}
	// Recipient không phải actor; cờ hạn chế của người nhận không làm mất đầu ra hợp lệ.
	projectExec(t, f.Fixture, `UPDATE users SET must_change_password=true WHERE user_id=$1`, f.Lead.UserID)
	out, err := s.Submit(t.Context(), in)
	authdb.Require(t, "nộp thật", err)
	if out.IdempotentReplay || out.Receipt.SubmissionID == 0 {
		t.Fatal(out)
	}
	replay, err := s.Submit(t.Context(), in)
	authdb.Require(t, "replay", err)
	if !replay.IdempotentReplay {
		t.Fatal(replay)
	}
	requireTaskSubmissionReceipt(t, replay.Receipt, out.Receipt)
	receipt, err := s.Lookup(t.Context(), te.LookupInput{ActorID: in.ActorID, TaskID: in.TaskID, Key: in.Key})
	authdb.Require(t, "lookup sau commit", err)
	requireTaskSubmissionReceipt(t, receipt, out.Receipt)
	conflict := in
	conflict.ResultSummary = "Nội dung khác"
	_, err = s.Submit(t.Context(), conflict)
	if !errors.Is(err, te.ErrKeyReused) {
		t.Fatal(err)
	}
	pending := in
	pending.Key = "22222222-2222-4222-8222-222222222222"
	_, err = s.Submit(t.Context(), pending)
	if !errors.Is(err, te.ErrStaleTask) {
		t.Fatalf("expected stale before state: %v", err)
	}
	authdb.Require(t, "history mới", f.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT history_id FROM task_status_history WHERE task_id=$1 ORDER BY occurred_at DESC,history_id DESC LIMIT 1`, f.TaskID).Scan(&pending.ExpectedStatusHistoryID))
	_, err = s.Submit(t.Context(), pending)
	if !errors.Is(err, te.ErrInvalidTaskState) {
		t.Fatalf("pending với token mới: %v", err)
	}
	detail, err := read.Submission(t.Context(), te.SubmissionDetailQuery{ActorID: in.ActorID, SubmissionID: receipt.SubmissionID})
	authdb.Require(t, "chi tiết own", err)
	if detail.ResultSummary != "Kết quả tổng hợp" || detail.LogSnapshot.SchemaVersion != 2 || detail.LogSnapshot.Logs == nil || len(detail.LogSnapshot.Logs) != 0 || detail.CanReview {
		t.Fatal(detail)
	}
	page, err := read.ListSubmissions(t.Context(), te.SubmissionQuery{ActorID: in.ActorID, TaskID: in.TaskID})
	authdb.Require(t, "lịch sử", err)
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatal(page)
	}
	for _, actor := range []int{f.PM.UserID} {
		_, err = read.Submission(t.Context(), te.SubmissionDetailQuery{ActorID: actor, SubmissionID: receipt.SubmissionID})
		if !errors.Is(err, te.ErrNotFound) {
			t.Fatal(err)
		}
	}
	_, err = read.ListSubmissions(t.Context(), te.SubmissionQuery{ActorID: in.ActorID, TaskID: in.TaskID, AssignmentID: 2147483647})
	if !errors.Is(err, te.ErrNotFound) {
		t.Fatal(err)
	}
	var state string
	var submissions, notifications, records int
	authdb.Require(t, "state", f.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT status::text FROM tasks WHERE task_id=$1`, in.TaskID).Scan(&state))
	authdb.Require(t, "counts", f.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM task_submissions),(SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED'),(SELECT count(*) FROM idempotency_records WHERE operation LIKE 'TEX_SUBMIT:%')`).Scan(&submissions, &notifications, &records))
	if state != "PENDING_REVIEW" || submissions != 1 || notifications != 1 || records != 1 {
		t.Fatal(state, submissions, notifications, records)
	}
	// Quyết định fixture có kiểm soát chỉ kiểm replay sau terminal, không kiểm adapter nghiệm thu.
	projectExec(t, f.Fixture, `UPDATE task_submissions SET review_result='ACCEPTED',reviewed_by_employee_id=$1,reviewed_at=clock_timestamp() WHERE submission_id=$2`, f.Lead.EmployeeID, receipt.SubmissionID)
	projectExec(t, f.Fixture, `UPDATE tasks SET status='DONE',accepted_at=clock_timestamp() WHERE task_id=$1`, f.TaskID)
	projectExec(t, f.Fixture, `UPDATE assignments SET ended_at=clock_timestamp(),ended_by=$1,end_reason='DONE' WHERE assignment_id=$2`, f.Lead.UserID, f.AssignmentID)
	projectExec(t, f.Fixture, `UPDATE projects SET technical_lead_employee_id=NULL WHERE project_id=$1`, f.ProjectID)
	replay, err = s.Submit(t.Context(), in)
	authdb.Require(t, "replay ended không recipient", err)
	projectExec(t, f.Fixture, `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, f.Lead.EmployeeID, f.ProjectID)
	replay, err = s.Submit(t.Context(), in)
	authdb.Require(t, "replay ended", err)
	if !replay.IdempotentReplay {
		t.Fatal(replay)
	}
	requireTaskSubmissionReceipt(t, replay.Receipt, out.Receipt)
	projectExec(t, f.Fixture, `UPDATE users SET must_change_password=false WHERE user_id=$1`, f.Lead.UserID)
	detail, err = read.Submission(t.Context(), te.SubmissionDetailQuery{ActorID: f.Lead.UserID, SubmissionID: receipt.SubmissionID})
	authdb.Require(t, "PTCM đọc DONE", err)
	if detail.Review == nil || detail.Review.Result != "ACCEPTED" || detail.CanReview {
		t.Fatal(detail)
	}
	projectExec(t, f.Fixture, `UPDATE idempotency_records SET created_at=created_at-interval '25 hours',expires_at=expires_at-interval '25 hours',result_reference=jsonb_set(result_reference,'{submitted_at}',to_jsonb((result_reference->>'submitted_at')::timestamptz-interval '25 hours')) WHERE operation LIKE 'TEX_SUBMIT:%'`)
	_, err = s.Submit(t.Context(), in)
	if !errors.Is(err, te.ErrKeyExpired) {
		t.Fatal(err)
	}
}
func TestTaskSubmissionSnapshotAndRollback(t *testing.T) {
	f := executionInProgressFixture(t)
	s, read := texSubmissionServices(t, f)
	in := texSubmitInput(f)
	// Lượt khác có log hợp lệ về cấu trúc; writer chỉ kiểm giới hạn snapshot theo assignment.
	var otherAssignment int
	authdb.Require(t, "lượt đã kết thúc", f.Fixture.DB.Conn.QueryRow(t.Context(), `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type,assigned_at,ended_at,ended_by,end_reason) VALUES($1,$2,$3,'MANUAL',clock_timestamp()-interval '1 hour',clock_timestamp(),$4,'REASSIGNED') RETURNING assignment_id`, f.TaskID, f.PM.EmployeeID, f.Lead.EmployeeID, f.Lead.UserID).Scan(&otherAssignment))
	projectExec(t, f.Fixture, `INSERT INTO work_logs(assignment_id,work_date,duration_minutes,description) VALUES($1,'2026-12-19',60,'Lượt khác')`, otherAssignment)
	projectExec(t, f.Fixture, `INSERT INTO work_logs(assignment_id,work_date,duration_minutes,description) VALUES($1,'2026-12-20',30,'Dòng giữ nguyên'),($1,'2026-12-19',45,'Dòng trước')`, f.AssignmentID)
	projectExec(t, f.Fixture, `INSERT INTO work_logs(assignment_id,work_date,duration_minutes,description,deleted_at) VALUES($1,'2026-12-18',20,'Đã xóa',clock_timestamp())`, f.AssignmentID)
	out, err := s.Submit(t.Context(), in)
	authdb.Require(t, "snapshot", err)
	projectExec(t, f.Fixture, `UPDATE work_logs SET description='Nội dung về sau' WHERE assignment_id=$1`, f.AssignmentID)
	detail, err := read.Submission(t.Context(), te.SubmissionDetailQuery{ActorID: in.ActorID, SubmissionID: out.Receipt.SubmissionID})
	authdb.Require(t, "snapshot cũ", err)
	if len(detail.LogSnapshot.Logs) != 2 || detail.LogSnapshot.Logs[0].Description != "Dòng trước" || detail.LogSnapshot.Logs[1].Description != "Dòng giữ nguyên" {
		b, _ := json.Marshal(detail.LogSnapshot)
		t.Fatal(string(b))
	}
	for _, table := range []string{"task_submissions", "tasks", "task_status_history", "notifications", "idempotency_records"} {
		t.Run(table, func(t *testing.T) {
			x := executionInProgressFixture(t)
			svc, _ := texSubmissionServices(t, x)
			// Trigger fault chạy trong transaction thật; không phải outage PostgreSQL vật lý.
			projectExec(t, x.Fixture, `CREATE FUNCTION tex_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'controlled fault'; END $$`)
			event := "INSERT"
			if table == "tasks" {
				event = "UPDATE"
			}
			projectExec(t, x.Fixture, `CREATE TRIGGER tex_fail BEFORE `+event+` ON `+table+` FOR EACH ROW EXECUTE FUNCTION tex_fail()`)
			_, err := svc.Submit(t.Context(), texSubmitInput(x))
			if !errors.Is(err, te.ErrPersistence) {
				t.Fatal(err)
			}
			var state string
			var count int
			authdb.Require(t, "state rollback", x.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT status::text FROM tasks WHERE task_id=$1`, x.TaskID).Scan(&state))
			authdb.Require(t, "submission rollback", x.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT count(*) FROM task_submissions`).Scan(&count))
			var notices, keys, histories int
			authdb.Require(t, "mọi tác động rollback", x.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED'),(SELECT count(*) FROM idempotency_records WHERE operation LIKE 'TEX_SUBMIT:%'),(SELECT count(*) FROM task_status_history WHERE new_status='PENDING_REVIEW')`).Scan(&notices, &keys, &histories))
			if notices != 0 || keys != 0 || histories != 0 {
				t.Fatal(notices, keys, histories)
			}
			if state != "IN_PROGRESS" || count != 0 {
				t.Fatal(state, count)
			}
		})
	}
}

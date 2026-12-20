//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ps "ai-staffing/internal/service/projectsetup"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func texFlowTransitions(t *testing.T, db accountBeginner) *te.TransitionService {
	t.Helper()
	repo, err := postgres.NewTaskExecutionTransitionRepository(db, 10*time.Second)
	authdb.Require(t, "adapter trạng thái TEX", err)
	service, err := te.NewTransitionService(repo)
	authdb.Require(t, "service trạng thái TEX", err)
	return service
}

func texFlowSubmissions(t *testing.T, db accountBeginner) *te.SubmissionService {
	t.Helper()
	repo, err := postgres.NewTaskSubmissionRepository(db, 10*time.Second)
	authdb.Require(t, "adapter nộp TEX", err)
	service, err := te.NewSubmissionService(repo)
	authdb.Require(t, "service nộp TEX", err)
	return service
}

func texFlowStart(t *testing.T, f executionFixture) te.TransitionResult {
	t.Helper()
	got, err := texFlowTransitions(t, f.Fixture.DB.Conn).Start(t.Context(), te.TransitionInput{
		ActorID: f.Worker.UserID, TaskID: f.TaskID,
		ExpectedState: te.ExpectedState{ExpectedAssignmentID: f.AssignmentID, ExpectedStatusHistoryID: f.HistoryID},
	})
	authdb.Require(t, "nhân viên Start bằng adapter thật", err)
	return got
}

func texFlowSubmitInput(f executionFixture, started te.TransitionResult) te.SubmitInput {
	return te.SubmitInput{
		ActorID: f.Worker.UserID, TaskID: f.TaskID,
		ExpectedAssignmentID: f.AssignmentID, ExpectedStatusHistoryID: started.StatusHistoryID,
		Key: "76295821-1000-4000-8000-000000000001", ResultSummary: "Kết quả tổng hợp qua Start và nộp thật",
		EvidenceLinks: []string{"https://example.invalid/results"},
	}
}

func TestTaskExecutionStartThenSubmitActualAdapters(t *testing.T) {
	f := executionAssignedFixture(t, 0)
	started := texFlowStart(t, f)
	in := texFlowSubmitInput(f, started)
	s := texFlowSubmissions(t, f.Fixture.DB.Conn)
	out, err := s.Submit(t.Context(), in)
	authdb.Require(t, "nộp sau Start thật", err)
	if out.IdempotentReplay || out.Receipt.AssignmentID != f.AssignmentID {
		t.Fatal("nộp mới sai biên nhận")
	}
	receipt, err := s.Lookup(t.Context(), te.LookupInput{ActorID: in.ActorID, TaskID: in.TaskID, Key: in.Key})
	authdb.Require(t, "đối soát biên nhận của chuỗi thật", err)
	if receipt.SubmissionID != out.Receipt.SubmissionID || receipt.TaskID != out.Receipt.TaskID || receipt.AssignmentID != out.Receipt.AssignmentID || !receipt.SubmittedAt.Equal(out.Receipt.SubmittedAt) {
		t.Fatal("đối soát không giữ biên nhận đã lưu")
	}
	var status string
	var emptySnapshot bool
	authdb.Require(t, "đọc trạng thái và snapshot độc lập", f.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT t.status::text,s.log_snapshot='{"schema_version":2,"logs":[]}'::jsonb FROM tasks t JOIN task_submissions s ON s.task_id=t.task_id WHERE s.submission_id=$1`, receipt.SubmissionID).Scan(&status, &emptySnapshot))
	if status != "PENDING_REVIEW" || !emptySnapshot {
		t.Fatal("nộp không giữ snapshot rỗng hoặc trạng thái chờ")
	}
	if catalogCount(t, f.Fixture, `SELECT count(*) FROM work_logs`) != 0 || catalogCount(t, f.Fixture, `SELECT count(*) FROM task_submissions`) != 1 || catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED' AND recipient_id=$1 AND resource_id=$2`, f.Lead.UserID, receipt.SubmissionID) != 1 {
		t.Fatal("chuỗi thật sinh giờ giả hoặc nhân lần nộp/thông báo")
	}
}

func TestTaskExecutionPauseRacesActualSubmit(t *testing.T) {
	for _, pauseFirst := range []bool{true, false} {
		name := "submit trước"
		if pauseFirst {
			name = "pause trước"
		}
		t.Run(name, func(t *testing.T) {
			f := executionAssignedFixture(t, 0)
			started := texFlowStart(t, f)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			first, second := f.Fixture.DB.Connect(t), f.Fixture.DB.Connect(t)
			block, release, entered := catalogBarrier(t, ctx)
			firstDone, secondDone := make(chan error, 1), make(chan error, 1)
			pause := func(db accountBeginner) error {
				_, err := texFlowTransitions(t, db).Pause(ctx, te.TransitionInput{
					ActorID: f.Worker.UserID, TaskID: f.TaskID, Reason: "Chờ đối chiếu kết quả",
					ExpectedState: te.ExpectedState{ExpectedAssignmentID: f.AssignmentID, ExpectedStatusHistoryID: started.StatusHistoryID},
				})
				return err
			}
			submit := func(db accountBeginner) error {
				_, err := texFlowSubmissions(t, db).Submit(ctx, texFlowSubmitInput(f, started))
				return err
			}
			go func() {
				db := catalogHookDB{db: first, beforeCommit: block}
				if pauseFirst {
					firstDone <- pause(db)
				} else {
					firstDone <- submit(db)
				}
			}()
			waitCatalogSignal(t, ctx, entered)
			go func() {
				if pauseFirst {
					secondDone <- submit(second)
				} else {
					secondDone <- pause(second)
				}
			}()
			observer, err := f.Fixture.DB.Conn.Begin(ctx)
			authdb.Require(t, "observer cạnh tranh Pause–submit", err)
			defer observer.Rollback(context.Background())
			// Barrier giữ transaction thật trước commit; observer xác nhận lệnh còn lại đang đợi khóa.
			waitForAuthLock(t, ctx, observer, first.PgConn().PID(), second.PgConn().PID())
			release()
			authdb.Require(t, "lệnh lấy khóa trước thắng", catalogResult(t, ctx, firstDone))
			structureError(t, catalogResult(t, ctx, secondDone), te.ErrStaleTask)
			wantSubmissions, wantStatus := 1, "PENDING_REVIEW"
			if pauseFirst {
				wantSubmissions, wantStatus = 0, "PAUSED"
			}
			if catalogCount(t, f.Fixture, `SELECT count(*) FROM tasks WHERE task_id=$1 AND status::text=$2`, f.TaskID, wantStatus) != 1 || catalogCount(t, f.Fixture, `SELECT count(*) FROM task_submissions`) != wantSubmissions || catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED'`) != wantSubmissions || catalogCount(t, f.Fixture, `SELECT count(*) FROM task_status_history WHERE task_id=$1 AND old_status='IN_PROGRESS'`, f.TaskID) != 1 {
				t.Fatal("cạnh tranh ghi dở hoặc cả hai lệnh cùng thắng")
			}
		})
	}
}

func TestTaskSubmissionListSnapshotAcrossActualResubmit(t *testing.T) {
	f := executionAssignedFixture(t, 0)
	started := texFlowStart(t, f)
	in := texFlowSubmitInput(f, started)
	first, err := texFlowSubmissions(t, f.Fixture.DB.Conn).Submit(t.Context(), in)
	authdb.Require(t, "lần nộp đầu bằng adapter thật", err)
	writer := f.Fixture.DB.Connect(t)
	changed := false
	hook := func() {
		if changed {
			return
		}
		changed = true
		// Quyết định trả sửa là fixture; lần nộp tiếp theo dùng adapter thật để đổi dữ liệu sau count.
		tx, err := writer.Begin(t.Context())
		authdb.Require(t, "bắt đầu fixture trả sửa", err)
		defer tx.Rollback(context.Background())
		_, err = tx.Exec(t.Context(), `UPDATE task_submissions SET review_result='REJECTED',reviewed_by_employee_id=$1,reviewed_at=clock_timestamp(),review_comment='Bổ sung kết quả tổng hợp' WHERE submission_id=$2`, f.Lead.EmployeeID, first.Receipt.SubmissionID)
		authdb.Require(t, "kết luận fixture", err)
		_, err = tx.Exec(t.Context(), `UPDATE tasks SET status='IN_PROGRESS' WHERE task_id=$1`, f.TaskID)
		authdb.Require(t, "trạng thái fixture", err)
		var historyID int
		err = tx.QueryRow(t.Context(), `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status,reason) VALUES($1,$2,'PENDING_REVIEW','IN_PROGRESS','Bổ sung kết quả tổng hợp') RETURNING history_id`, f.TaskID, f.Lead.UserID).Scan(&historyID)
		authdb.Require(t, "history fixture", err)
		authdb.Require(t, "lưu fixture trả sửa", tx.Commit(t.Context()))
		replay, err := texFlowSubmissions(t, writer).Submit(t.Context(), in)
		authdb.Require(t, "replay key cũ sau trả sửa", err)
		if !replay.IdempotentReplay || replay.Receipt.SubmissionID != first.Receipt.SubmissionID {
			t.Fatal("trả sửa làm thay biên nhận hoặc nộp lại key cũ")
		}
		next := in
		next.Key = "76295821-1000-4000-8000-000000000002"
		next.ExpectedStatusHistoryID = historyID
		_, err = texFlowSubmissions(t, writer).Submit(t.Context(), next)
		authdb.Require(t, "nộp tiếp bằng adapter thật sau count", err)
	}
	repo, err := postgres.NewTaskSubmissionRepository(catalogHookDB{db: f.Fixture.DB.Conn, hook: hook}, 10*time.Second)
	authdb.Require(t, "repository đọc snapshot", err)
	read, err := te.NewSubmissionReadService(repo)
	authdb.Require(t, "service đọc snapshot", err)
	q := te.SubmissionQuery{ActorID: f.Worker.UserID, TaskID: f.TaskID}
	page, err := read.ListSubmissions(t.Context(), q)
	authdb.Require(t, "đọc khi có lần nộp mới sau count", err)
	if !changed || page.Total != 1 || len(page.Items) != 1 || page.Items[0].SubmissionID != first.Receipt.SubmissionID || page.Items[0].Review != nil {
		t.Fatal("count, items và review không cùng snapshot")
	}
	page, err = read.ListSubmissions(t.Context(), q)
	authdb.Require(t, "đọc snapshot tiếp theo", err)
	if page.Total != 2 || len(page.Items) != 2 || page.Items[1].Review == nil || page.Items[1].Review.Result != "REJECTED" {
		t.Fatal("snapshot mới không thấy lần nộp và kết luận đã commit")
	}
}

func TestTaskSubmissionRechecksActualAppoint(t *testing.T) {
	f := executionAssignedFixture(t, 0)
	started := texFlowStart(t, f)
	next := f.Fixture.AddAccount(t, authdb.AccountOptions{Email: "tex-next-reviewer@example.invalid"})
	writer := f.Fixture.DB.Connect(t)
	changed := false
	db := catalogHookDB{db: f.Fixture.DB.Conn, afterRow: func(query string) {
		if changed || !strings.Contains(query, "COALESCE(p.technical_lead_employee_id") {
			return
		}
		changed = true
		// Hai transaction thật chồng nhau; đổi PTCM ngay sau snapshot ID, trước tập khóa submit.
		_, err := projectService(t, writer).Appoint(t.Context(), ps.AppointCommand{ActorID: f.PM.UserID, ProjectID: f.ProjectID, EmployeeID: next.EmployeeID, ExpectedEmployeeID: &f.Lead.EmployeeID})
		authdb.Require(t, "đổi PTCM bằng adapter PST thật", err)
	}}
	_, err := texFlowSubmissions(t, db).Submit(t.Context(), texFlowSubmitInput(f, started))
	structureError(t, err, te.ErrReferenceConflict)
	if !changed || catalogCount(t, f.Fixture, `SELECT count(*) FROM tasks WHERE task_id=$1 AND status='IN_PROGRESS'`, f.TaskID) != 1 || catalogCount(t, f.Fixture, `SELECT count(*) FROM task_submissions`) != 0 || catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE notification_type='TASK_SUBMITTED'`) != 0 {
		t.Fatal("đổi PTCM không được kiểm lại hoặc submit ghi dở")
	}
}

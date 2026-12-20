//go:build integration

package postgres_test

import (
	"errors"
	"testing"
	"time"

	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
)

func texReviewAssertWrites(t *testing.T, f executionFixture, submissionID int, want string) {
	t.Helper()
	var reviewed *string
	var state string
	var ended, accepted *time.Time
	var assignee *int
	authdb.Require(t, "đọc độc lập kết luận và lượt giao", f.Fixture.DB.Conn.QueryRow(t.Context(), `SELECT s.review_result,t.status::text,a.ended_at,t.accepted_at,t.current_assignee_id FROM task_submissions s JOIN tasks t ON t.task_id=s.task_id JOIN assignments a ON a.assignment_id=s.assignment_id WHERE s.submission_id=$1`, submissionID).Scan(&reviewed, &state, &ended, &accepted, &assignee))
	count := 0
	targetState := "PENDING_REVIEW"
	if want != "" {
		count = 1
		if reviewed == nil || *reviewed != want {
			t.Fatal("kết luận không đúng")
		}
		targetState = "IN_PROGRESS"
		if want == "ACCEPTED" {
			targetState = "DONE"
		}
	} else if reviewed != nil {
		t.Fatal("kết luận bị ghi khi thất bại")
	}
	if state != targetState || assignee == nil || *assignee != f.Worker.EmployeeID {
		t.Fatal("trạng thái/người thực hiện sai")
	}
	if want == "ACCEPTED" {
		if ended == nil || accepted == nil || !ended.Equal(*accepted) {
			t.Fatal("mốc DONE/kết thúc không đồng bộ")
		}
	} else if ended != nil || accepted != nil {
		t.Fatal("trả sửa/thất bại làm kết thúc lượt")
	}
	if catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE resource_id=$1 AND notification_type IN('TASK_ACCEPTED','TASK_CHANGES_REQUESTED')`, submissionID) != count || catalogCount(t, f.Fixture, `SELECT count(*) FROM task_status_history WHERE task_id=$1 AND old_status='PENDING_REVIEW'`, f.TaskID) != count {
		t.Fatal("lịch sử/thông báo thiếu hoặc trùng")
	}
	if catalogCount(t, f.Fixture, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND resource_id=$2 AND notification_type IN('TASK_ACCEPTED','TASK_CHANGES_REQUESTED')`, f.Worker.UserID, submissionID) != count {
		t.Fatal("thông báo sai user nhận")
	}
}

func TestTaskDecisionWriteRollback(t *testing.T) {
	for _, accept := range []bool{true, false} {
		tables := []string{"task_submissions", "tasks", "task_status_history", "notifications"}
		if accept {
			tables = append(tables, "assignments")
		}
		for _, table := range tables {
			name := "request-changes/" + table
			if accept {
				name = "accept/" + table
			}
			t.Run(name, func(t *testing.T) {
				f, pending := texReviewPending(t)
				event := "UPDATE"
				if table == "task_status_history" || table == "notifications" {
					event = "INSERT"
				}
				// Trigger fault chạy trên DB thật để chứng minh các ghi trước đó cùng rollback.
				projectExec(t, f.Fixture, `CREATE FUNCTION tex_review_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'controlled review write fault'; END $$`)
				projectExec(t, f.Fixture, `CREATE TRIGGER tex_review_fail BEFORE `+event+` ON `+table+` FOR EACH ROW EXECUTE FUNCTION tex_review_fail()`)
				s := texReviewService(t, f.Fixture.DB.Conn, 10*time.Second)
				var out te.DecisionResult
				var err error
				if accept {
					out, err = s.Accept(t.Context(), te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID})
				} else {
					out, err = s.RequestChanges(t.Context(), te.RequestChangesInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID, Reason: "Bổ sung theo tiêu chí"})
				}
				if !errors.Is(err, te.ErrPersistence) || errors.Is(err, te.ErrCommitUnknown) || out.SubmissionID != 0 {
					t.Fatal("write fault sai outcome", err)
				}
				texReviewAssertWrites(t, f, pending.Receipt.SubmissionID, "")
			})
		}
	}
}

func TestTaskDecisionCommitOutcomes(t *testing.T) {
	for _, mode := range []string{"rollback", "deferred rejection", "reply lost", "fatal reply", "statement unknown"} {
		t.Run(mode, func(t *testing.T) {
			f, pending := texReviewPending(t)
			var db accountBeginner = f.Fixture.DB.Conn
			unknown := false
			switch mode {
			case "rollback":
				db = accountCommitRollbackDB{f.Fixture.DB.Conn}
			case "reply lost":
				db = catalogHookDB{db: f.Fixture.DB.Conn, commitLost: true}
				unknown = true
			case "fatal reply":
				db = accountCommitFatalDB{f.Fixture.DB.Conn}
				unknown = true
			case "statement unknown":
				db = accountCommitStatementUnknownDB{f.Fixture.DB.Conn}
				unknown = true
			case "deferred rejection":
				projectExec(t, f.Fixture, `CREATE FUNCTION tex_review_commit_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'controlled review commit fault' USING ERRCODE='23514'; END $$;CREATE CONSTRAINT TRIGGER tex_review_commit_fail AFTER UPDATE ON task_submissions DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION tex_review_commit_fail()`)
			}
			// Wrapper thay phản hồi sau commit PostgreSQL thật; không giả định mọi mất mạng đều đã lưu.
			out, err := texReviewService(t, db, 10*time.Second).Accept(t.Context(), te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID})
			if out.SubmissionID != 0 || err == nil || errors.Is(err, te.ErrCommitUnknown) != unknown {
				t.Fatal("commit bị báo success hoặc sai phân loại", err)
			}
			want := ""
			if unknown {
				want = "ACCEPTED"
			} else if !errors.Is(err, te.ErrPersistence) {
				t.Fatal(err)
			}
			texReviewAssertWrites(t, f, pending.Receipt.SubmissionID, want)
			if unknown {
				_, err = texReviewService(t, f.Fixture.DB.Conn, 10*time.Second).Accept(t.Context(), te.AcceptInput{ActorID: f.Lead.UserID, SubmissionID: pending.Receipt.SubmissionID})
				structureError(t, err, te.ErrAlreadyReviewed)
				texReviewAssertWrites(t, f, pending.Receipt.SubmissionID, "ACCEPTED")
			}
		})
	}
}

//go:build integration

package main

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	"ai-staffing/internal/service/auth"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
	httptransport "ai-staffing/internal/transport/http"
)

func TestTEXApplicationPostgresCommitUnknownReconciliation(t *testing.T) {
	for _, operation := range []string{"start", "submit", "accept", "request-changes"} {
		t.Run(operation, func(t *testing.T) {
			x := texApplicationFixture(t)
			a := x.app
			wt := a.csrf(t, x.workerCookie)
			initial := texApplicationExecution(t, x)
			path, body, cookie, token := texOwnPath(x, "/start"), texExpectedJSON(t, initial), x.workerCookie, wt
			var submission int
			if operation != "start" {
				masHTTPCall(t, a, "POST", path, cookie, token, "", body, 200, nil)
				body = texSubmitJSON(t, texApplicationExecution(t, x))
				path = texOwnPath(x, "/submissions")
			}
			if operation == "accept" || operation == "request-changes" {
				out := texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body, 201, nil))
				submission = out.Receipt.SubmissionID
				path = fmt.Sprintf("/api/task-submissions/%d/%s", submission, operation)
				cookie, token = x.leadCookie, x.token
				body = `{}`
				if operation == "request-changes" {
					body = `{"reason":"Bổ sung đầu ra"}`
				}
			}
			db := &masHTTPCommitDB{Conn: a.fixture.DB.Connect(t)}
			ar := postgres.NewAuthRepository(a.fixture.DB.Pool(t), a.clock)
			services := httptransport.AuthServices{Sessions: auth.NewService(ar, a.clock), Login: auth.NewLoginService(ar, a.clock, 8*time.Hour), PasswordChange: auth.NewPasswordChangeService(ar, a.clock), Clock: a.clock}
			switch operation {
			case "start":
				repo, e := postgres.NewTaskExecutionTransitionRepository(db, time.Second)
				authdb.Require(t, "adapter trạng thái", e)
				services.TaskTransitions, e = te.NewTransitionService(repo)
				authdb.Require(t, "service trạng thái", e)
			case "submit":
				repo, e := postgres.NewTaskSubmissionRepository(db, time.Second)
				authdb.Require(t, "adapter nộp", e)
				services.TaskSubmissions, e = te.NewSubmissionService(repo)
				authdb.Require(t, "service nộp", e)
			default:
				repo, e := postgres.NewTaskDecisionRepository(db, time.Second)
				authdb.Require(t, "adapter quyết định", e)
				services.TaskDecisions, e = te.NewDecisionService(repo)
				authdb.Require(t, "service quyết định", e)
			}
			h, e := httptransport.NewAuthRouter(a.fixture.DB.Pool(t), "dev", testOrigin, services)
			authdb.Require(t, "router fault TEX", e)
			fault := httptest.NewServer(h)
			defer fault.Close()
			normal := a.server
			a.server = fault
			raw := masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body, 503, nil)
			assertErrorCode(t, raw, "COMMIT_OUTCOME_UNKNOWN")
			if db.commits.Load() != 1 {
				t.Fatal("commit chưa rõ bị tự chạy lại")
			}
			a.server = normal
			switch operation {
			case "start":
				if texApplicationExecution(t, x).Task.TaskStatus != "IN_PROGRESS" {
					t.Fatal("GET không thấy commit trạng thái")
				}
			case "submit":
				out := texApplicationDecode[te.Receipt](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submission-result"), cookie, token, "", `{"idempotency_key":"`+masHTTPKey+`"}`, 200, nil))
				if out.SubmissionID == 0 || texApplicationCount(t, x, `SELECT count(*) FROM task_submissions`) != 1 {
					t.Fatal("lookup không thấy lần nộp duy nhất")
				}
			default:
				detail := texApplicationDecode[te.SubmissionDetail](t, masHTTPCall(t, a, "GET", fmt.Sprintf("/api/task-submissions/%d", submission), cookie, "", "", "", 200, nil))
				want := "ACCEPTED"
				event := "TASK_ACCEPTED"
				if operation == "request-changes" {
					want = "REJECTED"
					event = "TASK_CHANGES_REQUESTED"
				}
				if detail.Review == nil || detail.Review.Result != want || texApplicationCount(t, x, `SELECT count(*) FROM notifications WHERE notification_type=$1`, event) != 1 {
					t.Fatal("GET đối soát thiếu kết luận/thông báo hoặc nhân tác động")
				}
			}
		})
	}
}

func TestTEXApplicationPostgresNotificationFailureRollsBack(t *testing.T) {
	for _, operation := range []string{"submit", "accept", "request-changes"} {
		t.Run(operation, func(t *testing.T) {
			x := texApplicationFixture(t)
			a := x.app
			wt := a.csrf(t, x.workerCookie)
			masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", texExpectedJSON(t, texApplicationExecution(t, x)), 200, nil)
			body := texSubmitJSON(t, texApplicationExecution(t, x))
			path := texOwnPath(x, "/submissions")
			cookie, token := x.workerCookie, wt
			var submission int
			if operation != "submit" {
				out := texApplicationDecode[te.SubmitOutcome](t, masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body, 201, nil))
				submission = out.Receipt.SubmissionID
				path = fmt.Sprintf("/api/task-submissions/%d/%s", submission, operation)
				cookie, token = x.leadCookie, x.token
				body = `{}`
				if operation == "request-changes" {
					body = `{"reason":"Bổ sung"}`
				}
			}
			beforeHistory := texApplicationCount(t, x, `SELECT count(*) FROM task_status_history`)
			// Trigger gây lỗi tại bước thông báo sau các write; đây không phải outage DB vật lý.
			_, e := a.fixture.DB.Conn.Exec(t.Context(), `CREATE FUNCTION tex_http_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'controlled fault'; END $$; CREATE TRIGGER tex_http_fault BEFORE INSERT ON notifications FOR EACH ROW EXECUTE FUNCTION tex_http_fault()`)
			authdb.Require(t, "fault PG thông báo", e)
			assertErrorCode(t, masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body, 500, nil), "INTERNAL_ERROR")
			if texApplicationCount(t, x, `SELECT count(*) FROM task_status_history`) != beforeHistory || texApplicationCount(t, x, `SELECT count(*) FROM assignments WHERE ended_at IS NOT NULL`) != 0 || texApplicationCount(t, x, `SELECT count(*) FROM task_submissions WHERE review_result IS NOT NULL`) != 0 {
				t.Fatal("lỗi thông báo để lại kết luận/history/đóng lượt")
			}
			if operation == "submit" && (texApplicationCount(t, x, `SELECT count(*) FROM task_submissions`) != 0 || texApplicationCount(t, x, `SELECT count(*) FROM idempotency_records WHERE operation LIKE 'TEX_SUBMIT:%'`) != 0) {
				t.Fatal("lỗi nộp để lại submission/receipt")
			}
			_, e = a.fixture.DB.Conn.Exec(t.Context(), `DROP TRIGGER tex_http_fault ON notifications; DROP FUNCTION tex_http_fault()`)
			authdb.Require(t, "dọn fault", e)
			status := 200
			if operation == "submit" {
				status = 201
			}
			masHTTPCall(t, a, "POST", path, cookie, token, masHTTPKey, body, status, nil)
		})
	}
}

func TestTEXApplicationPostgresDatabaseTimeout(t *testing.T) {
	x := texApplicationFixture(t)
	a := x.app
	state := texApplicationExecution(t, x)
	blocker, e := a.fixture.DB.Connect(t).Begin(t.Context())
	authdb.Require(t, "transaction giữ khóa", e)
	defer blocker.Rollback(t.Context())
	_, e = blocker.Exec(t.Context(), `SELECT task_id FROM tasks WHERE task_id=$1 FOR UPDATE`, x.tasks[0])
	authdb.Require(t, "giữ khóa task thật", e)
	raw := masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, a.csrf(t, x.workerCookie), "", texExpectedJSON(t, state), 503, nil)
	assertErrorCode(t, raw, "SERVICE_UNAVAILABLE")
	authdb.Require(t, "nhả khóa timeout", blocker.Rollback(t.Context()))
	if texApplicationCount(t, x, `SELECT count(*) FROM task_status_history WHERE new_status='IN_PROGRESS'`) != 0 {
		t.Fatal("timeout vẫn lưu trạng thái")
	}
}

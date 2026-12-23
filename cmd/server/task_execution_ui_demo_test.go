//go:build integration && executionuidemo

package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"ai-staffing/internal/app"
	"ai-staffing/internal/config"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
	"golang.org/x/crypto/bcrypt"
)

// TestTaskExecutionUIDemoServer phục vụ browser trên DB case riêng qua composition thật.
// Fault bằng signal chỉ áp dụng build test này, không thêm endpoint điều khiển.
func TestTaskExecutionUIDemoServer(t *testing.T) {
	origin := "http://127.0.0.1:5174"
	if os.Getenv("EXECUTION_UI_TEST_PORT") == "5175" {
		origin = "http://127.0.0.1:5175"
	}
	x := newMASHTTPFixture(t, 26)
	f := x.app.fixture
	for i, task := range x.tasks {
		_, err := f.DB.Conn.Exec(t.Context(), `UPDATE tasks SET task_name=$2 WHERE task_id=$1`, task, fmt.Sprintf("Đầu ra thực hiện %02d", i+1))
		authdb.Require(t, "tên đầu ra tổng hợp", err)
		x.items[i] = x.draft(t, task)
	}
	// Chuẩn bị phân công và dự án bằng API thật; các lần nộp mẫu chỉ phục vụ phân trang.
	masHTTPCall(t, x.app, "POST", x.path("/assignments"), x.leadCookie, x.token, masHTTPKey, masHTTPJSON(t, x.items[:20]), 201, nil)
	masHTTPCall(t, x.app, "POST", x.path("/assignments"), x.leadCookie, x.token, "22222222-2222-4222-8222-222222222222", masHTTPJSON(t, x.items[20:]), 201, nil)
	masHTTPCall(t, x.app, "POST", x.path("/start"), x.pmCookie, x.pmToken, "", `{"expected_status":"PLANNING"}`, 200, nil)
	wt := x.app.csrf(t, x.workerCookie)
	for i, task := range x.tasks[5:] {
		path := fmt.Sprintf("/api/my-tasks/%d", task)
		execution := texApplicationDecode[te.Execution](t, masHTTPCall(t, x.app, "GET", path+"/execution", x.workerCookie, "", "", "", 200, nil))
		masHTTPCall(t, x.app, "POST", path+"/start", x.workerCookie, wt, "", texExpectedJSON(t, execution), 200, nil)
		execution = texApplicationDecode[te.Execution](t, masHTTPCall(t, x.app, "GET", path+"/execution", x.workerCookie, "", "", "", 200, nil))
		key := fmt.Sprintf("33333333-3333-4333-8333-%012d", i+1)
		masHTTPCall(t, x.app, "POST", path+"/submissions", x.workerCookie, wt, key, texSubmitJSON(t, execution), 201, nil)
	}
	// Lượt cũ là fixture kiểm chặn tự nghiệm thu, không chứng minh chức năng giao lại.
	_, err := f.DB.Conn.Exec(t.Context(), `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type,assigned_at,ended_at,ended_by,end_reason) VALUES($1,$2,$3,'MANUAL',clock_timestamp(),clock_timestamp(),$4,'Đã bàn giao trong fixture')`, x.tasks[25], x.lead.EmployeeID, x.pm.EmployeeID, x.pm.UserID)
	authdb.Require(t, "lượt đóng góp cũ của PTCM", err)
	_, err = f.DB.Conn.Exec(t.Context(), `INSERT INTO assignments(task_id,employee_id,assigned_by_employee_id,assignment_type,assigned_at,ended_at,ended_by,end_reason) VALUES($1,$2,$3,'MANUAL',clock_timestamp(),clock_timestamp(),$4,'Đã bàn giao trong fixture')`, x.tasks[4], x.worker.EmployeeID, x.pm.EmployeeID, x.pm.UserID)
	authdb.Require(t, "lượt cũ của chính chủ bên cạnh lượt đang mở", err)
	hash, err := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	authdb.Require(t, "hash mật khẩu tổng hợp", err)
	_, err = f.DB.Conn.Exec(t.Context(), `UPDATE users SET password_hash=$1`, string(hash))
	authdb.Require(t, "mật khẩu fixture browser", err)
	pool := f.DB.Pool(t)
	_, err = pool.Exec(t.Context(), `CREATE FUNCTION tex_ui_write_fault() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN IF EXISTS(SELECT 1 FROM pg_class WHERE relname='tex_ui_fault_enabled' AND relnamespace='public'::regnamespace) THEN
 RAISE EXCEPTION 'controlled UI timeout' USING ERRCODE='57014'; END IF; RETURN NEW; END $$;
 CREATE TRIGGER tex_ui_write_fault BEFORE INSERT ON task_status_history FOR EACH ROW EXECUTE FUNCTION tex_ui_write_fault();`)
	authdb.Require(t, "fault transaction trong case test", err)
	handler, err := app.AuthHandlerWithMail(&config.Config{AppEnv: "dev", AppOrigin: origin, SessionTTL: 8 * time.Hour}, pool, systemClock{}, integrationMailSender{})
	authdb.Require(t, "composition UI TEX", err)
	var meUnavailable, getUnavailable, loseNext, dropNext atomic.Bool
	var lostAfter, lostBefore atomic.Uint64
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tex := strings.HasPrefix(r.URL.Path, "/api/my-tasks/") || strings.HasPrefix(r.URL.Path, "/api/my-contributions") || strings.HasPrefix(r.URL.Path, "/api/task-submissions/") || strings.HasSuffix(r.URL.Path, "/task-reviews") || strings.HasSuffix(r.URL.Path, "/submissions")
		if (r.URL.Path == "/api/auth/me" && meUnavailable.Load()) || (tex && r.Method == http.MethodGet && getUnavailable.Load()) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"code":"SERVICE_UNAVAILABLE","message":"Không tải được dữ liệu thử nghiệm.","request_id":"tex-ui-read"}`)
			return
		}
		mutation := tex && r.Method == http.MethodPost && !strings.HasSuffix(r.URL.Path, "/submission-result")
		if mutation && dropNext.Swap(false) {
			conn, _, e := w.(http.Hijacker).Hijack()
			if e == nil {
				lostBefore.Add(1)
				_ = conn.Close()
			}
			return
		}
		if !mutation || !loseNext.Swap(false) {
			handler.ServeHTTP(w, r)
			return
		}
		output := httptest.NewRecorder()
		handler.ServeHTTP(output, r)
		if output.Code >= 200 && output.Code < 300 {
			// Chỉ đóng socket sau khi handler xác nhận commit; không suy mọi lỗi mạng đều đã lưu.
			conn, _, e := w.(http.Hijacker).Hijack()
			if e == nil {
				lostAfter.Add(1)
				_ = conn.Close()
			}
			return
		}
		for key, values := range output.Header() {
			w.Header()[key] = values
		}
		w.WriteHeader(output.Code)
		_, _ = w.Write(output.Body.Bytes())
	})
	listener, err := net.Listen("tcp", "127.0.0.1:18080")
	authdb.Require(t, "listener UI TEX", err)
	server := &http.Server{Handler: wrapped, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second}
	defer server.Close()
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	stopCtx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGUSR1)
	defer stop()
	faults := make(chan os.Signal, 1)
	signal.Notify(faults, syscall.SIGUSR2, syscall.SIGHUP, syscall.SIGALRM, syscall.SIGQUIT, syscall.SIGWINCH, syscall.SIGTTIN, syscall.SIGTTOU, syscall.SIGXCPU)
	defer signal.Stop(faults)
	timer := time.NewTimer(90 * time.Minute)
	defer timer.Stop()
	t.Logf("Execution UI ready: 18080 origin=%s PID=%d project=%d tasks=%v; 5 việc ASSIGNED, 21 lần nộp chuẩn bị bằng HTTP thật", origin, os.Getpid(), x.project, x.tasks[:5])
	t.Logf("Task %d có lượt cũ của PTCM để kiểm can_review=false; chỉ là fixture lịch sử, chưa có UI giao lại", x.tasks[25])
	t.Logf("Task %d có lượt cũ chính chủ end_reason khác DONE và một lượt đang mở", x.tasks[4])
	t.Log("Tài khoản mas-worker@example.invalid / mas-lead@example.invalid / mas-pm@example.invalid / mas-admin@example.invalid / mas-limited@example.invalid; mật khẩu fixture 12345678")
	t.Log("SIGUSR1 dọn; SIGQUIT mất phản hồi sau commit kế tiếp; SIGWINCH ngắt trước mutation; SIGALRM GET503; SIGUSR2 mất PTCM; SIGHUP limited nhân viên; SIGTTIN limited PTCM; SIGTTOU khóa người nộp; SIGXCPU fault PG write. Thay quyền/limited kèm me503.")
	lostLead, limitedWorker, limitedLead, lockedWorker, writeFault := false, false, false, false, false
	running := true
	for running {
		select {
		case <-stopCtx.Done():
			running = false
		case <-timer.C:
			running = false
		case e := <-served:
			if e != http.ErrServerClosed {
				t.Fatal("server UI TEX ngắt ngoài dự kiến")
			}
			running = false
		case sig := <-faults:
			switch sig {
			case syscall.SIGQUIT:
				loseNext.Store(true)
			case syscall.SIGWINCH:
				dropNext.Store(true)
			case syscall.SIGALRM:
				getUnavailable.Store(!getUnavailable.Load())
			case syscall.SIGUSR2:
				lostLead = !lostLead
				id := x.lead.EmployeeID
				if lostLead {
					id = x.pm.EmployeeID
				}
				_, err = pool.Exec(t.Context(), `UPDATE projects SET technical_lead_employee_id=$2 WHERE project_id=$1`, x.project, id)
			case syscall.SIGHUP:
				limitedWorker = !limitedWorker
				_, err = pool.Exec(t.Context(), `UPDATE users SET must_change_password=$2 WHERE user_id=$1`, x.worker.UserID, limitedWorker)
			case syscall.SIGTTIN:
				limitedLead = !limitedLead
				_, err = pool.Exec(t.Context(), `UPDATE users SET must_change_password=$2 WHERE user_id=$1`, x.lead.UserID, limitedLead)
			case syscall.SIGTTOU:
				lockedWorker = !lockedWorker
				status := "ACTIVE"
				if lockedWorker {
					status = "LOCKED"
				}
				_, err = pool.Exec(t.Context(), `UPDATE users SET status=$2 WHERE user_id=$1`, x.worker.UserID, status)
			case syscall.SIGXCPU:
				writeFault = !writeFault
				if writeFault {
					_, err = pool.Exec(t.Context(), `CREATE TABLE tex_ui_fault_enabled(enabled boolean)`)
				} else {
					_, err = pool.Exec(t.Context(), `DROP TABLE tex_ui_fault_enabled`)
				}
			}
			authdb.Require(t, "fault fixture TEX", err)
			meUnavailable.Store(lostLead || limitedWorker || limitedLead || lockedWorker)
			t.Logf("Fault: mất PTCM=%t limited nhân viên=%t limited PTCM=%t khóa người nộp=%t GET503=%t PGwrite=%t", lostLead, limitedWorker, limitedLead, lockedWorker, getUnavailable.Load(), writeFault)
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	authdb.Require(t, "dừng trước đối soát TEX", server.Shutdown(shutdown))
	var submissions, accepted, rejected, invalid, logs int
	err = pool.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM task_submissions),
 (SELECT count(*) FROM task_submissions WHERE review_result='ACCEPTED'),
 (SELECT count(*) FROM task_submissions WHERE review_result='REJECTED'),
 (SELECT count(*) FROM task_submissions s WHERE 1<>(SELECT count(*) FROM notifications n WHERE n.notification_type='TASK_SUBMITTED' AND n.resource_type='TASK_SUBMISSION' AND n.resource_id=s.submission_id))+
 (SELECT count(*) FROM task_submissions s WHERE s.review_result IS NOT NULL AND 1<>(SELECT count(*) FROM notifications n WHERE n.notification_type=CASE s.review_result WHEN 'ACCEPTED' THEN 'TASK_ACCEPTED' ELSE 'TASK_CHANGES_REQUESTED' END AND n.resource_type='TASK_SUBMISSION' AND n.resource_id=s.submission_id AND n.recipient_id=s.submitted_by))+
 (SELECT count(*) FROM tasks t JOIN task_submissions s ON s.task_id=t.task_id AND s.review_result='ACCEPTED' JOIN assignments a ON a.assignment_id=s.assignment_id WHERE t.status<>'DONE' OR a.ended_at IS NULL OR a.end_reason<>'DONE'),
 (SELECT count(*) FROM work_logs)`).Scan(&submissions, &accepted, &rejected, &invalid, &logs)
	authdb.Require(t, "đối soát submissions/thông báo/lượt giao", err)
	if invalid != 0 || logs != 0 {
		t.Fatal("submission, notification, ended assignment hoặc log ngoài phạm vi không khớp")
	}
	t.Logf("Execution UI cleanup: submissions=%d (21 fixture), accepted=%d rejected=%d logs=%d lostAfter=%d lostBefore=%d; các bước browser ghi riêng", submissions, accepted, rejected, logs, lostAfter.Load(), lostBefore.Load())
}

//go:build integration && assignmentuidemo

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
	"ai-staffing/internal/repository/postgres"
	"ai-staffing/internal/service/organization"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"ai-staffing/internal/testutil/authdb"
	"golang.org/x/crypto/bcrypt"
)

type assignmentUIMail struct{}

func (assignmentUIMail) SendAccount(context.Context, string, organization.TemporaryPassword) (organization.MailStatus, error) {
	return organization.MailFailed, nil
}

// TestManualAssignmentUIDemoServer phục vụ browser trên DB case dùng một lần.
// Signal gây fault có kiểm soát; không thêm endpoint điều khiển production.
func TestManualAssignmentUIDemoServer(t *testing.T) {
	origin := "http://127.0.0.1:5174"
	if os.Getenv("ASSIGNMENT_UI_TEST_PORT") == "5175" {
		origin = "http://127.0.0.1:5175"
	}
	f := authdb.NewFixture(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	authdb.Require(t, "hash fixture phân công", err)
	f.PasswordHash = string(hash)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "pm@example.invalid"})
	lead := f.AddAccount(t, authdb.AccountOptions{Email: "ptcm@example.invalid"})
	worker := f.AddAccount(t, authdb.AccountOptions{Email: "employee@example.invalid"})
	f.AddAccount(t, authdb.AccountOptions{Email: "admin@example.invalid", Roles: []string{"ADMIN"}})
	f.AddAccount(t, authdb.AccountOptions{Email: "hr@example.invalid", Roles: []string{"HR"}})
	f.AddAccount(t, authdb.AccountOptions{Email: "limited@example.invalid", MustChangePassword: true})
	for _, row := range []struct {
		account authdb.Account
		name    string
	}{{director, "Giám đốc kiểm phân công"}, {pm, "Quản lý dự án"}, {lead, "Phụ trách chuyên môn"}, {worker, "Nhân viên kiểm tra năng lực"}} {
		_, err = f.DB.Conn.Exec(t.Context(), `UPDATE employees SET fullname=$2 WHERE employee_id=$1`, row.account.EmployeeID, row.name)
		authdb.Require(t, "tên tổng hợp", err)
	}
	for i := 1; i <= 24; i++ {
		f.AddAccount(t, authdb.AccountOptions{Email: fmt.Sprintf("candidate%02d@example.invalid", i)})
	}
	pool := f.DB.Pool(t)
	_, err = pool.Exec(t.Context(), `INSERT INTO departments(department_name) SELECT 'Phòng kiểm '||lpad(i::text,3,'0') FROM generate_series(1,125) i;
 INSERT INTO positions(position_name) SELECT 'Vị trí kiểm '||lpad(i::text,3,'0') FROM generate_series(1,125) i;`)
	authdb.Require(t, "danh mục nhiều trang", err)
	_, err = pool.Exec(t.Context(), `UPDATE employees SET department_id=NULL,job_level_id=NULL WHERE employee_id=$1`, worker.EmployeeID)
	authdb.Require(t, "công tác nullable", err)
	var category int
	err = pool.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name)VALUES('Kỹ năng phân công UI') RETURNING category_id`).Scan(&category)
	authdb.Require(t, "nhóm kỹ năng fixture", err)
	skills := make([]int, 125)
	for i := range skills {
		err = pool.QueryRow(t.Context(), `INSERT INTO skills(category_id,skill_name)VALUES($1,$2)RETURNING skill_id`, category, fmt.Sprintf("Năng lực kiểm %03d", i+1)).Scan(&skills[i])
		authdb.Require(t, "kỹ năng picker nhiều trang", err)
		if i < 25 {
			var years any = "1.5"
			if i == 0 {
				years = nil
			} else if i == 1 {
				years = "0.0"
			} else if i == 2 {
				years = "88.8"
			}
			_, err = pool.Exec(t.Context(), `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,approved_by,approved_at)VALUES($1,$2,'ADVANCED',$3,$4,clock_timestamp())`, worker.EmployeeID, skills[i], years, director.UserID)
			authdb.Require(t, "official có null,0 và năm lịch sử", err)
		}
	}
	repo, err := postgres.NewProjectRepository(pool, 10*time.Second)
	authdb.Require(t, "adapter dự án fixture", err)
	projects := ps.NewService(repo)
	project, err := projects.Create(t.Context(), ps.CreateCommand{ActorID: director.UserID, PMEmployeeID: pm.EmployeeID, Code: "MAS-UI", Name: "Dự án phân công thủ công", StartDate: "2026-12-01", EndDate: "2026-12-31", Priority: "HIGH"})
	authdb.Require(t, "tạo dự án bằng adapter thật", err)
	_, err = projects.Appoint(t.Context(), ps.AppointCommand{ActorID: pm.UserID, ProjectID: project.ID, EmployeeID: lead.EmployeeID})
	authdb.Require(t, "chỉ định PTCM bằng adapter thật", err)
	structureRepo, err := postgres.NewProjectStructureRepository(pool, 10*time.Second)
	authdb.Require(t, "adapter cấu trúc fixture", err)
	structure := st.NewService(structureRepo)
	group, err := structure.CreateGroup(t.Context(), st.GroupCommand{ActorID: lead.UserID, ProjectID: project.ID, Changes: st.GroupValues{Name: "Nhóm phân công"}})
	authdb.Require(t, "tạo nhóm qua adapter", err)
	for i := 1; i <= 27; i++ {
		_, err = structure.CreateTask(t.Context(), st.TaskCommand{ActorID: lead.UserID, ProjectID: project.ID, Changes: st.Spec{GroupID: group.ID, Code: fmt.Sprintf("MAS-%02d", i), Name: fmt.Sprintf("Công việc phân công %02d", i), Description: "Dữ liệu tổng hợp kiểm luồng phân công.", Criteria: "Lưu cùng lượt giao và thông báo.", Estimate: "2.50", Priority: "MEDIUM", Requirements: []st.RequirementValue{{SkillID: skills[0], Level: "BASIC", Weight: 3, Mandatory: true}}}})
		authdb.Require(t, "tạo công việc bằng adapter", err)
	}
	_, err = pool.Exec(t.Context(), `CREATE FUNCTION mas_ui_write_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.adjust_reason='MAS_UI_DB' THEN RAISE EXCEPTION 'fixture write timeout' USING ERRCODE='57014'; END IF; RETURN NEW; END $$;
 CREATE TRIGGER mas_ui_write_fault BEFORE INSERT ON assignments FOR EACH ROW EXECUTE FUNCTION mas_ui_write_fault();`)
	authdb.Require(t, "fault DB chỉ trong fixture", err)
	handler, err := app.AuthHandlerWithMail(&config.Config{AppEnv: "dev", AppOrigin: origin, SessionTTL: 8 * time.Hour}, pool, systemClock{}, assignmentUIMail{})
	authdb.Require(t, "composition root thật", err)
	var meUnavailable, readUnavailable, loseNext, dropNext atomic.Bool
	var lostResponses atomic.Uint64
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.URL.Path == "/api/auth/me" && meUnavailable.Load()) || (r.Method == http.MethodGet && readUnavailable.Load() && (strings.HasPrefix(r.URL.Path, "/api/personnel") || strings.HasPrefix(r.URL.Path, "/api/projects"))) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(503)
			_, _ = io.WriteString(w, `{"code":"SERVICE_UNAVAILABLE","message":"Fixture đọc tạm lỗi","request_id":"mas-ui-read"}`)
			return
		}
		confirm := r.Method == http.MethodPost && r.URL.Path == fmt.Sprintf("/api/projects/%d/assignments", project.ID)
		if confirm && dropNext.Swap(false) {
			// Mất kết nối trước handler chỉ kiểm nhánh unknown + RESULT_NOT_FOUND.
			conn, _, e := w.(http.Hijacker).Hijack()
			if e == nil {
				_ = conn.Close()
			}
			return
		}
		if !confirm || !loseNext.Swap(false) {
			handler.ServeHTTP(w, r)
			return
		}
		output := httptest.NewRecorder()
		handler.ServeHTTP(output, r)
		if output.Code == http.StatusCreated {
			// Commit thật đã được handler xác nhận trước khi đóng socket trả kết quả.
			conn, _, e := w.(http.Hijacker).Hijack()
			if e == nil {
				lostResponses.Add(1)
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
	authdb.Require(t, "loopback UI", err)
	server := &http.Server{Handler: wrapped, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second}
	defer server.Close()
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	stopCtx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGUSR1)
	defer stop()
	faults := make(chan os.Signal, 1)
	signal.Notify(faults, syscall.SIGUSR2, syscall.SIGHUP, syscall.SIGALRM, syscall.SIGQUIT, syscall.SIGWINCH)
	defer signal.Stop(faults)
	timer := time.NewTimer(50 * time.Minute)
	defer timer.Stop()
	t.Logf("Assignment UI ready: 18080 origin=%s PID=%d project=%d worker=%d lead=%d PM=%d skills=%d..%d", origin, os.Getpid(), project.ID, worker.EmployeeID, lead.EmployeeID, pm.EmployeeID, skills[0], skills[len(skills)-1])
	t.Log("SIGUSR1 cleanup; SIGUSR2 trách nhiệm + me503; SIGHUP limited + me503; SIGALRM GET503; SIGQUIT mất phản hồi sau commit; SIGWINCH ngắt trước confirm")
	lostResponsibility, limited := false, false
	running := true
	for running {
		select {
		case <-stopCtx.Done():
			running = false
		case <-timer.C:
			running = false
		case e := <-served:
			if e != http.ErrServerClosed {
				t.Fatal("server fixture lỗi")
			}
			running = false
		case sig := <-faults:
			switch sig {
			case syscall.SIGUSR2:
				lostResponsibility = !lostResponsibility
				leadID := lead.EmployeeID
				if lostResponsibility {
					leadID = pm.EmployeeID
				}
				_, err = pool.Exec(t.Context(), `UPDATE projects SET technical_lead_employee_id=$2 WHERE project_id=$1`, project.ID, leadID)
				authdb.Require(t, "đổi trách nhiệm fixture", err)
			case syscall.SIGHUP:
				limited = !limited
				_, err = pool.Exec(t.Context(), `UPDATE users SET must_change_password=$2 WHERE user_id=$1`, lead.UserID, limited)
				authdb.Require(t, "limited fixture", err)
			case syscall.SIGALRM:
				readUnavailable.Store(!readUnavailable.Load())
			case syscall.SIGQUIT:
				loseNext.Store(true)
			case syscall.SIGWINCH:
				dropNext.Store(true)
			}
			meUnavailable.Store(lostResponsibility || limited)
			t.Logf("Fault fixture: trách nhiệm mất=%t limited=%t GET503=%t", lostResponsibility, limited, readUnavailable.Load())
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	authdb.Require(t, "dừng server trước đối soát", server.Shutdown(shutdown))
	var assignments, notifications, invalid, assignedTasks int
	err = pool.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM assignments),
 (SELECT count(*) FROM notifications WHERE notification_type='TASK_ASSIGNED'),
 (SELECT count(*) FROM assignments WHERE adjust_reason='MAS_UI_DB'),
 (SELECT count(*) FROM tasks WHERE current_assignee_id IS NOT NULL)`).Scan(&assignments, &notifications, &invalid, &assignedTasks)
	authdb.Require(t, "đối soát writer và fault", err)
	if assignments != notifications || assignments != assignedTasks || invalid != 0 {
		t.Fatal("phân công/thông báo hoặc rollback fault không khớp")
	}
	t.Logf("Assignment UI cleanup: assignments=%d notifications=%d assignedTasks=%d lostResponses=%d; bước browser ghi riêng", assignments, notifications, assignedTasks, lostResponses.Load())
}

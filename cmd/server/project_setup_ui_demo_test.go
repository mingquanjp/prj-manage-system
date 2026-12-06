//go:build integration && projectuidemo

package main

import (
	"bytes"
	"context"
	"encoding/json"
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

type projectUIMail struct{}

func (projectUIMail) SendAccount(context.Context, string, organization.TemporaryPassword) (organization.MailStatus, error) {
	return organization.MailFailed, nil
}

// TestProjectSetupUIDemoServer phục vụ browser opt-in trên DB case do authdb sở hữu.
// Marker và signal chỉ tác động fixture test, không thêm endpoint production.
func TestProjectSetupUIDemoServer(t *testing.T) {
	origin := "http://127.0.0.1:5174"
	if os.Getenv("PROJECT_UI_TEST_PORT") == "5175" {
		origin = "http://127.0.0.1:5175"
	}
	f := authdb.NewFixture(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	authdb.Require(t, "hash fixture dự án", err)
	f.PasswordHash = string(hash)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "pm@example.invalid"})
	ptcm := f.AddAccount(t, authdb.AccountOptions{Email: "ptcm@example.invalid"})
	employee := f.AddAccount(t, authdb.AccountOptions{Email: "employee@example.invalid"})
	hr := f.AddAccount(t, authdb.AccountOptions{Email: "hr@example.invalid", Roles: []string{"HR"}})
	admin := f.AddAccount(t, authdb.AccountOptions{Email: "admin@example.invalid", Roles: []string{"ADMIN"}})
	limited := f.AddAccount(t, authdb.AccountOptions{Email: "limited@example.invalid", Roles: []string{"DIRECTOR"}, MustChangePassword: true})
	for _, row := range []struct {
		account authdb.Account
		name    string
	}{
		{director, "Giám đốc kiểm dự án"}, {pm, "Quản lý dự án"}, {ptcm, "Phụ trách chuyên môn"},
		{employee, "Nhân viên ngoài dự án"}, {hr, "HR kiểm phân quyền"}, {admin, "Admin kiểm phân quyền"},
		{limited, "Tài khoản phải đổi mật khẩu"},
	} {
		_, err = f.DB.Conn.Exec(t.Context(), `UPDATE employees SET fullname=$2 WHERE employee_id=$1`, row.account.EmployeeID, row.name)
		authdb.Require(t, "tên tài khoản fixture dự án", err)
	}
	// Các ứng viên ở trang sau có user liên kết thật; không gọi đây là tài khoản được cấp qua email.
	for i := 1; i <= 23; i++ {
		f.AddAccount(t, authdb.AccountOptions{Email: fmt.Sprintf("candidate%02d@example.invalid", i)})
	}
	pool := f.DB.Pool(t)
	projectRepo, err := postgres.NewProjectRepository(pool, 10*time.Second)
	authdb.Require(t, "adapter dự án cho fixture", err)
	projects := ps.NewService(projectRepo)
	structureRepo, err := postgres.NewProjectStructureRepository(pool, 10*time.Second)
	authdb.Require(t, "adapter cấu trúc cho fixture", err)
	structure := st.NewService(structureRepo)
	createProject := func(code, name string, manager authdb.Account) ps.Info {
		t.Helper()
		project, createErr := projects.Create(t.Context(), ps.CreateCommand{
			ActorID: director.UserID, PMEmployeeID: manager.EmployeeID,
			Code: code, Name: name, StartDate: "2026-12-01", EndDate: "2026-12-31", Priority: "HIGH",
		})
		authdb.Require(t, "tạo fixture bằng adapter dự án", createErr)
		return project
	}
	mainProject := createProject("PST-MAIN", "Dự án kiểm cấu trúc", pm)
	_, err = projects.Appoint(t.Context(), ps.AppointCommand{ActorID: pm.UserID, ProjectID: mainProject.ID, EmployeeID: ptcm.EmployeeID})
	authdb.Require(t, "chỉ định PTCM bằng adapter", err)
	otherProject := createProject("PST-OTHER", "Dự án đối chiếu URL", pm)
	_, err = projects.Appoint(t.Context(), ps.AppointCommand{ActorID: pm.UserID, ProjectID: otherProject.ID, EmployeeID: ptcm.EmployeeID})
	authdb.Require(t, "PTCM cùng đọc được dự án đối chiếu", err)
	selfProject := createProject("PST-SELF", "PM kiêm phụ trách chuyên môn", pm)
	_, err = projects.Appoint(t.Context(), ps.AppointCommand{ActorID: pm.UserID, ProjectID: selfProject.ID, EmployeeID: pm.EmployeeID})
	authdb.Require(t, "PM tự kiêm qua adapter", err)
	closedProject := createProject("PST-CLOSED", "Dự án đóng chỉ đọc", pm)
	_, err = projects.Appoint(t.Context(), ps.AppointCommand{ActorID: pm.UserID, ProjectID: closedProject.ID, EmployeeID: ptcm.EmployeeID})
	authdb.Require(t, "PTCM fixture dự án đóng", err)

	var categoryID int
	err = pool.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name) VALUES('Kỹ năng kiểm dự án') RETURNING category_id`).Scan(&categoryID)
	authdb.Require(t, "nhóm kỹ năng fixture dự án", err)
	var firstSkill, lastSkill int
	for i := 1; i <= 125; i++ {
		var id int
		err = pool.QueryRow(t.Context(), `INSERT INTO skills(category_id,skill_name) VALUES($1,$2) RETURNING skill_id`, categoryID, fmt.Sprintf("Kỹ năng dự án %03d", i)).Scan(&id)
		authdb.Require(t, "kỹ năng đủ nhiều trang picker", err)
		if i == 1 {
			firstSkill = id
		}
		lastSkill = id
	}
	var lastGroup st.Group
	for i := 1; i <= 25; i++ {
		lastGroup, err = structure.CreateGroup(t.Context(), st.GroupCommand{
			ActorID: ptcm.UserID, ProjectID: mainProject.ID, Changes: st.GroupValues{Name: fmt.Sprintf("Nhóm công việc %02d", i)},
		})
		authdb.Require(t, "nhóm đủ nhiều trang picker", err)
	}
	createTask := func(projectID, groupID int, code string, actorID int) st.TaskDetail {
		t.Helper()
		task, createErr := structure.CreateTask(t.Context(), st.TaskCommand{
			ActorID: actorID, ProjectID: projectID,
			Changes: st.Spec{GroupID: groupID, Code: code, Name: "Đặc tả " + code,
				Description: "Đầu ra tổng hợp cho kiểm UI.", Criteria: "Kiểm được nội dung và yêu cầu kỹ năng.",
				Estimate: "2.50", Priority: "MEDIUM", Requirements: []st.RequirementValue{
					{SkillID: firstSkill, Level: "BASIC", Weight: 1, Mandatory: false},
					{SkillID: lastSkill, Level: "ADVANCED", Weight: 5, Mandatory: true},
				}},
		})
		authdb.Require(t, "tạo task bằng adapter thật", createErr)
		return task
	}
	outsidePageTask := createTask(mainProject.ID, lastGroup.ID, "PST-OUTSIDE", ptcm.UserID)
	frozenTask := createTask(mainProject.ID, lastGroup.ID, "PST-FROZEN", ptcm.UserID)
	otherGroup, err := structure.CreateGroup(t.Context(), st.GroupCommand{ActorID: ptcm.UserID, ProjectID: otherProject.ID, Changes: st.GroupValues{Name: "Nhóm dự án khác"}})
	authdb.Require(t, "nhóm dự án đối chiếu URL", err)
	otherTask := createTask(otherProject.ID, otherGroup.ID, "PST-CROSS", ptcm.UserID)
	// Trạng thái đóng/đã từng giao chỉ là fixture guard, không kiểm adapter lifecycle/phân công chưa có.
	_, err = pool.Exec(t.Context(), `UPDATE projects SET status='CLOSED' WHERE project_id=$1`, closedProject.ID)
	authdb.Require(t, "dự án đóng fixture", err)
	_, err = pool.Exec(t.Context(), `UPDATE tasks SET first_assigned_at=clock_timestamp() WHERE task_id=$1`, frozenTask.ID)
	authdb.Require(t, "task frozen dù đang chờ phân công", err)
	_, err = pool.Exec(t.Context(), `
CREATE FUNCTION pst_ui_write_failure() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_TABLE_NAME='projects' THEN
  IF NEW.project_code='PST_UI_DB' OR NEW.project_name='PST_UI_DB' THEN RAISE EXCEPTION 'fixture write timeout' USING ERRCODE='57014'; END IF;
 ELSIF TG_TABLE_NAME='task_groups' THEN
  IF NEW.group_name='PST_UI_DB' THEN RAISE EXCEPTION 'fixture write timeout' USING ERRCODE='57014'; END IF;
 ELSIF TG_TABLE_NAME='tasks' THEN
  IF NEW.task_code='PST_UI_DB' OR NEW.task_name='PST_UI_DB' THEN RAISE EXCEPTION 'fixture write timeout' USING ERRCODE='57014'; END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER pst_ui_write_failure BEFORE INSERT OR UPDATE ON projects FOR EACH ROW EXECUTE FUNCTION pst_ui_write_failure();
CREATE TRIGGER pst_ui_write_failure BEFORE INSERT OR UPDATE ON task_groups FOR EACH ROW EXECUTE FUNCTION pst_ui_write_failure();
CREATE TRIGGER pst_ui_write_failure BEFORE INSERT OR UPDATE ON tasks FOR EACH ROW EXECUTE FUNCTION pst_ui_write_failure();`)
	authdb.Require(t, "fault write PostgreSQL có kiểm soát", err)

	handler, err := app.AuthHandlerWithMail(&config.Config{AppEnv: "dev", AppOrigin: origin, SessionTTL: 8 * time.Hour}, pool, systemClock{}, projectUIMail{})
	authdb.Require(t, "lắp API dự án cho UI", err)
	var meUnavailable, readUnavailable, loseNextMutation atomic.Bool
	var lostResponses atomic.Uint64
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.URL.Path == "/api/auth/me" && meUnavailable.Load()) ||
			(r.Method == http.MethodGet && readUnavailable.Load() && (strings.HasPrefix(r.URL.Path, "/api/projects") || strings.HasPrefix(r.URL.Path, "/api/tasks/"))) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"code":"SERVICE_UNAVAILABLE","message":"Dịch vụ fixture tạm không sẵn sàng","request_id":"pst-ui-read-fault"}`)
			return
		}
		if (r.Method != http.MethodPost && r.Method != http.MethodPatch) ||
			(!strings.HasPrefix(r.URL.Path, "/api/projects") && !strings.HasPrefix(r.URL.Path, "/api/tasks/") && !strings.HasPrefix(r.URL.Path, "/api/task-groups/")) {
			handler.ServeHTTP(w, r)
			return
		}
		body, readErr := io.ReadAll(io.LimitReader(r.Body, 65538))
		if readErr != nil {
			http.Error(w, "fixture body unavailable", http.StatusInternalServerError)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		var input struct {
			ProjectCode string `json:"project_code"`
			TaskCode    string `json:"task_code"`
			GroupName   string `json:"group_name"`
			Changes     struct {
				TaskName  string `json:"task_name"`
				GroupName string `json:"group_name"`
			} `json:"changes"`
		}
		_ = json.Unmarshal(body, &input)
		lost := loseNextMutation.Swap(false) || input.ProjectCode == "PST_UI_LOST" || input.TaskCode == "PST_UI_LOST" || input.GroupName == "PST_UI_LOST" || input.Changes.TaskName == "PST_UI_LOST" || input.Changes.GroupName == "PST_UI_LOST"
		if !lost {
			handler.ServeHTTP(w, r)
			return
		}
		output := httptest.NewRecorder()
		handler.ServeHTTP(output, r)
		if output.Code == http.StatusCreated || output.Code == http.StatusOK {
			// Handler xác nhận commit trước khi đóng socket; đây không phải outage mạng thực.
			connection, _, hijackErr := w.(http.Hijacker).Hijack()
			if hijackErr == nil {
				lostResponses.Add(1)
				_ = connection.Close()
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
	authdb.Require(t, "mở loopback UI dự án", err)
	server := &http.Server{Handler: wrapped, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second}
	defer server.Close()
	result := make(chan error, 1)
	go func() { result <- server.Serve(listener) }()
	ctx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGUSR1)
	defer stop()
	responsibilitySignal := make(chan os.Signal, 1)
	signal.Notify(responsibilitySignal, syscall.SIGUSR2)
	defer signal.Stop(responsibilitySignal)
	limitedSignal := make(chan os.Signal, 1)
	signal.Notify(limitedSignal, syscall.SIGHUP)
	defer signal.Stop(limitedSignal)
	readSignal := make(chan os.Signal, 1)
	signal.Notify(readSignal, syscall.SIGALRM)
	defer signal.Stop(readSignal)
	lostSignal := make(chan os.Signal, 1)
	signal.Notify(lostSignal, syscall.SIGQUIT)
	defer signal.Stop(lostSignal)
	timer := time.NewTimer(50 * time.Minute)
	defer timer.Stop()
	t.Logf("Project UI ready: loopback18080 origin=%s PID=%d; stop SIGUSR1; SIGUSR2 responsibility cycle; SIGHUP PTCM limited; SIGALRM GET503; SIGQUIT lose next mutation response", origin, os.Getpid())
	t.Logf("Project fixture: main=%d other=%d self=%d closed=%d; task outsidePage=%d frozen=%d crossProject=%d; lastGroup=%d skills=%d..%d", mainProject.ID, otherProject.ID, selfProject.ID, closedProject.ID, outsidePageTask.ID, frozenTask.ID, otherTask.ID, lastGroup.ID, firstSkill, lastSkill)
	t.Logf("Project fixture actor IDs: director=%d/%d PM=%d/%d PTCM=%d/%d outsider=%d/%d", director.UserID, director.EmployeeID, pm.UserID, pm.EmployeeID, ptcm.UserID, ptcm.EmployeeID, employee.UserID, employee.EmployeeID)
	t.Log("SIGUSR2 cycle main project: 0 PM/ PTCM -> 1 PM kiêm PTCM -> 2 PM/ PTCM -> 3 Giám đốc làm PM/ PTCM -> 0 restore; stages1–3 me503")
	stage, isLimited := 0, false
	running := true
	for running {
		select {
		case <-ctx.Done():
			running = false
		case <-timer.C:
			running = false
		case <-responsibilitySignal:
			stage = (stage + 1) % 4
			managerID, leadID := pm.EmployeeID, ptcm.EmployeeID
			if stage == 1 {
				leadID = pm.EmployeeID
			}
			if stage == 3 {
				managerID = director.EmployeeID
			}
			_, err = pool.Exec(t.Context(), `UPDATE projects SET pm_employee_id=$2,technical_lead_employee_id=$3 WHERE project_id=$1`, mainProject.ID, managerID, leadID)
			authdb.Require(t, "đổi trách nhiệm hiện hành fixture", err)
			meUnavailable.Store(stage != 0 || isLimited)
			t.Logf("Project fixture stage=%d me503=%t", stage, meUnavailable.Load())
		case <-limitedSignal:
			isLimited = !isLimited
			_, err = pool.Exec(t.Context(), `UPDATE users SET must_change_password=$2 WHERE user_id=$1`, ptcm.UserID, isLimited)
			authdb.Require(t, "đổi limited PTCM fixture", err)
			meUnavailable.Store(stage != 0 || isLimited)
			t.Logf("Project fixture limited=%t me503=%t", isLimited, meUnavailable.Load())
		case <-readSignal:
			readUnavailable.Store(!readUnavailable.Load())
			t.Logf("Project fixture GET503=%t", readUnavailable.Load())
		case <-lostSignal:
			loseNextMutation.Store(true)
			t.Log("Project fixture: mất phản hồi của mutation dự án kế tiếp nếu lưu thành công")
		case serveErr := <-result:
			if serveErr != http.ErrServerClosed {
				t.Fatal("server UI dự án lỗi")
			}
			running = false
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	authdb.Require(t, "dừng server trước đối soát fixture dự án", server.Shutdown(shutdown))
	var invalidWrites, projectCount, taskCount, audits int
	err = pool.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM projects WHERE project_code='PST_UI_DB' OR project_name='PST_UI_DB')+
 (SELECT count(*) FROM task_groups WHERE group_name='PST_UI_DB')+
 (SELECT count(*) FROM tasks WHERE task_code='PST_UI_DB' OR task_name='PST_UI_DB'),
 (SELECT count(*) FROM projects),(SELECT count(*) FROM tasks),
 (SELECT count(*) FROM audit_events WHERE entity_type IN ('PROJECT','TASK_GROUP','TASK'))`).Scan(&invalidWrites, &projectCount, &taskCount, &audits)
	authdb.Require(t, "đối soát rollback và số bản ghi dự án", err)
	if invalidWrites != 0 {
		t.Fatal("fault write để lại dữ liệu đã bị từ chối")
	}
	var invalidHistories int
	err = pool.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM projects p WHERE (SELECT count(*) FROM project_status_history h WHERE h.project_id=p.project_id AND h.old_status IS NULL)<>1)+
 (SELECT count(*) FROM tasks t WHERE (SELECT count(*) FROM task_status_history h WHERE h.task_id=t.task_id AND h.old_status IS NULL)<>1)`).Scan(&invalidHistories)
	authdb.Require(t, "đối soát history khởi tạo dự án và task", err)
	if invalidHistories != 0 {
		t.Fatal("project hoặc task thiếu/nhân history khởi tạo")
	}
	t.Logf("Project UI đối soát: projects=%d tasks=%d audits=%d lostResponses=%d; browser steps ghi riêng", projectCount, taskCount, audits, lostResponses.Load())
}

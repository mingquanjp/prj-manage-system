//go:build integration && profileuidemo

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
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"ai-staffing/internal/app"
	"ai-staffing/internal/config"
	"ai-staffing/internal/repository/postgres"
	pc "ai-staffing/internal/service/profilechange"
	sk "ai-staffing/internal/service/skillchange"
	"ai-staffing/internal/testutil/authdb"
	"golang.org/x/crypto/bcrypt"
)

// TestSkillRequestUIDemoServer phục vụ browser opt-in trên DB case do authdb sở hữu.
// Signal và marker chỉ điều khiển fixture trong test, không thêm endpoint production.
func TestSkillRequestUIDemoServer(t *testing.T) {
	origin := "http://127.0.0.1:5174"
	if os.Getenv("SKILL_UI_TEST_PORT") == "5175" {
		origin = "http://127.0.0.1:5175"
	}
	f := authdb.NewFixture(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	authdb.Require(t, "hash fixture UI đề nghị kỹ năng", err)
	f.PasswordHash = string(hash)
	employee := f.AddAccount(t, authdb.AccountOptions{Email: "employee@example.invalid"})
	director := f.AddAccount(t, authdb.AccountOptions{Email: "director@example.invalid", Roles: []string{"DIRECTOR"}})
	director2 := f.AddAccount(t, authdb.AccountOptions{Email: "director2@example.invalid", Roles: []string{"DIRECTOR"}})
	hr := f.AddAccount(t, authdb.AccountOptions{Email: "hr@example.invalid", Roles: []string{"HR"}})
	admin := f.AddAccount(t, authdb.AccountOptions{Email: "admin@example.invalid", Roles: []string{"ADMIN"}})
	limited := f.AddAccount(t, authdb.AccountOptions{Email: "limited@example.invalid", Roles: []string{"DIRECTOR", "ADMIN"}, MustChangePassword: true})
	inactiveTarget := f.AddAccount(t, authdb.AccountOptions{Email: "inactive@example.invalid"})
	for _, account := range []struct {
		account authdb.Account
		name    string
	}{
		{employee, "Nhân viên kiểm kỹ năng"}, {director, "Giám đốc duyệt một"},
		{director2, "Giám đốc duyệt hai"}, {hr, "HR kiểm phân quyền"},
		{admin, "Admin kiểm phân quyền"}, {limited, "Tài khoản phải đổi mật khẩu"},
		{inactiveTarget, "Nhân viên ngừng hoạt động"},
	} {
		_, err = f.DB.Conn.Exec(t.Context(), `UPDATE employees SET fullname=$2 WHERE employee_id=$1`, account.account.EmployeeID, account.name)
		authdb.Require(t, "đặt tên fixture kỹ năng", err)
	}

	var categoryID int
	err = f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name) VALUES ('Kỹ năng kiểm browser') RETURNING category_id`).Scan(&categoryID)
	authdb.Require(t, "nhóm fixture đề nghị kỹ năng", err)
	skills := make(map[int]int, 125)
	names := map[int]string{
		1: "A01 - Cơ bản chưa cung cấp năm", 2: "A02 - Cơ bản không năm",
		23: "C01 - Đề nghị đã chấp thuận", 24: "C02 - Đề nghị đã từ chối",
		25: "C03 - Giám đốc tự đề nghị", 26: "C04 - Nhân viên ngừng hoạt động",
		27: "C05 - Đối chiếu dữ liệu cũ", 28: "C06 - Hai cửa sổ cùng duyệt",
		29: "C07 - Mất phản hồi quyết định", 30: "C08 - Lỗi ghi PostgreSQL",
		31: "C09 - Phiên bản cũ", 32: "C10 - Tự gửi mới",
		122: "Y99 - Chọn kỹ năng ngoài trang 100", 125: "Z99 - Ghi chú nguyên bản cuối trang",
	}
	for i := 1; i <= 125; i++ {
		name, ok := names[i]
		if !ok {
			name = fmt.Sprintf("D%03d - Kỹ năng phân trang", i)
			if i <= 21 {
				name = fmt.Sprintf("B%03d - Năng lực chính thức", i)
			}
		}
		var id int
		err = f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skills(skill_name,category_id) VALUES ($1,$2) RETURNING skill_id`, name, categoryID).Scan(&id)
		authdb.Require(t, "kỹ năng nhiều trang cho picker", err)
		skills[i] = id
	}
	// SQL chỉ dựng official đầu vào, không thay cho bằng chứng approve thật bên dưới.
	for i := 1; i <= 21; i++ {
		var years *string
		if i == 2 {
			zero := "0.0"
			years = &zero
		}
		_, err = f.DB.Conn.Exec(t.Context(), `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,approved_by,approved_at) VALUES ($1,$2,'BASIC',$3,$4,clock_timestamp())`, employee.EmployeeID, skills[i], years, director.UserID)
		authdb.Require(t, "official nhiều trang và NULL khác 0", err)
	}
	legacyNote := " \u3000" + strings.Repeat("ế", 2001) + "\u0085 "
	_, err = f.DB.Conn.Exec(t.Context(), `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,note,approved_by,approved_at) VALUES ($1,$2,'BASIC',$3,$4,clock_timestamp())`, employee.EmployeeID, skills[125], legacyNote, director.UserID)
	authdb.Require(t, "official ghi chú legacy nguyên bản cuối trang", err)

	pool := f.DB.Pool(t)
	repo, err := postgres.NewSkillChangeRepository(pool, 10*time.Second)
	authdb.Require(t, "adapter seed đề nghị kỹ năng", err)
	service := sk.NewService(repo)
	keyNumber := 0
	submit := func(account authdb.Account, skill int, before *sk.Values, explanation string) sk.Detail {
		t.Helper()
		keyNumber++
		proposed := sk.Values{Level: "INTERMEDIATE"}
		if before != nil {
			proposed = *before
			proposed.Level = "ADVANCED"
		}
		detail, submitErr := service.Submit(t.Context(), sk.SubmitInput{
			ActorID: account.UserID, EmployeeID: account.EmployeeID, SkillID: skills[skill],
			Key: fmt.Sprintf("00000000-0000-4000-8000-%012d", keyNumber), Before: before,
			Proposed: proposed, Explanation: explanation,
		})
		authdb.Require(t, "seed qua submit kỹ năng thật", submitErr)
		return detail
	}
	pending := submit(employee, 1, &sk.Values{Level: "BASIC"}, "Đề nghị cập nhật mức; official có năm chưa cung cấp.")
	approved := submit(employee, 23, nil, "Căn cứ tổng hợp cho lịch sử chấp thuận.")
	_, err = service.Approve(t.Context(), sk.DecisionInput{ActorID: director.UserID, RequestID: approved.RequestID, ExpectedVersion: 1, Reason: "Đủ căn cứ tổng hợp."})
	authdb.Require(t, "seed qua approve kỹ năng thật", err)
	rejected := submit(employee, 24, nil, "Căn cứ tổng hợp cho lịch sử từ chối.")
	_, err = service.Reject(t.Context(), sk.DecisionInput{ActorID: director2.UserID, RequestID: rejected.RequestID, ExpectedVersion: 1, Reason: "Cần làm rõ căn cứ tổng hợp."})
	authdb.Require(t, "seed qua reject kỹ năng thật", err)
	own := submit(director, 25, nil, "Giám đốc không được tự quyết định đề nghị này.")
	inactive := submit(inactiveTarget, 26, nil, "Nhân viên đích ngừng hoạt động sau khi gửi.")
	_, err = pool.Exec(t.Context(), `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, inactiveTarget.EmployeeID)
	authdb.Require(t, "ngừng hoạt động target fixture sau submit", err)
	for i := 27; i <= 31; i++ {
		detail := submit(employee, i, nil, names[i])
		t.Logf("Fixture review skill=%d request=%d", skills[i], detail.RequestID)
	}
	// Lịch sử hơn một trang được tạo bằng submit/reject thật, không chèn terminal bằng SQL.
	for i := 33; i <= 54; i++ {
		detail := submit(employee, i, nil, fmt.Sprintf("Lịch sử phân trang %02d.", i-32))
		_, err = service.Reject(t.Context(), sk.DecisionInput{ActorID: director2.UserID, RequestID: detail.RequestID, ExpectedVersion: 1, Reason: "Lịch sử tổng hợp để kiểm phân trang."})
		authdb.Require(t, "seed lịch sử phân trang qua reject thật", err)
	}
	profileRepo, err := postgres.NewProfileChangeRepository(pool, 10*time.Second)
	authdb.Require(t, "adapter fixture thông báo hồ sơ", err)
	profileService := pc.NewService(profileRepo)
	profileNumber := 0
	submitProfile := func(field string, before *string, proposed string) pc.Detail {
		t.Helper()
		profileNumber++
		explanation := "Căn cứ tổng hợp để kiểm thông báo hồ sơ cùng kỹ năng."
		detail, submitErr := profileService.Submit(t.Context(), pc.SubmitInput{
			ActorID: employee.UserID, EmployeeID: employee.EmployeeID,
			Key:    fmt.Sprintf("10000000-0000-4000-8000-%012d", profileNumber),
			Before: pc.Values{field: before}, Proposed: pc.Values{field: &proposed}, Explanation: &explanation,
		})
		authdb.Require(t, "seed thông báo qua submit hồ sơ thật", submitErr)
		return detail
	}
	profileAddress := "Địa chỉ tổng hợp đã duyệt"
	profileApproved := submitProfile("address", nil, profileAddress)
	_, err = profileService.Approve(t.Context(), pc.DetailQuery{ActorID: hr.UserID, RequestID: profileApproved.RequestID})
	authdb.Require(t, "seed thông báo qua approve hồ sơ thật", err)
	profileRejected := submitProfile("address", &profileAddress, "Địa chỉ tổng hợp bị từ chối")
	_, err = profileService.Reject(t.Context(), pc.RejectInput{ActorID: hr.UserID, RequestID: profileRejected.RequestID, Reason: "Chưa đủ căn cứ tổng hợp."})
	authdb.Require(t, "seed thông báo qua reject hồ sơ thật", err)
	profileName := "Nhân viên kiểm kỹ năng"
	profilePending := submitProfile("fullname", &profileName, "Nhân viên kiểm thông báo")

	_, err = pool.Exec(t.Context(), `CREATE FUNCTION msk_ui_write_failure() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.explanation='MSK_UI_DB' OR NEW.decision_reason='MSK_UI_DB' THEN RAISE EXCEPTION 'fixture cancellation' USING ERRCODE='57014'; END IF; RETURN NEW; END $$; CREATE TRIGGER msk_ui_write_failure BEFORE INSERT OR UPDATE ON employee_skill_change_requests FOR EACH ROW EXECUTE FUNCTION msk_ui_write_failure()`)
	authdb.Require(t, "fault ghi PG cho submit và decision", err)
	handler, err := app.AuthHandlerWithMail(&config.Config{AppEnv: "dev", AppOrigin: origin, SessionTTL: 8 * time.Hour}, pool, systemClock{}, profileUIMail{})
	authdb.Require(t, "lắp API UI đề nghị kỹ năng", err)

	var meUnavailable atomic.Bool
	var lostResponses, staleWrites, versionWrites atomic.Uint64
	var notificationFault atomic.Int32
	var notificationListFailures, notificationReadFailures, notificationLostReads atomic.Uint64
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/auth/me" && meUnavailable.Load() {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"code":"SERVICE_UNAVAILABLE","message":"Fixture service unavailable","request_id":"msk-ui-me-fault"}`)
			return
		}
		notificationList := r.Method == http.MethodGet && r.URL.Path == "/api/notifications"
		notificationRead := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/notifications/") && strings.HasSuffix(r.URL.Path, "/read")
		mode := notificationFault.Load()
		if (mode == 1 && notificationList) || (mode == 2 && notificationRead) {
			// Wrapper chỉ kiểm cách UI xử lý lỗi dịch vụ; không mô phỏng DB vật lý ngừng hoạt động.
			if notificationList {
				notificationListFailures.Add(1)
			} else {
				notificationReadFailures.Add(1)
			}
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"code":"SERVICE_UNAVAILABLE","message":"Fixture service unavailable","request_id":"msk-ui-notification-fault"}`)
			return
		}
		if mode == 3 && notificationRead {
			output := httptest.NewRecorder()
			handler.ServeHTTP(output, r)
			if output.Code == http.StatusNoContent {
				// Read đã được handler xác nhận; browser phải đối soát khi không nhận được phản hồi.
				connection, _, hijackErr := w.(http.Hijacker).Hijack()
				if hijackErr == nil {
					notificationLostReads.Add(1)
					_ = connection.Close()
				}
				return
			}
			for key, values := range output.Header() {
				w.Header()[key] = values
			}
			w.WriteHeader(output.Code)
			_, _ = w.Write(output.Body.Bytes())
			return
		}
		isSubmit := r.URL.Path == fmt.Sprintf("/api/employees/%d/skill-change-requests", employee.EmployeeID)
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		requestID := 0
		if len(parts) == 4 && parts[0] == "api" && parts[1] == "skill-change-requests" && (parts[3] == "approve" || parts[3] == "reject") {
			requestID, _ = strconv.Atoi(parts[2])
		}
		if r.Method != http.MethodPost || (!isSubmit && requestID <= 0) {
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
			SkillID     int    `json:"skill_id"`
			Explanation string `json:"explanation"`
			Reason      string `json:"reason"`
		}
		_ = json.Unmarshal(body, &input)
		marker := strings.TrimSpace(input.Reason)
		if isSubmit {
			marker = strings.TrimSpace(input.Explanation)
		}
		if marker == "MSK_UI_STALE" {
			targetEmployee, targetSkill := employee.EmployeeID, input.SkillID
			if !isSubmit {
				readErr = pool.QueryRow(r.Context(), `SELECT employee_id,skill_id FROM employee_skill_change_requests WHERE request_id=$1 AND status='PENDING'`, requestID).Scan(&targetEmployee, &targetSkill)
			}
			if readErr == nil {
				// Writer độc lập mô phỏng official đổi sau khi mở form, không giả một API sửa official.
				note := fmt.Sprintf("Nền fixture đổi %d", staleWrites.Add(1))
				_, readErr = pool.Exec(r.Context(), `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,note,approved_by,approved_at) VALUES ($1,$2,'BASIC',$3,$4,clock_timestamp()) ON CONFLICT(employee_id,skill_id) DO UPDATE SET note=EXCLUDED.note`, targetEmployee, targetSkill, note, director.UserID)
			}
			if readErr != nil {
				http.Error(w, "fixture stale writer unavailable", http.StatusInternalServerError)
				return
			}
		}
		if marker == "MSK_UI_VERSION" && requestID > 0 {
			// Chỉ fixture tạo version cũ; sản phẩm không có API bổ sung nội dung pending.
			_, readErr = pool.Exec(r.Context(), `UPDATE employee_skill_change_requests SET version=version+1 WHERE request_id=$1 AND status='PENDING'`, requestID)
			if readErr != nil {
				http.Error(w, "fixture version writer unavailable", http.StatusInternalServerError)
				return
			}
			versionWrites.Add(1)
		}
		if marker != "MSK_UI_LOST" {
			handler.ServeHTTP(w, r)
			return
		}
		output := httptest.NewRecorder()
		handler.ServeHTTP(output, r)
		if output.Code == http.StatusCreated || output.Code == http.StatusOK {
			// Handler chỉ thành công sau commit xác nhận; đóng socket để browser phải GET đối soát.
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
	authdb.Require(t, "mở loopback UI đề nghị kỹ năng", err)
	server := &http.Server{Handler: wrapped, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second}
	defer server.Close()
	result := make(chan error, 1)
	go func() { result <- server.Serve(listener) }()
	ctx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGUSR1)
	defer stop()
	roleSignal := make(chan os.Signal, 1)
	signal.Notify(roleSignal, syscall.SIGUSR2)
	defer signal.Stop(roleSignal)
	limitedSignal := make(chan os.Signal, 1)
	signal.Notify(limitedSignal, syscall.SIGHUP)
	defer signal.Stop(limitedSignal)
	inactiveSignal := make(chan os.Signal, 1)
	signal.Notify(inactiveSignal, syscall.SIGQUIT)
	defer signal.Stop(inactiveSignal)
	notificationSignal := make(chan os.Signal, 1)
	signal.Notify(notificationSignal, syscall.SIGALRM)
	defer signal.Stop(notificationSignal)
	timer := time.NewTimer(50 * time.Minute)
	defer timer.Stop()
	hasDirector, isLimited, employeeActive := true, false, true
	t.Logf("Skill request UI ready: loopback18080 origin=%s PID=%d; no Gmail; stop SIGUSR1; SIGUSR2 DIRECTOR, SIGHUP limited, SIGQUIT employee ACTIVE; SIGALRM notification modes", origin, os.Getpid())
	t.Logf("Fixture users/employee: employee=%d/%d director=%d/%d director2=%d/%d inactive=%d/%d", employee.UserID, employee.EmployeeID, director.UserID, director.EmployeeID, director2.UserID, director2.EmployeeID, inactiveTarget.UserID, inactiveTarget.EmployeeID)
	t.Logf("Fixture request IDs: pending=%d approved=%d rejected=%d directorOwn=%d inactiveTarget=%d; pickerBeyond100=%d legacyOfficial=%d", pending.RequestID, approved.RequestID, rejected.RequestID, own.RequestID, inactive.RequestID, skills[122], skills[125])
	t.Logf("Fixture profile request IDs: pending=%d approved=%d rejected=%d; HR=%d/%d", profilePending.RequestID, profileApproved.RequestID, profileRejected.RequestID, hr.UserID, hr.EmployeeID)
	t.Log("Notification fault SIGALRM: 0 normal -> 1 GET503 -> 2 read503 -> 3 lost read after204 -> 0 normal")
	running := true
	for running {
		select {
		case <-ctx.Done():
			running = false
		case <-timer.C:
			running = false
		case <-roleSignal:
			query := `DELETE FROM user_roles WHERE user_id=$1 AND role_code='DIRECTOR'`
			if !hasDirector {
				query = `INSERT INTO user_roles(user_id,role_code) VALUES ($1,'DIRECTOR')`
			}
			_, err = pool.Exec(t.Context(), query, director.UserID)
			authdb.Require(t, "đổi quyền director fixture", err)
			hasDirector = !hasDirector
			meUnavailable.Store(!hasDirector || isLimited)
			t.Logf("Fixture DIRECTOR=%t me503=%t", hasDirector, meUnavailable.Load())
		case <-limitedSignal:
			isLimited = !isLimited
			_, err = pool.Exec(t.Context(), `UPDATE users SET must_change_password=$2 WHERE user_id=$1`, director.UserID, isLimited)
			authdb.Require(t, "đổi limited director fixture", err)
			meUnavailable.Store(!hasDirector || isLimited)
			t.Logf("Fixture limited=%t me503=%t", isLimited, meUnavailable.Load())
		case <-inactiveSignal:
			employeeActive = !employeeActive
			status := "INACTIVE"
			if employeeActive {
				status = "ACTIVE"
			}
			_, err = pool.Exec(t.Context(), `UPDATE employees SET employment_status=$2 WHERE employee_id=$1`, employee.EmployeeID, status)
			authdb.Require(t, "đổi trạng thái employee fixture", err)
			t.Logf("Fixture employee ACTIVE=%t", employeeActive)
		case <-notificationSignal:
			mode := (notificationFault.Load() + 1) % 4
			notificationFault.Store(mode)
			t.Logf("Fixture notification fault mode=%d", mode)
		case serveErr := <-result:
			if serveErr != http.ErrServerClosed {
				t.Fatal("server UI đề nghị kỹ năng lỗi")
			}
			running = false
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	authdb.Require(t, "dừng server trước đối soát fixture", server.Shutdown(shutdown))

	var requests, pendingCount, approvedCount, rejectedCount, badActors int
	err = pool.QueryRow(t.Context(), `SELECT count(*),count(*) FILTER(WHERE r.status='PENDING'),count(*) FILTER(WHERE r.status='APPROVED'),count(*) FILTER(WHERE r.status='REJECTED'),count(*) FILTER(WHERE r.requested_by<>e.user_id OR (r.resolved_by IS NOT NULL AND (r.resolved_by=r.requested_by OR r.resolved_by NOT IN ($1,$2)))) FROM employee_skill_change_requests r JOIN employees e ON e.employee_id=r.employee_id`, director.UserID, director2.UserID).Scan(&requests, &pendingCount, &approvedCount, &rejectedCount, &badActors)
	authdb.Require(t, "đối soát request và actor fixture", err)
	if badActors != 0 {
		t.Fatal("request sai owner hoặc actor quyết định fixture")
	}
	var invalidNotifications, notifications, invalidWrites, keys int
	err = pool.QueryRow(t.Context(), `SELECT count(*) FILTER(WHERE r.request_id IS NULL OR (n.notification_type='SKILL_CHANGE_SUBMITTED' AND (n.recipient_id=r.requested_by OR n.recipient_id NOT IN ($1,$2))) OR (n.notification_type IN ('SKILL_CHANGE_APPROVED','SKILL_CHANGE_REJECTED') AND (n.recipient_id<>r.requested_by OR n.notification_type<>'SKILL_CHANGE_'||r.status))),count(*) FROM notifications n LEFT JOIN employee_skill_change_requests r ON n.resource_type='SKILL_CHANGE_REQUEST' AND n.resource_id=r.request_id WHERE n.resource_type='SKILL_CHANGE_REQUEST'`, director.UserID, director2.UserID).Scan(&invalidNotifications, &notifications)
	authdb.Require(t, "đối soát recipient và resource thông báo", err)
	if invalidNotifications != 0 {
		t.Fatal("thông báo sai recipient hoặc trạng thái request")
	}
	err = pool.QueryRow(t.Context(), `SELECT count(*) FROM employee_skill_change_requests r WHERE (SELECT count(*) FROM notifications n WHERE n.resource_type='SKILL_CHANGE_REQUEST' AND n.resource_id=r.request_id AND n.notification_type='SKILL_CHANGE_'||r.status)<>CASE WHEN r.status='PENDING' THEN 0 ELSE 1 END OR EXISTS(SELECT 1 FROM notifications n WHERE n.resource_type='SKILL_CHANGE_REQUEST' AND n.resource_id=r.request_id GROUP BY n.recipient_id,n.notification_type HAVING count(*)>1)`).Scan(&invalidNotifications)
	authdb.Require(t, "đối soát notification terminal duy nhất", err)
	if invalidNotifications != 0 {
		t.Fatal("thiếu hoặc nhân notification quyết định")
	}
	err = pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM employee_skill_change_requests WHERE explanation='MSK_UI_DB' OR decision_reason='MSK_UI_DB')+(SELECT count(*) FROM employee_skills WHERE approved_by NOT IN ($1,$2) OR approved_at IS NULL),(SELECT count(*) FROM idempotency_records WHERE operation='SKILL_CHANGE_SUBMIT')`, director.UserID, director2.UserID).Scan(&invalidWrites, &keys)
	authdb.Require(t, "đối soát rollback fault và official actor", err)
	if invalidWrites != 0 || keys != requests {
		t.Fatal("fault để lại ghi dở hoặc idempotency không khớp request")
	}
	var catalogAudits, invalidCatalogActors, browserCreatedSkills, invalidBrowserOfficial int
	err = pool.QueryRow(t.Context(), `SELECT count(*),count(*) FILTER(WHERE actor_id IS DISTINCT FROM $1 AND actor_id IS DISTINCT FROM $2),count(DISTINCT entity_id) FILTER(WHERE entity_type='SKILL' AND operation='CREATE') FROM audit_events WHERE entity_type IN ('SKILL','SKILL_CATEGORY')`, director.UserID, director2.UserID).Scan(&catalogAudits, &invalidCatalogActors, &browserCreatedSkills)
	authdb.Require(t, "đối soát actor audit danh mục browser", err)
	if invalidCatalogActors != 0 {
		t.Fatal("audit danh mục có actor ngoài Giám đốc fixture")
	}
	// Skill tạo qua UI không có official seed hoặc writer stale, nên năng lực phải khớp lần chấp thuận cuối.
	err = pool.QueryRow(t.Context(), `WITH browser_skills AS (
 SELECT DISTINCT entity_id AS skill_id FROM audit_events
 WHERE entity_type='SKILL' AND operation='CREATE' AND actor_id IN ($1,$2)
), pairs AS (
 SELECT employee_id,skill_id FROM employee_skill_change_requests WHERE skill_id IN (SELECT skill_id FROM browser_skills)
 UNION SELECT employee_id,skill_id FROM employee_skills WHERE skill_id IN (SELECT skill_id FROM browser_skills)
)
SELECT count(*) FROM pairs p
LEFT JOIN employee_skills official USING(employee_id,skill_id)
LEFT JOIN LATERAL (
 SELECT request_id,proposed_values,resolved_by,resolved_at FROM employee_skill_change_requests r
 WHERE r.employee_id=p.employee_id AND r.skill_id=p.skill_id AND r.status='APPROVED'
 ORDER BY resolved_at DESC,request_id DESC LIMIT 1
) approved ON true
WHERE (official.employee_id IS NULL)<>(approved.request_id IS NULL)
 OR (approved.request_id IS NOT NULL AND
 ROW(official.proficiency_level::text,official.years_experience,official.note,official.approved_by,official.approved_at)
 IS DISTINCT FROM ROW(approved.proposed_values->>'proficiency_level',(approved.proposed_values->>'years_experience')::numeric,approved.proposed_values->>'note',approved.resolved_by,approved.resolved_at))`, director.UserID, director2.UserID).Scan(&invalidBrowserOfficial)
	authdb.Require(t, "đối soát official kỹ năng browser với quyết định cuối", err)
	if invalidBrowserOfficial != 0 {
		t.Fatal("official kỹ năng browser không khớp chấp thuận cuối hoặc bị đổi bởi pending/reject")
	}
	var profileRequests, profileNotifications, profileInvalid, profileKeys int
	err = pool.QueryRow(t.Context(), `SELECT count(*),count(*) FILTER(WHERE r.requested_by<>e.user_id OR r.employee_id<>$1 OR (r.resolved_by IS NOT NULL AND r.resolved_by<>$2)) FROM employee_profile_change_requests r JOIN employees e ON e.employee_id=r.employee_id`, employee.EmployeeID, hr.UserID).Scan(&profileRequests, &profileInvalid)
	authdb.Require(t, "đối soát actor request hồ sơ", err)
	if profileInvalid != 0 {
		t.Fatal("request hồ sơ sai owner hoặc actor fixture")
	}
	err = pool.QueryRow(t.Context(), `SELECT count(*),count(*) FILTER(WHERE r.request_id IS NULL OR (n.notification_type='PROFILE_CHANGE_SUBMITTED' AND n.recipient_id<>$1) OR (n.notification_type IN ('PROFILE_CHANGE_APPROVED','PROFILE_CHANGE_REJECTED') AND (n.recipient_id<>r.requested_by OR n.notification_type<>'PROFILE_CHANGE_'||r.status))) FROM notifications n LEFT JOIN employee_profile_change_requests r ON n.resource_id=r.request_id WHERE n.resource_type='PROFILE_CHANGE_REQUEST'`, hr.UserID).Scan(&profileNotifications, &profileInvalid)
	authdb.Require(t, "đối soát recipient thông báo hồ sơ", err)
	if profileInvalid != 0 {
		t.Fatal("thông báo hồ sơ sai recipient hoặc trạng thái request")
	}
	err = pool.QueryRow(t.Context(), `SELECT count(*) FROM employee_profile_change_requests r WHERE (SELECT count(*) FROM notifications n WHERE n.resource_type='PROFILE_CHANGE_REQUEST' AND n.resource_id=r.request_id AND n.notification_type='PROFILE_CHANGE_'||r.status)<>CASE WHEN r.status='PENDING' THEN 0 ELSE 1 END OR EXISTS(SELECT 1 FROM notifications n WHERE n.resource_type='PROFILE_CHANGE_REQUEST' AND n.resource_id=r.request_id GROUP BY n.recipient_id,n.notification_type HAVING count(*)>1)`).Scan(&profileInvalid)
	authdb.Require(t, "đối soát thông báo quyết định hồ sơ duy nhất", err)
	err = pool.QueryRow(t.Context(), `SELECT count(*) FROM idempotency_records WHERE operation='PROFILE_CHANGE_SUBMIT'`).Scan(&profileKeys)
	authdb.Require(t, "đối soát key request hồ sơ", err)
	if profileInvalid != 0 || profileKeys != profileRequests {
		t.Fatal("thông báo quyết định hồ sơ hoặc key bị thiếu/nhân")
	}
	t.Logf("Catalog UI đối soát: audits=%d browserCreatedSkills=%d; official khớp chấp thuận cuối, chưa chấp thuận giữ absence", catalogAudits, browserCreatedSkills)
	t.Logf("Notification UI đối soát: profileRequests=%d profileNotifications=%d profileKeys=%d; list503=%d read503=%d lostRead204=%d", profileRequests, profileNotifications, profileKeys, notificationListFailures.Load(), notificationReadFailures.Load(), notificationLostReads.Load())
	t.Logf("Skill request UI đối soát: requests=%d pending=%d approved=%d rejected=%d notifications=%d keys=%d; lostResponses=%d staleWrites=%d versionWrites=%d; browser steps ghi riêng", requests, pendingCount, approvedCount, rejectedCount, notifications, keys, lostResponses.Load(), staleWrites.Load(), versionWrites.Load())
}

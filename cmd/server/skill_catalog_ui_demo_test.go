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
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"ai-staffing/internal/app"
	"ai-staffing/internal/config"
	"ai-staffing/internal/testutil/authdb"
	"golang.org/x/crypto/bcrypt"
)

// TestSkillCatalogUIDemoServer giữ dữ liệu/fault trong DB case sở hữu; không mở cổng điều khiển production.
func TestSkillCatalogUIDemoServer(t *testing.T) {
	f := authdb.NewFixture(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	authdb.Require(t, "hash fixture UI danh mục kỹ năng", err)
	f.PasswordHash = string(hash)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "director@example.invalid", Roles: []string{"DIRECTOR"}})
	employee := f.AddAccount(t, authdb.AccountOptions{Email: "employee@example.invalid"})
	f.AddAccount(t, authdb.AccountOptions{Email: "hr@example.invalid", Roles: []string{"HR"}})
	f.AddAccount(t, authdb.AccountOptions{Email: "admin@example.invalid", Roles: []string{"ADMIN"}})
	f.AddAccount(t, authdb.AccountOptions{Email: "limited@example.invalid", Roles: []string{"DIRECTOR", "ADMIN"}, MustChangePassword: true})
	var categoryID, skillID int
	err = f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name) VALUES ('Nền tảng') RETURNING category_id`).Scan(&categoryID)
	authdb.Require(t, "nhóm tham chiếu UI", err)
	err = f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skills(skill_name,category_id) VALUES ('Kỹ năng đang sử dụng',$1) RETURNING skill_id`, categoryID).Scan(&skillID)
	authdb.Require(t, "kỹ năng tham chiếu UI", err)
	_, err = f.DB.Conn.Exec(t.Context(), `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,approved_by,approved_at) VALUES ($1,$2,'BASIC',$3,now())`, employee.EmployeeID, skillID, director.UserID)
	authdb.Require(t, "năng lực fixture tham chiếu UI", err)
	for i := 1; i <= 101; i++ {
		_, err = f.DB.Conn.Exec(t.Context(), `INSERT INTO skill_categories(category_name) VALUES ($1)`, fmt.Sprintf("Nhóm thử %03d", i))
		authdb.Require(t, "nhóm nhiều trang cho picker", err)
	}
	_, err = f.DB.Conn.Exec(t.Context(), `CREATE FUNCTION msk53_ui_failure() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF (to_jsonb(NEW)->>'skill_name'='MSK53_DB' OR to_jsonb(NEW)->>'category_name'='MSK53_DB') THEN RAISE EXCEPTION 'fixture cancellation' USING ERRCODE='57014'; END IF; RETURN NEW; END $$; CREATE TRIGGER msk53_skill_failure BEFORE INSERT OR UPDATE ON skills FOR EACH ROW EXECUTE FUNCTION msk53_ui_failure(); CREATE TRIGGER msk53_category_failure BEFORE INSERT OR UPDATE ON skill_categories FOR EACH ROW EXECUTE FUNCTION msk53_ui_failure()`)
	authdb.Require(t, "fault PG UI kỹ năng", err)
	handler, err := app.AuthHandlerWithMail(&config.Config{AppEnv: "dev", AppOrigin: "http://127.0.0.1:5174", SessionTTL: 8 * time.Hour}, f.DB.Pool(t), systemClock{}, profileUIMail{})
	authdb.Require(t, "lắp API UI kỹ năng", err)
	var meUnavailable atomic.Bool
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/auth/me" && meUnavailable.Load() {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"code":"SERVICE_UNAVAILABLE","message":"Fixture service unavailable","request_id":"msk53-ui-fault"}`)
			return
		}
		isCatalog := r.URL.Path == "/api/skills" || strings.HasPrefix(r.URL.Path, "/api/skills/") || r.URL.Path == "/api/skill-categories" || strings.HasPrefix(r.URL.Path, "/api/skill-categories/")
		if !isCatalog || (r.Method != http.MethodPost && r.Method != http.MethodPatch) {
			handler.ServeHTTP(w, r)
			return
		}
		body, readErr := io.ReadAll(io.LimitReader(r.Body, 8194))
		if readErr != nil {
			http.Error(w, "test body", http.StatusInternalServerError)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		var input struct {
			Name string `json:"name"`
		}
		_ = json.Unmarshal(body, &input)
		if input.Name != "MSK53_LOST" {
			handler.ServeHTTP(w, r)
			return
		}
		output := httptest.NewRecorder()
		handler.ServeHTTP(output, r)
		if output.Code == http.StatusOK || output.Code == http.StatusCreated {
			connection, _, hijackErr := w.(http.Hijacker).Hijack()
			if hijackErr == nil {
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
	authdb.Require(t, "mở loopback UI kỹ năng", err)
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
	timer := time.NewTimer(50 * time.Minute)
	defer timer.Stop()
	hasDirector := true
	isLimited := false
	t.Logf("Skill catalog UI test ready: 18080 PID=%d; no Gmail; stop SIGUSR1; SIGUSR2 toggles DIRECTOR, SIGHUP toggles limited; both affect me503", os.Getpid())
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
			_, err = f.DB.Pool(t).Exec(t.Context(), query, director.UserID)
			authdb.Require(t, "đổi quyền fixture kỹ năng", err)
			hasDirector = !hasDirector
			meUnavailable.Store(!hasDirector || isLimited)
			t.Logf("Fixture DIRECTOR enabled=%t; me503=%t", hasDirector, meUnavailable.Load())
		case <-limitedSignal:
			isLimited = !isLimited
			_, err = f.DB.Pool(t).Exec(t.Context(), `UPDATE users SET must_change_password=$2 WHERE user_id=$1`, director.UserID, isLimited)
			authdb.Require(t, "đổi cổng limited fixture kỹ năng", err)
			meUnavailable.Store(!hasDirector || isLimited)
			t.Logf("Fixture limited=%t; me503=%t", isLimited, meUnavailable.Load())
		case serveErr := <-result:
			if serveErr != http.ErrServerClosed {
				t.Fatal("server UI kỹ năng lỗi")
			}
			running = false
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
	var audits, badActors int
	err = f.DB.Pool(t).QueryRow(t.Context(), `SELECT count(*),count(*) FILTER (WHERE actor_id<>$1) FROM audit_events WHERE entity_type IN ('SKILL','SKILL_CATEGORY')`, director.UserID).Scan(&audits, &badActors)
	authdb.Require(t, "đối soát audit danh mục UI", err)
	if badActors != 0 {
		t.Fatal("audit danh mục sai actor fixture")
	}
	t.Logf("Skill catalog UI đối soát: %d audits, actor fixture matched; browser steps ghi riêng", audits)
}

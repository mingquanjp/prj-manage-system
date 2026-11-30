//go:build integration

package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	"ai-staffing/internal/service/auth"
	sk "ai-staffing/internal/service/skillchange"
	"ai-staffing/internal/testutil/authdb"
	"github.com/jackc/pgx/v5"
)

func skillPGHTTPRouter(t *testing.T, f *authdb.Fixture, db interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}, timeout time.Duration) http.Handler {
	t.Helper()
	clock := csrfTestClock{time.Now().UTC()}
	repo := postgres.NewAuthRepository(f.DB.Conn, clock)
	requests, err := postgres.NewSkillChangeRepository(db, timeout)
	authdb.Require(t, "dựng repository kỹ năng", err)
	h, err := NewAuthRouter(fakeHealth{}, "dev", loginTestOrigin, AuthServices{Sessions: auth.NewService(repo, clock), Login: auth.NewLoginService(repo, clock, 8*time.Hour), PasswordChange: auth.NewPasswordChangeService(repo, clock), Clock: clock, SkillChanges: sk.NewService(requests)})
	authdb.Require(t, "dựng HTTP với PostgreSQL", err)
	return h
}
func skillHTTPFixture(t *testing.T) (*authdb.Fixture, authdb.Account, authdb.Account, int) {
	t.Helper()
	f := authdb.NewFixture(t)
	self := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "skill-self@example.invalid"})
	director := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: "skill-director@example.invalid", Roles: []string{"DIRECTOR", "ADMIN", "HR"}})
	var category, skill int
	authdb.Require(t, "nhóm tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skill_categories(category_name) VALUES ('Nhóm tổng hợp') RETURNING category_id`).Scan(&category))
	authdb.Require(t, "kỹ năng tổng hợp", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO skills(skill_name,category_id) VALUES ('Kỹ năng tổng hợp',$1) RETURNING skill_id`, category).Scan(&skill))
	return f, self, director, skill
}
func skillHTTPBody(skill int) string {
	return fmt.Sprintf(`{"skill_id":%d,"expected_before_values":null,"proposed_values":{"proficiency_level":"BASIC","years_experience":null,"note":null},"explanation":"Giải trình tổng hợp"}`, skill)
}
func skillHTTPSubmitPath(a authdb.Account) string {
	return fmt.Sprintf("/api/employees/%d/skill-change-requests", a.EmployeeID)
}
func skillHTTPOfficialPath(a authdb.Account) string {
	return fmt.Sprintf("/api/employees/%d/skills", a.EmployeeID)
}

const skillPGHTTPDecision = `{"expected_request_version":1,"reason":"Có căn cứ tổng hợp","expert_opinion":"Ý kiến tổng hợp"}`

func TestSkillChangeHTTPSixRoutesPersistReplayAndDTO(t *testing.T) {
	f, self, director, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	body := skillHTTPBody(skill)
	w := pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), body, 1, 201, "")
	id := pcaHTTPID(t, w)
	var detail map[string]json.RawMessage
	authdb.Require(t, "detail allowlist", json.Unmarshal(w.Body.Bytes(), &detail))
	if len(detail) != 18 || string(detail["before_values"]) != "null" || string(detail["current_values"]) != "null" || string(detail["resolved_by"]) != "null" {
		t.Fatal("detail sai allowlist hoặc NULL")
	}
	if pcaHTTPCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 || pcaHTTPCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1`, director.UserID) != 1 {
		t.Fatal("pending sửa official hoặc sai recipient")
	}
	if pcaHTTPID(t, pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), body, 1, 201, "")) != id {
		t.Fatal("replay sai ID")
	}
	pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), body, 2, 409, "PENDING_REQUEST_EXISTS")
	pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), strings.Replace(body, "Giải trình tổng hợp", "Khác payload", 1), 1, 409, "IDEMPOTENCY_CONFLICT")
	path := "/api/skill-change-requests/" + strconv.Itoa(id)
	pcaHTTPCall(t, h, self, "GET", path, "", 0, 200, "")
	pcaHTTPCall(t, h, director, "GET", path+"?scope=review", "", 0, 200, "")
	for _, query := range []struct {
		actor        authdb.Account
		suffix       string
		total, items int
	}{{self, "", 1, 1}, {self, "?page=99", 1, 0}, {director, "", 0, 0}, {director, "?scope=review&status=PENDING", 1, 1}} {
		w = pcaHTTPCall(t, h, query.actor, "GET", "/api/skill-change-requests"+query.suffix, "", 0, 200, "")
		var page struct {
			Total int                          `json:"total"`
			Items []map[string]json.RawMessage `json:"items"`
		}
		authdb.Require(t, "list", json.Unmarshal(w.Body.Bytes(), &page))
		if page.Total != query.total || len(page.Items) != query.items {
			t.Fatal("scope/page/total sai")
		}
		for _, item := range page.Items {
			if len(item) != 8 {
				t.Fatal("summary vượt allowlist")
			}
		}
	}
	w = pcaHTTPCall(t, h, self, "GET", skillHTTPOfficialPath(self)+"?skill_id="+strconv.Itoa(skill), "", 0, 200, "")
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Fatal("pending xuất hiện ở official")
	}
	pcaHTTPCall(t, h, director, "POST", path+"/approve", strings.Replace(skillPGHTTPDecision, `"expected_request_version":1`, `"expected_request_version":2`, 1), 0, 409, "STALE_REQUEST")
	pcaHTTPCall(t, h, director, "POST", path+"/approve", skillPGHTTPDecision, 0, 200, "")
	pcaHTTPCall(t, h, director, "POST", path+"/reject", skillPGHTTPDecision, 0, 409, "REQUEST_ALREADY_RESOLVED")
	w = pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), body, 1, 201, "")
	if pcaHTTPID(t, w) != id || !strings.Contains(w.Body.String(), `"status":"APPROVED"`) {
		t.Fatal("replay terminal sai")
	}
	w = pcaHTTPCall(t, h, self, "GET", skillHTTPOfficialPath(self), "", 0, 200, "")
	var official struct {
		Items []struct {
			Values struct {
				Years *string `json:"years_experience"`
			} `json:"values"`
			ApprovedBy int `json:"approved_by"`
		} `json:"items"`
		Total int `json:"total"`
	}
	authdb.Require(t, "official", json.Unmarshal(w.Body.Bytes(), &official))
	if official.Total != 1 || len(official.Items) != 1 || official.Items[0].Values.Years != nil || official.Items[0].ApprovedBy != director.UserID {
		t.Fatal("official sai NULL hoặc actor")
	}
	if pcaHTTPCount(t, f, `SELECT count(*) FROM notifications`) != 2 || pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events`) != 0 {
		t.Fatal("replay/decision nhân tác động")
	}
	for _, hidden := range []string{`"phone"`, `"address"`, `"company_email"`, `"password"`, `"token"`} {
		if strings.Contains(w.Body.String(), hidden) {
			t.Fatal("DTO lộ dữ liệu ngoài phạm vi")
		}
	}
}

func TestSkillChangeHTTPRightsAndCurrentSession(t *testing.T) {
	f, self, director, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	id := pcaHTTPID(t, pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), skillHTTPBody(skill), 1, 201, ""))
	path := fmt.Sprintf("/api/skill-change-requests/%d", id)
	for _, roles := range [][]string{nil, {"HR"}, {"ADMIN"}} {
		email := fmt.Sprintf("reader-%d@example.invalid", len(roles))
		if len(roles) > 0 {
			email = roles[0] + email
		}
		reader := pcaHTTPAccount(t, f, authdb.AccountOptions{Email: email, Roles: roles})
		pcaHTTPCall(t, h, reader, "GET", path, "", 0, 404, "NOT_FOUND")
		pcaHTTPCall(t, h, reader, "GET", path+"?scope=review", "", 0, 403, "FORBIDDEN")
		pcaHTTPCall(t, h, reader, "GET", "/api/skill-change-requests?scope=review", "", 0, 403, "FORBIDDEN")
		pcaHTTPCall(t, h, reader, "GET", skillHTTPOfficialPath(self), "", 0, 404, "NOT_FOUND")
		for _, action := range []string{"approve", "reject"} {
			pcaHTTPCall(t, h, reader, "POST", path+"/"+action, skillPGHTTPDecision, 0, 403, "FORBIDDEN")
		}
	}
	pcaHTTPCall(t, h, director, "GET", skillHTTPOfficialPath(self), "", 0, 404, "NOT_FOUND")
	own := pcaHTTPID(t, pcaHTTPCall(t, h, director, "POST", skillHTTPSubmitPath(director), skillHTTPBody(skill), 1, 201, ""))
	for _, action := range []string{"approve", "reject"} {
		pcaHTTPCall(t, h, director, "POST", fmt.Sprintf("/api/skill-change-requests/%d/%s", own, action), skillPGHTTPDecision, 0, 403, "FORBIDDEN")
	}
	pcaHTTPExec(t, f, `DELETE FROM user_roles WHERE user_id=$1 AND role_code='DIRECTOR'`, director.UserID)
	pcaHTTPCall(t, h, director, "GET", path+"?scope=review", "", 0, 403, "FORBIDDEN")
	pcaHTTPExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, self.UserID)
	pcaHTTPCall(t, h, self, "GET", "/api/skill-change-requests", "", 0, 403, "PASSWORD_CHANGE_REQUIRED")
	pcaHTTPExec(t, f, `UPDATE users SET must_change_password=false,status='LOCKED' WHERE user_id=$1`, self.UserID)
	pcaHTTPCall(t, h, self, "GET", path, "", 0, 401, "UNAUTHENTICATED")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/skill-change-requests", nil))
	assertCatalogHTTP(t, w, 401, "UNAUTHENTICATED")
}

func TestSkillChangeHTTPStrictBoundaryAndProtection(t *testing.T) {
	f, self, _, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	body := skillHTTPBody(skill)
	for _, bad := range []string{strings.Replace(body, `"skill_id":`, `"actor_id":1,"skill_id":`, 1), strings.Replace(body, `"skill_id":`, `"skill_id":1,"skill_id":`, 1), strings.Replace(body, `"note":null`, `"note":null,"note":"x"`, 1), strings.Replace(body, `"years_experience":null`, `"years_experience":0`, 1), strings.Replace(body, `"note":null`, `"note":"\ud800"`, 1), strings.Replace(body, `"note":null`, `"note":"\u0000"`, 1), body + `{}`, string([]byte{255}), strings.Replace(body, `"expected_before_values":null,`, "", 1)} {
		pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), bad, 1, 400, "VALIDATION_ERROR")
	}
	for _, query := range []string{"?scope=unknown", "?status=invalid", "?page=0", "?page_size=101", "?page=1&page=2", "?q=x", "?skill_id=2147483648"} {
		pcaHTTPCall(t, h, self, "GET", "/api/skill-change-requests"+query, "", 0, 400, "VALIDATION_ERROR")
	}
	for _, change := range []struct {
		header, value string
		status        int
		code          string
	}{{"Origin", "https://wrong.invalid", 403, "FORBIDDEN"}, {"X-CSRF-Token", "wrong", 403, "FORBIDDEN"}, {"Content-Type", "text/plain", 415, "UNSUPPORTED_MEDIA_TYPE"}, {"Content-Encoding", "gzip", 415, "UNSUPPORTED_MEDIA_TYPE"}, {"Idempotency-Key", "ABCDEF01-2345-4678-9ABC-0123456789AB", 400, "VALIDATION_ERROR"}} {
		r := pcaIntegrationRequest(self, "POST", skillHTTPSubmitPath(self), body, 1)
		r.Header.Set(change.header, change.value)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		assertCatalogHTTP(t, w, change.status, change.code)
	}
	for _, size := range []int{65537, 65536} {
		r := pcaIntegrationRequest(self, "POST", skillHTTPSubmitPath(self), body+strings.Repeat(" ", size-len(body)), 1)
		r.ContentLength = -1
		r.TransferEncoding = []string{"chunked"}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if size == 65537 {
			assertCatalogHTTP(t, w, 413, "PAYLOAD_TOO_LARGE")
		} else {
			assertCatalogHTTP(t, w, 201, "")
		}
	}
	if pcaHTTPCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`) != 1 {
		t.Fatal("input lỗi đã mutation")
	}
}

func TestSkillChangeHTTPNoChangesDoesNotWrite(t *testing.T) {
	f, self, director, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	pcaHTTPExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at) VALUES ($1,$2,'BASIC',0,NULL,$3,clock_timestamp())`, self.EmployeeID, skill, director.UserID)
	official := pcaHTTPCall(t, h, self, "GET", skillHTTPOfficialPath(self), "", 0, 200, "")
	var page struct {
		Items []struct {
			Values sk.Values `json:"values"`
		} `json:"items"`
	}
	authdb.Require(t, "đọc before chính thức", json.Unmarshal(official.Body.Bytes(), &page))
	if len(page.Items) != 1 {
		t.Fatal("thiếu official để kiểm no-op")
	}
	before := page.Items[0].Values
	zero, blank := "0", " \u3000 "
	for i, proposed := range []sk.Values{before, {Level: before.Level, Years: &zero, Note: &blank}} {
		payload := struct {
			SkillID     int       `json:"skill_id"`
			Before      sk.Values `json:"expected_before_values"`
			Proposed    sk.Values `json:"proposed_values"`
			Explanation string    `json:"explanation"`
		}{skill, before, proposed, "Giải trình tổng hợp"}
		body, err := json.Marshal(payload)
		authdb.Require(t, "tạo payload no-op", err)
		pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), string(body), i+1, 400, "NO_CHANGES")
		if pcaHTTPCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`) != 0 ||
			pcaHTTPCount(t, f, `SELECT count(*) FROM idempotency_records`) != 0 ||
			pcaHTTPCount(t, f, `SELECT count(*) FROM notifications`) != 0 ||
			pcaHTTPCount(t, f, `SELECT count(*) FROM audit_events`) != 0 {
			t.Fatal("no-op đã tạo tác động")
		}
		after := pcaHTTPCall(t, h, self, "GET", skillHTTPOfficialPath(self), "", 0, 200, "")
		if after.Body.String() != official.Body.String() {
			t.Fatal("no-op thay đổi official hoặc thông tin approval")
		}
	}
}

func TestSkillChangeHTTPYearsLimitKeepsHistoricalBefore(t *testing.T) {
	f, self, director, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	pcaHTTPExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,approved_by,approved_at) VALUES ($1,$2,'BASIC',999.9,$3,clock_timestamp())`, self.EmployeeID, skill, director.UserID)
	official := pcaHTTPCall(t, h, self, "GET", skillHTTPOfficialPath(self), "", 0, 200, "")
	var page struct {
		Items []struct {
			Values sk.Values `json:"values"`
		} `json:"items"`
	}
	authdb.Require(t, "đọc before năm lịch sử", json.Unmarshal(official.Body.Bytes(), &page))
	if len(page.Items) != 1 || page.Items[0].Values.Years == nil || *page.Items[0].Values.Years != "999.9" {
		t.Fatal("GET không giữ năm lịch sử")
	}
	before := page.Items[0].Values
	for i, years := range []string{"60.1", "61", "999.9", "1.25", "-1", "60"} {
		payload := struct {
			SkillID     int       `json:"skill_id"`
			Before      sk.Values `json:"expected_before_values"`
			Proposed    sk.Values `json:"proposed_values"`
			Explanation string    `json:"explanation"`
		}{skill, before, sk.Values{Level: "ADVANCED", Years: &years}, "Giải trình tổng hợp"}
		body, err := json.Marshal(payload)
		authdb.Require(t, "payload giới hạn năm", err)
		if years == "60" {
			w := pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), string(body), i+1, 201, "")
			var detail struct {
				Before   sk.Values `json:"before_values"`
				Proposed sk.Values `json:"proposed_values"`
				Current  sk.Values `json:"current_values"`
			}
			authdb.Require(t, "detail giới hạn năm", json.Unmarshal(w.Body.Bytes(), &detail))
			if detail.Before.Years == nil || *detail.Before.Years != "999.9" || detail.Proposed.Years == nil || *detail.Proposed.Years != "60.0" || detail.Current.Years == nil || *detail.Current.Years != "999.9" {
				t.Fatal("POST không giữ before/current lịch sử hoặc canonical60")
			}
		} else {
			pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), string(body), i+1, 400, "VALIDATION_ERROR")
			for _, table := range []string{"employee_skill_change_requests", "idempotency_records", "notifications", "audit_events"} {
				if pcaHTTPCount(t, f, "SELECT count(*) FROM public."+table) != 0 {
					t.Fatal("năm không hợp lệ tạo tác động")
				}
			}
		}
		after := pcaHTTPCall(t, h, self, "GET", skillHTTPOfficialPath(self), "", 0, 200, "")
		if after.Body.String() != official.Body.String() {
			t.Fatal("submit làm đổi official lịch sử")
		}
	}
}

func TestSkillChangeHTTPConflictAndLegacyValues(t *testing.T) {
	f, self, director, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	raw := " \u3000" + strings.Repeat("ế", 2001) + " "
	pcaHTTPExec(t, f, `UPDATE positions SET position_name=' Developer ' WHERE position_id=(SELECT position_id FROM employees WHERE employee_id=$1)`, self.EmployeeID)
	pcaHTTPExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at) VALUES ($1,$2,'BASIC',NULL,$3,$4,clock_timestamp())`, self.EmployeeID, skill, raw, director.UserID)
	values := map[string]any{"proficiency_level": "BASIC", "years_experience": nil, "note": raw}
	proposed := map[string]any{"proficiency_level": "ADVANCED", "years_experience": "0", "note": raw}
	bytes, err := json.Marshal(map[string]any{"skill_id": skill, "expected_before_values": values, "proposed_values": proposed, "explanation": "Giải trình"})
	authdb.Require(t, "payload legacy", err)
	id := pcaHTTPID(t, pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), string(bytes), 1, 201, ""))
	path := fmt.Sprintf("/api/skill-change-requests/%d", id)
	pcaHTTPCall(t, h, director, "POST", path+"/approve", skillPGHTTPDecision, 0, 200, "")
	w := pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), string(bytes), 1, 201, "")
	var detail struct {
		Proposed, Current struct {
			Note  *string `json:"note"`
			Years *string `json:"years_experience"`
		}
	}
	var result map[string]json.RawMessage
	authdb.Require(t, "replay legacy", json.Unmarshal(w.Body.Bytes(), &result))
	authdb.Require(t, "proposed legacy", json.Unmarshal(result["proposed_values"], &detail.Proposed))
	authdb.Require(t, "current legacy", json.Unmarshal(result["current_values"], &detail.Current))
	if detail.Proposed.Note == nil || *detail.Proposed.Note != raw || detail.Current.Note == nil || *detail.Current.Note != raw || detail.Current.Years == nil || *detail.Current.Years != "0.0" {
		t.Fatal("legacy bị trim/cắt hoặc mất null/zero")
	}
	pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), string(bytes), 2, 409, "STALE_DATA")
	pcaHTTPExec(t, f, `UPDATE idempotency_records SET created_at=created_at-interval '2 days',expires_at=expires_at-interval '2 days'`)
	pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), string(bytes), 1, 409, "IDEMPOTENCY_KEY_EXPIRED")
}

func TestSkillChangeHTTPFaultAndUnknownCommit(t *testing.T) {
	for _, mode := range []string{"submit rollback", "approve rollback", "reject rollback", "submit unknown", "approve unknown", "reject unknown"} {
		t.Run(mode, func(t *testing.T) {
			f, self, director, skill := skillHTTPFixture(t)
			h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
			path, body, key := skillHTTPSubmitPath(self), skillHTTPBody(skill), 1
			actor := self
			if !strings.HasPrefix(mode, "submit") {
				id := pcaHTTPID(t, pcaHTTPCall(t, h, self, "POST", path, body, key, 201, ""))
				action := strings.Split(mode, " ")[0]
				path = fmt.Sprintf("/api/skill-change-requests/%d/%s", id, action)
				body = skillPGHTTPDecision
				key = 0
				actor = director
			}
			status, code := 500, "INTERNAL_ERROR"
			if strings.HasSuffix(mode, "unknown") {
				h = skillPGHTTPRouter(t, f, accountHTTPLostReplyDB{f.DB.Conn}, 5*time.Second)
				status = 503
				code = "COMMIT_OUTCOME_UNKNOWN"
			} else {
				pcaHTTPExec(t, f, `CREATE FUNCTION msk_http_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic confidential detail' USING ERRCODE='23514'; END $$`)
				pcaHTTPExec(t, f, `CREATE TRIGGER msk_http_fault BEFORE INSERT ON notifications FOR EACH ROW EXECUTE FUNCTION msk_http_fault()`)
			}
			w := pcaHTTPCall(t, h, actor, "POST", path, body, key, status, code)
			if strings.Contains(w.Body.String(), "synthetic") {
				t.Fatal("lỗi lộ chi tiết provider")
			}
			requests := pcaHTTPCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`)
			if mode == "submit rollback" {
				if requests != 0 || pcaHTTPCount(t, f, `SELECT count(*) FROM idempotency_records`) != 0 || pcaHTTPCount(t, f, `SELECT count(*) FROM notifications`) != 0 {
					t.Fatal("submit không rollback")
				}
				return
			}
			if requests != 1 {
				t.Fatal("mutation retry hoặc mất request")
			}
			wantStatus := "PENDING"
			if mode == "approve unknown" {
				wantStatus = "APPROVED"
			}
			if mode == "reject unknown" {
				wantStatus = "REJECTED"
			}
			normal := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
			w = pcaHTTPCall(t, normal, self, "GET", "/api/skill-change-requests", "", 0, 200, "")
			if !strings.Contains(w.Body.String(), `"status":"`+wantStatus+`"`) {
				t.Fatal("GET không đối soát được commit")
			}
			official := pcaHTTPCount(t, f, `SELECT count(*) FROM employee_skills`)
			if (mode == "approve unknown" && official != 1) || (mode != "approve unknown" && official != 0) {
				t.Fatal("official ghi nửa chừng")
			}
			wantNotifications := 1
			if mode == "approve unknown" || mode == "reject unknown" {
				wantNotifications = 2
			}
			if pcaHTTPCount(t, f, `SELECT count(*) FROM notifications`) != wantNotifications {
				t.Fatal("notification nhân tác động hoặc không rollback")
			}
		})
	}
}

func TestSkillChangeHTTPDatabaseTimeout(t *testing.T) {
	f, self, _, _ := skillHTTPFixture(t)
	pool := f.DB.Pool(t)
	defer pool.Close()
	locker := f.DB.Connect(t)
	tx, err := locker.Begin(t.Context())
	authdb.Require(t, "mở barrier", err)
	defer tx.Rollback(t.Context())
	_, err = tx.Exec(t.Context(), `LOCK TABLE employee_skill_change_requests IN ACCESS EXCLUSIVE MODE`)
	authdb.Require(t, "khóa DB trước read", err)
	h := skillPGHTTPRouter(t, f, pool, 100*time.Millisecond)
	pcaHTTPCall(t, h, self, "GET", "/api/skill-change-requests", "", 0, 503, "SERVICE_UNAVAILABLE")
}

func TestSkillChangeHTTPDecisionBoundaryAndTargetRules(t *testing.T) {
	f, self, director, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	id := pcaHTTPID(t, pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), skillHTTPBody(skill), 1, 201, ""))
	path := fmt.Sprintf("/api/skill-change-requests/%d", id)
	for _, bad := range []string{`{}`, `{"expected_request_version":null,"reason":"x"}`, `{"expected_request_version":1,"reason":"x","reason":"y"}`, `{"expected_request_version":1,"reason":"x","actor_id":1}`, `{"expected_request_version":1,"reason":"\ud800"}`} {
		for _, action := range []string{"approve", "reject"} {
			pcaHTTPCall(t, h, director, "POST", path+"/"+action, bad, 0, 400, "VALIDATION_ERROR")
		}
	}
	for _, action := range []string{"approve", "reject"} {
		r := pcaIntegrationRequest(director, "POST", path+"/"+action, skillPGHTTPDecision+strings.Repeat(" ", 65537-len(skillPGHTTPDecision)), 0)
		r.ContentLength = -1
		r.TransferEncoding = []string{"chunked"}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		assertCatalogHTTP(t, w, 413, "PAYLOAD_TOO_LARGE")
	}
	pcaHTTPExec(t, f, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, self.EmployeeID)
	r := pcaIntegrationRequest(director, "POST", path+"/approve", skillPGHTTPDecision+strings.Repeat(" ", 65536-len(skillPGHTTPDecision)), 0)
	r.ContentLength = -1
	r.TransferEncoding = []string{"chunked"}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	assertCatalogHTTP(t, w, 409, "TARGET_INACTIVE")
	pcaHTTPExec(t, f, `UPDATE users SET status='LOCKED',must_change_password=true WHERE user_id=$1`, self.UserID)
	r = pcaIntegrationRequest(director, "POST", path+"/reject", skillPGHTTPDecision+strings.Repeat(" ", 65536-len(skillPGHTTPDecision)), 0)
	r.ContentLength = -1
	r.TransferEncoding = []string{"chunked"}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	assertCatalogHTTP(t, w, 200, "")
	if pcaHTTPCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 {
		t.Fatal("reject sửa official")
	}
}

func TestSkillChangeHTTPApproveStaleRejectKeepsCurrent(t *testing.T) {
	f, self, director, skill := skillHTTPFixture(t)
	h := skillPGHTTPRouter(t, f, f.DB.Conn, 5*time.Second)
	id := pcaHTTPID(t, pcaHTTPCall(t, h, self, "POST", skillHTTPSubmitPath(self), skillHTTPBody(skill), 1, 201, ""))
	path := fmt.Sprintf("/api/skill-change-requests/%d", id)
	// Writer chỉ dựng official đã đổi; approve/reject vẫn đi qua adapter nghiệp vụ thật.
	pcaHTTPExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at) VALUES ($1,$2,'EXPERT',NULL,'Nền đã đổi',$3,clock_timestamp())`, self.EmployeeID, skill, director.UserID)
	pcaHTTPCall(t, h, director, "POST", path+"/approve", skillPGHTTPDecision, 0, 409, "STALE_DATA")
	pcaHTTPExec(t, f, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, self.EmployeeID)
	pcaHTTPCall(t, h, director, "POST", path+"/reject", skillPGHTTPDecision, 0, 200, "")
	if pcaHTTPCount(t, f, `SELECT count(*) FROM employee_skills WHERE proficiency_level='EXPERT' AND note='Nền đã đổi'`) != 1 || pcaHTTPCount(t, f, `SELECT count(*) FROM notifications`) != 2 {
		t.Fatal("reject stale/inactive không giữ official hoặc nhân thông báo")
	}
}

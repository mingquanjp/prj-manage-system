//go:build integration

package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"ai-staffing/internal/testutil/authdb"
)

func TestCatalogApplicationProjectResponsibilityRead(t *testing.T) {
	x := newMASHTTPFixture(t, 0)
	a := x.app
	ctx := t.Context()
	items := map[string]catalogDTO{}
	for _, collection := range []string{"departments", "positions", "job-levels"} {
		_, raw := catalogCall(t, a, "POST", "/api/"+collection, x.adminCookie, a.csrf(t, x.adminCookie), map[string]string{"name": "Bộ lọc nghề nghiệp"}, 201)
		var item catalogDTO
		authdb.Require(t, "danh mục fixture qua API HR", json.Unmarshal(raw, &item))
		items[collection] = item
	}
	var auditsBefore int
	authdb.Require(t, "audit trước kiểm quyền đọc", a.fixture.DB.Conn.QueryRow(ctx, `SELECT count(*) FROM audit_events`).Scan(&auditsBefore))
	for _, actor := range []struct {
		name   string
		cookie *http.Cookie
		token  string
	}{{"PM", x.pmCookie, x.pmToken}, {"PTCM", x.leadCookie, x.token}} {
		t.Run(actor.name, func(t *testing.T) {
			for _, collection := range []string{"departments", "positions", "job-levels"} {
				path := "/api/" + collection
				if collection == "job-levels" {
					_, raw := catalogCall(t, a, "GET", path, actor.cookie, "", nil, 403)
					assertErrorCode(t, raw, "FORBIDDEN")
				} else {
					_, raw := catalogCall(t, a, "GET", path+"?q=B%E1%BB%99&page=1&page_size=1", actor.cookie, "", nil, 200)
					var page struct {
						Items      []map[string]json.RawMessage `json:"items"`
						Pagination struct {
							Total    int `json:"total"`
							Page     int `json:"page"`
							PageSize int `json:"page_size"`
						} `json:"pagination"`
					}
					authdb.Require(t, "projection danh mục", json.Unmarshal(raw, &page))
					if len(page.Items) != 1 || len(page.Items[0]) != 2 || page.Items[0]["id"] == nil || page.Items[0]["name"] == nil || page.Pagination.Total != 1 || page.Pagination.Page != 1 || page.Pagination.PageSize != 1 {
						t.Fatal("GET phải giữ projection ID/tên và phân trang")
					}
					catalogCall(t, a, "GET", path+"?page=2&page_size=1", actor.cookie, "", nil, 200)
				}
				for _, method := range []string{"POST", "PATCH", "DELETE"} {
					target := path
					payload := map[string]string{"name": "Không có quyền ghi"}
					if method != "POST" {
						target += "/" + strconv.Itoa(items[collection].ID)
						payload["expected_before_name"] = items[collection].Name
					}
					if method == "DELETE" {
						delete(payload, "name")
					}
					_, raw := catalogCall(t, a, method, target, actor.cookie, actor.token, payload, 403)
					assertErrorCode(t, raw, "FORBIDDEN")
				}
			}
		})
	}
	for _, collection := range []string{"departments", "positions", "job-levels"} {
		_, raw := catalogCall(t, a, "GET", "/api/"+collection, x.workerCookie, "", nil, 403)
		assertErrorCode(t, raw, "FORBIDDEN")
	}
	// Tra cứu theo trách nhiệm hiện hành, không giới hạn dự án đang mở hoặc cấp role hệ thống.
	_, err := a.fixture.DB.Conn.Exec(ctx, `UPDATE projects SET status='CLOSED' WHERE project_id=$1`, x.project)
	authdb.Require(t, "dự án đóng trong fixture", err)
	for _, cookie := range []*http.Cookie{x.pmCookie, x.leadCookie} {
		catalogCall(t, a, "GET", "/api/departments", cookie, "", nil, 200)
		catalogCall(t, a, "GET", "/api/positions", cookie, "", nil, 200)
	}
	_, err = a.fixture.DB.Conn.Exec(ctx, `UPDATE projects SET technical_lead_employee_id=NULL WHERE project_id=$1`, x.project)
	authdb.Require(t, "thu trách nhiệm PTCM", err)
	for _, collection := range []string{"departments", "positions"} {
		_, raw := catalogCall(t, a, "GET", "/api/"+collection, x.leadCookie, "", nil, 403)
		assertErrorCode(t, raw, "FORBIDDEN")
		catalogCall(t, a, "GET", "/api/"+collection, x.pmCookie, "", nil, 200)
	}
	_, err = a.fixture.DB.Conn.Exec(ctx, `UPDATE users SET must_change_password=true WHERE user_id=$1`, x.pm.UserID)
	authdb.Require(t, "phiên PM bị hạn chế", err)
	for _, collection := range []string{"departments", "positions"} {
		_, raw := catalogCall(t, a, "GET", "/api/"+collection, x.pmCookie, "", nil, 403)
		assertErrorCode(t, raw, "PASSWORD_CHANGE_REQUIRED")
	}
	_, err = a.fixture.DB.Conn.Exec(ctx, `UPDATE users SET must_change_password=false WHERE user_id=$1`, x.pm.UserID)
	authdb.Require(t, "khôi phục phiên thường fixture", err)
	_, err = a.fixture.DB.Conn.Exec(ctx, `UPDATE projects SET pm_employee_id=$1 WHERE project_id=$2`, x.worker.EmployeeID, x.project)
	authdb.Require(t, "đổi trách nhiệm PM", err)
	for _, collection := range []string{"departments", "positions"} {
		_, raw := catalogCall(t, a, "GET", "/api/"+collection, x.pmCookie, "", nil, 403)
		assertErrorCode(t, raw, "FORBIDDEN")
		catalogCall(t, a, "GET", "/api/"+collection, x.workerCookie, "", nil, 200)
	}
	var auditsAfter int
	authdb.Require(t, "audit sau GET và mutation bị chặn", a.fixture.DB.Conn.QueryRow(ctx, `SELECT count(*) FROM audit_events`).Scan(&auditsAfter))
	if auditsAfter != auditsBefore {
		t.Fatal("GET hoặc mutation thiếu quyền đã tạo audit")
	}
}

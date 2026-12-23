//go:build integration

package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"ai-staffing/internal/testutil/authdb"
)

type texNotificationPage struct {
	Items []struct {
		ID           int        `json:"notification_id"`
		Type         string     `json:"notification_type"`
		ResourceType string     `json:"resource_type"`
		ResourceID   int        `json:"resource_id"`
		Message      string     `json:"message"`
		ReadAt       *time.Time `json:"read_at"`
	} `json:"items"`
	Total  int64 `json:"total"`
	Unread int64 `json:"unread_count"`
}

func texApplicationNotification(t *testing.T, x *masHTTPFixture, cookie *http.Cookie, token, kind string, resource int, message string) {
	t.Helper()
	a := x.app
	raw := masHTTPCall(t, a, "GET", "/api/notifications?filter=unread", cookie, "", "", "", 200, nil)
	texApplicationKeys(t, raw, "items total unread_count page page_size")
	page := texApplicationDecode[texNotificationPage](t, raw)
	id := 0
	for _, item := range page.Items {
		if item.Type == kind && item.ResourceID == resource {
			id = item.ID
			if item.Message != message || item.ResourceType != "TASK_SUBMISSION" || item.ReadAt != nil {
				t.Fatal("thông báo TEX khác mẫu/projection hoặc tự read")
			}
		}
	}
	if id == 0 || page.Total != page.Unread {
		t.Fatal("không nhận được thông báo từ writer TEX thật")
	}
	// GET lặp không được đánh dấu đã đọc.
	again := texApplicationDecode[texNotificationPage](t, masHTTPCall(t, a, "GET", "/api/notifications?filter=unread", cookie, "", "", "", 200, nil))
	if again.Unread != page.Unread {
		t.Fatal("GET thay đổi unread")
	}
	path := fmt.Sprintf("/api/notifications/%d/read", id)
	masHTTPCall(t, a, "POST", path, x.adminCookie, a.csrf(t, x.adminCookie), "", `{}`, 404, nil)
	for i := 0; i < 2; i++ {
		masHTTPCall(t, a, "POST", path, cookie, token, "", `{}`, 204, nil)
	}
	after := texApplicationDecode[texNotificationPage](t, masHTTPCall(t, a, "GET", "/api/notifications?filter=unread", cookie, "", "", "", 200, nil))
	if after.Unread != page.Unread-1 || after.Total != after.Unread {
		t.Fatal("read lặp làm sai count")
	}
}

func TestTEXApplicationPostgresMixedNotificationTypes(t *testing.T) {
	x := texApplicationFixture(t)
	a := x.app
	wt := a.csrf(t, x.workerCookie)
	// Các thông báo cũ là fixture đọc; chuỗi TEX thật được kiểm riêng qua HTTP submit/decision.
	for _, pair := range [][2]string{{"PROFILE_CHANGE_APPROVED", "PROFILE_CHANGE_REQUEST"}, {"SKILL_CHANGE_REJECTED", "SKILL_CHANGE_REQUEST"}} {
		_, e := a.fixture.DB.Conn.Exec(t.Context(), `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,$2,$3,1,'Thông báo tổng hợp')`, x.worker.UserID, pair[0], pair[1])
		authdb.Require(t, "fixture mixed notification", e)
	}
	state := texApplicationExecution(t, x)
	masHTTPCall(t, a, "POST", texOwnPath(x, "/start"), x.workerCookie, wt, "", texExpectedJSON(t, state), 200, nil)
	submit := texApplicationDecode[struct {
		Receipt struct {
			ID int `json:"submission_id"`
		} `json:"receipt"`
	}](t, masHTTPCall(t, a, "POST", texOwnPath(x, "/submissions"), x.workerCookie, wt, masHTTPKey, texSubmitJSON(t, texApplicationExecution(t, x)), 201, nil))
	masHTTPCall(t, a, "POST", fmt.Sprintf("/api/task-submissions/%d/accept", submit.Receipt.ID), x.leadCookie, x.token, "", `{}`, 200, nil)
	raw := masHTTPCall(t, a, "GET", "/api/notifications?filter=unread&page_size=100", x.workerCookie, "", "", "", 200, nil)
	page := texApplicationDecode[texNotificationPage](t, raw)
	if len(page.Items) != 4 || page.Total != 4 || page.Unread != 4 {
		t.Fatal("mixed PCA/MSK/MAS/TEX mất dòng hoặc count")
	}
	seen := map[string]bool{}
	for _, item := range page.Items {
		seen[item.Type] = true
	}
	for _, kind := range []string{"PROFILE_CHANGE_APPROVED", "SKILL_CHANGE_REJECTED", "TASK_ASSIGNED", "TASK_ACCEPTED"} {
		if !seen[kind] {
			t.Fatal("validator chưa nhận đủ mixed types")
		}
	}
	empty := texApplicationDecode[texNotificationPage](t, masHTTPCall(t, a, "GET", "/api/notifications?filter=unread&page=5&page_size=1", x.workerCookie, "", "", "", 200, nil))
	if len(empty.Items) != 0 || empty.Total != 4 || empty.Unread != 4 {
		t.Fatal("page rỗng làm sai mixed total")
	}
	// Quyền tài nguyên đã mất không ngăn read own notification, không cấp lại quyền PTCM.
	_, e := a.fixture.DB.Conn.Exec(t.Context(), `UPDATE projects SET technical_lead_employee_id=$1 WHERE project_id=$2`, x.pm.EmployeeID, x.project)
	authdb.Require(t, "đổi quyền tài nguyên fixture", e)
	masHTTPCall(t, a, "GET", fmt.Sprintf("/api/task-submissions/%d", submit.Receipt.ID), x.leadCookie, "", "", "", 404, nil)
	texApplicationNotification(t, x, x.leadCookie, x.token, "TASK_SUBMITTED", submit.Receipt.ID, "Có kết quả công việc chờ nghiệm thu.")
}

//go:build integration

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"ai-staffing/internal/testutil/authdb"
)

func TestSkillChangeApplicationComposition(t *testing.T) {
	a := newAuthApp(t)
	self := a.fixture.AddAccount(t, authdb.AccountOptions{Email: "msk-self@example.invalid"})
	a.fixture.AddAccount(t, authdb.AccountOptions{Email: "msk-director@example.invalid", Roles: []string{"DIRECTOR"}})
	director := a.login(t, "msk-director@example.invalid", authdb.FixturePassword, nil)
	csrf := a.csrf(t, director)
	_, raw := catalogCall(t, a, "POST", "/api/skill-categories", director, csrf, map[string]any{"name": "Nhóm API thật"}, 201)
	var category, skill skillCatalogDTO
	authdb.Require(t, "category", json.Unmarshal(raw, &category))
	_, raw = catalogCall(t, a, "POST", "/api/skills", director, csrf, map[string]any{"name": "Kỹ năng API thật", "category_id": category.ID}, 201)
	authdb.Require(t, "skill", json.Unmarshal(raw, &skill))
	cookie := a.login(t, "msk-self@example.invalid", authdb.FixturePassword, nil)
	token := a.csrf(t, cookie)
	body := fmt.Sprintf(`{"skill_id":%d,"expected_before_values":null,"proposed_values":{"proficiency_level":"BASIC","years_experience":null,"note":null},"explanation":"Giải trình tổng hợp"}`, skill.ID)
	req, err := http.NewRequestWithContext(t.Context(), "POST", a.server.URL+fmt.Sprintf("/api/employees/%d/skill-change-requests", self.EmployeeID), strings.NewReader(body))
	authdb.Require(t, "request", err)
	req.AddCookie(cookie)
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("X-CSRF-Token", token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "00000000-0000-4000-8000-000000000057")
	res, err := a.server.Client().Do(req)
	authdb.Require(t, "submit qua composition", err)
	defer res.Body.Close()
	var detail struct {
		ID int `json:"request_id"`
	}
	if res.StatusCode != 201 || json.NewDecoder(res.Body).Decode(&detail) != nil || detail.ID < 1 || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Set-Cookie") != "" {
		t.Fatal("composition không trả commit đúng contract")
	}
	path := fmt.Sprintf("/api/skill-change-requests/%d", detail.ID)
	a.call(t, "GET", "/api/skill-change-requests", cookie, "", nil, 200)
	a.call(t, "GET", path, cookie, "", nil, 200)
	a.call(t, "POST", path+"/approve", director, csrf, map[string]any{"expected_request_version": 1, "reason": "Đủ căn cứ"}, 200)
	a.call(t, "POST", path+"/reject", director, csrf, map[string]any{"expected_request_version": 1, "reason": "Lần xử lý sau"}, 409)
	a.call(t, "GET", fmt.Sprintf("/api/employees/%d/skills?skill_id=%d", self.EmployeeID, skill.ID), cookie, "", nil, 200)
}

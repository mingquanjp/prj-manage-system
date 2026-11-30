package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	apispec "ai-staffing/docs/api"
)

func swaggerWithSkillChanges(services AuthServices) http.HandlerFunc {
	fallback := swaggerWithSkillCatalogs(services)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/docs/skill-change.openapi.json" {
			fallback(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", swaggerCSP)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		if services.SkillChanges == nil {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}
		data, err := skillChangeSwaggerSpec()
		if err != nil {
			http.Error(w, "Không thể tải tài liệu API", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}
}

func skillChangeSwaggerSpec() ([]byte, error) {
	raw, err := apispec.Files.ReadFile("manual-skills.openapi.json")
	if err != nil {
		return nil, err
	}
	var doc map[string]json.RawMessage
	if err = json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	var paths map[string]map[string]json.RawMessage
	if err = json.Unmarshal(doc["paths"], &paths); err != nil {
		return nil, err
	}
	selected := map[string]map[string]json.RawMessage{}
	for _, path := range []string{"/api/employees/{id}/skills", "/api/skill-change-requests", "/api/skill-change-requests/{id}"} {
		selected[path] = map[string]json.RawMessage{"get": paths[path]["get"]}
	}
	for _, path := range []string{"/api/employees/{id}/skill-change-requests", "/api/skill-change-requests/{id}/approve", "/api/skill-change-requests/{id}/reject"} {
		selected[path] = map[string]json.RawMessage{"post": paths[path]["post"]}
	}
	doc["paths"], err = json.Marshal(selected)
	if err != nil {
		return nil, err
	}
	return selectedSwaggerDocument(doc, "TaskAssign — Năng lực và đề nghị kỹ năng", "Sáu API năng lực chính chủ và đề nghị kỹ năng được lắp vào router này.")
}

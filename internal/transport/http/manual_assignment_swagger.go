package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	apispec "ai-staffing/docs/api"
)

func swaggerWithManualAssignments(s AuthServices) http.HandlerFunc {
	fallback := swaggerWithProjectSetup(s)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/docs/manual-assignment.openapi.json" {
			fallback(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", swaggerCSP)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		if s.ManualAssignmentReads == nil && s.ManualAssignments == nil && s.ManualAssignmentStart == nil && s.MyTasks == nil {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Phương thức không được hỗ trợ", 405)
			return
		}
		data, err := manualAssignmentSwaggerSpec(s)
		if err != nil {
			http.Error(w, "Không thể tải tài liệu API", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}
}

func manualAssignmentSwaggerSpec(s AuthServices) ([]byte, error) {
	raw, err := apispec.Files.ReadFile("manual-assignment.openapi.json")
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
	if s.ManualAssignmentReads != nil {
		for _, path := range []string{"/api/personnel", "/api/personnel/{employee_id}", "/api/projects/{project_id}/tasks/{task_id}/assignment-context", "/api/projects/{project_id}/tasks/{task_id}/candidates"} {
			selected[path] = map[string]json.RawMessage{"get": paths[path]["get"]}
		}
		path := "/api/projects/{project_id}/assignment-previews"
		selected[path] = map[string]json.RawMessage{"post": paths[path]["post"]}
	}
	if s.ManualAssignments != nil {
		for _, path := range []string{"/api/projects/{project_id}/assignments", "/api/projects/{project_id}/assignment-results"} {
			selected[path] = map[string]json.RawMessage{"post": paths[path]["post"]}
		}
	}
	if s.ManualAssignmentStart != nil {
		path := "/api/projects/{project_id}/start"
		selected[path] = map[string]json.RawMessage{"post": paths[path]["post"]}
	}
	if s.MyTasks != nil {
		for _, path := range []string{"/api/my-tasks", "/api/my-tasks/{task_id}"} {
			selected[path] = map[string]json.RawMessage{"get": paths[path]["get"]}
		}
	}
	doc["paths"], err = json.Marshal(selected)
	if err != nil {
		return nil, err
	}
	return selectedSwaggerDocument(doc, "TaskAssign — Tra cứu và phân công thủ công", "Các API tra cứu nghề nghiệp, phân công, bắt đầu dự án và đọc việc chính chủ được lắp vào router này.")
}

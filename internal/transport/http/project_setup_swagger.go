package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	apispec "ai-staffing/docs/api"
)

func swaggerWithProjectSetup(services AuthServices) http.HandlerFunc {
	fallback := swaggerWithSkillChanges(services)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/docs/project-setup.openapi.json" {
			fallback(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", swaggerCSP)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		if services.ProjectSetup == nil && services.ProjectStructure == nil {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Phương thức không được hỗ trợ", http.StatusMethodNotAllowed)
			return
		}
		data, err := projectSetupSwaggerSpec(services.ProjectSetup != nil, services.ProjectStructure != nil)
		if err != nil {
			http.Error(w, "Không thể tải tài liệu API", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}
}

func projectSetupSwaggerSpec(setup, structure bool) ([]byte, error) {
	raw, err := apispec.Files.ReadFile("project-setup.openapi.json")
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
	if setup {
		selected["/api/projects"] = map[string]json.RawMessage{"get": paths["/api/projects"]["get"], "post": paths["/api/projects"]["post"]}
		selected["/api/projects/{id}"] = map[string]json.RawMessage{"get": paths["/api/projects/{id}"]["get"], "patch": paths["/api/projects/{id}"]["patch"]}
		for _, path := range []string{"/api/project-manager-candidates", "/api/projects/{id}/technical-lead-candidates"} {
			selected[path] = map[string]json.RawMessage{"get": paths[path]["get"]}
		}
	}
	if structure {
		for _, path := range []string{"/api/projects/{id}/task-groups", "/api/projects/{id}/tasks"} {
			selected[path] = map[string]json.RawMessage{"get": paths[path]["get"], "post": paths[path]["post"]}
		}
		selected["/api/task-groups/{id}"] = map[string]json.RawMessage{"patch": paths["/api/task-groups/{id}"]["patch"]}
		selected["/api/tasks/{id}"] = map[string]json.RawMessage{"get": paths["/api/tasks/{id}"]["get"], "patch": paths["/api/tasks/{id}"]["patch"]}
	}
	doc["paths"], err = json.Marshal(selected)
	if err != nil {
		return nil, err
	}
	return selectedSwaggerDocument(doc, "TaskAssign — Thiết lập dự án", "Các API thiết lập dự án và đặc tả công việc được lắp vào router này.")
}

package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	apispec "ai-staffing/docs/api"
)

func swaggerWithTaskExecution(s AuthServices) http.HandlerFunc {
	fallback := swaggerWithManualAssignments(s)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/docs/task-execution.openapi.json" {
			fallback(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", swaggerCSP)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		if s.TaskExecutionReads == nil && s.TaskTransitions == nil && s.TaskSubmissions == nil && s.TaskSubmissionReads == nil && s.TaskReviews == nil && s.TaskDecisions == nil {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Phương thức không được hỗ trợ", 405)
			return
		}
		data, err := taskExecutionSwaggerSpec(s)
		if err != nil {
			http.Error(w, "Không thể tải tài liệu API", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}
}

func taskExecutionSwaggerSpec(s AuthServices) ([]byte, error) {
	raw, err := apispec.Files.ReadFile("task-execution.openapi.json")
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
	if s.TaskExecutionReads != nil {
		for _, path := range []string{"/api/my-tasks/{task_id}/execution", "/api/my-contributions", "/api/my-contributions/{assignment_id}"} {
			selected[path] = map[string]json.RawMessage{"get": paths[path]["get"]}
		}
	}
	if s.TaskTransitions != nil {
		for _, path := range []string{"/api/my-tasks/{task_id}/start", "/api/my-tasks/{task_id}/pause", "/api/my-tasks/{task_id}/resume"} {
			selected[path] = map[string]json.RawMessage{"post": paths[path]["post"]}
		}
	}
	if s.TaskSubmissions != nil {
		for _, path := range []string{"/api/my-tasks/{task_id}/submissions", "/api/my-tasks/{task_id}/submission-result"} {
			selected[path] = map[string]json.RawMessage{"post": paths[path]["post"]}
		}
	}
	if s.TaskSubmissionReads != nil {
		for _, path := range []string{"/api/tasks/{task_id}/submissions", "/api/task-submissions/{submission_id}"} {
			selected[path] = map[string]json.RawMessage{"get": paths[path]["get"]}
		}
	}
	if s.TaskReviews != nil {
		path := "/api/projects/{project_id}/task-reviews"
		selected[path] = map[string]json.RawMessage{"get": paths[path]["get"]}
	}
	if s.TaskDecisions != nil {
		for _, path := range []string{"/api/task-submissions/{submission_id}/accept", "/api/task-submissions/{submission_id}/request-changes"} {
			selected[path] = map[string]json.RawMessage{"post": paths[path]["post"]}
		}
	}
	doc["paths"], err = json.Marshal(selected)
	if err != nil {
		return nil, err
	}
	return selectedSwaggerDocument(doc, "TaskAssign — Thực hiện và nghiệm thu công việc", "Các API thực hiện, nộp, đối soát và nghiệm thu được lắp vào router này.")
}

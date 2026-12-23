package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	apispec "ai-staffing/docs/api"
	te "ai-staffing/internal/service/taskexecution"
	"github.com/go-chi/chi/v5"
)

func texDocsServices(mask int) AuthServices {
	s := masDocsServices(15)
	if mask&1 != 0 {
		s.TaskExecutionReads = &te.ReadService{}
	}
	if mask&2 != 0 {
		s.TaskTransitions = &te.TransitionService{}
	}
	if mask&4 != 0 {
		s.TaskSubmissions = &te.SubmissionService{}
	}
	if mask&8 != 0 {
		s.TaskSubmissionReads = &te.SubmissionReadService{}
	}
	if mask&16 != 0 {
		s.TaskReviews = &te.ReviewQueueService{}
	}
	if mask&32 != 0 {
		s.TaskDecisions = &te.DecisionService{}
	}
	return s
}

func TestTaskExecutionSwaggerDependencyAndCanonical(t *testing.T) {
	raw, err := apispec.Files.ReadFile("task-execution.openapi.json")
	var canonical struct{ Paths map[string]map[string]any }
	if err != nil || json.Unmarshal(raw, &canonical) != nil {
		t.Fatal("Không đọc được canonical TEX")
	}
	for mask := 0; mask < 64; mask++ {
		s := texDocsServices(mask)
		data, err := taskExecutionSwaggerSpec(s)
		var actual struct{ Paths map[string]map[string]any }
		if err != nil || json.Unmarshal(data, &actual) != nil {
			t.Fatal("Không đọc được Swagger TEX")
		}
		count := 0
		for path, methods := range actual.Paths {
			for method, operation := range methods {
				count++
				if !reflect.DeepEqual(operation, canonical.Paths[path][method]) {
					t.Fatal("Operation khác canonical")
				}
			}
		}
		want := 0
		for bit, size := range []int{3, 3, 2, 2, 1, 2} {
			if mask&(1<<bit) != 0 {
				want += size
			}
		}
		if count != want {
			t.Fatalf("mask=%d nhận%d muốn%d", mask, count, want)
		}
		for _, env := range []string{"dev", "production"} {
			h, err := NewAuthRouter(fakeHealth{}, env, loginTestOrigin, s)
			if err != nil {
				t.Fatal(err)
			}
			for _, method := range []string{"GET", "HEAD", "POST"} {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest(method, "/docs/task-execution.openapi.json", nil))
				wantStatus := 404
				if env == "dev" && mask != 0 {
					wantStatus = 200
					if method == "POST" {
						wantStatus = 405
					}
				}
				if w.Code != wantStatus {
					t.Fatalf("mask=%d env=%s method=%s nhận%d muốn%d", mask, env, method, w.Code, wantStatus)
				}
				if wantStatus == 200 && (w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" || w.Header().Get("Content-Security-Policy") != swaggerCSP) {
					t.Fatal("Header tài liệu sai")
				}
				if wantStatus == 200 && method == "HEAD" && w.Body.Len() != 0 {
					t.Fatal("HEAD có body")
				}
			}
		}
	}
}

func TestTaskExecutionInventoryPreserves81Operations(t *testing.T) {
	s := texDocsServices(63)
	s.Catalogs, s.Profiles, s.Accounts = &catalogStub{}, &profileStub{}, &accountStub{}
	s.SkillCatalogs, s.SkillChanges = &skillCatalogStub{}, &skillHTTPStub{}
	s.ProfileChanges, s.AdministrativeProfiles = &pcaHTTPStub{}, &administrativeHTTPStub{}
	s.Notifications = &notificationStub{}
	h, err := NewApplicationRouter(fakeHealth{}, "dev", loginTestOrigin, s)
	if err != nil {
		t.Fatal(err)
	}
	normalize := func(path string) string {
		for _, param := range []string{"project_id", "task_id", "employee_id", "assignment_id", "submission_id"} {
			path = strings.ReplaceAll(path, "{"+param+"}", "{id}")
		}
		return strings.TrimSuffix(path, "/")
	}
	wanted := map[string]bool{}
	for _, file := range []string{"auth.openapi.json", "organization-accounts-profile.openapi.json", "profile-change-approval.openapi.json", "manual-skills.openapi.json", "project-setup.openapi.json", "manual-assignment.openapi.json", "task-execution.openapi.json"} {
		raw, err := apispec.Files.ReadFile(file)
		var spec struct{ Paths map[string]map[string]any }
		if err != nil || json.Unmarshal(raw, &spec) != nil {
			t.Fatal("Không đọc được canonical")
		}
		for path, methods := range spec.Paths {
			for method := range methods {
				wanted[strings.ToUpper(method)+" "+normalize(path)] = true
			}
		}
	}
	actual := map[string]bool{}
	err = chi.Walk(h.(chi.Routes), func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		path = normalize(path)
		if strings.HasPrefix(path, "/api/") && path != "/api/healthz" {
			key := method + " " + path
			if actual[key] {
				t.Fatalf("Route trùng %s", key)
			}
			actual[key] = true
		}
		return nil
	})
	if err != nil || len(wanted) != 81 || !reflect.DeepEqual(actual, wanted) {
		t.Fatalf("Router phải giữ68 và thêm13 TEX: nhận%d muốn%d, thiếu%v", len(actual), len(wanted), missingManualAssignmentRoutes(wanted, actual))
	}
	published := map[string]bool{}
	for _, path := range []string{"/docs/openapi.json", "/docs/catalog.openapi.json", "/docs/profile-change.openapi.json", "/docs/administrative-profile.openapi.json", "/docs/notifications.openapi.json", "/docs/skill-catalog.openapi.json", "/docs/skill-change.openapi.json", "/docs/project-setup.openapi.json", "/docs/manual-assignment.openapi.json", "/docs/task-execution.openapi.json"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var spec struct{ Paths map[string]map[string]any }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &spec) != nil {
			t.Fatalf("Không tải được %s", path)
		}
		for p, methods := range spec.Paths {
			for method := range methods {
				published[strings.ToUpper(method)+" "+normalize(p)] = true
			}
		}
	}
	if !reflect.DeepEqual(published, wanted) {
		t.Fatal("Swagger không khớp81 operation runtime")
	}
}

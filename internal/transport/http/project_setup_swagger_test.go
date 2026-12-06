package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	apispec "ai-staffing/docs/api"
	"ai-staffing/internal/service/auth"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"github.com/go-chi/chi/v5"
)

func projectDocsServices(setup, structure bool) AuthServices {
	clock := csrfTestClock{time.Unix(1800000000, 0)}
	services := AuthServices{Sessions: catalogHR(), Login: auth.NewLoginService(&loginHTTPRepo{}, clock, 8*time.Hour), PasswordChange: catalogHR(), Clock: clock}
	if setup {
		services.ProjectSetup = ps.NewService(nil)
	}
	if structure {
		services.ProjectStructure = st.NewService(nil)
	}
	return services
}

func TestProjectSwaggerMatchesWiredOperations(t *testing.T) {
	var canonical struct{ Paths map[string]map[string]any }
	raw, err := apispec.Files.ReadFile("project-setup.openapi.json")
	if err != nil || json.Unmarshal(raw, &canonical) != nil {
		t.Fatal("Không đọc được contract PST canonical")
	}
	for _, setup := range []bool{false, true} {
		for _, structure := range []bool{false, true} {
			services := projectDocsServices(setup, structure)
			h, err := NewAuthRouter(fakeHealth{}, "dev", loginTestOrigin, services)
			if err != nil {
				t.Fatal(err)
			}
			wired := map[string]bool{}
			err = chi.Walk(h.(chi.Routes), func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
				path = strings.TrimSuffix(path, "/")
				if strings.HasPrefix(path, "/api/") && path != "/api/healthz" && !strings.HasPrefix(path, "/api/auth/") {
					wired[method+" "+path] = true
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/docs/project-setup.openapi.json", nil))
			if !setup && !structure {
				if w.Code != http.StatusNotFound || len(wired) != 0 {
					t.Fatal("Router chưa lắp PST không được công bố tài liệu hoặc route")
				}
				continue
			}
			var actual struct{ Paths map[string]map[string]any }
			if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &actual) != nil {
				t.Fatal("Không tải được Swagger PST")
			}
			published := map[string]bool{}
			for path, methods := range actual.Paths {
				for method, operation := range methods {
					published[strings.ToUpper(method)+" "+path] = true
					if !reflect.DeepEqual(operation, canonical.Paths[path][method]) {
						t.Fatal("Operation Swagger PST khác canonical")
					}
				}
			}
			want := 0
			if setup {
				want += 6
			}
			if structure {
				want += 7
			}
			if len(published) != want || !reflect.DeepEqual(wired, published) {
				t.Fatalf("Swagger không khớp dependency đã lắp: setup=%t structure=%t", setup, structure)
			}
		}
	}
}

func TestProjectSwaggerDevAndMethodGate(t *testing.T) {
	for _, env := range []string{"dev", "production"} {
		for _, enabled := range []bool{false, true} {
			h, err := NewAuthRouter(fakeHealth{}, env, loginTestOrigin, projectDocsServices(enabled, enabled))
			if err != nil {
				t.Fatal(err)
			}
			for _, method := range []string{"GET", "HEAD", "POST"} {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest(method, "/docs/project-setup.openapi.json", nil))
				want := http.StatusNotFound
				if env == "dev" && enabled {
					want = http.StatusOK
					if method == "POST" {
						want = http.StatusMethodNotAllowed
					}
				}
				if w.Code != want {
					t.Fatalf("Gate tài liệu PST sai: env=%s enabled=%t method=%s nhận%d", env, enabled, method, w.Code)
				}
				if env == "dev" && (w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Security-Policy") != swaggerCSP || w.Header().Get("Set-Cookie") != "") {
					t.Fatal("Header tài liệu PST sai")
				}
				if method == "HEAD" && want == http.StatusOK && w.Body.Len() != 0 {
					t.Fatal("HEAD không được trả body")
				}
				if want == http.StatusMethodNotAllowed && w.Header().Get("Allow") != "GET, HEAD" {
					t.Fatal("Thiếu Allow cho tài liệu PST")
				}
			}
		}
	}
}

func TestProjectApplicationInventoryPreservesExistingRoutes(t *testing.T) {
	services := projectDocsServices(true, true)
	services.Catalogs, services.Profiles, services.Accounts = &catalogStub{}, &profileStub{}, &accountStub{}
	services.SkillCatalogs, services.SkillChanges = &skillCatalogStub{}, &skillHTTPStub{}
	services.ProfileChanges, services.AdministrativeProfiles = &pcaHTTPStub{}, &administrativeHTTPStub{}
	services.Notifications = &notificationStub{}
	h, err := NewApplicationRouter(fakeHealth{}, "dev", loginTestOrigin, services)
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{}
	for _, file := range []string{"auth.openapi.json", "organization-accounts-profile.openapi.json", "profile-change-approval.openapi.json", "manual-skills.openapi.json", "project-setup.openapi.json"} {
		raw, err := apispec.Files.ReadFile(file)
		var spec struct{ Paths map[string]map[string]any }
		if err != nil || json.Unmarshal(raw, &spec) != nil {
			t.Fatal("Không đọc được canonical để đối chiếu inventory")
		}
		for path, methods := range spec.Paths {
			for method := range methods {
				if method == "get" || method == "post" || method == "patch" || method == "delete" {
					wanted[strings.ToUpper(method)+" "+path] = true
				}
			}
		}
	}
	actual := map[string]bool{}
	err = chi.Walk(h.(chi.Routes), func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		path = strings.TrimSuffix(path, "/")
		if strings.HasPrefix(path, "/api/") && path != "/api/healthz" {
			key := method + " " + path
			if actual[key] {
				t.Fatalf("Route bị đăng ký trùng: %s", key)
			}
			actual[key] = true
		}
		return nil
	})
	if err != nil || len(wanted) != 58 || !reflect.DeepEqual(actual, wanted) {
		t.Fatalf("Router phải giữ45 API cũ và thêm13 PST, notifications tính một lần: nhận%d muốn%d", len(actual), len(wanted))
	}
	published := map[string]bool{}
	for _, path := range []string{"/docs/openapi.json", "/docs/catalog.openapi.json", "/docs/profile-change.openapi.json", "/docs/administrative-profile.openapi.json", "/docs/notifications.openapi.json", "/docs/skill-catalog.openapi.json", "/docs/skill-change.openapi.json", "/docs/project-setup.openapi.json"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var spec struct{ Paths map[string]map[string]any }
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &spec) != nil {
			t.Fatalf("Không tải được tài liệu %s", path)
		}
		for path, methods := range spec.Paths {
			for method := range methods {
				published[strings.ToUpper(method)+" "+path] = true
			}
		}
	}
	if !reflect.DeepEqual(published, wanted) {
		t.Fatal("Swagger ghép không khớp58 API runtime")
	}
}

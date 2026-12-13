package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/service/auth"
	ma "ai-staffing/internal/service/manualassignment"
	n "ai-staffing/internal/service/notification"
	org "ai-staffing/internal/service/organization"
	pc "ai-staffing/internal/service/profilechange"
	ps "ai-staffing/internal/service/projectsetup"
	sc "ai-staffing/internal/service/skillcatalog"
	skill "ai-staffing/internal/service/skillchange"
)

func TestRequestCancellationErrorMapping(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	for _, mapper := range []struct {
		name          string
		write         func(http.ResponseWriter, *http.Request, error)
		persistence   error
		unavailable   error
		unknown       error
		unknownStatus int
		unknownCode   string
	}{
		{"auth", writeAuthSessionError, auth.ErrPersistence, auth.ErrUnavailable, nil, 0, ""},
		{"skill catalog", writeSkillCatalogError, sc.ErrPersistence, sc.ErrUnavailable, sc.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"},
		{"skill request", writeSkillChangeError, skill.ErrPersistence, skill.ErrUnavailable, skill.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"},
		{"manual assignment", writeManualAssignmentError, ma.ErrPersistence, ma.ErrUnavailable, ma.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"},
		{"project setup", writeProjectError, ps.ErrPersistence, ps.ErrUnavailable, ps.ErrCommitUnknown, 503, "COMMIT_OUTCOME_UNKNOWN"},
		{"notification", writeNotificationError, n.ErrPersistence, n.ErrUnavailable, n.ErrCommitUnknown, 500, "INTERNAL_ERROR"},
		{"profile request", writeProfileChangeError, pc.ErrPersistence, pc.ErrUnavailable, pc.ErrCommitUnknown, 503, "SERVICE_UNAVAILABLE"},
		{"self profile", writeProfileError, org.ErrPersistence, org.ErrUnavailable, nil, 0, ""},
		{"organization catalog", writeCatalogError, org.ErrPersistence, org.ErrUnavailable, org.ErrCommitUnknown, 500, "INTERNAL_ERROR"},
	} {
		type errorCase struct {
			name    string
			context string
			err     error
			status  int
			code    string
			abort   bool
		}
		cases := []errorCase{
			{"client hủy", "canceled", context.Canceled, 0, "REQUEST_CANCELED", true},
			{"client hủy lỗi được bọc", "canceled", fmt.Errorf("PRIVATE_MARKER: %w", context.Canceled), 0, "REQUEST_CANCELED", true},
			{"hủy nội bộ khi request còn sống", "active", context.Canceled, 500, "INTERNAL_ERROR", false},
			{"DB lỗi khi client hủy", "canceled", mapper.persistence, 500, "INTERNAL_ERROR", false},
			{"DB lỗi ghép hủy", "canceled", errors.Join(mapper.persistence, context.Canceled), 500, "INTERNAL_ERROR", false},
			{"DB mất kết nối khi client hủy", "canceled", mapper.unavailable, 503, "SERVICE_UNAVAILABLE", false},
			{"DB mất kết nối ghép hủy", "canceled", errors.Join(context.Canceled, mapper.unavailable), 503, "SERVICE_UNAVAILABLE", false},
			{"timeout repository", "active", context.DeadlineExceeded, 503, "SERVICE_UNAVAILABLE", false},
			{"timeout request", "deadline", context.DeadlineExceeded, 503, "SERVICE_UNAVAILABLE", false},
			{"timeout khi client hủy", "canceled", context.DeadlineExceeded, 503, "SERVICE_UNAVAILABLE", false},
			{"request timeout lỗi hủy", "deadline", context.Canceled, 500, "INTERNAL_ERROR", false},
		}
		if mapper.unknown != nil {
			cases = append(cases,
				errorCase{"commit chưa rõ", "canceled", mapper.unknown, mapper.unknownStatus, mapper.unknownCode, false},
				errorCase{"commit chưa rõ ghép hủy", "canceled", fmt.Errorf("PRIVATE_MARKER: %w", errors.Join(mapper.unknown, context.Canceled)), mapper.unknownStatus, mapper.unknownCode, false},
			)
			timeoutCode := mapper.unknownCode
			if mapper.name == "notification" || mapper.name == "organization catalog" {
				timeoutCode = "SERVICE_UNAVAILABLE"
			}
			cases = append(cases, errorCase{"commit chưa rõ ghép timeout", "canceled", errors.Join(mapper.unknown, context.DeadlineExceeded), 503, timeoutCode, false})
		}
		for _, tc := range cases {
			t.Run(mapper.name+"/"+tc.name, func(t *testing.T) {
				logs.Reset()
				ctx := context.Background()
				switch tc.context {
				case "canceled":
					var cancel context.CancelFunc
					ctx, cancel = context.WithCancel(ctx)
					cancel()
				case "deadline":
					var cancel context.CancelFunc
					ctx, cancel = context.WithDeadline(ctx, time.Unix(1, 0))
					defer cancel()
				}
				r := httptest.NewRequest(http.MethodGet, "/api/skills?PRIVATE_MARKER", nil).WithContext(ctx)
				r.Header.Set("Cookie", "PRIVATE_MARKER")
				w := httptest.NewRecorder()
				var caught any
				func() {
					defer func() { caught = recover() }()
					mapper.write(w, r, tc.err)
				}()
				if tc.abort {
					if caught != http.ErrAbortHandler || w.Body.Len() != 0 || w.Flushed || w.Result().Header.Get("Content-Type") != "" {
						t.Fatal("hủy request phải ngắt response, không ghi JSON hoặc giả thành công")
					}
					if !strings.Contains(logs.String(), "level=DEBUG") || strings.Contains(logs.String(), "level=ERROR") {
						t.Fatal("hủy từ client chỉ ghi DEBUG")
					}
				} else {
					if caught != nil || w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" {
						t.Fatal("lỗi thật phải giữ status/header và không ngắt response")
					}
					var body authErrorResponse
					if json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Code != tc.code {
						t.Fatalf("code lỗi = %s, muốn %s", body.Code, tc.code)
					}
					if !strings.Contains(logs.String(), "level=ERROR") || strings.Contains(logs.String(), "REQUEST_CANCELED") {
						t.Fatal("lỗi thật hoặc commit chưa rõ vẫn phải ghi ERROR")
					}
				}
				if !strings.Contains(logs.String(), "code="+tc.code) || !strings.Contains(logs.String(), "request_id=") || strings.Contains(logs.String()+w.Body.String(), "PRIVATE_MARKER") {
					t.Fatal("log phải có mã lỗi/request_id và không chứa header, query hoặc lỗi thô")
				}
			})
		}
	}
}

func TestCanceledRequestAbortsThroughRouter(t *testing.T) {
	authActor := skillDirector()
	authActor.authErr = context.Canceled
	catalog := &skillCatalogStub{err: context.Canceled}
	notifications := &notificationStub{err: context.Canceled}
	requests := &pcaHTTPStub{err: context.Canceled}
	profile := &profileStub{err: context.Canceled}
	organizationCatalog := &catalogStub{err: context.Canceled}
	for _, tc := range []struct {
		path   string
		router http.Handler
		calls  *int
	}{
		{"/api/auth/me", skillCatalogHTTPRouter(t, authActor, &skillCatalogStub{}), nil},
		{"/api/skills", skillCatalogHTTPRouter(t, skillDirector(), catalog), &catalog.calls},
		{"/api/departments", catalogHTTPRouter(t, catalogHR(), organizationCatalog, "prod"), &organizationCatalog.calls},
		{"/api/notifications", notificationRouter(t, notifications, "prod"), &notifications.calls},
		{"/api/profile-change-requests?scope=self", pcaHTTPRouter(t, catalogHR(), requests), &requests.calls},
		{"/api/employees/25", profileHTTPRouter(t, catalogHR(), profile, "prod"), &profile.calls},
	} {
		t.Run(tc.path, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ctx, cancel := context.WithCancel(r.Context())
				cancel()
				tc.router.ServeHTTP(w, r.WithContext(ctx))
			}))
			defer server.Close()
			r := passwordChangeRequest(http.MethodGet, server.URL+tc.path, "")
			r.RequestURI = ""
			client := &http.Client{Timeout: 5 * time.Second}
			response, err := client.Do(r)
			server.Close()
			if response != nil {
				response.Body.Close()
				t.Fatal("request bị hủy không được nhận response HTTP thành công hoặc JSON lỗi giả")
			}
			if !errors.Is(err, io.EOF) {
				t.Fatalf("muốn connection ngắt qua cả hai recover middleware, nhận %v", err)
			}
			if tc.calls != nil && *tc.calls != 1 {
				t.Fatal("phải kiểm hủy ở handler sau khi xác thực thành công")
			}
		})
	}
}

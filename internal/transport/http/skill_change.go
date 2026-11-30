package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"time"

	sc "ai-staffing/internal/service/skillchange"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type skillChangeUseCase interface {
	Official(context.Context, sc.OfficialQuery) (sc.OfficialPage, error)
	Submit(context.Context, sc.SubmitInput) (sc.Detail, error)
	List(context.Context, sc.ListQuery) (sc.Page, error)
	Read(context.Context, sc.DetailQuery) (sc.Detail, error)
	Approve(context.Context, sc.DecisionInput) (sc.Detail, error)
	Reject(context.Context, sc.DecisionInput) (sc.Detail, error)
}

func registerSkillChangeRoutes(router chi.Router, sessions sessionAuthenticator, s skillChangeUseCase, p authProtection) {
	router.Route("/api/skill-change-requests", func(r chi.Router) {
		r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(sessions))
		r.Get("/", skillChangeHandler(s, p, "list"))
		r.Get("/{id}", skillChangeHandler(s, p, "read"))
		r.Post("/{id}/approve", skillChangeHandler(s, p, "approve"))
		r.Post("/{id}/reject", skillChangeHandler(s, p, "reject"))
		r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeSkillChangeError(w, r, sc.ErrNotFound) })
		r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
			writeAuthError(w, r, 405, "METHOD_NOT_ALLOWED", "Phương thức không được hỗ trợ.")
		})
	})
}

type skillChangeEmployeeResponse struct {
	ID       int                   `json:"employee_id"`
	Code     string                `json:"employee_code"`
	Fullname string                `json:"fullname"`
	Position skillCategoryResponse `json:"position"`
}
type skillChangeSummaryResponse struct {
	RequestID   int                         `json:"request_id"`
	Employee    skillChangeEmployeeResponse `json:"employee"`
	Skill       skillCatalogResponse        `json:"skill"`
	Operation   string                      `json:"operation"`
	Source      string                      `json:"source"`
	Status      string                      `json:"status"`
	Version     int                         `json:"version"`
	RequestedAt time.Time                   `json:"requested_at"`
}
type skillChangeDetailResponse struct {
	skillChangeSummaryResponse
	Before           *sc.Values `json:"before_values"`
	Proposed         sc.Values  `json:"proposed_values"`
	Current          *sc.Values `json:"current_values"`
	Explanation      string     `json:"explanation"`
	ExternalEvidence *string    `json:"external_evidence"`
	ExpertOpinion    *string    `json:"expert_opinion"`
	RequestedBy      int        `json:"requested_by"`
	ResolvedBy       *int       `json:"resolved_by"`
	ResolvedAt       *time.Time `json:"resolved_at"`
	DecisionReason   *string    `json:"decision_reason"`
}
type officialSkillResponse struct {
	ID         int                  `json:"employee_skill_id"`
	EmployeeID int                  `json:"employee_id"`
	Skill      skillCatalogResponse `json:"skill"`
	Values     sc.Values            `json:"values"`
	ApprovedBy int                  `json:"approved_by"`
	ApprovedAt time.Time            `json:"approved_at"`
}

func changeSkillDTO(v sc.Skill) skillCatalogResponse {
	return skillCatalogResponse{ID: v.ID, Name: v.Name, Category: skillCategoryResponse{ID: v.Category.ID, Name: v.Category.Name}}
}
func skillChangeSummaryDTO(v sc.Summary) skillChangeSummaryResponse {
	return skillChangeSummaryResponse{
		RequestID: v.RequestID,
		Employee: skillChangeEmployeeResponse{
			ID: v.Employee.ID, Code: v.Employee.Code, Fullname: v.Employee.Fullname,
			Position: skillCategoryResponse{ID: v.Employee.Position.ID, Name: v.Employee.Position.Name},
		},
		Skill: changeSkillDTO(v.Skill), Operation: v.Operation, Source: v.Source,
		Status: v.Status, Version: v.Version, RequestedAt: v.RequestedAt,
	}
}
func skillChangeDetailDTO(v sc.Detail) skillChangeDetailResponse {
	return skillChangeDetailResponse{
		skillChangeSummaryResponse: skillChangeSummaryDTO(v.Summary),
		Before:                     v.Before, Proposed: v.Proposed, Current: v.Current,
		Explanation: v.Explanation, ExternalEvidence: v.ExternalEvidence,
		ExpertOpinion: v.ExpertOpinion, RequestedBy: v.RequestedBy,
		ResolvedBy: v.ResolvedBy, ResolvedAt: v.ResolvedAt, DecisionReason: v.DecisionReason,
	}
}
func skillChangeHandler(s skillChangeUseCase, p authProtection, operation string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := sessionFromRequest(r)
		if !ok {
			writeSkillChangeError(w, r, sc.ErrUnauthenticated)
			return
		}
		director := slices.Contains(session.principal.SystemRoles, "DIRECTOR")
		if (operation == "approve" || operation == "reject") && !director {
			writeSkillChangeError(w, r, sc.ErrForbidden)
			return
		}
		q, err := parseSkillChangeQuery(r.URL.RawQuery, operation)
		if err != nil {
			writeSkillChangeError(w, r, err)
			return
		}
		q.ActorID = session.principal.UserID
		if q.Scope == "review" && !director {
			writeSkillChangeError(w, r, sc.ErrForbidden)
			return
		}
		if operation == "list" {
			page, err := s.List(r.Context(), q)
			if err != nil {
				writeSkillChangeError(w, r, err)
				return
			}
			out := struct {
				Items    []skillChangeSummaryResponse `json:"items"`
				Page     int64                        `json:"page"`
				PageSize int                          `json:"page_size"`
				Total    int64                        `json:"total"`
			}{Items: make([]skillChangeSummaryResponse, 0, len(page.Items)), Page: page.Page, PageSize: page.PageSize, Total: page.Total}
			for _, v := range page.Items {
				out.Items = append(out.Items, skillChangeSummaryDTO(v))
			}
			writeAuthJSON(w, 200, out)
			return
		}
		id, err := parseCatalogID(chi.URLParam(r, "id"))
		if err != nil {
			writeSkillChangeError(w, r, sc.ErrValidation)
			return
		}
		if operation == "official" {
			page, err := s.Official(r.Context(), sc.OfficialQuery{ActorID: q.ActorID, EmployeeID: id, SkillID: q.SkillID, Page: q.Page, PageSize: q.PageSize})
			if err != nil {
				writeSkillChangeError(w, r, err)
				return
			}
			out := struct {
				Items      []officialSkillResponse `json:"items"`
				EmployeeID int                     `json:"employee_id"`
				Page       int64                   `json:"page"`
				PageSize   int                     `json:"page_size"`
				Total      int64                   `json:"total"`
			}{Items: make([]officialSkillResponse, 0, len(page.Items)), EmployeeID: page.EmployeeID, Page: page.Page, PageSize: page.PageSize, Total: page.Total}
			for _, v := range page.Items {
				out.Items = append(out.Items, officialSkillResponse{ID: v.ID, EmployeeID: v.EmployeeID, Skill: changeSkillDTO(v.Skill), Values: v.Values, ApprovedBy: v.ApprovedBy, ApprovedAt: v.ApprovedAt})
			}
			writeAuthJSON(w, 200, out)
			return
		}
		var detail sc.Detail
		status := 200
		if operation == "read" {
			detail, err = s.Read(r.Context(), sc.DetailQuery{ActorID: q.ActorID, RequestID: id, Scope: q.Scope})
		} else {
			if !p.allowsMutation(r, session.secret) {
				writeSkillChangeError(w, r, sc.ErrForbidden)
				return
			}
			if !hasProfileChangeJSONContentType(r) {
				writeAuthError(w, r, 415, "UNSUPPORTED_MEDIA_TYPE", "Yêu cầu phải dùng JSON UTF-8 không nén.")
				return
			}
			key := ""
			if operation == "submit" {
				keys := r.Header.Values("Idempotency-Key")
				if len(keys) != 1 || !skillChangeKeyPattern.MatchString(keys[0]) {
					writeSkillChangeError(w, r, sc.ErrValidation)
					return
				}
				key = keys[0]
			}
			body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, skillChangeBodyLimit))
			var tooLarge *http.MaxBytesError
			if errors.As(readErr, &tooLarge) {
				writeAuthError(w, r, 413, "PAYLOAD_TOO_LARGE", "Dữ liệu vượt quá 64 KiB.")
				return
			}
			if readErr != nil {
				abortCanceledRequest(r, readErr)
				writeSkillChangeError(w, r, sc.ErrValidation)
				return
			}
			if operation == "submit" {
				in, e := decodeSkillSubmit(body)
				if e != nil {
					writeSkillChangeError(w, r, e)
					return
				}
				in.ActorID, in.EmployeeID, in.Key = q.ActorID, id, key
				detail, err = s.Submit(r.Context(), in)
				status = 201
			} else {
				in, e := decodeSkillDecision(body)
				if e != nil {
					writeSkillChangeError(w, r, e)
					return
				}
				in.ActorID, in.RequestID = q.ActorID, id
				if operation == "approve" {
					detail, err = s.Approve(r.Context(), in)
				} else {
					detail, err = s.Reject(r.Context(), in)
				}
			}
		}
		if err != nil {
			writeSkillChangeError(w, r, err)
			return
		}
		writeAuthJSON(w, status, skillChangeDetailDTO(detail))
	}
}
func writeSkillChangeError(w http.ResponseWriter, r *http.Request, err error) {
	// Kết quả commit chưa rõ phải giữ nguyên dù client vừa hủy request.
	if !errors.Is(err, sc.ErrCommitUnknown) {
		abortCanceledRequest(r, err)
	}
	status, code, message := 500, "INTERNAL_ERROR", "Không thể xử lý đề nghị kỹ năng."
	switch {
	case errors.Is(err, sc.ErrCommitUnknown):
		status, code, message = 503, "COMMIT_OUTCOME_UNKNOWN", "Kết quả lưu chưa rõ. Hãy tải lại danh sách để đối soát, không tự gửi lại."
	case errors.Is(err, sc.ErrValidation):
		status, code, message = 400, "VALIDATION_ERROR", "Dữ liệu đề nghị kỹ năng không hợp lệ."
	case errors.Is(err, sc.ErrNoChanges):
		status, code, message = 400, "NO_CHANGES", "Đề nghị không có thay đổi."
	case errors.Is(err, sc.ErrUnauthenticated):
		status, code, message = 401, "UNAUTHENTICATED", "Phiên đăng nhập không còn hợp lệ."
	case errors.Is(err, sc.ErrPasswordChangeRequired):
		status, code, message = 403, "PASSWORD_CHANGE_REQUIRED", "Bạn cần đổi mật khẩu trước khi tiếp tục."
	case errors.Is(err, sc.ErrForbidden):
		status, code, message = 403, "FORBIDDEN", "Bạn không được phép thực hiện yêu cầu này."
	case errors.Is(err, sc.ErrNotFound):
		status, code, message = 404, "NOT_FOUND", "Không tìm thấy tài nguyên."
	case errors.Is(err, sc.ErrStale):
		status, code, message = 409, "STALE_DATA", "Dữ liệu nền đã thay đổi. Hãy tải lại trước khi thao tác."
	case errors.Is(err, sc.ErrStaleRequest):
		status, code, message = 409, "STALE_REQUEST", "Phiên bản đề nghị đã thay đổi. Hãy tải lại chi tiết."
	case errors.Is(err, sc.ErrAlreadyResolved):
		status, code, message = 409, "REQUEST_ALREADY_RESOLVED", "Đề nghị đã được xử lý."
	case errors.Is(err, sc.ErrTargetInactive):
		status, code, message = 409, "TARGET_INACTIVE", "Nhân viên không còn hoạt động nên không thể chấp thuận."
	case errors.Is(err, sc.ErrPendingExists):
		status, code, message = 409, "PENDING_REQUEST_EXISTS", "Đã có đề nghị đang chờ cho kỹ năng này."
	case errors.Is(err, sc.ErrKeyReused):
		status, code, message = 409, "IDEMPOTENCY_CONFLICT", "Mã gửi đề nghị đã được dùng với nội dung khác."
	case errors.Is(err, sc.ErrKeyExpired):
		status, code, message = 409, "IDEMPOTENCY_KEY_EXPIRED", "Mã gửi đề nghị đã hết thời gian đối soát. Hãy xem lại lịch sử."
	case errors.Is(err, sc.ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		status, code, message = 503, "SERVICE_UNAVAILABLE", "Dịch vụ tạm thời không khả dụng."
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "xử lý đề nghị kỹ năng thất bại", "code", code, "request_id", middleware.GetReqID(r.Context()))
	}
	writeAuthError(w, r, status, code, message)
}

package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	ps "ai-staffing/internal/service/projectsetup"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type projectSetupUseCase interface {
	List(context.Context, ps.ListQuery) (ps.Page, error)
	Detail(context.Context, ps.DetailQuery) (ps.Info, error)
	Candidates(context.Context, ps.CandidateQuery) (ps.CandidatePage, error)
	Create(context.Context, ps.CreateCommand) (ps.Info, error)
	Appoint(context.Context, ps.AppointCommand) (ps.Info, error)
}

const projectBodyLimit = 65536

func registerProjectRoutes(router chi.Router, sessions sessionAuthenticator, setup projectSetupUseCase, structure projectStructureUseCase, p authProtection, manual AuthServices) {
	router.Route("/api/projects", func(r chi.Router) {
		r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(sessions))
		if setup != nil {
			r.Get("/", projectSetupHandler(setup, p, "list"))
			r.Post("/", projectSetupHandler(setup, p, "create"))
			r.Get("/{id}", projectSetupHandler(setup, p, "detail"))
			r.Patch("/{id}", projectSetupHandler(setup, p, "appoint"))
			r.Get("/{id}/technical-lead-candidates", projectSetupHandler(setup, p, "technical-lead-candidates"))
		}
		if structure != nil {
			r.Get("/{id}/task-groups", projectStructureHandler(structure, p, "groups"))
			r.Post("/{id}/task-groups", projectStructureHandler(structure, p, "create-group"))
			r.Get("/{id}/tasks", projectStructureHandler(structure, p, "tasks"))
			r.Post("/{id}/tasks", projectStructureHandler(structure, p, "create-task"))
		}
		registerManualAssignmentProjectRoutes(r, manual, p)
		projectRouteErrors(r)
	})
	if setup != nil {
		router.Route("/api/project-manager-candidates", func(r chi.Router) {
			r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(sessions))
			r.Get("/", projectSetupHandler(setup, p, "manager-candidates"))
			projectRouteErrors(r)
		})
	}
	if structure != nil {
		registerProjectStructureItemRoutes(router, sessions, structure, p)
	}
}

func projectRouteErrors(r chi.Router) {
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeProjectError(w, r, ps.ErrNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeAuthError(w, r, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Phương thức không được hỗ trợ.")
	})
}

func projectSetupHandler(s projectSetupUseCase, p authProtection, operation string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := sessionFromRequest(r)
		if !ok {
			writeProjectError(w, r, ps.ErrUnauthenticated)
			return
		}
		if operation == "create" || operation == "manager-candidates" {
			director := false
			for _, role := range session.principal.SystemRoles {
				if role == "DIRECTOR" {
					director = true
				}
			}
			if !director {
				writeProjectError(w, r, ps.ErrForbidden)
				return
			}
		}
		mutation := operation == "create" || operation == "appoint"
		if mutation && !p.allowsMutation(r, session.secret) {
			writeProjectError(w, r, ps.ErrForbidden)
			return
		}
		kind := "item"
		switch operation {
		case "list":
			kind = "projects"
		case "manager-candidates", "technical-lead-candidates":
			kind = "candidates"
		}
		q, err := parseProjectQuery(r.URL.RawQuery, kind)
		if err != nil {
			writeProjectError(w, r, err)
			return
		}
		id := 0
		if operation == "detail" || operation == "appoint" || operation == "technical-lead-candidates" {
			id, err = parseCatalogID(chi.URLParam(r, "id"))
			if err != nil {
				writeProjectError(w, r, ps.ErrValidation)
				return
			}
		}
		actor := session.principal.UserID
		list := ps.ListQuery{ActorID: actor, Page: q.Page, PageSize: q.PageSize, Query: q.Search, Status: q.Status}
		switch operation {
		case "list":
			page, err := s.List(r.Context(), list)
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, http.StatusOK, projectPageDTO(page))
		case "manager-candidates", "technical-lead-candidates":
			page, err := s.Candidates(r.Context(), ps.CandidateQuery{ListQuery: list, ProjectID: id})
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, http.StatusOK, projectCandidatePageDTO(page))
		case "detail":
			info, err := s.Detail(r.Context(), ps.DetailQuery{ActorID: actor, ProjectID: id})
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, http.StatusOK, projectInfoDTO(info))
		case "create", "appoint":
			body, ok := projectRequestBody(w, r)
			if !ok {
				return
			}
			var info ps.Info
			status := http.StatusOK
			if operation == "create" {
				command, decodeErr := decodeProjectCreate(body)
				if decodeErr != nil {
					writeProjectError(w, r, decodeErr)
					return
				}
				command.ActorID = actor
				info, err = s.Create(r.Context(), command)
				status = http.StatusCreated
			} else {
				command, decodeErr := decodeTechnicalLeadPatch(body)
				if decodeErr != nil {
					writeProjectError(w, r, decodeErr)
					return
				}
				command.ActorID, command.ProjectID = actor, id
				info, err = s.Appoint(r.Context(), command)
			}
			if err != nil {
				writeProjectError(w, r, err)
				return
			}
			writeAuthJSON(w, status, projectInfoDTO(info))
		}
	}
}

func projectRequestBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if !hasProfileChangeJSONContentType(r) {
		writeAuthError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Yêu cầu phải dùng JSON UTF-8 không mã hóa.")
		return nil, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, projectBodyLimit))
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		writeAuthError(w, r, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Dữ liệu vượt quá 64 KiB.")
		return nil, false
	}
	if err != nil {
		abortCanceledRequest(r, err)
		writeProjectError(w, r, ps.ErrValidation)
		return nil, false
	}
	return body, true
}

func writeProjectError(w http.ResponseWriter, r *http.Request, err error) {
	// Commit chưa rõ vẫn cần phản hồi đối soát, kể cả khi request đồng thời bị hủy.
	if !errors.Is(err, ps.ErrCommitUnknown) {
		abortCanceledRequest(r, err)
	}
	status, code, message := 500, "INTERNAL_ERROR", "Không thể xử lý dự án."
	switch {
	case errors.Is(err, ps.ErrCommitUnknown):
		status, code, message = 503, "COMMIT_OUTCOME_UNKNOWN", "Kết quả lưu chưa rõ. Hãy tải lại để đối soát, không tự gửi lại."
	case errors.Is(err, ps.ErrValidation):
		status, code, message = 400, "VALIDATION_ERROR", "Dữ liệu dự án không hợp lệ."
	case errors.Is(err, ps.ErrUnauthenticated):
		status, code, message = 401, "UNAUTHENTICATED", "Phiên đăng nhập không còn hợp lệ."
	case errors.Is(err, ps.ErrPasswordChangeRequired):
		status, code, message = 403, "PASSWORD_CHANGE_REQUIRED", "Bạn cần đổi mật khẩu trước khi tiếp tục."
	case errors.Is(err, ps.ErrForbidden):
		status, code, message = 403, "FORBIDDEN", "Bạn không được phép thực hiện yêu cầu này."
	case errors.Is(err, ps.ErrNotFound):
		status, code, message = 404, "NOT_FOUND", "Không tìm thấy tài nguyên dự án."
	case errors.Is(err, ps.ErrStale):
		status, code, message = 409, "STALE_DATA", "Dữ liệu đã thay đổi. Hãy tải lại trước khi thao tác."
	case errors.Is(err, ps.ErrProjectNotEditable):
		status, code, message = 409, "PROJECT_NOT_EDITABLE", "Trạng thái dự án không cho phép thay đổi."
	case errors.Is(err, ps.ErrTargetIneligible):
		status, code, message = 409, "TARGET_INELIGIBLE", "Người được chọn không còn đủ điều kiện."
	case errors.Is(err, ps.ErrResponsibilityConflict):
		status, code, message = 409, "RESPONSIBILITY_CONFLICT", "Trách nhiệm dự án đã thay đổi. Hãy tải lại trước khi thao tác."
	case errors.Is(err, ps.ErrProjectCodeConflict):
		status, code, message = 409, "PROJECT_CODE_CONFLICT", "Mã dự án đã tồn tại."
	case errors.Is(err, ps.ErrGroupNameConflict):
		status, code, message = 409, "GROUP_NAME_CONFLICT", "Tên nhóm đã tồn tại trong dự án."
	case errors.Is(err, ps.ErrTaskCodeConflict):
		status, code, message = 409, "TASK_CODE_CONFLICT", "Mã task đã tồn tại trong dự án."
	case errors.Is(err, ps.ErrSpecFrozen):
		status, code, message = 409, "SPEC_FROZEN", "Đặc tả đã khóa sau lần phân công đầu tiên."
	case errors.Is(err, ps.ErrReferenceConflict):
		status, code, message = 409, "REFERENCE_CONFLICT", "Dữ liệu tham chiếu đã thay đổi hoặc không còn phù hợp."
	case errors.Is(err, ps.ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		status, code, message = 503, "SERVICE_UNAVAILABLE", "Dịch vụ tạm thời không khả dụng."
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "xử lý dự án thất bại", "code", code, "request_id", middleware.GetReqID(r.Context()))
	}
	writeAuthError(w, r, status, code, message)
}

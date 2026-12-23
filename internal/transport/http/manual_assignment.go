package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	ma "ai-staffing/internal/service/manualassignment"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type manualAssignmentReadUseCase interface {
	Directory(context.Context, ma.DirectoryQuery) (ma.DirectoryPage, error)
	Personnel(context.Context, ma.DetailQuery) (ma.DirectoryDetail, error)
	Context(context.Context, ma.TaskQuery) (ma.Context, error)
	Candidates(context.Context, ma.CandidateQuery) (ma.CandidatePage, error)
	Preview(context.Context, ma.PreviewInput) (ma.Preview, error)
}
type manualAssignmentConfirmUseCase interface {
	Confirm(context.Context, ma.ConfirmInput) (ma.BatchResult, error)
	Result(context.Context, ma.ResultQuery) (ma.BatchResult, error)
}
type manualAssignmentStartUseCase interface {
	Start(context.Context, ma.StartInput) (ma.StartResult, error)
}
type myTasksUseCase interface {
	ListMyTasks(context.Context, ma.MyTaskQuery) (ma.MyTaskPage, error)
	MyTask(context.Context, ma.OwnTaskQuery) (ma.MyTaskDetail, error)
}

func registerManualAssignmentProjectRoutes(r chi.Router, s AuthServices, p authProtection) {
	if s.ManualAssignmentReads != nil {
		r.Get("/{id}/tasks/{task_id}/assignment-context", manualAssignmentHandler(s, p, "context"))
		r.Get("/{id}/tasks/{task_id}/candidates", manualAssignmentHandler(s, p, "candidates"))
		r.Post("/{id}/assignment-previews", manualAssignmentHandler(s, p, "preview"))
	}
	if s.ManualAssignments != nil {
		r.Post("/{id}/assignments", manualAssignmentHandler(s, p, "confirm"))
		r.Post("/{id}/assignment-results", manualAssignmentHandler(s, p, "result"))
	}
	if s.ManualAssignmentStart != nil {
		r.Post("/{id}/start", manualAssignmentHandler(s, p, "start"))
	}
}
func registerManualAssignmentRoutes(router chi.Router, s AuthServices, p authProtection) {
	if s.ManualAssignmentReads != nil {
		router.Route("/api/personnel", func(r chi.Router) {
			r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(s.Sessions))
			r.Get("/", manualAssignmentHandler(s, p, "directory"))
			r.Get("/{employee_id}", manualAssignmentHandler(s, p, "detail"))
			manualAssignmentRouteErrors(r)
		})
	}
	if s.MyTasks != nil || s.TaskExecutionReads != nil || s.TaskTransitions != nil || s.TaskSubmissions != nil {
		router.Route("/api/my-tasks", func(r chi.Router) {
			r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(s.Sessions))
			if s.MyTasks != nil {
				r.Get("/", manualAssignmentHandler(s, p, "my-tasks"))
				r.Get("/{task_id}", manualAssignmentHandler(s, p, "my-task"))
			}
			registerTaskExecutionOwnRoutes(r, s, p)
			manualAssignmentRouteErrors(r)
		})
	}
}
func manualAssignmentRouteErrors(r chi.Router) {
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeManualAssignmentError(w, r, ma.ErrNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeAuthError(w, r, 405, "METHOD_NOT_ALLOWED", "Phương thức không được hỗ trợ.")
	})
}

func manualAssignmentHandler(s AuthServices, p authProtection, operation string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := sessionFromRequest(r)
		if !ok {
			writeManualAssignmentError(w, r, ma.ErrUnauthenticated)
			return
		}
		if r.Method == http.MethodPost && !p.allowsMutation(r, session.secret) {
			writeManualAssignmentError(w, r, ma.ErrForbidden)
			return
		}
		kind := operation
		if operation == "my-task" {
			kind = "item"
		}
		q, err := parseManualAssignmentQuery(r.URL.RawQuery, kind)
		if err != nil {
			writeManualAssignmentError(w, r, err)
			return
		}
		actor := session.principal.UserID
		q.ActorID = actor
		projectID, taskID, employeeID := 0, 0, 0
		for _, field := range []struct {
			name string
			dest *int
		}{{"id", &projectID}, {"task_id", &taskID}, {"employee_id", &employeeID}} {
			value := chi.URLParam(r, field.name)
			if value != "" {
				*field.dest, err = parseCatalogID(value)
				if err != nil {
					writeManualAssignmentError(w, r, ma.ErrValidation)
					return
				}
			}
		}
		var response any
		status := http.StatusOK
		switch operation {
		case "directory":
			var v ma.DirectoryPage
			v, err = s.ManualAssignmentReads.Directory(r.Context(), q.DirectoryQuery)
			response = manualDirectoryPageDTO(v)
		case "detail":
			var v ma.DirectoryDetail
			v, err = s.ManualAssignmentReads.Personnel(r.Context(), ma.DetailQuery{ActorID: actor, EmployeeID: employeeID, Page: q.Page, PageSize: q.PageSize})
			response = manualDirectoryDetailDTO(v)
		case "context":
			var v ma.Context
			v, err = s.ManualAssignmentReads.Context(r.Context(), ma.TaskQuery{ActorID: actor, ProjectID: projectID, TaskID: taskID})
			response = manualContextDTO(v)
		case "candidates":
			var v ma.CandidatePage
			v, err = s.ManualAssignmentReads.Candidates(r.Context(), ma.CandidateQuery{DirectoryQuery: q.DirectoryQuery, ProjectID: projectID, TaskID: taskID, EmployeeID: q.EmployeeID})
			response = manualCandidatePageDTO(v)
		case "my-tasks":
			var v ma.MyTaskPage
			v, err = s.MyTasks.ListMyTasks(r.Context(), ma.MyTaskQuery{ActorID: actor, Page: q.Page, PageSize: q.PageSize, ProjectID: q.ProjectID, Search: q.Search, Status: q.Status})
			if v.Items == nil {
				v.Items = []ma.TaskSummary{}
			}
			response = v
		case "my-task":
			response, err = s.MyTasks.MyTask(r.Context(), ma.OwnTaskQuery{ActorID: actor, TaskID: taskID})
		default:
			body, valid := manualAssignmentRequestBody(w, r)
			if !valid {
				return
			}
			switch operation {
			case "preview", "confirm":
				items, e := decodeManualAssignmentBatch(body)
				if e != nil {
					writeManualAssignmentError(w, r, e)
					return
				}
				if operation == "preview" {
					var v ma.Preview
					v, err = s.ManualAssignmentReads.Preview(r.Context(), ma.PreviewInput{ActorID: actor, ProjectID: projectID, Items: items})
					response = manualPreviewDTO(v)
				} else {
					keys := r.Header.Values("Idempotency-Key")
					if len(keys) != 1 || !ma.ValidKey(keys[0]) {
						writeManualAssignmentError(w, r, ma.ErrValidation)
						return
					}
					response, err = s.ManualAssignments.Confirm(r.Context(), ma.ConfirmInput{ActorID: actor, ProjectID: projectID, Key: keys[0], Items: items})
					status = http.StatusCreated
				}
			case "result":
				key, e := decodeManualAssignmentString(body, "idempotency_key")
				if e != nil || !ma.ValidKey(key) {
					writeManualAssignmentError(w, r, ma.ErrValidation)
					return
				}
				response, err = s.ManualAssignments.Result(r.Context(), ma.ResultQuery{ActorID: actor, ProjectID: projectID, Key: key})
			case "start":
				expected, e := decodeManualAssignmentString(body, "expected_status")
				if e != nil {
					writeManualAssignmentError(w, r, e)
					return
				}
				var v ma.StartResult
				v, err = s.ManualAssignmentStart.Start(r.Context(), ma.StartInput{ActorID: actor, ProjectID: projectID, ExpectedStatus: expected})
				response = manualStartResponse{ProjectID: v.ProjectID, Status: v.Status, StartedAt: v.StartedAt}
			}
		}
		if err != nil {
			writeManualAssignmentError(w, r, err)
			return
		}
		writeAuthJSON(w, status, response)
	}
}
func manualAssignmentRequestBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if !hasProfileChangeJSONContentType(r) {
		writeAuthError(w, r, 415, "UNSUPPORTED_MEDIA_TYPE", "Yêu cầu phải dùng JSON UTF-8 không mã hóa.")
		return nil, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		writeAuthError(w, r, 413, "PAYLOAD_TOO_LARGE", "Dữ liệu vượt quá 64 KiB.")
		return nil, false
	}
	if err != nil {
		abortCanceledRequest(r, err)
		writeManualAssignmentError(w, r, ma.ErrValidation)
		return nil, false
	}
	return body, true
}
func writeManualAssignmentError(w http.ResponseWriter, r *http.Request, err error) {
	if !errors.Is(err, ma.ErrCommitUnknown) {
		abortCanceledRequest(r, err)
	}
	status, code, message := 500, "INTERNAL_ERROR", "Không thể xử lý phân công."
	switch {
	case errors.Is(err, ma.ErrCommitUnknown):
		status, code, message = 503, "COMMIT_OUTCOME_UNKNOWN", "Kết quả lưu chưa rõ. Hãy đối soát trước khi tiếp tục, không tự gửi lại."
	case errors.Is(err, ma.ErrValidation):
		status, code, message = 400, "VALIDATION_ERROR", "Dữ liệu yêu cầu không hợp lệ."
	case errors.Is(err, ma.ErrUnauthenticated):
		status, code, message = 401, "UNAUTHENTICATED", "Phiên đăng nhập không còn hợp lệ."
	case errors.Is(err, ma.ErrPasswordChangeRequired):
		status, code, message = 403, "PASSWORD_CHANGE_REQUIRED", "Bạn cần đổi mật khẩu trước khi tiếp tục."
	case errors.Is(err, ma.ErrForbidden):
		status, code, message = 403, "FORBIDDEN", "Bạn không được phép thực hiện yêu cầu này."
	case errors.Is(err, ma.ErrResultNotFound):
		status, code, message = 404, "RESULT_NOT_FOUND", "Chưa tìm thấy kết quả. Kết quả lưu vẫn chưa xác định; hãy tiếp tục đối soát."
	case errors.Is(err, ma.ErrNotFound):
		status, code, message = 404, "NOT_FOUND", "Không tìm thấy tài nguyên."
	case errors.Is(err, ma.ErrStale):
		status, code, message = 409, "STALE_DATA", "Dữ liệu nền đã thay đổi. Hãy tải lại để đối soát."
	case errors.Is(err, ma.ErrTaskAlreadyAssigned):
		status, code, message = 409, "TASK_ALREADY_ASSIGNED", "Công việc đã được giao."
	case errors.Is(err, ma.ErrTaskNotAssignable):
		status, code, message = 409, "TASK_NOT_ASSIGNABLE", "Công việc chưa đủ điều kiện giao."
	case errors.Is(err, ma.ErrProjectNotEditable):
		status, code, message = 409, "PROJECT_NOT_EDITABLE", "Trạng thái dự án không cho phép thao tác này."
	case errors.Is(err, ma.ErrProjectAlreadyStarted):
		status, code, message = 409, "PROJECT_ALREADY_STARTED", "Dự án đã bắt đầu."
	case errors.Is(err, ma.ErrNoAssignedTasks):
		status, code, message = 409, "NO_ASSIGNED_TASKS", "Cần giao ít nhất một công việc trước khi bắt đầu dự án."
	case errors.Is(err, ma.ErrSpecFrozen):
		status, code, message = 409, "SPEC_FROZEN", "Đặc tả đã khóa sau lần giao đầu tiên."
	case errors.Is(err, ma.ErrTargetIneligible):
		status, code, message = 409, "TARGET_INELIGIBLE", "Người được chọn không còn đủ điều kiện."
	case errors.Is(err, ma.ErrOverrideRequired):
		status, code, message = 409, "OVERRIDE_REASON_REQUIRED", "Cần lý do khi chọn người chưa đạt kỹ năng bắt buộc."
	case errors.Is(err, ma.ErrReferenceConflict):
		status, code, message = 409, "REFERENCE_CONFLICT", "Dữ liệu tham chiếu đã thay đổi."
	case errors.Is(err, ma.ErrKeyReused):
		status, code, message = 409, "IDEMPOTENCY_CONFLICT", "Khóa đã được dùng với nội dung khác."
	case errors.Is(err, ma.ErrKeyExpired):
		status, code, message = 409, "IDEMPOTENCY_KEY_EXPIRED", "Khóa xác nhận đã hết hạn đối soát."
	case errors.Is(err, ma.ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		status, code, message = 503, "SERVICE_UNAVAILABLE", "Dịch vụ tạm thời không khả dụng."
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "xử lý phân công thất bại", "code", code, "request_id", middleware.GetReqID(r.Context()))
	}
	var batch *ma.BatchError
	if status == 409 && errors.As(err, &batch) && len(batch.Items) > 0 {
		items := make([]manualErrorItem, 0, len(batch.Items))
		for _, item := range batch.Items {
			items = append(items, manualErrorItem{Index: item.Index, TaskID: item.TaskID, Code: item.Code})
		}
		writeAuthJSON(w, status, manualErrorResponse{Code: code, Message: message, RequestID: middleware.GetReqID(r.Context()), Items: items})
		return
	}
	writeAuthError(w, r, status, code, message)
}

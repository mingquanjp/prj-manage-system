package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	te "ai-staffing/internal/service/taskexecution"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type taskTransitionUseCase interface {
	Start(context.Context, te.TransitionInput) (te.TransitionResult, error)
	Pause(context.Context, te.TransitionInput) (te.TransitionResult, error)
	Resume(context.Context, te.TransitionInput) (te.TransitionResult, error)
}
type taskExecutionReadUseCase interface {
	Execution(context.Context, te.OwnTaskQuery) (te.Execution, error)
	ListContributions(context.Context, te.ContributionQuery) (te.ContributionPage, error)
	Contribution(context.Context, te.ContributionDetailQuery) (te.ContributionDetail, error)
}
type taskSubmissionUseCase interface {
	Submit(context.Context, te.SubmitInput) (te.SubmitOutcome, error)
	Lookup(context.Context, te.LookupInput) (te.Receipt, error)
}
type taskSubmissionReadUseCase interface {
	ListSubmissions(context.Context, te.SubmissionQuery) (te.SubmissionPage, error)
	Submission(context.Context, te.SubmissionDetailQuery) (te.SubmissionDetail, error)
}
type taskDecisionUseCase interface {
	Accept(context.Context, te.AcceptInput) (te.DecisionResult, error)
	RequestChanges(context.Context, te.RequestChangesInput) (te.DecisionResult, error)
}
type taskReviewUseCase interface {
	ListReviews(context.Context, te.ReviewQueueQuery) (te.ReviewQueuePage, error)
}

func registerTaskExecutionOwnRoutes(r chi.Router, s AuthServices, p authProtection) {
	if s.TaskExecutionReads != nil {
		r.Get("/{task_id}/execution", taskExecutionHandler(s, p, "execution"))
	}
	if s.TaskTransitions != nil {
		r.Post("/{task_id}/start", taskExecutionHandler(s, p, "start"))
		r.Post("/{task_id}/pause", taskExecutionHandler(s, p, "pause"))
		r.Post("/{task_id}/resume", taskExecutionHandler(s, p, "resume"))
	}
	if s.TaskSubmissions != nil {
		r.Post("/{task_id}/submissions", taskExecutionHandler(s, p, "submit"))
		r.Post("/{task_id}/submission-result", taskExecutionHandler(s, p, "lookup"))
	}
}
func registerTaskExecutionRoutes(router chi.Router, s AuthServices, p authProtection) {
	if s.TaskExecutionReads != nil {
		router.Route("/api/my-contributions", func(r chi.Router) {
			r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(s.Sessions))
			r.Get("/", taskExecutionHandler(s, p, "contributions"))
			r.Get("/{assignment_id}", taskExecutionHandler(s, p, "contribution"))
			taskExecutionRouteErrors(r)
		})
	}
	if s.TaskSubmissionReads != nil || s.TaskDecisions != nil {
		router.Route("/api/task-submissions", func(r chi.Router) {
			r.Use(serverAuthRequestID, recoverAuth, catalogNoStore, authenticateSession(s.Sessions))
			if s.TaskSubmissionReads != nil {
				r.Get("/{submission_id}", taskExecutionHandler(s, p, "submission"))
			}
			if s.TaskDecisions != nil {
				r.Post("/{submission_id}/accept", taskExecutionHandler(s, p, "accept"))
				r.Post("/{submission_id}/request-changes", taskExecutionHandler(s, p, "request-changes"))
			}
			taskExecutionRouteErrors(r)
		})
	}
}
func taskExecutionRouteErrors(r chi.Router) {
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeTaskExecutionError(w, r, te.ErrNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeAuthError(w, r, 405, "METHOD_NOT_ALLOWED", "Phương thức không được hỗ trợ.")
	})
}

func taskExecutionHandler(s AuthServices, p authProtection, operation string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := sessionFromRequest(r)
		if !ok {
			writeTaskExecutionError(w, r, te.ErrUnauthenticated)
			return
		}
		if r.Method == http.MethodPost && !p.allowsMutation(r, session.secret) {
			writeTaskExecutionError(w, r, te.ErrForbidden)
			return
		}
		q, err := parseTaskExecutionQuery(r.URL.RawQuery, operation)
		if err != nil {
			writeTaskExecutionError(w, r, err)
			return
		}
		actor := session.principal.UserID
		var taskID, projectID, assignmentID, submissionID int
		for _, field := range []struct {
			name string
			dest *int
		}{{"task_id", &taskID}, {"id", &projectID}, {"assignment_id", &assignmentID}, {"submission_id", &submissionID}} {
			if value := chi.URLParam(r, field.name); value != "" {
				*field.dest, err = parseTaskExecutionID(value)
				if err != nil {
					writeTaskExecutionError(w, r, te.ErrValidation)
					return
				}
			}
		}
		// /api/tasks dùng cùng tên tham số với route PST hiện hành.
		if operation == "submissions" {
			taskID = projectID
		}
		var response any
		status := http.StatusOK
		switch operation {
		case "execution":
			response, err = s.TaskExecutionReads.Execution(r.Context(), te.OwnTaskQuery{ActorID: actor, TaskID: taskID})
		case "contributions":
			response, err = s.TaskExecutionReads.ListContributions(r.Context(), te.ContributionQuery{ActorID: actor, TaskID: q.TaskID, ProjectID: q.ProjectID, Page: q.Page, PageSize: q.PageSize})
		case "contribution":
			response, err = s.TaskExecutionReads.Contribution(r.Context(), te.ContributionDetailQuery{ActorID: actor, AssignmentID: assignmentID})
		case "submissions":
			response, err = s.TaskSubmissionReads.ListSubmissions(r.Context(), te.SubmissionQuery{ActorID: actor, TaskID: taskID, AssignmentID: q.AssignmentID, Page: q.Page, PageSize: q.PageSize})
		case "submission":
			response, err = s.TaskSubmissionReads.Submission(r.Context(), te.SubmissionDetailQuery{ActorID: actor, SubmissionID: submissionID})
		case "reviews":
			response, err = s.TaskReviews.ListReviews(r.Context(), te.ReviewQueueQuery{ActorID: actor, ProjectID: projectID, TaskID: q.TaskID, Page: q.Page, PageSize: q.PageSize, Query: q.Search})
		default:
			body, valid := taskExecutionRequestBody(w, r)
			if !valid {
				return
			}
			in, e := decodeTaskExecutionBody(body, operation)
			if e != nil {
				writeTaskExecutionError(w, r, e)
				return
			}
			switch operation {
			case "start", "pause", "resume":
				command := te.TransitionInput{ActorID: actor, TaskID: taskID, ExpectedState: in.Expected, Reason: in.Reason}
				switch operation {
				case "start":
					response, err = s.TaskTransitions.Start(r.Context(), command)
				case "pause":
					response, err = s.TaskTransitions.Pause(r.Context(), command)
				case "resume":
					response, err = s.TaskTransitions.Resume(r.Context(), command)
				}
			case "submit":
				keys := r.Header.Values("Idempotency-Key")
				if len(keys) != 1 || !te.ValidSubmissionKey(keys[0]) {
					writeTaskExecutionError(w, r, te.ErrValidation)
					return
				}
				var result te.SubmitOutcome
				result, err = s.TaskSubmissions.Submit(r.Context(), te.SubmitInput{ActorID: actor, TaskID: taskID, ExpectedAssignmentID: in.Expected.ExpectedAssignmentID, ExpectedStatusHistoryID: in.Expected.ExpectedStatusHistoryID, Key: keys[0], ResultSummary: in.Summary, EvidenceLinks: in.Links})
				response = result
				if !result.IdempotentReplay {
					status = http.StatusCreated
				}
			case "lookup":
				response, err = s.TaskSubmissions.Lookup(r.Context(), te.LookupInput{ActorID: actor, TaskID: taskID, Key: in.Key})
			case "accept":
				response, err = s.TaskDecisions.Accept(r.Context(), te.AcceptInput{ActorID: actor, SubmissionID: submissionID, Comment: in.Comment})
			case "request-changes":
				response, err = s.TaskDecisions.RequestChanges(r.Context(), te.RequestChangesInput{ActorID: actor, SubmissionID: submissionID, Reason: in.Reason})
			}
		}
		if err != nil {
			writeTaskExecutionError(w, r, err)
			return
		}
		writeAuthJSON(w, status, response)
	}
}
func taskExecutionRequestBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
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
		writeTaskExecutionError(w, r, te.ErrValidation)
		return nil, false
	}
	return body, true
}
func writeTaskExecutionError(w http.ResponseWriter, r *http.Request, err error) {
	if !errors.Is(err, te.ErrCommitUnknown) {
		abortCanceledRequest(r, err)
	}
	status, code, message := 500, "INTERNAL_ERROR", "Không thể xử lý thực hiện công việc."
	switch {
	case errors.Is(err, te.ErrCommitUnknown):
		status, code, message = 503, "COMMIT_OUTCOME_UNKNOWN", "Kết quả lưu chưa rõ. Hãy đối soát trước khi tiếp tục, không tự gửi lại."
	case errors.Is(err, te.ErrValidation):
		status, code, message = 400, "VALIDATION_ERROR", "Dữ liệu yêu cầu không hợp lệ."
	case errors.Is(err, te.ErrUnauthenticated):
		status, code, message = 401, "UNAUTHENTICATED", "Phiên đăng nhập không còn hợp lệ."
	case errors.Is(err, te.ErrPasswordChangeRequired):
		status, code, message = 403, "PASSWORD_CHANGE_REQUIRED", "Bạn cần đổi mật khẩu trước khi tiếp tục."
	case errors.Is(err, te.ErrForbidden):
		status, code, message = 403, "FORBIDDEN", "Bạn không được phép thực hiện yêu cầu này."
	case errors.Is(err, te.ErrNotFound):
		status, code, message = 404, "NOT_FOUND", "Không tìm thấy tài nguyên."
	case errors.Is(err, te.ErrStaleTask):
		status, code, message = 409, "STALE_TASK", "Công việc đã thay đổi. Hãy tải lại trước khi thao tác."
	case errors.Is(err, te.ErrInvalidTaskState):
		status, code, message = 409, "INVALID_TASK_STATE", "Trạng thái công việc không cho phép thao tác này."
	case errors.Is(err, te.ErrInvalidProjectState):
		status, code, message = 409, "INVALID_PROJECT_STATE", "Trạng thái dự án không cho phép thao tác này."
	case errors.Is(err, te.ErrReferenceConflict):
		status, code, message = 409, "REFERENCE_CONFLICT", "Liên kết trách nhiệm đã thay đổi. Hãy tải lại để đối soát."
	case errors.Is(err, te.ErrStaleSubmission):
		status, code, message = 409, "STALE_SUBMISSION", "Lần nộp không còn là đầu ra đang chờ. Hãy tải lại để đối soát."
	case errors.Is(err, te.ErrAlreadyReviewed):
		status, code, message = 409, "SUBMISSION_ALREADY_REVIEWED", "Lần nộp đã có kết luận."
	case errors.Is(err, te.ErrKeyReused):
		status, code, message = 409, "IDEMPOTENCY_CONFLICT", "Khóa đã được dùng với nội dung khác."
	case errors.Is(err, te.ErrKeyExpired):
		status, code, message = 409, "IDEMPOTENCY_KEY_EXPIRED", "Khóa nộp đã hết hạn đối soát."
	case errors.Is(err, te.ErrResultNotFound):
		status, code, message = 409, "RESULT_NOT_FOUND", "Chưa tìm thấy biên nhận; kết quả nộp vẫn chưa xác định. Hãy tiếp tục đối soát."
	case errors.Is(err, te.ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		status, code, message = 503, "SERVICE_UNAVAILABLE", "Dịch vụ tạm thời không khả dụng."
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "xử lý thực hiện công việc thất bại", "code", code, "request_id", middleware.GetReqID(r.Context()))
	}
	writeAuthError(w, r, status, code, message)
}

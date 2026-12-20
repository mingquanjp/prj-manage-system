package taskexecution

import (
	"context"
	"errors"
	"time"
)

var (
	ErrKeyReused      = errors.New("task execution: idempotency conflict")
	ErrKeyExpired     = errors.New("task execution: idempotency key expired")
	ErrResultNotFound = errors.New("task execution: result not found; outcome remains unknown")
)

// LogEntry là dữ liệu nhật ký tại thời điểm nộp, thuộc đúng một lượt giao.
type LogEntry struct {
	TimelogID            int     `json:"timelog_id"`
	AssignmentID         int     `json:"assignment_id"`
	WorkDate             string  `json:"work_date"`
	DurationMinutes      int     `json:"duration_minutes"`
	Description          string  `json:"description"`
	OverDailyLimitReason *string `json:"over_daily_limit_reason"`
}

// LogSnapshot phiên bản 2 giữ các dòng hiệu lực; danh sách rỗng vẫn hợp lệ.
type LogSnapshot struct {
	SchemaVersion int        `json:"schema_version"`
	Logs          []LogEntry `json:"logs"`
}

// Review là kết luận đã lưu; không có port sửa hoặc xóa kết luận.
type Review struct {
	Result     string    `json:"result"`
	ReviewedBy Person    `json:"reviewed_by"`
	ReviewedAt time.Time `json:"reviewed_at"`
	Comment    *string   `json:"comment"`
}

// SubmissionRow chỉ chứa mốc lần nộp và kết luận trong quyền đọc.
type SubmissionRow struct {
	SubmissionID int       `json:"submission_id"`
	TaskID       int       `json:"task_id"`
	AssignmentID int       `json:"assignment_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	Review       *Review   `json:"review"`
}

// SubmissionPage giữ tổng và trang từ cùng snapshot quyền.
type SubmissionPage struct {
	Items    []SubmissionRow `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// SubmissionDetail mở minh chứng và snapshot trong quyền chính chủ hoặc PTCM hiện hành.
type SubmissionDetail struct {
	SubmissionID  int         `json:"submission_id"`
	Task          Task        `json:"task"`
	Spec          Spec        `json:"spec"`
	AssignmentID  int         `json:"assignment_id"`
	SubmittedBy   Person      `json:"submitted_by"`
	SubmittedAt   time.Time   `json:"submitted_at"`
	ResultSummary string      `json:"result_summary"`
	EvidenceLinks []string    `json:"evidence_links"`
	LogSnapshot   LogSnapshot `json:"log_snapshot"`
	Review        *Review     `json:"review"`
	CanReview     bool        `json:"can_review"`
}

// SubmissionQuery dùng assignment_id để thu hẹp đúng lượt, không mở rộng quyền.
type SubmissionQuery struct{ ActorID, TaskID, AssignmentID, Page, PageSize int }

// SubmissionDetailQuery lấy ActorID từ phiên server.
type SubmissionDetailQuery struct{ ActorID, SubmissionID int }

// SubmissionReadRepository kiểm quyền và đọc projection trong cùng snapshot.
type SubmissionReadRepository interface {
	ListSubmissions(context.Context, SubmissionQuery) (SubmissionPage, error)
	Submission(context.Context, SubmissionDetailQuery) (SubmissionDetail, error)
}

// SubmissionReadService kiểm đầu vào; port kiểm quyền trong snapshot đọc.
type SubmissionReadService struct{ repo SubmissionReadRepository }

// NewSubmissionReadService yêu cầu port projection đúng mục đích.
func NewSubmissionReadService(repo SubmissionReadRepository) (*SubmissionReadService, error) {
	if repo == nil {
		return nil, ErrValidation
	}
	return &SubmissionReadService{repo}, nil
}

// NormalizeSubmissionQuery áp mặc định phân trang và giữ ID trong miền int32.
func NormalizeSubmissionQuery(q SubmissionQuery) (SubmissionQuery, error) {
	if !ValidID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if !ValidID(q.TaskID) || !ValidID(q.Page) || q.PageSize < 1 || q.PageSize > 100 || (q.AssignmentID != 0 && !ValidID(q.AssignmentID)) {
		return q, ErrValidation
	}
	return q, nil
}

// ListSubmissions không trả dữ liệu thuộc lượt khác của chính chủ.
func (s *SubmissionReadService) ListSubmissions(ctx context.Context, q SubmissionQuery) (SubmissionPage, error) {
	q, err := NormalizeSubmissionQuery(q)
	if err != nil {
		return SubmissionPage{}, err
	}
	return s.repo.ListSubmissions(ctx, q)
}

// Submission trả ErrNotFound khi lần nộp không có hoặc ngoài quyền.
func (s *SubmissionReadService) Submission(ctx context.Context, q SubmissionDetailQuery) (SubmissionDetail, error) {
	if !ValidID(q.ActorID) {
		return SubmissionDetail{}, ErrUnauthenticated
	}
	if !ValidID(q.SubmissionID) {
		return SubmissionDetail{}, ErrValidation
	}
	return s.repo.Submission(ctx, q)
}

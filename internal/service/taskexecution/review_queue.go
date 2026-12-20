package taskexecution

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

// ReviewQueueQuery lấy ActorID từ phiên; TaskID chỉ thu hẹp hàng chờ của dự án.
type ReviewQueueQuery struct {
	ActorID, ProjectID, TaskID, Page, PageSize int
	Query                                      string
}

// ReviewQueueRow chỉ chứa nhận diện lần nộp, không mở nội dung minh chứng hoặc nhật ký.
type ReviewQueueRow struct {
	SubmissionID int       `json:"submission_id"`
	AssignmentID int       `json:"assignment_id"`
	TaskID       int       `json:"task_id"`
	TaskCode     string    `json:"task_code"`
	TaskName     string    `json:"task_name"`
	SubmittedBy  Person    `json:"submitted_by"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

// ReviewQueuePage giữ tổng và trang cùng snapshot quyền của PTCM hiện hành.
type ReviewQueuePage struct {
	Items    []ReviewQueueRow `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// ReviewQueueRepository kiểm trách nhiệm hiện hành trước khi đọc hàng chờ.
type ReviewQueueRepository interface {
	ListReviews(context.Context, ReviewQueueQuery) (ReviewQueuePage, error)
}

// ReviewQueueService chuẩn hóa bộ lọc mà không dựng hàng chờ từ danh sách task PST.
type ReviewQueueService struct{ repo ReviewQueueRepository }

// NewReviewQueueService yêu cầu port đọc nhất quán quyền, tổng và trang.
func NewReviewQueueService(repo ReviewQueueRepository) (*ReviewQueueService, error) {
	if repo == nil {
		return nil, ErrValidation
	}
	return &ReviewQueueService{repo}, nil
}

// NormalizeReviewQueueQuery tìm literal sau trim Unicode; offset được tính bằng int64 tại adapter.
func NormalizeReviewQueueQuery(q ReviewQueueQuery) (ReviewQueueQuery, error) {
	if !ValidID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if !ValidID(q.ProjectID) || (q.TaskID != 0 && !ValidID(q.TaskID)) || !ValidID(q.Page) || q.PageSize < 1 || q.PageSize > 100 || !ValidText(q.Query) {
		return q, ErrValidation
	}
	q.Query = strings.TrimSpace(q.Query)
	if utf8.RuneCountInString(q.Query) > 150 {
		return q, ErrValidation
	}
	return q, nil
}

// ListReviews không mở hàng chờ từ vai trò PM hoặc Giám đốc khi không là PTCM.
func (s *ReviewQueueService) ListReviews(ctx context.Context, q ReviewQueueQuery) (ReviewQueuePage, error) {
	q, err := NormalizeReviewQueueQuery(q)
	if err != nil {
		return ReviewQueuePage{}, err
	}
	return s.repo.ListReviews(ctx, q)
}

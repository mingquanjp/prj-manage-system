package taskexecution

import (
	"context"
	"time"
)

// ContributionQuery chỉ nhận bộ lọc đóng góp chính chủ, không nhận employee_id.
type ContributionQuery struct{ ActorID, TaskID, ProjectID, Page, PageSize int }

// NormalizeContributionQuery giữ giới hạn phân trang int32 và lọc ID chính xác.
func NormalizeContributionQuery(q ContributionQuery) (ContributionQuery, error) {
	if !ValidID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if !ValidID(q.Page) || q.PageSize < 1 || q.PageSize > 100 || (q.TaskID != 0 && !ValidID(q.TaskID)) || (q.ProjectID != 0 && !ValidID(q.ProjectID)) {
		return q, ErrValidation
	}
	return q, nil
}

// Offset tính int64 để trang lớn không tràn trước truy vấn.
func (q ContributionQuery) Offset() int64 { return int64(q.Page-1) * int64(q.PageSize) }

// ContributionRow chỉ mô tả một lượt giao đã kết thúc.
type ContributionRow struct {
	AssignmentID int       `json:"assignment_id"`
	TaskID       int       `json:"task_id"`
	TaskCode     string    `json:"task_code"`
	TaskName     string    `json:"task_name"`
	ProjectID    int       `json:"project_id"`
	ProjectCode  string    `json:"project_code"`
	ProjectName  string    `json:"project_name"`
	AssignedAt   time.Time `json:"assigned_at"`
	EndedAt      time.Time `json:"ended_at"`
	EndReason    string    `json:"end_reason"`
}

// ContributionPage giữ tổng và trang trong cùng snapshot quyền.
type ContributionPage struct {
	Items    []ContributionRow `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// ContributionDetail không chứa người đang thực hiện ở lượt sau.
type ContributionDetail struct {
	Contribution ContributionRow `json:"contribution"`
	Spec         Spec            `json:"spec"`
	AssignedBy   Person          `json:"assigned_by"`
	EndedBy      Person          `json:"ended_by"`
}

// ContributionDetailQuery định danh đúng lượt để kiểm quyền chính chủ.
type ContributionDetailQuery struct{ ActorID, AssignmentID int }

// ReadRepository kiểm phiên và projection đúng mục đích trong một snapshot.
type ReadRepository interface {
	Execution(context.Context, OwnTaskQuery) (Execution, error)
	ListContributions(context.Context, ContributionQuery) (ContributionPage, error)
	Contribution(context.Context, ContributionDetailQuery) (ContributionDetail, error)
}

// ReadService cung cấp các projection riêng cho lượt đang giao và đã kết thúc.
type ReadService struct{ repo ReadRepository }

// NewReadService yêu cầu repository đọc quyền cùng snapshot dữ liệu.
func NewReadService(r ReadRepository) (*ReadService, error) {
	if r == nil {
		return nil, ErrValidation
	}
	return &ReadService{r}, nil
}

// Execution chỉ đọc lượt đang mở khớp người hiện được giao.
func (s *ReadService) Execution(ctx context.Context, q OwnTaskQuery) (Execution, error) {
	if !ValidID(q.ActorID) {
		return Execution{}, ErrUnauthenticated
	}
	if !ValidID(q.TaskID) {
		return Execution{}, ErrValidation
	}
	return s.repo.Execution(ctx, q)
}

// ListContributions trả các lượt đã kết thúc của actor, không mở toàn dự án.
func (s *ReadService) ListContributions(ctx context.Context, q ContributionQuery) (ContributionPage, error) {
	q, err := NormalizeContributionQuery(q)
	if err != nil {
		return ContributionPage{}, err
	}
	return s.repo.ListContributions(ctx, q)
}

// Contribution chỉ trả đặc tả và mốc của đúng lượt thuộc actor.
func (s *ReadService) Contribution(ctx context.Context, q ContributionDetailQuery) (ContributionDetail, error) {
	if !ValidID(q.ActorID) {
		return ContributionDetail{}, ErrUnauthenticated
	}
	if !ValidID(q.AssignmentID) {
		return ContributionDetail{}, ErrValidation
	}
	return s.repo.Contribution(ctx, q)
}

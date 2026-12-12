package manualassignment

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

// MyTaskQuery không nhận employee_id; chủ sở hữu luôn được suy từ actor server.
type MyTaskQuery struct {
	ActorID, Page, PageSize, ProjectID int
	Search, Status                     string
}

// OwnTaskQuery xác định task cần đọc theo người đang đăng nhập.
type OwnTaskQuery struct{ ActorID, TaskID int }

// TaskSummary chỉ mở thông tin dự án cần cho một việc đang giao chính chủ.
type TaskSummary struct {
	TaskID        int       `json:"task_id"`
	TaskCode      string    `json:"task_code"`
	TaskName      string    `json:"task_name"`
	ProjectID     int       `json:"project_id"`
	ProjectCode   string    `json:"project_code"`
	ProjectName   string    `json:"project_name"`
	ProjectStatus string    `json:"project_status"`
	TaskStatus    string    `json:"task_status"`
	AssignmentID  int       `json:"assignment_id"`
	AssignedAt    time.Time `json:"assigned_at"`
}

// MyTaskPage có danh sách và tổng số từ cùng snapshot quyền.
type MyTaskPage struct {
	Items    []TaskSummary `json:"items"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

// MyTaskDetail không cấp quyền workspace hoặc thao tác thực hiện công việc.
type MyTaskDetail struct {
	Summary            TaskSummary `json:"summary"`
	Spec               Spec        `json:"spec"`
	AssignedBy         Person      `json:"assigned_by"`
	ExecutionAvailable bool        `json:"execution_available"`
}

// MyTasksRepository kiểm phiên thường và lượt giao hiện hành trong cùng snapshot.
type MyTasksRepository interface {
	ListMyTasks(context.Context, MyTaskQuery) (MyTaskPage, error)
	MyTask(context.Context, OwnTaskQuery) (MyTaskDetail, error)
}

// MyTasksService giữ validation độc lập HTTP/DB; quyền chính chủ do port kiểm lại.
type MyTasksService struct{ repo MyTasksRepository }

// NewMyTasksService yêu cầu port đọc đúng mục đích chính chủ.
func NewMyTasksService(repo MyTasksRepository) (*MyTasksService, error) {
	if repo == nil {
		return nil, ErrValidation
	}
	return &MyTasksService{repo: repo}, nil
}

// NormalizeMyTaskQuery giữ bộ lọc trạng thái theo contract; không tự đổi nghĩa trạng thái.
func NormalizeMyTaskQuery(q MyTaskQuery) (MyTaskQuery, error) {
	if !ValidID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if !ValidID(q.Page) || q.PageSize < 1 || q.PageSize > 100 || (q.ProjectID != 0 && !ValidID(q.ProjectID)) || !ValidText(q.Search) {
		return q, ErrValidation
	}
	q.Search = strings.TrimSpace(q.Search)
	if utf8.RuneCountInString(q.Search) > 100 {
		return q, ErrValidation
	}
	switch q.Status {
	case "", "ASSIGNED", "IN_PROGRESS", "PAUSED", "PENDING_REVIEW":
	default:
		return q, ErrValidation
	}
	return q, nil
}

// Offset dùng int64 để page lớn không tràn trước truy vấn PostgreSQL.
func (q MyTaskQuery) Offset() int64 { return int64(q.Page-1) * int64(q.PageSize) }

// ListMyTasks chỉ đọc các lượt giao của actor, kể cả project còn PLANNING.
func (s *MyTasksService) ListMyTasks(ctx context.Context, q MyTaskQuery) (MyTaskPage, error) {
	q, err := NormalizeMyTaskQuery(q)
	if err != nil {
		return MyTaskPage{}, err
	}
	return s.repo.ListMyTasks(ctx, q)
}

// MyTask trả ErrNotFound khi task không có hoặc ngoài lượt giao hiện hành của actor.
func (s *MyTasksService) MyTask(ctx context.Context, q OwnTaskQuery) (MyTaskDetail, error) {
	if !ValidID(q.ActorID) {
		return MyTaskDetail{}, ErrUnauthenticated
	}
	if !ValidID(q.TaskID) {
		return MyTaskDetail{}, ErrValidation
	}
	return s.repo.MyTask(ctx, q)
}

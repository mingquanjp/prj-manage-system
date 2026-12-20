package taskexecution

import (
	"context"
	"time"
)

// TransitionInput nhận ActorID từ server và cặp định danh từ bản đã đọc.
type TransitionInput struct {
	ActorID, TaskID int
	ExpectedState
	Reason string
}

// TransitionResult giữ ID và thời điểm sự kiện đã lưu để caller đối soát.
type TransitionResult struct {
	TaskID          int       `json:"task_id"`
	AssignmentID    int       `json:"assignment_id"`
	TaskStatus      string    `json:"task_status"`
	StatusHistoryID int       `json:"status_history_id"`
	OccurredAt      time.Time `json:"occurred_at"`
}

// TransitionRepository đổi trạng thái và thêm history cùng commit, không tự retry.
type TransitionRepository interface {
	Transition(context.Context, TransitionInput, string) (TransitionResult, error)
}

// TransitionService kiểm đầu vào; repository kiểm lại quyền và dữ liệu dưới khóa.
type TransitionService struct{ repo TransitionRepository }

// NewTransitionService yêu cầu port lưu trạng thái và history nguyên tử.
func NewTransitionService(r TransitionRepository) (*TransitionService, error) {
	if r == nil {
		return nil, ErrValidation
	}
	return &TransitionService{repo: r}, nil
}

// NormalizeTransition chỉ nhận lý do ở PAUSE và chuẩn hóa trước khi lưu.
func NormalizeTransition(in TransitionInput, action string) (TransitionInput, error) {
	if !ValidID(in.ActorID) {
		return in, ErrUnauthenticated
	}
	if !ValidID(in.TaskID) || !ValidID(in.ExpectedAssignmentID) || !ValidID(in.ExpectedStatusHistoryID) {
		return in, ErrValidation
	}
	switch action {
	case "START", "RESUME":
		if in.Reason != "" {
			return in, ErrValidation
		}
	case "PAUSE":
		var err error
		in.Reason, err = NormalizeRequiredText(in.Reason)
		if err != nil {
			return in, err
		}
	default:
		return in, ErrValidation
	}
	return in, nil
}
func (s *TransitionService) transition(ctx context.Context, in TransitionInput, action string) (TransitionResult, error) {
	in, err := NormalizeTransition(in, action)
	if err != nil {
		return TransitionResult{}, err
	}
	return s.repo.Transition(ctx, in, action)
}

// Start yêu cầu task ASSIGNED và bản đã đọc còn hiện hành.
func (s *TransitionService) Start(ctx context.Context, in TransitionInput) (TransitionResult, error) {
	return s.transition(ctx, in, "START")
}

// Pause yêu cầu task IN_PROGRESS và lý do có nội dung.
func (s *TransitionService) Pause(ctx context.Context, in TransitionInput) (TransitionResult, error) {
	return s.transition(ctx, in, "PAUSE")
}

// Resume yêu cầu task PAUSED; không tạo nhật ký hoặc tính giờ.
func (s *TransitionService) Resume(ctx context.Context, in TransitionInput) (TransitionResult, error) {
	return s.transition(ctx, in, "RESUME")
}

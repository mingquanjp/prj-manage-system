package manualassignment

import (
	"context"
	"errors"
	"time"
)

var (
	ErrProjectAlreadyStarted = errors.New("manual assignment: project already started")
	ErrNoAssignedTasks       = errors.New("manual assignment: no assigned tasks")
)

// StartInput lấy ActorID từ phiên server; ExpectedStatus chỉ chấp nhận PLANNING.
type StartInput struct {
	ActorID, ProjectID int
	ExpectedStatus     string
}

// StartResult giữ thời điểm đã ghi trong lịch sử, không phải thời điểm client nhận phản hồi.
type StartResult struct {
	ProjectID int
	Status    string
	StartedAt time.Time
}

// StartRepository đổi project và ghi lịch sử nguyên tử; không bắt đầu task hoặc tự retry commit.
type StartRepository interface {
	Start(context.Context, StartInput) (StartResult, error)
}

// StartService kiểm đầu vào; port kiểm lại PM và điều kiện dự án trong transaction.
type StartService struct{ repo StartRepository }

// NewStartService yêu cầu port chịu trách nhiệm transaction Start.
func NewStartService(repo StartRepository) (*StartService, error) {
	if repo == nil {
		return nil, ErrValidation
	}
	return &StartService{repo: repo}, nil
}

// ValidateStartInput không chấp nhận trạng thái đích hoặc danh tính PM do client suy ra.
func ValidateStartInput(in StartInput) error {
	if !ValidID(in.ActorID) {
		return ErrUnauthenticated
	}
	if !ValidID(in.ProjectID) || in.ExpectedStatus != "PLANNING" {
		return ErrValidation
	}
	return nil
}

// Start trả ErrCommitUnknown khi chưa xác nhận commit; caller đọc project để đối soát, không tự retry.
func (s *StartService) Start(ctx context.Context, in StartInput) (StartResult, error) {
	if err := ValidateStartInput(in); err != nil {
		return StartResult{}, err
	}
	result, err := s.repo.Start(ctx, in)
	if err != nil {
		return StartResult{}, err
	}
	if result.ProjectID != in.ProjectID || result.Status != "IN_PROGRESS" || result.StartedAt.IsZero() {
		return StartResult{}, ErrPersistence
	}
	return result, nil
}

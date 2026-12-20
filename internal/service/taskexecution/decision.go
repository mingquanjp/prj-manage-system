package taskexecution

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrAlreadyReviewed = errors.New("task execution: submission already reviewed")
	ErrStaleSubmission = errors.New("task execution: stale submission")
)

// AcceptInput chỉ nhận nhận xét; actor do phiên server cung cấp.
type AcceptInput struct {
	ActorID, SubmissionID int
	Comment               *string
}

// RequestChangesInput bắt buộc lý do để người nộp biết phần cần sửa.
type RequestChangesInput struct {
	ActorID, SubmissionID int
	Reason                string
}

// DecisionCommand chỉ do use case tạo; repository kiểm lại quyền và kết luận dưới khóa.
type DecisionCommand struct {
	ActorID, SubmissionID int
	Result                string
	Comment               *string
}

// DecisionResult chỉ có giá trị khi transaction đã xác nhận commit.
type DecisionResult struct {
	SubmissionID int    `json:"submission_id"`
	AssignmentID int    `json:"assignment_id"`
	TaskID       int    `json:"task_id"`
	TaskStatus   string `json:"task_status"`
	Review       Review `json:"review"`
}

// DecisionRepository ghi kết luận một lần cùng trạng thái, lịch sử và thông báo.
type DecisionRepository interface {
	Decide(context.Context, DecisionCommand) (DecisionResult, error)
}

// DecisionService không thử lại quyết định khi chưa rõ kết quả commit.
type DecisionService struct{ repo DecisionRepository }

// NewDecisionService yêu cầu port transaction nghiệm thu.
func NewDecisionService(repo DecisionRepository) (*DecisionService, error) {
	if repo == nil {
		return nil, ErrValidation
	}
	return &DecisionService{repo}, nil
}

// NormalizeDecision giữ nguyên nội dung bên trong, không chuẩn hóa Unicode NFC.
func NormalizeDecision(in DecisionCommand) (DecisionCommand, error) {
	if !ValidID(in.ActorID) {
		return in, ErrUnauthenticated
	}
	if !ValidID(in.SubmissionID) || (in.Result != "ACCEPTED" && in.Result != "REJECTED") {
		return in, ErrValidation
	}
	if in.Comment != nil {
		if !ValidText(*in.Comment) {
			return in, ErrValidation
		}
		value := strings.TrimSpace(*in.Comment)
		if utf8.RuneCountInString(value) > 2000 {
			return in, ErrValidation
		}
		in.Comment = nil
		if value != "" {
			in.Comment = &value
		}
	}
	if in.Result == "REJECTED" && in.Comment == nil {
		return in, ErrValidation
	}
	return in, nil
}

func (s *DecisionService) decide(ctx context.Context, in DecisionCommand) (DecisionResult, error) {
	in, err := NormalizeDecision(in)
	if err != nil {
		return DecisionResult{}, err
	}
	return s.repo.Decide(ctx, in)
}

// Accept kết thúc đúng lượt đang chờ, không thay đổi đặc tả công việc.
func (s *DecisionService) Accept(ctx context.Context, in AcceptInput) (DecisionResult, error) {
	return s.decide(ctx, DecisionCommand{ActorID: in.ActorID, SubmissionID: in.SubmissionID, Result: "ACCEPTED", Comment: in.Comment})
}

// RequestChanges giữ lượt giao mở; lần nộp tiếp theo có định danh mới.
func (s *DecisionService) RequestChanges(ctx context.Context, in RequestChangesInput) (DecisionResult, error) {
	return s.decide(ctx, DecisionCommand{ActorID: in.ActorID, SubmissionID: in.SubmissionID, Result: "REJECTED", Comment: &in.Reason})
}

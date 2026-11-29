package skillchange

import (
	"context"
	"log/slog"
	"reflect"
)

// DecisionInput nhận actor từ phiên server; nội dung riêng tư chỉ được xuất qua
// projection có quyền. ExpectedVersion là phiên bản nội dung người duyệt đã đọc.
type DecisionInput struct {
	ActorID, RequestID, ExpectedVersion int
	Reason                              string
	ExpertOpinion                       *string
}

func (DecisionInput) String() string               { return "[skill decision redacted]" }
func (in DecisionInput) GoString() string          { return in.String() }
func (DecisionInput) LogValue() slog.Value         { return slog.StringValue("[skill decision redacted]") }
func (DecisionInput) MarshalJSON() ([]byte, error) { return nil, ErrPersistence }

// PrepareDecision chuẩn hóa lý do và ý kiến cho cả hai quyết định; repository
// vẫn phải kiểm quyền, PENDING và phiên bản hiện hành dưới khóa.
func PrepareDecision(in DecisionInput) (DecisionInput, error) {
	if !validID(in.ActorID) {
		return DecisionInput{}, ErrUnauthenticated
	}
	if !validID(in.RequestID) || !validID(in.ExpectedVersion) {
		return DecisionInput{}, ErrValidation
	}
	var err error
	in.Reason, err = normalizeText(in.Reason, true)
	if err != nil {
		return DecisionInput{}, err
	}
	in.ExpertOpinion, err = normalizeOptional(in.ExpertOpinion)
	if err != nil {
		return DecisionInput{}, err
	}
	return in, nil
}

// Approve công nhận toàn bộ proposed và quyết định trong cùng transaction.
// ErrCommitUnknown yêu cầu đối soát bằng GET, không được tự gửi lại quyết định.
func (s *Service) Approve(ctx context.Context, in DecisionInput) (Detail, error) {
	in, err := PrepareDecision(in)
	if err != nil {
		return Detail{}, err
	}
	d, err := s.repo.Approve(ctx, in)
	if err != nil {
		return Detail{}, err
	}
	if !validDecisionResult(d, in, "APPROVED") || !reflect.DeepEqual(d.Current, &d.Proposed) {
		return Detail{}, ErrPersistence
	}
	return d, nil
}

// Reject giữ official hiện hành; before không cần còn khớp để kết thúc đề nghị.
func (s *Service) Reject(ctx context.Context, in DecisionInput) (Detail, error) {
	in, err := PrepareDecision(in)
	if err != nil {
		return Detail{}, err
	}
	d, err := s.repo.Reject(ctx, in)
	if err != nil {
		return Detail{}, err
	}
	if !validDecisionResult(d, in, "REJECTED") {
		return Detail{}, ErrPersistence
	}
	return d, nil
}

func validDecisionResult(d Detail, in DecisionInput, status string) bool {
	return ValidateDetail(d) == nil && d.RequestID == in.RequestID && d.Version == in.ExpectedVersion &&
		d.Status == status && d.ResolvedBy != nil && *d.ResolvedBy == in.ActorID &&
		d.DecisionReason != nil && *d.DecisionReason == in.Reason && reflect.DeepEqual(d.ExpertOpinion, in.ExpertOpinion)
}

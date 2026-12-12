package manualassignment

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"log/slog"
	"sort"
	"strconv"
)

// ConfirmInput không được đưa key/lý do phân công vào log.
type ConfirmInput struct {
	ActorID, ProjectID int
	Key                string
	Items              []DraftItem
}

func (ConfirmInput) String() string               { return "[manual assignment redacted]" }
func (in ConfirmInput) GoString() string          { return in.String() }
func (ConfirmInput) LogValue() slog.Value         { return slog.StringValue("[manual assignment redacted]") }
func (ConfirmInput) MarshalJSON() ([]byte, error) { return nil, ErrPersistence }

// ConfirmCommand chứa đúng payload chuẩn hóa đã dùng để tạo hash.
type ConfirmCommand struct {
	Input ConfirmInput
	Hash  [32]byte
}

func (ConfirmCommand) String() string               { return "[manual assignment redacted]" }
func (in ConfirmCommand) GoString() string          { return in.String() }
func (ConfirmCommand) LogValue() slog.Value         { return slog.StringValue("[manual assignment redacted]") }
func (ConfirmCommand) MarshalJSON() ([]byte, error) { return nil, ErrPersistence }

// ResultQuery tra ledger theo actor/project; không tìm thấy không chứng minh rollback.
type ResultQuery struct {
	ActorID, ProjectID int
	Key                string
}

func (ResultQuery) String() string     { return "[manual assignment result lookup redacted]" }
func (q ResultQuery) GoString() string { return q.String() }
func (ResultQuery) LogValue() slog.Value {
	return slog.StringValue("[manual assignment result lookup redacted]")
}
func (ResultQuery) MarshalJSON() ([]byte, error) { return nil, ErrPersistence }

// ConfirmRepository ghi toàn bộ batch và ledger trong một transaction; không tự retry commit.
type ConfirmRepository interface {
	Confirm(context.Context, ConfirmCommand) (BatchResult, error)
	Result(context.Context, ResultQuery) (BatchResult, error)
}

// ConfirmService chuẩn hóa payload trước khi chuyển quyền/transaction sang port.
type ConfirmService struct{ repo ConfirmRepository }

// NewConfirmService dùng port chịu trách nhiệm quyền hiện hành và transaction nguyên tử.
func NewConfirmService(repo ConfirmRepository) *ConfirmService { return &ConfirmService{repo} }

// Confirm không tự retry; ErrCommitUnknown yêu cầu caller tra ledger trước khi quyết định bước tiếp.
func (s *ConfirmService) Confirm(ctx context.Context, in ConfirmInput) (BatchResult, error) {
	cmd, err := PrepareConfirm(in)
	if err != nil {
		return BatchResult{}, err
	}
	result, err := s.repo.Confirm(ctx, cmd)
	if err != nil {
		return BatchResult{}, err
	}
	if !ValidResult(result, in.ProjectID) || len(result.Items) != len(cmd.Input.Items) {
		return BatchResult{}, ErrPersistence
	}
	targets := make(map[int]int, len(cmd.Input.Items))
	for _, item := range cmd.Input.Items {
		targets[item.TaskID] = item.EmployeeID
	}
	for _, item := range result.Items {
		if targets[item.TaskID] != item.EmployeeID {
			return BatchResult{}, ErrPersistence
		}
	}
	return result, nil
}

// Result đối soát ledger trong cửa sổ 24 giờ; không tìm thấy không chứng minh rollback.
func (s *ConfirmService) Result(ctx context.Context, q ResultQuery) (BatchResult, error) {
	if !ValidID(q.ActorID) {
		return BatchResult{}, ErrUnauthenticated
	}
	if !ValidID(q.ProjectID) || !ValidKey(q.Key) {
		return BatchResult{}, ErrValidation
	}
	result, err := s.repo.Result(ctx, q)
	if err != nil {
		return BatchResult{}, err
	}
	if !ValidResult(result, q.ProjectID) || !result.Replayed {
		return BatchResult{}, ErrPersistence
	}
	return result, nil
}

// Operation tách phạm vi key giữa các project của cùng actor.
func Operation(projectID int) string { return "MANUAL_ASSIGN:" + strconv.Itoa(projectID) }

// PrepareConfirm sắp bản sao để hash không phụ thuộc thứ tự request; index lỗi vẫn theo input.
func PrepareConfirm(in ConfirmInput) (ConfirmCommand, error) {
	if !ValidID(in.ActorID) {
		return ConfirmCommand{}, ErrUnauthenticated
	}
	if !ValidID(in.ProjectID) || !ValidKey(in.Key) {
		return ConfirmCommand{}, ErrValidation
	}
	items, err := NormalizeItems(in.Items)
	if err != nil {
		return ConfirmCommand{}, err
	}
	in.Items = items
	sorted := append([]DraftItem(nil), items...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].TaskID < sorted[j].TaskID })
	rows := make([]any, 0, len(sorted))
	for _, v := range sorted {
		rows = append(rows, []any{v.TaskID, v.EmployeeID, v.SpecFingerprint, v.SkillFingerprint, v.AdjustReason})
	}
	b, err := json.Marshal([]any{1, in.ProjectID, rows})
	if err != nil {
		return ConfirmCommand{}, ErrValidation
	}
	return ConfirmCommand{Input: in, Hash: sha256.Sum256(b)}, nil
}

// ValidResult kiểm projection lịch sử trước khi trả qua ranh giới service.
func ValidResult(result BatchResult, projectID int) bool {
	if result.ProjectID != projectID || result.CommittedAt.IsZero() || len(result.Items) < 1 || len(result.Items) > 20 {
		return false
	}
	tasks, assignments := map[int]bool{}, map[int]bool{}
	for _, item := range result.Items {
		if !ValidID(item.AssignmentID) || !ValidID(item.TaskID) || !ValidID(item.EmployeeID) || !item.AssignedAt.Equal(result.CommittedAt) || tasks[item.TaskID] || assignments[item.AssignmentID] {
			return false
		}
		tasks[item.TaskID] = true
		assignments[item.AssignmentID] = true
	}
	return true
}

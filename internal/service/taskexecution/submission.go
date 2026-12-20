package taskexecution

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ReplayWindow là thời hạn dùng lại key nộp, tính từ thời điểm biên nhận đã lưu.
const ReplayWindow = 24 * time.Hour

var submissionKey = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// SubmitInput chỉ nhận danh tính từ phiên; snapshot do repository chụp trong transaction.
type SubmitInput struct {
	ActorID, TaskID, ExpectedAssignmentID, ExpectedStatusHistoryID int
	Key, ResultSummary                                             string
	EvidenceLinks                                                  []string
}

// SubmissionCommand giữ payload chuẩn hóa và hash tương ứng, không tính lại từ DTO khác.
type SubmissionCommand struct {
	Input SubmitInput
	Hash  [32]byte
}

// Receipt giữ các giá trị tại lần nộp, không đổi theo kết luận về sau.
type Receipt struct {
	SubmissionID int       `json:"submission_id"`
	TaskID       int       `json:"task_id"`
	AssignmentID int       `json:"assignment_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

// SubmitOutcome phân biệt lần nộp mới với biên nhận replay đã lưu.
type SubmitOutcome struct {
	Receipt          Receipt `json:"receipt"`
	IdempotentReplay bool    `json:"idempotent_replay"`
}

// LookupInput không đưa key vào URL; actor được cung cấp từ phiên server.
type LookupInput struct {
	ActorID, TaskID int
	Key             string
}

// SubmissionRepository phải lưu submission, history, notification và receipt nguyên tử.
type SubmissionRepository interface {
	Submit(context.Context, SubmissionCommand) (SubmitOutcome, error)
	Lookup(context.Context, LookupInput) (Receipt, error)
}

// SubmissionService chuẩn hóa nội dung trước khi giao cho transaction port.
type SubmissionService struct{ repo SubmissionRepository }

// NewSubmissionService yêu cầu port lưu nguyên tử và không tự retry commit.
func NewSubmissionService(repo SubmissionRepository) (*SubmissionService, error) {
	if repo == nil {
		return nil, ErrValidation
	}
	return &SubmissionService{repo: repo}, nil
}

// SubmissionOperation giới hạn key theo task trong namespace TEX_SUBMIT.
func SubmissionOperation(taskID int) string { return fmt.Sprintf("TEX_SUBMIT:%d", taskID) }

// ValidSubmissionKey chỉ chấp nhận UUIDv4 chữ thường theo contract submit.
func ValidSubmissionKey(key string) bool { return submissionKey.MatchString(key) }

// NormalizeSubmission giữ thứ tự links và tạo hash từ đúng payload sau chuẩn hóa.
func NormalizeSubmission(in SubmitInput) (SubmissionCommand, error) {
	if !ValidID(in.ActorID) {
		return SubmissionCommand{}, ErrUnauthenticated
	}
	if !ValidID(in.TaskID) || !ValidID(in.ExpectedAssignmentID) || !ValidID(in.ExpectedStatusHistoryID) || !ValidSubmissionKey(in.Key) {
		return SubmissionCommand{}, ErrValidation
	}
	var err error
	in.ResultSummary, err = NormalizeRequiredText(in.ResultSummary)
	if err != nil {
		return SubmissionCommand{}, err
	}
	if len(in.EvidenceLinks) > 10 {
		return SubmissionCommand{}, ErrValidation
	}
	links := make([]string, 0, len(in.EvidenceLinks))
	for _, raw := range in.EvidenceLinks {
		if !utf8.ValidString(raw) {
			return SubmissionCommand{}, ErrValidation
		}
		link := strings.TrimSpace(raw)
		if n := utf8.RuneCountInString(link); n < 1 || n > 2048 {
			return SubmissionCommand{}, ErrValidation
		}
		if strings.ContainsFunc(link, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
			return SubmissionCommand{}, ErrValidation
		}
		u, err := url.Parse(link)
		if err != nil || u.User != nil || u.Hostname() == "" || (!strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https")) {
			return SubmissionCommand{}, ErrValidation
		}
		links = append(links, link)
	}
	in.EvidenceLinks = links
	data, err := json.Marshal([]any{1, in.TaskID, in.ExpectedAssignmentID, in.ExpectedStatusHistoryID, in.ResultSummary, in.EvidenceLinks})
	if err != nil {
		return SubmissionCommand{}, ErrValidation
	}
	return SubmissionCommand{Input: in, Hash: sha256.Sum256(data)}, nil
}

// Submit giữ riêng lỗi commit chưa rõ; caller phải đối soát thay vì tự gửi lại.
func (s *SubmissionService) Submit(ctx context.Context, in SubmitInput) (SubmitOutcome, error) {
	cmd, err := NormalizeSubmission(in)
	if err != nil {
		return SubmitOutcome{}, err
	}
	out, err := s.repo.Submit(ctx, cmd)
	if err != nil {
		return SubmitOutcome{}, err
	}
	if !ValidID(out.Receipt.SubmissionID) || out.Receipt.TaskID != in.TaskID || out.Receipt.AssignmentID != in.ExpectedAssignmentID || out.Receipt.SubmittedAt.IsZero() {
		return SubmitOutcome{}, ErrPersistence
	}
	return out, nil
}

// Lookup trả ErrResultNotFound khi chưa có biên nhận; kết quả đó không xác nhận rollback.
func (s *SubmissionService) Lookup(ctx context.Context, in LookupInput) (Receipt, error) {
	if !ValidID(in.ActorID) {
		return Receipt{}, ErrUnauthenticated
	}
	if !ValidID(in.TaskID) || !ValidSubmissionKey(in.Key) {
		return Receipt{}, ErrValidation
	}
	receipt, err := s.repo.Lookup(ctx, in)
	if err != nil {
		return Receipt{}, err
	}
	if !ValidID(receipt.SubmissionID) || receipt.TaskID != in.TaskID || !ValidID(receipt.AssignmentID) || receipt.SubmittedAt.IsZero() {
		return Receipt{}, ErrPersistence
	}
	return receipt, nil
}

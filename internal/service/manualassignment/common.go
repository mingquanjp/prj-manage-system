// Package manualassignment cung cấp tra cứu và phân công thủ công, độc lập HTTP/DB.
package manualassignment

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrValidation             = errors.New("manual assignment: invalid input")
	ErrUnauthenticated        = errors.New("manual assignment: unauthenticated")
	ErrPasswordChangeRequired = errors.New("manual assignment: password change required")
	ErrForbidden              = errors.New("manual assignment: forbidden")
	ErrNotFound               = errors.New("manual assignment: not found")
	ErrResultNotFound         = errors.New("manual assignment: result not found; outcome remains unknown")
	ErrStale                  = errors.New("manual assignment: stale data")
	ErrTaskAlreadyAssigned    = errors.New("manual assignment: task already assigned")
	ErrTaskNotAssignable      = errors.New("manual assignment: task not assignable")
	ErrProjectNotEditable     = errors.New("manual assignment: project not editable")
	ErrSpecFrozen             = errors.New("manual assignment: specification frozen")
	ErrTargetIneligible       = errors.New("manual assignment: target ineligible")
	ErrOverrideRequired       = errors.New("manual assignment: override reason required")
	ErrReferenceConflict      = errors.New("manual assignment: reference conflict")
	ErrKeyReused              = errors.New("manual assignment: idempotency conflict")
	ErrKeyExpired             = errors.New("manual assignment: idempotency key expired")
	ErrUnavailable            = errors.New("manual assignment: unavailable")
	ErrPersistence            = errors.New("manual assignment: persistence failure")
	// ErrCommitUnknown không xác nhận rollback; caller phải tra kết quả, không tự gửi lại.
	ErrCommitUnknown = errors.New("manual assignment: commit outcome unknown")
)

const ReplayWindow = 24 * time.Hour

// Person chỉ chứa nhận diện và công tác cần cho tra cứu chuyên môn.
type Person struct {
	EmployeeID   int     `json:"employee_id"`
	EmployeeCode string  `json:"employee_code"`
	Fullname     string  `json:"fullname"`
	Department   *string `json:"department"`
	Position     *string `json:"position"`
	JobLevel     *string `json:"job_level"`
}

// Load giữ tổng estimate chính xác, không trừ thời gian thực hiện.
type Load struct {
	OpenTaskCount    int64  `json:"open_task_count"`
	EstimateHours    string `json:"estimate_hours"`
	OpenProjectCount int64  `json:"open_project_count"`
}

// Requirement giữ định danh kỹ năng khi nhãn danh mục thay đổi.
type Requirement struct {
	SkillID       int    `json:"skill_id"`
	SkillName     string `json:"skill_name"`
	RequiredLevel string `json:"required_level"`
	Weight        int    `json:"weight"`
	IsMandatory   bool   `json:"is_mandatory"`
}

// Spec là projection đặc tả dùng chung khi đọc và kiểm lại trước phân công.
type Spec struct {
	TaskID             int           `json:"task_id"`
	ProjectID          int           `json:"project_id"`
	TaskGroupID        int           `json:"task_group_id"`
	TaskCode           string        `json:"task_code"`
	TaskName           string        `json:"task_name"`
	Description        *string       `json:"description"`
	AcceptanceCriteria string        `json:"acceptance_criteria"`
	EstimateHours      string        `json:"estimate_hours"`
	Priority           string        `json:"priority"`
	PlannedStartDate   *string       `json:"planned_start_date"`
	PlannedEndDate     *string       `json:"planned_end_date"`
	Requirements       []Requirement `json:"requirements"`
}

// SkillMatch phân biệt thiếu official với mức BASIC; không chứa note riêng tư.
type SkillMatch struct {
	SkillID         int     `json:"skill_id"`
	SkillName       string  `json:"skill_name"`
	RequiredLevel   string  `json:"required_level"`
	IsMandatory     bool    `json:"is_mandatory"`
	OfficialLevel   *string `json:"official_level"`
	YearsExperience *string `json:"years_experience"`
	MeetsLevel      bool    `json:"meets_level"`
}

// DraftItem giữ dấu nền người dùng đã đọc, không dùng dấu này làm nguồn quyền.
type DraftItem struct {
	TaskID           int     `json:"task_id"`
	EmployeeID       int     `json:"employee_id"`
	SpecFingerprint  string  `json:"spec_fingerprint"`
	SkillFingerprint string  `json:"skill_fingerprint"`
	AdjustReason     *string `json:"adjust_reason"`
}

// ResultItem giữ định danh/thời điểm của lượt giao đã ghi, không phải trạng thái hiện hành.
type ResultItem struct {
	AssignmentID int       `json:"assignment_id"`
	TaskID       int       `json:"task_id"`
	EmployeeID   int       `json:"employee_id"`
	AssignedAt   time.Time `json:"assigned_at"`
}

// BatchResult chỉ được trả thành công khi DB xác nhận commit hoặc tìm thấy ledger hợp lệ.
type BatchResult struct {
	ProjectID   int          `json:"project_id"`
	Items       []ResultItem `json:"items"`
	CommittedAt time.Time    `json:"committed_at"`
	Replayed    bool         `json:"replayed"`
}

// ErrorItem chỉ được tạo sau khi mọi task đã qua kiểm tra phạm vi project.
type ErrorItem struct {
	Index  int
	TaskID int
	Code   string
}

// BatchError giữ index request gốc, kể cả khi hash sắp theo task_id.
type BatchError struct {
	Cause error
	Items []ErrorItem
}

func (e *BatchError) Error() string { return e.Cause.Error() }
func (e *BatchError) Unwrap() error { return e.Cause }

// ValidID giới hạn ID theo INTEGER PostgreSQL.
func ValidID(id int) bool { return id > 0 && int64(id) <= math.MaxInt32 }

// ValidText từ chối UTF-8 hỏng và NUL trước khi truyền text vào PostgreSQL.
func ValidText(s string) bool { return utf8.ValidString(s) && !strings.ContainsRune(s, 0) }

var keyPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var fingerprintPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ValidKey chấp nhận UUIDv4 chữ thường; không sửa key của caller.
func ValidKey(s string) bool { return keyPattern.MatchString(s) }

// NormalizeItems tạo một bản nháp riêng; không thay nháp của caller khi trim lý do.
func NormalizeItems(items []DraftItem) ([]DraftItem, error) {
	if len(items) < 1 || len(items) > 20 {
		return nil, ErrValidation
	}
	out := make([]DraftItem, len(items))
	seen := map[int]bool{}
	for i, item := range items {
		if !ValidID(item.TaskID) || !ValidID(item.EmployeeID) || seen[item.TaskID] || !fingerprintPattern.MatchString(item.SpecFingerprint) || !fingerprintPattern.MatchString(item.SkillFingerprint) {
			return nil, ErrValidation
		}
		seen[item.TaskID] = true
		if item.AdjustReason != nil {
			s := *item.AdjustReason
			if !ValidText(s) {
				return nil, ErrValidation
			}
			s = strings.TrimSpace(s)
			if n := utf8.RuneCountInString(s); n < 1 || n > 2000 {
				return nil, ErrValidation
			}
			item.AdjustReason = &s
		}
		out[i] = item
	}
	return out, nil
}

// SpecFingerprint bỏ nhãn, ID requirement và thứ tự dòng DB khỏi dấu nền.
func SpecFingerprint(s Spec) string {
	requirements := append([]Requirement(nil), s.Requirements...)
	sort.Slice(requirements, func(i, j int) bool { return requirements[i].SkillID < requirements[j].SkillID })
	rows := make([]any, 0, len(requirements))
	for _, r := range requirements {
		rows = append(rows, []any{r.SkillID, r.RequiredLevel, r.Weight, r.IsMandatory})
	}
	return fingerprint([]any{1, s.ProjectID, s.TaskID, s.TaskGroupID, s.TaskCode, s.TaskName, s.Description, s.AcceptanceCriteria, s.EstimateHours, s.Priority, s.PlannedStartDate, s.PlannedEndDate, rows})
}

// SkillFingerprint giữ cả absence; years/note không tham gia điều kiện so mức.
func SkillFingerprint(taskID, employeeID int, matches []SkillMatch) string {
	sorted := append([]SkillMatch(nil), matches...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].SkillID < sorted[j].SkillID })
	rows := make([]any, 0, len(sorted))
	for _, m := range sorted {
		rows = append(rows, []any{m.SkillID, m.OfficialLevel})
	}
	return fingerprint([]any{1, taskID, employeeID, rows})
}
func fingerprint(value any) string {
	b, _ := json.Marshal(value)
	hash := sha256.Sum256(b)
	return hex.EncodeToString(hash[:])
}

// RequiresOverride chỉ yêu cầu lý do cho requirement bắt buộc chưa đạt.
func RequiresOverride(matches []SkillMatch) bool {
	for _, m := range matches {
		if m.IsMandatory && !m.MeetsLevel {
			return true
		}
	}
	return false
}

// NormalizeDraft kiểm actor, dự án và nháp; điều kiện mandatory được kiểm theo dữ liệu DB.
func NormalizeDraft(actorID, projectID int, items []DraftItem) ([]DraftItem, error) {
	if !ValidID(actorID) {
		return nil, ErrUnauthenticated
	}
	if !ValidID(projectID) {
		return nil, ErrValidation
	}
	return NormalizeItems(items)
}

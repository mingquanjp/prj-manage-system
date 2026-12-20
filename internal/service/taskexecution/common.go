// Package taskexecution cung cấp thực hiện và nộp kết quả, độc lập HTTP/PostgreSQL.
package taskexecution

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrValidation             = errors.New("task execution: invalid input")
	ErrUnauthenticated        = errors.New("task execution: unauthenticated")
	ErrPasswordChangeRequired = errors.New("task execution: password change required")
	ErrForbidden              = errors.New("task execution: forbidden")
	ErrNotFound               = errors.New("task execution: not found")
	ErrStaleTask              = errors.New("task execution: stale task")
	ErrInvalidProjectState    = errors.New("task execution: invalid project state")
	ErrInvalidTaskState       = errors.New("task execution: invalid task state")
	ErrReferenceConflict      = errors.New("task execution: reference conflict")
	ErrUnavailable            = errors.New("task execution: unavailable")
	ErrPersistence            = errors.New("task execution: persistence failure")
	// ErrCommitUnknown yêu cầu đối soát; lỗi này không xác nhận transaction đã rollback.
	ErrCommitUnknown = errors.New("task execution: commit outcome unknown")
)

// ValidID giữ giới hạn int32 của contract và PostgreSQL.
func ValidID(id int) bool { return id > 0 && int64(id) <= 2147483647 }

// ValidText từ chối UTF-8 lỗi và NUL trước khi chuẩn hóa.
func ValidText(s string) bool { return utf8.ValidString(s) && !strings.ContainsRune(s, 0) }

// NormalizeRequiredText giữ nội dung bên trong; giới hạn áp sau trim Unicode.
func NormalizeRequiredText(s string) (string, error) {
	if !ValidText(s) {
		return "", ErrValidation
	}
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 1 || n > 2000 {
		return "", ErrValidation
	}
	return s, nil
}

// Person chỉ mở nhận diện phục vụ thực hiện, không chứa hồ sơ hành chính.
type Person struct {
	EmployeeID   int    `json:"employee_id"`
	EmployeeCode string `json:"employee_code"`
	Fullname     string `json:"fullname"`
}

// Requirement giữ kỹ năng, nhóm và mức yêu cầu dùng để đối chiếu đặc tả.
type Requirement struct {
	SkillID       int    `json:"skill_id"`
	SkillName     string `json:"skill_name"`
	CategoryName  string `json:"category_name"`
	RequiredLevel string `json:"required_level"`
	Weight        int    `json:"weight"`
	IsMandatory   bool   `json:"is_mandatory"`
}

// Spec là đặc tả đã khóa từ lần phân công đầu tiên.
type Spec struct {
	Description        string        `json:"description"`
	AcceptanceCriteria string        `json:"acceptance_criteria"`
	EstimateHours      string        `json:"estimate_hours"`
	Priority           string        `json:"priority"`
	PlannedStartDate   *string       `json:"planned_start_date"`
	PlannedEndDate     *string       `json:"planned_end_date"`
	Requirements       []Requirement `json:"requirements"`
}

// Task chỉ chứa thông tin task và dự án cần cho luồng thực hiện.
type Task struct {
	TaskID        int    `json:"task_id"`
	TaskCode      string `json:"task_code"`
	TaskName      string `json:"task_name"`
	ProjectID     int    `json:"project_id"`
	ProjectCode   string `json:"project_code"`
	ProjectName   string `json:"project_name"`
	ProjectStatus string `json:"project_status"`
	TaskStatus    string `json:"task_status"`
}

// ExpectedState giữ lượt giao và dòng history đã đọc, phát hiện cả ABA.
type ExpectedState struct {
	ExpectedAssignmentID    int
	ExpectedStatusHistoryID int
}

// OwnTaskQuery không nhận employee_id; quyền suy từ ActorID của server.
type OwnTaskQuery struct{ ActorID, TaskID int }

// Execution là bản đọc nhất quán để dựng chi tiết và điều kiện thao tác.
type Execution struct {
	Task                Task      `json:"task"`
	Spec                Spec      `json:"spec"`
	AssignmentID        int       `json:"assignment_id"`
	AssignedAt          time.Time `json:"assigned_at"`
	AssignedBy          Person    `json:"assigned_by"`
	LastStatusHistoryID int       `json:"last_status_history_id"`
	AllowedActions      []string  `json:"allowed_actions"`
}

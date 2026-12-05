// Package projectstructure quản lý đặc tả nhóm và task trước lần phân công đầu.
package projectstructure

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	ps "ai-staffing/internal/service/projectsetup"
)

// Query lấy ActorID từ phiên server; GroupID=0 nghĩa không lọc nhóm.
type Query struct {
	Status                                          string
	ActorID, ProjectID, ID, GroupID, Page, PageSize int
	Search                                          string
}

// Offset không làm tràn phép nhân khi caller yêu cầu trang lớn.
func (q Query) Offset() int64 { return (int64(q.Page) - 1) * int64(q.PageSize) }

// GroupValues giữ snapshot đọc riêng với giá trị đề xuất.
type GroupValues struct {
	Name        string  `json:"group_name"`
	Description *string `json:"description"`
}

// Group là nhận diện và giá trị hiện hành của nhóm thuộc một dự án.
type Group struct {
	ID, ProjectID int
	GroupValues
}

// GroupPage giữ total và items cùng snapshot, kể cả trang rỗng.
type GroupPage struct {
	Items          []Group
	Total          int64
	Page, PageSize int
}

// GroupCommand dùng Before từ GET; ProjectID có thể bằng 0 khi sửa qua ID nhóm.
type GroupCommand struct {
	ActorID, ProjectID, ID int
	Before, Changes        GroupValues
}

// RequirementValue không mang nhãn danh mục hoặc ID dòng làm dữ liệu so stale.
// Mandatory là giá trị tường minh; transport phải kiểm trường hiện diện khi đọc JSON.
type RequirementValue struct {
	SkillID   int    `json:"skill_id"`
	Level     string `json:"required_level"`
	Weight    int    `json:"weight"`
	Mandatory bool   `json:"is_mandatory"`
}

// Requirement bổ sung ID ổn định và nhãn danh mục hiện hành vào yêu cầu kỹ năng.
type Requirement struct {
	RequirementValue
	ID, CategoryID          int
	SkillName, CategoryName string
}

// Spec là toàn bộ đặc tả được sửa; ngày và trạng thái không nằm trong PATCH.
type Spec struct {
	GroupID      int                `json:"task_group_id"`
	Code         string             `json:"task_code"`
	Name         string             `json:"task_name"`
	Description  string             `json:"description"`
	Criteria     string             `json:"acceptance_criteria"`
	Estimate     string             `json:"estimate_hours"`
	Priority     string             `json:"priority"`
	Requirements []RequirementValue `json:"requirements"`
}

// TaskCommand chỉ nhận ngày khi tạo; khi sửa, ID đủ để adapter tìm đúng dự án.
type TaskCommand struct {
	ActorID, ProjectID, ID int
	Before, Changes        Spec
	StartDate, EndDate     *string
}

// TaskSummary không chứa nội dung đặc tả hoặc dữ liệu người thực hiện.
type TaskSummary struct {
	ID, ProjectID, GroupID                            int
	GroupName, Code, Name, Estimate, Priority, Status string
	StartDate, EndDate                                *string
	SpecFrozen                                        bool
}

// TaskDetail trả snapshot đặc tả và mốc khóa cho PM/PTCM đúng dự án.
type TaskDetail struct {
	TaskSummary
	Description, Criteria              string
	OriginalStartDate, OriginalEndDate *string
	FirstAssignedAt                    *time.Time
	Requirements                       []Requirement
}

// TaskPage giữ total và items sau lọc quyền trong cùng snapshot.
type TaskPage struct {
	Items          []TaskSummary
	Total          int64
	Page, PageSize int
}

// Repository kiểm quyền hiện hành, snapshot và ghi lịch sử/audit cùng transaction.
// Kết quả commit chưa rõ yêu cầu caller GET đối soát, không tự gửi lại mutation.
type Repository interface {
	Groups(context.Context, Query) (GroupPage, error)
	CreateGroup(context.Context, GroupCommand) (Group, error)
	UpdateGroup(context.Context, GroupCommand) (Group, error)
	Tasks(context.Context, Query) (TaskPage, error)
	Task(context.Context, Query) (TaskDetail, error)
	CreateTask(context.Context, TaskCommand) (TaskDetail, error)
	UpdateTask(context.Context, TaskCommand) (TaskDetail, error)
}

// Service kiểm input và điều phối qua port, không phụ thuộc HTTP hoặc driver DB.
type Service struct{ repo Repository }

// NewService nhận port bảo đảm quyền hiện hành và transaction nguyên tử.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// ValidateQuery giữ ID tài nguyên và phân trang trong miền integer của contract.
func ValidateQuery(q Query, detail bool) (Query, error) {
	var err error
	q.Page, q.PageSize, q.Search, err = ps.NormalizePage(q.ActorID, q.Page, q.PageSize, q.Search)
	if err != nil {
		return q, err
	}
	if (!ps.ValidID(q.ProjectID) && !(detail && q.ProjectID == 0)) || q.GroupID < 0 || (q.GroupID != 0 && !ps.ValidID(q.GroupID)) || (detail && !ps.ValidID(q.ID)) {
		return q, ps.ErrValidation
	}
	if q.Status != "" && !validStatus(q.Status) {
		return q, ps.ErrValidation
	}
	return q, nil
}
func normalizeText(v string, max int) (string, error) {
	if !ps.ValidText(v) {
		return "", ps.ErrValidation
	}
	v = strings.TrimSpace(v)
	if utf8.RuneCountInString(v) < 1 || utf8.RuneCountInString(v) > max {
		return "", ps.ErrValidation
	}
	return v, nil
}
func normalizeDescription(v *string) (*string, error) {
	if v == nil {
		return nil, nil
	}
	if !ps.ValidText(*v) {
		return nil, ps.ErrValidation
	}
	s := strings.TrimSpace(*v)
	if utf8.RuneCountInString(s) > 5000 {
		return nil, ps.ErrValidation
	}
	if s == "" {
		return nil, nil
	}
	return &s, nil
}

// ValidateGroup chuẩn hóa Changes một lần; Before giữ nguyên text/null đã đọc.
func ValidateGroup(c GroupCommand, update bool) (GroupCommand, error) {
	if !ps.ValidID(c.ActorID) {
		return c, ps.ErrUnauthenticated
	}
	if (!ps.ValidID(c.ProjectID) && !(update && c.ProjectID == 0)) || (update && !ps.ValidID(c.ID)) {
		return c, ps.ErrValidation
	}
	if update && (!ps.ValidText(c.Before.Name) || (c.Before.Description != nil && !ps.ValidText(*c.Before.Description))) {
		return c, ps.ErrValidation
	}
	var err error
	c.Changes.Name, err = normalizeText(c.Changes.Name, 150)
	if err != nil {
		return c, err
	}
	c.Changes.Description, err = normalizeDescription(c.Changes.Description)
	return c, err
}

var estimatePattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,7})(\.[0-9]{1,2})?$`)

// CanonicalEstimate dùng chuỗi decimal để không làm tròn input hoặc mất độ chính xác.
func CanonicalEstimate(v string) (string, error) {
	if !estimatePattern.MatchString(v) {
		return "", ps.ErrValidation
	}
	parts := strings.Split(v, ".")
	fraction := "00"
	if len(parts) == 2 {
		fraction = parts[1]
		if len(fraction) == 1 {
			fraction += "0"
		}
	}
	if parts[0] == "0" && fraction == "00" {
		return "", ps.ErrValidation
	}
	return parts[0] + "." + fraction, nil
}
func validStatus(v string) bool {
	switch v {
	case "PENDING_ASSIGNMENT", "ASSIGNED", "IN_PROGRESS", "PAUSED", "PENDING_REVIEW", "DONE", "CLOSED", "CANCELLED":
		return true
	}
	return false
}
func validPriority(v string) bool { return v == "LOW" || v == "MEDIUM" || v == "HIGH" || v == "URGENT" }
func validLevel(v string) bool {
	return v == "BASIC" || v == "INTERMEDIATE" || v == "ADVANCED" || v == "EXPERT"
}
func validateSpec(s Spec, normalize bool) (Spec, error) {
	if !ps.ValidID(s.GroupID) || !validPriority(s.Priority) || len(s.Requirements) < 1 || len(s.Requirements) > 50 {
		return s, ps.ErrValidation
	}
	for _, v := range []string{s.Code, s.Name, s.Description, s.Criteria} {
		if !ps.ValidText(v) {
			return s, ps.ErrValidation
		}
	}
	var err error
	if normalize {
		s.Code, err = normalizeText(s.Code, 30)
		if err != nil {
			return s, err
		}
		s.Name, err = normalizeText(s.Name, 150)
		if err != nil {
			return s, err
		}
		s.Description, err = normalizeText(s.Description, 2000)
		if err != nil {
			return s, err
		}
		s.Criteria, err = normalizeText(s.Criteria, 2000)
		if err != nil {
			return s, err
		}
	}
	estimate, err := CanonicalEstimate(s.Estimate)
	if err != nil {
		return s, err
	}
	if !normalize && estimate != s.Estimate {
		return s, ps.ErrValidation
	}
	s.Estimate = estimate
	seen := make(map[int]bool, len(s.Requirements))
	s.Requirements = append([]RequirementValue(nil), s.Requirements...)
	for _, r := range s.Requirements {
		if !ps.ValidID(r.SkillID) || !validLevel(r.Level) || r.Weight < 1 || r.Weight > 5 || seen[r.SkillID] {
			return s, ps.ErrValidation
		}
		seen[r.SkillID] = true
	}
	sort.Slice(s.Requirements, func(i, j int) bool { return s.Requirements[i].SkillID < s.Requirements[j].SkillID })
	return s, nil
}
func validDate(s string) bool {
	d, e := time.Parse("2006-01-02", s)
	return e == nil && d.Year() > 0 && d.Format("2006-01-02") == s
}

// ValidateTask không sửa Before và không nhận ngày qua thao tác sửa đặc tả.
func ValidateTask(c TaskCommand, update bool) (TaskCommand, error) {
	if !ps.ValidID(c.ActorID) {
		return c, ps.ErrUnauthenticated
	}
	if (!ps.ValidID(c.ProjectID) && !(update && c.ProjectID == 0)) || (update && !ps.ValidID(c.ID)) {
		return c, ps.ErrValidation
	}
	var err error
	if update {
		if c.StartDate != nil || c.EndDate != nil {
			return c, ps.ErrValidation
		}
		c.Before, err = validateSpec(c.Before, false)
		if err != nil {
			return c, err
		}
	} else {
		if (c.StartDate == nil) != (c.EndDate == nil) {
			return c, ps.ErrValidation
		}
		if c.StartDate != nil && (!validDate(*c.StartDate) || !validDate(*c.EndDate) || *c.StartDate > *c.EndDate) {
			return c, ps.ErrValidation
		}
	}
	c.Changes, err = validateSpec(c.Changes, true)
	return c, err
}

// Groups đọc nhóm của dự án được phép, không suy quyền từ role Giám đốc.
func (s *Service) Groups(ctx context.Context, q Query) (GroupPage, error) {
	q, e := ValidateQuery(q, false)
	if e != nil {
		return GroupPage{}, e
	}
	return s.repo.Groups(ctx, q)
}

// CreateGroup chỉ trả kết quả sau commit nhóm và audit được xác nhận.
func (s *Service) CreateGroup(ctx context.Context, c GroupCommand) (Group, error) {
	c, e := ValidateGroup(c, false)
	if e != nil {
		return Group{}, e
	}
	return s.repo.CreateGroup(ctx, c)
}

// UpdateGroup giữ ID và từ chối snapshot cũ; no-op không ghi audit.
func (s *Service) UpdateGroup(ctx context.Context, c GroupCommand) (Group, error) {
	c, e := ValidateGroup(c, true)
	if e != nil {
		return Group{}, e
	}
	return s.repo.UpdateGroup(ctx, c)
}

// Tasks lọc task theo nhóm, trạng thái và từ khóa literal trong dự án.
func (s *Service) Tasks(ctx context.Context, q Query) (TaskPage, error) {
	q, e := ValidateQuery(q, false)
	if e != nil {
		return TaskPage{}, e
	}
	return s.repo.Tasks(ctx, q)
}

// Task đọc item theo quyền PM/PTCM; ProjectID bằng 0 để tìm dự án từ ID.
func (s *Service) Task(ctx context.Context, q Query) (TaskDetail, error) {
	q, e := ValidateQuery(q, true)
	if e != nil {
		return TaskDetail{}, e
	}
	return s.repo.Task(ctx, q)
}

// CreateTask lưu task chờ phân công, requirements và lịch sử cùng transaction.
func (s *Service) CreateTask(ctx context.Context, c TaskCommand) (TaskDetail, error) {
	c, e := ValidateTask(c, false)
	if e != nil {
		return TaskDetail{}, e
	}
	return s.repo.CreateTask(ctx, c)
}

// UpdateTask chỉ sửa trước phân công, giữ ID requirements còn cùng kỹ năng.
func (s *Service) UpdateTask(ctx context.Context, c TaskCommand) (TaskDetail, error) {
	c, e := ValidateTask(c, true)
	if e != nil {
		return TaskDetail{}, e
	}
	return s.repo.UpdateTask(ctx, c)
}

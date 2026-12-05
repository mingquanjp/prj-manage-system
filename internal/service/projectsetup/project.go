package projectsetup

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

// EmployeeLabel chỉ nhận diện người phụ trách, không mở hồ sơ hành chính.
type EmployeeLabel struct {
	EmployeeID             int
	EmployeeCode, Fullname string
}

// Candidate thêm tên công tác nullable để picker giữ được hồ sơ legacy.
type Candidate struct {
	EmployeeLabel
	PositionName, DepartmentName, JobLevelName *string
}

// Progress không suy hoàn thành khi dự án không có task hiệu lực.
type Progress struct {
	DoneOrClosed, TotalEffective int64
	Percent                      *int
}

// Permissions là gợi ý thao tác; mutation luôn kiểm lại quyền trong transaction.
type Permissions struct{ AppointTechnicalLead, ReadStructure, EditStructure bool }

// Summary là projection danh sách, không mang mô tả hoặc nhật ký công việc.
type Summary struct {
	ID                                               int
	Code, Name, StartDate, EndDate, Priority, Status string
	PM                                               EmployeeLabel
	TechnicalLead                                    *EmployeeLabel
	Progress                                         Progress
	Permissions                                      Permissions
}

// Info bổ sung dữ liệu dự án; không chứa nhóm/task/requirements.
type Info struct {
	Summary
	Description, Note                  *string
	OriginalStartDate, OriginalEndDate string
}

// Page giữ items và quyền collection trong cùng snapshot với tổng số.
type Page struct {
	Items            []Summary
	Total            int64
	Page, PageSize   int
	CanCreateProject bool
}

// CandidatePage chỉ chứa người đủ điều kiện tại snapshot đọc.
type CandidatePage struct {
	Items          []Candidate
	Total          int64
	Page, PageSize int
}

// ListQuery lấy ActorID từ phiên server, không từ payload client.
type ListQuery struct {
	ActorID, Page, PageSize int
	Query, Status           string
}

// Offset dùng int64 để phép nhân phân trang không tràn integer PostgreSQL.
func (q ListQuery) Offset() int64 { return (int64(q.Page) - 1) * int64(q.PageSize) }

// DetailQuery định danh dự án được kiểm quyền tại repository.
type DetailQuery struct{ ActorID, ProjectID int }

// CandidateQuery với ProjectID=0 chọn PM; ID dự án dương chọn PTCM cho PM hiện hành.
type CandidateQuery struct {
	ListQuery
	ProjectID int
}

// CreateCommand không nhận status, người tạo hoặc ngày gốc từ client.
type CreateCommand struct {
	ActorID, PMEmployeeID                    int
	Code, Name, StartDate, EndDate, Priority string
	Description, Note                        *string
}

// AppointCommand giữ cả before=NULL; không hỗ trợ xóa PTCM qua nil Changes.
type AppointCommand struct {
	ActorID, ProjectID, EmployeeID int
	ExpectedEmployeeID             *int
}

// Repository kiểm quyền hiện hành, khóa người tham gia và ghi history/audit nguyên tử.
type Repository interface {
	List(context.Context, ListQuery) (Page, error)
	Detail(context.Context, DetailQuery) (Info, error)
	Candidates(context.Context, CandidateQuery) (CandidatePage, error)
	Create(context.Context, CreateCommand) (Info, error)
	Appoint(context.Context, AppointCommand) (Info, error)
}

// Service chuẩn hóa input mới, giữ before đã đọc và không tự retry mutation.
type Service struct{ repo Repository }

// NewService nhận repository chịu trách nhiệm quyền và tính nguyên tử của mutation.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// ValidateList áp mặc định phân trang và trim query theo Unicode.
func ValidateList(q ListQuery) (ListQuery, error) {
	var err error
	q.Page, q.PageSize, q.Query, err = NormalizePage(q.ActorID, q.Page, q.PageSize, q.Query)
	if err != nil {
		return q, err
	}
	switch q.Status {
	case "", "PLANNING", "IN_PROGRESS", "COMPLETED", "CLOSED", "CANCELLED":
	default:
		return q, ErrValidation
	}
	return q, nil
}

// ValidateDetail không làm mất phân biệt ID ngoài quyền ở tầng repository.
func ValidateDetail(q DetailQuery) error {
	if !ValidID(q.ActorID) {
		return ErrUnauthenticated
	}
	if !ValidID(q.ProjectID) {
		return ErrValidation
	}
	return nil
}

// ValidateCandidates giữ riêng chế độ PM và PTCM theo ProjectID.
func ValidateCandidates(q CandidateQuery) (CandidateQuery, error) {
	var err error
	q.ListQuery, err = ValidateList(q.ListQuery)
	if err != nil {
		return q, err
	}
	if q.Status != "" || (q.ProjectID != 0 && !ValidID(q.ProjectID)) {
		return q, ErrValidation
	}
	return q, nil
}
func projectDate(s string) bool {
	d, err := time.Parse("2006-01-02", s)
	return err == nil && len(s) == 10 && d.Year() >= 1 && d.Year() <= 9999
}
func optionalProjectText(s *string) (*string, error) {
	if s == nil {
		return nil, nil
	}
	if !ValidText(*s) {
		return nil, ErrValidation
	}
	normalized := strings.TrimSpace(*s)
	if utf8.RuneCountInString(normalized) > 5000 {
		return nil, ErrValidation
	}
	if normalized == "" {
		return nil, nil
	}
	return &normalized, nil
}

// ValidateCreate chuẩn hóa một lần trước khi lưu; unique code vẫn phân biệt hoa/thường.
func ValidateCreate(c CreateCommand) (CreateCommand, error) {
	if !ValidID(c.ActorID) {
		return c, ErrUnauthenticated
	}
	if !ValidID(c.PMEmployeeID) || !ValidText(c.Code) || !ValidText(c.Name) {
		return c, ErrValidation
	}
	c.Code = strings.TrimSpace(c.Code)
	c.Name = strings.TrimSpace(c.Name)
	if n := utf8.RuneCountInString(c.Code); n < 1 || n > 30 {
		return c, ErrValidation
	}
	if n := utf8.RuneCountInString(c.Name); n < 1 || n > 150 {
		return c, ErrValidation
	}
	if !projectDate(c.StartDate) || !projectDate(c.EndDate) || c.StartDate > c.EndDate {
		return c, ErrValidation
	}
	switch c.Priority {
	case "LOW", "MEDIUM", "HIGH", "URGENT":
	default:
		return c, ErrValidation
	}
	var err error
	c.Description, err = optionalProjectText(c.Description)
	if err != nil {
		return c, err
	}
	c.Note, err = optionalProjectText(c.Note)
	return c, err
}

// ValidateAppoint không chuẩn hóa giá trị before, gồm cả trạng thái chưa có PTCM.
func ValidateAppoint(c AppointCommand) error {
	if !ValidID(c.ActorID) {
		return ErrUnauthenticated
	}
	if !ValidID(c.ProjectID) || !ValidID(c.EmployeeID) || (c.ExpectedEmployeeID != nil && !ValidID(*c.ExpectedEmployeeID)) {
		return ErrValidation
	}
	return nil
}

// List trả cả capability tạo project của phiên hiện hành.
func (s *Service) List(ctx context.Context, q ListQuery) (Page, error) {
	q, e := ValidateList(q)
	if e != nil {
		return Page{}, e
	}
	return s.repo.List(ctx, q)
}

// Detail chỉ mở thông tin dự án, không mở quyền cấu trúc cho Giám đốc.
func (s *Service) Detail(ctx context.Context, q DetailQuery) (Info, error) {
	if e := ValidateDetail(q); e != nil {
		return Info{}, e
	}
	return s.repo.Detail(ctx, q)
}

// Candidates lọc điều kiện server trước count và phân trang.
func (s *Service) Candidates(ctx context.Context, q CandidateQuery) (CandidatePage, error) {
	q, e := ValidateCandidates(q)
	if e != nil {
		return CandidatePage{}, e
	}
	return s.repo.Candidates(ctx, q)
}

// Create chỉ trả Info sau khi project và initial history đã commit.
func (s *Service) Create(ctx context.Context, c CreateCommand) (Info, error) {
	c, e := ValidateCreate(c)
	if e != nil {
		return Info{}, e
	}
	return s.repo.Create(ctx, c)
}

// Appoint giữ nguyên PM và kiểm before dù candidate không thay đổi.
func (s *Service) Appoint(ctx context.Context, c AppointCommand) (Info, error) {
	if e := ValidateAppoint(c); e != nil {
		return Info{}, e
	}
	return s.repo.Appoint(ctx, c)
}

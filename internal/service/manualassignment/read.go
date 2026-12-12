package manualassignment

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// DirectoryQuery chỉ lọc dữ liệu nghề nghiệp; không chứa quyền từ client.
type DirectoryQuery struct {
	ActorID, Page, PageSize           int
	Search                            string
	DepartmentID, PositionID, SkillID int
	MinLevel                          string
	MinYears                          *string
}

// DetailQuery phân trang kỹ năng chính thức của một người.
type DetailQuery struct{ ActorID, EmployeeID, Page, PageSize int }

// TaskQuery xác định task trong đúng dự án mà actor phụ trách chuyên môn.
type TaskQuery struct{ ActorID, ProjectID, TaskID int }

// CandidateQuery hỗ trợ tra người ngoài trang hiện tại bằng EmployeeID chính xác.
type CandidateQuery struct {
	DirectoryQuery
	ProjectID, TaskID, EmployeeID int
}

// PreviewInput không chứa key vì preview không giữ chỗ hoặc ghi kết quả.
type PreviewInput struct {
	ActorID, ProjectID int
	Items              []DraftItem
}

// DirectoryRow không bao gồm kỹ năng toàn bộ hoặc dữ liệu liên hệ.
type DirectoryRow struct {
	Person Person
	Load   Load
}

// DirectoryPage có count và items từ cùng snapshot.
type DirectoryPage struct {
	Items          []DirectoryRow
	Total          int64
	Page, PageSize int
}

// OfficialSkill giữ năm lịch sử nguyên giá trị canonical, không áp trần input mới.
type OfficialSkill struct {
	SkillID          int
	SkillName, Level string
	YearsExperience  *string
}

// SkillPage phân trang kỹ năng độc lập với trang directory.
type SkillPage struct {
	Items          []OfficialSkill
	Total          int64
	Page, PageSize int
}

// DirectoryDetail chỉ mở thông tin nghề nghiệp và tải tổng hợp.
type DirectoryDetail struct {
	Person                                 Person
	Skills                                 SkillPage
	Load                                   Load
	ExecutionHistoryAvailable, CVAvailable bool
}

// Assignment là lượt giao hiện hành được phép xem trong ngữ cảnh task.
type Assignment struct {
	AssignmentID, TaskID int
	Employee, AssignedBy Person
	AssignedAt           time.Time
	AssignmentType       string
}

// Context cho phép đọc lại sau confirm để đối soát, không chỉ khi còn giao được.
type Context struct {
	Spec              Spec
	SpecFingerprint   string
	CanAssign         bool
	BlockedReason     *string
	CurrentAssignment *Assignment
}

// Candidate chỉ gồm các kỹ năng trong đặc tả task và tải hiện hành.
type Candidate struct {
	Person           Person
	Skills           []SkillMatch
	SkillFingerprint string
	RequiresOverride bool
	Load             Load
}

// CandidatePage không tự loại người thiếu mandatory; caller cần giải trình khi chọn họ.
type CandidatePage struct {
	Items          []Candidate
	Total          int64
	Page, PageSize int
}

// PreviewPerson cộng tải hiện hành đúng một lần cho mỗi người trong nháp.
type PreviewPerson struct {
	EmployeeID         int
	CurrentLoad        Load
	AddedTaskCount     int
	AddedEstimateHours string
	ProjectedLoad      Load
}

// PreviewItem ghi rõ mandatory thiếu lý do để UI cho bổ sung trước confirm.
type PreviewItem struct {
	TaskID, EmployeeID                       int
	RequiresOverride, OverrideReasonProvided bool
	Skills                                   []SkillMatch
}

// Preview không phải reservation; confirm luôn kiểm lại dữ liệu hiện hành.
type Preview struct {
	ProjectID  int
	People     []PreviewPerson
	Items      []PreviewItem
	ObservedAt time.Time
}

// ReadRepository kiểm quyền và dữ liệu trong cùng snapshot của mỗi thao tác.
type ReadRepository interface {
	Directory(context.Context, DirectoryQuery) (DirectoryPage, error)
	Personnel(context.Context, DetailQuery) (DirectoryDetail, error)
	Context(context.Context, TaskQuery) (Context, error)
	Candidates(context.Context, CandidateQuery) (CandidatePage, error)
	Preview(context.Context, PreviewInput) (Preview, error)
}

// ReadService giữ validation đầu vào độc lập HTTP và PostgreSQL.
type ReadService struct{ repository ReadRepository }

// NewReadService yêu cầu adapter có quyền đọc theo đúng mục đích.
func NewReadService(repository ReadRepository) (*ReadService, error) {
	if repository == nil {
		return nil, ErrValidation
	}
	return &ReadService{repository: repository}, nil
}

var minimumYears = regexp.MustCompile(`^(?:(?:[0-9]|[1-5][0-9])(?:\.[0-9])?|60(?:\.0)?)$`)

// NormalizeDirectory giữ min_years dạng decimal; null khác 0.
func NormalizeDirectory(q DirectoryQuery) (DirectoryQuery, error) {
	if !ValidID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = 20
	}
	if !ValidID(q.Page) || q.PageSize < 1 || q.PageSize > 100 || !utf8.ValidString(q.Search) || strings.ContainsRune(q.Search, 0) {
		return q, ErrValidation
	}
	q.Search = strings.TrimSpace(q.Search)
	if utf8.RuneCountInString(q.Search) > 100 {
		return q, ErrValidation
	}
	for _, id := range []int{q.DepartmentID, q.PositionID, q.SkillID} {
		if id != 0 && !ValidID(id) {
			return q, ErrValidation
		}
	}
	if q.MinLevel != "" && q.MinLevel != "BASIC" && q.MinLevel != "INTERMEDIATE" && q.MinLevel != "ADVANCED" && q.MinLevel != "EXPERT" {
		return q, ErrValidation
	}
	if q.MinYears != nil && !minimumYears.MatchString(*q.MinYears) {
		return q, ErrValidation
	}
	if q.SkillID == 0 && (q.MinLevel != "" || q.MinYears != nil) {
		return q, ErrValidation
	}
	return q, nil
}

// Offset tính bằng int64 để page lớn không tràn trước khi gửi PostgreSQL.
func (q DirectoryQuery) Offset() int64 { return int64(q.Page-1) * int64(q.PageSize) }

// ValidateTaskQuery chỉ kiểm định dạng; adapter kiểm quyền hiện hành.
func ValidateTaskQuery(q TaskQuery) error {
	if !ValidID(q.ActorID) {
		return ErrUnauthenticated
	}
	if !ValidID(q.ProjectID) || !ValidID(q.TaskID) {
		return ErrValidation
	}
	return nil
}

// Directory kiểm bộ lọc trước khi đọc directory theo trách nhiệm hiện hành.
func (s *ReadService) Directory(ctx context.Context, q DirectoryQuery) (DirectoryPage, error) {
	q, err := NormalizeDirectory(q)
	if err != nil {
		return DirectoryPage{}, err
	}
	return s.repository.Directory(ctx, q)
}

// Personnel phân trang kỹ năng của người được phép tra cứu.
func (s *ReadService) Personnel(ctx context.Context, q DetailQuery) (DirectoryDetail, error) {
	page, err := NormalizeDirectory(DirectoryQuery{ActorID: q.ActorID, Page: q.Page, PageSize: q.PageSize})
	if err != nil {
		return DirectoryDetail{}, err
	}
	if !ValidID(q.EmployeeID) {
		return DirectoryDetail{}, ErrValidation
	}
	q.Page = page.Page
	q.PageSize = page.PageSize
	return s.repository.Personnel(ctx, q)
}

// Context đọc đặc tả và lượt giao hiện hành trong cùng snapshot quyền.
func (s *ReadService) Context(ctx context.Context, q TaskQuery) (Context, error) {
	if err := ValidateTaskQuery(q); err != nil {
		return Context{}, err
	}
	return s.repository.Context(ctx, q)
}

// Candidates không suy quyền hoặc tự lọc bỏ người thiếu mandatory.
func (s *ReadService) Candidates(ctx context.Context, q CandidateQuery) (CandidatePage, error) {
	page, err := NormalizeDirectory(q.DirectoryQuery)
	if err != nil {
		return CandidatePage{}, err
	}
	q.DirectoryQuery = page
	if err = ValidateTaskQuery(TaskQuery{ActorID: q.ActorID, ProjectID: q.ProjectID, TaskID: q.TaskID}); err != nil {
		return CandidatePage{}, err
	}
	if q.EmployeeID != 0 && !ValidID(q.EmployeeID) {
		return CandidatePage{}, ErrValidation
	}
	return s.repository.Candidates(ctx, q)
}

// Preview chuẩn hóa nháp để đối soát; không giữ chỗ hoặc ghi phân công.
func (s *ReadService) Preview(ctx context.Context, in PreviewInput) (Preview, error) {
	items, err := NormalizeDraft(in.ActorID, in.ProjectID, in.Items)
	if err != nil {
		return Preview{}, err
	}
	in.Items = items
	return s.repository.Preview(ctx, in)
}

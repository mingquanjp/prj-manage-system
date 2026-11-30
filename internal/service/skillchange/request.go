// Package skillchange định nghĩa đọc năng lực và đề nghị thủ công, độc lập HTTP/DB.
package skillchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrValidation             = errors.New("skillchange: invalid input")
	ErrNoChanges              = errors.New("skillchange: no changes")
	ErrUnauthenticated        = errors.New("skillchange: unauthenticated")
	ErrPasswordChangeRequired = errors.New("skillchange: password change required")
	ErrForbidden              = errors.New("skillchange: forbidden")
	ErrNotFound               = errors.New("skillchange: not found")
	ErrStale                  = errors.New("skillchange: stale data")
	ErrStaleRequest           = errors.New("skillchange: stale request")
	ErrAlreadyResolved        = errors.New("skillchange: request already resolved")
	ErrTargetInactive         = errors.New("skillchange: target employee inactive")
	ErrPendingExists          = errors.New("skillchange: pending request exists")
	ErrKeyReused              = errors.New("skillchange: idempotency conflict")
	ErrKeyExpired             = errors.New("skillchange: idempotency key expired")
	ErrPersistence            = errors.New("skillchange: storage failure")
	ErrUnavailable            = errors.New("skillchange: storage unavailable")
	// ErrCommitUnknown không xác nhận thành công hay rollback; caller phải đối soát, không tự gửi lại.
	ErrCommitUnknown = errors.New("skillchange: commit outcome unknown")
)

const SubmitOperation = "SKILL_CHANGE_SUBMIT"
const ReplayWindow = 24 * time.Hour

// Values giữ năm dạng decimal và phân biệt NULL với số 0; note legacy giữ nguyên.
type Values struct {
	Level string  `json:"proficiency_level"`
	Years *string `json:"years_experience"`
	Note  *string `json:"note"`
}

type SubmitInput struct {
	ActorID, EmployeeID, SkillID int
	Key                          string
	Before                       *Values
	Proposed                     Values
	Explanation                  string
	ExternalEvidence             *string
}
type SubmitCommand struct {
	Input SubmitInput
	Hash  [32]byte
}

func (SubmitInput) String() string                 { return "[skill submission redacted]" }
func (in SubmitInput) GoString() string            { return in.String() }
func (SubmitInput) LogValue() slog.Value           { return slog.StringValue("[skill submission redacted]") }
func (SubmitInput) MarshalJSON() ([]byte, error)   { return nil, ErrPersistence }
func (SubmitCommand) String() string               { return "[skill submission redacted]" }
func (c SubmitCommand) GoString() string           { return c.String() }
func (SubmitCommand) LogValue() slog.Value         { return slog.StringValue("[skill submission redacted]") }
func (SubmitCommand) MarshalJSON() ([]byte, error) { return nil, ErrPersistence }

type Category struct {
	ID   int
	Name string
}
type Skill struct {
	ID       int
	Name     string
	Category Category
}
type Employee struct {
	ID             int
	Code, Fullname string
	Position       Category
}
type Official struct {
	ID, EmployeeID int
	Skill          Skill
	Values         Values
	ApprovedBy     int
	ApprovedAt     time.Time
}
type Summary struct {
	RequestID                 int
	Employee                  Employee
	Skill                     Skill
	Operation, Source, Status string
	Version                   int
	RequestedAt               time.Time
}
type Detail struct {
	Summary
	Before                          *Values
	Proposed                        Values
	Current                         *Values
	Explanation                     string
	ExternalEvidence, ExpertOpinion *string
	RequestedBy                     int
	ResolvedBy                      *int
	ResolvedAt                      *time.Time
	DecisionReason                  *string
}
type OfficialQuery struct {
	ActorID, EmployeeID, SkillID int
	Page                         int64
	PageSize                     int
}
type OfficialPage struct {
	Items       []Official
	EmployeeID  int
	Total, Page int64
	PageSize    int
}
type ListQuery struct {
	ActorID             int
	Scope, Status       string
	EmployeeID, SkillID int
	Page                int64
	PageSize            int
}
type Page struct {
	Items       []Summary
	Total, Page int64
	PageSize    int
}
type DetailQuery struct {
	ActorID, RequestID int
	Scope              string
}

func (q OfficialQuery) Offset() int64 { return (q.Page - 1) * int64(q.PageSize) }
func (q ListQuery) Offset() int64     { return (q.Page - 1) * int64(q.PageSize) }

// Repository kiểm quyền/linkage trong snapshot đọc; mutation kiểm lại dưới khóa.
// Submit và quyết định ghi cùng thông báo trong một transaction, chỉ trả thành công sau commit xác nhận.
type Repository interface {
	Submit(context.Context, SubmitCommand) (Detail, error)
	Approve(context.Context, DecisionInput) (Detail, error)
	Reject(context.Context, DecisionInput) (Detail, error)
	Official(context.Context, OfficialQuery) (OfficialPage, error)
	List(context.Context, ListQuery) (Page, error)
	Read(context.Context, DetailQuery) (Detail, error)
}
type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo} }
func (s *Service) Submit(ctx context.Context, in SubmitInput) (Detail, error) {
	cmd, err := PrepareSubmit(in)
	if err != nil {
		return Detail{}, err
	}
	d, err := s.repo.Submit(ctx, cmd)
	if err != nil {
		return Detail{}, err
	}
	if ValidateDetail(d) != nil || d.Employee.ID != in.EmployeeID || d.Skill.ID != in.SkillID || d.RequestedBy != in.ActorID {
		return Detail{}, ErrPersistence
	}
	return d, nil
}
func (s *Service) Official(ctx context.Context, q OfficialQuery) (OfficialPage, error) {
	q, err := ValidateOfficialQuery(q)
	if err != nil {
		return OfficialPage{}, err
	}
	p, err := s.repo.Official(ctx, q)
	if err != nil {
		return OfficialPage{}, err
	}
	if p.EmployeeID != q.EmployeeID || !validPage(p.Items == nil, len(p.Items), p.Total, p.Page, p.PageSize, q.Page, q.PageSize) {
		return OfficialPage{}, ErrPersistence
	}
	for _, v := range p.Items {
		if ValidateOfficial(v) != nil || v.EmployeeID != q.EmployeeID || (q.SkillID != 0 && v.Skill.ID != q.SkillID) {
			return OfficialPage{}, ErrPersistence
		}
	}
	if q.SkillID != 0 && p.Total > 1 {
		return OfficialPage{}, ErrPersistence
	}
	return p, nil
}
func (s *Service) List(ctx context.Context, q ListQuery) (Page, error) {
	q, err := ValidateList(q)
	if err != nil {
		return Page{}, err
	}
	p, err := s.repo.List(ctx, q)
	if err != nil {
		return Page{}, err
	}
	if !validPage(p.Items == nil, len(p.Items), p.Total, p.Page, p.PageSize, q.Page, q.PageSize) {
		return Page{}, ErrPersistence
	}
	for _, v := range p.Items {
		if ValidateSummary(v) != nil || (q.EmployeeID != 0 && q.EmployeeID != v.Employee.ID) || (q.SkillID != 0 && q.SkillID != v.Skill.ID) || (q.Status != "" && q.Status != v.Status) {
			return Page{}, ErrPersistence
		}
	}
	return p, nil
}
func (s *Service) Read(ctx context.Context, q DetailQuery) (Detail, error) {
	q, err := ValidateDetailQuery(q)
	if err != nil {
		return Detail{}, err
	}
	d, err := s.repo.Read(ctx, q)
	if err != nil {
		return Detail{}, err
	}
	if d.RequestID != q.RequestID || ValidateDetail(d) != nil {
		return Detail{}, ErrPersistence
	}
	return d, nil
}
func validPage(nilItems bool, n int, total, page int64, size int, wantPage int64, wantSize int) bool {
	return !nilItems && total >= 0 && page == wantPage && size == wantSize && n <= size && int64(n) <= total
}
func validID(id int) bool     { return id > 0 && int64(id) <= math.MaxInt32 }
func validText(s string) bool { return utf8.ValidString(s) && !strings.ContainsRune(s, 0) }
func cloneText(s *string) *string {
	if s == nil {
		return nil
	}
	v := *s
	return &v
}

var yearsPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,2})(\.[0-9])?$`)
var submissionYearsPattern = regexp.MustCompile(`^([0-9]|[1-5][0-9])\.[0-9]$|^60\.0$`)
var keyPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func normalizeValues(v Values) (Values, error) {
	switch v.Level {
	case "BASIC", "INTERMEDIATE", "ADVANCED", "EXPERT":
	default:
		return Values{}, ErrValidation
	}
	if v.Years != nil {
		if !yearsPattern.MatchString(*v.Years) {
			return Values{}, ErrValidation
		}
		y := *v.Years
		if !strings.Contains(y, ".") {
			y += ".0"
		}
		v.Years = &y
	}
	if v.Note != nil && !validText(*v.Note) {
		return Values{}, ErrValidation
	}
	v.Note = cloneText(v.Note)
	return v, nil
}
func normalizeText(s string, required bool) (string, error) {
	if !validText(s) {
		return "", ErrValidation
	}
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 2000 || (required && s == "") {
		return "", ErrValidation
	}
	return s, nil
}
func normalizeOptional(s *string) (*string, error) {
	if s == nil {
		return nil, nil
	}
	v, err := normalizeText(*s, false)
	if err != nil {
		return nil, err
	}
	if v == "" {
		return nil, nil
	}
	return &v, nil
}

// PrepareSubmit chuẩn hóa một payload có kiểu trước hash, kể cả payload lịch sử
// để tra replay. Repository gọi ValidateNewSubmission sau khi không tìm thấy key cũ.
// Ngoại lệ note chỉ áp khi raw proposed.note bằng before.note; before vẫn phải so dưới khóa.
func PrepareSubmit(in SubmitInput) (SubmitCommand, error) {
	if !validID(in.ActorID) {
		return SubmitCommand{}, ErrUnauthenticated
	}
	if !validID(in.EmployeeID) || !validID(in.SkillID) || !keyPattern.MatchString(in.Key) {
		return SubmitCommand{}, ErrValidation
	}
	if in.Before != nil {
		v, err := normalizeValues(*in.Before)
		if err != nil || !reflect.DeepEqual(v, *in.Before) {
			return SubmitCommand{}, ErrValidation
		}
		in.Before = &v
	}
	proposed, err := normalizeValues(in.Proposed)
	if err != nil {
		return SubmitCommand{}, err
	}
	if in.Before == nil || !reflect.DeepEqual(in.Before.Note, proposed.Note) {
		proposed.Note, err = normalizeOptional(proposed.Note)
		if err != nil {
			return SubmitCommand{}, err
		}
	}
	if in.Before != nil && reflect.DeepEqual(*in.Before, proposed) {
		return SubmitCommand{}, ErrNoChanges
	}
	in.Proposed = proposed
	in.Explanation, err = normalizeText(in.Explanation, true)
	if err != nil {
		return SubmitCommand{}, err
	}
	in.ExternalEvidence, err = normalizeOptional(in.ExternalEvidence)
	if err != nil {
		return SubmitCommand{}, err
	}
	// Struct cố định thứ tự trường; NULL và "0.0" có biểu diễn khác nhau.
	payload := struct {
		EmployeeID  int     `json:"employee_id"`
		SkillID     int     `json:"skill_id"`
		Before      *Values `json:"before"`
		Proposed    Values  `json:"proposed"`
		Explanation string  `json:"explanation"`
		Evidence    *string `json:"external_evidence"`
	}{in.EmployeeID, in.SkillID, in.Before, in.Proposed, in.Explanation, in.ExternalEvidence}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return SubmitCommand{}, ErrValidation
	}
	return SubmitCommand{in, sha256.Sum256(encoded)}, nil
}

// ValidateNewSubmission kiểm giới hạn nghiệp vụ cho payload đã được PrepareSubmit
// chuẩn hóa. Chỉ dùng khi tạo đề nghị mới, không áp lên dữ liệu đọc hoặc replay cũ.
func ValidateNewSubmission(in SubmitInput) error {
	if in.Proposed.Years != nil && !submissionYearsPattern.MatchString(*in.Proposed.Years) {
		return ErrValidation
	}
	return nil
}
func validatePaging(page int64, size int) (int64, int, error) {
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	if page < 1 || page > math.MaxInt32 || size < 1 || size > 100 {
		return 0, 0, ErrValidation
	}
	return page, size, nil
}
func validOptionalID(id int) bool { return id == 0 || validID(id) }
func ValidateOfficialQuery(q OfficialQuery) (OfficialQuery, error) {
	if !validID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if !validID(q.EmployeeID) || !validOptionalID(q.SkillID) {
		return q, ErrValidation
	}
	var err error
	q.Page, q.PageSize, err = validatePaging(q.Page, q.PageSize)
	return q, err
}
func ValidateList(q ListQuery) (ListQuery, error) {
	if !validID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if q.Scope == "" {
		q.Scope = "self"
	}
	if q.Scope != "self" && q.Scope != "review" {
		return q, ErrValidation
	}
	switch q.Status {
	case "", "PENDING", "APPROVED", "REJECTED":
	default:
		return q, ErrValidation
	}
	if !validOptionalID(q.EmployeeID) || !validOptionalID(q.SkillID) {
		return q, ErrValidation
	}
	var err error
	q.Page, q.PageSize, err = validatePaging(q.Page, q.PageSize)
	return q, err
}
func ValidateDetailQuery(q DetailQuery) (DetailQuery, error) {
	if !validID(q.ActorID) {
		return q, ErrUnauthenticated
	}
	if !validID(q.RequestID) {
		return q, ErrValidation
	}
	if q.Scope == "" {
		q.Scope = "self"
	}
	if q.Scope != "self" && q.Scope != "review" {
		return q, ErrValidation
	}
	return q, nil
}
func ValidateValues(v Values) error {
	n, err := normalizeValues(v)
	if err != nil || !reflect.DeepEqual(n, v) {
		return ErrPersistence
	}
	return nil
}
func validCategory(c Category) bool {
	return validID(c.ID) && validText(c.Name) && strings.TrimSpace(c.Name) == c.Name && utf8.RuneCountInString(c.Name) >= 1 && utf8.RuneCountInString(c.Name) <= 100
}
func validSkill(s Skill) bool {
	return validCategory(Category{s.ID, s.Name}) && validCategory(s.Category)
}
func ValidateOfficial(o Official) error {
	if !validID(o.ID) || !validID(o.EmployeeID) || !validID(o.ApprovedBy) || o.ApprovedAt.IsZero() || !validSkill(o.Skill) || ValidateValues(o.Values) != nil {
		return ErrPersistence
	}
	return nil
}
func ValidateSummary(s Summary) error {
	// Vị trí lấy từ OAP có thể giữ padding legacy; không áp chuẩn tên danh mục kỹ năng.
	position := s.Employee.Position
	if !validID(position.ID) || !validText(position.Name) || strings.TrimSpace(position.Name) == "" || utf8.RuneCountInString(position.Name) > 100 {
		return ErrPersistence
	}
	if !validID(s.RequestID) || !validID(s.Employee.ID) || s.Employee.Code == "" || !validText(s.Employee.Code) || s.Employee.Fullname == "" || !validText(s.Employee.Fullname) || !validSkill(s.Skill) || !validID(s.Version) || s.RequestedAt.IsZero() || s.Source != "MANUAL" {
		return ErrPersistence
	}
	if s.Operation != "ADD" && s.Operation != "UPDATE" {
		return ErrPersistence
	}
	switch s.Status {
	case "PENDING", "APPROVED", "REJECTED":
	default:
		return ErrPersistence
	}
	return nil
}
func ValidateDetail(d Detail) error {
	if ValidateSummary(d.Summary) != nil || !validID(d.RequestedBy) || ValidateValues(d.Proposed) != nil {
		return ErrPersistence
	}
	if d.Operation == "ADD" {
		if d.Before != nil {
			return ErrPersistence
		}
	} else {
		if d.Before == nil || ValidateValues(*d.Before) != nil || reflect.DeepEqual(*d.Before, d.Proposed) {
			return ErrPersistence
		}
	}
	if d.Current != nil && ValidateValues(*d.Current) != nil {
		return ErrPersistence
	}
	if d.Before == nil || !reflect.DeepEqual(d.Before.Note, d.Proposed.Note) {
		n, err := normalizeOptional(d.Proposed.Note)
		if err != nil || !reflect.DeepEqual(n, d.Proposed.Note) {
			return ErrPersistence
		}
	}
	e, err := normalizeText(d.Explanation, true)
	if err != nil || e != d.Explanation {
		return ErrPersistence
	}
	for _, v := range []*string{d.ExternalEvidence, d.ExpertOpinion} {
		n, err := normalizeOptional(v)
		if err != nil || !reflect.DeepEqual(n, v) {
			return ErrPersistence
		}
	}
	if d.Status == "PENDING" {
		if d.ResolvedBy != nil || d.ResolvedAt != nil || d.DecisionReason != nil || d.ExpertOpinion != nil {
			return ErrPersistence
		}
	} else {
		if d.ResolvedBy == nil || !validID(*d.ResolvedBy) || *d.ResolvedBy == d.RequestedBy || d.ResolvedAt == nil || d.ResolvedAt.Before(d.RequestedAt) || d.DecisionReason == nil {
			return ErrPersistence
		}
		n, err := normalizeText(*d.DecisionReason, true)
		if err != nil || n != *d.DecisionReason {
			return ErrPersistence
		}
	}
	return nil
}

type storedValues struct {
	Version int     `json:"schema_version"`
	Level   string  `json:"proficiency_level"`
	Years   *string `json:"years_experience"`
	Note    *string `json:"note"`
}

// EncodeStoredValues giữ raw note và mã hóa nil thành SQL NULL, không phải JSON null.
// Caller phải kiểm quy tắc note mới/giữ nguyên theo cặp before/proposed trước khi ghi.
func EncodeStoredValues(v *Values) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	if ValidateValues(*v) != nil {
		return nil, ErrPersistence
	}
	return json.Marshal(storedValues{1, v.Level, v.Years, v.Note})
}

// DecodeStoredValues nhận SQL NULL dưới dạng nil; JSON null hoặc object sai shape bị từ chối.
// Note legacy không bị trim/cắt; ValidateDetail kiểm quan hệ before/proposed của request.
func DecodeStoredValues(b []byte) (*Values, error) {
	if b == nil {
		return nil, nil
	}
	var keys map[string]json.RawMessage
	if json.Unmarshal(b, &keys) != nil || len(keys) != 4 {
		return nil, ErrPersistence
	}
	for _, k := range []string{"schema_version", "proficiency_level", "years_experience", "note"} {
		if _, ok := keys[k]; !ok {
			return nil, ErrPersistence
		}
	}
	var v storedValues
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(&v) != nil || v.Version != 1 {
		return nil, ErrPersistence
	}
	out := &Values{v.Level, v.Years, v.Note}
	if ValidateValues(*out) != nil {
		return nil, ErrPersistence
	}
	return out, nil
}

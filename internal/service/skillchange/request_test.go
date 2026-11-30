package skillchange

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func text(s string) *string { return &s }
func input() SubmitInput {
	return SubmitInput{ActorID: 7, EmployeeID: 19, SkillID: 3, Key: "12345678-1234-4234-8234-123456789abc", Proposed: Values{Level: "BASIC"}, Explanation: "Giải trình"}
}
func TestPrepareSubmitNormalizationAndTypedHash(t *testing.T) {
	in := input()
	in.Proposed.Years = text("0")
	in.Proposed.Note = text("\u3000 ghi chú \u00a0")
	in.Explanation = "\u0085 Giải trình \u3000"
	in.ExternalEvidence = text(" \t ")
	cmd, err := PrepareSubmit(in)
	if err != nil {
		t.Fatal(err)
	}
	if *cmd.Input.Proposed.Years != "0.0" || *cmd.Input.Proposed.Note != "ghi chú" || cmd.Input.Explanation != "Giải trình" || cmd.Input.ExternalEvidence != nil {
		t.Fatal("chuẩn hóa sai")
	}
	equivalent := in
	equivalent.Proposed.Years = text("0.0")
	equivalent.Proposed.Note = text("ghi chú")
	equivalent.Explanation = "Giải trình"
	equivalent.ExternalEvidence = nil
	other, err := PrepareSubmit(equivalent)
	if err != nil || cmd.Hash != other.Hash {
		t.Fatal("payload tương đương không cùng hash")
	}
	equivalent.Proposed.Years = nil
	other, err = PrepareSubmit(equivalent)
	if err != nil || cmd.Hash == other.Hash {
		t.Fatal("NULL bị gộp với zero")
	}
	if *in.Proposed.Years != "0" || *in.Proposed.Note != "\u3000 ghi chú \u00a0" {
		t.Fatal("đã sửa caller input")
	}
	*in.Proposed.Note = "changed"
	if *cmd.Input.Proposed.Note != "ghi chú" {
		t.Fatal("payload giữ pointer caller")
	}
}
func TestPrepareSubmitLegacyNoteAndNoChanges(t *testing.T) {
	raw := "  " + strings.Repeat("ế", 2001) + "\u3000"
	in := input()
	in.Before = &Values{Level: "BASIC", Years: text("1.0"), Note: text(raw)}
	in.Proposed = Values{Level: "ADVANCED", Years: text("1"), Note: text(raw)}
	cmd, err := PrepareSubmit(in)
	if err != nil || *cmd.Input.Proposed.Note != raw || *cmd.Input.Before.Note != raw {
		t.Fatal("note legacy không đổi bị cắt/trim")
	}
	in.Proposed.Note = text(raw + "x")
	if _, err = PrepareSubmit(in); !errors.Is(err, ErrValidation) {
		t.Fatal("note sửa thật vượt giới hạn được nhận")
	}
	in.Proposed.Note = text(" \t\u3000 ")
	cmd, err = PrepareSubmit(in)
	if err != nil || cmd.Input.Proposed.Note != nil {
		t.Fatal("note đổi trắng phải NULL")
	}
	in.Proposed = *in.Before
	if _, err = PrepareSubmit(in); !errors.Is(err, ErrNoChanges) {
		t.Fatal("không phát hiện no-op")
	}
	in.Proposed.Level = "EXPERT"
	in.Before.Years = text("1")
	if _, err = PrepareSubmit(in); !errors.Is(err, ErrValidation) {
		t.Fatal("before phải giữ decimal canonical từ server")
	}
	in.Before = nil
	in.Proposed.Note = text(raw)
	if _, err = PrepareSubmit(in); !errors.Is(err, ErrValidation) {
		t.Fatal("ADD không có ngoại lệ note legacy")
	}
}
func TestPrepareSubmitBounds(t *testing.T) {
	for _, years := range []string{"-1", "01", "1.00", "1000", "NaN", " 1", "1e1", ".5", "1.", "١"} {
		in := input()
		in.Proposed.Years = text(years)
		if _, err := PrepareSubmit(in); !errors.Is(err, ErrValidation) {
			t.Fatalf("nhận years không hợp lệ %q", years)
		}
	}
	for _, years := range []string{"0", "999.9", "99.1"} {
		in := input()
		in.Proposed.Years = text(years)
		if _, err := PrepareSubmit(in); err != nil {
			t.Fatal("từ chối decimal hợp lệ")
		}
	}
	for _, key := range []string{"12345678-1234-4234-8234-123456789abC", "12345678-1234-1234-8234-123456789abc", "12345678-1234-4234-7234-123456789abc"} {
		in := input()
		in.Key = key
		if _, err := PrepareSubmit(in); !errors.Is(err, ErrValidation) {
			t.Fatal("key không lowercase UUIDv4")
		}
	}
	for _, field := range []string{"note", "explanation", "evidence"} {
		for _, n := range []int{2000, 2001} {
			in := input()
			v := strings.Repeat("🧑", n)
			switch field {
			case "note":
				in.Proposed.Note = &v
			case "explanation":
				in.Explanation = v
			case "evidence":
				in.ExternalEvidence = &v
			}
			_, err := PrepareSubmit(in)
			if (n == 2000) != (err == nil) {
				t.Fatal("giới hạn phải theo code point")
			}
		}
	}
	for _, bad := range []string{"\x00", "\xff"} {
		in := input()
		in.Proposed.Note = &bad
		if _, err := PrepareSubmit(in); !errors.Is(err, ErrValidation) {
			t.Fatal("nhận NUL/UTF8 lỗi")
		}
	}
	in := input()
	in.Explanation = " \u3000 "
	if _, err := PrepareSubmit(in); !errors.Is(err, ErrValidation) {
		t.Fatal("giải trình bắt buộc")
	}
}
func TestNewSubmissionYearsBoundsAndHistoricalBefore(t *testing.T) {
	for _, years := range []string{"0", "0.0", "59.9", "60", "60.0", "60.1", "61", "99.1", "999.9"} {
		in := input()
		in.Before = &Values{Level: "BASIC", Years: text("999.9")}
		in.Proposed.Level = "ADVANCED"
		in.Proposed.Years = text(years)
		cmd, err := PrepareSubmit(in)
		if err != nil {
			t.Fatal("không chuẩn hóa được snapshot lịch sử")
		}
		want := years == "0" || years == "0.0" || years == "59.9" || years == "60" || years == "60.0"
		if (ValidateNewSubmission(cmd.Input) == nil) != want {
			t.Fatalf("giới hạn 60 năm sai với %s", years)
		}
		if *cmd.Input.Before.Years != "999.9" {
			t.Fatal("snapshot lịch sử bị sửa")
		}
	}
	cmd, err := PrepareSubmit(input())
	if err != nil || ValidateNewSubmission(cmd.Input) != nil {
		t.Fatal("NULL phải được nhận riêng với zero")
	}
}
func TestStoredValuesAndTerminalLegacyProjection(t *testing.T) {
	raw := strings.Repeat("raw ", 600)
	v := Values{"EXPERT", text("999.9"), &raw}
	b, err := EncodeStoredValues(&v)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeStoredValues(b)
	if err != nil || !reflect.DeepEqual(got, &v) {
		t.Fatal("stored round trip sai")
	}
	for _, b := range []string{`null`, `{}`, `{"schema_version":1,"proficiency_level":"BASIC","years_experience":"0","note":null}`, `{"schema_version":1,"proficiency_level":"BASIC","years_experience":0,"note":null}`, `{"schema_version":2,"proficiency_level":"BASIC","years_experience":null,"note":null}`} {
		if _, err := DecodeStoredValues([]byte(b)); !errors.Is(err, ErrPersistence) {
			t.Fatal("stored shape sai vẫn được nhận")
		}
	}
	now := time.Now()
	resolver := 8
	reason := "Đồng ý"
	d := Detail{Summary: Summary{1, Employee{19, "EMP000019", "Tổng hợp", Category{1, "Nhân viên"}}, Skill{3, "Go", Category{2, "Ngôn ngữ"}}, "UPDATE", "MANUAL", "APPROVED", 1, now}, Before: &Values{"BASIC", nil, &raw}, Proposed: v, Current: &v, Explanation: "Giải trình", RequestedBy: 7, ResolvedBy: &resolver, ResolvedAt: &now, DecisionReason: &reason}
	if ValidateDetail(d) != nil {
		t.Fatal("terminal legacy raw note bị từ chối")
	}
	d.Proposed.Note = text(raw + "x")
	if !errors.Is(ValidateDetail(d), ErrPersistence) {
		t.Fatal("note mới quá dài lọt projection")
	}
}

func TestSummaryPreservesLegacyPosition(t *testing.T) {
	summary := Summary{
		RequestID: 1,
		Employee:  Employee{19, "EMP000019", "Nhân viên tổng hợp", Category{1, " Developer "}},
		Skill:     Skill{3, "Go", Category{2, "Ngôn ngữ"}},
		Operation: "ADD", Source: "MANUAL", Status: "PENDING", Version: 1,
		RequestedAt: time.Unix(1800000000, 0),
	}
	if err := ValidateSummary(summary); err != nil {
		t.Fatal("vị trí legacy có padding hợp lệ phải đọc được")
	}
	for _, name := range []string{"", "   ", "\x00", "\xff", strings.Repeat("a", 101)} {
		invalid := summary
		invalid.Employee.Position.Name = name
		if !errors.Is(ValidateSummary(invalid), ErrPersistence) {
			t.Fatal("vị trí sai định dạng vẫn phải bị từ chối")
		}
	}
	invalid := summary
	invalid.Skill.Name = " Go "
	if !errors.Is(ValidateSummary(invalid), ErrPersistence) {
		t.Fatal("tên kỹ năng vẫn phải tuân chuẩn không padding")
	}
	invalid = summary
	invalid.Skill.Category.Name = " Ngôn ngữ "
	if !errors.Is(ValidateSummary(invalid), ErrPersistence) {
		t.Fatal("tên nhóm kỹ năng vẫn phải tuân chuẩn không padding")
	}
}

type fakeRepo struct {
	calls         int
	err           error
	decision      Detail
	decisionInput DecisionInput
}

func (f *fakeRepo) Submit(context.Context, SubmitCommand) (Detail, error) {
	f.calls++
	return Detail{}, f.err
}
func (f *fakeRepo) Official(context.Context, OfficialQuery) (OfficialPage, error) {
	f.calls++
	return OfficialPage{}, f.err
}
func (f *fakeRepo) List(context.Context, ListQuery) (Page, error) { f.calls++; return Page{}, f.err }
func (f *fakeRepo) Read(context.Context, DetailQuery) (Detail, error) {
	f.calls++
	return Detail{}, f.err
}
func TestServiceBoundariesAndRedaction(t *testing.T) {
	r := &fakeRepo{err: ErrCommitUnknown}
	s := NewService(r)
	in := input()
	in.Explanation = "private evidence"
	_, err := s.Submit(t.Context(), in)
	if !errors.Is(err, ErrCommitUnknown) || r.calls != 1 {
		t.Fatal("service đã retry hoặc mất typed outcome")
	}
	in.Key = "bad"
	_, err = s.Submit(t.Context(), in)
	if !errors.Is(err, ErrValidation) || r.calls != 1 {
		t.Fatal("input lỗi vẫn gọi repo")
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", in, in, in), "private evidence") {
		t.Fatal("input fmt lộ dữ liệu")
	}
	if _, err = json.Marshal(in); err == nil {
		t.Fatal("input có thể serialize ngoài ý muốn")
	}
	q, err := ValidateList(ListQuery{ActorID: 1})
	if err != nil || q.Scope != "self" || q.Page != 1 || q.PageSize != 20 {
		t.Fatal("default query sai")
	}
	if _, err = ValidateList(ListQuery{ActorID: 1, Scope: "all"}); !errors.Is(err, ErrValidation) {
		t.Fatal("scope sai vẫn hợp lệ")
	}
}

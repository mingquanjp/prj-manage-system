package taskexecution

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func submissionInput() SubmitInput {
	return SubmitInput{ActorID: 1, TaskID: 2, ExpectedAssignmentID: 3, ExpectedStatusHistoryID: 4, Key: "11111111-1111-4111-8111-111111111111", ResultSummary: " Kết quả ", EvidenceLinks: []string{" https://example.invalid/a?q=1 "}}
}
func TestNormalizeSubmission(t *testing.T) {
	base := submissionInput()
	cmd, err := NormalizeSubmission(base)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Input.ResultSummary != "Kết quả" || cmd.Input.EvidenceLinks[0] != "https://example.invalid/a?q=1" {
		t.Fatal("chuẩn hóa sai")
	}
	normalized := base
	normalized.ResultSummary = "Kết quả"
	normalized.EvidenceLinks = []string{"https://example.invalid/a?q=1"}
	same, err := NormalizeSubmission(normalized)
	if err != nil || same.Hash != cmd.Hash {
		t.Fatal("hash không theo payload chuẩn hóa")
	}
	for _, tc := range []struct {
		name   string
		change func(*SubmitInput)
	}{
		{"trắng", func(i *SubmitInput) { i.ResultSummary = "\u2003" }}, {"2001 ký tự", func(i *SubmitInput) { i.ResultSummary = strings.Repeat("ế", 2001) }}, {"NUL", func(i *SubmitInput) { i.ResultSummary = "a\x00b" }}, {"UTF8", func(i *SubmitInput) { i.ResultSummary = string([]byte{0xff}) }},
		{"key hoa", func(i *SubmitInput) { i.Key = "AAAAAAAA-1111-4111-8111-111111111111" }}, {"quá 10 link", func(i *SubmitInput) { i.EvidenceLinks = make([]string, 11) }}, {"userinfo", func(i *SubmitInput) { i.EvidenceLinks = []string{"https://u:p@example.invalid"} }}, {"relative", func(i *SubmitInput) { i.EvidenceLinks = []string{"/a"} }}, {"scheme", func(i *SubmitInput) { i.EvidenceLinks = []string{"file:///etc/passwd"} }}, {"host rỗng", func(i *SubmitInput) { i.EvidenceLinks = []string{"https:///a"} }}, {"whitespace", func(i *SubmitInput) { i.EvidenceLinks = []string{"https://example.invalid/a b"} }}, {"control", func(i *SubmitInput) { i.EvidenceLinks = []string{"https://example.invalid/\x01"} }}, {"link quá dài", func(i *SubmitInput) {
			i.EvidenceLinks = []string{"https://example.invalid/" + strings.Repeat("a", 2048)}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := submissionInput()
			tc.change(&in)
			if _, err := NormalizeSubmission(in); !errors.Is(err, ErrValidation) {
				t.Fatalf("lỗi=%v", err)
			}
		})
	}
	for _, link := range []string{"HTTP://example.invalid/a?b=1#x", "https://[::1]/a", "https://example.invalid:/a"} {
		in := submissionInput()
		in.ResultSummary = strings.Repeat("ế", 2000)
		in.EvidenceLinks = []string{link}
		if _, err := NormalizeSubmission(in); err != nil {
			t.Fatal(link, err)
		}
	}
	in := submissionInput()
	in.EvidenceLinks = make([]string, 10)
	for j := range in.EvidenceLinks {
		in.EvidenceLinks[j] = "https://example.invalid/" + strings.Repeat("a", 2048-len("https://example.invalid/"))
	}
	if _, err := NormalizeSubmission(in); err != nil {
		t.Fatal("10 URL đúng 2048", err)
	}
	in.EvidenceLinks = []string{"https://example.invalid/1", "https://example.invalid/2"}
	ordered, _ := NormalizeSubmission(in)
	in.EvidenceLinks[0], in.EvidenceLinks[1] = in.EvidenceLinks[1], in.EvidenceLinks[0]
	swapped, _ := NormalizeSubmission(in)
	if ordered.Hash == swapped.Hash {
		t.Fatal("hash bỏ thứ tự link")
	}

	changed := normalized
	changed.ExpectedStatusHistoryID++
	other, _ := NormalizeSubmission(changed)
	if other.Hash == same.Hash {
		t.Fatal("history không tham gia hash")
	}
}

type submissionStub struct{ calls int }

func (s *submissionStub) Submit(context.Context, SubmissionCommand) (SubmitOutcome, error) {
	s.calls++
	return SubmitOutcome{}, ErrCommitUnknown
}
func (s *submissionStub) Lookup(context.Context, LookupInput) (Receipt, error) {
	s.calls++
	return Receipt{}, ErrResultNotFound
}
func TestSubmissionServiceDoesNotRetryUnknown(t *testing.T) {
	s := &submissionStub{}
	svc, _ := NewSubmissionService(s)
	_, err := svc.Submit(t.Context(), submissionInput())
	if !errors.Is(err, ErrCommitUnknown) || s.calls != 1 {
		t.Fatal("submit retry hoặc đổi lỗi")
	}
	_, err = svc.Lookup(t.Context(), LookupInput{ActorID: 1, TaskID: 2, Key: submissionInput().Key})
	if !errors.Is(err, ErrResultNotFound) || s.calls != 2 {
		t.Fatal("lookup làm mất unknown")
	}
}

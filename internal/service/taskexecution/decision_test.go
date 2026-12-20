package taskexecution

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeDecision(t *testing.T) {
	blank := "\u2003 \n"
	boundary := strings.Repeat("ấ", 2000)
	normalized := "\u2003Bổ sung kiểm tra\u2003"
	rejectBlank := "\u2003"
	tooLong := strings.Repeat("ấ", 2001)
	nul := "a\x00b"
	invalidUTF8 := string([]byte{0xff})
	for _, tc := range []struct {
		name, result string
		comment      *string
		want         error
	}{
		{"accept absent", "ACCEPTED", nil, nil},
		{"accept blank", "ACCEPTED", &blank, nil},
		{"accept boundary", "ACCEPTED", &boundary, nil},
		{"reject normalized", "REJECTED", &normalized, nil},
		{"reject absent", "REJECTED", nil, ErrValidation},
		{"reject blank", "REJECTED", &rejectBlank, ErrValidation},
		{"too long", "ACCEPTED", &tooLong, ErrValidation},
		{"nul", "REJECTED", &nul, ErrValidation},
		{"invalid utf8", "ACCEPTED", &invalidUTF8, ErrValidation},
		{"unknown decision", "DONE", nil, ErrValidation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := NormalizeDecision(DecisionCommand{ActorID: 1, SubmissionID: 2, Result: tc.result, Comment: tc.comment})
			if !errors.Is(err, tc.want) {
				t.Fatalf("want %v got %v", tc.want, err)
			}
			if err != nil {
				return
			}
			if tc.name == "accept blank" && out.Comment != nil {
				t.Fatal("trắng phải thành null")
			}
			if tc.name == "reject normalized" && (out.Comment == nil || *out.Comment != "Bổ sung kiểm tra") {
				t.Fatal("trim làm thay nội dung")
			}
		})
	}
	for _, in := range []DecisionCommand{{ActorID: 0, SubmissionID: 1, Result: "ACCEPTED"}, {ActorID: 1, SubmissionID: 0, Result: "ACCEPTED"}} {
		_, err := NormalizeDecision(in)
		if err == nil {
			t.Fatal("ID không hợp lệ vẫn được nhận")
		}
	}
}

type decisionProbe struct {
	calls   int
	command DecisionCommand
}

func (p *decisionProbe) Decide(_ context.Context, c DecisionCommand) (DecisionResult, error) {
	p.calls++
	p.command = c
	return DecisionResult{}, ErrCommitUnknown
}
func TestDecisionServiceKeepsUnknownWithoutRetry(t *testing.T) {
	p := &decisionProbe{}
	s, err := NewDecisionService(p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Accept(t.Context(), AcceptInput{ActorID: 1, SubmissionID: 2})
	if !errors.Is(err, ErrCommitUnknown) || p.calls != 1 || p.command.Result != "ACCEPTED" {
		t.Fatal("nghiệm thu tự thử lại hoặc mất lỗi chưa rõ")
	}
	_, err = s.RequestChanges(t.Context(), RequestChangesInput{ActorID: 1, SubmissionID: 2, Reason: " Cần bổ sung "})
	if !errors.Is(err, ErrCommitUnknown) || p.calls != 2 || p.command.Result != "REJECTED" || p.command.Comment == nil || *p.command.Comment != "Cần bổ sung" {
		t.Fatal("trả sửa sai command hoặc tự thử lại")
	}
	_, err = s.RequestChanges(t.Context(), RequestChangesInput{ActorID: 1, SubmissionID: 2})
	if !errors.Is(err, ErrValidation) || p.calls != 2 {
		t.Fatal("input sai vẫn gọi port")
	}
}

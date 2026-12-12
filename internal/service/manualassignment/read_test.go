package manualassignment

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDirectoryValidation(t *testing.T) {
	years := "0"
	sixty := "60.0"
	over := "60.1"
	negative := "-1"
	rounded := "1.01"
	padded := " 1.0 "
	leading := "01.0"
	for _, tc := range []struct {
		name  string
		query DirectoryQuery
		want  error
	}{
		{"defaults", DirectoryQuery{ActorID: 1}, nil},
		{"no actor", DirectoryQuery{}, ErrUnauthenticated},
		{"Unicode trim", DirectoryQuery{ActorID: 1, Search: "\u3000đội%_\\\u3000"}, nil},
		{"100codepoints", DirectoryQuery{ActorID: 1, Search: strings.Repeat("ệ", 100)}, nil},
		{"101codepoints", DirectoryQuery{ActorID: 1, Search: strings.Repeat("ệ", 101)}, ErrValidation},
		{"invalid Unicode", DirectoryQuery{ActorID: 1, Search: string([]byte{0xff})}, ErrValidation},
		{"nul", DirectoryQuery{ActorID: 1, Search: "x\x00"}, ErrValidation},
		{"min without skill", DirectoryQuery{ActorID: 1, MinYears: &years}, ErrValidation},
		{"level without skill", DirectoryQuery{ActorID: 1, MinLevel: "BASIC"}, ErrValidation},
		{"zero years", DirectoryQuery{ActorID: 1, SkillID: 2, MinYears: &years}, nil},
		{"60years", DirectoryQuery{ActorID: 1, SkillID: 2, MinYears: &sixty}, nil},
		{"over60", DirectoryQuery{ActorID: 1, SkillID: 2, MinYears: &over}, ErrValidation},
		{"negative", DirectoryQuery{ActorID: 1, SkillID: 2, MinYears: &negative}, ErrValidation},
		{"scale", DirectoryQuery{ActorID: 1, SkillID: 2, MinYears: &rounded}, ErrValidation},
		{"padding", DirectoryQuery{ActorID: 1, SkillID: 2, MinYears: &padded}, ErrValidation},
		{"leadingzero", DirectoryQuery{ActorID: 1, SkillID: 2, MinYears: &leading}, ErrValidation},
		{"level", DirectoryQuery{ActorID: 1, SkillID: 2, MinLevel: "MASTER"}, ErrValidation},
		{"page", DirectoryQuery{ActorID: 1, Page: -1}, ErrValidation},
		{"size", DirectoryQuery{ActorID: 1, PageSize: 101}, ErrValidation},
		{"negativeid", DirectoryQuery{ActorID: 1, DepartmentID: -1}, ErrValidation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, err := NormalizeDirectory(tc.query)
			if !errors.Is(err, tc.want) {
				t.Fatalf("want %v got %v", tc.want, err)
			}
			if err == nil && (q.Page < 1 || q.PageSize < 1 || q.PageSize > 100) {
				t.Fatal("invalid defaults")
			}
		})
	}
	q, _ := NormalizeDirectory(DirectoryQuery{ActorID: 1, Page: 2147483647, PageSize: 100})
	if q.Offset() != 214748364600 {
		t.Fatal("offset overflow")
	}
}

type readProbe struct {
	seen    string
	query   DirectoryQuery
	preview PreviewInput
}

func (p *readProbe) Directory(_ context.Context, q DirectoryQuery) (DirectoryPage, error) {
	p.seen = "directory"
	p.query = q
	return DirectoryPage{}, nil
}
func (p *readProbe) Personnel(_ context.Context, q DetailQuery) (DirectoryDetail, error) {
	p.seen = "personnel"
	return DirectoryDetail{}, nil
}
func (p *readProbe) Context(_ context.Context, q TaskQuery) (Context, error) {
	p.seen = "context"
	return Context{}, nil
}
func (p *readProbe) Candidates(_ context.Context, q CandidateQuery) (CandidatePage, error) {
	p.seen = "candidates"
	return CandidatePage{}, nil
}
func (p *readProbe) Preview(_ context.Context, q PreviewInput) (Preview, error) {
	p.seen = "preview"
	p.preview = q
	return Preview{}, nil
}

func TestReadServiceKeepsValidationBeforePort(t *testing.T) {
	if _, err := NewReadService(nil); !errors.Is(err, ErrValidation) {
		t.Fatal("nil repository accepted")
	}
	p := &readProbe{}
	s, _ := NewReadService(p)
	ctx := t.Context()
	if _, err := s.Directory(ctx, DirectoryQuery{ActorID: 1, Search: "\u3000literal%\u3000"}); err != nil || p.query.Search != "literal%" || p.query.Page != 1 {
		t.Fatal("normalization not passed to repository")
	}
	p.seen = ""
	if _, err := s.Personnel(ctx, DetailQuery{ActorID: 1}); !errors.Is(err, ErrValidation) || p.seen != "" {
		t.Fatal("invalid detail reached port")
	}
	if _, err := s.Context(ctx, TaskQuery{ActorID: 1, ProjectID: 2}); !errors.Is(err, ErrValidation) || p.seen != "" {
		t.Fatal("invalid context reached port")
	}
	if _, err := s.Candidates(ctx, CandidateQuery{DirectoryQuery: DirectoryQuery{ActorID: 1}, ProjectID: 2, TaskID: 3, EmployeeID: -1}); !errors.Is(err, ErrValidation) || p.seen != "" {
		t.Fatal("invalid lookup reached port")
	}
	if _, err := s.Preview(ctx, PreviewInput{ActorID: 1, ProjectID: 2}); !errors.Is(err, ErrValidation) || p.seen != "" {
		t.Fatal("empty preview reached port")
	}
	reason := "\u3000nêu rõ căn cứ\u3000"
	item := DraftItem{TaskID: 3, EmployeeID: 4, SpecFingerprint: strings.Repeat("a", 64), SkillFingerprint: strings.Repeat("b", 64), AdjustReason: &reason}
	if _, err := s.Preview(ctx, PreviewInput{ActorID: 1, ProjectID: 2, Items: []DraftItem{item}}); err != nil || p.preview.Items[0].AdjustReason == nil || *p.preview.Items[0].AdjustReason != "nêu rõ căn cứ" || reason != "\u3000nêu rõ căn cứ\u3000" {
		t.Fatal("preview lost normalized reason or mutated caller draft")
	}
}

package projectsetup

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
)

func projectInput() CreateCommand {
	return CreateCommand{ActorID: 1, PMEmployeeID: 2, Code: "P01", Name: "Dự án", StartDate: "2026-12-01", EndDate: "2026-12-10", Priority: "MEDIUM"}
}
func TestProjectCreateValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*CreateCommand)
	}{
		{"actor", func(c *CreateCommand) { c.ActorID = 0 }},
		{"candidate", func(c *CreateCommand) { c.PMEmployeeID = 0 }},
		{"blank code", func(c *CreateCommand) { c.Code = "\u2003\t" }},
		{"code boundary", func(c *CreateCommand) { c.Code = strings.Repeat("đ", 31) }},
		{"name boundary", func(c *CreateCommand) { c.Name = strings.Repeat("đ", 151) }},
		{"invalid UTF8", func(c *CreateCommand) { c.Name = "\xff" }},
		{"NUL", func(c *CreateCommand) { c.Name = "Dự\x00 án" }},
		{"calendar", func(c *CreateCommand) { c.StartDate = "2026-02-29" }},
		{"year zero", func(c *CreateCommand) { c.StartDate = "0000-01-01" }},
		{"date format", func(c *CreateCommand) { c.StartDate = "2026-1-01" }},
		{"date order", func(c *CreateCommand) { c.StartDate = "2026-12-11" }},
		{"priority", func(c *CreateCommand) { c.Priority = "medium" }},
		{"description length", func(c *CreateCommand) { v := strings.Repeat("đ", 5001); c.Description = &v }},
		{"note NUL", func(c *CreateCommand) { v := "\x00"; c.Note = &v }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := projectInput()
			tc.change(&c)
			_, err := ValidateCreate(c)
			want := ErrValidation
			if tc.name == "actor" {
				want = ErrUnauthenticated
			}
			if !errors.Is(err, want) {
				t.Fatalf("expected classified validation error, got %v", err)
			}
		})
	}
	note := "\u2003\t"
	description := "\u2003Giữ phạm vi\u00a0"
	c := projectInput()
	c.Code = "\u2003p01\u00a0"
	c.Name = " " + strings.Repeat("đ", 150) + " "
	c.Description = &description
	c.Note = &note
	got, err := ValidateCreate(c)
	if err != nil || got.Code != "p01" || got.Note != nil || got.Description == nil || *got.Description != "Giữ phạm vi" || description != "\u2003Giữ phạm vi\u00a0" {
		t.Fatal("normalization must preserve caller values, case and optional-null semantics")
	}
	for _, dates := range [][2]string{{"0001-01-01", "9999-12-31"}, {"2024-02-29", "2024-02-29"}} {
		c = projectInput()
		c.StartDate = dates[0]
		c.EndDate = dates[1]
		if _, err = ValidateCreate(c); err != nil {
			t.Fatal("valid calendar boundary rejected")
		}
	}
}
func TestProjectPageAndBeforeValidation(t *testing.T) {
	q, err := ValidateList(ListQuery{ActorID: 1, Query: " \u2003%_\\ "})
	if err != nil || q.Page != 1 || q.PageSize != 20 || q.Query != "%_\\" {
		t.Fatal("query must retain literal metacharacters")
	}
	q, err = ValidateList(ListQuery{ActorID: 1, Page: math.MaxInt32, PageSize: 100})
	if err != nil || q.Offset() != 214748364600 {
		t.Fatal("large page offset must use int64")
	}
	for _, q := range []ListQuery{{ActorID: 1, Page: -1}, {ActorID: 1, PageSize: 101}, {ActorID: 1, Query: strings.Repeat("đ", 151)}, {ActorID: 1, Query: "\x00"}} {
		if _, err := ValidateList(q); !errors.Is(err, ErrValidation) {
			t.Fatal("invalid query accepted")
		}
	}
	if _, err := ValidateCandidates(CandidateQuery{ListQuery: ListQuery{ActorID: 1}, ProjectID: -1}); !errors.Is(err, ErrValidation) {
		t.Fatal("negative project accepted")
	}
	if _, err := ValidateCandidates(CandidateQuery{ListQuery: ListQuery{ActorID: 1}}); err != nil {
		t.Fatal("PM picker must allow no project")
	}
	before := 3
	if err := ValidateAppoint(AppointCommand{ActorID: 1, ProjectID: 2, EmployeeID: 3, ExpectedEmployeeID: &before}); err != nil || before != 3 {
		t.Fatal("no-op before is valid input; repository must still check permission")
	}
	if err := ValidateAppoint(AppointCommand{ActorID: 1, ProjectID: 2, EmployeeID: 3}); err != nil {
		t.Fatal("nullable before rejected")
	}
	before = 0
	if err := ValidateAppoint(AppointCommand{ActorID: 1, ProjectID: 2, EmployeeID: 3, ExpectedEmployeeID: &before}); !errors.Is(err, ErrValidation) {
		t.Fatal("zero before is not NULL")
	}
}

type projectPortStub struct {
	calls  int
	create CreateCommand
	err    error
}

func (r *projectPortStub) List(context.Context, ListQuery) (Page, error) {
	r.calls++
	return Page{}, r.err
}
func (r *projectPortStub) Detail(context.Context, DetailQuery) (Info, error) {
	r.calls++
	return Info{}, r.err
}
func (r *projectPortStub) Candidates(context.Context, CandidateQuery) (CandidatePage, error) {
	r.calls++
	return CandidatePage{}, r.err
}
func (r *projectPortStub) Create(_ context.Context, c CreateCommand) (Info, error) {
	r.calls++
	r.create = c
	return Info{}, r.err
}
func (r *projectPortStub) Appoint(context.Context, AppointCommand) (Info, error) {
	r.calls++
	return Info{}, r.err
}
func TestProjectServiceDoesNotRetryUnknownCommit(t *testing.T) {
	r := &projectPortStub{err: ErrCommitUnknown}
	s := NewService(r)
	c := projectInput()
	c.Code = " P01 "
	if _, err := s.Create(t.Context(), c); !errors.Is(err, ErrCommitUnknown) || r.calls != 1 || r.create.Code != "P01" || c.Code != " P01 " {
		t.Fatal("service must call port once with prepared input and preserve unknown outcome")
	}
	c.PMEmployeeID = 0
	if _, err := s.Create(t.Context(), c); !errors.Is(err, ErrValidation) || r.calls != 1 {
		t.Fatal("invalid input must stop before repository")
	}
	if _, err := s.Appoint(t.Context(), AppointCommand{ActorID: 1, ProjectID: 2, EmployeeID: 3}); !errors.Is(err, ErrCommitUnknown) || r.calls != 2 {
		t.Fatal("appointment must not replay unknown outcome")
	}
}

func TestProjectStatusFilterValidation(t *testing.T) {
	for _, status := range []string{"", "PLANNING", "IN_PROGRESS", "COMPLETED", "CLOSED", "CANCELLED"} {
		q, err := ValidateList(ListQuery{ActorID: 1, Status: status})
		if err != nil || q.Status != status {
			t.Fatal("valid project status changed or rejected")
		}
	}
	for _, status := range []string{"all", "planning", "ASSIGNED", " PLANNING "} {
		if _, err := ValidateList(ListQuery{ActorID: 1, Status: status}); !errors.Is(err, ErrValidation) {
			t.Fatal("invalid project status accepted")
		}
	}
	if _, err := ValidateCandidates(CandidateQuery{ListQuery: ListQuery{ActorID: 1, Status: "PLANNING"}}); !errors.Is(err, ErrValidation) {
		t.Fatal("candidate query cannot filter project status")
	}
}

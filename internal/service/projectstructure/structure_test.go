package projectstructure

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	ps "ai-staffing/internal/service/projectsetup"
)

func validSpec() Spec {
	return Spec{GroupID: 1, Code: "T01", Name: "Xây dựng API", Description: "Đầu ra", Criteria: "Kiểm nghiệm", Estimate: "1.50", Priority: "MEDIUM", Requirements: []RequirementValue{{SkillID: 2, Level: "BASIC", Weight: 1, Mandatory: false}}}
}
func requireValidation(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ps.ErrValidation) {
		t.Fatalf("muốn validation, nhận %v", err)
	}
}
func TestEstimateAndDates(t *testing.T) {
	for _, v := range []string{"0", "0.0", "0.00", "-1", "1.001", "1e2", "01", "+1", " 1", "100000000", "1."} {
		_, e := CanonicalEstimate(v)
		requireValidation(t, e)
	}
	for input, want := range map[string]string{"1": "1.00", "0.01": "0.01", "1.5": "1.50", "99999999.99": "99999999.99"} {
		got, e := CanonicalEstimate(input)
		if e != nil || got != want {
			t.Fatalf("decimal %s", input)
		}
	}
	for _, dates := range [][2]string{{"0000-01-01", "2026-01-01"}, {"2026-02-29", "2026-03-01"}, {"2026-02-03", "2026-02-02"}, {"2026-1-01", "2026-01-02"}} {
		c := TaskCommand{ActorID: 1, ProjectID: 2, Changes: validSpec(), StartDate: &dates[0], EndDate: &dates[1]}
		_, e := ValidateTask(c, false)
		requireValidation(t, e)
	}
	dates := [2]string{"2028-02-29", "2028-03-01"}
	_, e := ValidateTask(TaskCommand{ActorID: 1, ProjectID: 2, Changes: validSpec(), StartDate: &dates[0], EndDate: &dates[1]}, false)
	if e != nil {
		t.Fatal(e)
	}
	_, e = ValidateTask(TaskCommand{ActorID: 1, ProjectID: 2, Changes: validSpec(), StartDate: &dates[0]}, false)
	requireValidation(t, e)
}
func TestSpecBeforeAndRequirements(t *testing.T) {
	s := validSpec()
	s.Requirements = append(s.Requirements, RequirementValue{SkillID: 1, Level: "EXPERT", Weight: 5, Mandatory: true})
	s.Name = "\u3000Công việc\u00a0"
	s.Estimate = "1.5"
	before := validSpec()
	before.Name = " before "
	before.Requirements = append(before.Requirements, RequirementValue{SkillID: 1, Level: "EXPERT", Weight: 5, Mandatory: true})
	raw := append([]RequirementValue(nil), before.Requirements...)
	c, e := ValidateTask(TaskCommand{ActorID: 1, ID: 2, Before: before, Changes: s}, true)
	if e != nil {
		t.Fatal(e)
	}
	if c.Before.Name != " before " || c.Changes.Name != "Công việc" || c.Changes.Estimate != "1.50" || c.Changes.Requirements[0].SkillID != 1 || !reflect.DeepEqual(before.Requirements, raw) {
		t.Fatal("đổi before hoặc slice của caller")
	}
	for _, modify := range []func(*Spec){func(s *Spec) { s.Estimate = "1.5" }, func(s *Spec) { s.Requirements = append(s.Requirements, s.Requirements[0]) }, func(s *Spec) { s.Requirements[0].Weight = 6 }, func(s *Spec) { s.Requirements[0].Level = "MASTER" }} {
		b := validSpec()
		modify(&b)
		_, e = ValidateTask(TaskCommand{ActorID: 1, ID: 2, Before: b, Changes: validSpec()}, true)
		requireValidation(t, e)
	}
	for _, v := range []string{strings.Repeat("ế", 2001), "\x00", "\xff", "\u3000"} {
		s := validSpec()
		s.Description = v
		_, e = ValidateTask(TaskCommand{ActorID: 1, ProjectID: 2, Changes: s}, false)
		requireValidation(t, e)
	}
	s = validSpec()
	s.Description = strings.Repeat("ế", 2000)
	if _, e = ValidateTask(TaskCommand{ActorID: 1, ProjectID: 2, Changes: s}, false); e != nil {
		t.Fatal(e)
	}
}
func TestGroupQueryAndNullableDescription(t *testing.T) {
	v := "\u3000\u00a0"
	c, e := ValidateGroup(GroupCommand{ActorID: 1, ProjectID: 2, Changes: GroupValues{Name: " \u3000Nhóm ", Description: &v}}, false)
	if e != nil || c.Changes.Name != "Nhóm" || c.Changes.Description != nil {
		t.Fatal("trim Unicode/null")
	}
	c.Before = GroupValues{Name: " raw ", Description: &v}
	c.ID = 1
	c.ProjectID = 0
	c, e = ValidateGroup(c, true)
	if e != nil || c.Before.Name != " raw " || *c.Before.Description != v {
		t.Fatal("before bị trim")
	}
	q, e := ValidateQuery(Query{ActorID: 1, ProjectID: 2, Search: " \u3000%_ "}, false)
	if e != nil || q.Page != 1 || q.PageSize != 20 || q.Search != "%_" {
		t.Fatal("query mặc định")
	}
	_, e = ValidateQuery(Query{ActorID: 1, ProjectID: 2, Search: strings.Repeat("ế", 151)}, false)
	requireValidation(t, e)
	_, e = ValidateTask(TaskCommand{ActorID: 0, ProjectID: 2, Changes: validSpec()}, false)
	if !errors.Is(e, ps.ErrUnauthenticated) {
		t.Fatal("actor không hợp lệ")
	}
}
func TestMaximumSpecPayloadFitsBody(t *testing.T) {
	s := validSpec()
	s.Code = strings.Repeat("<", 30)
	s.Name = strings.Repeat("<", 150)
	s.Description = strings.Repeat("<", 2000)
	s.Criteria = strings.Repeat("<", 2000)
	s.Requirements = nil
	for i := 1; i <= 50; i++ {
		s.Requirements = append(s.Requirements, RequirementValue{SkillID: 2147483647 - i, Level: "INTERMEDIATE", Weight: 5, Mandatory: true})
	}
	c, e := ValidateTask(TaskCommand{ActorID: 1, ID: 2, Before: s, Changes: s}, true)
	if e != nil {
		t.Fatal(e)
	}
	payload := struct {
		Before  Spec `json:"expected_before_values"`
		Changes Spec `json:"changes"`
	}{c.Before, c.Changes}
	raw, e := json.Marshal(payload)
	if e != nil || len(raw) > 65536 {
		t.Fatalf("payload tối đa vượt 64 KiB: %d", len(raw))
	}
	s.Requirements = append(s.Requirements, RequirementValue{SkillID: 1, Level: "BASIC", Weight: 1})
	_, e = ValidateTask(TaskCommand{ActorID: 1, ProjectID: 2, Changes: s}, false)
	requireValidation(t, e)
}

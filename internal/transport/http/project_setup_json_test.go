package http

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
)

const projectJSONCreate = `{"project_code":" PST-01 ","project_name":" Dự án ","pm_employee_id":142,"start_date":"2026-12-10","planned_end_date":"2027-01-14","priority":"HIGH","description":null,"note":null}`
const projectJSONSpec = `{"task_group_id":12,"task_code":" TASK-01 ","task_name":" Công việc ","description":" Đầu ra ","acceptance_criteria":" Tiêu chí ","estimate_hours":"1.00","priority":"HIGH","requirements":[{"skill_id":5,"required_level":"BASIC","weight":1,"is_mandatory":false}]}`

func TestProjectJSONPresenceAndBefore(t *testing.T) {
	create, err := decodeProjectCreate([]byte(projectJSONCreate))
	if err != nil || create.ActorID != 0 || create.PMEmployeeID != 142 || create.Code != " PST-01 " || create.Description != nil {
		t.Fatal("decoder làm đổi input hoặc nhận actor ngoài phiên")
	}
	create.ActorID = 42
	create, err = ps.ValidateCreate(create)
	if err != nil || create.Code != "PST-01" || create.Name != "Dự án" {
		t.Fatal("input mới phải qua chuẩn hóa của service")
	}
	for _, before := range []string{"null", "142"} {
		c, err := decodeTechnicalLeadPatch([]byte(`{"expected_before_values":{"technical_lead_employee_id":` + before + `},"changes":{"technical_lead_employee_id":243}}`))
		if err != nil || c.EmployeeID != 243 || (before == "null" && c.ExpectedEmployeeID != nil) || (before == "142" && (c.ExpectedEmployeeID == nil || *c.ExpectedEmployeeID != 142)) {
			t.Fatal("không giữ được nullable before")
		}
	}
	group, err := decodeProjectGroup([]byte(`{"expected_before_values":{"group_name":" Nhóm cũ ","description":" Nội dung cũ "},"changes":{"group_name":" Nhóm mới ","description":null}}`), true)
	if err != nil || group.Before.Name != " Nhóm cũ " || *group.Before.Description != " Nội dung cũ " || group.Changes.Description != nil {
		t.Fatal("không giữ raw before hoặc null description")
	}
	command, err := decodeProjectTask([]byte(`{"expected_before_values":`+projectJSONSpec+`,"changes":`+projectJSONSpec+`}`), true)
	if err != nil || command.Before.Code != " TASK-01 " || command.Before.Requirements[0].Mandatory || command.ActorID != 0 {
		t.Fatal("không giữ before hoặc mandatory=false")
	}
	command.ActorID, command.ID = 42, 7
	command, err = st.ValidateTask(command, true)
	if err != nil || command.Before.Code != " TASK-01 " || command.Changes.Code != "TASK-01" || command.Before.Description != " Đầu ra " {
		t.Fatal("chỉ changes được chuẩn hóa")
	}
}

func TestProjectJSONRejectsInvalidShapes(t *testing.T) {
	for _, raw := range []string{
		`null`, `{}`, `[]`, projectJSONCreate + `{}`,
		strings.Replace(projectJSONCreate, `"project_code":" PST-01 "`, `"project_code":null`, 1),
		strings.Replace(projectJSONCreate, `"pm_employee_id":142`, `"pm_employee_id":null`, 1),
		strings.Replace(projectJSONCreate, `"priority":"HIGH"`, `"priority":true`, 1),
		strings.Replace(projectJSONCreate, `"priority":"HIGH"`, `"priority":"HIGH","actor_id":42`, 1),
		strings.Replace(projectJSONCreate, `"note":null`, `"note":null,"n\u006fte":"trùng"`, 1),
		strings.Replace(projectJSONCreate, `"note":null`, `"Note":"sai khóa"`, 1),
		strings.Replace(projectJSONCreate, `"note":null`, `"note":"\ud800"`, 1),
		strings.Replace(projectJSONCreate, `"note":null`, `"note":"\u0000"`, 1),
		strings.Replace(projectJSONCreate, "Dự án", string([]byte{0xff}), 1),
	} {
		if _, err := decodeProjectCreate([]byte(raw)); !errors.Is(err, ps.ErrValidation) {
			t.Fatal("project sai shape hoặc Unicode được nhận")
		}
	}
	for _, raw := range []string{
		`{"expected_before_values":{},"changes":{"technical_lead_employee_id":2}}`,
		`{"expected_before_values":{"technical_lead_employee_id":null},"changes":{"technical_lead_employee_id":null}}`,
		`{"expected_before_values":{"technical_lead_employee_id":null,"technical_lead_employee_id":2},"changes":{"technical_lead_employee_id":2}}`,
		`{"expected_before_values":{"technical_lead_employee_id":null},"changes":{"technical_lead_employee_id":2,"pm_employee_id":1}}`,
	} {
		if _, err := decodeTechnicalLeadPatch([]byte(raw)); !errors.Is(err, ps.ErrValidation) {
			t.Fatal("patch PTCM sai được nhận")
		}
	}
	for _, raw := range []string{
		`{"expected_before_values":{"group_name":"A"},"changes":{"group_name":"B","description":null}}`,
		`{"expected_before_values":{"group_name":"A","description":null},"changes":{"group_name":"B"}}`,
		`{"expected_before_values":{"group_name":"A","description":null},"changes":{"group_name":null,"description":null}}`,
	} {
		if _, err := decodeProjectGroup([]byte(raw), true); !errors.Is(err, ps.ErrValidation) {
			t.Fatal("patch nhóm thiếu snapshot được nhận")
		}
	}
}

func TestProjectTaskJSONRejectsNestedAndServerFields(t *testing.T) {
	for _, raw := range []string{
		strings.Replace(projectJSONSpec, `"is_mandatory":false`, `"is_mandatory":null`, 1),
		strings.Replace(projectJSONSpec, `,"is_mandatory":false`, ``, 1),
		strings.Replace(projectJSONSpec, `"is_mandatory":false`, `"is_mandatory":false,"is_mandatory":true`, 1),
		strings.Replace(projectJSONSpec, `"weight":1`, `"weight":1,"w\u0065ight":2`, 1),
		strings.Replace(projectJSONSpec, `"weight":1`, `"weight":1,"task_req_id":9`, 1),
		strings.Replace(projectJSONSpec, `"estimate_hours":"1.00"`, `"estimate_hours":1.00`, 1),
		strings.Replace(projectJSONSpec, `"task_code":" TASK-01 "`, `"task_code":null`, 1),
		strings.Replace(projectJSONSpec, `"requirements":[`, `"status":"ASSIGNED","requirements":[`, 1),
		strings.Replace(projectJSONSpec, `"requirements":[`, `"project_id":9,"requirements":[`, 1),
		strings.Replace(projectJSONSpec, `"description":" Đầu ra "`, `"description":"\ud800"`, 1),
	} {
		if _, err := decodeProjectTask([]byte(raw), false); !errors.Is(err, ps.ErrValidation) {
			t.Fatal("task sai payload hoặc nested duplicate được nhận")
		}
	}
	for _, key := range []string{"planned_start_date", "planned_end_date", "first_assigned_at", "current_assignee_id"} {
		raw := `{"expected_before_values":` + projectJSONSpec + `,"changes":` + strings.TrimSuffix(projectJSONSpec, "}") + `,"` + key + `":null}}`
		if _, err := decodeProjectTask([]byte(raw), true); !errors.Is(err, ps.ErrValidation) {
			t.Fatal("PATCH nhận trường ngoài đặc tả")
		}
	}
	c, err := decodeProjectTask([]byte(strings.TrimSuffix(projectJSONSpec, "}")+`,"planned_start_date":null,"planned_end_date":null}`), false)
	if err != nil || c.StartDate != nil || c.EndDate != nil {
		t.Fatal("tạo task không ngày phải hợp lệ")
	}
}

func TestProjectQueryAllowlist(t *testing.T) {
	for _, tc := range []struct{ kind, raw string }{
		{"item", "page=1"}, {"item", "&&"}, {"groups", "status=PLANNING"}, {"candidates", "status=ACTIVE"}, {"projects", "group_id=1"},
		{"tasks", "group_id=0"}, {"tasks", "page=1&page=2"}, {"tasks", "page_size=101"}, {"tasks", "page=2147483648"},
		{"projects", "status="}, {"projects", "page="}, {"projects", "actor_id=42"}, {"projects", "q=%FF%ZZ"}, {"tasks", "q=a;q=b"},
	} {
		if _, err := parseProjectQuery(tc.raw, tc.kind); !errors.Is(err, ps.ErrValidation) {
			t.Fatalf("query ngoài contract được nhận: %s", tc.kind)
		}
	}
	q, err := parseProjectQuery("q=%25%2F_&status=PAUSED&group_id=7&page=2&page_size=100", "tasks")
	if err != nil || q.Search != "%/_" || q.Status != "PAUSED" || q.GroupID != 7 || q.Page != 2 || q.PageSize != 100 {
		t.Fatal("query hợp lệ không giữ literal hoặc phân trang")
	}
}

func TestProjectTaskStandardUnicodePayloadFitsBodyLimit(t *testing.T) {
	// JSON chuẩn của UI với full before+changes phải vừa cap; raw escape phình lớn vẫn chịu cap HTTP.
	spec := st.Spec{GroupID: 1, Code: strings.Repeat("😀", 30), Name: strings.Repeat("😀", 150), Description: strings.Repeat("😀", 2000), Criteria: strings.Repeat("😀", 2000), Estimate: "99999999.99", Priority: "URGENT"}
	for i := 1; i <= 50; i++ {
		spec.Requirements = append(spec.Requirements, st.RequirementValue{SkillID: i, Level: "INTERMEDIATE", Weight: 5, Mandatory: true})
	}
	raw, err := json.Marshal(map[string]any{"expected_before_values": spec, "changes": spec})
	if err != nil || len(raw) > 65536 {
		t.Fatal("full spec Unicode vượt budget canonical")
	}
	if _, err := decodeProjectTask(raw, true); err != nil {
		t.Fatal("full spec chuẩn không decode được")
	}
	spec.Description, spec.Criteria = strings.Repeat("\"\\\n", 666), strings.Repeat("\"\\\n", 666)
	raw, err = json.Marshal(map[string]any{"expected_before_values": spec, "changes": spec})
	if err != nil || len(raw) > 65536 {
		t.Fatal("full spec có escape vượt budget canonical")
	}
	if _, err := decodeProjectTask(raw, true); err != nil {
		t.Fatal("full spec có escape không decode được")
	}
}

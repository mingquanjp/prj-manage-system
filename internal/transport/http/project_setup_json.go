package http

import (
	"encoding/json"
	"net/url"

	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
)

type projectQuery struct {
	Page, PageSize, GroupID int
	Search, Status          string
}

func parseProjectQuery(raw, kind string) (projectQuery, error) {
	q := projectQuery{Page: 1, PageSize: 20}
	if kind == "item" && raw != "" {
		return q, ps.ErrValidation
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return q, ps.ErrValidation
	}
	for name, entries := range values {
		allowed := false
		switch kind {
		case "projects":
			allowed = name == "q" || name == "status" || name == "page" || name == "page_size"
		case "candidates", "groups":
			allowed = name == "q" || name == "page" || name == "page_size"
		case "tasks":
			allowed = name == "q" || name == "status" || name == "group_id" || name == "page" || name == "page_size"
		}
		if !allowed || len(entries) != 1 {
			return q, ps.ErrValidation
		}
		value := entries[0]
		switch name {
		case "q":
			q.Search = value
		case "status":
			// Bỏ status nghĩa tất cả trạng thái; khóa có mặt phải mang enum hợp lệ.
			if value == "" {
				return q, ps.ErrValidation
			}
			q.Status = value
		default:
			n, err := parseCatalogID(value)
			if err != nil || (name == "page_size" && n > 100) {
				return q, ps.ErrValidation
			}
			switch name {
			case "page":
				q.Page = n
			case "page_size":
				q.PageSize = n
			case "group_id":
				q.GroupID = n
			}
		}
	}
	return q, nil
}

func decodeProjectCreate(body []byte) (ps.CreateCommand, error) {
	var c ps.CreateCommand
	if !validProfileChangeJSON(body) {
		return c, ps.ErrValidation
	}
	_, err := profileChangeObject(body, "project_code", "project_name", "pm_employee_id", "start_date", "planned_end_date", "priority", "description", "note")
	var input struct {
		Code        *string `json:"project_code"`
		Name        *string `json:"project_name"`
		PM          *int    `json:"pm_employee_id"`
		Start       *string `json:"start_date"`
		End         *string `json:"planned_end_date"`
		Priority    *string `json:"priority"`
		Description *string `json:"description"`
		Note        *string `json:"note"`
	}
	if err != nil || json.Unmarshal(body, &input) != nil || input.Code == nil || input.Name == nil || input.PM == nil || input.Start == nil || input.End == nil || input.Priority == nil {
		return c, ps.ErrValidation
	}
	c = ps.CreateCommand{Code: *input.Code, Name: *input.Name, PMEmployeeID: *input.PM, StartDate: *input.Start, EndDate: *input.End, Priority: *input.Priority, Description: input.Description, Note: input.Note}
	return c, nil
}

func decodeTechnicalLeadPatch(body []byte) (ps.AppointCommand, error) {
	var c ps.AppointCommand
	if !validProfileChangeJSON(body) {
		return c, ps.ErrValidation
	}
	fields, err := profileChangeObject(body, "expected_before_values", "changes")
	if err != nil || len(fields) != 2 {
		return c, ps.ErrValidation
	}
	before, err := profileChangeObject(fields["expected_before_values"], "technical_lead_employee_id")
	if err != nil || len(before) != 1 || json.Unmarshal(before["technical_lead_employee_id"], &c.ExpectedEmployeeID) != nil {
		return c, ps.ErrValidation
	}
	changes, err := profileChangeObject(fields["changes"], "technical_lead_employee_id")
	var employeeID *int
	if err != nil || len(changes) != 1 || json.Unmarshal(changes["technical_lead_employee_id"], &employeeID) != nil || employeeID == nil {
		return c, ps.ErrValidation
	}
	c.EmployeeID = *employeeID
	return c, nil
}

func decodeProjectGroup(body []byte, update bool) (st.GroupCommand, error) {
	var c st.GroupCommand
	if !validProfileChangeJSON(body) {
		return c, ps.ErrValidation
	}
	if !update {
		v, err := decodeProjectGroupValues(body, false)
		c.Changes = v
		return c, err
	}
	fields, err := profileChangeObject(body, "expected_before_values", "changes")
	if err != nil || len(fields) != 2 {
		return c, ps.ErrValidation
	}
	c.Before, err = decodeProjectGroupValues(fields["expected_before_values"], true)
	if err != nil {
		return c, err
	}
	c.Changes, err = decodeProjectGroupValues(fields["changes"], true)
	return c, err
}

func decodeProjectGroupValues(raw []byte, full bool) (st.GroupValues, error) {
	var v st.GroupValues
	fields, err := profileChangeObject(raw, "group_name", "description")
	var name *string
	if err != nil || (full && len(fields) != 2) || json.Unmarshal(fields["group_name"], &name) != nil || name == nil {
		return v, ps.ErrValidation
	}
	v.Name = *name
	if description, exists := fields["description"]; exists && json.Unmarshal(description, &v.Description) != nil {
		return v, ps.ErrValidation
	}
	return v, nil
}

func decodeProjectTask(body []byte, update bool) (st.TaskCommand, error) {
	var c st.TaskCommand
	if !validProfileChangeJSON(body) {
		return c, ps.ErrValidation
	}
	if update {
		fields, err := profileChangeObject(body, "expected_before_values", "changes")
		if err != nil || len(fields) != 2 {
			return c, ps.ErrValidation
		}
		c.Before, err = decodeProjectSpec(fields["expected_before_values"], false)
		if err != nil {
			return c, err
		}
		c.Changes, err = decodeProjectSpec(fields["changes"], false)
		return c, err
	}
	var err error
	c.Changes, err = decodeProjectSpec(body, true)
	if err != nil {
		return c, err
	}
	var dates struct {
		Start *string `json:"planned_start_date"`
		End   *string `json:"planned_end_date"`
	}
	if json.Unmarshal(body, &dates) != nil {
		return c, ps.ErrValidation
	}
	c.StartDate, c.EndDate = dates.Start, dates.End
	return c, nil
}

func decodeProjectSpec(raw []byte, create bool) (st.Spec, error) {
	var spec st.Spec
	allowed := []string{"task_group_id", "task_code", "task_name", "description", "acceptance_criteria", "estimate_hours", "priority", "requirements"}
	if create {
		allowed = append(allowed, "planned_start_date", "planned_end_date")
	}
	fields, err := profileChangeObject(raw, allowed...)
	var input struct {
		GroupID     *int    `json:"task_group_id"`
		Code        *string `json:"task_code"`
		Name        *string `json:"task_name"`
		Description *string `json:"description"`
		Criteria    *string `json:"acceptance_criteria"`
		Estimate    *string `json:"estimate_hours"`
		Priority    *string `json:"priority"`
	}
	if err != nil || json.Unmarshal(raw, &input) != nil || input.GroupID == nil || input.Code == nil || input.Name == nil || input.Description == nil || input.Criteria == nil || input.Estimate == nil || input.Priority == nil {
		return spec, ps.ErrValidation
	}
	var rows []json.RawMessage
	if json.Unmarshal(fields["requirements"], &rows) != nil || len(rows) < 1 || len(rows) > 50 {
		return spec, ps.ErrValidation
	}
	spec = st.Spec{GroupID: *input.GroupID, Code: *input.Code, Name: *input.Name, Description: *input.Description, Criteria: *input.Criteria, Estimate: *input.Estimate, Priority: *input.Priority, Requirements: make([]st.RequirementValue, 0, len(rows))}
	for _, row := range rows {
		fields, err := profileChangeObject(row, "skill_id", "required_level", "weight", "is_mandatory")
		var requirement struct {
			SkillID   *int    `json:"skill_id"`
			Level     *string `json:"required_level"`
			Weight    *int    `json:"weight"`
			Mandatory *bool   `json:"is_mandatory"`
		}
		// false có nghĩa riêng; con trỏ giúp phân biệt với khóa thiếu hoặc JSON null.
		if err != nil || len(fields) != 4 || json.Unmarshal(row, &requirement) != nil || requirement.SkillID == nil || requirement.Level == nil || requirement.Weight == nil || requirement.Mandatory == nil {
			return st.Spec{}, ps.ErrValidation
		}
		spec.Requirements = append(spec.Requirements, st.RequirementValue{SkillID: *requirement.SkillID, Level: *requirement.Level, Weight: *requirement.Weight, Mandatory: *requirement.Mandatory})
	}
	return spec, nil
}

package http

import (
	"encoding/json"
	"net/url"

	ma "ai-staffing/internal/service/manualassignment"
)

type manualAssignmentQuery struct {
	ma.DirectoryQuery
	EmployeeID, ProjectID int
	Status                string
}

func parseManualAssignmentQuery(raw, kind string) (manualAssignmentQuery, error) {
	q := manualAssignmentQuery{DirectoryQuery: ma.DirectoryQuery{Page: 1, PageSize: 20}}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return q, ma.ErrValidation
	}
	for name, entries := range values {
		allowed := name == "page" || name == "page_size"
		switch kind {
		case "directory", "candidates":
			allowed = allowed || name == "q" || name == "department_id" || name == "position_id" || name == "skill_id" || name == "min_level" || name == "min_years"
			if kind == "candidates" {
				allowed = allowed || name == "employee_id"
			}
		case "my-tasks":
			allowed = allowed || name == "q" || name == "status" || name == "project_id"
		case "detail":
		default:
			allowed = false
		}
		if !allowed || len(entries) != 1 || !ma.ValidText(entries[0]) {
			return q, ma.ErrValidation
		}
		value := entries[0]
		switch name {
		case "q":
			q.Search = value
		case "status":
			if value == "" {
				return q, ma.ErrValidation
			}
			q.Status = value
		case "min_level":
			if value == "" {
				return q, ma.ErrValidation
			}
			q.MinLevel = value
		case "min_years":
			q.MinYears = &value
		default:
			n, e := parseCatalogID(value)
			if e != nil || (name == "page_size" && n > 100) {
				return q, ma.ErrValidation
			}
			switch name {
			case "page":
				q.Page = n
			case "page_size":
				q.PageSize = n
			case "department_id":
				q.DepartmentID = n
			case "position_id":
				q.PositionID = n
			case "skill_id":
				q.SkillID = n
			case "employee_id":
				q.EmployeeID = n
			case "project_id":
				q.ProjectID = n
			}
		}
	}
	if q.EmployeeID != 0 && q.Page != 1 {
		return q, ma.ErrValidation
	}
	return q, nil
}

func decodeManualAssignmentBatch(body []byte) ([]ma.DraftItem, error) {
	if !validProfileChangeJSON(body) {
		return nil, ma.ErrValidation
	}
	fields, err := profileChangeObject(body, "items")
	if err != nil || len(fields) != 1 {
		return nil, ma.ErrValidation
	}
	var rows []json.RawMessage
	if json.Unmarshal(fields["items"], &rows) != nil || len(rows) < 1 || len(rows) > 20 {
		return nil, ma.ErrValidation
	}
	items := make([]ma.DraftItem, 0, len(rows))
	for _, row := range rows {
		fields, err = profileChangeObject(row, "task_id", "employee_id", "spec_fingerprint", "skill_fingerprint", "adjust_reason")
		var in struct {
			TaskID     *int    `json:"task_id"`
			EmployeeID *int    `json:"employee_id"`
			Spec       *string `json:"spec_fingerprint"`
			Skill      *string `json:"skill_fingerprint"`
			Reason     *string `json:"adjust_reason"`
		}
		if err != nil || json.Unmarshal(row, &in) != nil || in.TaskID == nil || in.EmployeeID == nil || in.Spec == nil || in.Skill == nil {
			return nil, ma.ErrValidation
		}
		items = append(items, ma.DraftItem{TaskID: *in.TaskID, EmployeeID: *in.EmployeeID, SpecFingerprint: *in.Spec, SkillFingerprint: *in.Skill, AdjustReason: in.Reason})
	}
	return items, nil
}

func decodeManualAssignmentString(body []byte, key string) (string, error) {
	if !validProfileChangeJSON(body) {
		return "", ma.ErrValidation
	}
	fields, err := profileChangeObject(body, key)
	var value *string
	if err != nil || len(fields) != 1 || json.Unmarshal(fields[key], &value) != nil || value == nil {
		return "", ma.ErrValidation
	}
	return *value, nil
}

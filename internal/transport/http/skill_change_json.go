package http

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"

	sc "ai-staffing/internal/service/skillchange"
)

const skillChangeBodyLimit = 65536

var skillChangeKeyPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func decodeSkillValues(raw []byte) (sc.Values, error) {
	var v sc.Values
	fields, err := profileChangeObject(raw, "proficiency_level", "years_experience", "note")
	if err != nil || len(fields) != 3 {
		return v, sc.ErrValidation
	}
	var level *string
	if json.Unmarshal(fields["proficiency_level"], &level) != nil || level == nil || json.Unmarshal(fields["years_experience"], &v.Years) != nil || json.Unmarshal(fields["note"], &v.Note) != nil {
		return v, sc.ErrValidation
	}
	v.Level = *level
	return v, nil
}

func decodeSkillSubmit(body []byte) (sc.SubmitInput, error) {
	var in sc.SubmitInput
	if !validProfileChangeJSON(body) {
		return in, sc.ErrValidation
	}
	fields, err := profileChangeObject(body, "skill_id", "expected_before_values", "proposed_values", "explanation", "external_evidence")
	if err != nil {
		return in, sc.ErrValidation
	}
	var id *int
	var explanation *string
	if json.Unmarshal(fields["skill_id"], &id) != nil || id == nil || json.Unmarshal(fields["explanation"], &explanation) != nil || explanation == nil {
		return in, sc.ErrValidation
	}
	in.SkillID, in.Explanation = *id, *explanation
	before, exists := fields["expected_before_values"]
	if !exists {
		return in, sc.ErrValidation
	}
	if !bytes.Equal(bytes.TrimSpace(before), []byte("null")) {
		v, err := decodeSkillValues(before)
		if err != nil {
			return in, err
		}
		in.Before = &v
	}
	in.Proposed, err = decodeSkillValues(fields["proposed_values"])
	if err != nil {
		return in, err
	}
	if raw, ok := fields["external_evidence"]; ok && json.Unmarshal(raw, &in.ExternalEvidence) != nil {
		return in, sc.ErrValidation
	}
	return in, nil
}

func decodeSkillDecision(body []byte) (sc.DecisionInput, error) {
	var in sc.DecisionInput
	if !validProfileChangeJSON(body) {
		return in, sc.ErrValidation
	}
	fields, err := profileChangeObject(body, "expected_request_version", "reason", "expert_opinion")
	if err != nil {
		return in, sc.ErrValidation
	}
	var version *int
	var reason *string
	if json.Unmarshal(fields["expected_request_version"], &version) != nil || version == nil || json.Unmarshal(fields["reason"], &reason) != nil || reason == nil {
		return in, sc.ErrValidation
	}
	in.ExpectedVersion, in.Reason = *version, *reason
	if raw, ok := fields["expert_opinion"]; ok && json.Unmarshal(raw, &in.ExpertOpinion) != nil {
		return in, sc.ErrValidation
	}
	return in, nil
}

// Query được kiểm theo từng route để tham số hợp lệ ở list không lọt vào detail/mutation.
func parseSkillChangeQuery(raw, operation string) (sc.ListQuery, error) {
	q := sc.ListQuery{Scope: "self", Page: 1, PageSize: 20}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return q, sc.ErrValidation
	}
	for key, v := range values {
		if len(v) != 1 {
			return q, sc.ErrValidation
		}
		allowed := false
		switch operation {
		case "list":
			allowed = key == "scope" || key == "status" || key == "page" || key == "page_size" || key == "employee_id" || key == "skill_id"
		case "read":
			allowed = key == "scope"
		case "official":
			allowed = key == "page" || key == "page_size" || key == "skill_id"
		}
		if !allowed {
			return q, sc.ErrValidation
		}
		switch key {
		case "scope":
			if v[0] != "self" && v[0] != "review" {
				return q, sc.ErrValidation
			}
			q.Scope = v[0]
		case "status":
			switch v[0] {
			case "all":
				q.Status = ""
			case "PENDING", "APPROVED", "REJECTED":
				q.Status = v[0]
			default:
				return q, sc.ErrValidation
			}
		default:
			n, err := parseCatalogID(v[0])
			if err != nil || (key == "page_size" && n > 100) {
				return q, sc.ErrValidation
			}
			switch key {
			case "page":
				q.Page = int64(n)
			case "page_size":
				q.PageSize = n
			case "employee_id":
				q.EmployeeID = n
			case "skill_id":
				q.SkillID = n
			}
		}
	}
	return q, nil
}

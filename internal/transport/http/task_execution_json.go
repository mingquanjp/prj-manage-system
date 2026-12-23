package http

import (
	"encoding/json"
	"net/url"
	"strconv"

	te "ai-staffing/internal/service/taskexecution"
)

type taskExecutionQuery struct {
	Page, PageSize, TaskID, ProjectID, AssignmentID int
	Search                                          string
}

func parseTaskExecutionQuery(raw, operation string) (taskExecutionQuery, error) {
	q := taskExecutionQuery{Page: 1, PageSize: 20}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return q, te.ErrValidation
	}
	for key, values := range values {
		if len(values) != 1 {
			return q, te.ErrValidation
		}
		allowed := false
		switch operation {
		case "contributions":
			allowed = key == "page" || key == "page_size" || key == "task_id" || key == "project_id"
		case "submissions":
			allowed = key == "page" || key == "page_size" || key == "assignment_id"
		case "reviews":
			allowed = key == "page" || key == "page_size" || key == "task_id" || key == "q"
		}
		if !allowed {
			return q, te.ErrValidation
		}
		if key == "q" {
			q.Search = values[0]
			continue
		}
		n, e := parseTaskExecutionID(values[0])
		if e != nil || (key == "page_size" && n > 100) {
			return q, te.ErrValidation
		}
		switch key {
		case "page":
			q.Page = n
		case "page_size":
			q.PageSize = n
		case "task_id":
			q.TaskID = n
		case "project_id":
			q.ProjectID = n
		case "assignment_id":
			q.AssignmentID = n
		}
	}
	return q, nil
}

type taskExecutionInput struct {
	Expected             te.ExpectedState
	Reason, Summary, Key string
	Links                []string
	Comment              *string
}

func decodeTaskExecutionBody(body []byte, operation string) (taskExecutionInput, error) {
	var in taskExecutionInput
	if !validProfileChangeJSON(body) {
		return in, te.ErrValidation
	}
	allowed := []string{}
	switch operation {
	case "start", "resume":
		allowed = []string{"expected_assignment_id", "expected_status_history_id"}
	case "pause":
		allowed = []string{"expected_assignment_id", "expected_status_history_id", "reason"}
	case "submit":
		allowed = []string{"expected_assignment_id", "expected_status_history_id", "result_summary", "evidence_links"}
	case "lookup":
		allowed = []string{"idempotency_key"}
	case "accept":
		allowed = []string{"comment"}
	case "request-changes":
		allowed = []string{"reason"}
	default:
		return in, te.ErrValidation
	}
	fields, err := profileChangeObject(body, allowed...)
	if err != nil {
		return in, te.ErrValidation
	}
	if operation == "start" || operation == "resume" || operation == "pause" || operation == "submit" {
		var assignment, history *int
		if json.Unmarshal(fields["expected_assignment_id"], &assignment) != nil || assignment == nil || json.Unmarshal(fields["expected_status_history_id"], &history) != nil || history == nil {
			return in, te.ErrValidation
		}
		in.Expected = te.ExpectedState{ExpectedAssignmentID: *assignment, ExpectedStatusHistoryID: *history}
	}
	required := ""
	switch operation {
	case "pause", "request-changes":
		required = "reason"
	case "submit":
		required = "result_summary"
	case "lookup":
		required = "idempotency_key"
	}
	if required != "" {
		var value *string
		if json.Unmarshal(fields[required], &value) != nil || value == nil {
			return in, te.ErrValidation
		}
		switch required {
		case "reason":
			in.Reason = *value
		case "result_summary":
			in.Summary = *value
		case "idempotency_key":
			in.Key = *value
		}
	}
	if operation == "submit" {
		var links []*string
		if json.Unmarshal(fields["evidence_links"], &links) != nil || links == nil {
			return in, te.ErrValidation
		}
		in.Links = []string{}
		for _, link := range links {
			if link == nil {
				return in, te.ErrValidation
			}
			in.Links = append(in.Links, *link)
		}
	}
	if raw, ok := fields["comment"]; ok && json.Unmarshal(raw, &in.Comment) != nil {
		return in, te.ErrValidation
	}
	return in, nil
}

func parseTaskExecutionID(value string) (int, error) {
	id, err := parseCatalogID(value)
	if err != nil || strconv.Itoa(id) != value {
		return 0, te.ErrValidation
	}
	return id, nil
}

package http

import (
	"time"

	ma "ai-staffing/internal/service/manualassignment"
)

type manualDirectoryRow struct {
	Person ma.Person `json:"person"`
	Load   ma.Load   `json:"load"`
}
type manualDirectoryPage struct {
	Items    []manualDirectoryRow `json:"items"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
}
type manualOfficialSkill struct {
	SkillID   int     `json:"skill_id"`
	SkillName string  `json:"skill_name"`
	Level     string  `json:"level"`
	Years     *string `json:"years_experience"`
}
type manualSkillPage struct {
	Items    []manualOfficialSkill `json:"items"`
	Total    int64                 `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}
type manualDirectoryDetail struct {
	Person                    ma.Person       `json:"person"`
	Skills                    manualSkillPage `json:"skills"`
	Load                      ma.Load         `json:"load"`
	ExecutionHistoryAvailable bool            `json:"execution_history_available"`
	CVAvailable               bool            `json:"cv_available"`
}
type manualAssignment struct {
	AssignmentID   int       `json:"assignment_id"`
	TaskID         int       `json:"task_id"`
	Employee       ma.Person `json:"employee"`
	AssignedBy     ma.Person `json:"assigned_by"`
	AssignedAt     time.Time `json:"assigned_at"`
	AssignmentType string    `json:"assignment_type"`
}
type manualContext struct {
	Spec              ma.Spec           `json:"spec"`
	SpecFingerprint   string            `json:"spec_fingerprint"`
	CanAssign         bool              `json:"can_assign"`
	BlockedReason     *string           `json:"blocked_reason"`
	CurrentAssignment *manualAssignment `json:"current_assignment"`
}
type manualCandidate struct {
	Person           ma.Person       `json:"person"`
	Skills           []ma.SkillMatch `json:"skills"`
	SkillFingerprint string          `json:"skill_fingerprint"`
	RequiresOverride bool            `json:"requires_override"`
	Load             ma.Load         `json:"load"`
}
type manualCandidatePage struct {
	Items    []manualCandidate `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}
type manualPreviewPerson struct {
	EmployeeID         int     `json:"employee_id"`
	CurrentLoad        ma.Load `json:"current_load"`
	AddedTaskCount     int     `json:"added_task_count"`
	AddedEstimateHours string  `json:"added_estimate_hours"`
	ProjectedLoad      ma.Load `json:"projected_load"`
}
type manualPreviewItem struct {
	TaskID                 int             `json:"task_id"`
	EmployeeID             int             `json:"employee_id"`
	RequiresOverride       bool            `json:"requires_override"`
	OverrideReasonProvided bool            `json:"override_reason_provided"`
	Skills                 []ma.SkillMatch `json:"skills"`
}
type manualPreview struct {
	ProjectID  int                   `json:"project_id"`
	People     []manualPreviewPerson `json:"people"`
	Items      []manualPreviewItem   `json:"items"`
	ObservedAt time.Time             `json:"observed_at"`
}
type manualErrorItem struct {
	Index  int    `json:"index"`
	TaskID int    `json:"task_id"`
	Code   string `json:"code"`
}
type manualErrorResponse struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestID string            `json:"request_id,omitempty"`
	Items     []manualErrorItem `json:"items"`
}

func manualDirectoryPageDTO(v ma.DirectoryPage) manualDirectoryPage {
	out := manualDirectoryPage{Items: make([]manualDirectoryRow, 0, len(v.Items)), Total: v.Total, Page: v.Page, PageSize: v.PageSize}
	for _, row := range v.Items {
		out.Items = append(out.Items, manualDirectoryRow{Person: row.Person, Load: row.Load})
	}
	return out
}
func manualDirectoryDetailDTO(v ma.DirectoryDetail) manualDirectoryDetail {
	skills := manualSkillPage{Items: make([]manualOfficialSkill, 0, len(v.Skills.Items)), Total: v.Skills.Total, Page: v.Skills.Page, PageSize: v.Skills.PageSize}
	for _, row := range v.Skills.Items {
		skills.Items = append(skills.Items, manualOfficialSkill{SkillID: row.SkillID, SkillName: row.SkillName, Level: row.Level, Years: row.YearsExperience})
	}
	return manualDirectoryDetail{Person: v.Person, Skills: skills, Load: v.Load, ExecutionHistoryAvailable: false, CVAvailable: false}
}
func manualContextDTO(v ma.Context) manualContext {
	out := manualContext{Spec: v.Spec, SpecFingerprint: v.SpecFingerprint, CanAssign: v.CanAssign, BlockedReason: v.BlockedReason}
	if v.CurrentAssignment != nil {
		a := v.CurrentAssignment
		out.CurrentAssignment = &manualAssignment{AssignmentID: a.AssignmentID, TaskID: a.TaskID, Employee: a.Employee, AssignedBy: a.AssignedBy, AssignedAt: a.AssignedAt, AssignmentType: a.AssignmentType}
	}
	return out
}
func manualCandidatePageDTO(v ma.CandidatePage) manualCandidatePage {
	out := manualCandidatePage{Items: make([]manualCandidate, 0, len(v.Items)), Total: v.Total, Page: v.Page, PageSize: v.PageSize}
	for _, row := range v.Items {
		out.Items = append(out.Items, manualCandidate{Person: row.Person, Skills: row.Skills, SkillFingerprint: row.SkillFingerprint, RequiresOverride: row.RequiresOverride, Load: row.Load})
	}
	return out
}
func manualPreviewDTO(v ma.Preview) manualPreview {
	out := manualPreview{ProjectID: v.ProjectID, People: make([]manualPreviewPerson, 0, len(v.People)), Items: make([]manualPreviewItem, 0, len(v.Items)), ObservedAt: v.ObservedAt}
	for _, row := range v.People {
		out.People = append(out.People, manualPreviewPerson{EmployeeID: row.EmployeeID, CurrentLoad: row.CurrentLoad, AddedTaskCount: row.AddedTaskCount, AddedEstimateHours: row.AddedEstimateHours, ProjectedLoad: row.ProjectedLoad})
	}
	for _, row := range v.Items {
		out.Items = append(out.Items, manualPreviewItem{TaskID: row.TaskID, EmployeeID: row.EmployeeID, RequiresOverride: row.RequiresOverride, OverrideReasonProvided: row.OverrideReasonProvided, Skills: row.Skills})
	}
	return out
}

type manualStartResponse struct {
	ProjectID int       `json:"project_id"`
	Status    string    `json:"status"`
	StartedAt time.Time `json:"started_at"`
}

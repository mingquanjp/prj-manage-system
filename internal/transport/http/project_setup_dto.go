package http

import (
	"time"

	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
)

type projectEmployeeResponse struct {
	EmployeeID   int    `json:"employee_id"`
	EmployeeCode string `json:"employee_code"`
	Fullname     string `json:"fullname"`
}
type projectCandidateResponse struct {
	projectEmployeeResponse
	PositionName   *string `json:"position_name"`
	DepartmentName *string `json:"department_name"`
	JobLevelName   *string `json:"job_level_name"`
}
type projectProgressResponse struct {
	DoneOrClosed   int64 `json:"done_or_closed"`
	TotalEffective int64 `json:"total_effective"`
	Percent        *int  `json:"percent"`
}
type projectPermissionsResponse struct {
	AppointTechnicalLead bool `json:"appoint_technical_lead"`
	ReadStructure        bool `json:"read_structure"`
	EditStructure        bool `json:"edit_structure"`
}
type projectSummaryResponse struct {
	ID            int                        `json:"project_id"`
	Code          string                     `json:"project_code"`
	Name          string                     `json:"project_name"`
	StartDate     string                     `json:"start_date"`
	EndDate       string                     `json:"planned_end_date"`
	Priority      string                     `json:"priority"`
	Status        string                     `json:"status"`
	PM            projectEmployeeResponse    `json:"pm"`
	TechnicalLead *projectEmployeeResponse   `json:"technical_lead"`
	Progress      projectProgressResponse    `json:"progress"`
	Permissions   projectPermissionsResponse `json:"permissions"`
}
type projectInfoResponse struct {
	projectSummaryResponse
	Description       *string `json:"description"`
	Note              *string `json:"note"`
	OriginalStartDate string  `json:"original_start_date"`
	OriginalEndDate   string  `json:"original_end_date"`
}
type projectPageResponse struct {
	Items            []projectSummaryResponse `json:"items"`
	Total            int64                    `json:"total"`
	Page             int                      `json:"page"`
	PageSize         int                      `json:"page_size"`
	CanCreateProject bool                     `json:"can_create_project"`
}
type projectCandidatePageResponse struct {
	Items    []projectCandidateResponse `json:"items"`
	Total    int64                      `json:"total"`
	Page     int                        `json:"page"`
	PageSize int                        `json:"page_size"`
}
type projectGroupResponse struct {
	ID          int     `json:"task_group_id"`
	ProjectID   int     `json:"project_id"`
	Name        string  `json:"group_name"`
	Description *string `json:"description"`
}
type projectGroupPageResponse struct {
	Items    []projectGroupResponse `json:"items"`
	Total    int64                  `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
}
type projectRequirementResponse struct {
	ID           int    `json:"task_req_id"`
	SkillID      int    `json:"skill_id"`
	SkillName    string `json:"skill_name"`
	CategoryID   int    `json:"category_id"`
	CategoryName string `json:"category_name"`
	Level        string `json:"required_level"`
	Weight       int    `json:"weight"`
	Mandatory    bool   `json:"is_mandatory"`
}
type projectTaskSummaryResponse struct {
	ID         int     `json:"task_id"`
	ProjectID  int     `json:"project_id"`
	GroupID    int     `json:"task_group_id"`
	GroupName  string  `json:"group_name"`
	Code       string  `json:"task_code"`
	Name       string  `json:"task_name"`
	Estimate   string  `json:"estimate_hours"`
	Priority   string  `json:"priority"`
	Status     string  `json:"status"`
	StartDate  *string `json:"planned_start_date"`
	EndDate    *string `json:"planned_end_date"`
	SpecFrozen bool    `json:"spec_frozen"`
}
type projectTaskResponse struct {
	projectTaskSummaryResponse
	Description       string                       `json:"description"`
	Criteria          string                       `json:"acceptance_criteria"`
	OriginalStartDate *string                      `json:"original_start_date"`
	OriginalEndDate   *string                      `json:"original_end_date"`
	FirstAssignedAt   *time.Time                   `json:"first_assigned_at"`
	Requirements      []projectRequirementResponse `json:"requirements"`
}
type projectTaskPageResponse struct {
	Items    []projectTaskSummaryResponse `json:"items"`
	Total    int64                        `json:"total"`
	Page     int                          `json:"page"`
	PageSize int                          `json:"page_size"`
}

func projectEmployeeDTO(v ps.EmployeeLabel) projectEmployeeResponse {
	return projectEmployeeResponse{EmployeeID: v.EmployeeID, EmployeeCode: v.EmployeeCode, Fullname: v.Fullname}
}
func projectSummaryDTO(v ps.Summary) projectSummaryResponse {
	out := projectSummaryResponse{
		ID: v.ID, Code: v.Code, Name: v.Name,
		StartDate: v.StartDate, EndDate: v.EndDate, Priority: v.Priority, Status: v.Status,
		PM: projectEmployeeDTO(v.PM),
		Progress: projectProgressResponse{
			DoneOrClosed: v.Progress.DoneOrClosed, TotalEffective: v.Progress.TotalEffective, Percent: v.Progress.Percent,
		},
		Permissions: projectPermissionsResponse{
			AppointTechnicalLead: v.Permissions.AppointTechnicalLead,
			ReadStructure:        v.Permissions.ReadStructure, EditStructure: v.Permissions.EditStructure,
		},
	}
	if v.TechnicalLead != nil {
		lead := projectEmployeeDTO(*v.TechnicalLead)
		out.TechnicalLead = &lead
	}
	return out
}
func projectInfoDTO(v ps.Info) projectInfoResponse {
	return projectInfoResponse{
		projectSummaryResponse: projectSummaryDTO(v.Summary), Description: v.Description, Note: v.Note,
		OriginalStartDate: v.OriginalStartDate, OriginalEndDate: v.OriginalEndDate,
	}
}
func projectPageDTO(v ps.Page) projectPageResponse {
	out := projectPageResponse{Items: make([]projectSummaryResponse, 0, len(v.Items)), Total: v.Total, Page: v.Page, PageSize: v.PageSize, CanCreateProject: v.CanCreateProject}
	for _, item := range v.Items {
		out.Items = append(out.Items, projectSummaryDTO(item))
	}
	return out
}
func projectCandidatePageDTO(v ps.CandidatePage) projectCandidatePageResponse {
	out := projectCandidatePageResponse{Items: make([]projectCandidateResponse, 0, len(v.Items)), Total: v.Total, Page: v.Page, PageSize: v.PageSize}
	for _, item := range v.Items {
		out.Items = append(out.Items, projectCandidateResponse{
			projectEmployeeResponse: projectEmployeeDTO(item.EmployeeLabel),
			PositionName:            item.PositionName, DepartmentName: item.DepartmentName, JobLevelName: item.JobLevelName,
		})
	}
	return out
}
func projectGroupDTO(v st.Group) projectGroupResponse {
	return projectGroupResponse{ID: v.ID, ProjectID: v.ProjectID, Name: v.Name, Description: v.Description}
}
func projectGroupPageDTO(v st.GroupPage) projectGroupPageResponse {
	out := projectGroupPageResponse{Items: make([]projectGroupResponse, 0, len(v.Items)), Total: v.Total, Page: v.Page, PageSize: v.PageSize}
	for _, item := range v.Items {
		out.Items = append(out.Items, projectGroupDTO(item))
	}
	return out
}
func projectTaskSummaryDTO(v st.TaskSummary) projectTaskSummaryResponse {
	return projectTaskSummaryResponse{
		ID: v.ID, ProjectID: v.ProjectID, GroupID: v.GroupID, GroupName: v.GroupName,
		Code: v.Code, Name: v.Name, Estimate: v.Estimate, Priority: v.Priority, Status: v.Status,
		StartDate: v.StartDate, EndDate: v.EndDate, SpecFrozen: v.SpecFrozen,
	}
}
func projectTaskDTO(v st.TaskDetail) projectTaskResponse {
	out := projectTaskResponse{
		projectTaskSummaryResponse: projectTaskSummaryDTO(v.TaskSummary),
		Description:                v.Description, Criteria: v.Criteria,
		OriginalStartDate: v.OriginalStartDate, OriginalEndDate: v.OriginalEndDate, FirstAssignedAt: v.FirstAssignedAt,
		Requirements: make([]projectRequirementResponse, 0, len(v.Requirements)),
	}
	for _, r := range v.Requirements {
		out.Requirements = append(out.Requirements, projectRequirementResponse{
			ID: r.ID, SkillID: r.SkillID, SkillName: r.SkillName, CategoryID: r.CategoryID, CategoryName: r.CategoryName,
			Level: r.Level, Weight: r.Weight, Mandatory: r.Mandatory,
		})
	}
	return out
}
func projectTaskPageDTO(v st.TaskPage) projectTaskPageResponse {
	out := projectTaskPageResponse{Items: make([]projectTaskSummaryResponse, 0, len(v.Items)), Total: v.Total, Page: v.Page, PageSize: v.PageSize}
	for _, item := range v.Items {
		out.Items = append(out.Items, projectTaskSummaryDTO(item))
	}
	return out
}

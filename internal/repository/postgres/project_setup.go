package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	pst "ai-staffing/internal/service/projectsetup"
	"github.com/jackc/pgx/v5"
)

// ProjectRepository giữ quyền, dữ liệu nền và history/audit trong transaction PostgreSQL.
type ProjectRepository struct {
	db      catalogDB
	timeout time.Duration
}

var _ pst.Repository = (*ProjectRepository)(nil)

// NewProjectRepository giới hạn cả thời gian đợi khóa của mỗi use case.
func NewProjectRepository(db catalogDB, timeout time.Duration) (*ProjectRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, pst.ErrValidation
	}
	return &ProjectRepository{db, timeout}, nil
}
func pstProjectVisible(a pstActor, p pstProject) bool {
	return a.director || p.PMID == a.employeeID || (p.LeadID != nil && *p.LeadID == a.employeeID)
}
func pstProjectPermissions(a pstActor, p pstProject) pst.Permissions {
	pm := a.employeeID == p.PMID
	lead := p.LeadID != nil && a.employeeID == *p.LeadID
	return pst.Permissions{AppointTechnicalLead: pm && pstOpenProject(p.Status), ReadStructure: pm || lead, EditStructure: lead && pstOpenProject(p.Status)}
}

const pstSummarySelect = `SELECT p.project_id,p.project_code,p.project_name,p.start_date::text,p.planned_end_date::text,p.priority::text,p.status::text,
 pm.employee_id,pm.employee_code,pm.fullname,lead.employee_id,lead.employee_code,lead.fullname,
 (SELECT count(*) FROM public.tasks t WHERE t.project_id=p.project_id AND t.status IN('DONE','CLOSED')),
 (SELECT count(*) FROM public.tasks t WHERE t.project_id=p.project_id AND t.status<>'CANCELLED')
 FROM public.projects p JOIN public.employees pm ON pm.employee_id=p.pm_employee_id
 LEFT JOIN public.employees lead ON lead.employee_id=p.technical_lead_employee_id`

func pstScanSummary(row pgx.Row, a pstActor) (pst.Summary, error) {
	var p pst.Summary
	var leadID *int
	var leadCode, leadName *string
	err := row.Scan(&p.ID, &p.Code, &p.Name, &p.StartDate, &p.EndDate, &p.Priority, &p.Status,
		&p.PM.EmployeeID, &p.PM.EmployeeCode, &p.PM.Fullname, &leadID, &leadCode, &leadName, &p.Progress.DoneOrClosed, &p.Progress.TotalEffective)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, pst.ErrNotFound
	}
	if err != nil {
		return p, pstError(err)
	}
	if leadID != nil {
		p.TechnicalLead = &pst.EmployeeLabel{EmployeeID: *leadID, EmployeeCode: *leadCode, Fullname: *leadName}
	}
	if p.Progress.TotalEffective > 0 {
		n := int(100 * p.Progress.DoneOrClosed / p.Progress.TotalEffective)
		p.Progress.Percent = &n
	}
	p.Permissions = pstProjectPermissions(a, pstProject{ID: p.ID, PMID: p.PM.EmployeeID, LeadID: leadID, Status: p.Status})
	return p, nil
}
func pstReadInfo(ctx context.Context, tx pgx.Tx, a pstActor, id int) (pst.Info, error) {
	summary, err := pstScanSummary(tx.QueryRow(ctx, pstSummarySelect+` WHERE p.project_id=$1`, id), a)
	if err != nil {
		return pst.Info{}, err
	}
	p := pst.Info{Summary: summary}
	err = tx.QueryRow(ctx, `SELECT description,note,original_start_date::text,original_end_date::text FROM public.projects WHERE project_id=$1`, id).Scan(&p.Description, &p.Note, &p.OriginalStartDate, &p.OriginalEndDate)
	if err != nil {
		return pst.Info{}, pstError(err)
	}
	return p, nil
}

// List lọc quyền trước count và đọc capability trong cùng snapshot REPEATABLE READ.
func (r *ProjectRepository) List(ctx context.Context, q pst.ListQuery) (out pst.Page, resultErr error) {
	q, err := pst.ValidateList(q)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, pst.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := pstReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	out = pst.Page{Items: []pst.Summary{}, Page: q.Page, PageSize: q.PageSize, CanCreateProject: actor.director}
	filter := ` WHERE ($1 OR p.pm_employee_id=$2 OR p.technical_lead_employee_id=$2)
 AND (strpos(lower(p.project_code),lower($3))>0 OR strpos(lower(p.project_name),lower($3))>0) AND ($4='' OR p.status::text=$4)`
	err = tx.QueryRow(ctx, `SELECT count(*) FROM public.projects p`+filter, actor.director, actor.employeeID, q.Query, q.Status).Scan(&out.Total)
	if err != nil {
		return pst.Page{}, pstError(err)
	}
	rows, err := tx.Query(ctx, pstSummarySelect+filter+` ORDER BY p.project_id LIMIT $5 OFFSET $6`, actor.director, actor.employeeID, q.Query, q.Status, q.PageSize, q.Offset())
	if err != nil {
		return pst.Page{}, pstError(err)
	}
	for rows.Next() {
		item, e := pstScanSummary(rows, actor)
		if e != nil {
			rows.Close()
			return pst.Page{}, e
		}
		out.Items = append(out.Items, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return pst.Page{}, pstError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return pst.Page{}, pstError(err)
	}
	return out, nil
}

// Detail không mở cấu trúc task chỉ từ role Giám đốc.
func (r *ProjectRepository) Detail(ctx context.Context, q pst.DetailQuery) (out pst.Info, resultErr error) {
	if err := pst.ValidateDetail(q); err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, pst.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := pstReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	p, err := pstReadProject(ctx, tx, q.ProjectID, false)
	if err != nil {
		return out, err
	}
	if !pstProjectVisible(actor, p) {
		return out, pst.ErrNotFound
	}
	out, err = pstReadInfo(ctx, tx, actor, p.ID)
	if err != nil {
		return pst.Info{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return pst.Info{}, pstError(err)
	}
	return out, nil
}

const pstCandidateEligibility = `u.status='ACTIVE' AND NOT u.must_change_password AND e.employment_status='ACTIVE'`

// Đóng góp ở task đã kết thúc không còn xung đột với trách nhiệm nghiệm thu mới.
const pstResponsibilityFree = `NOT EXISTS(SELECT 1 FROM public.tasks t WHERE t.project_id=$1 AND t.current_assignee_id=e.employee_id AND t.status NOT IN('DONE','CLOSED','CANCELLED'))
 AND NOT EXISTS(SELECT 1 FROM public.assignments a JOIN public.tasks t ON t.task_id=a.task_id WHERE t.project_id=$1 AND a.employee_id=e.employee_id AND t.status NOT IN('DONE','CLOSED','CANCELLED'))`

// Candidates dùng eligibility tại server, không lấy full profile để lọc phía client.
func (r *ProjectRepository) Candidates(ctx context.Context, q pst.CandidateQuery) (out pst.CandidatePage, resultErr error) {
	q, err := pst.ValidateCandidates(q)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, pst.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := pstReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	if q.ProjectID == 0 {
		if !actor.director {
			return out, pst.ErrForbidden
		}
	} else {
		p, e := pstReadProject(ctx, tx, q.ProjectID, false)
		if e != nil {
			return out, e
		}
		if !pstProjectVisible(actor, p) {
			return out, pst.ErrNotFound
		}
		if p.PMID != actor.employeeID {
			return out, pst.ErrForbidden
		}
		if !pstOpenProject(p.Status) {
			return out, pst.ErrProjectNotEditable
		}
	}
	out = pst.CandidatePage{Items: []pst.Candidate{}, Page: q.Page, PageSize: q.PageSize}
	filter := ` FROM public.employees e JOIN public.users u ON u.user_id=e.user_id
 LEFT JOIN public.positions pos ON pos.position_id=e.position_id LEFT JOIN public.departments dep ON dep.department_id=e.department_id
 LEFT JOIN public.job_levels lvl ON lvl.job_level_id=e.job_level_id WHERE ` + pstCandidateEligibility + `
 AND (strpos(lower(e.employee_code),lower($2))>0 OR strpos(lower(e.fullname),lower($2))>0) AND ($1=0 OR (` + pstResponsibilityFree + `))`
	if err = tx.QueryRow(ctx, `SELECT count(*)`+filter, q.ProjectID, q.Query).Scan(&out.Total); err != nil {
		return pst.CandidatePage{}, pstError(err)
	}
	rows, err := tx.Query(ctx, `SELECT e.employee_id,e.employee_code,e.fullname,pos.position_name,dep.department_name,lvl.job_level_name`+filter+` ORDER BY e.employee_id LIMIT $3 OFFSET $4`, q.ProjectID, q.Query, q.PageSize, q.Offset())
	if err != nil {
		return pst.CandidatePage{}, pstError(err)
	}
	for rows.Next() {
		var c pst.Candidate
		if err = rows.Scan(&c.EmployeeID, &c.EmployeeCode, &c.Fullname, &c.PositionName, &c.DepartmentName, &c.JobLevelName); err != nil {
			rows.Close()
			return pst.CandidatePage{}, pstError(err)
		}
		out.Items = append(out.Items, c)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return pst.CandidatePage{}, pstError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return pst.CandidatePage{}, pstError(err)
	}
	return out, nil
}

// Create ghi project và initial history; người tạo không tự trở thành PM hoặc PTCM.
func (r *ProjectRepository) Create(ctx context.Context, c pst.CreateCommand) (out pst.Info, resultErr error) {
	c, err := pst.ValidateCreate(c)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, pst.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return out, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, participantErr := pstLockParticipants(ctx, tx, c.ActorID, c.PMEmployeeID)
	if participantErr != nil && !errors.Is(participantErr, pst.ErrTargetIneligible) {
		return out, participantErr
	}
	if !actor.director {
		return out, pst.ErrForbidden
	}
	if participantErr != nil {
		return out, participantErr
	}
	var id int
	err = tx.QueryRow(ctx, `INSERT INTO public.projects(project_code,project_name,pm_employee_id,start_date,planned_end_date,original_start_date,original_end_date,priority,status,description,note)
 VALUES($1,$2,$3,$4::date,$5::date,$4::date,$5::date,$6,'PLANNING',$7,$8) RETURNING project_id`, c.Code, c.Name, c.PMEmployeeID, c.StartDate, c.EndDate, c.Priority, c.Description, c.Note).Scan(&id)
	if err != nil {
		return out, pstError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.project_status_history(project_id,actor_id,new_status)VALUES($1,$2,'PLANNING')`, id, c.ActorID)
	if err != nil {
		return out, pstError(err)
	}
	out, err = pstReadInfo(ctx, tx, actor, id)
	if err != nil {
		return pst.Info{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return pst.Info{}, pstCommitError(err)
	}
	return out, nil
}

// Appoint khóa participants trước project, rồi kiểm lại PM/state/before và eligibility.
func (r *ProjectRepository) Appoint(ctx context.Context, c pst.AppointCommand) (out pst.Info, resultErr error) {
	if err := pst.ValidateAppoint(c); err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, pst.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return out, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, participantErr := pstLockParticipants(ctx, tx, c.ActorID, c.EmployeeID)
	if participantErr != nil && !errors.Is(participantErr, pst.ErrTargetIneligible) {
		return out, participantErr
	}
	p, err := pstReadProject(ctx, tx, c.ProjectID, true)
	if err != nil {
		return out, err
	}
	if !pstProjectVisible(actor, p) {
		return out, pst.ErrNotFound
	}
	if p.PMID != actor.employeeID {
		return out, pst.ErrForbidden
	}
	if !pstOpenProject(p.Status) {
		return out, pst.ErrProjectNotEditable
	}
	if participantErr != nil {
		return out, participantErr
	}
	if (p.LeadID == nil) != (c.ExpectedEmployeeID == nil) || (p.LeadID != nil && *p.LeadID != *c.ExpectedEmployeeID) {
		return out, pst.ErrStale
	}
	var free bool
	err = tx.QueryRow(ctx, `SELECT `+pstResponsibilityFree+` FROM public.employees e WHERE e.employee_id=$2`, p.ID, c.EmployeeID).Scan(&free)
	if err != nil {
		return out, pstError(err)
	}
	if !free {
		return out, pst.ErrResponsibilityConflict
	}
	if p.LeadID == nil || *p.LeadID != c.EmployeeID {
		_, err = tx.Exec(ctx, `UPDATE public.projects SET technical_lead_employee_id=$2,updated_at=now() WHERE project_id=$1`, p.ID, c.EmployeeID)
		if err != nil {
			return out, pstError(err)
		}
		before, _ := json.Marshal(map[string]any{"technical_lead_employee_id": p.LeadID})
		after, _ := json.Marshal(map[string]any{"technical_lead_employee_id": c.EmployeeID})
		_, err = tx.Exec(ctx, `INSERT INTO public.audit_events(actor_id,entity_type,entity_id,operation,before_values,after_values)
 VALUES($1,'PROJECT',$2,'PROJECT_TECHNICAL_LEAD_CHANGED',$3::jsonb,$4::jsonb)`, c.ActorID, p.ID, before, after)
		if err != nil {
			return out, pstError(err)
		}
	}
	out, err = pstReadInfo(ctx, tx, actor, p.ID)
	if err != nil {
		return pst.Info{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return pst.Info{}, pstCommitError(err)
	}
	return out, nil
}

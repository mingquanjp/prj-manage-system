package postgres

import (
	"context"
	"errors"
	"time"

	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"github.com/jackc/pgx/v5"
)

// ProjectStructureRepository giữ quyền dự án và đặc tả trong cùng snapshot/transaction.
type ProjectStructureRepository struct {
	db      catalogDB
	timeout time.Duration
}

var _ st.Repository = (*ProjectStructureRepository)(nil)

// NewProjectStructureRepository giới hạn cả thời gian chờ khóa và transaction.
func NewProjectStructureRepository(db catalogDB, timeout time.Duration) (*ProjectStructureRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, ps.ErrValidation
	}
	return &ProjectStructureRepository{db, timeout}, nil
}
func pstStructureAccess(a pstActor, p pstProject, write bool) error {
	isLead := p.LeadID != nil && *p.LeadID == a.employeeID
	if !isLead && p.PMID != a.employeeID {
		return ps.ErrNotFound
	}
	if write {
		if !isLead {
			return ps.ErrForbidden
		}
		if !pstOpenProject(p.Status) {
			return ps.ErrProjectNotEditable
		}
	}
	return nil
}

// Groups đọc quyền, tổng và nhóm trong snapshot REPEATABLE READ.
func (r *ProjectStructureRepository) Groups(ctx context.Context, q st.Query) (result st.GroupPage, resultErr error) {
	q, err := st.ValidateQuery(q, false)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ps.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return result, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	a, err := pstReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return result, err
	}
	p, err := pstReadProject(ctx, tx, q.ProjectID, false)
	if err != nil {
		return result, err
	}
	if err = pstStructureAccess(a, p, false); err != nil {
		return result, err
	}
	result = st.GroupPage{Items: []st.Group{}, Page: q.Page, PageSize: q.PageSize}
	filter := ` FROM public.task_groups WHERE project_id=$1 AND strpos(lower(group_name),lower($2))>0`
	if err = tx.QueryRow(ctx, `SELECT count(*)`+filter, q.ProjectID, q.Search).Scan(&result.Total); err != nil {
		return st.GroupPage{}, pstError(err)
	}
	rows, err := tx.Query(ctx, `SELECT task_group_id,project_id,group_name,description`+filter+` ORDER BY task_group_id LIMIT $3 OFFSET $4`, q.ProjectID, q.Search, q.PageSize, q.Offset())
	if err != nil {
		return st.GroupPage{}, pstError(err)
	}
	for rows.Next() {
		var g st.Group
		if err = rows.Scan(&g.ID, &g.ProjectID, &g.Name, &g.Description); err != nil {
			rows.Close()
			return st.GroupPage{}, pstError(err)
		}
		result.Items = append(result.Items, g)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return st.GroupPage{}, pstError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return st.GroupPage{}, pstError(err)
	}
	return result, nil
}

const structureTaskColumns = `t.task_id,t.project_id,t.task_group_id,g.group_name,t.task_code,t.task_name,t.estimate_hours::text,t.priority::text,t.status::text,t.planned_start_date::text,t.planned_end_date::text,(t.first_assigned_at IS NOT NULL OR EXISTS(SELECT 1 FROM public.assignments a WHERE a.task_id=t.task_id))`

// Tasks giữ count và danh sách sau lọc quyền/trạng thái trong cùng snapshot.
func (r *ProjectStructureRepository) Tasks(ctx context.Context, q st.Query) (result st.TaskPage, resultErr error) {
	q, err := st.ValidateQuery(q, false)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ps.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return result, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	a, err := pstReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return result, err
	}
	p, err := pstReadProject(ctx, tx, q.ProjectID, false)
	if err != nil {
		return result, err
	}
	if err = pstStructureAccess(a, p, false); err != nil {
		return result, err
	}
	if q.GroupID != 0 {
		var exists bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.task_groups WHERE task_group_id=$1 AND project_id=$2)`, q.GroupID, q.ProjectID).Scan(&exists)
		if err != nil {
			return result, pstError(err)
		}
		if !exists {
			return result, ps.ErrNotFound
		}
	}
	result = st.TaskPage{Items: []st.TaskSummary{}, Page: q.Page, PageSize: q.PageSize}
	filter := ` FROM public.tasks t JOIN public.task_groups g ON g.task_group_id=t.task_group_id WHERE t.project_id=$1 AND ($2=0 OR t.task_group_id=$2) AND ($4='' OR t.status::text=$4) AND (strpos(lower(t.task_code),lower($3))>0 OR strpos(lower(t.task_name),lower($3))>0)`
	if err = tx.QueryRow(ctx, `SELECT count(*)`+filter, q.ProjectID, q.GroupID, q.Search, q.Status).Scan(&result.Total); err != nil {
		return st.TaskPage{}, pstError(err)
	}
	rows, err := tx.Query(ctx, `SELECT `+structureTaskColumns+filter+` ORDER BY t.task_id LIMIT $5 OFFSET $6`, q.ProjectID, q.GroupID, q.Search, q.Status, q.PageSize, q.Offset())
	if err != nil {
		return st.TaskPage{}, pstError(err)
	}
	for rows.Next() {
		var t st.TaskSummary
		if err = rows.Scan(&t.ID, &t.ProjectID, &t.GroupID, &t.GroupName, &t.Code, &t.Name, &t.Estimate, &t.Priority, &t.Status, &t.StartDate, &t.EndDate, &t.SpecFrozen); err != nil {
			rows.Close()
			return st.TaskPage{}, pstError(err)
		}
		result.Items = append(result.Items, t)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return st.TaskPage{}, pstError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return st.TaskPage{}, pstError(err)
	}
	return result, nil
}
func pstReadStructureTask(ctx context.Context, tx pgx.Tx, id, projectID int) (st.TaskDetail, error) {
	var t st.TaskDetail
	err := tx.QueryRow(ctx, `SELECT `+structureTaskColumns+`,t.description,t.acceptance_criteria,t.original_start_date::text,t.original_end_date::text,t.first_assigned_at FROM public.tasks t JOIN public.task_groups g ON g.task_group_id=t.task_group_id WHERE t.task_id=$1 AND t.project_id=$2`, id, projectID).Scan(&t.ID, &t.ProjectID, &t.GroupID, &t.GroupName, &t.Code, &t.Name, &t.Estimate, &t.Priority, &t.Status, &t.StartDate, &t.EndDate, &t.SpecFrozen, &t.Description, &t.Criteria, &t.OriginalStartDate, &t.OriginalEndDate, &t.FirstAssignedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ps.ErrNotFound
	}
	if err != nil {
		return t, pstError(err)
	}
	t.Requirements = []st.Requirement{}
	rows, err := tx.Query(ctx, `SELECT r.task_req_id,r.skill_id,s.skill_name,s.category_id,c.category_name,r.required_level::text,r.weight,r.is_mandatory FROM public.task_requirements r JOIN public.skills s ON s.skill_id=r.skill_id JOIN public.skill_categories c ON c.category_id=s.category_id WHERE r.task_id=$1 ORDER BY r.skill_id`, id)
	if err != nil {
		return t, pstError(err)
	}
	for rows.Next() {
		var v st.Requirement
		if err = rows.Scan(&v.ID, &v.SkillID, &v.SkillName, &v.CategoryID, &v.CategoryName, &v.Level, &v.Weight, &v.Mandatory); err != nil {
			rows.Close()
			return t, pstError(err)
		}
		t.Requirements = append(t.Requirements, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return t, pstError(err)
	}
	return t, nil
}

// Task tìm dự án từ ID rồi đọc đặc tả cùng quyền hiện hành.
func (r *ProjectStructureRepository) Task(ctx context.Context, q st.Query) (result st.TaskDetail, resultErr error) {
	q, err := st.ValidateQuery(q, true)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ps.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return result, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	a, err := pstReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return result, err
	}
	q.ProjectID, err = pstStructureProjectID(ctx, tx, q.ID, q.ProjectID, true)
	if err != nil {
		return result, err
	}
	p, err := pstReadProject(ctx, tx, q.ProjectID, false)
	if err != nil {
		return result, err
	}
	if err = pstStructureAccess(a, p, false); err != nil {
		return result, err
	}
	result, err = pstReadStructureTask(ctx, tx, q.ID, q.ProjectID)
	if err != nil {
		return st.TaskDetail{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return st.TaskDetail{}, pstError(err)
	}
	return result, nil
}

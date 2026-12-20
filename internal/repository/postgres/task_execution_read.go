package postgres

import (
	"context"
	"time"

	te "ai-staffing/internal/service/taskexecution"

	"github.com/jackc/pgx/v5"
)

// TaskExecutionReadRepository chỉ trả phần dữ liệu thuộc lượt giao được phép đọc.
type TaskExecutionReadRepository struct {
	db      catalogDB
	timeout time.Duration
}

// NewTaskExecutionReadRepository giới hạn thời gian chờ và đọc snapshot.
func NewTaskExecutionReadRepository(db catalogDB, timeout time.Duration) (*TaskExecutionReadRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, te.ErrValidation
	}
	return &TaskExecutionReadRepository{db, timeout}, nil
}

// Execution lấy người giao từ assignment lưu sẵn, độc lập PTCM hiện hành.
func (r *TaskExecutionReadRepository) Execution(ctx context.Context, q te.OwnTaskQuery) (out te.Execution, resultErr error) {
	if !te.ValidID(q.ActorID) {
		return out, te.ErrUnauthenticated
	}
	if !te.ValidID(q.TaskID) {
		return out, te.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := texReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	var assignedBy int
	var lead *int
	err = tx.QueryRow(ctx, `SELECT t.task_id,t.task_code,t.task_name,p.project_id,p.project_code,p.project_name,p.status::text,t.status::text,a.assignment_id,a.assigned_at,a.assigned_by_employee_id,p.technical_lead_employee_id,
 (SELECT history_id FROM public.task_status_history h WHERE h.task_id=t.task_id ORDER BY occurred_at DESC,history_id DESC LIMIT 1)
 FROM public.tasks t JOIN public.projects p ON p.project_id=t.project_id JOIN public.assignments a ON a.task_id=t.task_id AND a.employee_id=t.current_assignee_id AND a.ended_at IS NULL WHERE t.task_id=$1 AND a.employee_id=$2`, q.TaskID, actor.employeeID).Scan(&out.Task.TaskID, &out.Task.TaskCode, &out.Task.TaskName, &out.Task.ProjectID, &out.Task.ProjectCode, &out.Task.ProjectName, &out.Task.ProjectStatus, &out.Task.TaskStatus, &out.AssignmentID, &out.AssignedAt, &assignedBy, &lead, &out.LastStatusHistoryID)
	if err != nil {
		return te.Execution{}, texError(err)
	}
	out.Spec, err = texReadSpec(ctx, tx, q.TaskID)
	if err != nil {
		return te.Execution{}, err
	}
	out.AssignedBy, err = texPerson(ctx, tx, assignedBy)
	if err != nil {
		return te.Execution{}, err
	}
	out.AllowedActions = []string{}
	if out.Task.ProjectStatus == "IN_PROGRESS" && (lead == nil || *lead != actor.employeeID) {
		switch out.Task.TaskStatus {
		case "ASSIGNED":
			out.AllowedActions = []string{"START"}
		case "IN_PROGRESS":
			out.AllowedActions = []string{"PAUSE", "SUBMIT"}
		case "PAUSED":
			out.AllowedActions = []string{"RESUME"}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return te.Execution{}, texError(err)
	}
	return out, nil
}

const texContributionFrom = ` FROM public.assignments a JOIN public.tasks t ON t.task_id=a.task_id JOIN public.projects p ON p.project_id=t.project_id`
const texContributionColumns = `a.assignment_id,t.task_id,t.task_code,t.task_name,p.project_id,p.project_code,p.project_name,a.assigned_at,a.ended_at,a.end_reason`

func texScanContribution(row pgx.Row) (v te.ContributionRow, err error) {
	err = row.Scan(&v.AssignmentID, &v.TaskID, &v.TaskCode, &v.TaskName, &v.ProjectID, &v.ProjectCode, &v.ProjectName, &v.AssignedAt, &v.EndedAt, &v.EndReason)
	return v, texError(err)
}

// ListContributions đếm và lấy trang sau kiểm actor trong cùng REPEATABLE READ.
func (r *TaskExecutionReadRepository) ListContributions(ctx context.Context, q te.ContributionQuery) (out te.ContributionPage, resultErr error) {
	q, err := te.NormalizeContributionQuery(q)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := texReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	out = te.ContributionPage{Items: []te.ContributionRow{}, Page: q.Page, PageSize: q.PageSize}
	filter := ` WHERE a.employee_id=$1 AND a.ended_at IS NOT NULL AND ($2=0 OR t.task_id=$2) AND ($3=0 OR p.project_id=$3)`
	args := []any{actor.employeeID, q.TaskID, q.ProjectID}
	if err = tx.QueryRow(ctx, `SELECT count(*)`+texContributionFrom+filter, args...).Scan(&out.Total); err != nil {
		return te.ContributionPage{}, texError(err)
	}
	args = append(args, q.PageSize, q.Offset())
	rows, err := tx.Query(ctx, `SELECT `+texContributionColumns+texContributionFrom+filter+` ORDER BY a.ended_at DESC,a.assignment_id DESC LIMIT $4 OFFSET $5`, args...)
	if err != nil {
		return te.ContributionPage{}, texError(err)
	}
	for rows.Next() {
		v, e := texScanContribution(rows)
		if e != nil {
			rows.Close()
			return te.ContributionPage{}, e
		}
		out.Items = append(out.Items, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return te.ContributionPage{}, texError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return te.ContributionPage{}, texError(err)
	}
	return out, nil
}

// Contribution chỉ đọc lượt đã kết thúc thuộc chính chủ, không suy quyền từ role.
func (r *TaskExecutionReadRepository) Contribution(ctx context.Context, q te.ContributionDetailQuery) (out te.ContributionDetail, resultErr error) {
	if !te.ValidID(q.ActorID) {
		return out, te.ErrUnauthenticated
	}
	if !te.ValidID(q.AssignmentID) {
		return out, te.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := texReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	out.Contribution, err = texScanContribution(tx.QueryRow(ctx, `SELECT `+texContributionColumns+texContributionFrom+` WHERE a.assignment_id=$1 AND a.employee_id=$2 AND a.ended_at IS NOT NULL`, q.AssignmentID, actor.employeeID))
	if err != nil {
		return te.ContributionDetail{}, err
	}
	var assignedBy, endedBy int
	if err = tx.QueryRow(ctx, `SELECT a.assigned_by_employee_id,e.employee_id FROM public.assignments a JOIN public.employees e ON e.user_id=a.ended_by WHERE a.assignment_id=$1`, q.AssignmentID).Scan(&assignedBy, &endedBy); err != nil {
		return te.ContributionDetail{}, texError(err)
	}
	out.Spec, err = texReadSpec(ctx, tx, out.Contribution.TaskID)
	if err != nil {
		return te.ContributionDetail{}, err
	}
	out.AssignedBy, err = texPerson(ctx, tx, assignedBy)
	if err != nil {
		return te.ContributionDetail{}, err
	}
	out.EndedBy, err = texPerson(ctx, tx, endedBy)
	if err != nil {
		return te.ContributionDetail{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return te.ContributionDetail{}, texError(err)
	}
	return out, nil
}

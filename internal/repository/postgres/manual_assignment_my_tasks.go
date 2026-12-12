package postgres

import (
	"context"
	"errors"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	"github.com/jackc/pgx/v5"
)

// MyTasksRepository đọc lượt giao mở và quyền chính chủ trong một snapshot.
type MyTasksRepository struct {
	db      catalogDB
	timeout time.Duration
}

var _ ma.MyTasksRepository = (*MyTasksRepository)(nil)

// NewMyTasksRepository giới hạn cả thời gian chờ kết nối và đọc dữ liệu.
func NewMyTasksRepository(db catalogDB, timeout time.Duration) (*MyTasksRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, ma.ErrValidation
	}
	return &MyTasksRepository{db: db, timeout: timeout}, nil
}

const masOwnTaskFrom = ` FROM public.tasks t JOIN public.projects p ON p.project_id=t.project_id
 JOIN public.assignments a ON a.task_id=t.task_id AND a.ended_at IS NULL AND a.employee_id=t.current_assignee_id`
const masOwnTaskColumns = `t.task_id,t.task_code,t.task_name,p.project_id,p.project_code,p.project_name,p.status::text,t.status::text,a.assignment_id,a.assigned_at`

func masScanOwnTask(row pgx.Row) (ma.TaskSummary, error) {
	var v ma.TaskSummary
	err := row.Scan(&v.TaskID, &v.TaskCode, &v.TaskName, &v.ProjectID, &v.ProjectCode, &v.ProjectName, &v.ProjectStatus, &v.TaskStatus, &v.AssignmentID, &v.AssignedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, ma.ErrNotFound
	}
	return v, masError(err)
}

// ListMyTasks không suy quyền từ role hoặc trách nhiệm quản lý dự án.
func (r *MyTasksRepository) ListMyTasks(ctx context.Context, q ma.MyTaskQuery) (out ma.MyTaskPage, resultErr error) {
	q, err := ma.NormalizeMyTaskQuery(q)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := masReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	out = ma.MyTaskPage{Items: []ma.TaskSummary{}, Page: q.Page, PageSize: q.PageSize}
	filter := ` WHERE a.employee_id=$1 AND ($2=0 OR p.project_id=$2) AND ($3='' OR t.status::text=$3)
 AND (strpos(lower(t.task_code),lower($4))>0 OR strpos(lower(t.task_name),lower($4))>0)`
	args := []any{actor.employeeID, q.ProjectID, q.Status, q.Search}
	if err = tx.QueryRow(ctx, `SELECT count(*)`+masOwnTaskFrom+filter, args...).Scan(&out.Total); err != nil {
		return ma.MyTaskPage{}, masError(err)
	}
	args = append(args, q.PageSize, q.Offset())
	rows, err := tx.Query(ctx, `SELECT `+masOwnTaskColumns+masOwnTaskFrom+filter+` ORDER BY t.task_id LIMIT $5 OFFSET $6`, args...)
	if err != nil {
		return ma.MyTaskPage{}, masError(err)
	}
	for rows.Next() {
		v, e := masScanOwnTask(rows)
		if e != nil {
			rows.Close()
			return ma.MyTaskPage{}, e
		}
		out.Items = append(out.Items, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return ma.MyTaskPage{}, masError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.MyTaskPage{}, masError(err)
	}
	return out, nil
}

// MyTask kiểm lượt giao trước khi đọc đặc tả; quyền này không mở task khác trong project.
func (r *MyTasksRepository) MyTask(ctx context.Context, q ma.OwnTaskQuery) (out ma.MyTaskDetail, resultErr error) {
	if !ma.ValidID(q.ActorID) {
		return out, ma.ErrUnauthenticated
	}
	if !ma.ValidID(q.TaskID) {
		return out, ma.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := masReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return out, err
	}
	out.Summary, err = masScanOwnTask(tx.QueryRow(ctx, `SELECT `+masOwnTaskColumns+masOwnTaskFrom+` WHERE a.employee_id=$1 AND t.task_id=$2`, actor.employeeID, q.TaskID))
	if err != nil {
		return ma.MyTaskDetail{}, err
	}
	out.Spec, _, err = masReadTaskState(ctx, tx, out.Summary.ProjectID, q.TaskID)
	if err != nil {
		return ma.MyTaskDetail{}, err
	}
	// Người giao được đọc theo employee lịch sử của assignment, độc lập danh tính tài khoản hiện hành.
	out.AssignedBy, err = masScanPerson(tx.QueryRow(ctx, `SELECT `+masPersonColumns+` FROM public.employees e
 LEFT JOIN public.departments dep ON dep.department_id=e.department_id
 LEFT JOIN public.positions pos ON pos.position_id=e.position_id
 LEFT JOIN public.job_levels lvl ON lvl.job_level_id=e.job_level_id
 JOIN public.assignments a ON a.assigned_by_employee_id=e.employee_id WHERE a.assignment_id=$1`, out.Summary.AssignmentID))
	if err != nil {
		return ma.MyTaskDetail{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.MyTaskDetail{}, masError(err)
	}
	return out, nil
}

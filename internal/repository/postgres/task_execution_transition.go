package postgres

import (
	"context"
	"time"

	te "ai-staffing/internal/service/taskexecution"

	"github.com/jackc/pgx/v5"
)

// TaskExecutionTransitionRepository giới hạn toàn transaction, gồm cả chờ khóa.
type TaskExecutionTransitionRepository struct {
	db      catalogDB
	timeout time.Duration
}

// NewTaskExecutionTransitionRepository dùng timeout cho cả chờ khóa và ghi dữ liệu.
func NewTaskExecutionTransitionRepository(db catalogDB, timeout time.Duration) (*TaskExecutionTransitionRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, te.ErrValidation
	}
	return &TaskExecutionTransitionRepository{db, timeout}, nil
}

// Transition kiểm project rồi bản đã đọc trước trạng thái nguồn, bảo vệ cả ABA.
func (r *TaskExecutionTransitionRepository) Transition(ctx context.Context, in te.TransitionInput, action string) (out te.TransitionResult, resultErr error) {
	in, err := te.NormalizeTransition(in, action)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return out, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := texLockActor(ctx, tx, in.ActorID)
	if err != nil {
		return out, err
	}
	var projectID int
	if err = tx.QueryRow(ctx, `SELECT project_id FROM public.tasks WHERE task_id=$1`, in.TaskID).Scan(&projectID); err != nil {
		return out, texError(err)
	}
	var projectStatus string
	var lead *int
	if err = tx.QueryRow(ctx, `SELECT status::text,technical_lead_employee_id FROM public.projects WHERE project_id=$1 FOR UPDATE`, projectID).Scan(&projectStatus, &lead); err != nil {
		return out, texError(err)
	}
	var status string
	var current *int
	var actualProject int
	if err = tx.QueryRow(ctx, `SELECT project_id,status::text,current_assignee_id FROM public.tasks WHERE task_id=$1 FOR UPDATE`, in.TaskID).Scan(&actualProject, &status, &current); err != nil {
		return out, texError(err)
	}
	if actualProject != projectID {
		return out, te.ErrReferenceConflict
	}
	if current == nil || *current != actor.employeeID {
		return out, te.ErrNotFound
	}
	if lead != nil && *lead == actor.employeeID {
		return out, te.ErrForbidden
	}
	if projectStatus != "IN_PROGRESS" {
		return out, te.ErrInvalidProjectState
	}
	var assignmentID int
	if err = tx.QueryRow(ctx, `SELECT assignment_id FROM public.assignments WHERE task_id=$1 AND employee_id=$2 AND ended_at IS NULL FOR UPDATE`, in.TaskID, actor.employeeID).Scan(&assignmentID); err != nil {
		return out, texError(err)
	}
	var historyID int
	if err = tx.QueryRow(ctx, `SELECT history_id FROM public.task_status_history WHERE task_id=$1 ORDER BY occurred_at DESC,history_id DESC LIMIT 1`, in.TaskID).Scan(&historyID); err != nil {
		return out, texError(err)
	}
	if assignmentID != in.ExpectedAssignmentID || historyID != in.ExpectedStatusHistoryID {
		return out, te.ErrStaleTask
	}
	source, target := "", ""
	switch action {
	case "START":
		source = "ASSIGNED"
		target = "IN_PROGRESS"
	case "PAUSE":
		source = "IN_PROGRESS"
		target = "PAUSED"
	case "RESUME":
		source = "PAUSED"
		target = "IN_PROGRESS"
	}
	if status != source {
		return out, te.ErrInvalidTaskState
	}
	out.TaskID = in.TaskID
	out.AssignmentID = assignmentID
	out.TaskStatus = target
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&out.OccurredAt); err != nil {
		return te.TransitionResult{}, texError(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE public.tasks SET status=$2::task_status WHERE task_id=$1`, in.TaskID, target); err != nil {
		return te.TransitionResult{}, texError(err)
	}
	var reason *string
	if action == "PAUSE" {
		reason = &in.Reason
	}
	err = tx.QueryRow(ctx, `INSERT INTO public.task_status_history(task_id,actor_id,old_status,new_status,reason,occurred_at) VALUES($1,$2,$3::task_status,$4::task_status,$5,$6) RETURNING history_id`, in.TaskID, in.ActorID, source, target, reason, out.OccurredAt).Scan(&out.StatusHistoryID)
	if err != nil {
		return te.TransitionResult{}, texError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return te.TransitionResult{}, texCommitError(err)
	}
	return out, nil
}

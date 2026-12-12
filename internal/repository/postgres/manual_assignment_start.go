package postgres

import (
	"context"
	"errors"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	"github.com/jackc/pgx/v5"
)

// ManualAssignmentStartRepository cập nhật dự án và lịch sử cùng giao dịch.
type ManualAssignmentStartRepository struct {
	db      catalogDB
	timeout time.Duration
}

var _ ma.StartRepository = (*ManualAssignmentStartRepository)(nil)

// NewManualAssignmentStartRepository giới hạn cả thời gian đợi khóa và thực hiện Start.
func NewManualAssignmentStartRepository(db catalogDB, timeout time.Duration) (*ManualAssignmentStartRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, ma.ErrValidation
	}
	return &ManualAssignmentStartRepository{db: db, timeout: timeout}, nil
}

// Start kiểm PM sau khóa actor/project; ASSIGNED chỉ hợp lệ khi có lượt giao mở khớp người nhận.
func (r *ManualAssignmentStartRepository) Start(ctx context.Context, in ma.StartInput) (result ma.StartResult, resultErr error) {
	if err := ma.ValidateStartInput(in); err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, _, err := masLockParticipants(ctx, tx, ma.ConfirmInput{ActorID: in.ActorID})
	if err != nil {
		return result, err
	}
	project, err := masReadProject(ctx, tx, in.ProjectID, true)
	if err != nil {
		return result, err
	}
	if project.PMID != actor.employeeID {
		if actor.director || (project.LeadID != nil && *project.LeadID == actor.employeeID) {
			return result, ma.ErrForbidden
		}
		return result, ma.ErrNotFound
	}
	if project.Status == "IN_PROGRESS" {
		return result, ma.ErrProjectAlreadyStarted
	}
	if project.Status != "PLANNING" {
		return result, ma.ErrProjectNotEditable
	}
	var taskID int
	// Chỉ khóa task chứng minh điều kiện; không cần khóa toàn bộ công việc của dự án.
	err = tx.QueryRow(ctx, `SELECT t.task_id FROM public.tasks t
 JOIN public.assignments a ON a.task_id=t.task_id AND a.employee_id=t.current_assignee_id AND a.ended_at IS NULL
 WHERE t.project_id=$1 AND t.status='ASSIGNED' ORDER BY t.task_id LIMIT 1 FOR UPDATE OF t`, in.ProjectID).Scan(&taskID)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, ma.ErrNoAssignedTasks
	}
	if err != nil {
		return result, masError(err)
	}
	var at time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
		return result, masError(err)
	}
	tag, err := tx.Exec(ctx, `UPDATE public.projects SET status='IN_PROGRESS' WHERE project_id=$1 AND status='PLANNING'`, in.ProjectID)
	if err != nil {
		return result, masError(err)
	}
	if tag.RowsAffected() != 1 {
		return result, ma.ErrPersistence
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.project_status_history(project_id,actor_id,old_status,new_status,occurred_at) VALUES($1,$2,'PLANNING','IN_PROGRESS',$3)`, in.ProjectID, in.ActorID, at)
	if err != nil {
		return result, masError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return result, masCommitError(err)
	}
	return ma.StartResult{ProjectID: in.ProjectID, Status: "IN_PROGRESS", StartedAt: at}, nil
}

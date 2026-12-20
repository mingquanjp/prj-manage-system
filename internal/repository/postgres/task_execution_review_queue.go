package postgres

import (
	"context"
	"errors"
	"time"

	te "ai-staffing/internal/service/taskexecution"
	"github.com/jackc/pgx/v5"
)

// TaskReviewQueueRepository đọc trực tiếp tập lần nộp đang chờ của PTCM.
type TaskReviewQueueRepository struct {
	db      catalogDB
	timeout time.Duration
}

// NewTaskReviewQueueRepository giới hạn cả thời gian chờ và đọc snapshot.
func NewTaskReviewQueueRepository(db catalogDB, timeout time.Duration) (*TaskReviewQueueRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, te.ErrValidation
	}
	return &TaskReviewQueueRepository{db, timeout}, nil
}

var _ te.ReviewQueueRepository = (*TaskReviewQueueRepository)(nil)

// ListReviews kiểm quyền trước trạng thái dự án; count và trang cùng REPEATABLE READ.
func (r *TaskReviewQueueRepository) ListReviews(ctx context.Context, q te.ReviewQueueQuery) (out te.ReviewQueuePage, resultErr error) {
	q, err := te.NormalizeReviewQueueQuery(q)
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
	var status string
	var lead *int
	err = tx.QueryRow(ctx, `SELECT status::text,technical_lead_employee_id FROM projects WHERE project_id=$1`, q.ProjectID).Scan(&status, &lead)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, te.ErrNotFound
	}
	if err != nil {
		return out, texError(err)
	}
	if lead == nil || *lead != actor.employeeID {
		return out, te.ErrNotFound
	}
	if status != "IN_PROGRESS" {
		return out, te.ErrInvalidProjectState
	}
	filter := ` FROM task_submissions s JOIN tasks t ON t.task_id=s.task_id JOIN assignments a ON a.assignment_id=s.assignment_id JOIN employees e ON e.employee_id=s.employee_id
 WHERE t.project_id=$1 AND t.status='PENDING_REVIEW' AND s.review_result IS NULL AND a.ended_at IS NULL AND a.task_id=t.task_id AND a.employee_id=t.current_assignee_id
 AND ($2::int=0 OR t.task_id=$2) AND (strpos(lower(t.task_code),lower($3))>0 OR strpos(lower(t.task_name),lower($3))>0)`
	if err = tx.QueryRow(ctx, `SELECT count(*)`+filter, q.ProjectID, q.TaskID, q.Query).Scan(&out.Total); err != nil {
		return te.ReviewQueuePage{}, texError(err)
	}
	rows, err := tx.Query(ctx, `SELECT s.submission_id,s.assignment_id,t.task_id,t.task_code,t.task_name,e.employee_id,e.employee_code,e.fullname,s.submitted_at`+filter+` ORDER BY s.submitted_at,s.submission_id LIMIT $4 OFFSET $5`, q.ProjectID, q.TaskID, q.Query, q.PageSize, int64(q.Page-1)*int64(q.PageSize))
	if err != nil {
		return te.ReviewQueuePage{}, texError(err)
	}
	out.Items = []te.ReviewQueueRow{}
	out.Page = q.Page
	out.PageSize = q.PageSize
	for rows.Next() {
		var item te.ReviewQueueRow
		if err = rows.Scan(&item.SubmissionID, &item.AssignmentID, &item.TaskID, &item.TaskCode, &item.TaskName, &item.SubmittedBy.EmployeeID, &item.SubmittedBy.EmployeeCode, &item.SubmittedBy.Fullname, &item.SubmittedAt); err != nil {
			rows.Close()
			return te.ReviewQueuePage{}, texError(err)
		}
		out.Items = append(out.Items, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return te.ReviewQueuePage{}, texError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return te.ReviewQueuePage{}, texError(err)
	}
	return out, nil
}

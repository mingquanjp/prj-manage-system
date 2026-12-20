package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	te "ai-staffing/internal/service/taskexecution"
	"github.com/jackc/pgx/v5"
)

var _ te.SubmissionReadRepository = (*TaskSubmissionRepository)(nil)

func texSubmissionAccess(ctx context.Context, tx pgx.Tx, actor texActor, taskID, assignmentID int) (bool, error) {
	var lead *int
	var projectID int
	err := tx.QueryRow(ctx, `SELECT p.project_id,p.technical_lead_employee_id FROM tasks t JOIN projects p ON p.project_id=t.project_id WHERE t.task_id=$1`, taskID).Scan(&projectID, &lead)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, te.ErrNotFound
	}
	if err != nil {
		return false, texError(err)
	}
	reviewer := lead != nil && *lead == actor.employeeID
	if reviewer && assignmentID == 0 {
		return true, nil
	}
	var own bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM assignments WHERE task_id=$1 AND ($2::int=0 OR assignment_id=$2) AND ($3::boolean OR employee_id=$4))`, taskID, assignmentID, reviewer, actor.employeeID).Scan(&own)
	if err != nil {
		return false, texError(err)
	}
	if !own {
		return false, te.ErrNotFound
	}
	return reviewer, nil
}
func texSubmissionReview(ctx context.Context, tx pgx.Tx, id int) (*te.Review, error) {
	var result *string
	var reviewer *int
	var at *time.Time
	var comment *string
	err := tx.QueryRow(ctx, `SELECT review_result,reviewed_by_employee_id,reviewed_at,review_comment FROM task_submissions WHERE submission_id=$1`, id).Scan(&result, &reviewer, &at, &comment)
	if err != nil {
		return nil, texError(err)
	}
	if result == nil {
		return nil, nil
	}
	if reviewer == nil || at == nil {
		return nil, te.ErrPersistence
	}
	person, err := texPerson(ctx, tx, *reviewer)
	if err != nil {
		return nil, err
	}
	return &te.Review{Result: *result, ReviewedBy: person, ReviewedAt: *at, Comment: comment}, nil
}

// ListSubmissions kiểm quyền, đếm tổng và lấy trang trong cùng REPEATABLE READ.
func (r *TaskSubmissionRepository) ListSubmissions(ctx context.Context, q te.SubmissionQuery) (result te.SubmissionPage, resultErr error) {
	q, err := te.NormalizeSubmissionQuery(q)
	if err != nil {
		return te.SubmissionPage{}, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return te.SubmissionPage{}, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := texReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return te.SubmissionPage{}, err
	}
	reviewer, err := texSubmissionAccess(ctx, tx, actor, q.TaskID, q.AssignmentID)
	if err != nil {
		return te.SubmissionPage{}, err
	}
	filter := ` FROM task_submissions s JOIN assignments a ON a.assignment_id=s.assignment_id LEFT JOIN employees reviewer ON reviewer.employee_id=s.reviewed_by_employee_id WHERE s.task_id=$1 AND ($2::int=0 OR s.assignment_id=$2) AND ($3::boolean OR a.employee_id=$4)`
	if err = tx.QueryRow(ctx, `SELECT count(*)`+filter, q.TaskID, q.AssignmentID, reviewer, actor.employeeID).Scan(&result.Total); err != nil {
		return te.SubmissionPage{}, texError(err)
	}
	rows, err := tx.Query(ctx, `SELECT s.submission_id,s.task_id,s.assignment_id,s.submitted_at,s.review_result,s.reviewed_at,s.review_comment,reviewer.employee_id,reviewer.employee_code,reviewer.fullname`+filter+` ORDER BY s.submitted_at DESC,s.submission_id DESC LIMIT $5 OFFSET $6`, q.TaskID, q.AssignmentID, reviewer, actor.employeeID, q.PageSize, int64(q.Page-1)*int64(q.PageSize))
	if err != nil {
		return te.SubmissionPage{}, texError(err)
	}
	result.Items = []te.SubmissionRow{}
	result.Page = q.Page
	result.PageSize = q.PageSize
	for rows.Next() {
		var item te.SubmissionRow
		var reviewResult, comment, code, fullname *string
		var reviewedAt *time.Time
		var employeeID *int
		if err = rows.Scan(&item.SubmissionID, &item.TaskID, &item.AssignmentID, &item.SubmittedAt, &reviewResult, &reviewedAt, &comment, &employeeID, &code, &fullname); err != nil {
			rows.Close()
			return te.SubmissionPage{}, texError(err)
		}
		if reviewResult != nil {
			if reviewedAt == nil || employeeID == nil || code == nil || fullname == nil {
				rows.Close()
				return te.SubmissionPage{}, te.ErrPersistence
			}
			item.Review = &te.Review{Result: *reviewResult, ReviewedAt: *reviewedAt, Comment: comment, ReviewedBy: te.Person{EmployeeID: *employeeID, EmployeeCode: *code, Fullname: *fullname}}
		}
		result.Items = append(result.Items, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return te.SubmissionPage{}, texError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return te.SubmissionPage{}, texError(err)
	}
	return result, nil
}

// Submission đọc snapshot đã lưu, không dựng lại từ nhật ký hiện hành.
func (r *TaskSubmissionRepository) Submission(ctx context.Context, q te.SubmissionDetailQuery) (result te.SubmissionDetail, resultErr error) {
	if !te.ValidID(q.ActorID) {
		return te.SubmissionDetail{}, te.ErrUnauthenticated
	}
	if !te.ValidID(q.SubmissionID) {
		return te.SubmissionDetail{}, te.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return te.SubmissionDetail{}, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := texReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return te.SubmissionDetail{}, err
	}
	var taskID, employeeID int
	err = tx.QueryRow(ctx, `SELECT task_id,assignment_id,employee_id FROM task_submissions WHERE submission_id=$1`, q.SubmissionID).Scan(&taskID, &result.AssignmentID, &employeeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return te.SubmissionDetail{}, te.ErrNotFound
	}
	if err != nil {
		return te.SubmissionDetail{}, texError(err)
	}
	reviewer, err := texSubmissionAccess(ctx, tx, actor, taskID, result.AssignmentID)
	if err != nil {
		return te.SubmissionDetail{}, err
	}
	var submittedEmployee int
	var links, snapshot []byte
	var open bool
	var assignee *int
	err = tx.QueryRow(ctx, `SELECT s.submission_id,s.submitted_at,s.result_summary,s.evidence_links,s.log_snapshot,e.employee_id,t.task_id,t.task_code,t.task_name,t.project_id,p.project_code,p.project_name,p.status::text,t.status::text,a.ended_at IS NULL,t.current_assignee_id FROM task_submissions s JOIN employees e ON e.user_id=s.submitted_by JOIN assignments a ON a.assignment_id=s.assignment_id JOIN tasks t ON t.task_id=s.task_id JOIN projects p ON p.project_id=t.project_id WHERE s.submission_id=$1`, q.SubmissionID).Scan(&result.SubmissionID, &result.SubmittedAt, &result.ResultSummary, &links, &snapshot, &submittedEmployee, &result.Task.TaskID, &result.Task.TaskCode, &result.Task.TaskName, &result.Task.ProjectID, &result.Task.ProjectCode, &result.Task.ProjectName, &result.Task.ProjectStatus, &result.Task.TaskStatus, &open, &assignee)
	if err != nil {
		return te.SubmissionDetail{}, texError(err)
	}
	if json.Unmarshal(links, &result.EvidenceLinks) != nil || json.Unmarshal(snapshot, &result.LogSnapshot) != nil {
		return te.SubmissionDetail{}, te.ErrPersistence
	}
	result.SubmittedBy, err = texPerson(ctx, tx, submittedEmployee)
	if err != nil {
		return te.SubmissionDetail{}, err
	}
	result.Spec, err = texReadSpec(ctx, tx, taskID)
	if err != nil {
		return te.SubmissionDetail{}, err
	}
	result.Review, err = texSubmissionReview(ctx, tx, q.SubmissionID)
	if err != nil {
		return te.SubmissionDetail{}, err
	}
	var contributed bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM assignments WHERE task_id=$1 AND employee_id=$2)`, taskID, actor.employeeID).Scan(&contributed); err != nil {
		return te.SubmissionDetail{}, texError(err)
	}
	result.CanReview = reviewer && !contributed && result.Review == nil && result.Task.ProjectStatus == "IN_PROGRESS" && result.Task.TaskStatus == "PENDING_REVIEW" && open && assignee != nil && *assignee == employeeID
	if err = tx.Commit(ctx); err != nil {
		return te.SubmissionDetail{}, texError(err)
	}
	return result, nil
}

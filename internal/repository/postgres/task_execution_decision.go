package postgres

import (
	"context"
	"errors"
	"sort"
	"time"

	te "ai-staffing/internal/service/taskexecution"
	"github.com/jackc/pgx/v5"
)

// TaskDecisionRepository giữ kết luận, kết thúc lượt và thông báo trong cùng giao dịch.
type TaskDecisionRepository struct {
	db      catalogDB
	timeout time.Duration
}

// NewTaskDecisionRepository giới hạn cả thời gian chờ khóa và thời gian ghi.
func NewTaskDecisionRepository(db catalogDB, timeout time.Duration) (*TaskDecisionRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, te.ErrValidation
	}
	return &TaskDecisionRepository{db: db, timeout: timeout}, nil
}

var _ te.DecisionRepository = (*TaskDecisionRepository)(nil)

type texDecisionScope struct{ projectID, taskID, assignmentID, employeeID, recipientUser, actorEmployee int }

func texLockDecisionScope(ctx context.Context, tx pgx.Tx, in te.DecisionCommand) (texActor, texDecisionScope, error) {
	var scope texDecisionScope
	err := tx.QueryRow(ctx, `SELECT t.project_id,s.task_id,s.assignment_id,s.employee_id,s.submitted_by FROM task_submissions s JOIN tasks t ON t.task_id=s.task_id WHERE s.submission_id=$1`, in.SubmissionID).Scan(&scope.projectID, &scope.taskID, &scope.assignmentID, &scope.employeeID, &scope.recipientUser)
	if err != nil {
		return texActor{}, scope, texError(err)
	}
	err = tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE user_id=$1`, in.ActorID).Scan(&scope.actorEmployee)
	if errors.Is(err, pgx.ErrNoRows) {
		return texActor{}, scope, te.ErrUnauthenticated
	}
	if err != nil {
		return texActor{}, scope, texError(err)
	}
	// Khóa tập đã đọc theo thứ tự cố định; liên kết đổi phải đối soát thay vì lấy khóa ngược.
	users := []int{in.ActorID}
	if scope.recipientUser != in.ActorID {
		users = append(users, scope.recipientUser)
	}
	sort.Ints(users)
	for _, id := range users {
		var got int
		if err = tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, id).Scan(&got); err != nil {
			return texActor{}, scope, texError(err)
		}
	}
	employees := []int{scope.actorEmployee}
	if scope.employeeID != scope.actorEmployee {
		employees = append(employees, scope.employeeID)
	}
	sort.Ints(employees)
	for _, id := range employees {
		var got int
		if err = tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE employee_id=$1 FOR UPDATE`, id).Scan(&got); err != nil {
			return texActor{}, scope, texError(err)
		}
	}
	actor, err := texReadActor(ctx, tx, in.ActorID)
	if err != nil {
		return actor, scope, err
	}
	if actor.employeeID != scope.actorEmployee {
		return actor, scope, te.ErrReferenceConflict
	}
	return actor, scope, nil
}

// Decide kiểm quyền trước kết luận cũ; không có đường sửa kết luận đã ghi.
func (r *TaskDecisionRepository) Decide(ctx context.Context, in te.DecisionCommand) (out te.DecisionResult, resultErr error) {
	in, err := te.NormalizeDecision(in)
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
	actor, scope, err := texLockDecisionScope(ctx, tx, in)
	if err != nil {
		return out, err
	}
	var projectStatus string
	var lead *int
	if err = tx.QueryRow(ctx, `SELECT status::text,technical_lead_employee_id FROM projects WHERE project_id=$1 FOR UPDATE`, scope.projectID).Scan(&projectStatus, &lead); err != nil {
		return out, texError(err)
	}
	if lead == nil || *lead != actor.employeeID {
		return out, te.ErrNotFound
	}
	var projectID int
	var taskStatus string
	var assignee *int
	if err = tx.QueryRow(ctx, `SELECT project_id,status::text,current_assignee_id FROM tasks WHERE task_id=$1 FOR UPDATE`, scope.taskID).Scan(&projectID, &taskStatus, &assignee); err != nil {
		return out, texError(err)
	}
	if projectID != scope.projectID {
		return out, te.ErrReferenceConflict
	}
	var contributed bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM assignments WHERE task_id=$1 AND employee_id=$2)`, scope.taskID, actor.employeeID).Scan(&contributed); err != nil {
		return out, texError(err)
	}
	if contributed {
		return out, te.ErrForbidden
	}
	var assignmentEmployee int
	var ended *time.Time
	if err = tx.QueryRow(ctx, `SELECT employee_id,ended_at FROM assignments WHERE assignment_id=$1 AND task_id=$2 FOR UPDATE`, scope.assignmentID, scope.taskID).Scan(&assignmentEmployee, &ended); err != nil {
		return out, texError(err)
	}
	var taskID, assignmentID, employeeID, submittedBy int
	var reviewed *string
	if err = tx.QueryRow(ctx, `SELECT task_id,assignment_id,employee_id,submitted_by,review_result FROM task_submissions WHERE submission_id=$1 FOR UPDATE`, in.SubmissionID).Scan(&taskID, &assignmentID, &employeeID, &submittedBy, &reviewed); err != nil {
		return out, texError(err)
	}
	var recipient int
	if err = tx.QueryRow(ctx, `SELECT COALESCE(user_id,0) FROM employees WHERE employee_id=$1`, scope.employeeID).Scan(&recipient); err != nil {
		return out, texError(err)
	}
	if taskID != scope.taskID || assignmentID != scope.assignmentID || employeeID != scope.employeeID || assignmentEmployee != scope.employeeID || submittedBy != scope.recipientUser || recipient != scope.recipientUser {
		return out, te.ErrReferenceConflict
	}
	if reviewed != nil {
		return out, te.ErrAlreadyReviewed
	}
	if projectStatus != "IN_PROGRESS" {
		return out, te.ErrInvalidProjectState
	}
	var latest int
	if err = tx.QueryRow(ctx, `SELECT submission_id FROM task_submissions WHERE task_id=$1 ORDER BY submitted_at DESC,submission_id DESC LIMIT 1`, scope.taskID).Scan(&latest); err != nil {
		return out, texError(err)
	}
	if taskStatus != "PENDING_REVIEW" || ended != nil || assignee == nil || *assignee != scope.employeeID || latest != in.SubmissionID {
		return out, te.ErrStaleSubmission
	}
	var at time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
		return out, texError(err)
	}
	reviewer, err := texPerson(ctx, tx, actor.employeeID)
	if err != nil {
		return out, err
	}
	if _, err = tx.Exec(ctx, `UPDATE task_submissions SET review_result=$2,reviewed_by_employee_id=$3,reviewed_at=$4,review_comment=$5 WHERE submission_id=$1`, in.SubmissionID, in.Result, actor.employeeID, at, in.Comment); err != nil {
		return out, texError(err)
	}
	status, event, message := "IN_PROGRESS", "TASK_CHANGES_REQUESTED", "Kết quả công việc cần chỉnh sửa."
	if in.Result == "ACCEPTED" {
		status, event, message = "DONE", "TASK_ACCEPTED", "Kết quả công việc đã được nghiệm thu."
		if _, err = tx.Exec(ctx, `UPDATE tasks SET status='DONE',accepted_at=$2 WHERE task_id=$1`, scope.taskID, at); err != nil {
			return out, texError(err)
		}
		if _, err = tx.Exec(ctx, `UPDATE assignments SET ended_at=$2,ended_by=$3,end_reason='DONE' WHERE assignment_id=$1`, scope.assignmentID, at, in.ActorID); err != nil {
			return out, texError(err)
		}
	} else {
		if _, err = tx.Exec(ctx, `UPDATE tasks SET status='IN_PROGRESS' WHERE task_id=$1`, scope.taskID); err != nil {
			return out, texError(err)
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status,occurred_at,reason) VALUES($1,$2,'PENDING_REVIEW',$3::task_status,$4,$5)`, scope.taskID, in.ActorID, status, at, in.Comment); err != nil {
		return out, texError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,$2,'TASK_SUBMISSION',$3,$4)`, scope.recipientUser, event, in.SubmissionID, message); err != nil {
		return out, texError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return out, texCommitError(err)
	}
	return te.DecisionResult{SubmissionID: in.SubmissionID, AssignmentID: scope.assignmentID, TaskID: scope.taskID, TaskStatus: status, Review: te.Review{Result: in.Result, ReviewedBy: reviewer, ReviewedAt: at, Comment: in.Comment}}, nil
}

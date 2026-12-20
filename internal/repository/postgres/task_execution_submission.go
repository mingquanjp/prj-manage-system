package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	te "ai-staffing/internal/service/taskexecution"
	"github.com/jackc/pgx/v5"
)

// TaskSubmissionRepository giữ lần nộp và biên nhận trong cùng transaction.
type TaskSubmissionRepository struct {
	db      catalogDB
	timeout time.Duration
}

// NewTaskSubmissionRepository giới hạn cả thời gian chờ khóa và thực hiện transaction.
func NewTaskSubmissionRepository(db catalogDB, timeout time.Duration) (*TaskSubmissionRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, te.ErrValidation
	}
	return &TaskSubmissionRepository{db, timeout}, nil
}

var _ te.SubmissionRepository = (*TaskSubmissionRepository)(nil)

type texSubmitScope struct{ projectID, employeeID, recipientUser, recipientEmployee int }

// Tập khóa được chụp trước; thay đổi liên kết sau đó phải đối soát, không lấy khóa ngược.
func texLockSubmitScope(ctx context.Context, tx pgx.Tx, in te.SubmitInput) (texActor, texSubmitScope, error) {
	var scope texSubmitScope
	err := tx.QueryRow(ctx, `SELECT t.project_id,a.employee_id,COALESCE(p.technical_lead_employee_id,0),COALESCE(e.user_id,0) FROM tasks t JOIN projects p ON p.project_id=t.project_id JOIN assignments a ON a.task_id=t.task_id AND a.assignment_id=$2 LEFT JOIN employees e ON e.employee_id=p.technical_lead_employee_id WHERE t.task_id=$1`, in.TaskID, in.ExpectedAssignmentID).Scan(&scope.projectID, &scope.employeeID, &scope.recipientEmployee, &scope.recipientUser)
	if errors.Is(err, pgx.ErrNoRows) {
		return texActor{}, scope, te.ErrNotFound
	}
	if err != nil {
		return texActor{}, scope, texError(err)
	}
	var actorEmployee int
	if err = tx.QueryRow(ctx, `SELECT employee_id FROM employees WHERE user_id=$1`, in.ActorID).Scan(&actorEmployee); errors.Is(err, pgx.ErrNoRows) {
		return texActor{}, scope, te.ErrUnauthenticated
	}
	if err != nil {
		return texActor{}, scope, texError(err)
	}
	users := []int{in.ActorID}
	if scope.recipientUser > 0 && scope.recipientUser != in.ActorID {
		users = append(users, scope.recipientUser)
	}
	sort.Ints(users)
	for _, id := range users {
		var got int
		if err = tx.QueryRow(ctx, `SELECT user_id FROM users WHERE user_id=$1 FOR UPDATE`, id).Scan(&got); err != nil {
			return texActor{}, scope, texError(err)
		}
	}
	employees := []int{actorEmployee}
	if scope.recipientEmployee > 0 && scope.recipientEmployee != actorEmployee {
		employees = append(employees, scope.recipientEmployee)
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
	if actor.employeeID != actorEmployee {
		return actor, scope, te.ErrReferenceConflict
	}
	if scope.employeeID != actor.employeeID {
		return actor, scope, te.ErrNotFound
	}
	return actor, scope, nil
}
func texReadReceipt(ctx context.Context, tx pgx.Tx, in te.LookupInput, hash *[32]byte) (te.Receipt, bool, error) {
	var stored, ref []byte
	var created, expires time.Time
	err := tx.QueryRow(ctx, `SELECT request_hash,result_reference,created_at,expires_at FROM idempotency_records WHERE actor_id=$1 AND operation=$2 AND idempotency_key=$3 FOR UPDATE`, in.ActorID, te.SubmissionOperation(in.TaskID), in.Key).Scan(&stored, &ref, &created, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return te.Receipt{}, false, nil
	}
	if err != nil {
		return te.Receipt{}, false, texError(err)
	}
	if len(stored) != 32 || !expires.Equal(created.Add(te.ReplayWindow)) {
		return te.Receipt{}, false, te.ErrPersistence
	}
	if hash != nil && !bytes.Equal(stored, hash[:]) {
		return te.Receipt{}, false, te.ErrKeyReused
	}
	var now time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return te.Receipt{}, false, texError(err)
	}
	if !now.Before(expires) {
		return te.Receipt{}, false, te.ErrKeyExpired
	}
	var receipt te.Receipt
	if json.Unmarshal(ref, &receipt) != nil || !te.ValidID(receipt.SubmissionID) || receipt.TaskID != in.TaskID || !te.ValidID(receipt.AssignmentID) || receipt.SubmittedAt.IsZero() || !receipt.SubmittedAt.Equal(created) {
		return te.Receipt{}, false, te.ErrPersistence
	}
	var own bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM task_submissions s JOIN assignments a ON a.assignment_id=s.assignment_id JOIN employees e ON e.employee_id=a.employee_id WHERE s.submission_id=$1 AND s.task_id=$2 AND s.assignment_id=$3 AND s.submitted_by=$4 AND e.user_id=$4 AND s.submitted_at=$5)`, receipt.SubmissionID, in.TaskID, receipt.AssignmentID, in.ActorID, receipt.SubmittedAt).Scan(&own)
	if err != nil {
		return te.Receipt{}, false, texError(err)
	}
	if !own {
		return te.Receipt{}, false, te.ErrPersistence
	}
	return receipt, true, nil
}

// Submit kiểm lại quyền dưới khóa và tra receipt trước trạng thái cho replay hợp lệ.
func (r *TaskSubmissionRepository) Submit(ctx context.Context, cmd te.SubmissionCommand) (result te.SubmitOutcome, resultErr error) {
	normalized, err := te.NormalizeSubmission(cmd.Input)
	if err != nil {
		return result, err
	}
	if normalized.Hash != cmd.Hash {
		return result, te.ErrValidation
	}
	in := normalized.Input
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, scope, err := texLockSubmitScope(ctx, tx, in)
	if err != nil {
		return result, err
	}
	// Quyền trên lượt cũ đủ để replay; trạng thái dự án và recipient chỉ áp cho lần nộp mới.
	receipt, found, err := texReadReceipt(ctx, tx, te.LookupInput{ActorID: in.ActorID, TaskID: in.TaskID, Key: in.Key}, &cmd.Hash)
	if err != nil {
		return result, err
	}
	if found {
		if receipt.AssignmentID != in.ExpectedAssignmentID {
			return result, te.ErrPersistence
		}
		return te.SubmitOutcome{Receipt: receipt, IdempotentReplay: true}, nil
	}
	var projectStatus string
	var lead int
	if err = tx.QueryRow(ctx, `SELECT status::text,COALESCE(technical_lead_employee_id,0) FROM projects WHERE project_id=$1 FOR UPDATE`, scope.projectID).Scan(&projectStatus, &lead); err != nil {
		return result, texError(err)
	}
	var taskStatus string
	var assignee *int
	var projectID int
	if err = tx.QueryRow(ctx, `SELECT project_id,status::text,current_assignee_id FROM tasks WHERE task_id=$1 FOR UPDATE`, in.TaskID).Scan(&projectID, &taskStatus, &assignee); err != nil {
		return result, texError(err)
	}
	var assignmentEmployee int
	var ended *time.Time
	if err = tx.QueryRow(ctx, `SELECT employee_id,ended_at FROM assignments WHERE assignment_id=$1 AND task_id=$2 FOR UPDATE`, in.ExpectedAssignmentID, in.TaskID).Scan(&assignmentEmployee, &ended); err != nil {
		return result, texError(err)
	}
	if projectID != scope.projectID || assignmentEmployee != actor.employeeID {
		return result, te.ErrReferenceConflict
	}
	if lead == actor.employeeID {
		return result, te.ErrForbidden
	}
	if projectStatus != "IN_PROGRESS" {
		return result, te.ErrInvalidProjectState
	}
	var history int
	if err = tx.QueryRow(ctx, `SELECT history_id FROM task_status_history WHERE task_id=$1 ORDER BY occurred_at DESC,history_id DESC LIMIT 1`, in.TaskID).Scan(&history); err != nil {
		return result, texError(err)
	}
	if ended != nil || assignee == nil || *assignee != actor.employeeID || history != in.ExpectedStatusHistoryID {
		return result, te.ErrStaleTask
	}
	if taskStatus != "IN_PROGRESS" {
		return result, te.ErrInvalidTaskState
	}
	var recipient int
	if lead == 0 || lead != scope.recipientEmployee || scope.recipientUser == 0 {
		return result, te.ErrReferenceConflict
	}
	if err = tx.QueryRow(ctx, `SELECT COALESCE(user_id,0) FROM employees WHERE employee_id=$1`, lead).Scan(&recipient); err != nil {
		return result, texError(err)
	}
	if recipient != scope.recipientUser {
		return result, te.ErrReferenceConflict
	}
	rows, err := tx.Query(ctx, `SELECT timelog_id,assignment_id,work_date::text,duration_minutes,description,over_daily_limit_reason FROM work_logs WHERE assignment_id=$1 AND deleted_at IS NULL ORDER BY timelog_id FOR UPDATE`, in.ExpectedAssignmentID)
	if err != nil {
		return result, texError(err)
	}
	logs := []te.LogEntry{}
	for rows.Next() {
		var log te.LogEntry
		if err = rows.Scan(&log.TimelogID, &log.AssignmentID, &log.WorkDate, &log.DurationMinutes, &log.Description, &log.OverDailyLimitReason); err != nil {
			rows.Close()
			return result, texError(err)
		}
		logs = append(logs, log)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return result, texError(err)
	}
	sort.Slice(logs, func(i, j int) bool {
		if logs[i].WorkDate == logs[j].WorkDate {
			return logs[i].TimelogID < logs[j].TimelogID
		}
		return logs[i].WorkDate < logs[j].WorkDate
	})
	snapshot, err := json.Marshal(te.LogSnapshot{SchemaVersion: 2, Logs: logs})
	if err != nil {
		return result, te.ErrPersistence
	}
	links, err := json.Marshal(in.EvidenceLinks)
	if err != nil {
		return result, te.ErrPersistence
	}
	var at time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
		return result, texError(err)
	}
	receipt = te.Receipt{TaskID: in.TaskID, AssignmentID: in.ExpectedAssignmentID, SubmittedAt: at}
	err = tx.QueryRow(ctx, `INSERT INTO task_submissions(assignment_id,task_id,employee_id,submitted_by,submitted_at,result_summary,evidence_links,log_snapshot) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING submission_id`, in.ExpectedAssignmentID, in.TaskID, actor.employeeID, in.ActorID, at, in.ResultSummary, links, snapshot).Scan(&receipt.SubmissionID)
	if err != nil {
		return result, texError(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE tasks SET status='PENDING_REVIEW' WHERE task_id=$1`, in.TaskID); err != nil {
		return result, texError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO task_status_history(task_id,actor_id,old_status,new_status,occurred_at) VALUES($1,$2,'IN_PROGRESS','PENDING_REVIEW',$3)`, in.TaskID, in.ActorID, at); err != nil {
		return result, texError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,'TASK_SUBMITTED','TASK_SUBMISSION',$2,'Có kết quả công việc chờ nghiệm thu.')`, recipient, receipt.SubmissionID); err != nil {
		return result, texError(err)
	}
	ref, err := json.Marshal(receipt)
	if err != nil {
		return result, te.ErrPersistence
	}
	if _, err = tx.Exec(ctx, `INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference,created_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, in.ActorID, te.SubmissionOperation(in.TaskID), in.Key, cmd.Hash[:], ref, at, at.Add(te.ReplayWindow)); err != nil {
		return result, texError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return result, texCommitError(err)
	}
	return te.SubmitOutcome{Receipt: receipt}, nil
}

// Lookup đợi actor lock trước ledger; không tìm thấy vẫn chưa chứng minh submit đã rollback.
func (r *TaskSubmissionRepository) Lookup(ctx context.Context, in te.LookupInput) (result te.Receipt, resultErr error) {
	if !te.ValidID(in.ActorID) {
		return result, te.ErrUnauthenticated
	}
	if !te.ValidID(in.TaskID) || !te.ValidSubmissionKey(in.Key) {
		return result, te.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, te.ErrUnavailable)
	defer cancel()
	defer texDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, texError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := texLockActor(ctx, tx, in.ActorID)
	if err != nil {
		return result, err
	}
	var own bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM assignments WHERE task_id=$1 AND employee_id=$2)`, in.TaskID, actor.employeeID).Scan(&own); err != nil {
		return result, texError(err)
	}
	if !own {
		return result, te.ErrNotFound
	}
	receipt, found, err := texReadReceipt(ctx, tx, in, nil)
	if err != nil {
		return result, err
	}
	if !found {
		return result, te.ErrResultNotFound
	}
	return receipt, nil
}

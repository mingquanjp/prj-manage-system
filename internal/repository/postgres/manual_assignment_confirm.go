package postgres

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	"github.com/jackc/pgx/v5"
)

// ManualAssignmentRepository giữ toàn bộ tác động phân công và ledger trong cùng transaction.
type ManualAssignmentRepository struct {
	db      catalogDB
	timeout time.Duration
}

// NewManualAssignmentRepository yêu cầu thời hạn dương cho mỗi phép ghi hoặc tra kết quả.
func NewManualAssignmentRepository(db catalogDB, timeout time.Duration) (*ManualAssignmentRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, ma.ErrValidation
	}
	return &ManualAssignmentRepository{db: db, timeout: timeout}, nil
}

var _ ma.ConfirmRepository = (*ManualAssignmentRepository)(nil)

type masParticipant struct{ user, employee int }

// Khóa hợp nhất trước project để phối hợp cả batch khác dự án và official chưa có dòng.
func masLockParticipants(ctx context.Context, tx pgx.Tx, in ma.ConfirmInput) (masActor, map[int]int, error) {
	ids := make([]int, 0, len(in.Items))
	for _, item := range in.Items {
		ids = append(ids, item.EmployeeID)
	}
	rows, err := tx.Query(ctx, `SELECT u.user_id,e.employee_id FROM public.users u JOIN public.employees e ON e.user_id=u.user_id WHERE u.user_id=$1 OR e.employee_id=ANY($2::int[]) ORDER BY u.user_id`, in.ActorID, ids)
	if err != nil {
		return masActor{}, nil, masError(err)
	}
	pairs := []masParticipant{}
	actorEmployee := 0
	targets := map[int]int{}
	for rows.Next() {
		var p masParticipant
		if err = rows.Scan(&p.user, &p.employee); err != nil {
			rows.Close()
			return masActor{}, nil, masError(err)
		}
		pairs = append(pairs, p)
		targets[p.employee] = p.user
		if p.user == in.ActorID {
			actorEmployee = p.employee
		}
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return masActor{}, nil, masError(err)
	}
	if actorEmployee == 0 {
		return masActor{}, nil, ma.ErrUnauthenticated
	}
	for _, p := range pairs {
		var id int
		err = tx.QueryRow(ctx, `SELECT user_id FROM public.users WHERE user_id=$1 FOR UPDATE`, p.user).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return masActor{}, nil, masError(err)
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].employee < pairs[j].employee })
	for _, p := range pairs {
		var id int
		err = tx.QueryRow(ctx, `SELECT employee_id FROM public.employees WHERE employee_id=$1 FOR UPDATE`, p.employee).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return masActor{}, nil, masError(err)
		}
	}
	a, err := masReadActor(ctx, tx, in.ActorID)
	if err != nil {
		return a, nil, err
	}
	if a.employeeID != actorEmployee {
		return a, nil, ma.ErrUnauthenticated
	}
	return a, targets, nil
}

func masLockBatchReferences(ctx context.Context, tx pgx.Tx, projectID int, items []ma.DraftItem) error {
	ids := make([]int, 0, len(items))
	for _, v := range items {
		ids = append(ids, v.TaskID)
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.tasks WHERE project_id=$1 AND task_id=ANY($2::int[])`, projectID, ids).Scan(&count); err != nil {
		return masError(err)
	}
	// Không trả lỗi từng dòng khi có task ngoài project đang được phép.
	if count != len(items) {
		return ma.ErrNotFound
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT s.skill_id,s.category_id FROM public.task_requirements r JOIN public.skills s ON s.skill_id=r.skill_id WHERE r.task_id=ANY($1::int[]) ORDER BY s.skill_id`, ids)
	if err != nil {
		return masError(err)
	}
	type catalog struct{ skill, category int }
	catalogs := []catalog{}
	categories := map[int]bool{}
	for rows.Next() {
		var c catalog
		if err = rows.Scan(&c.skill, &c.category); err != nil {
			rows.Close()
			return masError(err)
		}
		catalogs = append(catalogs, c)
		categories[c.category] = true
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return masError(err)
	}
	categoryIDs := make([]int, 0, len(categories))
	for id := range categories {
		categoryIDs = append(categoryIDs, id)
	}
	sort.Ints(categoryIDs)
	for _, id := range categoryIDs {
		var got int
		if err = tx.QueryRow(ctx, `SELECT category_id FROM public.skill_categories WHERE category_id=$1 FOR KEY SHARE`, id).Scan(&got); errors.Is(err, pgx.ErrNoRows) {
			return ma.ErrReferenceConflict
		} else if err != nil {
			return masError(err)
		}
	}
	for _, c := range catalogs {
		var category int
		if err = tx.QueryRow(ctx, `SELECT category_id FROM public.skills WHERE skill_id=$1 FOR KEY SHARE`, c.skill).Scan(&category); errors.Is(err, pgx.ErrNoRows) {
			return ma.ErrReferenceConflict
		} else if err != nil {
			return masError(err)
		}
		if category != c.category {
			return ma.ErrReferenceConflict
		}
	}
	rows, err = tx.Query(ctx, `SELECT DISTINCT task_group_id FROM public.tasks WHERE task_id=ANY($1::int[]) ORDER BY task_group_id`, ids)
	if err != nil {
		return masError(err)
	}
	groups := []int{}
	for rows.Next() {
		var id int
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return masError(err)
		}
		groups = append(groups, id)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return masError(err)
	}
	for _, id := range groups {
		var got int
		if err = tx.QueryRow(ctx, `SELECT task_group_id FROM public.task_groups WHERE task_group_id=$1 AND project_id=$2 FOR UPDATE`, id, projectID).Scan(&got); errors.Is(err, pgx.ErrNoRows) {
			return ma.ErrReferenceConflict
		} else if err != nil {
			return masError(err)
		}
	}
	sort.Ints(ids)
	for _, id := range ids {
		var got int
		if err = tx.QueryRow(ctx, `SELECT task_id FROM public.tasks WHERE task_id=$1 AND project_id=$2 FOR UPDATE`, id, projectID).Scan(&got); errors.Is(err, pgx.ErrNoRows) {
			return ma.ErrNotFound
		} else if err != nil {
			return masError(err)
		}
	}
	rows, err = tx.Query(ctx, `SELECT task_req_id FROM public.task_requirements WHERE task_id=ANY($1::int[]) ORDER BY task_id,skill_id FOR UPDATE`, ids)
	if err != nil {
		return masError(err)
	}
	if _, err = pgx.CollectRows(rows, pgx.RowTo[int]); err != nil {
		return masError(err)
	}
	employees := make([]int, 0, len(items))
	for _, item := range items {
		employees = append(employees, item.EmployeeID)
	}
	skills := make([]int, 0, len(catalogs))
	for _, c := range catalogs {
		skills = append(skills, c.skill)
	}
	rows, err = tx.Query(ctx, `SELECT employee_skill_id FROM public.employee_skills WHERE employee_id=ANY($1::int[]) AND skill_id=ANY($2::int[]) ORDER BY employee_id,skill_id FOR UPDATE`, employees, skills)
	if err != nil {
		return masError(err)
	}
	if _, err = pgx.CollectRows(rows, pgx.RowTo[int]); err != nil {
		return masError(err)
	}
	rows, err = tx.Query(ctx, `SELECT assignment_id FROM public.assignments WHERE task_id=ANY($1::int[]) ORDER BY task_id,assignment_id FOR UPDATE`, ids)
	if err != nil {
		return masError(err)
	}
	if _, err = pgx.CollectRows(rows, pgx.RowTo[int]); err != nil {
		return masError(err)
	}
	return nil
}

func masValidateTarget(ctx context.Context, tx pgx.Tx, employeeID, userID int, p masProject) error {
	if p.LeadID != nil && employeeID == *p.LeadID {
		return ma.ErrTargetIneligible
	}
	var eligible bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.employees e JOIN public.users u ON u.user_id=e.user_id WHERE e.employee_id=$1 AND u.user_id=$2 AND e.employment_status='ACTIVE' AND u.status='ACTIVE' AND NOT u.must_change_password)`, employeeID, userID).Scan(&eligible)
	if err != nil {
		return masError(err)
	}
	if !eligible {
		return ma.ErrTargetIneligible
	}
	return nil
}
func masItemError(index int, item ma.DraftItem, err error) error {
	code := "INTERNAL_ERROR"
	switch err {
	case ma.ErrTaskAlreadyAssigned:
		code = "TASK_ALREADY_ASSIGNED"
	case ma.ErrTaskNotAssignable:
		code = "TASK_NOT_ASSIGNABLE"
	case ma.ErrSpecFrozen:
		code = "SPEC_FROZEN"
	case ma.ErrTargetIneligible:
		code = "TARGET_INELIGIBLE"
	case ma.ErrStale:
		code = "STALE_DATA"
	case ma.ErrOverrideRequired:
		code = "OVERRIDE_REASON_REQUIRED"
	}
	return &ma.BatchError{Cause: err, Items: []ma.ErrorItem{{Index: index, TaskID: item.TaskID, Code: code}}}
}

// Confirm kiểm lại dữ liệu dưới khóa; replay chỉ yêu cầu actor còn quyền hiện hành.
func (r *ManualAssignmentRepository) Confirm(ctx context.Context, cmd ma.ConfirmCommand) (result ma.BatchResult, resultErr error) {
	prepared, err := ma.PrepareConfirm(cmd.Input)
	if err != nil {
		return result, err
	}
	if prepared.Hash != cmd.Hash {
		return result, ma.ErrValidation
	}
	cmd = prepared
	in := cmd.Input
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	if _, err = masReadActor(ctx, tx, in.ActorID); err != nil {
		return result, err
	}
	snapshot, err := masReadProject(ctx, tx, in.ProjectID, false)
	if err != nil {
		return result, err
	}
	actor, targets, err := masLockParticipants(ctx, tx, in)
	if err != nil {
		return result, err
	}
	p, err := masReadProject(ctx, tx, in.ProjectID, true)
	if err != nil {
		return result, err
	}
	if err = masRequireLead(actor, p); err != nil {
		return result, err
	}
	replay, found, err := masReadResult(ctx, tx, in.ActorID, in.ProjectID, in.Key, &cmd.Hash)
	if err != nil {
		return result, err
	}
	if found {
		if len(replay.Items) != len(in.Items) {
			return result, ma.ErrPersistence
		}
		requested := map[int]int{}
		for _, v := range in.Items {
			requested[v.TaskID] = v.EmployeeID
		}
		for _, v := range replay.Items {
			if requested[v.TaskID] != v.EmployeeID {
				return result, ma.ErrPersistence
			}
		}
		if err = tx.Commit(ctx); err != nil {
			return ma.BatchResult{}, masCommitError(err)
		}
		return replay, nil
	}
	if snapshot.PMID != p.PMID || !reflect.DeepEqual(snapshot.LeadID, p.LeadID) {
		return result, ma.ErrReferenceConflict
	}
	if !pstOpenProject(p.Status) {
		return result, ma.ErrProjectNotEditable
	}
	if err = masLockBatchReferences(ctx, tx, in.ProjectID, in.Items); err != nil {
		return result, err
	}
	for i, item := range in.Items {
		if err = masValidateTarget(ctx, tx, item.EmployeeID, targets[item.EmployeeID], p); err != nil {
			if errors.Is(err, ma.ErrTargetIneligible) {
				return result, masItemError(i, item, err)
			}
			return result, err
		}
		spec, blocked, e := masReadTaskState(ctx, tx, in.ProjectID, item.TaskID)
		if e != nil {
			return result, e
		}
		switch blocked {
		case "TASK_ALREADY_ASSIGNED":
			return result, masItemError(i, item, ma.ErrTaskAlreadyAssigned)
		case "SPEC_FROZEN":
			return result, masItemError(i, item, ma.ErrSpecFrozen)
		case "TASK_NOT_ASSIGNABLE":
			return result, masItemError(i, item, ma.ErrTaskNotAssignable)
		}
		matches, e := masReadMatches(ctx, tx, spec, item.EmployeeID)
		if e != nil {
			return result, e
		}
		if ma.SpecFingerprint(spec) != item.SpecFingerprint || ma.SkillFingerprint(item.TaskID, item.EmployeeID, matches) != item.SkillFingerprint {
			return result, masItemError(i, item, ma.ErrStale)
		}
		if ma.RequiresOverride(matches) && item.AdjustReason == nil {
			return result, masItemError(i, item, ma.ErrOverrideRequired)
		}
	}
	var stamp time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&stamp); err != nil {
		return result, masError(err)
	}
	result = ma.BatchResult{ProjectID: in.ProjectID, Items: make([]ma.ResultItem, 0, len(in.Items)), CommittedAt: stamp}
	for _, item := range in.Items {
		v := ma.ResultItem{TaskID: item.TaskID, EmployeeID: item.EmployeeID, AssignedAt: stamp}
		err = tx.QueryRow(ctx, `INSERT INTO public.assignments(task_id,employee_id,assigned_by_employee_id,assigned_at,assignment_type,adjust_reason,run_id,item_id) VALUES($1,$2,$3,$4,'MANUAL',$5,NULL,NULL) RETURNING assignment_id`, item.TaskID, item.EmployeeID, actor.employeeID, stamp, item.AdjustReason).Scan(&v.AssignmentID)
		if err != nil {
			return ma.BatchResult{}, masError(err)
		}
		tag, e := tx.Exec(ctx, `UPDATE public.tasks SET status='ASSIGNED',current_assignee_id=$1,first_assigned_at=$2 WHERE task_id=$3 AND status='PENDING_ASSIGNMENT' AND current_assignee_id IS NULL AND first_assigned_at IS NULL`, item.EmployeeID, stamp, item.TaskID)
		if e != nil {
			return ma.BatchResult{}, masError(e)
		}
		if tag.RowsAffected() != 1 {
			return ma.BatchResult{}, ma.ErrPersistence
		}
		_, err = tx.Exec(ctx, `INSERT INTO public.task_status_history(task_id,actor_id,old_status,new_status,occurred_at) VALUES($1,$2,'PENDING_ASSIGNMENT','ASSIGNED',$3)`, item.TaskID, in.ActorID, stamp)
		if err != nil {
			return ma.BatchResult{}, masError(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO public.notifications(recipient_id,notification_type,resource_type,resource_id,message) VALUES($1,'TASK_ASSIGNED','TASK',$2,'Bạn được giao một công việc.')`, targets[item.EmployeeID], item.TaskID)
		if err != nil {
			return ma.BatchResult{}, masError(err)
		}
		result.Items = append(result.Items, v)
	}
	reference, err := json.Marshal(masResultReference{Version: 1, Status: 201, Code: "CREATED", Result: result})
	if err != nil {
		return ma.BatchResult{}, ma.ErrPersistence
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference,created_at,expires_at) VALUES($1,$2,$3,$4,$5::jsonb,$6,$7)`, in.ActorID, ma.Operation(in.ProjectID), in.Key, cmd.Hash[:], reference, stamp, stamp.Add(ma.ReplayWindow))
	if err != nil {
		return ma.BatchResult{}, masError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.BatchResult{}, masCommitError(err)
	}
	return result, nil
}

type masResultReference struct {
	Version int            `json:"schema_version"`
	Status  int            `json:"result_status"`
	Code    string         `json:"result_code"`
	Result  ma.BatchResult `json:"result"`
}

func masReadResult(ctx context.Context, tx pgx.Tx, actorID, projectID int, key string, wantHash *[32]byte) (ma.BatchResult, bool, error) {
	var hash, reference []byte
	var created time.Time
	var expires *time.Time
	err := tx.QueryRow(ctx, `SELECT request_hash,result_reference,created_at,expires_at FROM public.idempotency_records WHERE actor_id=$1 AND operation=$2 AND idempotency_key=$3 FOR UPDATE`, actorID, ma.Operation(projectID), key).Scan(&hash, &reference, &created, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return ma.BatchResult{}, false, nil
	}
	if err != nil {
		return ma.BatchResult{}, false, masError(err)
	}
	if len(hash) != 32 || expires == nil || !expires.Equal(created.Add(ma.ReplayWindow)) {
		return ma.BatchResult{}, false, ma.ErrPersistence
	}
	if wantHash != nil && subtle.ConstantTimeCompare(hash, wantHash[:]) != 1 {
		return ma.BatchResult{}, false, ma.ErrKeyReused
	}
	var now time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return ma.BatchResult{}, false, masError(err)
	}
	if !now.Before(*expires) {
		return ma.BatchResult{}, false, ma.ErrKeyExpired
	}
	var ref masResultReference
	if json.Unmarshal(reference, &ref) != nil || ref.Version != 1 || ref.Status != 201 || ref.Code != "CREATED" || ref.Result.Replayed || !ma.ValidResult(ref.Result, projectID) || !ref.Result.CommittedAt.Equal(created) {
		return ma.BatchResult{}, false, ma.ErrPersistence
	}
	ref.Result.Replayed = true
	return ref.Result, true, nil
}

// Result đợi khóa actor rồi đọc ledger bằng statement mới để thấy confirm vừa commit.
func (r *ManualAssignmentRepository) Result(ctx context.Context, q ma.ResultQuery) (result ma.BatchResult, resultErr error) {
	if !ma.ValidID(q.ActorID) {
		return result, ma.ErrUnauthenticated
	}
	if !ma.ValidID(q.ProjectID) || !ma.ValidKey(q.Key) {
		return result, ma.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, _, err := masLockParticipants(ctx, tx, ma.ConfirmInput{ActorID: q.ActorID})
	if err != nil {
		return result, err
	}
	p, err := masReadProject(ctx, tx, q.ProjectID, true)
	if err != nil {
		return result, err
	}
	if err = masRequireLead(actor, p); err != nil {
		return result, err
	}
	result, found, err := masReadResult(ctx, tx, q.ActorID, q.ProjectID, q.Key, nil)
	if err != nil {
		return ma.BatchResult{}, err
	}
	if !found {
		return ma.BatchResult{}, ma.ErrResultNotFound
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.BatchResult{}, masCommitError(err)
	}
	return result, nil
}

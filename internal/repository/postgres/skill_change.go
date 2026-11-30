package postgres

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"time"

	org "ai-staffing/internal/service/organization"
	sk "ai-staffing/internal/service/skillchange"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// SkillChangeRepository giữ quyền hiện hành và mọi tác động submit trong một transaction.
type SkillChangeRepository struct {
	db      catalogDB
	timeout time.Duration
}

var _ sk.Repository = (*SkillChangeRepository)(nil)

func NewSkillChangeRepository(db catalogDB, timeout time.Duration) (*SkillChangeRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, sk.ErrValidation
	}
	return &SkillChangeRepository{db, timeout}, nil
}
func skillChangeError(err error) error {
	if err == nil {
		return nil
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505":
			if pe.ConstraintName == "uq_msk_pending" {
				return sk.ErrPendingExists
			}
		case "55P03", "40P01", "57014":
			return sk.ErrUnavailable
		}
	}
	switch e := accountError(err); e {
	case org.ErrUnavailable:
		return sk.ErrUnavailable
	case context.Canceled, context.DeadlineExceeded:
		return e
	default:
		return sk.ErrPersistence
	}
}
func skillChangeCommitError(err error) error {
	mapped := skillChangeError(err)
	if errors.Is(accountCommitError(err), org.ErrCommitUnknown) {
		return errors.Join(sk.ErrCommitUnknown, mapped)
	}
	return mapped
}
func skillChangeDeadline(ctx context.Context, err *error) {
	if errors.Is(*err, context.DeadlineExceeded) && errors.Is(context.Cause(ctx), sk.ErrUnavailable) {
		*err = errors.Join(sk.ErrUnavailable, *err)
	}
}

type skillActor struct {
	userID, employeeID int
	director           bool
}

func readSkillActor(ctx context.Context, tx pgx.Tx, id int) (skillActor, error) {
	var a skillActor
	var active, limited, employeeActive bool
	err := tx.QueryRow(ctx, `SELECT u.user_id,e.employee_id,u.status='ACTIVE',u.must_change_password,
 e.employment_status='ACTIVE',EXISTS(SELECT 1 FROM public.user_roles r WHERE r.user_id=u.user_id AND r.role_code='DIRECTOR')
 FROM public.users u JOIN public.employees e ON e.user_id=u.user_id WHERE u.user_id=$1`, id).Scan(&a.userID, &a.employeeID, &active, &limited, &employeeActive, &a.director)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, sk.ErrUnauthenticated
	}
	if err != nil {
		return a, skillChangeError(err)
	}
	if !active || !employeeActive {
		return a, sk.ErrUnauthenticated
	}
	if limited {
		return a, sk.ErrPasswordChangeRequired
	}
	return a, nil
}

// Chụp participants trước khi khóa để actor và recipient có cùng thứ tự users→employees.
// Người vừa được cấp quyền sau snapshot không bắt buộc nhận thông báo của lần gửi này.
func lockSkillParticipants(ctx context.Context, tx pgx.Tx, actorID int) (skillActor, []int, error) {
	rows, err := tx.Query(ctx, `SELECT u.user_id,e.employee_id FROM public.users u JOIN public.employees e ON e.user_id=u.user_id
 WHERE u.user_id=$1 OR (u.status='ACTIVE' AND NOT u.must_change_password AND e.employment_status='ACTIVE'
 AND EXISTS(SELECT 1 FROM public.user_roles r WHERE r.user_id=u.user_id AND r.role_code='DIRECTOR')) ORDER BY u.user_id`, actorID)
	if err != nil {
		return skillActor{}, nil, skillChangeError(err)
	}
	type pair struct{ user, employee int }
	pairs := []pair{}
	for rows.Next() {
		var p pair
		if err = rows.Scan(&p.user, &p.employee); err != nil {
			rows.Close()
			return skillActor{}, nil, skillChangeError(err)
		}
		pairs = append(pairs, p)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return skillActor{}, nil, skillChangeError(err)
	}
	actorEmployee := 0
	for _, p := range pairs {
		var id int
		err = tx.QueryRow(ctx, `SELECT user_id FROM public.users WHERE user_id=$1 FOR UPDATE`, p.user).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return skillActor{}, nil, skillChangeError(err)
		}
		if p.user == actorID {
			actorEmployee = p.employee
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].employee < pairs[j].employee })
	for _, p := range pairs {
		var id int
		err = tx.QueryRow(ctx, `SELECT employee_id FROM public.employees WHERE employee_id=$1 FOR UPDATE`, p.employee).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return skillActor{}, nil, skillChangeError(err)
		}
	}
	actor, err := readSkillActor(ctx, tx, actorID)
	if err != nil {
		return actor, nil, err
	}
	if actor.employeeID != actorEmployee {
		return actor, nil, sk.ErrUnauthenticated
	}
	recipients := []int{}
	for _, p := range pairs {
		if p.user == actorID {
			continue
		}
		var eligible bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.users u JOIN public.employees e ON e.user_id=u.user_id
 WHERE u.user_id=$1 AND e.employee_id=$2 AND u.status='ACTIVE' AND NOT u.must_change_password AND e.employment_status='ACTIVE'
 AND EXISTS(SELECT 1 FROM public.user_roles r WHERE r.user_id=u.user_id AND r.role_code='DIRECTOR'))`, p.user, p.employee).Scan(&eligible)
		if err != nil {
			return actor, nil, skillChangeError(err)
		}
		if eligible {
			recipients = append(recipients, p.user)
		}
	}
	sort.Ints(recipients)
	return actor, recipients, nil
}
func lockSkillCatalog(ctx context.Context, tx pgx.Tx, id int) error {
	var category int
	err := tx.QueryRow(ctx, `SELECT category_id FROM public.skills WHERE skill_id=$1`, id).Scan(&category)
	if errors.Is(err, pgx.ErrNoRows) {
		return sk.ErrNotFound
	}
	if err != nil {
		return skillChangeError(err)
	}
	var locked int
	err = tx.QueryRow(ctx, `SELECT category_id FROM public.skill_categories WHERE category_id=$1 FOR KEY SHARE`, category).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return sk.ErrStale
	}
	if err != nil {
		return skillChangeError(err)
	}
	err = tx.QueryRow(ctx, `SELECT category_id FROM public.skills WHERE skill_id=$1 FOR KEY SHARE`, id).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return sk.ErrNotFound
	}
	if err != nil {
		return skillChangeError(err)
	}
	// Chuyển nhóm trong lúc chờ khóa không được kéo thêm khóa nhóm ngược thứ tự.
	if category != locked {
		return sk.ErrStale
	}
	return nil
}
func readSkillValues(ctx context.Context, tx pgx.Tx, employeeID, skillID int, lock bool) (*sk.Values, error) {
	sql := `SELECT proficiency_level::text,years_experience::text,note FROM public.employee_skills WHERE employee_id=$1 AND skill_id=$2`
	if lock {
		sql += ` FOR UPDATE`
	}
	var v sk.Values
	err := tx.QueryRow(ctx, sql, employeeID, skillID).Scan(&v.Level, &v.Years, &v.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, skillChangeError(err)
	}
	if sk.ValidateValues(v) != nil {
		return nil, sk.ErrPersistence
	}
	return &v, nil
}
func (r *SkillChangeRepository) Submit(ctx context.Context, cmd sk.SubmitCommand) (result sk.Detail, resultErr error) {
	prepared, err := sk.PrepareSubmit(cmd.Input)
	if err != nil {
		return result, err
	}
	if prepared.Hash != cmd.Hash {
		return result, sk.ErrValidation
	}
	cmd = prepared
	in := cmd.Input
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, sk.ErrUnavailable)
	defer cancel()
	defer skillChangeDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, skillChangeError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, recipients, err := lockSkillParticipants(ctx, tx, in.ActorID)
	if err != nil {
		return result, err
	}
	if actor.employeeID != in.EmployeeID {
		return result, sk.ErrNotFound
	}
	// Replay tra trước current/pending: official có thể đã đổi khi request được quyết định.
	replay, found, err := readSkillReplay(ctx, tx, cmd)
	if err != nil {
		return result, err
	}
	if found {
		if err = tx.Commit(ctx); err != nil {
			return result, skillChangeCommitError(err)
		}
		return replay, nil
	}
	if err = sk.ValidateNewSubmission(in); err != nil {
		return result, err
	}
	if err = lockSkillCatalog(ctx, tx, in.SkillID); err != nil {
		return result, err
	}
	var pending int
	err = tx.QueryRow(ctx, `SELECT request_id FROM public.employee_skill_change_requests WHERE employee_id=$1 AND skill_id=$2 AND status='PENDING' FOR UPDATE`, in.EmployeeID, in.SkillID).Scan(&pending)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return result, skillChangeError(err)
	}
	current, err := readSkillValues(ctx, tx, in.EmployeeID, in.SkillID, true)
	if err != nil {
		return result, err
	}
	if !reflect.DeepEqual(current, in.Before) {
		return result, sk.ErrStale
	}
	if pending != 0 {
		return result, sk.ErrPendingExists
	}
	operation := "ADD"
	if current != nil {
		operation = "UPDATE"
	}
	before, err := sk.EncodeStoredValues(in.Before)
	if err != nil {
		return result, err
	}
	proposed, err := sk.EncodeStoredValues(&in.Proposed)
	if err != nil {
		return result, err
	}
	var id int
	err = tx.QueryRow(ctx, `INSERT INTO public.employee_skill_change_requests(employee_id,skill_id,operation,before_values,proposed_values,explanation,external_evidence,requested_by)
 VALUES($1,$2,$3,$4::jsonb,$5::jsonb,$6,$7,$8) RETURNING request_id`, in.EmployeeID, in.SkillID, operation, before, proposed, in.Explanation, in.ExternalEvidence, in.ActorID).Scan(&id)
	if err != nil {
		return result, skillChangeError(err)
	}
	for _, recipient := range recipients {
		tag, err := tx.Exec(ctx, `INSERT INTO public.notifications(recipient_id,notification_type,resource_type,resource_id,message)
 VALUES($1,'SKILL_CHANGE_SUBMITTED','SKILL_CHANGE_REQUEST',$2,'Có đề nghị cập nhật kỹ năng cần xem xét.')`, recipient, id)
		if err != nil {
			return result, skillChangeError(err)
		}
		if tag.RowsAffected() != 1 {
			return result, sk.ErrPersistence
		}
	}
	ref, err := json.Marshal(skillReference{1, id, "CREATED"})
	if err != nil {
		return result, sk.ErrPersistence
	}
	tag, err := tx.Exec(ctx, `WITH stamp AS (SELECT clock_timestamp() AS at)
 INSERT INTO public.idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference,created_at,expires_at)
 SELECT $1,$2,$3,$4,$5::jsonb,at,at+interval '24 hours' FROM stamp`, in.ActorID, sk.SubmitOperation, in.Key, cmd.Hash[:], ref)
	if err != nil {
		return result, skillChangeError(err)
	}
	if tag.RowsAffected() != 1 {
		return result, sk.ErrPersistence
	}
	detail, err := readSkillDetail(ctx, tx, id)
	if err != nil {
		return result, err
	}
	if err = tx.Commit(ctx); err != nil {
		return result, skillChangeCommitError(err)
	}
	return detail, nil
}

type skillReference struct {
	Version   int    `json:"schema_version"`
	RequestID int    `json:"request_id"`
	Code      string `json:"result_code"`
}

func decodeSkillReference(b []byte) (int, error) {
	var keys map[string]json.RawMessage
	if json.Unmarshal(b, &keys) != nil || len(keys) != 3 {
		return 0, sk.ErrPersistence
	}
	for _, k := range []string{"schema_version", "request_id", "result_code"} {
		if _, ok := keys[k]; !ok {
			return 0, sk.ErrPersistence
		}
	}
	var ref skillReference
	if json.Unmarshal(b, &ref) != nil || ref.Version != 1 || ref.RequestID < 1 || int64(ref.RequestID) > 2147483647 || ref.Code != "CREATED" {
		return 0, sk.ErrPersistence
	}
	return ref.RequestID, nil
}
func readSkillReplay(ctx context.Context, tx pgx.Tx, cmd sk.SubmitCommand) (sk.Detail, bool, error) {
	var hash, reference []byte
	var created time.Time
	var expires *time.Time
	in := cmd.Input
	err := tx.QueryRow(ctx, `SELECT request_hash,result_reference,created_at,expires_at FROM public.idempotency_records
 WHERE actor_id=$1 AND operation=$2 AND idempotency_key=$3 FOR UPDATE`, in.ActorID, sk.SubmitOperation, in.Key).Scan(&hash, &reference, &created, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return sk.Detail{}, false, nil
	}
	if err != nil {
		return sk.Detail{}, false, skillChangeError(err)
	}
	if len(hash) != 32 || expires == nil || !expires.Equal(created.Add(sk.ReplayWindow)) {
		return sk.Detail{}, false, sk.ErrPersistence
	}
	if subtle.ConstantTimeCompare(hash, cmd.Hash[:]) != 1 {
		return sk.Detail{}, false, sk.ErrKeyReused
	}
	var now time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return sk.Detail{}, false, skillChangeError(err)
	}
	if !now.Before(*expires) {
		return sk.Detail{}, false, sk.ErrKeyExpired
	}
	id, err := decodeSkillReference(reference)
	if err != nil {
		return sk.Detail{}, false, err
	}
	d, err := readSkillDetail(ctx, tx, id)
	if errors.Is(err, sk.ErrNotFound) {
		return sk.Detail{}, false, sk.ErrPersistence
	}
	if err != nil {
		return sk.Detail{}, false, err
	}
	if d.Employee.ID != in.EmployeeID || d.Skill.ID != in.SkillID || d.RequestedBy != in.ActorID || !reflect.DeepEqual(d.Before, in.Before) || !reflect.DeepEqual(d.Proposed, in.Proposed) || d.Explanation != in.Explanation || !reflect.DeepEqual(d.ExternalEvidence, in.ExternalEvidence) {
		return sk.Detail{}, false, sk.ErrPersistence
	}
	return d, true, nil
}

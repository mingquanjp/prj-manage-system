package postgres

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"time"

	sk "ai-staffing/internal/service/skillchange"
	"github.com/jackc/pgx/v5"
)

// Approve ghi năng lực, quyết định và thông báo cùng transaction; chỉ trả kết quả sau commit xác nhận.
func (r *SkillChangeRepository) Approve(ctx context.Context, in sk.DecisionInput) (sk.Detail, error) {
	in, err := sk.PrepareDecision(in)
	if err != nil {
		return sk.Detail{}, err
	}
	return r.decideSkillChange(ctx, in, true)
}

// Reject giữ năng lực hiện hành, không yêu cầu before còn khớp hoặc nhân viên đích ACTIVE.
func (r *SkillChangeRepository) Reject(ctx context.Context, in sk.DecisionInput) (sk.Detail, error) {
	in, err := sk.PrepareDecision(in)
	if err != nil {
		return sk.Detail{}, err
	}
	return r.decideSkillChange(ctx, in, false)
}

func lockSkillDecision(ctx context.Context, tx pgx.Tx, in sk.DecisionInput) (sk.Detail, int, bool, error) {
	var actorEmployee int
	err := tx.QueryRow(ctx, `SELECT employee_id FROM public.employees WHERE user_id=$1`, in.ActorID).Scan(&actorEmployee)
	if errors.Is(err, pgx.ErrNoRows) {
		return sk.Detail{}, 0, false, sk.ErrUnauthenticated
	}
	if err != nil {
		return sk.Detail{}, 0, false, skillChangeError(err)
	}
	var targetEmployee, targetUser, skillID int
	err = tx.QueryRow(ctx, `SELECT r.employee_id,e.user_id,r.skill_id FROM public.employee_skill_change_requests r
 JOIN public.employees e ON e.employee_id=r.employee_id WHERE r.request_id=$1`, in.RequestID).Scan(&targetEmployee, &targetUser, &skillID)
	missing := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !missing {
		return sk.Detail{}, 0, false, skillChangeError(err)
	}
	users := []int{in.ActorID}
	employees := []int{actorEmployee}
	if !missing {
		users = append(users, targetUser)
		employees = append(employees, targetEmployee)
	}
	sort.Ints(users)
	sort.Ints(employees)
	// Chụp đủ ID trước khóa; linkage đổi phải dừng thay vì thêm khóa ngược thứ tự.
	for _, group := range []struct {
		ids   []int
		query string
	}{
		{users, `SELECT user_id FROM public.users WHERE user_id=$1 FOR UPDATE`},
		{employees, `SELECT employee_id FROM public.employees WHERE employee_id=$1 FOR UPDATE`},
	} {
		for i, id := range group.ids {
			if i > 0 && id == group.ids[i-1] {
				continue
			}
			var locked int
			if err = tx.QueryRow(ctx, group.query, id).Scan(&locked); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sk.Detail{}, 0, false, sk.ErrPersistence
				}
				return sk.Detail{}, 0, false, skillChangeError(err)
			}
		}
	}
	actor, err := readSkillActor(ctx, tx, in.ActorID)
	if err != nil {
		return sk.Detail{}, 0, false, err
	}
	if actor.employeeID != actorEmployee {
		return sk.Detail{}, 0, false, sk.ErrUnauthenticated
	}
	if !actor.director {
		return sk.Detail{}, 0, false, sk.ErrForbidden
	}
	if missing {
		return sk.Detail{}, 0, false, sk.ErrNotFound
	}
	var currentUser int
	var targetActive bool
	err = tx.QueryRow(ctx, `SELECT user_id,employment_status='ACTIVE' FROM public.employees WHERE employee_id=$1`, targetEmployee).Scan(&currentUser, &targetActive)
	if err != nil {
		return sk.Detail{}, 0, false, skillChangeError(err)
	}
	if currentUser != targetUser {
		return sk.Detail{}, 0, false, sk.ErrPersistence
	}
	if targetUser == in.ActorID {
		return sk.Detail{}, 0, false, sk.ErrForbidden
	}
	if err = lockSkillCatalog(ctx, tx, skillID); err != nil {
		return sk.Detail{}, 0, false, err
	}
	var lockedEmployee, lockedSkill, requestedBy int
	err = tx.QueryRow(ctx, `SELECT employee_id,skill_id,requested_by FROM public.employee_skill_change_requests WHERE request_id=$1 FOR UPDATE`, in.RequestID).Scan(&lockedEmployee, &lockedSkill, &requestedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return sk.Detail{}, 0, false, sk.ErrNotFound
	}
	if err != nil {
		return sk.Detail{}, 0, false, skillChangeError(err)
	}
	if lockedEmployee != targetEmployee || lockedSkill != skillID || requestedBy != targetUser {
		return sk.Detail{}, 0, false, sk.ErrPersistence
	}
	d, err := readSkillDetail(ctx, tx, in.RequestID)
	if err != nil {
		return sk.Detail{}, 0, false, err
	}
	// Terminal không thể xử lý lại, dù caller còn giữ version cũ.
	if d.Status != "PENDING" {
		return sk.Detail{}, 0, false, sk.ErrAlreadyResolved
	}
	if d.Version != in.ExpectedVersion {
		return sk.Detail{}, 0, false, sk.ErrStaleRequest
	}
	return d, targetUser, targetActive, nil
}

func (r *SkillChangeRepository) decideSkillChange(ctx context.Context, in sk.DecisionInput, approve bool) (result sk.Detail, resultErr error) {
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, sk.ErrUnavailable)
	defer cancel()
	defer skillChangeDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, skillChangeError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	d, owner, targetActive, err := lockSkillDecision(ctx, tx, in)
	if err != nil {
		return result, err
	}
	var at time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
		return result, skillChangeError(err)
	}
	status, notification, message := "REJECTED", "SKILL_CHANGE_REJECTED", "Đề nghị cập nhật kỹ năng đã bị từ chối."
	if approve {
		if !targetActive {
			return result, sk.ErrTargetInactive
		}
		current, err := readSkillValues(ctx, tx, d.Employee.ID, d.Skill.ID, true)
		if err != nil {
			return result, err
		}
		if !reflect.DeepEqual(current, d.Before) {
			return result, sk.ErrStale
		}
		var affected int64
		if d.Operation == "ADD" {
			tag, err := tx.Exec(ctx, `INSERT INTO public.employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at)
 VALUES($1,$2,$3,$4::numeric,$5,$6,$7)`, d.Employee.ID, d.Skill.ID, d.Proposed.Level, d.Proposed.Years, d.Proposed.Note, in.ActorID, at)
			if err != nil {
				return result, skillChangeError(err)
			}
			affected = tag.RowsAffected()
		} else {
			tag, err := tx.Exec(ctx, `UPDATE public.employee_skills SET proficiency_level=$3,years_experience=$4::numeric,note=$5,approved_by=$6,approved_at=$7
 WHERE employee_id=$1 AND skill_id=$2`, d.Employee.ID, d.Skill.ID, d.Proposed.Level, d.Proposed.Years, d.Proposed.Note, in.ActorID, at)
			if err != nil {
				return result, skillChangeError(err)
			}
			affected = tag.RowsAffected()
		}
		if affected != 1 {
			return result, sk.ErrPersistence
		}
		status, notification, message = "APPROVED", "SKILL_CHANGE_APPROVED", "Đề nghị cập nhật kỹ năng đã được chấp thuận."
	}
	tag, err := tx.Exec(ctx, `UPDATE public.employee_skill_change_requests
 SET status=$2,resolved_by=$3,resolved_at=$4,decision_reason=$5,expert_opinion=$6
 WHERE request_id=$1 AND status='PENDING' AND version=$7`, in.RequestID, status, in.ActorID, at, in.Reason, in.ExpertOpinion, in.ExpectedVersion)
	if err != nil {
		return result, skillChangeError(err)
	}
	if tag.RowsAffected() != 1 {
		return result, sk.ErrPersistence
	}
	tag, err = tx.Exec(ctx, `INSERT INTO public.notifications(recipient_id,notification_type,resource_type,resource_id,message)
 VALUES($1,$2,'SKILL_CHANGE_REQUEST',$3,$4)`, owner, notification, in.RequestID, message)
	if err != nil {
		return result, skillChangeError(err)
	}
	if tag.RowsAffected() != 1 {
		return result, sk.ErrPersistence
	}
	updated, err := readSkillDetail(ctx, tx, in.RequestID)
	if err != nil {
		return result, err
	}
	if err = tx.Commit(ctx); err != nil {
		return result, skillChangeCommitError(err)
	}
	return updated, nil
}

package postgres

import (
	"context"
	"errors"

	ma "ai-staffing/internal/service/manualassignment"
	te "ai-staffing/internal/service/taskexecution"

	"github.com/jackc/pgx/v5"
)

func texError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return te.ErrNotFound
	}
	mapped := masError(err)
	switch {
	case errors.Is(err, ma.ErrUnauthenticated):
		return te.ErrUnauthenticated
	case errors.Is(err, ma.ErrPasswordChangeRequired):
		return te.ErrPasswordChangeRequired
	case errors.Is(err, ma.ErrNotFound):
		return te.ErrNotFound
	case errors.Is(err, ma.ErrReferenceConflict), errors.Is(mapped, ma.ErrReferenceConflict):
		return te.ErrReferenceConflict
	case errors.Is(err, ma.ErrUnavailable), errors.Is(mapped, ma.ErrUnavailable):
		return te.ErrUnavailable
	case errors.Is(mapped, context.Canceled), errors.Is(mapped, context.DeadlineExceeded):
		return mapped
	default:
		return te.ErrPersistence
	}
}
func texCommitError(err error) error {
	if errors.Is(masCommitError(err), ma.ErrCommitUnknown) {
		return errors.Join(te.ErrCommitUnknown, texError(err))
	}
	return texError(err)
}
func texDeadline(ctx context.Context, err *error) {
	if errors.Is(*err, context.DeadlineExceeded) && errors.Is(context.Cause(ctx), te.ErrUnavailable) {
		*err = errors.Join(te.ErrUnavailable, *err)
	}
}

type texActor = masActor

func texReadActor(ctx context.Context, tx pgx.Tx, id int) (texActor, error) {
	a, err := masReadActor(ctx, tx, id)
	return a, texError(err)
}

// texLockActor giữ cùng thứ tự users rồi employees như MAS và các writer nhật ký.
func texLockActor(ctx context.Context, tx pgx.Tx, id int) (texActor, error) {
	var employeeID int
	if err := tx.QueryRow(ctx, `SELECT employee_id FROM public.employees WHERE user_id=$1`, id).Scan(&employeeID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return texActor{}, te.ErrUnauthenticated
		}
		return texActor{}, texError(err)
	}
	var locked int
	if err := tx.QueryRow(ctx, `SELECT user_id FROM public.users WHERE user_id=$1 FOR UPDATE`, id).Scan(&locked); err != nil {
		return texActor{}, texError(err)
	}
	if err := tx.QueryRow(ctx, `SELECT employee_id FROM public.employees WHERE employee_id=$1 FOR UPDATE`, employeeID).Scan(&locked); err != nil {
		return texActor{}, texError(err)
	}
	actor, err := texReadActor(ctx, tx, id)
	if err != nil {
		return actor, err
	}
	if actor.employeeID != employeeID {
		return actor, te.ErrReferenceConflict
	}
	return actor, nil
}
func texReadSpec(ctx context.Context, tx pgx.Tx, id int) (te.Spec, error) {
	var s te.Spec
	err := tx.QueryRow(ctx, `SELECT description,acceptance_criteria,estimate_hours::text,priority::text,planned_start_date::text,planned_end_date::text FROM public.tasks WHERE task_id=$1`, id).Scan(&s.Description, &s.AcceptanceCriteria, &s.EstimateHours, &s.Priority, &s.PlannedStartDate, &s.PlannedEndDate)
	if err != nil {
		return s, texError(err)
	}
	s.Requirements = []te.Requirement{}
	rows, err := tx.Query(ctx, `SELECT r.skill_id,s.skill_name,c.category_name,r.required_level::text,r.weight,r.is_mandatory FROM public.task_requirements r JOIN public.skills s ON s.skill_id=r.skill_id JOIN public.skill_categories c ON c.category_id=s.category_id WHERE r.task_id=$1 ORDER BY r.skill_id`, id)
	if err != nil {
		return s, texError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var r te.Requirement
		if err = rows.Scan(&r.SkillID, &r.SkillName, &r.CategoryName, &r.RequiredLevel, &r.Weight, &r.IsMandatory); err != nil {
			return s, texError(err)
		}
		s.Requirements = append(s.Requirements, r)
	}
	return s, texError(rows.Err())
}
func texPerson(ctx context.Context, tx pgx.Tx, employeeID int) (te.Person, error) {
	var p te.Person
	err := tx.QueryRow(ctx, `SELECT employee_id,employee_code,fullname FROM public.employees WHERE employee_id=$1`, employeeID).Scan(&p.EmployeeID, &p.EmployeeCode, &p.Fullname)
	return p, texError(err)
}

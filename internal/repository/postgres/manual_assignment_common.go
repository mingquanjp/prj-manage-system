package postgres

import (
	"context"
	"errors"

	ma "ai-staffing/internal/service/manualassignment"
	org "ai-staffing/internal/service/organization"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func masError(err error) error {
	if err == nil {
		return nil
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505":
			if pe.ConstraintName == "uq_assignments_open_task" {
				return ma.ErrTaskAlreadyAssigned
			}
		case "23503":
			return ma.ErrReferenceConflict
		case "55P03", "40P01", "57014", "40001", "53300", "57P01", "57P02", "57P03":
			return ma.ErrUnavailable
		}
		if len(pe.Code) >= 2 && pe.Code[:2] == "08" {
			return ma.ErrUnavailable
		}
		return ma.ErrPersistence
	}
	switch e := accountError(err); e {
	case org.ErrUnavailable:
		return ma.ErrUnavailable
	case context.Canceled, context.DeadlineExceeded:
		return e
	default:
		return ma.ErrPersistence
	}
}
func masCommitError(err error) error {
	mapped := masError(err)
	if errors.Is(accountCommitError(err), org.ErrCommitUnknown) {
		return errors.Join(ma.ErrCommitUnknown, mapped)
	}
	return mapped
}
func masDeadline(ctx context.Context, err *error) {
	if errors.Is(*err, context.DeadlineExceeded) && errors.Is(context.Cause(ctx), ma.ErrUnavailable) {
		*err = errors.Join(ma.ErrUnavailable, *err)
	}
}

type masActor = pstActor
type masProject = pstProject

func masReadActor(ctx context.Context, tx pgx.Tx, id int) (masActor, error) {
	var a masActor
	var active, employeeActive, limited bool
	err := tx.QueryRow(ctx, `SELECT u.user_id,e.employee_id,u.status='ACTIVE',e.employment_status='ACTIVE',u.must_change_password,
 EXISTS(SELECT 1 FROM public.user_roles r WHERE r.user_id=u.user_id AND r.role_code='DIRECTOR')
 FROM public.users u JOIN public.employees e ON e.user_id=u.user_id WHERE u.user_id=$1`, id).Scan(&a.userID, &a.employeeID, &active, &employeeActive, &limited, &a.director)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ma.ErrUnauthenticated
	}
	if err != nil {
		return a, masError(err)
	}
	if !active || !employeeActive {
		return a, ma.ErrUnauthenticated
	}
	if limited {
		return a, ma.ErrPasswordChangeRequired
	}
	return a, nil
}
func masReadProject(ctx context.Context, tx pgx.Tx, id int, lock bool) (masProject, error) {
	query := `SELECT project_id,pm_employee_id,technical_lead_employee_id,status::text,start_date::text,planned_end_date::text FROM public.projects WHERE project_id=$1`
	if lock {
		query += ` FOR UPDATE`
	}
	var p masProject
	err := tx.QueryRow(ctx, query, id).Scan(&p.ID, &p.PMID, &p.LeadID, &p.Status, &p.StartDate, &p.EndDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ma.ErrNotFound
	}
	if err != nil {
		return p, masError(err)
	}
	return p, nil
}
func masRequireLead(a masActor, p masProject) error {
	if p.LeadID != nil && *p.LeadID == a.employeeID {
		return nil
	}
	if p.PMID == a.employeeID || a.director {
		return ma.ErrForbidden
	}
	return ma.ErrNotFound
}

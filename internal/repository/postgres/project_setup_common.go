package postgres

import (
	"context"
	"errors"
	"sort"

	org "ai-staffing/internal/service/organization"
	pst "ai-staffing/internal/service/projectsetup"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func pstError(err error) error {
	if err == nil {
		return nil
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505":
			switch pe.ConstraintName {
			case "projects_project_code_key":
				return pst.ErrProjectCodeConflict
			case "uq_task_groups_name":
				return pst.ErrGroupNameConflict
			case "uq_tasks_code":
				return pst.ErrTaskCodeConflict
			}
		case "23503":
			return pst.ErrReferenceConflict
		case "55P03", "40P01", "57014", "40001":
			return pst.ErrUnavailable
		}
	}
	switch e := accountError(err); e {
	case org.ErrUnavailable:
		return pst.ErrUnavailable
	case context.Canceled, context.DeadlineExceeded:
		return e
	default:
		return pst.ErrPersistence
	}
}
func pstCommitError(err error) error {
	mapped := pstError(err)
	if errors.Is(accountCommitError(err), org.ErrCommitUnknown) {
		return errors.Join(pst.ErrCommitUnknown, mapped)
	}
	return mapped
}
func pstDeadline(ctx context.Context, err *error) {
	if errors.Is(*err, context.DeadlineExceeded) && errors.Is(context.Cause(ctx), pst.ErrUnavailable) {
		*err = errors.Join(pst.ErrUnavailable, *err)
	}
}

type pstActor struct {
	userID, employeeID int
	director           bool
}

func pstReadActor(ctx context.Context, tx pgx.Tx, id int) (pstActor, error) {
	var a pstActor
	var active, employeeActive, limited bool
	err := tx.QueryRow(ctx, `SELECT u.user_id,e.employee_id,u.status='ACTIVE',e.employment_status='ACTIVE',u.must_change_password,
 EXISTS(SELECT 1 FROM public.user_roles r WHERE r.user_id=u.user_id AND r.role_code='DIRECTOR')
 FROM public.users u JOIN public.employees e ON e.user_id=u.user_id WHERE u.user_id=$1`, id).Scan(&a.userID, &a.employeeID, &active, &employeeActive, &limited, &a.director)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, pst.ErrUnauthenticated
	}
	if err != nil {
		return a, pstError(err)
	}
	if !active || !employeeActive {
		return a, pst.ErrUnauthenticated
	}
	if limited {
		return a, pst.ErrPasswordChangeRequired
	}
	return a, nil
}

// Linkage được chụp trước khóa; không xin thêm user lock khi employee đổi chủ giữa chừng.
func pstLockParticipants(ctx context.Context, tx pgx.Tx, actorID, candidateEmployeeID int) (pstActor, error) {
	type pair struct{ user, employee int }
	rows, err := tx.Query(ctx, `SELECT u.user_id,e.employee_id FROM public.users u JOIN public.employees e ON e.user_id=u.user_id
 WHERE u.user_id=$1 OR e.employee_id=$2 ORDER BY u.user_id`, actorID, candidateEmployeeID)
	if err != nil {
		return pstActor{}, pstError(err)
	}
	pairs := []pair{}
	actorEmployee, candidateUser := 0, 0
	for rows.Next() {
		var p pair
		if err = rows.Scan(&p.user, &p.employee); err != nil {
			rows.Close()
			return pstActor{}, pstError(err)
		}
		pairs = append(pairs, p)
		if p.user == actorID {
			actorEmployee = p.employee
		}
		if p.employee == candidateEmployeeID {
			candidateUser = p.user
		}
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return pstActor{}, pstError(err)
	}
	if actorEmployee == 0 {
		return pstActor{}, pst.ErrUnauthenticated
	}
	for _, p := range pairs {
		var id int
		err = tx.QueryRow(ctx, `SELECT user_id FROM public.users WHERE user_id=$1 FOR UPDATE`, p.user).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return pstActor{}, pstError(err)
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].employee < pairs[j].employee })
	for _, p := range pairs {
		var id int
		err = tx.QueryRow(ctx, `SELECT employee_id FROM public.employees WHERE employee_id=$1 FOR UPDATE`, p.employee).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return pstActor{}, pstError(err)
		}
	}
	actor, err := pstReadActor(ctx, tx, actorID)
	if err != nil {
		return actor, err
	}
	if actor.employeeID != actorEmployee {
		return actor, pst.ErrUnauthenticated
	}
	if candidateEmployeeID != 0 {
		var eligible bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.users u JOIN public.employees e ON e.user_id=u.user_id
   WHERE u.user_id=$1 AND e.employee_id=$2 AND u.status='ACTIVE' AND NOT u.must_change_password AND e.employment_status='ACTIVE')`, candidateUser, candidateEmployeeID).Scan(&eligible)
		if err != nil {
			return actor, pstError(err)
		}
		if !eligible {
			return actor, pst.ErrTargetIneligible
		}
	}
	return actor, nil
}

type pstProject struct {
	ID, PMID                   int
	LeadID                     *int
	Status, StartDate, EndDate string
}

func pstReadProject(ctx context.Context, tx pgx.Tx, id int, lock bool) (pstProject, error) {
	suffix := ""
	if lock {
		suffix = " FOR UPDATE"
	}
	var p pstProject
	err := tx.QueryRow(ctx, `SELECT project_id,pm_employee_id,technical_lead_employee_id,status::text,start_date::text,planned_end_date::text FROM public.projects WHERE project_id=$1`+suffix, id).Scan(&p.ID, &p.PMID, &p.LeadID, &p.Status, &p.StartDate, &p.EndDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, pst.ErrNotFound
	}
	if err != nil {
		return p, pstError(err)
	}
	return p, nil
}
func pstOpenProject(status string) bool { return status == "PLANNING" || status == "IN_PROGRESS" }

package postgres

import (
	"context"
	"errors"

	sk "ai-staffing/internal/service/skillchange"
	"github.com/jackc/pgx/v5"
)

const skillSummaryColumns = `r.request_id,e.employee_id,e.employee_code,e.fullname,p.position_id,p.position_name,
 s.skill_id,s.skill_name,c.category_id,c.category_name,r.operation,r.source,r.status,r.version,r.requested_at`
const skillRequestJoins = ` FROM public.employee_skill_change_requests r
 JOIN public.employees e ON e.employee_id=r.employee_id JOIN public.positions p ON p.position_id=e.position_id
 JOIN public.skills s ON s.skill_id=r.skill_id JOIN public.skill_categories c ON c.category_id=s.category_id`

func skillSummaryScan(s *sk.Summary) []any {
	return []any{&s.RequestID, &s.Employee.ID, &s.Employee.Code, &s.Employee.Fullname, &s.Employee.Position.ID, &s.Employee.Position.Name, &s.Skill.ID, &s.Skill.Name, &s.Skill.Category.ID, &s.Skill.Category.Name, &s.Operation, &s.Source, &s.Status, &s.Version, &s.RequestedAt}
}
func readSkillDetail(ctx context.Context, tx pgx.Tx, id int) (sk.Detail, error) {
	var d sk.Detail
	var before, proposed []byte
	var linkage bool
	args := skillSummaryScan(&d.Summary)
	args = append(args, &before, &proposed, &d.Explanation, &d.ExternalEvidence, &d.ExpertOpinion, &d.RequestedBy, &d.ResolvedBy, &d.ResolvedAt, &d.DecisionReason, &linkage)
	err := tx.QueryRow(ctx, `SELECT `+skillSummaryColumns+`,r.before_values,r.proposed_values,r.explanation,r.external_evidence,r.expert_opinion,
 r.requested_by,r.resolved_by,r.resolved_at,r.decision_reason,e.user_id=r.requested_by`+skillRequestJoins+` WHERE r.request_id=$1`, id).Scan(args...)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, sk.ErrNotFound
	}
	if err != nil {
		return d, skillChangeError(err)
	}
	if !linkage {
		return sk.Detail{}, sk.ErrPersistence
	}
	d.Before, err = sk.DecodeStoredValues(before)
	if err != nil {
		return sk.Detail{}, err
	}
	v, err := sk.DecodeStoredValues(proposed)
	if err != nil {
		return sk.Detail{}, err
	}
	if v == nil {
		return sk.Detail{}, sk.ErrPersistence
	}
	d.Proposed = *v
	d.Current, err = readSkillValues(ctx, tx, d.Employee.ID, d.Skill.ID, false)
	if err != nil {
		return sk.Detail{}, err
	}
	if sk.ValidateDetail(d) != nil {
		return sk.Detail{}, sk.ErrPersistence
	}
	return d, nil
}
func (r *SkillChangeRepository) Read(ctx context.Context, q sk.DetailQuery) (result sk.Detail, resultErr error) {
	q, err := sk.ValidateDetailQuery(q)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, sk.ErrUnavailable)
	defer cancel()
	defer skillChangeDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return result, skillChangeError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := readSkillActor(ctx, tx, q.ActorID)
	if err != nil {
		return result, err
	}
	if q.Scope == "review" && !actor.director {
		return result, sk.ErrForbidden
	}
	var allowed bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.employee_skill_change_requests r JOIN public.employees e ON e.employee_id=r.employee_id
 WHERE r.request_id=$1 AND ($2 OR e.user_id=$3))`, q.RequestID, q.Scope == "review", q.ActorID).Scan(&allowed)
	if err != nil {
		return result, skillChangeError(err)
	}
	if !allowed {
		return result, sk.ErrNotFound
	}
	d, err := readSkillDetail(ctx, tx, q.RequestID)
	if err != nil {
		return result, err
	}
	if err = tx.Commit(ctx); err != nil {
		return result, skillChangeError(err)
	}
	return d, nil
}
func (r *SkillChangeRepository) List(ctx context.Context, q sk.ListQuery) (result sk.Page, resultErr error) {
	q, err := sk.ValidateList(q)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, sk.ErrUnavailable)
	defer cancel()
	defer skillChangeDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return result, skillChangeError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := readSkillActor(ctx, tx, q.ActorID)
	if err != nil {
		return result, err
	}
	if q.Scope == "review" && !actor.director {
		return result, sk.ErrForbidden
	}
	if q.Scope == "self" && q.EmployeeID != 0 && q.EmployeeID != actor.employeeID {
		return result, sk.ErrForbidden
	}
	p := sk.Page{Items: []sk.Summary{}, Page: q.Page, PageSize: q.PageSize}
	filter := ` WHERE ($1 OR e.user_id=$2) AND ($3='' OR r.status=$3) AND ($4::integer=0 OR r.employee_id=$4) AND ($5::integer=0 OR r.skill_id=$5)`
	args := []any{q.Scope == "review", q.ActorID, q.Status, q.EmployeeID, q.SkillID}
	if err = tx.QueryRow(ctx, `SELECT count(*)`+skillRequestJoins+filter, args...).Scan(&p.Total); err != nil {
		return result, skillChangeError(err)
	}
	args = append(args, q.PageSize, q.Offset())
	rows, err := tx.Query(ctx, `SELECT `+skillSummaryColumns+`,e.user_id=r.requested_by AND public.msk_request_values_valid(r.operation,r.before_values,r.proposed_values)`+skillRequestJoins+filter+` ORDER BY r.requested_at DESC,r.request_id DESC LIMIT $6 OFFSET $7`, args...)
	if err != nil {
		return result, skillChangeError(err)
	}
	for rows.Next() {
		var item sk.Summary
		var valid bool
		scan := skillSummaryScan(&item)
		scan = append(scan, &valid)
		if err = rows.Scan(scan...); err != nil {
			rows.Close()
			return result, skillChangeError(err)
		}
		if !valid || sk.ValidateSummary(item) != nil {
			rows.Close()
			return result, sk.ErrPersistence
		}
		p.Items = append(p.Items, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return result, skillChangeError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return result, skillChangeError(err)
	}
	return p, nil
}
func (r *SkillChangeRepository) Official(ctx context.Context, q sk.OfficialQuery) (result sk.OfficialPage, resultErr error) {
	q, err := sk.ValidateOfficialQuery(q)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, sk.ErrUnavailable)
	defer cancel()
	defer skillChangeDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return result, skillChangeError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := readSkillActor(ctx, tx, q.ActorID)
	if err != nil {
		return result, err
	}
	if actor.employeeID != q.EmployeeID {
		return result, sk.ErrNotFound
	}
	p := sk.OfficialPage{Items: []sk.Official{}, EmployeeID: q.EmployeeID, Page: q.Page, PageSize: q.PageSize}
	filter := ` FROM public.employee_skills es JOIN public.skills s ON s.skill_id=es.skill_id JOIN public.skill_categories c ON c.category_id=s.category_id
 WHERE es.employee_id=$1 AND ($2::integer=0 OR es.skill_id=$2)`
	if err = tx.QueryRow(ctx, `SELECT count(*)`+filter, q.EmployeeID, q.SkillID).Scan(&p.Total); err != nil {
		return result, skillChangeError(err)
	}
	rows, err := tx.Query(ctx, `SELECT es.employee_skill_id,es.employee_id,s.skill_id,s.skill_name,c.category_id,c.category_name,
 es.proficiency_level::text,es.years_experience::text,es.note,es.approved_by,es.approved_at`+filter+` ORDER BY s.skill_name,s.skill_id LIMIT $3 OFFSET $4`, q.EmployeeID, q.SkillID, q.PageSize, q.Offset())
	if err != nil {
		return result, skillChangeError(err)
	}
	for rows.Next() {
		var item sk.Official
		if err = rows.Scan(&item.ID, &item.EmployeeID, &item.Skill.ID, &item.Skill.Name, &item.Skill.Category.ID, &item.Skill.Category.Name, &item.Values.Level, &item.Values.Years, &item.Values.Note, &item.ApprovedBy, &item.ApprovedAt); err != nil {
			rows.Close()
			return result, skillChangeError(err)
		}
		if sk.ValidateOfficial(item) != nil {
			rows.Close()
			return result, sk.ErrPersistence
		}
		p.Items = append(p.Items, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return result, skillChangeError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return result, skillChangeError(err)
	}
	return p, nil
}

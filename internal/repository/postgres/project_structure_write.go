package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sort"

	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	"github.com/jackc/pgx/v5"
)

// Item routes chỉ có ID; project được đọc từ DB thay vì tin project do client gửi.
func pstStructureProjectID(ctx context.Context, tx pgx.Tx, id, expected int, task bool) (int, error) {
	query := `SELECT project_id FROM public.task_groups WHERE task_group_id=$1`
	if task {
		query = `SELECT project_id FROM public.tasks WHERE task_id=$1`
	}
	var projectID int
	err := tx.QueryRow(ctx, query, id).Scan(&projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ps.ErrNotFound
	}
	if err != nil {
		return 0, pstError(err)
	}
	if expected != 0 && projectID != expected {
		return 0, ps.ErrNotFound
	}
	return projectID, nil
}
func pstStructureAudit(ctx context.Context, tx pgx.Tx, actor, id int, entity, operation string, before, after any) error {
	var b, a []byte
	var err error
	if before != nil {
		b, err = json.Marshal(before)
		if err != nil {
			return ps.ErrPersistence
		}
	}
	if after != nil {
		a, err = json.Marshal(after)
		if err != nil {
			return ps.ErrPersistence
		}
	}
	tag, err := tx.Exec(ctx, `INSERT INTO public.audit_events(actor_id,entity_type,entity_id,operation,before_values,after_values) VALUES($1,$2,$3,$4,$5::jsonb,$6::jsonb)`, actor, entity, id, operation, b, a)
	if err != nil {
		return pstError(err)
	}
	if tag.RowsAffected() != 1 {
		return ps.ErrPersistence
	}
	return nil
}

// CreateGroup ghi nhóm và audit nguyên tử cho PTCM dự án mở.
func (r *ProjectStructureRepository) CreateGroup(ctx context.Context, c st.GroupCommand) (st.Group, error) {
	return r.mutateStructureGroup(ctx, c, false)
}

// UpdateGroup so toàn bộ Before, giữ ID nhóm và không audit khi no-op.
func (r *ProjectStructureRepository) UpdateGroup(ctx context.Context, c st.GroupCommand) (st.Group, error) {
	return r.mutateStructureGroup(ctx, c, true)
}
func (r *ProjectStructureRepository) mutateStructureGroup(ctx context.Context, c st.GroupCommand, update bool) (result st.Group, resultErr error) {
	c, err := st.ValidateGroup(c, update)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ps.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	a, err := pstLockParticipants(ctx, tx, c.ActorID, 0)
	if err != nil {
		return result, err
	}
	if update {
		c.ProjectID, err = pstStructureProjectID(ctx, tx, c.ID, c.ProjectID, false)
		if err != nil {
			return result, err
		}
	}
	p, err := pstReadProject(ctx, tx, c.ProjectID, true)
	if err != nil {
		return result, err
	}
	if err = pstStructureAccess(a, p, true); err != nil {
		return result, err
	}
	var before *st.GroupValues
	if update {
		var g st.Group
		err = tx.QueryRow(ctx, `SELECT task_group_id,project_id,group_name,description FROM public.task_groups WHERE task_group_id=$1 AND project_id=$2 FOR UPDATE`, c.ID, c.ProjectID).Scan(&g.ID, &g.ProjectID, &g.Name, &g.Description)
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ps.ErrNotFound
		}
		if err != nil {
			return result, pstError(err)
		}
		if !reflect.DeepEqual(g.GroupValues, c.Before) {
			return result, ps.ErrStale
		}
		if reflect.DeepEqual(g.GroupValues, c.Changes) {
			if err = tx.Commit(ctx); err != nil {
				return result, pstCommitError(err)
			}
			return g, nil
		}
		before = &g.GroupValues
		err = tx.QueryRow(ctx, `UPDATE public.task_groups SET group_name=$1,description=$2,updated_at=now() WHERE task_group_id=$3 RETURNING task_group_id,project_id,group_name,description`, c.Changes.Name, c.Changes.Description, c.ID).Scan(&result.ID, &result.ProjectID, &result.Name, &result.Description)
	} else {
		err = tx.QueryRow(ctx, `INSERT INTO public.task_groups(project_id,group_name,description) VALUES($1,$2,$3) RETURNING task_group_id,project_id,group_name,description`, c.ProjectID, c.Changes.Name, c.Changes.Description).Scan(&result.ID, &result.ProjectID, &result.Name, &result.Description)
	}
	if err != nil {
		return st.Group{}, pstError(err)
	}
	operation := "TASK_GROUP_CREATED"
	if update {
		operation = "TASK_GROUP_UPDATED"
	}
	var auditBefore any
	if before != nil {
		auditBefore = *before
	}
	if err = pstStructureAudit(ctx, tx, c.ActorID, result.ID, "TASK_GROUP", operation, auditBefore, result.GroupValues); err != nil {
		return st.Group{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return st.Group{}, pstCommitError(err)
	}
	return result, nil
}

func pstSpec(t st.TaskDetail) st.Spec {
	requirements := make([]st.RequirementValue, 0, len(t.Requirements))
	for _, r := range t.Requirements {
		requirements = append(requirements, r.RequirementValue)
	}
	return st.Spec{GroupID: t.GroupID, Name: t.Name, Description: t.Description, Criteria: t.Criteria, Estimate: t.Estimate, Priority: t.Priority, Requirements: requirements}
}
func pstLockStructureReferences(ctx context.Context, tx pgx.Tx, projectID int, current *st.TaskDetail, changes st.Spec) error {
	skills := map[int]int{}
	for _, r := range changes.Requirements {
		skills[r.SkillID] = 0
	}
	groups := map[int]bool{changes.GroupID: true}
	if current != nil {
		groups[current.GroupID] = true
		for _, r := range current.Requirements {
			skills[r.SkillID] = 0
		}
	}
	skillIDs := make([]int, 0, len(skills))
	for id := range skills {
		skillIDs = append(skillIDs, id)
	}
	sort.Ints(skillIDs)
	categories := map[int]bool{}
	for _, id := range skillIDs {
		var categoryID int
		err := tx.QueryRow(ctx, `SELECT category_id FROM public.skills WHERE skill_id=$1`, id).Scan(&categoryID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ps.ErrReferenceConflict
		}
		if err != nil {
			return pstError(err)
		}
		skills[id] = categoryID
		categories[categoryID] = true
	}
	categoryIDs := make([]int, 0, len(categories))
	for id := range categories {
		categoryIDs = append(categoryIDs, id)
	}
	sort.Ints(categoryIDs)
	for _, id := range categoryIDs {
		var found int
		err := tx.QueryRow(ctx, `SELECT category_id FROM public.skill_categories WHERE category_id=$1 FOR KEY SHARE`, id).Scan(&found)
		if errors.Is(err, pgx.ErrNoRows) {
			return ps.ErrReferenceConflict
		}
		if err != nil {
			return pstError(err)
		}
	}
	for _, id := range skillIDs {
		var categoryID int
		err := tx.QueryRow(ctx, `SELECT category_id FROM public.skills WHERE skill_id=$1 FOR KEY SHARE`, id).Scan(&categoryID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ps.ErrReferenceConflict
		}
		if err != nil {
			return pstError(err)
		}
		// Đổi nhóm sau snapshot không được xin thêm khóa nhóm thấp hơn, gây đảo thứ tự khóa.
		if categoryID != skills[id] {
			return ps.ErrReferenceConflict
		}
	}
	groupIDs := make([]int, 0, len(groups))
	for id := range groups {
		groupIDs = append(groupIDs, id)
	}
	sort.Ints(groupIDs)
	for _, id := range groupIDs {
		var found int
		err := tx.QueryRow(ctx, `SELECT task_group_id FROM public.task_groups WHERE task_group_id=$1 AND project_id=$2 FOR UPDATE`, id, projectID).Scan(&found)
		if errors.Is(err, pgx.ErrNoRows) {
			return ps.ErrReferenceConflict
		}
		if err != nil {
			return pstError(err)
		}
	}
	return nil
}

// CreateTask ghi PENDING_ASSIGNMENT, yêu cầu kỹ năng và lịch sử nguyên tử.
func (r *ProjectStructureRepository) CreateTask(ctx context.Context, c st.TaskCommand) (st.TaskDetail, error) {
	return r.mutateStructureTask(ctx, c, false)
}

// UpdateTask kiểm mốc phân công và Before, giữ ID requirement không bị loại.
func (r *ProjectStructureRepository) UpdateTask(ctx context.Context, c st.TaskCommand) (st.TaskDetail, error) {
	return r.mutateStructureTask(ctx, c, true)
}
func (r *ProjectStructureRepository) mutateStructureTask(ctx context.Context, c st.TaskCommand, update bool) (result st.TaskDetail, resultErr error) {
	c, err := st.ValidateTask(c, update)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ps.ErrUnavailable)
	defer cancel()
	defer pstDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, pstError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	a, err := pstLockParticipants(ctx, tx, c.ActorID, 0)
	if err != nil {
		return result, err
	}
	if update {
		c.ProjectID, err = pstStructureProjectID(ctx, tx, c.ID, c.ProjectID, true)
		if err != nil {
			return result, err
		}
	}
	p, err := pstReadProject(ctx, tx, c.ProjectID, true)
	if err != nil {
		return result, err
	}
	if err = pstStructureAccess(a, p, true); err != nil {
		return result, err
	}
	var current *st.TaskDetail
	if update {
		d, e := pstReadStructureTask(ctx, tx, c.ID, c.ProjectID)
		if e != nil {
			return result, e
		}
		current = &d
	}
	if err = pstLockStructureReferences(ctx, tx, c.ProjectID, current, c.Changes); err != nil {
		return result, err
	}
	if update {
		var id int
		err = tx.QueryRow(ctx, `SELECT task_id FROM public.tasks WHERE task_id=$1 AND project_id=$2 FOR UPDATE`, c.ID, c.ProjectID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ps.ErrNotFound
		}
		if err != nil {
			return result, pstError(err)
		}
		rows, e := tx.Query(ctx, `SELECT task_req_id FROM public.task_requirements WHERE task_id=$1 ORDER BY skill_id FOR UPDATE`, c.ID)
		if e != nil {
			return result, pstError(e)
		}
		for rows.Next() {
			var v int
			if e = rows.Scan(&v); e != nil {
				rows.Close()
				return result, pstError(e)
			}
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return result, pstError(e)
		}
		d, e := pstReadStructureTask(ctx, tx, c.ID, c.ProjectID)
		if e != nil {
			return result, e
		}
		current = &d
		if current.SpecFrozen || current.Status != "PENDING_ASSIGNMENT" {
			return result, ps.ErrSpecFrozen
		}
		before := pstSpec(*current)
		if !reflect.DeepEqual(before, c.Before) {
			return result, ps.ErrStale
		}
		if reflect.DeepEqual(before, c.Changes) {
			if err = tx.Commit(ctx); err != nil {
				return result, pstCommitError(err)
			}
			return *current, nil
		}
		_, err = tx.Exec(ctx, `UPDATE public.tasks SET task_group_id=$1,task_name=$2,description=$3,acceptance_criteria=$4,estimate_hours=$5::numeric,priority=$6,updated_at=now() WHERE task_id=$7`, c.Changes.GroupID, c.Changes.Name, c.Changes.Description, c.Changes.Criteria, c.Changes.Estimate, c.Changes.Priority, c.ID)
		if err != nil {
			return result, pstError(err)
		}
	} else {
		if c.StartDate != nil && (*c.StartDate < p.StartDate || *c.EndDate > p.EndDate) {
			return result, ps.ErrValidation
		}
		var code string
		err = tx.QueryRow(ctx, `UPDATE public.projects SET next_task_number=next_task_number+1 WHERE project_id=$1 AND next_task_number<=2147483647 RETURNING project_code || '-' || (next_task_number-1)::text`, c.ProjectID).Scan(&code)
		if errors.Is(err, pgx.ErrNoRows) {
			return result, ps.ErrValidation
		}
		if err != nil {
			return result, pstError(err)
		}
		err = tx.QueryRow(ctx, `INSERT INTO public.tasks(project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours,priority,planned_start_date,planned_end_date,original_start_date,original_end_date,status) VALUES($1,$2,$3,$4,$5,$6,$7::numeric,$8,$9::date,$10::date,$9::date,$10::date,'PENDING_ASSIGNMENT') RETURNING task_id`, c.ProjectID, c.Changes.GroupID, code, c.Changes.Name, c.Changes.Description, c.Changes.Criteria, c.Changes.Estimate, c.Changes.Priority, c.StartDate, c.EndDate).Scan(&c.ID)
		if err != nil {
			return result, pstError(err)
		}
	}
	if err = pstWriteRequirements(ctx, tx, c.ID, current, c.Changes.Requirements); err != nil {
		return result, err
	}
	if update {
		if err = pstStructureAudit(ctx, tx, c.ActorID, c.ID, "TASK", "TASK_SPEC_UPDATED", pstSpec(*current), c.Changes); err != nil {
			return result, err
		}
	} else {
		_, err = tx.Exec(ctx, `INSERT INTO public.task_status_history(task_id,actor_id,old_status,new_status) VALUES($1,$2,NULL,'PENDING_ASSIGNMENT')`, c.ID, c.ActorID)
		if err != nil {
			return result, pstError(err)
		}
	}
	result, err = pstReadStructureTask(ctx, tx, c.ID, c.ProjectID)
	if err != nil {
		return st.TaskDetail{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return st.TaskDetail{}, pstCommitError(err)
	}
	return result, nil
}
func pstWriteRequirements(ctx context.Context, tx pgx.Tx, taskID int, current *st.TaskDetail, changes []st.RequirementValue) error {
	old := map[int]st.RequirementValue{}
	if current != nil {
		for _, r := range current.Requirements {
			old[r.SkillID] = r.RequirementValue
		}
	}
	next := map[int]bool{}
	for _, r := range changes {
		next[r.SkillID] = true
	}
	if current != nil {
		for _, r := range current.Requirements {
			if !next[r.SkillID] {
				if _, err := tx.Exec(ctx, `DELETE FROM public.task_requirements WHERE task_id=$1 AND skill_id=$2`, taskID, r.SkillID); err != nil {
					return pstError(err)
				}
			}
		}
	}
	for _, r := range changes {
		previous, exists := old[r.SkillID]
		if exists {
			if previous == r {
				continue
			}
			if _, err := tx.Exec(ctx, `UPDATE public.task_requirements SET required_level=$1,weight=$2,is_mandatory=$3,updated_at=now() WHERE task_id=$4 AND skill_id=$5`, r.Level, r.Weight, r.Mandatory, taskID, r.SkillID); err != nil {
				return pstError(err)
			}
		} else {
			if _, err := tx.Exec(ctx, `INSERT INTO public.task_requirements(task_id,skill_id,required_level,weight,is_mandatory) VALUES($1,$2,$3,$4,$5)`, taskID, r.SkillID, r.Level, r.Weight, r.Mandatory); err != nil {
				return pstError(err)
			}
		}
	}
	return nil
}

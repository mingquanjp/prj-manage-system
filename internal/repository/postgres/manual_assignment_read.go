package postgres

import (
	"context"
	"errors"
	"sort"
	"time"

	ma "ai-staffing/internal/service/manualassignment"
	"github.com/jackc/pgx/v5"
)

// ManualAssignmentReadRepository chỉ đọc dữ liệu nghề nghiệp trong snapshot nhất quán.
type ManualAssignmentReadRepository struct {
	db      catalogDB
	timeout time.Duration
}

var _ ma.ReadRepository = (*ManualAssignmentReadRepository)(nil)

// NewManualAssignmentReadRepository giới hạn cả thời gian đọc và chờ kết nối.
func NewManualAssignmentReadRepository(db catalogDB, timeout time.Duration) (*ManualAssignmentReadRepository, error) {
	if db == nil || timeout <= 0 {
		return nil, ma.ErrValidation
	}
	return &ManualAssignmentReadRepository{db: db, timeout: timeout}, nil
}

func masDirectoryAccess(ctx context.Context, tx pgx.Tx, actorID int) error {
	actor, err := masReadActor(ctx, tx, actorID)
	if err != nil {
		return err
	}
	var allowed bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.projects WHERE pm_employee_id=$1 OR technical_lead_employee_id=$1)`, actor.employeeID).Scan(&allowed)
	if err != nil {
		return masError(err)
	}
	if !allowed {
		return ma.ErrForbidden
	}
	return nil
}

func masTaskAccess(ctx context.Context, tx pgx.Tx, q ma.TaskQuery) error {
	actor, err := masReadActor(ctx, tx, q.ActorID)
	if err != nil {
		return err
	}
	project, err := masReadProject(ctx, tx, q.ProjectID, false)
	if err != nil {
		return err
	}
	if err = masRequireLead(actor, project); err != nil {
		return err
	}
	if !pstOpenProject(project.Status) {
		return ma.ErrProjectNotEditable
	}
	return nil
}

const masPersonColumns = `e.employee_id,e.employee_code,e.fullname,dep.department_name,pos.position_name,lvl.job_level_name`
const masPeopleFrom = ` FROM public.employees e JOIN public.users u ON u.user_id=e.user_id
 LEFT JOIN public.departments dep ON dep.department_id=e.department_id
 LEFT JOIN public.positions pos ON pos.position_id=e.position_id
 LEFT JOIN public.job_levels lvl ON lvl.job_level_id=e.job_level_id`
const masEligiblePeople = `u.status='ACTIVE' AND NOT u.must_change_password AND e.employment_status='ACTIVE'`
const masLoadLateral = ` LEFT JOIN LATERAL(SELECT count(*) AS task_count,coalesce(sum(t.estimate_hours),0.00)::text AS estimate,
 count(DISTINCT t.project_id) AS project_count FROM public.tasks t JOIN public.projects p ON p.project_id=t.project_id
 WHERE t.current_assignee_id=e.employee_id AND t.status IN('ASSIGNED','IN_PROGRESS','PAUSED','PENDING_REVIEW') AND p.status IN('PLANNING','IN_PROGRESS')) load ON true`
const masPersonFilter = ` WHERE ` + masEligiblePeople + `
 AND (strpos(lower(e.employee_code),lower($1))>0 OR strpos(lower(e.fullname),lower($1))>0 OR strpos(lower(coalesce(pos.position_name,'')),lower($1))>0)
 AND ($2=0 OR e.department_id=$2) AND ($3=0 OR e.position_id=$3)
 AND ($4=0 OR EXISTS(SELECT 1 FROM public.employee_skills es WHERE es.employee_id=e.employee_id AND es.skill_id=$4
 AND ($5='' OR es.proficiency_level >= NULLIF($5,'')::public.proficiency_level)
 AND ($6::numeric IS NULL OR es.years_experience >= $6::numeric)))`

func masScanPerson(row pgx.Row) (ma.Person, error) {
	var p ma.Person
	err := row.Scan(&p.EmployeeID, &p.EmployeeCode, &p.Fullname, &p.Department, &p.Position, &p.JobLevel)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ma.ErrNotFound
	}
	return p, masError(err)
}
func masScanDirectoryRow(row pgx.Row) (ma.DirectoryRow, error) {
	var r ma.DirectoryRow
	err := row.Scan(&r.Person.EmployeeID, &r.Person.EmployeeCode, &r.Person.Fullname, &r.Person.Department, &r.Person.Position, &r.Person.JobLevel,
		&r.Load.OpenTaskCount, &r.Load.EstimateHours, &r.Load.OpenProjectCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ma.ErrNotFound
	}
	return r, masError(err)
}

// Directory không tải toàn bộ kỹ năng của từng dòng hoặc cấp quyền từ role hệ thống.
func (r *ManualAssignmentReadRepository) Directory(ctx context.Context, q ma.DirectoryQuery) (out ma.DirectoryPage, resultErr error) {
	q, err := ma.NormalizeDirectory(q)
	if err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	if err = masDirectoryAccess(ctx, tx, q.ActorID); err != nil {
		return out, err
	}
	out = ma.DirectoryPage{Items: []ma.DirectoryRow{}, Page: q.Page, PageSize: q.PageSize}
	args := []any{q.Search, q.DepartmentID, q.PositionID, q.SkillID, q.MinLevel, q.MinYears}
	if err = tx.QueryRow(ctx, `SELECT count(*)`+masPeopleFrom+masPersonFilter, args...).Scan(&out.Total); err != nil {
		return ma.DirectoryPage{}, masError(err)
	}
	args = append(args, q.PageSize, q.Offset())
	rows, err := tx.Query(ctx, `SELECT `+masPersonColumns+`,load.task_count,load.estimate,load.project_count`+masPeopleFrom+masLoadLateral+masPersonFilter+` ORDER BY e.employee_id LIMIT $7 OFFSET $8`, args...)
	if err != nil {
		return ma.DirectoryPage{}, masError(err)
	}
	for rows.Next() {
		item, e := masScanDirectoryRow(rows)
		if e != nil {
			rows.Close()
			return ma.DirectoryPage{}, e
		}
		out.Items = append(out.Items, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return ma.DirectoryPage{}, masError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.DirectoryPage{}, masError(err)
	}
	return out, nil
}

// Personnel không trả note kỹ năng hoặc thông tin liên hệ hành chính.
func (r *ManualAssignmentReadRepository) Personnel(ctx context.Context, q ma.DetailQuery) (out ma.DirectoryDetail, resultErr error) {
	paging, err := ma.NormalizeDirectory(ma.DirectoryQuery{ActorID: q.ActorID, Page: q.Page, PageSize: q.PageSize})
	if err != nil {
		return out, err
	}
	if !ma.ValidID(q.EmployeeID) {
		return out, ma.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	if err = masDirectoryAccess(ctx, tx, q.ActorID); err != nil {
		return out, err
	}
	row, err := masScanDirectoryRow(tx.QueryRow(ctx, `SELECT `+masPersonColumns+`,load.task_count,load.estimate,load.project_count`+masPeopleFrom+masLoadLateral+` WHERE e.employee_id=$1 AND `+masEligiblePeople, q.EmployeeID))
	if err != nil {
		return out, err
	}
	out.Person = row.Person
	out.Load = row.Load
	out.Skills = ma.SkillPage{Items: []ma.OfficialSkill{}, Page: paging.Page, PageSize: paging.PageSize}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM public.employee_skills WHERE employee_id=$1`, q.EmployeeID).Scan(&out.Skills.Total); err != nil {
		return ma.DirectoryDetail{}, masError(err)
	}
	rows, err := tx.Query(ctx, `SELECT es.skill_id,s.skill_name,es.proficiency_level::text,es.years_experience::text FROM public.employee_skills es JOIN public.skills s ON s.skill_id=es.skill_id WHERE es.employee_id=$1 ORDER BY es.skill_id LIMIT $2 OFFSET $3`, q.EmployeeID, paging.PageSize, paging.Offset())
	if err != nil {
		return ma.DirectoryDetail{}, masError(err)
	}
	for rows.Next() {
		var skill ma.OfficialSkill
		if err = rows.Scan(&skill.SkillID, &skill.SkillName, &skill.Level, &skill.YearsExperience); err != nil {
			rows.Close()
			return ma.DirectoryDetail{}, masError(err)
		}
		out.Skills.Items = append(out.Skills.Items, skill)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return ma.DirectoryDetail{}, masError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.DirectoryDetail{}, masError(err)
	}
	return out, nil
}

func masReadTaskState(ctx context.Context, tx pgx.Tx, projectID, taskID int) (ma.Spec, string, error) {
	var spec ma.Spec
	var status string
	var first *time.Time
	var current *int
	var open, anyAssignment bool
	err := tx.QueryRow(ctx, `SELECT task_id,project_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours::text,priority::text,planned_start_date::text,planned_end_date::text,status::text,current_assignee_id,first_assigned_at,
 EXISTS(SELECT 1 FROM public.assignments a WHERE a.task_id=t.task_id AND a.ended_at IS NULL),EXISTS(SELECT 1 FROM public.assignments a WHERE a.task_id=t.task_id)
 FROM public.tasks t WHERE task_id=$1 AND project_id=$2`, taskID, projectID).Scan(&spec.TaskID, &spec.ProjectID, &spec.TaskGroupID, &spec.TaskCode, &spec.TaskName, &spec.Description, &spec.AcceptanceCriteria, &spec.EstimateHours, &spec.Priority, &spec.PlannedStartDate, &spec.PlannedEndDate, &status, &current, &first, &open, &anyAssignment)
	if errors.Is(err, pgx.ErrNoRows) {
		return spec, "", ma.ErrNotFound
	}
	if err != nil {
		return spec, "", masError(err)
	}
	spec.Requirements = []ma.Requirement{}
	rows, err := tx.Query(ctx, `SELECT r.skill_id,s.skill_name,r.required_level::text,r.weight,r.is_mandatory FROM public.task_requirements r JOIN public.skills s ON s.skill_id=r.skill_id WHERE r.task_id=$1 ORDER BY r.skill_id`, taskID)
	if err != nil {
		return spec, "", masError(err)
	}
	for rows.Next() {
		var req ma.Requirement
		if err = rows.Scan(&req.SkillID, &req.SkillName, &req.RequiredLevel, &req.Weight, &req.IsMandatory); err != nil {
			rows.Close()
			return spec, "", masError(err)
		}
		spec.Requirements = append(spec.Requirements, req)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return spec, "", masError(err)
	}
	if current != nil || open {
		return spec, "TASK_ALREADY_ASSIGNED", nil
	}
	if first != nil || anyAssignment {
		return spec, "SPEC_FROZEN", nil
	}
	if status != "PENDING_ASSIGNMENT" {
		return spec, "TASK_NOT_ASSIGNABLE", nil
	}
	return spec, "", nil
}

func masReadMatches(ctx context.Context, tx pgx.Tx, spec ma.Spec, employeeID int) ([]ma.SkillMatch, error) {
	matches := []ma.SkillMatch{}
	rows, err := tx.Query(ctx, `SELECT r.skill_id,s.skill_name,r.required_level::text,r.is_mandatory,es.proficiency_level::text,es.years_experience::text,
 coalesce(es.proficiency_level>=r.required_level,false) FROM public.task_requirements r JOIN public.skills s ON s.skill_id=r.skill_id
 LEFT JOIN public.employee_skills es ON es.skill_id=r.skill_id AND es.employee_id=$2 WHERE r.task_id=$1 ORDER BY r.skill_id`, spec.TaskID, employeeID)
	if err != nil {
		return nil, masError(err)
	}
	for rows.Next() {
		var m ma.SkillMatch
		if err = rows.Scan(&m.SkillID, &m.SkillName, &m.RequiredLevel, &m.IsMandatory, &m.OfficialLevel, &m.YearsExperience, &m.MeetsLevel); err != nil {
			rows.Close()
			return nil, masError(err)
		}
		matches = append(matches, m)
	}
	rows.Close()
	return matches, masError(rows.Err())
}

func masAssignmentError(reason string) error {
	switch reason {
	case "TASK_ALREADY_ASSIGNED":
		return ma.ErrTaskAlreadyAssigned
	case "SPEC_FROZEN":
		return ma.ErrSpecFrozen
	case "TASK_NOT_ASSIGNABLE":
		return ma.ErrTaskNotAssignable
	}
	return nil
}

// Context vẫn đọc lượt giao sau confirm; đây không phải quyền gửi confirm mới.
func (r *ManualAssignmentReadRepository) Context(ctx context.Context, q ma.TaskQuery) (out ma.Context, resultErr error) {
	if err := ma.ValidateTaskQuery(q); err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	if err = masTaskAccess(ctx, tx, q); err != nil {
		return out, err
	}
	spec, blocked, err := masReadTaskState(ctx, tx, q.ProjectID, q.TaskID)
	if err != nil {
		return out, err
	}
	out.Spec = spec
	out.SpecFingerprint = ma.SpecFingerprint(spec)
	out.CanAssign = blocked == ""
	if blocked != "" {
		out.BlockedReason = &blocked
	}
	var assignmentID, employeeID, byID int
	var at time.Time
	var kind string
	err = tx.QueryRow(ctx, `SELECT assignment_id,employee_id,assigned_by_employee_id,assigned_at,assignment_type::text FROM public.assignments WHERE task_id=$1 AND ended_at IS NULL`, q.TaskID).Scan(&assignmentID, &employeeID, &byID, &at, &kind)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ma.Context{}, masError(err)
	}
	if err == nil {
		employee, e := masScanPerson(tx.QueryRow(ctx, `SELECT `+masPersonColumns+masPeopleFrom+` WHERE e.employee_id=$1`, employeeID))
		if e != nil {
			return ma.Context{}, e
		}
		by, e := masScanPerson(tx.QueryRow(ctx, `SELECT `+masPersonColumns+masPeopleFrom+` WHERE e.employee_id=$1`, byID))
		if e != nil {
			return ma.Context{}, e
		}
		out.CurrentAssignment = &ma.Assignment{AssignmentID: assignmentID, TaskID: q.TaskID, Employee: employee, AssignedBy: by, AssignedAt: at, AssignmentType: kind}
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.Context{}, masError(err)
	}
	return out, nil
}

// Candidates dùng lookup exact cùng phép lọc với list để không dựng sai before ngoài trang.
func (r *ManualAssignmentReadRepository) Candidates(ctx context.Context, q ma.CandidateQuery) (out ma.CandidatePage, resultErr error) {
	paging, err := ma.NormalizeDirectory(q.DirectoryQuery)
	if err != nil {
		return out, err
	}
	q.DirectoryQuery = paging
	if err = ma.ValidateTaskQuery(ma.TaskQuery{ActorID: q.ActorID, ProjectID: q.ProjectID, TaskID: q.TaskID}); err != nil {
		return out, err
	}
	if q.EmployeeID != 0 && !ma.ValidID(q.EmployeeID) {
		return out, ma.ErrValidation
	}
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	if err = masTaskAccess(ctx, tx, ma.TaskQuery{ActorID: q.ActorID, ProjectID: q.ProjectID, TaskID: q.TaskID}); err != nil {
		return out, err
	}
	spec, blocked, err := masReadTaskState(ctx, tx, q.ProjectID, q.TaskID)
	if err != nil {
		return out, err
	}
	if blocked != "" {
		return out, masAssignmentError(blocked)
	}
	out = ma.CandidatePage{Items: []ma.Candidate{}, Page: q.Page, PageSize: q.PageSize}
	filter := masPersonFilter + ` AND ($7=0 OR e.employee_id=$7) AND NOT EXISTS(SELECT 1 FROM public.projects p WHERE p.project_id=$8 AND p.technical_lead_employee_id=e.employee_id)`
	args := []any{q.Search, q.DepartmentID, q.PositionID, q.SkillID, q.MinLevel, q.MinYears, q.EmployeeID, q.ProjectID}
	if err = tx.QueryRow(ctx, `SELECT count(*)`+masPeopleFrom+filter, args...).Scan(&out.Total); err != nil {
		return ma.CandidatePage{}, masError(err)
	}
	args = append(args, q.PageSize, q.Offset())
	rows, err := tx.Query(ctx, `SELECT `+masPersonColumns+`,load.task_count,load.estimate,load.project_count`+masPeopleFrom+masLoadLateral+filter+` ORDER BY e.employee_id LIMIT $9 OFFSET $10`, args...)
	if err != nil {
		return ma.CandidatePage{}, masError(err)
	}
	people := []ma.DirectoryRow{}
	for rows.Next() {
		person, e := masScanDirectoryRow(rows)
		if e != nil {
			rows.Close()
			return ma.CandidatePage{}, e
		}
		people = append(people, person)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return ma.CandidatePage{}, masError(err)
	}
	for _, person := range people {
		matches, e := masReadMatches(ctx, tx, spec, person.Person.EmployeeID)
		if e != nil {
			return ma.CandidatePage{}, e
		}
		out.Items = append(out.Items, ma.Candidate{Person: person.Person, Load: person.Load, Skills: matches, SkillFingerprint: ma.SkillFingerprint(q.TaskID, person.Person.EmployeeID, matches), RequiresOverride: ma.RequiresOverride(matches)})
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.CandidatePage{}, masError(err)
	}
	return out, nil
}

// Preview không giữ chỗ task; dữ liệu nền và eligibility vẫn được kiểm lại khi confirm.
func (r *ManualAssignmentReadRepository) Preview(ctx context.Context, in ma.PreviewInput) (out ma.Preview, resultErr error) {
	items, err := ma.NormalizeDraft(in.ActorID, in.ProjectID, in.Items)
	if err != nil {
		return out, err
	}
	in.Items = items
	ctx, cancel := context.WithTimeoutCause(ctx, r.timeout, ma.ErrUnavailable)
	defer cancel()
	defer masDeadline(ctx, &resultErr)
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, masError(err)
	}
	defer rollbackAuthTransaction(ctx, tx)
	actor, err := masReadActor(ctx, tx, in.ActorID)
	if err != nil {
		return out, err
	}
	project, err := masReadProject(ctx, tx, in.ProjectID, false)
	if err != nil {
		return out, err
	}
	if err = masRequireLead(actor, project); err != nil {
		return out, err
	}
	if !pstOpenProject(project.Status) {
		return out, ma.ErrProjectNotEditable
	}
	// Kiểm mọi ID thuộc project trước lỗi từng dòng để không lộ task ngoài quyền.
	for _, item := range items {
		var exists bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.tasks WHERE task_id=$1 AND project_id=$2)`, item.TaskID, in.ProjectID).Scan(&exists); err != nil {
			return out, masError(err)
		}
		if !exists {
			return out, ma.ErrNotFound
		}
	}
	out = ma.Preview{ProjectID: in.ProjectID, People: []ma.PreviewPerson{}, Items: []ma.PreviewItem{}}
	tasksByEmployee := map[int][]int{}
	for _, item := range items {
		spec, blocked, e := masReadTaskState(ctx, tx, in.ProjectID, item.TaskID)
		if e != nil {
			return ma.Preview{}, e
		}
		if blocked != "" {
			return ma.Preview{}, masAssignmentError(blocked)
		}
		var eligible bool
		e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.employees e JOIN public.users u ON u.user_id=e.user_id WHERE e.employee_id=$1 AND `+masEligiblePeople+` AND e.employee_id<>$2)`, item.EmployeeID, *project.LeadID).Scan(&eligible)
		if e != nil {
			return ma.Preview{}, masError(e)
		}
		if !eligible {
			return ma.Preview{}, ma.ErrTargetIneligible
		}
		matches, e := masReadMatches(ctx, tx, spec, item.EmployeeID)
		if e != nil {
			return ma.Preview{}, e
		}
		if ma.SpecFingerprint(spec) != item.SpecFingerprint || ma.SkillFingerprint(item.TaskID, item.EmployeeID, matches) != item.SkillFingerprint {
			return ma.Preview{}, ma.ErrStale
		}
		out.Items = append(out.Items, ma.PreviewItem{TaskID: item.TaskID, EmployeeID: item.EmployeeID, Skills: matches, RequiresOverride: ma.RequiresOverride(matches), OverrideReasonProvided: item.AdjustReason != nil})
		tasksByEmployee[item.EmployeeID] = append(tasksByEmployee[item.EmployeeID], item.TaskID)
	}
	employeeIDs := []int{}
	for id := range tasksByEmployee {
		employeeIDs = append(employeeIDs, id)
	}
	sort.Ints(employeeIDs)
	for _, employeeID := range employeeIDs {
		var person ma.PreviewPerson
		person.EmployeeID = employeeID
		err = tx.QueryRow(ctx, `WITH current AS(SELECT count(*) AS n,coalesce(sum(t.estimate_hours),0.00) AS hours,count(DISTINCT t.project_id) AS projects,
 coalesce(bool_or(t.project_id=$2),false) AS in_project FROM public.tasks t JOIN public.projects p ON p.project_id=t.project_id
 WHERE t.current_assignee_id=$1 AND t.status IN('ASSIGNED','IN_PROGRESS','PAUSED','PENDING_REVIEW') AND p.status IN('PLANNING','IN_PROGRESS')),
 added AS(SELECT count(*) AS n,sum(estimate_hours) AS hours FROM public.tasks WHERE task_id=ANY($3::integer[]))
 SELECT current.n,current.hours::text,current.projects,added.n,added.hours::text,current.n+added.n,(current.hours+added.hours)::text,
 current.projects+CASE WHEN current.in_project THEN 0 ELSE 1 END FROM current CROSS JOIN added`, employeeID, in.ProjectID, tasksByEmployee[employeeID]).Scan(
			&person.CurrentLoad.OpenTaskCount, &person.CurrentLoad.EstimateHours, &person.CurrentLoad.OpenProjectCount, &person.AddedTaskCount, &person.AddedEstimateHours,
			&person.ProjectedLoad.OpenTaskCount, &person.ProjectedLoad.EstimateHours, &person.ProjectedLoad.OpenProjectCount)
		if err != nil {
			return ma.Preview{}, masError(err)
		}
		out.People = append(out.People, person)
	}
	if err = tx.QueryRow(ctx, `SELECT transaction_timestamp()`).Scan(&out.ObservedAt); err != nil {
		return ma.Preview{}, masError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return ma.Preview{}, masError(err)
	}
	return out, nil
}

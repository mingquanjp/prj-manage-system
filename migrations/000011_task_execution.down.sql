BEGIN;
SET LOCAL search_path = public, pg_catalog;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';
LOCK TABLE public.schema_migrations, public.users, public.employees, public.skills, public.tasks, public.projects, public.work_logs, public.assignments, public.task_groups, public.task_comments, public.task_requirements, public.recommendation_runs, public.task_status_history, public.recommendation_items, public.project_status_history, public.audit_events, public.notifications, public.idempotency_records, public.task_submissions IN ACCESS EXCLUSIVE MODE;

-- TEX-GUARD-BEGIN
DO $$
DECLARE
  tables text[] := ARRAY['task_submissions','tasks','projects','work_logs','assignments','task_groups','task_comments','task_requirements','recommendation_runs','task_status_history','recommendation_items','project_status_history'];
  actual jsonb;
  -- So inventory PG18 để không ALTER/DROP schema chưa được review.
  expected jsonb := $schema${
  "enums": {
    "join_source": ["MANUAL", "FROM_ASSIGNMENT"],
    "task_status": ["PENDING_ASSIGNMENT", "ASSIGNED", "IN_PROGRESS", "PENDING_REVIEW", "DONE", "CLOSED", "PAUSED", "CANCELLED"],
    "change_source": ["MANUAL", "SYSTEM"],
    "priority_level": ["LOW", "MEDIUM", "HIGH", "URGENT"],
    "project_status": ["PLANNING", "IN_PROGRESS", "COMPLETED", "CLOSED", "CANCELLED"],
    "assignment_type": ["MANUAL", "RECOMMENDED"],
    "proficiency_level": ["BASIC", "INTERMEDIATE", "ADVANCED", "EXPERT"]
  },
  "tables": {
    "tasks": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["acceptance_criteria", "text", true, "", "", null, "\"default\""],
        ["accepted_at", "timestamp with time zone", false, "", "", null, "-"],
        ["created_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["current_assignee_id", "integer", false, "", "", null, "-"],
        ["description", "text", true, "", "", null, "\"default\""],
        ["estimate_hours", "numeric(10,2)", true, "", "", null, "-"],
        ["first_assigned_at", "timestamp with time zone", false, "", "", null, "-"],
        ["original_end_date", "date", false, "", "", null, "-"],
        ["original_start_date", "date", false, "", "", null, "-"],
        ["planned_end_date", "date", false, "", "", null, "-"],
        ["planned_start_date", "date", false, "", "", null, "-"],
        ["priority", "priority_level", true, "", "", "'MEDIUM'::priority_level", "-"],
        ["project_id", "integer", true, "", "", null, "-"],
        ["status", "task_status", true, "", "", "'PENDING_ASSIGNMENT'::task_status", "-"],
        ["task_code", "character varying(41)", true, "", "", null, "\"default\""],
        ["task_group_id", "integer", true, "", "", null, "-"],
        ["task_id", "integer", true, "a", "", null, "-"],
        ["task_name", "character varying(150)", true, "", "", null, "\"default\""],
        ["updated_at", "timestamp with time zone", true, "", "", "now()", "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_tasks_assignee ON public.tasks USING btree (current_assignee_id)", true, true, true],
        ["CREATE INDEX idx_tasks_group ON public.tasks USING btree (task_group_id)", true, true, true],
        ["CREATE INDEX idx_tasks_project ON public.tasks USING btree (project_id, task_id)", true, true, true],
        ["CREATE INDEX idx_tasks_status ON public.tasks USING btree (status)", true, true, true],
        ["CREATE INDEX idx_tasks_workload ON public.tasks USING btree (current_assignee_id, status, project_id)", true, true, true],
        ["CREATE UNIQUE INDEX tasks_pkey ON public.tasks USING btree (task_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_tasks_code ON public.tasks USING btree (project_id, task_code)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_tasks_updated_at BEFORE UPDATE ON public.tasks FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["ck_pst_task_original_dates", "CHECK ((((original_start_date IS NULL) AND (original_end_date IS NULL)) OR ((original_start_date IS NOT NULL) AND (original_end_date IS NOT NULL) AND (original_start_date <= original_end_date) AND (planned_start_date IS NOT NULL))))", true, false, false],
        ["ck_pst_task_text", "CHECK ((msk_text_valid((task_code)::text, 41) AND msk_text_valid((task_name)::text, 150) AND msk_text_valid(description, 2000) AND msk_text_valid(acceptance_criteria, 2000)))", true, false, false],
        ["ck_tasks_dates", "CHECK ((((planned_start_date IS NULL) AND (planned_end_date IS NULL)) OR ((planned_start_date IS NOT NULL) AND (planned_end_date IS NOT NULL) AND (planned_start_date <= planned_end_date))))", true, false, false],
        ["ck_tasks_estimate", "CHECK ((estimate_hours > (0)::numeric))", true, false, false],
        ["fk_tasks_group_project", "FOREIGN KEY (task_group_id, project_id) REFERENCES task_groups(task_group_id, project_id)", true, false, false],
        ["tasks_current_assignee_id_fkey", "FOREIGN KEY (current_assignee_id) REFERENCES employees(employee_id)", true, false, false],
        ["tasks_pkey", "PRIMARY KEY (task_id)", true, false, false],
        ["tasks_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false, false],
        ["uq_tasks_code", "UNIQUE (project_id, task_code)", true, false, false]
      ]
    },
    "projects": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["created_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["description", "text", false, "", "", null, "\"default\""],
        ["next_task_number", "bigint", true, "", "", "1", "-"],
        ["note", "text", false, "", "", null, "\"default\""],
        ["original_end_date", "date", true, "", "", null, "-"],
        ["original_start_date", "date", true, "", "", null, "-"],
        ["planned_end_date", "date", true, "", "", null, "-"],
        ["pm_employee_id", "integer", true, "", "", null, "-"],
        ["priority", "priority_level", true, "", "", "'MEDIUM'::priority_level", "-"],
        ["project_code", "character varying(30)", true, "", "", null, "\"default\""],
        ["project_id", "integer", true, "a", "", null, "-"],
        ["project_name", "character varying(150)", true, "", "", null, "\"default\""],
        ["start_date", "date", true, "", "", null, "-"],
        ["status", "project_status", true, "", "", "'PLANNING'::project_status", "-"],
        ["technical_lead_employee_id", "integer", false, "", "", null, "-"],
        ["updated_at", "timestamp with time zone", true, "", "", "now()", "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_projects_pm ON public.projects USING btree (pm_employee_id)", true, true, true],
        ["CREATE INDEX idx_projects_status ON public.projects USING btree (status)", true, true, true],
        ["CREATE INDEX idx_projects_technical_lead ON public.projects USING btree (technical_lead_employee_id)", true, true, true],
        ["CREATE UNIQUE INDEX projects_pkey ON public.projects USING btree (project_id)", true, true, true],
        ["CREATE UNIQUE INDEX projects_project_code_key ON public.projects USING btree (project_code)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_projects_updated_at BEFORE UPDATE ON public.projects FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["ck_projects_dates", "CHECK ((planned_end_date >= start_date))", true, false, false],
        ["ck_pst_project_original_dates", "CHECK ((original_start_date <= original_end_date))", true, false, false],
        ["ck_pst_project_text", "CHECK ((msk_text_valid((project_code)::text, 30) AND msk_text_valid((project_name)::text, 150) AND ((description IS NULL) OR msk_text_valid(description, 5000)) AND ((note IS NULL) OR msk_text_valid(note, 5000))))", true, false, false],
        ["projects_next_task_number_check", "CHECK (((next_task_number >= 1) AND (next_task_number <= '2147483648'::bigint)))", true, false, false],
        ["projects_pkey", "PRIMARY KEY (project_id)", true, false, false],
        ["projects_pm_employee_id_fkey", "FOREIGN KEY (pm_employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["projects_project_code_key", "UNIQUE (project_code)", true, false, false],
        ["projects_technical_lead_employee_id_fkey", "FOREIGN KEY (technical_lead_employee_id) REFERENCES employees(employee_id)", true, false, false]
      ]
    },
    "work_logs": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["assignment_id", "integer", true, "", "", null, "-"],
        ["created_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["deleted_at", "timestamp with time zone", false, "", "", null, "-"],
        ["description", "text", true, "", "", null, "\"default\""],
        ["duration_minutes", "integer", true, "", "", null, "-"],
        ["over_daily_limit_reason", "text", false, "", "", null, "\"default\""],
        ["timelog_id", "integer", true, "a", "", null, "-"],
        ["updated_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["work_date", "date", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_work_logs_assignment_date ON public.work_logs USING btree (assignment_id, work_date) WHERE (deleted_at IS NULL)", true, true, true],
        ["CREATE UNIQUE INDEX uq_work_logs_assignment ON public.work_logs USING btree (timelog_id, assignment_id)", true, true, true],
        ["CREATE UNIQUE INDEX work_logs_pkey ON public.work_logs USING btree (timelog_id)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_work_logs_updated_at BEFORE UPDATE ON public.work_logs FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["uq_work_logs_assignment", "UNIQUE (timelog_id, assignment_id)", true, false, false],
        ["work_logs_assignment_id_fkey", "FOREIGN KEY (assignment_id) REFERENCES assignments(assignment_id)", true, false, false],
        ["work_logs_description_check", "CHECK ((description ~ '[^\t\n\u000b\f\r    -     　]'::text))", true, false, false],
        ["work_logs_duration_minutes_check", "CHECK (((duration_minutes >= 1) AND (duration_minutes <= 1440)))", true, false, false],
        ["work_logs_pkey", "PRIMARY KEY (timelog_id)", true, false, false]
      ]
    },
    "assignments": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["adjust_reason", "text", false, "", "", null, "\"default\""],
        ["assigned_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["assigned_by_employee_id", "integer", true, "", "", null, "-"],
        ["assignment_id", "integer", true, "a", "", null, "-"],
        ["assignment_type", "assignment_type", true, "", "", null, "-"],
        ["employee_id", "integer", true, "", "", null, "-"],
        ["end_reason", "text", false, "", "", null, "\"default\""],
        ["ended_at", "timestamp with time zone", false, "", "", null, "-"],
        ["ended_by", "integer", false, "", "", null, "-"],
        ["item_id", "integer", false, "", "", null, "-"],
        ["run_id", "integer", false, "", "", null, "-"],
        ["task_id", "integer", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_assignments_employee ON public.assignments USING btree (employee_id)", true, true, true],
        ["CREATE INDEX idx_assignments_task ON public.assignments USING btree (task_id, assigned_at DESC)", true, true, true],
        ["CREATE UNIQUE INDEX assignments_pkey ON public.assignments USING btree (assignment_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_assignments_open_task ON public.assignments USING btree (task_id) WHERE (ended_at IS NULL)", true, true, true],
        ["CREATE UNIQUE INDEX uq_assignments_task_employee ON public.assignments USING btree (assignment_id, task_id, employee_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_assignments_task ON public.assignments USING btree (assignment_id, task_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["assignments_assigned_by_employee_id_fkey", "FOREIGN KEY (assigned_by_employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["assignments_employee_id_fkey", "FOREIGN KEY (employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["assignments_pkey", "PRIMARY KEY (assignment_id)", true, false, false],
        ["assignments_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false, false],
        ["ck_mas_adjust_reason", "CHECK (((adjust_reason IS NULL) OR msk_text_valid(adjust_reason, 2000)))", true, false, false],
        ["ck_mas_assignment_ended", "CHECK (((((ended_at IS NULL) AND (ended_by IS NULL) AND (end_reason IS NULL)) OR ((ended_at IS NOT NULL) AND (ended_by IS NOT NULL) AND (end_reason IS NOT NULL) AND (ended_at >= assigned_at) AND (end_reason ~ '[^\t\n\u000b\f\r    -     　]'::text))) IS TRUE))", true, false, false],
        ["ck_mas_assignment_source", "CHECK (((((assignment_type = 'MANUAL'::assignment_type) AND (item_id IS NULL)) OR ((assignment_type = 'RECOMMENDED'::assignment_type) AND (run_id IS NOT NULL) AND (item_id IS NOT NULL))) IS TRUE))", true, false, false],
        ["fk_mas_assignment_ended_by", "FOREIGN KEY (ended_by) REFERENCES users(user_id)", true, false, false],
        ["fk_mas_assignment_item_employee", "FOREIGN KEY (item_id, run_id, employee_id) REFERENCES recommendation_items(item_id, run_id, employee_id)", true, false, false],
        ["fk_mas_assignment_run_task", "FOREIGN KEY (run_id, task_id) REFERENCES recommendation_runs(run_id, task_id)", true, false, false],
        ["uq_assignments_task", "UNIQUE (assignment_id, task_id)", true, false, false],
        ["uq_assignments_task_employee", "UNIQUE (assignment_id, task_id, employee_id)", true, false, false]
      ]
    },
    "task_groups": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["created_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["description", "text", false, "", "", null, "\"default\""],
        ["group_name", "character varying(150)", true, "", "", null, "\"default\""],
        ["project_id", "integer", true, "", "", null, "-"],
        ["task_group_id", "integer", true, "a", "", null, "-"],
        ["updated_at", "timestamp with time zone", true, "", "", "now()", "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_task_groups_project ON public.task_groups USING btree (project_id, task_group_id)", true, true, true],
        ["CREATE UNIQUE INDEX task_groups_pkey ON public.task_groups USING btree (task_group_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_task_groups_name ON public.task_groups USING btree (project_id, group_name)", true, true, true],
        ["CREATE UNIQUE INDEX uq_task_groups_project ON public.task_groups USING btree (task_group_id, project_id)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_task_groups_updated_at BEFORE UPDATE ON public.task_groups FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["ck_pst_group_text", "CHECK ((msk_text_valid((group_name)::text, 150) AND ((description IS NULL) OR msk_text_valid(description, 5000))))", true, false, false],
        ["task_groups_pkey", "PRIMARY KEY (task_group_id)", true, false, false],
        ["task_groups_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false, false],
        ["uq_task_groups_name", "UNIQUE (project_id, group_name)", true, false, false],
        ["uq_task_groups_project", "UNIQUE (task_group_id, project_id)", true, false, false]
      ]
    },
    "task_comments": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["comment_id", "integer", true, "a", "", null, "-"],
        ["content", "text", true, "", "", null, "\"default\""],
        ["created_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["employee_id", "integer", true, "", "", null, "-"],
        ["task_id", "integer", true, "", "", null, "-"],
        ["updated_at", "timestamp with time zone", true, "", "", "now()", "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_task_comments_task ON public.task_comments USING btree (task_id, created_at)", true, true, true],
        ["CREATE UNIQUE INDEX task_comments_pkey ON public.task_comments USING btree (comment_id)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_task_comments_updated_at BEFORE UPDATE ON public.task_comments FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["task_comments_employee_id_fkey", "FOREIGN KEY (employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["task_comments_pkey", "PRIMARY KEY (comment_id)", true, false, false],
        ["task_comments_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false, false]
      ]
    },
    "task_submissions": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["assignment_id", "integer", true, "", "", null, "-"],
        ["employee_id", "integer", true, "", "", null, "-"],
        ["evidence_links", "jsonb", true, "", "", "'[]'::jsonb", "-"],
        ["log_snapshot", "jsonb", true, "", "", null, "-"],
        ["result_summary", "text", true, "", "", null, "\"default\""],
        ["review_comment", "text", false, "", "", null, "\"default\""],
        ["review_result", "text", false, "", "", null, "\"default\""],
        ["reviewed_at", "timestamp with time zone", false, "", "", null, "-"],
        ["reviewed_by_employee_id", "integer", false, "", "", null, "-"],
        ["submission_id", "integer", true, "a", "", null, "-"],
        ["submitted_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["submitted_by", "integer", true, "", "", null, "-"],
        ["task_id", "integer", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_task_submissions_assignment ON public.task_submissions USING btree (assignment_id, submitted_at DESC, submission_id DESC)", true, true, true],
        ["CREATE INDEX idx_task_submissions_task ON public.task_submissions USING btree (task_id, submitted_at DESC, submission_id DESC)", true, true, true],
        ["CREATE UNIQUE INDEX task_submissions_pkey ON public.task_submissions USING btree (submission_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_task_submissions_accepted ON public.task_submissions USING btree (task_id) WHERE (review_result = 'ACCEPTED'::text)", true, true, true],
        ["CREATE UNIQUE INDEX uq_task_submissions_assignment ON public.task_submissions USING btree (submission_id, assignment_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["ck_tex_submission_links", "CHECK ((tex_evidence_links_valid(evidence_links) IS TRUE))", true, false, false],
        ["ck_tex_submission_review", "CHECK (((((review_result IS NULL) AND (reviewed_by_employee_id IS NULL) AND (reviewed_at IS NULL) AND (review_comment IS NULL)) OR ((review_result = ANY (ARRAY['ACCEPTED'::text, 'REJECTED'::text])) AND (reviewed_by_employee_id IS NOT NULL) AND (reviewed_at IS NOT NULL) AND (reviewed_at >= submitted_at) AND (((review_result = 'REJECTED'::text) AND msk_text_valid(review_comment, 2000)) OR ((review_result = 'ACCEPTED'::text) AND ((review_comment IS NULL) OR msk_text_valid(review_comment, 2000)))))) IS TRUE))", true, false, false],
        ["ck_tex_submission_snapshot", "CHECK ((tex_snapshot_valid(log_snapshot, assignment_id) IS TRUE))", true, false, false],
        ["ck_tex_submission_summary", "CHECK ((msk_text_valid(result_summary, 2000) IS TRUE))", true, false, false],
        ["fk_tex_submission_assignment", "FOREIGN KEY (assignment_id, task_id, employee_id) REFERENCES assignments(assignment_id, task_id, employee_id)", true, false, false],
        ["task_submissions_pkey", "PRIMARY KEY (submission_id)", true, false, false],
        ["task_submissions_reviewed_by_employee_id_fkey", "FOREIGN KEY (reviewed_by_employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["task_submissions_submitted_by_fkey", "FOREIGN KEY (submitted_by) REFERENCES users(user_id)", true, false, false],
        ["uq_task_submissions_assignment", "UNIQUE (submission_id, assignment_id)", true, false, false]
      ]
    },
    "task_requirements": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["created_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["is_mandatory", "boolean", true, "", "", null, "-"],
        ["required_level", "proficiency_level", true, "", "", null, "-"],
        ["skill_id", "integer", true, "", "", null, "-"],
        ["task_id", "integer", true, "", "", null, "-"],
        ["task_req_id", "integer", true, "a", "", null, "-"],
        ["updated_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["weight", "smallint", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_task_requirements_skill ON public.task_requirements USING btree (skill_id)", true, true, true],
        ["CREATE UNIQUE INDEX task_requirements_pkey ON public.task_requirements USING btree (task_req_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_task_requirements ON public.task_requirements USING btree (task_id, skill_id)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_task_requirements_updated_at BEFORE UPDATE ON public.task_requirements FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["ck_task_req_weight", "CHECK (((weight >= 1) AND (weight <= 5)))", true, false, false],
        ["task_requirements_pkey", "PRIMARY KEY (task_req_id)", true, false, false],
        ["task_requirements_skill_id_fkey", "FOREIGN KEY (skill_id) REFERENCES skills(skill_id)", true, false, false],
        ["task_requirements_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false, false],
        ["uq_task_requirements", "UNIQUE (task_id, skill_id)", true, false, false]
      ]
    },
    "recommendation_runs": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["engine_version", "character varying(30)", true, "", "", null, "\"default\""],
        ["generated_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["generated_by_employee_id", "integer", true, "", "", null, "-"],
        ["params", "jsonb", true, "", "", "'{}'::jsonb", "-"],
        ["run_id", "integer", true, "a", "", null, "-"],
        ["task_id", "integer", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_recommendation_runs_task ON public.recommendation_runs USING btree (task_id, generated_at DESC)", true, true, true],
        ["CREATE UNIQUE INDEX recommendation_runs_pkey ON public.recommendation_runs USING btree (run_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_recommendation_runs_task ON public.recommendation_runs USING btree (run_id, task_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["recommendation_runs_generated_by_employee_id_fkey", "FOREIGN KEY (generated_by_employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["recommendation_runs_pkey", "PRIMARY KEY (run_id)", true, false, false],
        ["recommendation_runs_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false, false],
        ["uq_recommendation_runs_task", "UNIQUE (run_id, task_id)", true, false, false]
      ]
    },
    "task_status_history": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["actor_id", "integer", true, "", "", null, "-"],
        ["history_id", "integer", true, "a", "", null, "-"],
        ["new_status", "task_status", true, "", "", null, "-"],
        ["occurred_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["old_status", "task_status", false, "", "", null, "-"],
        ["reason", "text", false, "", "", null, "\"default\""],
        ["task_id", "integer", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_task_status_history_task ON public.task_status_history USING btree (task_id, occurred_at, history_id)", true, true, true],
        ["CREATE UNIQUE INDEX task_status_history_pkey ON public.task_status_history USING btree (history_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["ck_pst_task_transition", "CHECK (((old_status IS NULL) OR (old_status <> new_status)))", true, false, false],
        ["fk_pst_task_history_actor", "FOREIGN KEY (actor_id) REFERENCES users(user_id)", true, false, false],
        ["task_status_history_pkey", "PRIMARY KEY (history_id)", true, false, false],
        ["task_status_history_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false, false]
      ]
    },
    "recommendation_items": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["current_workload", "numeric(10,2)", true, "", "", "0", "-"],
        ["employee_id", "integer", true, "", "", null, "-"],
        ["explanation", "text", true, "", "", null, "\"default\""],
        ["is_selected", "boolean", true, "", "", "false", "-"],
        ["item_id", "integer", true, "a", "", null, "-"],
        ["matched_skills", "jsonb", true, "", "", "'[]'::jsonb", "-"],
        ["matching_score", "numeric(5,2)", true, "", "", null, "-"],
        ["missing_skills", "jsonb", true, "", "", "'[]'::jsonb", "-"],
        ["perf_score", "numeric(5,2)", false, "", "", null, "-"],
        ["rank_no", "integer", true, "", "", null, "-"],
        ["run_id", "integer", true, "", "", null, "-"],
        ["skill_score", "numeric(5,2)", true, "", "", null, "-"],
        ["workload_score", "numeric(5,2)", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_recommendation_items_run ON public.recommendation_items USING btree (run_id, rank_no)", true, true, true],
        ["CREATE UNIQUE INDEX recommendation_items_pkey ON public.recommendation_items USING btree (item_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_recommendation_items ON public.recommendation_items USING btree (run_id, employee_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_recommendation_items_run_employee ON public.recommendation_items USING btree (item_id, run_id, employee_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["ck_recommendation_rank", "CHECK ((rank_no > 0))", true, false, false],
        ["recommendation_items_employee_id_fkey", "FOREIGN KEY (employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["recommendation_items_pkey", "PRIMARY KEY (item_id)", true, false, false],
        ["recommendation_items_run_id_fkey", "FOREIGN KEY (run_id) REFERENCES recommendation_runs(run_id) ON DELETE CASCADE", true, false, false],
        ["uq_recommendation_items", "UNIQUE (run_id, employee_id)", true, false, false],
        ["uq_recommendation_items_run_employee", "UNIQUE (item_id, run_id, employee_id)", true, false, false]
      ]
    },
    "project_status_history": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["actor_id", "integer", true, "", "", null, "-"],
        ["history_id", "integer", true, "a", "", null, "-"],
        ["new_status", "project_status", true, "", "", null, "-"],
        ["occurred_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["old_status", "project_status", false, "", "", null, "-"],
        ["project_id", "integer", true, "", "", null, "-"],
        ["reason", "text", false, "", "", null, "\"default\""]
      ],
      "indexes": [
        ["CREATE INDEX idx_project_status_history_project ON public.project_status_history USING btree (project_id, occurred_at, history_id)", true, true, true],
        ["CREATE UNIQUE INDEX project_status_history_pkey ON public.project_status_history USING btree (history_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["ck_pst_project_transition", "CHECK (((old_status IS NULL) OR (old_status <> new_status)))", true, false, false],
        ["project_status_history_actor_id_fkey", "FOREIGN KEY (actor_id) REFERENCES users(user_id)", true, false, false],
        ["project_status_history_pkey", "PRIMARY KEY (history_id)", true, false, false],
        ["project_status_history_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false, false]
      ]
    }
  },
  "inbound": [
    ["assignments", "assignments_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false],
    ["assignments", "fk_mas_assignment_item_employee", "FOREIGN KEY (item_id, run_id, employee_id) REFERENCES recommendation_items(item_id, run_id, employee_id)", true, false],
    ["assignments", "fk_mas_assignment_run_task", "FOREIGN KEY (run_id, task_id) REFERENCES recommendation_runs(run_id, task_id)", true, false],
    ["project_status_history", "project_status_history_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false],
    ["recommendation_items", "recommendation_items_run_id_fkey", "FOREIGN KEY (run_id) REFERENCES recommendation_runs(run_id) ON DELETE CASCADE", true, false],
    ["recommendation_runs", "recommendation_runs_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false],
    ["task_comments", "task_comments_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false],
    ["task_groups", "task_groups_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false],
    ["task_requirements", "task_requirements_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false],
    ["tasks", "fk_tasks_group_project", "FOREIGN KEY (task_group_id, project_id) REFERENCES task_groups(task_group_id, project_id)", true, false],
    ["tasks", "tasks_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false],
    ["task_status_history", "task_status_history_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false],
    ["task_submissions", "fk_tex_submission_assignment", "FOREIGN KEY (assignment_id, task_id, employee_id) REFERENCES assignments(assignment_id, task_id, employee_id)", true, false],
    ["work_logs", "work_logs_assignment_id_fkey", "FOREIGN KEY (assignment_id) REFERENCES assignments(assignment_id)", true, false]
  ],
  "text_validator": "CREATE OR REPLACE FUNCTION public.msk_text_valid(value text, max_length integer)\n RETURNS boolean\n LANGUAGE sql\n IMMUTABLE\n SET search_path TO 'pg_catalog'\nAS $function$\n  SELECT (value IS NOT NULL AND length(value) BETWEEN 1 AND max_length\n    AND value !~ U&'^[\\0009\\000A\\000B\\000C\\000D\\0020\\0085\\00A0\\1680\\2000-\\200A\\2028\\2029\\202F\\205F\\3000]|[\\0009\\000A\\000B\\000C\\000D\\0020\\0085\\00A0\\1680\\2000-\\200A\\2028\\2029\\202F\\205F\\3000]$') IS TRUE\n$function$\n",
  "links_validator": "CREATE OR REPLACE FUNCTION public.tex_evidence_links_valid(links jsonb)\n RETURNS boolean\n LANGUAGE plpgsql\n IMMUTABLE\n SET search_path TO 'pg_catalog'\nAS $function$\nDECLARE\n  item jsonb;\n  link text;\nBEGIN\n  IF links IS NULL OR jsonb_typeof(links) IS DISTINCT FROM 'array' THEN RETURN false; END IF;\n  IF jsonb_array_length(links)>10 THEN RETURN false; END IF;\n  FOR item IN SELECT value FROM jsonb_array_elements(links) LOOP\n    IF jsonb_typeof(item) IS DISTINCT FROM 'string' THEN RETURN false; END IF;\n    link := item #>> '{}';\n    IF length(link) NOT BETWEEN 1 AND 2048\n      OR link !~* '^https?://(\\[[^/?#@\\\\]+\\]|[^/?#@:\\[\\]\\\\]+)(:[0-9]*)?([/?#].*)?$'\n      OR link ~ U&'[\\0001-\\0020\\007F-\\00A0\\1680\\2000-\\200A\\2028\\2029\\202F\\205F\\3000]' THEN RETURN false; END IF;\n  END LOOP;\n  RETURN true;\nEND\n$function$\n",
  "snapshot_validator": "CREATE OR REPLACE FUNCTION public.tex_snapshot_valid(snapshot jsonb, parent_assignment_id integer)\n RETURNS boolean\n LANGUAGE plpgsql\n IMMUTABLE\n SET search_path TO 'pg_catalog'\nAS $function$\nDECLARE\n  item jsonb;\n  number_value numeric;\n  date_value date;\n  field_name text;\nBEGIN\n  IF snapshot IS NULL OR parent_assignment_id IS NULL OR jsonb_typeof(snapshot) IS DISTINCT FROM 'object' THEN RETURN false; END IF;\n  IF NOT snapshot ?& ARRAY['schema_version','logs'] OR (SELECT count(*) FROM jsonb_object_keys(snapshot))<>2\n    OR jsonb_typeof(snapshot->'schema_version') IS DISTINCT FROM 'number'\n    OR snapshot->'schema_version'<>'2'::jsonb\n    OR jsonb_typeof(snapshot->'logs') IS DISTINCT FROM 'array' THEN RETURN false; END IF;\n  FOR item IN SELECT value FROM jsonb_array_elements(snapshot->'logs') LOOP\n    IF jsonb_typeof(item) IS DISTINCT FROM 'object' THEN RETURN false; END IF;\n    IF NOT item ?& ARRAY['timelog_id','assignment_id','work_date','duration_minutes','description','over_daily_limit_reason']\n      OR (SELECT count(*) FROM jsonb_object_keys(item))<>6 THEN RETURN false; END IF;\n    FOREACH field_name IN ARRAY ARRAY['timelog_id','assignment_id','duration_minutes'] LOOP\n      IF jsonb_typeof(item->field_name) IS DISTINCT FROM 'number' THEN RETURN false; END IF;\n      number_value := (item->>field_name)::numeric;\n      IF number_value<>trunc(number_value) OR number_value<1 OR number_value>2147483647 THEN RETURN false; END IF;\n    END LOOP;\n    IF (item->>'assignment_id')::numeric<>parent_assignment_id\n      OR (item->>'duration_minutes')::numeric>1440\n      OR jsonb_typeof(item->'work_date') IS DISTINCT FROM 'string'\n      OR (item->>'work_date') !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$'\n      OR jsonb_typeof(item->'description') IS DISTINCT FROM 'string'\n      OR NOT ((item->>'description') ~ U&'[^\\0009\\000A\\000B\\000C\\000D\\0020\\0085\\00A0\\1680\\2000-\\200A\\2028\\2029\\202F\\205F\\3000]')\n      OR jsonb_typeof(item->'over_daily_limit_reason') NOT IN('null','string') THEN RETURN false; END IF;\n    date_value := (item->>'work_date')::date;\n    IF to_char(date_value,'YYYY-MM-DD')<>item->>'work_date' THEN RETURN false; END IF;\n  END LOOP;\n  RETURN true;\nEXCEPTION WHEN data_exception THEN RETURN false;\nEND\n$function$\n",
  "updated_at_validator": "CREATE OR REPLACE FUNCTION public.set_updated_at()\n RETURNS trigger\n LANGUAGE plpgsql\nAS $function$\nBEGIN\n    NEW.updated_at = now();\n    RETURN NEW;\nEND;\n$function$\n"
}$schema$::jsonb;
BEGIN
  PERFORM set_config('search_path','public, pg_catalog',true);
  SELECT (
WITH scope AS (
 SELECT c.oid,c.relname,c.relkind,c.relrowsecurity,c.relforcerowsecurity FROM pg_class c
 JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relname = ANY(ARRAY[
 'task_submissions','projects','task_groups','tasks','task_requirements','assignments',
 'task_status_history','task_comments','work_logs','recommendation_runs','recommendation_items','project_status_history'])
)
SELECT jsonb_build_object(
 'updated_at_validator',(SELECT pg_get_functiondef(to_regprocedure('public.set_updated_at()'))),
 'snapshot_validator',(SELECT pg_get_functiondef(to_regprocedure('public.tex_snapshot_valid(jsonb,integer)'))),
 'links_validator',(SELECT pg_get_functiondef(to_regprocedure('public.tex_evidence_links_valid(jsonb)'))),
 'text_validator',(SELECT pg_get_functiondef(to_regprocedure('public.msk_text_valid(text,integer)'))),
 'tables',(SELECT jsonb_object_agg(s.relname,jsonb_build_object(
 'kind',s.relkind,'rls',s.relrowsecurity,'force_rls',s.relforcerowsecurity,
 'columns',(SELECT jsonb_agg(jsonb_build_array(a.attname,format_type(a.atttypid,a.atttypmod),a.attnotnull,a.attidentity,a.attgenerated,pg_get_expr(d.adbin,d.adrelid),a.attcollation::regcollation::text) ORDER BY a.attname)
 FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum WHERE a.attrelid=s.oid AND a.attnum>0 AND NOT a.attisdropped),
 'constraints',(SELECT jsonb_agg(jsonb_build_array(c.conname,pg_get_constraintdef(c.oid),c.convalidated,c.condeferrable,c.condeferred) ORDER BY c.conname) FROM pg_constraint c WHERE c.conrelid=s.oid AND c.contype<>'n'),
 'indexes',(SELECT jsonb_agg(jsonb_build_array(pg_get_indexdef(i.indexrelid),i.indisvalid,i.indisready,i.indislive) ORDER BY pg_get_indexdef(i.indexrelid)) FROM pg_index i WHERE i.indrelid=s.oid),
 'triggers',(SELECT jsonb_agg(jsonb_build_array(pg_get_triggerdef(t.oid),t.tgenabled) ORDER BY t.tgname) FROM pg_trigger t WHERE t.tgrelid=s.oid AND NOT t.tgisinternal))) FROM scope s),
 'inbound',(SELECT jsonb_agg(jsonb_build_array(c.conrelid::regclass::text,c.conname,pg_get_constraintdef(c.oid),c.convalidated,c.condeferrable) ORDER BY c.conrelid::regclass::text,c.conname) FROM pg_constraint c WHERE c.contype='f' AND c.confrelid IN(SELECT oid FROM scope)),
 'enums',(SELECT jsonb_object_agg(typname,labels) FROM (SELECT t.typname,jsonb_agg(e.enumlabel ORDER BY e.enumsortorder) labels FROM pg_type t JOIN pg_enum e ON e.enumtypid=t.oid JOIN pg_namespace n ON n.oid=t.typnamespace WHERE n.nspname='public' AND t.typname IN('task_status','project_status','priority_level','proficiency_level','change_source','assignment_type','join_source') GROUP BY t.typname) x)
)
  ) INTO actual;
  IF actual IS DISTINCT FROM expected OR current_schema()<>'public'
    OR current_setting('server_version_num')::integer NOT BETWEEN 180000 AND 189999
    OR NOT (SELECT count(*)=1 AND COALESCE(bool_and((version=11 AND NOT dirty) OR (version=10 AND dirty)),false)
      FROM public.schema_migrations)
    OR NOT (SELECT c.relkind='r' AND pg_get_userbyid(c.relowner)=current_user
      FROM pg_class c WHERE c.oid='public.schema_migrations'::regclass)
    OR NOT (SELECT count(*)=2 AND bool_and(a.attnotnull AND a.attidentity='' AND a.attgenerated=''
        AND ((a.attname='version' AND a.atttypid='bigint'::regtype)
          OR (a.attname='dirty' AND a.atttypid='boolean'::regtype)))
      FROM pg_attribute a WHERE a.attrelid='public.schema_migrations'::regclass
        AND a.attnum>0 AND NOT a.attisdropped)
    OR to_regtype('public.mas_assignment_type_old') IS NOT NULL
    OR EXISTS(SELECT 1 FROM unnest(ARRAY['project_members','project_members_project_member_id_seq','project_members_pkey','uq_project_members','idx_project_members_employee']) name WHERE to_regclass('public.'||name) IS NOT NULL)
    OR to_regtype('public._mas_assignment_type_old') IS NOT NULL
    OR to_regtype('public.project_members') IS NOT NULL
    OR to_regtype('public._project_members') IS NOT NULL
    OR to_regclass('public.project_members') IS NOT NULL
    OR to_regclass('public.idx_work_logs_task') IS NOT NULL
    OR to_regclass('public.idx_work_logs_employee') IS NOT NULL
    OR EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
      WHERE n.nspname='public' AND c.relname=ANY(tables) AND pg_get_userbyid(c.relowner)<>current_user)
    OR EXISTS(SELECT 1 FROM pg_policy WHERE polrelid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_inherits WHERE inhrelid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name)
      OR inhparent IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_rewrite r JOIN pg_depend d ON d.classid='pg_rewrite'::regclass AND d.objid=r.oid
      WHERE d.refclassid='pg_class'::regclass AND d.refobjid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
      WHERE n.nspname NOT IN('pg_catalog','information_schema')
      AND p.oid NOT IN('public.tex_snapshot_valid(jsonb,integer)'::regprocedure,'public.tex_evidence_links_valid(jsonb)'::regprocedure)
      AND p.prosrc ~* '\m(tex_snapshot_valid|tex_evidence_links_valid|task_submissions|projects|project_members|task_groups|tasks|task_requirements|assignments|task_status_history|task_comments|work_logs|recommendation_runs|recommendation_items|project_status_history|task_status|assignment_type|join_source)\M')
    OR EXISTS(SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
      WHERE n.nspname='public' AND p.proname IN('tex_snapshot_valid','tex_evidence_links_valid')
      AND (pg_get_userbyid(p.proowner)<>current_user OR p.oid NOT IN(
        'public.tex_snapshot_valid(jsonb,integer)'::regprocedure,'public.tex_evidence_links_valid(jsonb)'::regprocedure)))
    OR EXISTS(SELECT 1 FROM pg_depend d WHERE d.refclassid='pg_proc'::regclass
      AND d.refobjid IN('public.tex_snapshot_valid(jsonb,integer)'::regprocedure,'public.tex_evidence_links_valid(jsonb)'::regprocedure)
      AND NOT(d.classid='pg_constraint'::regclass AND d.objid IN(SELECT oid FROM pg_constraint
        WHERE conrelid='public.task_submissions'::regclass AND conname IN('ck_tex_submission_links','ck_tex_submission_snapshot'))))
    OR EXISTS(SELECT 1 FROM pg_depend d WHERE d.refclassid='pg_type'::regclass
      AND d.refobjid IN('public.assignment_type'::regtype,(SELECT typarray FROM pg_type WHERE oid='public.assignment_type'::regtype))
      AND d.deptype='n' AND NOT(
        (d.classid='pg_class'::regclass AND d.objid='public.assignments'::regclass)
        OR (d.classid='pg_constraint'::regclass AND d.objid IN(SELECT oid FROM pg_constraint
          WHERE conrelid='public.assignments'::regclass AND conname='ck_mas_assignment_source'))))
    OR EXISTS(SELECT 1 FROM pg_depend d JOIN pg_class c ON d.refobjid IN(c.reltype,
      (SELECT typarray FROM pg_type WHERE oid=c.reltype))
      WHERE d.refclassid='pg_type'::regclass AND d.deptype='n'
      AND c.oid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_depend d WHERE d.refclassid='pg_class'::regclass
      AND d.refobjid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name)
      AND d.deptype='n' AND d.classid NOT IN('pg_constraint'::regclass,'pg_class'::regclass,'pg_attrdef'::regclass,'pg_trigger'::regclass)) THEN
    RAISE EXCEPTION 'TEX: schema hoặc dependency cần review';
  END IF;

  IF EXISTS(SELECT 1 FROM public.task_submissions)
    OR EXISTS(SELECT 1 FROM public.work_logs)
    OR EXISTS(SELECT 1 FROM public.tasks WHERE status NOT IN('PENDING_ASSIGNMENT','ASSIGNED') OR accepted_at IS NOT NULL)
    OR EXISTS(SELECT 1 FROM public.projects WHERE status NOT IN('PLANNING','IN_PROGRESS'))
    OR EXISTS(SELECT 1 FROM public.assignments WHERE ended_at IS NOT NULL)
    OR EXISTS(SELECT 1 FROM public.task_status_history WHERE
      ((old_status IS NULL AND new_status='PENDING_ASSIGNMENT')
        OR (old_status='PENDING_ASSIGNMENT' AND new_status='ASSIGNED')) IS NOT TRUE)
    OR EXISTS(SELECT 1 FROM public.project_status_history WHERE
      ((old_status IS NULL AND new_status='PLANNING')
        OR (old_status='PLANNING' AND new_status='IN_PROGRESS')) IS NOT TRUE)
    OR EXISTS(SELECT 1 FROM public.idempotency_records WHERE operation LIKE 'TEX\_%' ESCAPE '\')
    OR EXISTS(SELECT 1 FROM public.notifications WHERE resource_type='TASK_SUBMISSION'
      OR notification_type IN('TASK_SUBMITTED','TASK_CHANGES_REQUESTED','TASK_ACCEPTED'))
    OR EXISTS(SELECT 1 FROM public.audit_events WHERE entity_type='TASK_SUBMISSION' OR operation LIKE 'TEX\_%' ESCAPE '\') THEN
    RAISE EXCEPTION 'TEX: dữ liệu thực hiện cần mapping được review';
  END IF;

  -- Không suy lại lượt giao hoặc lịch sử khi nguồn MAS không còn khớp.
  IF EXISTS(SELECT 1 FROM public.tasks t LEFT JOIN public.assignments a ON a.task_id=t.task_id AND a.ended_at IS NULL
    WHERE (t.status='PENDING_ASSIGNMENT' AND (a.assignment_id IS NOT NULL OR t.current_assignee_id IS NOT NULL OR t.first_assigned_at IS NOT NULL))
      OR (t.status='ASSIGNED' AND (a.assignment_id IS NULL OR t.current_assignee_id IS DISTINCT FROM a.employee_id
        OR t.first_assigned_at IS DISTINCT FROM a.assigned_at)))
    OR EXISTS(SELECT 1 FROM public.tasks t WHERE
      (SELECT count(*) FROM public.task_status_history h WHERE h.task_id=t.task_id AND h.old_status IS NULL AND h.new_status='PENDING_ASSIGNMENT')<>1
      OR (SELECT count(*) FROM public.task_status_history h WHERE h.task_id=t.task_id AND h.new_status='ASSIGNED') <>
        CASE WHEN t.status='ASSIGNED' THEN 1 ELSE 0 END)
    OR EXISTS(SELECT 1 FROM public.assignments a JOIN public.employees e ON e.employee_id=a.assigned_by_employee_id
      WHERE NOT EXISTS(SELECT 1 FROM public.task_status_history h WHERE h.task_id=a.task_id
        AND h.old_status='PENDING_ASSIGNMENT' AND h.new_status='ASSIGNED' AND h.occurred_at=a.assigned_at AND h.actor_id=e.user_id))
    OR EXISTS(SELECT 1 FROM public.tasks t WHERE t.status IS DISTINCT FROM
      (SELECT h.new_status FROM public.task_status_history h WHERE h.task_id=t.task_id ORDER BY h.occurred_at DESC,h.history_id DESC LIMIT 1))
    OR EXISTS(SELECT 1 FROM public.projects p WHERE
      (SELECT count(*) FROM public.project_status_history h WHERE h.project_id=p.project_id AND h.old_status IS NULL AND h.new_status='PLANNING')<>1
      OR (SELECT count(*) FROM public.project_status_history h WHERE h.project_id=p.project_id AND h.new_status='IN_PROGRESS')<>
        CASE WHEN p.status='IN_PROGRESS' THEN 1 ELSE 0 END)
    OR EXISTS(SELECT 1 FROM public.projects p WHERE p.status IS DISTINCT FROM
      (SELECT h.new_status FROM public.project_status_history h WHERE h.project_id=p.project_id ORDER BY h.occurred_at DESC,h.history_id DESC LIMIT 1)) THEN
    RAISE EXCEPTION 'TEX: dữ liệu thực hiện cần mapping được review';
  END IF;
END $$;
-- TEX-GUARD-END

DROP TABLE public.task_submissions;
DROP FUNCTION public.tex_snapshot_valid(jsonb,integer);
DROP FUNCTION public.tex_evidence_links_valid(jsonb);
DROP INDEX public.idx_work_logs_assignment_date;
ALTER TABLE public.work_logs
  DROP CONSTRAINT work_logs_assignment_id_fkey,
  DROP CONSTRAINT work_logs_duration_minutes_check,
  DROP CONSTRAINT work_logs_description_check,
  DROP CONSTRAINT uq_work_logs_assignment,
  DROP COLUMN assignment_id,
  DROP COLUMN duration_minutes,
  DROP COLUMN description,
  DROP COLUMN over_daily_limit_reason,
  DROP COLUMN deleted_at,
  ADD COLUMN task_id integer NOT NULL,
  ADD COLUMN employee_id integer NOT NULL,
  ADD COLUMN hours_spent numeric(10,2) NOT NULL,
  ADD COLUMN work_note text,
  ADD COLUMN source public.change_source NOT NULL DEFAULT 'SYSTEM',
  ADD CONSTRAINT work_logs_task_id_fkey FOREIGN KEY(task_id) REFERENCES public.tasks(task_id) ON DELETE CASCADE,
  ADD CONSTRAINT work_logs_employee_id_fkey FOREIGN KEY(employee_id) REFERENCES public.employees(employee_id),
  ADD CONSTRAINT ck_work_logs_hours CHECK(hours_spent>=0);
CREATE INDEX idx_work_logs_task ON public.work_logs(task_id);
CREATE INDEX idx_work_logs_employee ON public.work_logs(employee_id,work_date);

COMMIT;

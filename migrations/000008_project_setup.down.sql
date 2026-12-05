BEGIN;
SET LOCAL search_path = public, pg_catalog;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';
LOCK TABLE public.users, public.employees, public.skills, public.projects, public.project_members,
  public.task_groups, public.tasks, public.task_requirements, public.assignments, public.task_status_history,
  public.task_comments, public.work_logs, public.recommendation_runs, public.recommendation_items,
  public.audit_events, public.notifications, public.idempotency_records, public.project_status_history IN ACCESS EXCLUSIVE MODE;

-- PST-GUARD-BEGIN
DO $$
DECLARE
  tables text[] := ARRAY['projects','project_members','task_groups','tasks','task_requirements','assignments','task_status_history','task_comments','work_logs','recommendation_runs','recommendation_items','project_status_history'];
  table_name text;
  has_rows boolean;
  actual jsonb;
  -- Manifest schema nguồn trên PG18, so cấu trúc thay vì hash để đọc được drift.
  -- Columns: tên/type/not-null/identity/generated/default/collation; constraints: tên/DDL/validated/deferrable/deferred.
  expected jsonb := $schema${
  "enums": {
    "task_status": ["PENDING_ASSIGNMENT", "ASSIGNED", "IN_PROGRESS", "PENDING_REVIEW", "DONE", "CLOSED", "PAUSED", "CANCELLED"],
    "change_source": ["MANUAL", "SYSTEM"],
    "priority_level": ["LOW", "MEDIUM", "HIGH", "URGENT"],
    "project_status": ["PLANNING", "IN_PROGRESS", "COMPLETED", "CLOSED", "CANCELLED"],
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
        ["task_code", "character varying(30)", true, "", "", null, "\"default\""],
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
        ["CREATE UNIQUE INDEX tasks_pkey ON public.tasks USING btree (task_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_tasks_code ON public.tasks USING btree (project_id, task_code)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_tasks_updated_at BEFORE UPDATE ON public.tasks FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["ck_pst_task_original_dates", "CHECK ((((original_start_date IS NULL) AND (original_end_date IS NULL)) OR ((original_start_date IS NOT NULL) AND (original_end_date IS NOT NULL) AND (original_start_date <= original_end_date) AND (planned_start_date IS NOT NULL))))", true, false, false],
        ["ck_pst_task_text", "CHECK ((msk_text_valid((task_code)::text, 30) AND msk_text_valid((task_name)::text, 150) AND msk_text_valid(description, 2000) AND msk_text_valid(acceptance_criteria, 2000)))", true, false, false],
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
        ["created_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["employee_id", "integer", true, "", "", null, "-"],
        ["hours_spent", "numeric(10,2)", true, "", "", null, "-"],
        ["source", "change_source", true, "", "", "'SYSTEM'::change_source", "-"],
        ["task_id", "integer", true, "", "", null, "-"],
        ["timelog_id", "integer", true, "a", "", null, "-"],
        ["updated_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["work_date", "date", true, "", "", null, "-"],
        ["work_note", "text", false, "", "", null, "\"default\""]
      ],
      "indexes": [
        ["CREATE INDEX idx_work_logs_employee ON public.work_logs USING btree (employee_id, work_date)", true, true, true],
        ["CREATE INDEX idx_work_logs_task ON public.work_logs USING btree (task_id)", true, true, true],
        ["CREATE UNIQUE INDEX work_logs_pkey ON public.work_logs USING btree (timelog_id)", true, true, true]
      ],
      "triggers": [
        ["CREATE TRIGGER trg_work_logs_updated_at BEFORE UPDATE ON public.work_logs FOR EACH ROW EXECUTE FUNCTION set_updated_at()", "O"]
      ],
      "force_rls": false,
      "constraints": [
        ["ck_work_logs_hours", "CHECK ((hours_spent >= (0)::numeric))", true, false, false],
        ["work_logs_employee_id_fkey", "FOREIGN KEY (employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["work_logs_pkey", "PRIMARY KEY (timelog_id)", true, false, false],
        ["work_logs_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false, false]
      ]
    },
    "assignments": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["assigned_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["assigned_by_employee_id", "integer", true, "", "", null, "-"],
        ["assignment_id", "integer", true, "a", "", null, "-"],
        ["assignment_type", "assignment_type", true, "", "", null, "-"],
        ["employee_id", "integer", true, "", "", null, "-"],
        ["matching_score", "numeric(5,2)", false, "", "", null, "-"],
        ["note", "text", false, "", "", null, "\"default\""],
        ["recommendation_item_id", "integer", false, "", "", null, "-"],
        ["task_id", "integer", true, "", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_assignments_employee ON public.assignments USING btree (employee_id)", true, true, true],
        ["CREATE INDEX idx_assignments_task ON public.assignments USING btree (task_id, assigned_at DESC)", true, true, true],
        ["CREATE UNIQUE INDEX assignments_pkey ON public.assignments USING btree (assignment_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["assignments_assigned_by_employee_id_fkey", "FOREIGN KEY (assigned_by_employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["assignments_employee_id_fkey", "FOREIGN KEY (employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["assignments_pkey", "PRIMARY KEY (assignment_id)", true, false, false],
        ["assignments_recommendation_item_id_fkey", "FOREIGN KEY (recommendation_item_id) REFERENCES recommendation_items(item_id) ON DELETE SET NULL", true, false, false],
        ["assignments_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false, false]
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
    "project_members": {
      "rls": false,
      "kind": "r",
      "columns": [
        ["employee_id", "integer", true, "", "", null, "-"],
        ["join_source", "join_source", true, "", "", null, "-"],
        ["joined_at", "timestamp with time zone", true, "", "", "now()", "-"],
        ["project_id", "integer", true, "", "", null, "-"],
        ["project_member_id", "integer", true, "a", "", null, "-"]
      ],
      "indexes": [
        ["CREATE INDEX idx_project_members_employee ON public.project_members USING btree (employee_id)", true, true, true],
        ["CREATE UNIQUE INDEX project_members_pkey ON public.project_members USING btree (project_member_id)", true, true, true],
        ["CREATE UNIQUE INDEX uq_project_members ON public.project_members USING btree (project_id, employee_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["project_members_employee_id_fkey", "FOREIGN KEY (employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["project_members_pkey", "PRIMARY KEY (project_member_id)", true, false, false],
        ["project_members_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id) ON DELETE CASCADE", true, false, false],
        ["uq_project_members", "UNIQUE (project_id, employee_id)", true, false, false]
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
        ["CREATE UNIQUE INDEX recommendation_runs_pkey ON public.recommendation_runs USING btree (run_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["recommendation_runs_generated_by_employee_id_fkey", "FOREIGN KEY (generated_by_employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["recommendation_runs_pkey", "PRIMARY KEY (run_id)", true, false, false],
        ["recommendation_runs_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false, false]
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
        ["CREATE UNIQUE INDEX uq_recommendation_items ON public.recommendation_items USING btree (run_id, employee_id)", true, true, true]
      ],
      "triggers": null,
      "force_rls": false,
      "constraints": [
        ["ck_recommendation_rank", "CHECK ((rank_no > 0))", true, false, false],
        ["recommendation_items_employee_id_fkey", "FOREIGN KEY (employee_id) REFERENCES employees(employee_id)", true, false, false],
        ["recommendation_items_pkey", "PRIMARY KEY (item_id)", true, false, false],
        ["recommendation_items_run_id_fkey", "FOREIGN KEY (run_id) REFERENCES recommendation_runs(run_id) ON DELETE CASCADE", true, false, false],
        ["uq_recommendation_items", "UNIQUE (run_id, employee_id)", true, false, false]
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
    ["assignments", "assignments_recommendation_item_id_fkey", "FOREIGN KEY (recommendation_item_id) REFERENCES recommendation_items(item_id) ON DELETE SET NULL", true, false],
    ["assignments", "assignments_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false],
    ["project_members", "project_members_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id) ON DELETE CASCADE", true, false],
    ["project_status_history", "project_status_history_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false],
    ["recommendation_items", "recommendation_items_run_id_fkey", "FOREIGN KEY (run_id) REFERENCES recommendation_runs(run_id) ON DELETE CASCADE", true, false],
    ["recommendation_runs", "recommendation_runs_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false],
    ["task_comments", "task_comments_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false],
    ["task_groups", "task_groups_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false],
    ["task_requirements", "task_requirements_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false],
    ["tasks", "fk_tasks_group_project", "FOREIGN KEY (task_group_id, project_id) REFERENCES task_groups(task_group_id, project_id)", true, false],
    ["tasks", "tasks_project_id_fkey", "FOREIGN KEY (project_id) REFERENCES projects(project_id)", true, false],
    ["task_status_history", "task_status_history_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id)", true, false],
    ["work_logs", "work_logs_task_id_fkey", "FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE", true, false]
  ],
  "text_validator": "CREATE OR REPLACE FUNCTION public.msk_text_valid(value text, max_length integer)\n RETURNS boolean\n LANGUAGE sql\n IMMUTABLE\n SET search_path TO 'pg_catalog'\nAS $function$\n  SELECT (value IS NOT NULL AND length(value) BETWEEN 1 AND max_length\n    AND value !~ U&'^[\\0009\\000A\\000B\\000C\\000D\\0020\\0085\\00A0\\1680\\2000-\\200A\\2028\\2029\\202F\\205F\\3000]|[\\0009\\000A\\000B\\000C\\000D\\0020\\0085\\00A0\\1680\\2000-\\200A\\2028\\2029\\202F\\205F\\3000]$') IS TRUE\n$function$\n"
}$schema$::jsonb;
BEGIN
  PERFORM set_config('search_path','public, pg_catalog',true);
  SELECT (
WITH scope AS (
 SELECT c.oid,c.relname,c.relkind,c.relrowsecurity,c.relforcerowsecurity FROM pg_class c
 JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relname = ANY(ARRAY[
 'projects','project_members','task_groups','tasks','task_requirements','assignments',
 'task_status_history','task_comments','work_logs','recommendation_runs','recommendation_items','project_status_history'])
)
SELECT jsonb_build_object(
 'text_validator',(SELECT pg_get_functiondef(to_regprocedure('public.msk_text_valid(text,integer)'))),
 'tables',(SELECT jsonb_object_agg(s.relname,jsonb_build_object(
 'kind',s.relkind,'rls',s.relrowsecurity,'force_rls',s.relforcerowsecurity,
 'columns',(SELECT jsonb_agg(jsonb_build_array(a.attname,format_type(a.atttypid,a.atttypmod),a.attnotnull,a.attidentity,a.attgenerated,pg_get_expr(d.adbin,d.adrelid),a.attcollation::regcollation::text) ORDER BY a.attname)
 FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum WHERE a.attrelid=s.oid AND a.attnum>0 AND NOT a.attisdropped),
 'constraints',(SELECT jsonb_agg(jsonb_build_array(c.conname,pg_get_constraintdef(c.oid),c.convalidated,c.condeferrable,c.condeferred) ORDER BY c.conname) FROM pg_constraint c WHERE c.conrelid=s.oid AND c.contype<>'n'),
 'indexes',(SELECT jsonb_agg(jsonb_build_array(pg_get_indexdef(i.indexrelid),i.indisvalid,i.indisready,i.indislive) ORDER BY pg_get_indexdef(i.indexrelid)) FROM pg_index i WHERE i.indrelid=s.oid),
 'triggers',(SELECT jsonb_agg(jsonb_build_array(pg_get_triggerdef(t.oid),t.tgenabled) ORDER BY t.tgname) FROM pg_trigger t WHERE t.tgrelid=s.oid AND NOT t.tgisinternal))) FROM scope s),
 'inbound',(SELECT jsonb_agg(jsonb_build_array(c.conrelid::regclass::text,c.conname,pg_get_constraintdef(c.oid),c.convalidated,c.condeferrable) ORDER BY c.conrelid::regclass::text,c.conname) FROM pg_constraint c WHERE c.contype='f' AND c.confrelid IN(SELECT oid FROM scope)),
 'enums',(SELECT jsonb_object_agg(typname,labels) FROM (SELECT t.typname,jsonb_agg(e.enumlabel ORDER BY e.enumsortorder) labels FROM pg_type t JOIN pg_enum e ON e.enumtypid=t.oid JOIN pg_namespace n ON n.oid=t.typnamespace WHERE n.nspname='public' AND t.typname IN('task_status','project_status','priority_level','proficiency_level','change_source') GROUP BY t.typname) x)
)
  ) INTO actual;
  IF actual IS DISTINCT FROM expected OR current_schema()<>'public'
    OR to_regtype('public.pst_task_status_old') IS NOT NULL
    OR to_regclass('public.task_submissions') IS NOT NULL
    OR EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
      WHERE n.nspname='public' AND c.relname=ANY(tables) AND pg_get_userbyid(c.relowner)<>current_user)
    OR EXISTS(SELECT 1 FROM pg_policy WHERE polrelid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_inherits WHERE inhrelid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name)
      OR inhparent IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_rewrite r JOIN pg_depend d ON d.classid='pg_rewrite'::regclass AND d.objid=r.oid
      WHERE d.refclassid='pg_class'::regclass AND d.refobjid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
      WHERE n.nspname NOT IN('pg_catalog','information_schema')
      AND p.prosrc ~* '\m(projects|project_members|task_groups|tasks|task_requirements|assignments|task_status_history|task_comments|work_logs|recommendation_runs|recommendation_items|project_status_history|task_status)\M')
    OR EXISTS(SELECT 1 FROM pg_depend d WHERE d.refclassid='pg_type'::regclass AND d.refobjid IN('public.task_status'::regtype,(SELECT typarray FROM pg_type WHERE oid='public.task_status'::regtype))
      AND d.deptype='n' AND NOT(
        (d.classid='pg_class'::regclass AND d.objid IN('public.tasks'::regclass,'public.task_status_history'::regclass))
        OR (d.classid='pg_attrdef'::regclass AND d.objid IN(SELECT oid FROM pg_attrdef WHERE adrelid='public.tasks'::regclass))))
    OR EXISTS(SELECT 1 FROM pg_depend d JOIN pg_class c ON d.refobjid IN(c.reltype,
      (SELECT typarray FROM pg_type WHERE oid=c.reltype))
      WHERE d.refclassid='pg_type'::regclass AND d.deptype='n'
      AND c.oid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name))
    OR EXISTS(SELECT 1 FROM pg_depend d WHERE d.refclassid='pg_class'::regclass
      AND d.refobjid IN(SELECT to_regclass('public.'||name) FROM unnest(tables) name)
      AND d.deptype='n' AND d.classid NOT IN('pg_constraint'::regclass,'pg_class'::regclass,'pg_attrdef'::regclass,'pg_trigger'::regclass)) THEN
    RAISE EXCEPTION 'PST: schema hoặc dependency cần review';
  END IF;

  FOREACH table_name IN ARRAY tables LOOP
    IF to_regclass('public.'||table_name) IS NOT NULL THEN
      EXECUTE format('SELECT EXISTS(SELECT 1 FROM public.%I)',table_name) INTO has_rows;
      IF has_rows THEN RAISE EXCEPTION 'PST: dữ liệu dự án cần mapping được review'; END IF;
    END IF;
  END LOOP;
  IF EXISTS(SELECT 1 FROM public.audit_events WHERE entity_type IN('PROJECT','TASK_GROUP','TASK','TASK_REQUIREMENT','ASSIGNMENT','PROJECT_MEMBER','WORK_LOG','TASK_COMMENT','PROJECT_STATUS_HISTORY','TASK_STATUS_HISTORY','RECOMMENDATION_RUN','RECOMMENDATION_ITEM')
      OR operation LIKE 'PROJECT\_%' ESCAPE '\' OR operation LIKE 'TASK\_%' ESCAPE '\' OR operation LIKE 'PST\_%' ESCAPE '\')
    OR EXISTS(SELECT 1 FROM public.notifications WHERE resource_type IN('PROJECT','TASK_GROUP','TASK','TASK_REQUIREMENT','ASSIGNMENT','PROJECT_MEMBER','WORK_LOG','TASK_COMMENT','PROJECT_STATUS_HISTORY','TASK_STATUS_HISTORY','RECOMMENDATION_RUN','RECOMMENDATION_ITEM')
      OR notification_type LIKE 'PROJECT\_%' ESCAPE '\' OR notification_type LIKE 'TASK\_%' ESCAPE '\')
    OR EXISTS(SELECT 1 FROM public.idempotency_records WHERE operation LIKE 'PROJECT\_%' ESCAPE '\'
      OR operation LIKE 'TASK\_%' ESCAPE '\' OR operation LIKE 'PST\_%' ESCAPE '\'
      OR result_reference ?| ARRAY['project_id','task_id','task_group_id','assignment_id']) THEN
    RAISE EXCEPTION 'PST: dữ liệu dự án cần mapping được review';
  END IF;
END $$;
-- PST-GUARD-END

DROP TABLE public.project_status_history;
ALTER TABLE public.projects
  DROP CONSTRAINT ck_pst_project_text,
  DROP CONSTRAINT ck_pst_project_original_dates,
  DROP COLUMN technical_lead_employee_id,
  DROP COLUMN note,
  DROP COLUMN original_start_date,
  DROP COLUMN original_end_date;
ALTER TABLE public.task_status_history
  DROP CONSTRAINT fk_pst_task_history_actor,
  DROP CONSTRAINT ck_pst_task_transition,
  DROP CONSTRAINT task_status_history_task_id_fkey,
  ALTER COLUMN actor_id DROP NOT NULL;
ALTER TABLE public.task_status_history RENAME COLUMN actor_id TO changed_by_employee_id;
ALTER TABLE public.task_status_history RENAME COLUMN occurred_at TO changed_at;
ALTER TABLE public.task_status_history RENAME COLUMN reason TO note;
ALTER TABLE public.task_status_history
  ADD COLUMN change_source public.change_source NOT NULL,
  ADD CONSTRAINT task_status_history_changed_by_employee_id_fkey
    FOREIGN KEY(changed_by_employee_id) REFERENCES public.employees(employee_id),
  ADD CONSTRAINT task_status_history_task_id_fkey
    FOREIGN KEY(task_id) REFERENCES public.tasks(task_id) ON DELETE CASCADE;
DROP INDEX public.idx_task_status_history_task;
CREATE INDEX idx_task_status_history_task ON public.task_status_history(task_id,changed_at);

ALTER TABLE public.tasks
  DROP CONSTRAINT fk_tasks_group_project,
  DROP CONSTRAINT tasks_project_id_fkey,
  DROP CONSTRAINT ck_pst_task_text,
  DROP CONSTRAINT ck_tasks_dates,
  DROP CONSTRAINT ck_pst_task_original_dates,
  DROP COLUMN acceptance_criteria,
  DROP COLUMN first_assigned_at,
  DROP COLUMN accepted_at,
  DROP COLUMN original_start_date,
  DROP COLUMN original_end_date,
  ALTER COLUMN description DROP NOT NULL,
  ALTER COLUMN task_group_id DROP NOT NULL,
  ADD COLUMN parent_task_id integer REFERENCES public.tasks(task_id) ON DELETE SET NULL,
  ADD COLUMN task_type varchar(30) NOT NULL DEFAULT 'CHILD',
  ADD COLUMN actual_hours numeric(10,2) NOT NULL DEFAULT 0,
  ADD CONSTRAINT tasks_project_id_fkey FOREIGN KEY(project_id) REFERENCES public.projects(project_id) ON DELETE CASCADE,
  ADD CONSTRAINT tasks_task_group_id_fkey FOREIGN KEY(task_group_id) REFERENCES public.task_groups(task_group_id) ON DELETE SET NULL,
  ADD CONSTRAINT ck_tasks_dates CHECK(planned_start_date IS NULL OR planned_end_date IS NULL OR planned_end_date>=planned_start_date),
  ADD CONSTRAINT ck_tasks_actual CHECK(actual_hours>=0),
  ADD CONSTRAINT ck_tasks_not_self_parent CHECK(parent_task_id IS DISTINCT FROM task_id);
CREATE INDEX idx_tasks_parent ON public.tasks(parent_task_id);
DROP INDEX public.idx_tasks_project;
CREATE INDEX idx_tasks_project ON public.tasks(project_id);
ALTER TABLE public.task_groups
  DROP CONSTRAINT uq_task_groups_project,
  DROP CONSTRAINT ck_pst_group_text,
  DROP CONSTRAINT task_groups_project_id_fkey,
  ADD CONSTRAINT task_groups_project_id_fkey FOREIGN KEY(project_id) REFERENCES public.projects(project_id) ON DELETE CASCADE;
DROP INDEX public.idx_task_groups_project;
ALTER TABLE public.task_requirements
  DROP CONSTRAINT task_requirements_task_id_fkey,
  DROP CONSTRAINT ck_task_req_weight,
  ALTER COLUMN weight TYPE numeric(5,2) USING weight::numeric(5,2),
  ALTER COLUMN weight SET DEFAULT 1,
  ALTER COLUMN is_mandatory SET DEFAULT false,
  ADD CONSTRAINT task_requirements_task_id_fkey FOREIGN KEY(task_id) REFERENCES public.tasks(task_id) ON DELETE CASCADE,
  ADD CONSTRAINT ck_task_req_weight CHECK(weight>0);
ALTER TABLE public.tasks ALTER COLUMN status DROP DEFAULT;
ALTER TYPE public.task_status RENAME TO pst_task_status_old;
CREATE TYPE public.task_status AS ENUM ('PENDING_ASSIGNMENT','ASSIGNED','IN_PROGRESS','PENDING_REVIEW','DONE','CLOSED');
ALTER TABLE public.tasks ALTER COLUMN status TYPE public.task_status USING status::text::public.task_status;
ALTER TABLE public.task_status_history
  ALTER COLUMN old_status TYPE public.task_status USING old_status::text::public.task_status,
  ALTER COLUMN new_status TYPE public.task_status USING new_status::text::public.task_status;
DROP TYPE public.pst_task_status_old;
ALTER TABLE public.tasks ALTER COLUMN status SET DEFAULT 'PENDING_ASSIGNMENT';

COMMIT;

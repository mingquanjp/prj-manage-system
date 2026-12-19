BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';
LOCK TABLE public.projects, public.tasks IN ACCESS EXCLUSIVE MODE;

ALTER TABLE public.projects ADD COLUMN next_task_number bigint NOT NULL DEFAULT 1
    CHECK (next_task_number BETWEEN 1 AND 2147483648);
ALTER TABLE public.tasks ALTER COLUMN task_code TYPE varchar(41);
ALTER TABLE public.tasks DROP CONSTRAINT ck_pst_task_text;
ALTER TABLE public.tasks ADD CONSTRAINT ck_pst_task_text CHECK (
    public.msk_text_valid(task_code,41) AND public.msk_text_valid(task_name,150)
    AND public.msk_text_valid(description,2000) AND public.msk_text_valid(acceptance_criteria,2000));

-- Backfill counter không phải chỉnh nghiệp vụ, nên giữ thời điểm sửa dự án cũ.
ALTER TABLE public.projects DISABLE TRIGGER trg_projects_updated_at;

-- Mã cũ giữ nguyên; chỉ giữ chỗ hậu tố đúng định dạng mà bộ cấp mã mới có thể tạo.
UPDATE public.projects p SET next_task_number = COALESCE((
    SELECT max(suffix::bigint) + 1 FROM (
        SELECT substring(t.task_code FROM char_length(p.project_code)+2) AS suffix
        FROM public.tasks t
        WHERE left(t.task_code,char_length(p.project_code)+1)=p.project_code || '-'
    ) legacy
    WHERE CASE WHEN suffix ~ '^[1-9][0-9]{0,9}$' THEN suffix::bigint <= 2147483647 ELSE false END
),1);
ALTER TABLE public.projects ENABLE TRIGGER trg_projects_updated_at;
COMMIT;

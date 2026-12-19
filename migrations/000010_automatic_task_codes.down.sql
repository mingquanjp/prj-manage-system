BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';
LOCK TABLE public.projects, public.tasks IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM public.projects WHERE next_task_number<>1)
       OR EXISTS (SELECT 1 FROM public.tasks WHERE char_length(task_code)>30) THEN
        RAISE EXCEPTION 'Không hạ schema sau khi đã cấp hoặc giữ chỗ mã công việc';
    END IF;
END $$;
ALTER TABLE public.projects DROP COLUMN next_task_number;
ALTER TABLE public.tasks DROP CONSTRAINT ck_pst_task_text;
ALTER TABLE public.tasks ALTER COLUMN task_code TYPE varchar(30);
ALTER TABLE public.tasks ADD CONSTRAINT ck_pst_task_text CHECK (
    public.msk_text_valid(task_code,30) AND public.msk_text_valid(task_name,150)
    AND public.msk_text_valid(description,2000) AND public.msk_text_valid(acceptance_criteria,2000));
COMMIT;

//go:build integration

package postgres_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	"ai-staffing/internal/testutil/authdb"
)

func masConfirmService(t *testing.T, db accountBeginner) *ma.ConfirmService {
	t.Helper()
	r, e := postgres.NewManualAssignmentRepository(db, 10*time.Second)
	authdb.Require(t, "adapter xác nhận", e)
	return ma.NewConfirmService(r)
}
func masConfirmDraft(t *testing.T, f *authdb.Fixture, lead, project, task, employee int) ma.DraftItem {
	t.Helper()
	r, e := postgres.NewManualAssignmentReadRepository(f.DB.Conn, 10*time.Second)
	authdb.Require(t, "adapter read cho dấu nền", e)
	s, e := ma.NewReadService(r)
	authdb.Require(t, "khởi tạo readservice", e)
	c, e := s.Context(t.Context(), ma.TaskQuery{ActorID: lead, ProjectID: project, TaskID: task})
	authdb.Require(t, "context task", e)
	page, e := s.Candidates(t.Context(), ma.CandidateQuery{DirectoryQuery: ma.DirectoryQuery{ActorID: lead}, ProjectID: project, TaskID: task, EmployeeID: employee})
	authdb.Require(t, "lookup ứng viên", e)
	if len(page.Items) != 1 {
		t.Fatal("thiếu ứng viên tổng hợp")
	}
	return ma.DraftItem{TaskID: task, EmployeeID: employee, SpecFingerprint: c.SpecFingerprint, SkillFingerprint: page.Items[0].SkillFingerprint}
}
func masConfirmFixture(t *testing.T, n int) (*authdb.Fixture, authdb.Account, authdb.Account, int, ma.ConfirmInput) {
	t.Helper()
	f, _, lead, project, group := structureFixture(t)
	target := f.AddAccount(t, authdb.AccountOptions{Email: "mas-worker@example.invalid"})
	skill := structureSkill(t, f, "Kỹ năng phân công")
	in := ma.ConfirmInput{ActorID: lead.UserID, ProjectID: project, Key: "11111111-1111-4111-8111-111111111111"}
	for i := 0; i < n; i++ {
		cmd := structureInput(lead.UserID, project, group, skill)
		cmd.Changes.Code = fmt.Sprintf("MAS-%02d", i)
		d, e := structureService(t, f.DB.Conn).CreateTask(t.Context(), cmd)
		authdb.Require(t, "tạo task qua adapter PST", e)
		in.Items = append(in.Items, masConfirmDraft(t, f, lead.UserID, project, d.ID, target.EmployeeID))
	}
	return f, lead, target, skill, in
}
func masAssertNoWrites(t *testing.T, f *authdb.Fixture) {
	t.Helper()
	for _, q := range []string{`SELECT count(*) FROM assignments`, `SELECT count(*) FROM tasks WHERE status!='PENDING_ASSIGNMENT' OR current_assignee_id IS NOT NULL OR first_assigned_at IS NOT NULL`, `SELECT count(*) FROM task_status_history WHERE new_status='ASSIGNED'`, `SELECT count(*) FROM notifications WHERE notification_type='TASK_ASSIGNED'`, `SELECT count(*) FROM idempotency_records WHERE operation LIKE 'MANUAL_ASSIGN:%'`} {
		if catalogCount(t, f, q) != 0 {
			t.Fatal("batch lỗi để lại tác động")
		}
	}
}
func requireCommittedBatchEqual(t *testing.T, got, want ma.BatchResult) {
	t.Helper()
	// PostgreSQL và JSON có thể dùng Location khác nhau; contract giữ cùng thời điểm.
	if got.ProjectID != want.ProjectID || got.Replayed != want.Replayed || len(got.Items) != len(want.Items) || !got.CommittedAt.Equal(want.CommittedAt) {
		t.Fatal("kết quả khác project, cờ replay, số dòng hoặc thời điểm commit")
	}
	for i, item := range got.Items {
		expected := want.Items[i]
		if item.AssignmentID != expected.AssignmentID || item.TaskID != expected.TaskID || item.EmployeeID != expected.EmployeeID || !item.AssignedAt.Equal(expected.AssignedAt) {
			t.Fatalf("dòng %d khác định danh, thứ tự hoặc thời điểm giao", i)
		}
	}
}

func TestMASConfirmBatchAndImmutableReplay(t *testing.T) {
	for _, n := range []int{1, 20} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			f, lead, target, _, in := masConfirmFixture(t, n)
			s := masConfirmService(t, f.DB.Conn)
			got, e := s.Confirm(t.Context(), in)
			authdb.Require(t, "xác nhận batch", e)
			if got.Replayed || len(got.Items) != n || got.CommittedAt.IsZero() {
				t.Fatal("kết quả đầu sai")
			}
			if catalogCount(t, f, `SELECT count(*) FROM assignments WHERE employee_id=$1 AND assigned_by_employee_id=$2 AND assignment_type='MANUAL' AND run_id IS NULL AND item_id IS NULL`, target.EmployeeID, lead.EmployeeID) != n || catalogCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND notification_type='TASK_ASSIGNED' AND resource_type='TASK'`, target.UserID) != n || catalogCount(t, f, `SELECT count(*) FROM task_status_history WHERE actor_id=$1 AND new_status='ASSIGNED'`, lead.UserID) != n || catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE entity_type='ASSIGNMENT'`) != 0 {
				t.Fatal("ghi không đủ/nhân tác động hoặc recipient nhầm employee")
			}
			context, err := masReadService(t, f.DB.Conn).Context(t.Context(), ma.TaskQuery{ActorID: lead.UserID, ProjectID: in.ProjectID, TaskID: got.Items[0].TaskID})
			authdb.Require(t, "đọc context sau confirm thật", err)
			if context.CanAssign || context.BlockedReason == nil || *context.BlockedReason != "TASK_ALREADY_ASSIGNED" || context.CurrentAssignment == nil {
				t.Fatal("context sau giao việc không phản ánh lượt đã commit")
			}
			assignment := context.CurrentAssignment
			if assignment.AssignmentID != got.Items[0].AssignmentID || assignment.TaskID != got.Items[0].TaskID || assignment.Employee.EmployeeID != target.EmployeeID || assignment.AssignedBy.EmployeeID != lead.EmployeeID || !assignment.AssignedAt.Equal(got.Items[0].AssignedAt) || assignment.AssignmentType != "MANUAL" {
				t.Fatal("context sai định danh người hoặc thời điểm lượt giao")
			}
			projectExec(t, f, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, target.UserID)
			replayInput := in
			replayInput.Items = append([]ma.DraftItem(nil), in.Items...)
			for left, right := 0, len(replayInput.Items)-1; left < right; left, right = left+1, right-1 {
				replayInput.Items[left], replayInput.Items[right] = replayInput.Items[right], replayInput.Items[left]
			}

			replay, e := s.Confirm(t.Context(), replayInput)
			authdb.Require(t, "replay sau target locked", e)
			want := got
			want.Replayed = true
			requireCommittedBatchEqual(t, replay, want)
			lookup, e := s.Result(t.Context(), ma.ResultQuery{ActorID: lead.UserID, ProjectID: in.ProjectID, Key: in.Key})
			authdb.Require(t, "tra ledger", e)
			requireCommittedBatchEqual(t, lookup, want)
			changed := in
			changed.Items = append([]ma.DraftItem(nil), in.Items...)
			changed.Items[0].SkillFingerprint = strings.Repeat("f", 64)
			_, e = s.Confirm(t.Context(), changed)
			structureError(t, e, ma.ErrKeyReused)
			other := in
			other.Key = "22222222-2222-4222-8222-222222222222"
			projectExec(t, f, `UPDATE users SET status='ACTIVE' WHERE user_id=$1`, target.UserID)
			_, e = s.Confirm(t.Context(), other)
			structureError(t, e, ma.ErrTaskAlreadyAssigned)
			projectExec(t, f, `UPDATE idempotency_records SET created_at=created_at-interval '25 hours',expires_at=expires_at-interval '25 hours' WHERE actor_id=$1 AND operation=$2`, lead.UserID, ma.Operation(in.ProjectID))
			_, e = s.Confirm(t.Context(), in)
			structureError(t, e, ma.ErrKeyExpired)
			_, e = s.Result(t.Context(), ma.ResultQuery{ActorID: lead.UserID, ProjectID: in.ProjectID, Key: in.Key})
			structureError(t, e, ma.ErrKeyExpired)
		})
	}
}
func TestMASConfirmValidationRightsAndStale(t *testing.T) {
	f, lead, target, skill, in := masConfirmFixture(t, 2)
	s := masConfirmService(t, f.DB.Conn)
	ctx := t.Context()
	tooMany := in
	tooMany.Items = make([]ma.DraftItem, 21)
	_, e := s.Confirm(ctx, tooMany)
	structureError(t, e, ma.ErrValidation)
	dup := in
	dup.Items = []ma.DraftItem{in.Items[0], in.Items[0]}
	_, e = s.Confirm(ctx, dup)
	structureError(t, e, ma.ErrValidation)
	bad := in
	bad.Items = append([]ma.DraftItem(nil), in.Items...)
	bad.Items[0].TaskID = 2147483647
	bad.Items[1].SkillFingerprint = strings.Repeat("f", 64)
	_, e = s.Confirm(ctx, bad)
	structureError(t, e, ma.ErrNotFound)
	var batch *ma.BatchError
	if errors.As(e, &batch) {
		t.Fatal("ID ngoài quyền lộ lỗi dòng")
	}
	var pmUser int
	authdb.Require(t, "đọc actor PM cho guard", f.DB.Conn.QueryRow(ctx, `SELECT e.user_id FROM projects p JOIN employees e ON e.employee_id=p.pm_employee_id WHERE project_id=$1`, in.ProjectID).Scan(&pmUser))
	pmOnly := in
	pmOnly.ActorID = pmUser
	_, e = s.Confirm(ctx, pmOnly)
	structureError(t, e, ma.ErrForbidden)
	_, e = s.Result(ctx, ma.ResultQuery{ActorID: pmUser, ProjectID: in.ProjectID, Key: in.Key})
	structureError(t, e, ma.ErrForbidden)
	selfTarget := in
	selfTarget.Items = append([]ma.DraftItem(nil), in.Items...)
	selfTarget.Items[0].EmployeeID = lead.EmployeeID
	_, e = s.Confirm(ctx, selfTarget)
	structureError(t, e, ma.ErrTargetIneligible)
	masAssertNoWrites(t, f)
	for _, role := range []string{"DIRECTOR", "ADMIN", "HR"} {
		a := f.AddAccount(t, authdb.AccountOptions{Email: strings.ToLower(role) + "-mas@example.invalid", Roles: []string{role}})
		denied := in
		denied.ActorID = a.UserID
		_, e = s.Confirm(ctx, denied)
		want := ma.ErrNotFound
		if role == "DIRECTOR" {
			want = ma.ErrForbidden
		}
		structureError(t, e, want)
	}
	projectExec(t, f, `UPDATE employee_skills SET proficiency_level='EXPERT' WHERE employee_id=$1 AND skill_id=$2`, target.EmployeeID, skill)
	// Official absence chuyển sang có dòng phải làm stale dấu kỹ năng.
	projectExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,approved_by,approved_at)VALUES($1,$2,'EXPERT',$3,now())`, target.EmployeeID, skill, lead.UserID)
	_, e = s.Confirm(ctx, in)
	structureError(t, e, ma.ErrStale)
	masAssertNoWrites(t, f)
	fresh := in
	for i, v := range in.Items {
		fresh.Items[i] = masConfirmDraft(t, f, lead.UserID, in.ProjectID, v.TaskID, target.EmployeeID)
	}
	projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, target.UserID)
	_, e = s.Confirm(ctx, fresh)
	structureError(t, e, ma.ErrTargetIneligible)
	masAssertNoWrites(t, f)
	projectExec(t, f, `UPDATE users SET must_change_password=false WHERE user_id=$1`, target.UserID)
	projectExec(t, f, `UPDATE tasks SET task_name='Đặc tả thay đổi' WHERE task_id=$1`, in.Items[1].TaskID)
	_, e = s.Confirm(ctx, fresh)
	structureError(t, e, ma.ErrStale)
	if !errors.As(e, &batch) || batch.Items[0].Index != 1 {
		t.Fatal("index lỗi không theo request gốc")
	}
	masAssertNoWrites(t, f)
	projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, lead.UserID)
	_, e = s.Confirm(ctx, fresh)
	structureError(t, e, ma.ErrPasswordChangeRequired)
}
func TestMASConfirmMandatoryReasonBoundaries(t *testing.T) {
	for _, mode := range []string{"missing", "null", "empty", "white", "2000 padded", "2001"} {
		t.Run(mode, func(t *testing.T) {
			f, _, _, _, in := masConfirmFixture(t, 1)
			s := masConfirmService(t, f.DB.Conn)
			projectExec(t, f, `UPDATE task_requirements SET is_mandatory=true WHERE task_id=$1`, in.Items[0].TaskID)
			in.Items[0] = masConfirmDraft(t, f, in.ActorID, in.ProjectID, in.Items[0].TaskID, in.Items[0].EmployeeID)
			var reason string
			switch mode {
			case "empty":
				reason = ""
				in.Items[0].AdjustReason = &reason
			case "white":
				reason = "\u3000 \u00a0"
				in.Items[0].AdjustReason = &reason
			case "2000 padded":
				reason = "\u3000" + strings.Repeat("ộ", 2000) + "\u00a0"
				in.Items[0].AdjustReason = &reason
			case "2001":
				reason = strings.Repeat("ộ", 2001)
				in.Items[0].AdjustReason = &reason
			}
			_, e := s.Confirm(t.Context(), in)
			switch mode {
			case "2000 padded":
				authdb.Require(t, "lý do sau trim đủ 2000", e)
				var stored string
				authdb.Require(t, "đọc lý do đã chuẩn hóa", f.DB.Conn.QueryRow(t.Context(), `SELECT adjust_reason FROM assignments`).Scan(&stored))
				if stored != strings.Repeat("ộ", 2000) {
					t.Fatal("padding bị giữ hoặc cắt lý do")
				}
			case "missing", "null":
				structureError(t, e, ma.ErrOverrideRequired)
				masAssertNoWrites(t, f)
			default:
				structureError(t, e, ma.ErrValidation)
				masAssertNoWrites(t, f)
			}
		})
	}
}
func TestMASConfirmWriteFaultsRollbackWholeBatch(t *testing.T) {
	for _, table := range []string{"assignments", "tasks", "task_status_history", "notifications", "idempotency_records"} {
		t.Run(table, func(t *testing.T) {
			f, _, _, _, in := masConfirmFixture(t, 2)
			event := "INSERT"
			if table == "tasks" {
				event = "UPDATE"
			}
			// Trigger được đặt sau fixture để lỗi xảy ra ở dòng thứ hai, chứng minh cả dòng đầu rollback.
			condition := "true"
			if table != "idempotency_records" {
				field := "NEW.task_id"
				if table == "notifications" {
					field = "NEW.resource_id"
				}
				condition = fmt.Sprintf("%s=%d", field, in.Items[1].TaskID)
			}
			projectExec(t, f, `CREATE FUNCTION public.mas_test_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF `+condition+` THEN RAISE EXCEPTION 'synthetic write failure' USING ERRCODE='23514'; END IF; RETURN NEW; END $$;CREATE TRIGGER mas_test_fault BEFORE `+event+` ON public.`+table+` FOR EACH ROW EXECUTE FUNCTION public.mas_test_fault()`)
			got, e := masConfirmService(t, f.DB.Conn).Confirm(t.Context(), in)
			structureError(t, e, ma.ErrPersistence)
			if len(got.Items) != 0 || errors.Is(e, ma.ErrCommitUnknown) {
				t.Fatal("write lỗi báo success/unknown giả")
			}
			masAssertNoWrites(t, f)
		})
	}
}
func TestMASConfirmCommitOutcomesAndResultNotFound(t *testing.T) {
	for _, mode := range []string{"known rollback", "deferred rejection", "reply lost", "fatal reply", "statement unknown"} {
		t.Run(mode, func(t *testing.T) {
			f, _, _, _, in := masConfirmFixture(t, 1)
			var db accountBeginner = f.DB.Conn
			switch mode {
			case "known rollback":
				db = accountCommitRollbackDB{f.DB.Conn}
			case "reply lost":
				db = catalogHookDB{db: f.DB.Conn, commitLost: true}
			case "fatal reply":
				db = accountCommitFatalDB{f.DB.Conn}
			case "statement unknown":
				db = accountCommitStatementUnknownDB{f.DB.Conn}
			case "deferred rejection":
				projectExec(t, f, `CREATE FUNCTION public.mas_commit_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic deferred failure' USING ERRCODE='23514'; END $$;CREATE CONSTRAINT TRIGGER mas_commit_fault AFTER INSERT ON public.idempotency_records DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.mas_commit_fault()`)
			}
			got, e := masConfirmService(t, db).Confirm(t.Context(), in)
			unknown := mode == "reply lost" || mode == "fatal reply" || mode == "statement unknown"
			if unknown {
				structureError(t, e, ma.ErrCommitUnknown)
			} else {
				structureError(t, e, ma.ErrPersistence)
				if errors.Is(e, ma.ErrCommitUnknown) {
					t.Fatal("rollback đã rõ bị coi unknown")
				}
			}
			if len(got.Items) != 0 {
				t.Fatal("commit chưa xác nhận trả success")
			}
			lookup, e := masConfirmService(t, f.DB.Conn).Result(t.Context(), ma.ResultQuery{ActorID: in.ActorID, ProjectID: in.ProjectID, Key: in.Key})
			if unknown {
				authdb.Require(t, "đối soát lost response bằng ledger", e)
				if len(lookup.Items) != 1 || !lookup.Replayed || catalogCount(t, f, `SELECT count(*) FROM assignments`) != 1 {
					t.Fatal("commit bị lặp hoặc thiếu ledger")
				}
			} else {
				structureError(t, e, ma.ErrResultNotFound)
				masAssertNoWrites(t, f)
			}
		})
	}
}

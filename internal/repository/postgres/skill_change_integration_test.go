//go:build integration

package postgres_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	sc "ai-staffing/internal/service/skillcatalog"
	sk "ai-staffing/internal/service/skillchange"
	"ai-staffing/internal/testutil/authdb"
)

func skillChangeService(t *testing.T, db accountBeginner) *sk.Service {
	t.Helper()
	r, e := postgres.NewSkillChangeRepository(db, 10*time.Second)
	authdb.Require(t, "adapter đề nghị kỹ năng", e)
	return sk.NewService(r)
}
func skillChangeFixture(t *testing.T) (*authdb.Fixture, authdb.Account, authdb.Account, sc.Item) {
	t.Helper()
	f := authdb.NewFixture(t)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "skill-director@example.invalid", Roles: []string{"DIRECTOR", "ADMIN", "HR"}})
	employee := f.AddAccount(t, authdb.AccountOptions{Email: "skill-self@example.invalid"})
	catalog := skillCatalogService(t, f.DB.Conn)
	category := skillCatalogCreate(t, catalog, director.UserID, sc.Categories, "Ngôn ngữ", 0)
	skill := skillCatalogCreate(t, catalog, director.UserID, sc.Skills, "Go", category.ID)
	return f, employee, director, skill
}
func skillChangeInput(a authdb.Account, skillID, n int) sk.SubmitInput {
	return sk.SubmitInput{ActorID: a.UserID, EmployeeID: a.EmployeeID, SkillID: skillID, Key: fmt.Sprintf("00000000-0000-4000-8000-%012d", n), Proposed: sk.Values{Level: "BASIC"}, Explanation: "Giải trình tổng hợp"}
}
func skillChangeError(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("sai phân loại kỹ năng, cần %v; không in dữ liệu/lỗi driver", want)
	}
}
func skillChangeNoWrites(t *testing.T, f *authdb.Fixture) {
	t.Helper()
	for _, table := range []string{"employee_skill_change_requests", "notifications", "idempotency_records", "employee_skills"} {
		if catalogCount(t, f, "SELECT count(*) FROM public."+table) != 0 {
			t.Fatal("transaction để lại dữ liệu dở")
		}
	}
}
func TestSkillChangeSubmitReplayAndRead(t *testing.T) {
	f, a, director, skill := skillChangeFixture(t)
	s := skillChangeService(t, f.DB.Conn)
	ctx := t.Context()
	in := skillChangeInput(a, skill.ID, 1)
	in.Proposed.Years = pcText("0")
	in.Proposed.Note = pcText("\u3000 Ghi chú \u0085")
	in.ExternalEvidence = pcText(" \t ")
	baseline := catalogCount(t, f, `SELECT count(*) FROM audit_events`)
	d, e := s.Submit(ctx, in)
	authdb.Require(t, "submit ADD", e)
	if d.Operation != "ADD" || d.Source != "MANUAL" || d.Status != "PENDING" || d.Before != nil || d.Current != nil || d.RequestedBy != a.UserID || d.Employee.ID != a.EmployeeID || a.UserID == a.EmployeeID || *d.Proposed.Years != "0.0" || *d.Proposed.Note != "Ghi chú" || d.ExternalEvidence != nil {
		t.Fatal("projection ADD sai")
	}
	if catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 || catalogCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND notification_type='SKILL_CHANGE_SUBMITTED' AND resource_type='SKILL_CHANGE_REQUEST' AND resource_id=$2`, director.UserID, d.RequestID) != 1 {
		t.Fatal("pending sửa official hoặc recipient user_id sai")
	}
	if catalogCount(t, f, `SELECT count(*) FROM audit_events`) != baseline {
		t.Fatal("submission nhân audit trùng request")
	}
	replay, e := s.Submit(ctx, in)
	authdb.Require(t, "replay key", e)
	if replay.RequestID != d.RequestID || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 1 {
		t.Fatal("replay nhân tác động")
	}
	changed := in
	changed.Explanation = "Khác payload"
	_, e = s.Submit(ctx, changed)
	skillChangeError(t, e, sk.ErrKeyReused)
	changed = in
	changed.Key = "00000000-0000-4000-8000-000000000002"
	_, e = s.Submit(ctx, changed)
	skillChangeError(t, e, sk.ErrPendingExists)
	read, e := s.Read(ctx, sk.DetailQuery{ActorID: a.UserID, RequestID: d.RequestID})
	authdb.Require(t, "read self", e)
	if !reflect.DeepEqual(read, replay) {
		t.Fatal("read khác replay")
	}
	for _, scope := range []string{"self", "review"} {
		employeeFilter := director.EmployeeID
		if scope == "review" {
			employeeFilter = a.EmployeeID
		}
		p, e := s.List(ctx, sk.ListQuery{ActorID: director.UserID, Scope: scope, EmployeeID: employeeFilter, SkillID: skill.ID})
		authdb.Require(t, "list theo scope", e)
		want := int64(0)
		if scope == "review" {
			want = 1
		}
		if p.Total != want {
			t.Fatal("scope/filter sai")
		}
	}
	for _, foreign := range []int{director.EmployeeID, 2147483647} {
		_, e = s.List(ctx, sk.ListQuery{ActorID: a.UserID, EmployeeID: foreign})
		skillChangeError(t, e, sk.ErrForbidden)
	}
	_, e = s.Read(ctx, sk.DetailQuery{ActorID: director.UserID, RequestID: d.RequestID})
	skillChangeError(t, e, sk.ErrNotFound)
	_, e = s.Read(ctx, sk.DetailQuery{ActorID: director.UserID, RequestID: d.RequestID, Scope: "review"})
	authdb.Require(t, "director review", e)
	_, e = s.List(ctx, sk.ListQuery{ActorID: a.UserID, Scope: "review"})
	skillChangeError(t, e, sk.ErrForbidden)
	for _, id := range []int{director.EmployeeID, 2147483647} {
		_, e = s.Official(ctx, sk.OfficialQuery{ActorID: a.UserID, EmployeeID: id})
		skillChangeError(t, e, sk.ErrNotFound)
	}
	official, e := s.Official(ctx, sk.OfficialQuery{ActorID: a.UserID, EmployeeID: a.EmployeeID, SkillID: skill.ID})
	authdb.Require(t, "official lookup absence", e)
	if official.Total != 0 || official.Items == nil {
		t.Fatal("lookup absence sai")
	}
	pcExec(t, f, `UPDATE idempotency_records SET created_at=clock_timestamp()-interval '25 hours',expires_at=clock_timestamp()-interval '1 hour' WHERE actor_id=$1`, a.UserID)
	// Đặt lại expiry dựa đúng created_at để kiểm TTL hết hạn, không phải record lỗi.
	pcExec(t, f, `UPDATE idempotency_records SET expires_at=created_at+interval '24 hours' WHERE actor_id=$1`, a.UserID)
	_, e = s.Submit(ctx, in)
	skillChangeError(t, e, sk.ErrKeyExpired)
}
func TestSkillChangeLegacyPositionSubmitListDetail(t *testing.T) {
	f, employee, director, skill := skillChangeFixture(t)
	s := skillChangeService(t, f.DB.Conn)
	ctx := t.Context()
	rawPosition := " Developer "
	pcExec(t, f, `UPDATE positions SET position_name=$1 WHERE position_id=(SELECT position_id FROM employees WHERE employee_id=$2)`, rawPosition, employee.EmployeeID)
	in := skillChangeInput(employee, skill.ID, 1)
	detail, err := s.Submit(ctx, in)
	authdb.Require(t, "submit với vị trí legacy", err)
	if detail.Employee.Position.Name != rawPosition {
		t.Fatal("submit không giữ tên vị trí legacy")
	}
	for _, reader := range []struct {
		actorID int
		scope   string
	}{
		{employee.UserID, "self"},
		{director.UserID, "review"},
	} {
		page, err := s.List(ctx, sk.ListQuery{ActorID: reader.actorID, Scope: reader.scope, EmployeeID: employee.EmployeeID})
		authdb.Require(t, "list với vị trí legacy", err)
		if page.Total != 1 || len(page.Items) != 1 || page.Items[0].RequestID != detail.RequestID || page.Items[0].Employee.Position.Name != rawPosition {
			t.Fatal("list không giữ đúng request và vị trí legacy")
		}
		read, err := s.Read(ctx, sk.DetailQuery{ActorID: reader.actorID, Scope: reader.scope, RequestID: detail.RequestID})
		authdb.Require(t, "detail với vị trí legacy", err)
		if !reflect.DeepEqual(read, detail) {
			t.Fatal("detail không khớp dữ liệu đã gửi")
		}
	}
	replay, err := s.Submit(ctx, in)
	authdb.Require(t, "replay với vị trí legacy", err)
	if !reflect.DeepEqual(replay, detail) {
		t.Fatal("replay thay đổi kết quả đề nghị")
	}
	for _, table := range []string{"employee_skill_change_requests", "idempotency_records", "notifications"} {
		if catalogCount(t, f, "SELECT count(*) FROM public."+table) != 1 {
			t.Fatal("submit/replay phải có đúng một request/key/thông báo")
		}
	}
	if catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 || catalogCount(t, f, `SELECT count(*) FROM positions WHERE position_id=(SELECT position_id FROM employees WHERE employee_id=$1) AND position_name=$2`, employee.EmployeeID, rawPosition) != 1 {
		t.Fatal("pending không được sửa official hoặc tên vị trí legacy")
	}
}

func TestSkillChangeNewSubmissionYearsBoundaries(t *testing.T) {
	f, employee, _, skill := skillChangeFixture(t)
	s := skillChangeService(t, f.DB.Conn)
	for i, years := range []string{"60.1", "61", "99.1", "999.9"} {
		in := skillChangeInput(employee, skill.ID, i+1)
		in.Proposed.Years = pcText(years)
		_, err := s.Submit(t.Context(), in)
		skillChangeError(t, err, sk.ErrValidation)
		skillChangeNoWrites(t, f)
	}
	in := skillChangeInput(employee, skill.ID, 5)
	in.Proposed.Years = pcText("60")
	d, err := s.Submit(t.Context(), in)
	authdb.Require(t, "nhận tối đa 60 năm", err)
	if d.Proposed.Years == nil || *d.Proposed.Years != "60.0" || d.Current != nil {
		t.Fatal("giới hạn năm hoặc pending sai")
	}
}

func TestSkillChangeHistoricalYearsReadReplayAndApprove(t *testing.T) {
	f, employee, director, skill := skillChangeFixture(t)
	s := skillChangeService(t, f.DB.Conn)
	in := skillChangeInput(employee, skill.ID, 1)
	in.Proposed.Years = pcText("999.9")
	cmd, err := sk.PrepareSubmit(in)
	authdb.Require(t, "hash payload lịch sử", err)
	proposed, err := sk.EncodeStoredValues(&cmd.Input.Proposed)
	authdb.Require(t, "snapshot lịch sử", err)
	// Fixture mô phỏng đề nghị và key đã lưu trước giới hạn mới; không dùng đường submit mới.
	var id int
	authdb.Require(t, "đề nghị lịch sử", f.DB.Conn.QueryRow(t.Context(), `INSERT INTO employee_skill_change_requests(employee_id,skill_id,operation,before_values,proposed_values,explanation,requested_by)
 VALUES ($1,$2,'ADD',NULL,$3::jsonb,$4,$5) RETURNING request_id`, employee.EmployeeID, skill.ID, proposed, in.Explanation, employee.UserID).Scan(&id))
	pcExec(t, f, `WITH stamp AS (SELECT clock_timestamp() AS at)
 INSERT INTO idempotency_records(actor_id,operation,idempotency_key,request_hash,result_reference,created_at,expires_at)
 SELECT $1,$2,$3,$4,jsonb_build_object('schema_version',1,'request_id',$5::integer,'result_code','CREATED'),at,at+interval '24 hours' FROM stamp`, employee.UserID, sk.SubmitOperation, in.Key, cmd.Hash[:], id)
	historical, err := s.Read(t.Context(), sk.DetailQuery{ActorID: employee.UserID, RequestID: id})
	authdb.Require(t, "đọc năm lịch sử", err)
	if historical.RequestID != id || historical.Proposed.Years == nil || *historical.Proposed.Years != "999.9" {
		t.Fatal("đọc làm đổi năm lịch sử")
	}
	replay, err := s.Submit(t.Context(), in)
	authdb.Require(t, "replay năm lịch sử", err)
	if !reflect.DeepEqual(replay, historical) {
		t.Fatal("replay làm đổi đề nghị lịch sử")
	}
	page, err := s.List(t.Context(), sk.ListQuery{ActorID: employee.UserID})
	authdb.Require(t, "list năm lịch sử", err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].RequestID != id {
		t.Fatal("list mất đề nghị lịch sử")
	}
	d, err := s.Approve(t.Context(), skillDecisionInput(director.UserID, id))
	authdb.Require(t, "approve đề nghị đã lưu", err)
	if d.Current == nil || d.Current.Years == nil || *d.Current.Years != "999.9" {
		t.Fatal("approve cắt năm của đề nghị lịch sử")
	}
	replayed, err := s.Submit(t.Context(), in)
	authdb.Require(t, "replay terminal lịch sử", err)
	if replayed.Status != "APPROVED" || replayed.RequestID != id || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 1 || catalogCount(t, f, `SELECT count(*) FROM idempotency_records`) != 1 {
		t.Fatal("replay nhân tác động hoặc mất terminal")
	}
	official, err := s.Official(t.Context(), sk.OfficialQuery{ActorID: employee.UserID, EmployeeID: employee.EmployeeID})
	authdb.Require(t, "đọc official lịch sử", err)
	if len(official.Items) != 1 || *official.Items[0].Values.Years != "999.9" {
		t.Fatal("official lịch sử bị cắt")
	}
	update := skillChangeInput(employee, skill.ID, 2)
	update.Before = &official.Items[0].Values
	update.Proposed = official.Items[0].Values
	update.Proposed.Years = pcText("60")
	d, err = s.Submit(t.Context(), update)
	authdb.Require(t, "đổi năm mới từ before lịch sử", err)
	if d.Before == nil || *d.Before.Years != "999.9" || *d.Proposed.Years != "60.0" || d.Current == nil || *d.Current.Years != "999.9" {
		t.Fatal("đề nghị mới sửa hoặc cắt snapshot/official lịch sử")
	}
}

func TestSkillChangeLegacyNoteUpdateTerminalReplay(t *testing.T) {
	f, a, director, skill := skillChangeFixture(t)
	s := skillChangeService(t, f.DB.Conn)
	raw := " \u3000" + strings.Repeat("ế", 2001) + " "
	pcExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at) VALUES($1,$2,'BASIC',NULL,$3,$4,clock_timestamp())`, a.EmployeeID, skill.ID, raw, director.UserID)
	p, e := s.Official(t.Context(), sk.OfficialQuery{ActorID: a.UserID, EmployeeID: a.EmployeeID, SkillID: skill.ID})
	authdb.Require(t, "official legacy", e)
	if p.Total != 1 || len(p.Items) != 1 || *p.Items[0].Values.Note != raw || p.Items[0].Values.Years != nil || p.Items[0].ApprovedBy != director.UserID {
		t.Fatal("official cắt legacy/NULL")
	}
	in := skillChangeInput(a, skill.ID, 1)
	in.Before = &p.Items[0].Values
	in.Proposed = p.Items[0].Values
	in.Proposed.Level = "EXPERT"
	in.Proposed.Years = pcText("0")
	d, e := s.Submit(t.Context(), in)
	authdb.Require(t, "UPDATE chỉ mức/năm giữ raw note", e)
	if d.Operation != "UPDATE" || *d.Proposed.Note != raw || d.Current.Years != nil {
		t.Fatal("update legacy sai")
	}
	if catalogCount(t, f, `SELECT count(*) FROM employee_skills WHERE employee_id=$1 AND proficiency_level='BASIC' AND years_experience IS NULL AND note=$2`, a.EmployeeID, raw) != 1 {
		t.Fatal("pending ghi official")
	}
	// Fixture terminal chỉ kiểm đọc/replay, không kiểm transaction approve.
	pcExec(t, f, `UPDATE employee_skill_change_requests SET status='APPROVED',resolved_by=$1,resolved_at=clock_timestamp(),decision_reason='Hợp lệ' WHERE request_id=$2`, director.UserID, d.RequestID)
	pcExec(t, f, `UPDATE employee_skills SET proficiency_level='EXPERT',years_experience=0.0 WHERE employee_id=$1`, a.EmployeeID)
	replay, e := s.Submit(t.Context(), in)
	authdb.Require(t, "replay terminal trước stale", e)
	if replay.RequestID != d.RequestID || replay.Status != "APPROVED" || *replay.Proposed.Note != raw || *replay.Current.Note != raw || *replay.Current.Years != "0.0" {
		t.Fatal("replay terminal mất legacy")
	}
	stale := in
	stale.Key = "00000000-0000-4000-8000-000000000002"
	_, e = s.Submit(t.Context(), stale)
	skillChangeError(t, e, sk.ErrStale)
	fake := in
	fake.Key = "00000000-0000-4000-8000-000000000003"
	fake.Before = &sk.Values{Level: "EXPERT", Years: pcText("0.0"), Note: pcText(raw + "x")}
	fake.Proposed = *fake.Before
	fake.Proposed.Level = "BASIC"
	_, e = s.Submit(t.Context(), fake)
	skillChangeError(t, e, sk.ErrStale)
	noOp := in
	noOp.Before = replay.Current
	noOp.Proposed = *replay.Current
	_, e = s.Submit(t.Context(), noOp)
	skillChangeError(t, e, sk.ErrNoChanges)
	if catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`) != 1 || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 1 {
		t.Fatal("stale/noop sinh thêm tác động")
	}
}
func TestSkillChangeAtomicFaultsAndCommitOutcomes(t *testing.T) {
	for _, mode := range []string{"request", "notification", "key", "deferred commit", "known rollback", "lost commit", "fatal commit"} {
		t.Run(mode, func(t *testing.T) {
			f, a, _, skill := skillChangeFixture(t)
			var db accountBeginner = f.DB.Conn
			switch mode {
			case "request", "notification", "key", "deferred commit":
				table := "employee_skill_change_requests"
				if mode == "notification" {
					table = "notifications"
				}
				if mode == "key" || mode == "deferred commit" {
					table = "idempotency_records"
				}
				pcExec(t, f, `CREATE FUNCTION skill_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic fault' USING ERRCODE='23514'; END $$`)
				start := "CREATE TRIGGER skill_fault BEFORE INSERT ON "
				ending := " FOR EACH ROW EXECUTE FUNCTION skill_fault()"
				if mode == "deferred commit" {
					start = "CREATE CONSTRAINT TRIGGER skill_fault AFTER INSERT ON "
					ending = " DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION skill_fault()"
				}
				pcExec(t, f, start+table+ending)
			case "known rollback":
				db = accountCommitRollbackDB{f.DB.Conn}
			case "lost commit":
				db = catalogHookDB{db: f.DB.Conn, commitLost: true}
			case "fatal commit":
				db = accountCommitFatalDB{f.DB.Conn}
			}
			in := skillChangeInput(a, skill.ID, 1)
			d, e := skillChangeService(t, db).Submit(t.Context(), in)
			if d.RequestID != 0 {
				t.Fatal("fault trả success")
			}
			if mode == "lost commit" || mode == "fatal commit" {
				skillChangeError(t, e, sk.ErrCommitUnknown)
				if catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests`) != 1 || catalogCount(t, f, `SELECT count(*) FROM notifications`) != 1 || catalogCount(t, f, `SELECT count(*) FROM idempotency_records`) != 1 {
					t.Fatal("lost reply không phải commit thật")
				}
				_, e = skillChangeService(t, f.DB.Conn).Submit(t.Context(), in)
				authdb.Require(t, "replay key thủ công sau mất xác nhận", e)
			} else {
				skillChangeError(t, e, sk.ErrPersistence)
				if errors.Is(e, sk.ErrCommitUnknown) {
					t.Fatal("rollback chắc chắn bị gọi unknown")
				}
				skillChangeNoWrites(t, f)
			}
		})
	}
}
func TestSkillChangeReadSnapshotsAndCurrentPermissions(t *testing.T) {
	f, a, director, skill := skillChangeFixture(t)
	writer := skillChangeService(t, f.DB.Connect(t))
	first, e := writer.Submit(t.Context(), skillChangeInput(a, skill.ID, 1))
	authdb.Require(t, "request đầu", e)
	skill2 := skillCatalogCreate(t, skillCatalogService(t, f.DB.Conn), director.UserID, sc.Skills, "Rust", skill.Category.ID)
	inserted := false
	reader := skillChangeService(t, catalogHookDB{db: f.DB.Conn, afterRow: func(sql string) {
		if !inserted && strings.HasPrefix(sql, "SELECT count(*)") {
			inserted = true
			_, e := writer.Submit(t.Context(), skillChangeInput(a, skill2.ID, 2))
			authdb.Require(t, "submit xen snapshot", e)
		}
	}})
	p, e := reader.List(t.Context(), sk.ListQuery{ActorID: director.UserID, Scope: "review"})
	authdb.Require(t, "RR count/items", e)
	if !inserted || p.Total != 1 || len(p.Items) != 1 {
		t.Fatal("snapshot request lệch")
	}
	p, e = writer.List(t.Context(), sk.ListQuery{ActorID: director.UserID, Scope: "review", Page: 99})
	authdb.Require(t, "page rỗng", e)
	if p.Total != 2 || len(p.Items) != 0 {
		t.Fatal("page rỗng mất total")
	}
	pcExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,approved_by,approved_at) VALUES($1,$2,'BASIC',$3,clock_timestamp())`, a.EmployeeID, skill.ID, director.UserID)
	updated := false
	reader = skillChangeService(t, catalogHookDB{db: f.DB.Conn, afterRow: func(sql string) {
		if !updated && strings.HasPrefix(sql, "SELECT count(*)") {
			updated = true
			_, e := f.DB.Connect(t).Exec(t.Context(), `UPDATE employee_skills SET note='After snapshot' WHERE employee_id=$1`, a.EmployeeID)
			authdb.Require(t, "official xen snapshot", e)
		}
	}})
	op, e := reader.Official(t.Context(), sk.OfficialQuery{ActorID: a.UserID, EmployeeID: a.EmployeeID})
	authdb.Require(t, "RR official", e)
	if !updated || op.Total != 1 || len(op.Items) != 1 || op.Items[0].Values.Note != nil {
		t.Fatal("snapshot official lệch")
	}
	pcExec(t, f, `DELETE FROM user_roles WHERE user_id=$1 AND role_code='DIRECTOR'`, director.UserID)
	_, e = writer.Read(t.Context(), sk.DetailQuery{ActorID: director.UserID, RequestID: first.RequestID, Scope: "review"})
	skillChangeError(t, e, sk.ErrForbidden)
	pcExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, a.UserID)
	_, e = writer.Submit(t.Context(), skillChangeInput(a, skill.ID, 1))
	skillChangeError(t, e, sk.ErrPasswordChangeRequired)
	_, e = writer.Official(t.Context(), sk.OfficialQuery{ActorID: a.UserID, EmployeeID: a.EmployeeID})
	skillChangeError(t, e, sk.ErrPasswordChangeRequired)
	pcExec(t, f, `UPDATE users SET must_change_password=false,status='LOCKED' WHERE user_id=$1`, a.UserID)
	_, e = writer.List(t.Context(), sk.ListQuery{ActorID: a.UserID})
	skillChangeError(t, e, sk.ErrUnauthenticated)
}

func TestSkillChangeReplayCorruptionFailsClosed(t *testing.T) {
	for _, mode := range []string{"ttl", "reference", "hash", "other payload", "other owner"} {
		t.Run(mode, func(t *testing.T) {
			f, a, director, skill := skillChangeFixture(t)
			s := skillChangeService(t, f.DB.Conn)
			in := skillChangeInput(a, skill.ID, 1)
			d, e := s.Submit(t.Context(), in)
			authdb.Require(t, "key trước fault", e)
			switch mode {
			case "ttl":
				pcExec(t, f, `UPDATE idempotency_records SET expires_at=created_at+interval '25 hours' WHERE actor_id=$1`, a.UserID)
			case "reference":
				pcExec(t, f, `UPDATE idempotency_records SET result_reference='{"schema_version":1,"request_id":1,"result_code":"PLACEHOLDER"}' WHERE actor_id=$1`, a.UserID)
			case "hash":
				pcExec(t, f, `UPDATE idempotency_records SET request_hash=decode(repeat('01',32),'hex') WHERE actor_id=$1`, a.UserID)
			case "other payload", "other owner":
				otherActor := a
				if mode == "other owner" {
					otherActor = director
				} else {
					// Fixture kết thúc request đầu chỉ để cho phép request cùng người/kỹ năng; không kiểm adapter reject.
					pcExec(t, f, `UPDATE employee_skill_change_requests SET status='REJECTED',resolved_by=$1,resolved_at=clock_timestamp(),decision_reason='Không phù hợp' WHERE request_id=$2`, director.UserID, d.RequestID)
				}
				otherInput := skillChangeInput(otherActor, skill.ID, 2)
				if mode == "other payload" {
					otherInput.Proposed.Level = "EXPERT"
					otherInput.Explanation = "Giải trình khác"
				}
				other, e := s.Submit(t.Context(), otherInput)
				authdb.Require(t, "request khác để đổi reference", e)
				pcExec(t, f, `UPDATE idempotency_records SET result_reference=jsonb_build_object('schema_version',1,'request_id',$1::integer,'result_code','CREATED') WHERE actor_id=$2 AND idempotency_key=$3`, other.RequestID, a.UserID, in.Key)
			}
			_, e = s.Submit(t.Context(), in)
			want := sk.ErrPersistence
			if mode == "hash" {
				want = sk.ErrKeyReused
			}
			skillChangeError(t, e, want)
			if catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests WHERE request_id=$1`, d.RequestID) != 1 {
				t.Fatal("replay lỗi đã xóa request")
			}
		})
	}
}

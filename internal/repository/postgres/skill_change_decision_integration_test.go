//go:build integration

package postgres_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	sk "ai-staffing/internal/service/skillchange"
	"ai-staffing/internal/testutil/authdb"
)

func skillDecisionInput(actor, request int) sk.DecisionInput {
	return sk.DecisionInput{ActorID: actor, RequestID: request, ExpectedVersion: 1, Reason: "Lý do tổng hợp"}
}

func skillDecisionPending(t *testing.T, f *authdb.Fixture, employee authdb.Account, skill int) sk.Detail {
	t.Helper()
	d, err := skillChangeService(t, f.DB.Conn).Submit(t.Context(), skillChangeInput(employee, skill, 1))
	authdb.Require(t, "tạo đề nghị kỹ năng", err)
	return d
}

func skillDecisionCount(t *testing.T, f *authdb.Fixture) int {
	t.Helper()
	return catalogCount(t, f, `SELECT count(*) FROM notifications WHERE notification_type IN ('SKILL_CHANGE_APPROVED','SKILL_CHANGE_REJECTED')`)
}

func TestSkillChangeDecisionApproveRejectAndReplay(t *testing.T) {
	f, employee, director, skill := skillChangeFixture(t)
	s := skillChangeService(t, f.DB.Conn)
	ctx := t.Context()
	baseline := catalogCount(t, f, `SELECT count(*) FROM audit_events`)
	submission := skillChangeInput(employee, skill.ID, 1)
	pending, err := s.Submit(ctx, submission)
	authdb.Require(t, "submit ADD", err)
	in := skillDecisionInput(director.UserID, pending.RequestID)
	in.Reason = "\u3000 Có căn cứ phù hợp \u0085"
	in.ExpertOpinion = pcText("\u00a0Người hướng dẫn: đối chiếu bài thực hành\u3000")
	d, err := s.Approve(ctx, in)
	authdb.Require(t, "approve ADD thật", err)
	if d.Status != "APPROVED" || d.ResolvedBy == nil || *d.ResolvedBy != director.UserID || d.ResolvedAt == nil || d.ResolvedAt.Before(d.RequestedAt) || d.DecisionReason == nil || *d.DecisionReason != "Có căn cứ phù hợp" || d.ExpertOpinion == nil || *d.ExpertOpinion != "Người hướng dẫn: đối chiếu bài thực hành" || !reflect.DeepEqual(d.Current, &d.Proposed) || d.Before != nil {
		t.Fatal("quyết định ADD thiếu thông tin hoặc sai projection")
	}
	p, err := s.Official(ctx, sk.OfficialQuery{ActorID: employee.UserID, EmployeeID: employee.EmployeeID, SkillID: skill.ID})
	authdb.Require(t, "đọc official sau approve", err)
	if p.Total != 1 || len(p.Items) != 1 || p.Items[0].ApprovedBy != director.UserID || !p.Items[0].ApprovedAt.Equal(*d.ResolvedAt) || !reflect.DeepEqual(p.Items[0].Values, d.Proposed) {
		t.Fatal("official thiếu actor/thời điểm hoặc không khớp quyết định")
	}
	if catalogCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND resource_type='SKILL_CHANGE_REQUEST' AND resource_id=$2 AND notification_type='SKILL_CHANGE_APPROVED' AND message NOT LIKE '%căn cứ%' AND message NOT LIKE '%hướng dẫn%'`, employee.UserID, d.RequestID) != 1 {
		t.Fatal("thông báo sai owner user_id hoặc chứa lý do/ý kiến")
	}
	replay, err := s.Submit(ctx, submission)
	authdb.Require(t, "replay sau approve thật", err)
	if !reflect.DeepEqual(replay, d) {
		t.Fatal("replay không trả kết luận hiện hành")
	}
	for _, reject := range []bool{false, true} {
		in.ExpectedVersion = 2
		if reject {
			_, err = s.Reject(ctx, in)
		} else {
			_, err = s.Approve(ctx, in)
		}
		skillChangeError(t, err, sk.ErrAlreadyResolved)
	}
	second := skillChangeInput(employee, skill.ID, 2)
	second.Before = &p.Items[0].Values
	second.Proposed = sk.Values{Level: "ADVANCED", Years: pcText("0")}
	pending, err = s.Submit(ctx, second)
	authdb.Require(t, "submit UPDATE", err)
	pcExec(t, f, `UPDATE employee_skills SET note='Official hiện hành' WHERE employee_id=$1 AND skill_id=$2`, employee.EmployeeID, skill.ID)
	in = skillDecisionInput(director.UserID, pending.RequestID)
	in.ExpertOpinion = pcText("\u3000\t")
	d, err = s.Reject(ctx, in)
	authdb.Require(t, "reject dù official đã đổi", err)
	if d.Status != "REJECTED" || d.Current == nil || d.Current.Note == nil || *d.Current.Note != "Official hiện hành" || d.Current.Level != "BASIC" || d.Current.Years != nil || d.ExpertOpinion != nil {
		t.Fatal("reject thay đổi official hoặc không chuẩn hóa ý kiến trắng")
	}
	if skillDecisionCount(t, f) != 2 || catalogCount(t, f, `SELECT count(*) FROM audit_events`) != baseline || catalogCount(t, f, `SELECT count(*) FROM idempotency_records`) != 2 {
		t.Fatal("decision/replay nhân tác động hoặc audit trùng lịch sử request")
	}
}

func TestSkillChangeDecisionLegacyNoteActualApprove(t *testing.T) {
	f, employee, director, skill := skillChangeFixture(t)
	raw := " \u3000" + strings.Repeat("ế", 2001) + " "
	pcExec(t, f, `UPDATE positions SET position_name=' Developer ' WHERE position_id=(SELECT position_id FROM employees WHERE employee_id=$1)`, employee.EmployeeID)
	pcExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at) VALUES($1,$2,'BASIC',NULL,$3,$4,clock_timestamp())`, employee.EmployeeID, skill.ID, raw, director.UserID)
	s := skillChangeService(t, f.DB.Conn)
	p, err := s.Official(t.Context(), sk.OfficialQuery{ActorID: employee.UserID, EmployeeID: employee.EmployeeID, SkillID: skill.ID})
	authdb.Require(t, "đọc note legacy", err)
	oldID := p.Items[0].ID
	in := skillChangeInput(employee, skill.ID, 1)
	in.Before = &p.Items[0].Values
	in.Proposed = p.Items[0].Values
	in.Proposed.Level, in.Proposed.Years = "EXPERT", pcText("0")
	d, err := s.Submit(t.Context(), in)
	authdb.Require(t, "gửi thay mức/năm giữ note", err)
	d, err = s.Approve(t.Context(), skillDecisionInput(director.UserID, d.RequestID))
	authdb.Require(t, "approve UPDATE note legacy thật", err)
	for _, values := range []*sk.Values{d.Before, &d.Proposed, d.Current} {
		if values == nil || values.Note == nil || *values.Note != raw {
			t.Fatal("approve cắt hoặc trim note legacy không đổi")
		}
	}
	if d.Before.Years != nil || d.Current.Years == nil || *d.Current.Years != "0.0" || d.Employee.Position.Name != " Developer " {
		t.Fatal("NULL bị gộp với số 0")
	}
	p, err = s.Official(t.Context(), sk.OfficialQuery{ActorID: employee.UserID, EmployeeID: employee.EmployeeID, SkillID: skill.ID})
	authdb.Require(t, "official sau approve note legacy", err)
	if p.Items[0].ID != oldID || !reflect.DeepEqual(p.Items[0].Values, *d.Current) {
		t.Fatal("UPDATE thay ID official hoặc mất giá trị")
	}
	for _, reader := range []sk.DetailQuery{{ActorID: employee.UserID, RequestID: d.RequestID}, {ActorID: director.UserID, RequestID: d.RequestID, Scope: "review"}} {
		read, err := s.Read(t.Context(), reader)
		authdb.Require(t, "đọc terminal note legacy", err)
		if !reflect.DeepEqual(read, d) {
			t.Fatal("detail terminal khác kết quả approve")
		}
	}
	replay, err := s.Submit(t.Context(), in)
	authdb.Require(t, "replay key cũ sau approve note legacy", err)
	if !reflect.DeepEqual(replay, d) || skillDecisionCount(t, f) != 1 {
		t.Fatal("replay mất raw note hoặc nhân decision")
	}
}

func TestSkillChangeDecisionStaleVersionAndOfficial(t *testing.T) {
	for _, change := range []string{"version", "ADD appeared", "level", "years", "note", "UPDATE disappeared"} {
		t.Run(change, func(t *testing.T) {
			f, employee, director, skill := skillChangeFixture(t)
			s := skillChangeService(t, f.DB.Conn)
			in := skillChangeInput(employee, skill.ID, 1)
			if change != "version" && change != "ADD appeared" {
				pcExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,years_experience,note,approved_by,approved_at) VALUES($1,$2,'BASIC',NULL,NULL,$3,clock_timestamp())`, employee.EmployeeID, skill.ID, director.UserID)
				in.Before = &sk.Values{Level: "BASIC"}
				in.Proposed.Level = "EXPERT"
			}
			d, err := s.Submit(t.Context(), in)
			authdb.Require(t, "pending trước stale", err)
			decision := skillDecisionInput(director.UserID, d.RequestID)
			want := sk.ErrStale
			switch change {
			case "version":
				decision.ExpectedVersion = 2
				want = sk.ErrStaleRequest
			case "ADD appeared":
				pcExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,approved_by,approved_at) VALUES($1,$2,'BASIC',$3,clock_timestamp())`, employee.EmployeeID, skill.ID, director.UserID)
			case "level":
				pcExec(t, f, `UPDATE employee_skills SET proficiency_level='ADVANCED' WHERE employee_id=$1`, employee.EmployeeID)
			case "years":
				pcExec(t, f, `UPDATE employee_skills SET years_experience=0.0 WHERE employee_id=$1`, employee.EmployeeID)
			case "note":
				pcExec(t, f, `UPDATE employee_skills SET note='' WHERE employee_id=$1`, employee.EmployeeID)
			case "UPDATE disappeared":
				pcExec(t, f, `DELETE FROM employee_skills WHERE employee_id=$1`, employee.EmployeeID)
			}
			before, err := s.Official(t.Context(), sk.OfficialQuery{ActorID: employee.UserID, EmployeeID: employee.EmployeeID})
			authdb.Require(t, "snapshot official trước quyết định", err)
			_, err = s.Approve(t.Context(), decision)
			skillChangeError(t, err, want)
			if change == "version" {
				_, err = s.Reject(t.Context(), decision)
				skillChangeError(t, err, sk.ErrStaleRequest)
			}
			after, err := s.Official(t.Context(), sk.OfficialQuery{ActorID: employee.UserID, EmployeeID: employee.EmployeeID})
			authdb.Require(t, "official sau stale", err)
			if !reflect.DeepEqual(before, after) || skillDecisionCount(t, f) != 0 || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests WHERE request_id=$1 AND status='PENDING' AND resolved_by IS NULL`, d.RequestID) != 1 {
				t.Fatal("stale sửa official hoặc kết thúc request")
			}
		})
	}
}

func TestSkillChangeDecisionTargetAndSelfRules(t *testing.T) {
	for _, mode := range []string{"inactive", "locked", "limited", "self"} {
		for _, reject := range []bool{false, true} {
			name := mode + "/approve"
			if reject {
				name = mode + "/reject"
			}
			t.Run(name, func(t *testing.T) {
				f, employee, director, skill := skillChangeFixture(t)
				if mode == "self" {
					employee = director
				}
				pending := skillDecisionPending(t, f, employee, skill.ID)
				switch mode {
				case "inactive":
					pcExec(t, f, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, employee.EmployeeID)
				case "locked":
					pcExec(t, f, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, employee.UserID)
				case "limited":
					pcExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, employee.UserID)
				}
				s := skillChangeService(t, f.DB.Conn)
				in := skillDecisionInput(director.UserID, pending.RequestID)
				var d sk.Detail
				var err error
				if reject {
					d, err = s.Reject(t.Context(), in)
				} else {
					d, err = s.Approve(t.Context(), in)
				}
				if mode == "self" || (mode == "inactive" && !reject) {
					want := sk.ErrForbidden
					if mode == "inactive" {
						want = sk.ErrTargetInactive
					}
					skillChangeError(t, err, want)
					if d.RequestID != 0 || skillDecisionCount(t, f) != 0 || catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != 0 {
						t.Fatal("target/self gate để lại tác động")
					}
				} else {
					authdb.Require(t, "quy tắc target", err)
					if skillDecisionCount(t, f) != 1 || catalogCount(t, f, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND resource_id=$2 AND notification_type IN ('SKILL_CHANGE_APPROVED','SKILL_CHANGE_REJECTED')`, employee.UserID, pending.RequestID) != 1 {
						t.Fatal("owner locked/limited không được nhận đúng một thông báo")
					}
				}
				if mode == "inactive" && catalogCount(t, f, `SELECT count(*) FROM employees WHERE employee_id=$1 AND employment_status='INACTIVE'`, employee.EmployeeID) != 1 {
					t.Fatal("quyết định tự kích hoạt nhân viên đích")
				}
				if mode == "locked" && catalogCount(t, f, `SELECT count(*) FROM users WHERE user_id=$1 AND status='LOCKED'`, employee.UserID) != 1 {
					t.Fatal("quyết định tự mở khóa tài khoản đích")
				}
				if mode == "limited" && catalogCount(t, f, `SELECT count(*) FROM users WHERE user_id=$1 AND must_change_password`, employee.UserID) != 1 {
					t.Fatal("quyết định tự bỏ cờ đổi mật khẩu của đích")
				}
			})
		}
	}
}

func TestSkillChangeDecisionGatesAndOwnerLinkage(t *testing.T) {
	f, employee, director, skill := skillChangeFixture(t)
	pending := skillDecisionPending(t, f, employee, skill.ID)
	s := skillChangeService(t, f.DB.Conn)
	admin := f.AddAccount(t, authdb.AccountOptions{Email: "admin-only@example.invalid", Roles: []string{"ADMIN", "HR"}})
	for _, actor := range []authdb.Account{employee, admin} {
		in := skillDecisionInput(actor.UserID, pending.RequestID)
		_, err := s.Approve(t.Context(), in)
		skillChangeError(t, err, sk.ErrForbidden)
		_, err = s.Reject(t.Context(), in)
		skillChangeError(t, err, sk.ErrForbidden)
	}
	_, err := s.Approve(t.Context(), skillDecisionInput(director.UserID, 2147483647))
	skillChangeError(t, err, sk.ErrNotFound)
	// Dữ liệu lỗi linkage không được chuyển thông báo hay quyền sở hữu sang người mới.
	other := f.AddAccount(t, authdb.AccountOptions{Email: "replacement@example.invalid", WithoutEmployee: true})
	pcExec(t, f, `UPDATE employees SET user_id=$1 WHERE employee_id=$2`, other.UserID, employee.EmployeeID)
	_, err = s.Approve(t.Context(), skillDecisionInput(director.UserID, pending.RequestID))
	skillChangeError(t, err, sk.ErrPersistence)
	_, err = s.Reject(t.Context(), skillDecisionInput(director.UserID, pending.RequestID))
	skillChangeError(t, err, sk.ErrPersistence)
	if skillDecisionCount(t, f) != 0 || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests WHERE request_id=$1 AND status='PENDING'`, pending.RequestID) != 1 {
		t.Fatal("gate/linkage sai vẫn quyết định")
	}
}

func TestSkillChangeDecisionFaultsAndCommitOutcomes(t *testing.T) {
	for _, reject := range []bool{false, true} {
		for _, mode := range []string{"official insert", "official update", "terminal", "notification", "deferred commit", "known rollback", "lost commit", "fatal commit"} {
			if reject && strings.HasPrefix(mode, "official") {
				continue
			}
			name := "approve/" + mode
			if reject {
				name = "reject/" + mode
			}
			t.Run(name, func(t *testing.T) {
				f, employee, director, skill := skillChangeFixture(t)
				submission := skillChangeInput(employee, skill.ID, 1)
				if mode == "official update" {
					pcExec(t, f, `INSERT INTO employee_skills(employee_id,skill_id,proficiency_level,approved_by,approved_at) VALUES($1,$2,'BASIC',$3,clock_timestamp())`, employee.EmployeeID, skill.ID, director.UserID)
					submission.Before = &sk.Values{Level: "BASIC"}
					submission.Proposed.Level = "EXPERT"
				}
				pending, err := skillChangeService(t, f.DB.Conn).Submit(t.Context(), submission)
				authdb.Require(t, "pending trước fault", err)
				baseline := catalogCount(t, f, `SELECT count(*) FROM audit_events`)
				var db accountBeginner = f.DB.Conn
				switch mode {
				case "official insert", "official update", "terminal", "notification", "deferred commit":
					pcExec(t, f, `CREATE FUNCTION skill_decision_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic fault' USING ERRCODE='23514'; END $$`)
					statement := "CREATE TRIGGER skill_decision_fault BEFORE INSERT ON notifications FOR EACH ROW EXECUTE FUNCTION skill_decision_fault()"
					if mode == "official insert" {
						statement = "CREATE TRIGGER skill_decision_fault BEFORE INSERT ON employee_skills FOR EACH ROW EXECUTE FUNCTION skill_decision_fault()"
					}
					if mode == "official update" {
						statement = "CREATE TRIGGER skill_decision_fault BEFORE UPDATE ON employee_skills FOR EACH ROW EXECUTE FUNCTION skill_decision_fault()"
					}
					if mode == "terminal" {
						statement = "CREATE TRIGGER skill_decision_fault BEFORE UPDATE ON employee_skill_change_requests FOR EACH ROW EXECUTE FUNCTION skill_decision_fault()"
					}
					if mode == "deferred commit" {
						statement = "CREATE CONSTRAINT TRIGGER skill_decision_fault AFTER INSERT ON notifications DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION skill_decision_fault()"
					}
					pcExec(t, f, statement)
				case "known rollback":
					db = accountCommitRollbackDB{f.DB.Conn}
				case "lost commit":
					db = catalogHookDB{db: f.DB.Conn, commitLost: true}
				case "fatal commit":
					db = accountCommitFatalDB{f.DB.Conn}
				}
				s := skillChangeService(t, db)
				in := skillDecisionInput(director.UserID, pending.RequestID)
				var d sk.Detail
				if reject {
					d, err = s.Reject(t.Context(), in)
				} else {
					d, err = s.Approve(t.Context(), in)
				}
				if d.RequestID != 0 {
					t.Fatal("fault trả success")
				}
				wantCount, wantStatus := 0, "PENDING"
				if mode == "lost commit" || mode == "fatal commit" {
					skillChangeError(t, err, sk.ErrCommitUnknown)
					wantCount, wantStatus = 1, "APPROVED"
					if reject {
						wantStatus = "REJECTED"
					}
				} else {
					skillChangeError(t, err, sk.ErrPersistence)
					if errors.Is(err, sk.ErrCommitUnknown) {
						t.Fatal("rollback xác nhận bị gọi unknown")
					}
				}
				if skillDecisionCount(t, f) != wantCount || catalogCount(t, f, `SELECT count(*) FROM employee_skill_change_requests WHERE request_id=$1 AND status=$2`, pending.RequestID, wantStatus) != 1 || catalogCount(t, f, `SELECT count(*) FROM idempotency_records`) != 1 || catalogCount(t, f, `SELECT count(*) FROM audit_events`) != baseline {
					t.Fatal("fault không giữ request/key/notification/audit nguyên tử")
				}
				wantOfficial := 0
				if mode == "official update" || (wantCount == 1 && !reject) {
					wantOfficial = 1
					if catalogCount(t, f, `SELECT count(*) FROM employee_skills WHERE employee_id=$1 AND proficiency_level='BASIC'`, employee.EmployeeID) != 1 {
						t.Fatal("official bị thay một phần")
					}
				}
				if catalogCount(t, f, `SELECT count(*) FROM employee_skills`) != wantOfficial {
					t.Fatal("official không atomic với terminal")
				}
				if wantCount == 1 {
					read, err := skillChangeService(t, f.DB.Conn).Read(t.Context(), sk.DetailQuery{ActorID: director.UserID, Scope: "review", RequestID: pending.RequestID})
					authdb.Require(t, "đối soát commit qua GET port", err)
					if read.Status != wantStatus {
						t.Fatal("commit unknown không đối soát được")
					}
					_, err = skillChangeService(t, f.DB.Conn).Reject(t.Context(), in)
					skillChangeError(t, err, sk.ErrAlreadyResolved)
					if skillDecisionCount(t, f) != 1 {
						t.Fatal("commit unknown tự retry")
					}
				}
			})
		}
	}
}

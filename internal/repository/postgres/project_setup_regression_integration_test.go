//go:build integration

package postgres_test

import (
	"testing"

	pst "ai-staffing/internal/service/projectsetup"
	"ai-staffing/internal/testutil/authdb"
)

func TestProjectResponsibilityFilteredBeforePagination(t *testing.T) {
	f := authdb.NewFixture(t)
	s := projectService(t, f.DB.Conn)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "page-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "page-pm@example.invalid"})
	lead := f.AddAccount(t, authdb.AccountOptions{Email: "page-lead@example.invalid"})
	other := f.AddAccount(t, authdb.AccountOptions{Email: "page-other@example.invalid"})
	projectCreate(t, s, director.UserID, other.EmployeeID, "HIDDEN-FIRST")
	visible := projectCreate(t, s, director.UserID, pm.EmployeeID, "VISIBLE")
	_, err := s.Appoint(t.Context(), pst.AppointCommand{ActorID: pm.UserID, ProjectID: visible.ID, EmployeeID: lead.EmployeeID})
	authdb.Require(t, "chỉ định PTCM qua adapter", err)
	projectCreate(t, s, director.UserID, other.EmployeeID, "HIDDEN-LAST")
	for _, actor := range []int{pm.UserID, lead.UserID} {
		for _, page := range []int{1, 2} {
			got, err := s.List(t.Context(), pst.ListQuery{ActorID: actor, Page: page, PageSize: 1})
			authdb.Require(t, "phân trang theo quyền dự án", err)
			if got.Total != 1 || got.CanCreateProject {
				t.Fatal("tổng số hoặc capability chứa dự án ngoài quyền")
			}
			if page == 1 && (len(got.Items) != 1 || got.Items[0].ID != visible.ID) {
				t.Fatal("phải lọc quyền trước LIMIT/OFFSET")
			}
			if page == 2 && len(got.Items) != 0 {
				t.Fatal("trang rỗng vẫn chỉ có tổng của dữ án được đọc")
			}
		}
	}
}
func TestProjectAppointNoopStillRequiresEligibleTarget(t *testing.T) {
	f := authdb.NewFixture(t)
	s := projectService(t, f.DB.Conn)
	director := f.AddAccount(t, authdb.AccountOptions{Email: "noop-director@example.invalid", Roles: []string{"DIRECTOR"}})
	pm := f.AddAccount(t, authdb.AccountOptions{Email: "noop-pm@example.invalid"})
	lead := f.AddAccount(t, authdb.AccountOptions{Email: "noop-lead@example.invalid"})
	p := projectCreate(t, s, director.UserID, pm.EmployeeID, "ELIGIBLE-NOOP")
	cmd := pst.AppointCommand{ActorID: pm.UserID, ProjectID: p.ID, EmployeeID: lead.EmployeeID}
	_, err := s.Appoint(t.Context(), cmd)
	authdb.Require(t, "chọn PTCM lần đầu", err)
	cmd.ExpectedEmployeeID = &lead.EmployeeID
	for _, scenario := range []string{"limited", "locked", "inactive"} {
		t.Run(scenario, func(t *testing.T) {
			projectExec(t, f, `UPDATE users SET status='ACTIVE',must_change_password=false WHERE user_id=$1`, lead.UserID)
			projectExec(t, f, `UPDATE employees SET employment_status='ACTIVE' WHERE employee_id=$1`, lead.EmployeeID)
			switch scenario {
			case "limited":
				projectExec(t, f, `UPDATE users SET must_change_password=true WHERE user_id=$1`, lead.UserID)
			case "locked":
				projectExec(t, f, `UPDATE users SET status='LOCKED' WHERE user_id=$1`, lead.UserID)
			case "inactive":
				projectExec(t, f, `UPDATE employees SET employment_status='INACTIVE' WHERE employee_id=$1`, lead.EmployeeID)
			}
			_, err := s.Appoint(t.Context(), cmd)
			projectError(t, err, pst.ErrTargetIneligible)
			if catalogCount(t, f, `SELECT count(*) FROM audit_events WHERE operation='PROJECT_TECHNICAL_LEAD_CHANGED'`) != 1 {
				t.Fatal("no-op không hợp lệ không được ghi audit")
			}
			info, err := s.Detail(t.Context(), pst.DetailQuery{ActorID: pm.UserID, ProjectID: p.ID})
			authdb.Require(t, "đối soát pointer PTCM", err)
			if info.TechnicalLead == nil || info.TechnicalLead.EmployeeID != lead.EmployeeID {
				t.Fatal("lỗi eligibility không được thay người phụ trách")
			}
		})
	}
}

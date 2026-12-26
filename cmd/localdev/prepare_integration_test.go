//go:build integration

package main

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-staffing/internal/repository/postgres"
	te "ai-staffing/internal/service/taskexecution"
	"ai-staffing/internal/testutil/authdb"
	"ai-staffing/migrations"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func TestPrepareHeadLocaldev(t *testing.T) {
	// Case do guard tạo và sở hữu, không mở/reset database auth_dev đang chạy.
	db := authdb.NewCase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cfg := db.Conn.Config()
	if err := prepare(ctx, cfg, "wrong cluster identifier"); err == nil {
		t.Fatal("prepare phải chặn cluster không khớp trước DDL")
	}
	var tables int
	authdb.Require(t, "kiểm chưa DDL sau guard từ chối", db.Conn.QueryRow(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname='public'`).Scan(&tables))
	if tables != 0 {
		t.Fatal("guard từ chối đã tạo bảng")
	}
	authdb.Require(t, "prepare localdev bằng migration và seed thật", prepare(ctx, cfg, os.Getenv("AUTH_TEST_DB_SYSTEM_ID")))
	var version int
	var dirty bool
	authdb.Require(t, "head localdev", db.Conn.QueryRow(ctx, `SELECT version,dirty FROM schema_migrations`).Scan(&version, &dirty))
	if version != migrations.ExecutionVersion || dirty {
		t.Fatal("localdev chưa ở head hiện hành sạch")
	}
	rows, err := db.Conn.Query(ctx, `SELECT u.password_hash,u.system_role,u.must_change_password,e.email,COALESCE(r.role_code,'')
 FROM users u JOIN employees e USING(user_id) LEFT JOIN user_roles r USING(user_id) ORDER BY u.user_id`)
	authdb.Require(t, "đọc fixture localdev", err)
	defer rows.Close()
	var count int
	for rows.Next() {
		var hash, legacy, email, role string
		var limited bool
		authdb.Require(t, "scan fixture localdev", rows.Scan(&hash, &legacy, &limited, &email, &role))
		if legacy != "EMPLOYEE" || bcrypt.CompareHashAndPassword([]byte(hash), []byte("12345678")) != nil {
			t.Fatal("credential hoặc legacy role localdev không hợp lệ")
		}
		switch email {
		case "quan1652005@gmail.com":
			if limited || role != "HR" {
				t.Fatal("fixture HR sai")
			}
		case "quan1652005+limited@gmail.com":
			if !limited || role != "ADMIN" {
				t.Fatal("fixture limited sai")
			}
		case "quan1652005+admin@gmail.com":
			if limited || role != "ADMIN" {
				t.Fatal("fixture Admin sai")
			}
		case "director@example.invalid":
			if limited || role != "DIRECTOR" {
				t.Fatal("fixture Giám đốc sai")
			}
		case "employee@example.invalid", "pm@example.invalid", "ptcm@example.invalid":
			if limited || role != "" {
				t.Fatal("fixture nhân viên có quyền quản trị")
			}
		default:
			t.Fatal("localdev có fixture ngoài tập tổng hợp")
		}
		count++
	}
	authdb.Require(t, "đọc hết fixture localdev", rows.Err())
	if count != 7 {
		t.Fatal("localdev không có đúng bảy tài khoản")
	}
	rows.Close()
	var nullable bool
	authdb.Require(t, "địa chỉ và cấp bậc localdev giữ NULL", db.Conn.QueryRow(ctx, `SELECT bool_and(address IS NULL AND job_level_id IS NULL) FROM employees`).Scan(&nullable))
	if !nullable {
		t.Fatal("localdev tự điền địa chỉ hoặc cấp bậc")
	}

	var usernameAbsent bool
	authdb.Require(t, "không username ở localdev", db.Conn.QueryRow(ctx, `SELECT NOT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='users' AND column_name='username')`).Scan(&usernameAbsent))
	if !usernameAbsent {
		t.Fatal("schema đích còn username")
	}
	var categories int
	authdb.Require(t, "đủ nhóm nhiều trang cho picker", db.Conn.QueryRow(ctx, `SELECT count(*) FROM skill_categories`).Scan(&categories))
	if categories != 103 {
		t.Fatal("localdev thiếu nhóm kiểm picker nhiều trang")
	}
	var referenced bool
	authdb.Require(t, "năng lực demo đúng nhân viên và người duyệt", db.Conn.QueryRow(ctx, `SELECT EXISTS (
 SELECT 1 FROM employee_skills es JOIN employees e USING(employee_id)
 JOIN skills s USING(skill_id) JOIN skill_categories c USING(category_id)
 JOIN employees reviewer ON reviewer.user_id=es.approved_by
 JOIN user_roles r ON r.user_id=es.approved_by AND r.role_code='DIRECTOR'
 WHERE e.email='employee@example.invalid' AND reviewer.email='director@example.invalid'
 AND s.skill_name='Kỹ năng đang sử dụng' AND c.category_name='Nền tảng'
 AND es.proficiency_level='BASIC' AND es.approved_at IS NOT NULL)`).Scan(&referenced))
	if !referenced {
		t.Fatal("fixture không có kỹ năng được năng lực chính thức tham chiếu")
	}

	testExecutionDemo(t, ctx, db.Conn)
}

func testExecutionDemo(t *testing.T, ctx context.Context, conn *pgx.Conn) {
	t.Helper()
	var projectID, pmUser, leadUser, workerUser int
	var status string
	authdb.Require(t, "dự án có đúng trách nhiệm và đã bắt đầu", conn.QueryRow(ctx, `
      SELECT p.project_id,p.status,pm.user_id,lead.user_id,worker.user_id
      FROM projects p JOIN employees pm ON pm.employee_id=p.pm_employee_id
      JOIN employees lead ON lead.employee_id=p.technical_lead_employee_id
      CROSS JOIN employees worker
      WHERE p.project_code='ANHIEN' AND p.project_name='Website bán hàng An Nhiên'
      AND pm.email='pm@example.invalid' AND lead.email='ptcm@example.invalid'
      AND worker.email='employee@example.invalid'`).Scan(&projectID, &status, &pmUser, &leadUser, &workerUser))
	if status != "IN_PROGRESS" {
		t.Fatal("demo chưa có PM Start")
	}
	rows, err := conn.Query(ctx, `SELECT task_id,task_code,status,description,acceptance_criteria,
      planned_start_date IS NOT NULL AND planned_end_date IS NOT NULL AND first_assigned_at IS NOT NULL
      FROM tasks WHERE project_id=$1 ORDER BY task_id`, projectID)
	authdb.Require(t, "đọc bốn việc demo", err)
	var tasks []int
	for i := 0; rows.Next(); i++ {
		if i >= 4 {
			t.Fatal("thừa công việc demo")
		}
		var id int
		var code, state, description, criteria string
		var complete bool
		authdb.Require(t, "đặc tả và trạng thái demo", rows.Scan(&id, &code, &state, &description, &criteria, &complete))
		wantStatus := []string{"ASSIGNED", "IN_PROGRESS", "PENDING_REVIEW", "DONE"}
		wantCode := []string{"ANHIEN-1", "ANHIEN-2", "ANHIEN-3", "ANHIEN-4"}
		if code != wantCode[i] || state != wantStatus[i] || !complete || len(description) < 60 || !strings.Contains(criteria, "1.") {
			t.Fatalf("đặc tả hoặc trạng thái ban đầu không phù hợp ở %s", code)
		}
		tasks = append(tasks, id)
	}
	authdb.Require(t, "đọc hết việc demo", rows.Err())
	rows.Close()
	if len(tasks) != 4 {
		t.Fatal("demo phải có bốn việc")
	}

	execution, err := postgres.NewTaskExecutionReadRepository(conn, 10*time.Second)
	authdb.Require(t, "adapter đọc execution demo", err)
	first, err := execution.Execution(ctx, te.OwnTaskQuery{ActorID: workerUser, TaskID: tasks[0]})
	authdb.Require(t, "nhân viên đọc việc chưa bắt đầu", err)
	if !slices.Equal(first.AllowedActions, []string{"START"}) || first.Spec.Requirements[0].SkillName != "React" {
		t.Fatal("việc đầu chưa sẵn sàng Bắt đầu hoặc sai kỹ năng")
	}
	second, err := execution.Execution(ctx, te.OwnTaskQuery{ActorID: workerUser, TaskID: tasks[1]})
	authdb.Require(t, "nhân viên đọc việc đang làm", err)
	if !slices.Contains(second.AllowedActions, "SUBMIT") {
		t.Fatal("việc thứ hai chưa sẵn sàng nộp")
	}
	third, err := execution.Execution(ctx, te.OwnTaskQuery{ActorID: workerUser, TaskID: tasks[2]})
	authdb.Require(t, "nhân viên đọc việc chờ nghiệm thu", err)
	if len(third.AllowedActions) != 0 {
		t.Fatal("đang chờ nghiệm thu còn thao tác thực hiện")
	}
	queue, err := postgres.NewTaskReviewQueueRepository(conn, 10*time.Second)
	authdb.Require(t, "adapter hàng chờ demo", err)
	pending, err := queue.ListReviews(ctx, te.ReviewQueueQuery{ActorID: leadUser, ProjectID: projectID, Page: 1, PageSize: 20})
	authdb.Require(t, "PTCM đọc hàng chờ demo", err)
	if pending.Total != 1 || len(pending.Items) != 1 || pending.Items[0].TaskID != tasks[2] {
		t.Fatal("hàng chờ không có đúng việc kiểm thử đặt hàng")
	}
	submissions, err := postgres.NewTaskSubmissionRepository(conn, 10*time.Second)
	authdb.Require(t, "adapter đọc kết quả demo", err)
	detail, err := submissions.Submission(ctx, te.SubmissionDetailQuery{ActorID: leadUser, SubmissionID: pending.Items[0].SubmissionID})
	authdb.Require(t, "PTCM mở kết quả có quyền nghiệm thu", err)
	if !detail.CanReview || detail.Spec.Requirements[0].SkillName != "Kiểm thử chức năng" {
		t.Fatal("quyền hoặc đặc tả kết quả không đúng")
	}
	_, err = submissions.Submission(ctx, te.SubmissionDetailQuery{ActorID: pmUser, SubmissionID: pending.Items[0].SubmissionID})
	if !errors.Is(err, te.ErrNotFound) && !errors.Is(err, te.ErrForbidden) {
		t.Fatal("PM có quyền mở minh chứng thay PTCM")
	}
	ended, err := execution.ListContributions(ctx, te.ContributionQuery{ActorID: workerUser, ProjectID: projectID, Page: 1, PageSize: 20})
	authdb.Require(t, "chính chủ đọc đóng góp sau DONE", err)
	if ended.Total != 1 || len(ended.Items) != 1 || ended.Items[0].TaskID != tasks[3] || ended.Items[0].EndReason != "DONE" {
		t.Fatal("không có đúng lượt đã nghiệm thu")
	}
	history, err := submissions.ListSubmissions(ctx, te.SubmissionQuery{ActorID: workerUser, TaskID: tasks[3], AssignmentID: ended.Items[0].AssignmentID, Page: 1, PageSize: 20})
	authdb.Require(t, "giữ hai vòng kết quả", err)
	if history.Total != 2 || len(history.Items) != 2 {
		t.Fatal("lịch sử demo không đủ hai lần nộp")
	}
	results := map[string]int{}
	for _, row := range history.Items {
		detail, err := submissions.Submission(ctx, te.SubmissionDetailQuery{ActorID: workerUser, SubmissionID: row.SubmissionID})
		authdb.Require(t, "đọc kết luận đúng lượt", err)
		if detail.Review == nil || detail.Review.ReviewedBy.EmployeeID == 0 || detail.Review.Comment == nil || detail.CanReview || len(detail.LogSnapshot.Logs) != 0 {
			t.Fatal("kết luận/snapshot hoặc quyền chính chủ không đúng")
		}
		results[detail.Review.Result]++
	}
	if results["REJECTED"] != 1 || results["ACCEPTED"] != 1 {
		t.Fatal("không có đúng vòng trả sửa rồi nghiệm thu")
	}
	var invalid, logs int
	authdb.Require(t, "thông báo kết quả demo ghi đúng một lần", conn.QueryRow(ctx, `SELECT
      (SELECT count(*) FROM task_submissions s WHERE 1<>(SELECT count(*) FROM notifications n
       WHERE n.notification_type='TASK_SUBMITTED' AND n.resource_type='TASK_SUBMISSION' AND n.resource_id=s.submission_id AND n.recipient_id=$1)) +
      (SELECT count(*) FROM task_submissions s WHERE s.review_result IS NOT NULL AND 1<>(SELECT count(*) FROM notifications n
       WHERE n.notification_type=CASE s.review_result WHEN 'ACCEPTED' THEN 'TASK_ACCEPTED' ELSE 'TASK_CHANGES_REQUESTED' END
       AND n.resource_type='TASK_SUBMISSION' AND n.resource_id=s.submission_id AND n.recipient_id=$2)),
      (SELECT count(*) FROM work_logs)`, leadUser, workerUser).Scan(&invalid, &logs))
	if invalid != 0 || logs != 0 {
		t.Fatal("thông báo thiếu/trùng hoặc demo tự sinh giờ làm")
	}
}

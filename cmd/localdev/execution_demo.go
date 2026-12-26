package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ai-staffing/internal/repository/postgres"
	ma "ai-staffing/internal/service/manualassignment"
	ps "ai-staffing/internal/service/projectsetup"
	st "ai-staffing/internal/service/projectstructure"
	sc "ai-staffing/internal/service/skillcatalog"
	sk "ai-staffing/internal/service/skillchange"
	te "ai-staffing/internal/service/taskexecution"
	"github.com/jackc/pgx/v5"
)

type demoPerson struct{ userID, employeeID int }
type demoPeople struct{ director, pm, lead, worker demoPerson }

// prepareExecutionDemo tạo bối cảnh đã phân công bằng use case thật, không gán thẳng trạng thái.
// Chỉ gọi từ prepare sau migration/fixture trên DB local vừa tạo; lỗi phải dừng startup.
func prepareExecutionDemo(ctx context.Context, conn *pgx.Conn, people demoPeople) error {
	skills, err := prepareExecutionSkills(ctx, conn, people)
	if err != nil {
		return err
	}
	projectRepo, err := postgres.NewProjectRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	projects := ps.NewService(projectRepo)
	description := "Xây dựng website bán hàng cho cửa hàng An Nhiên, từ tra cứu sản phẩm đến giỏ hàng và đặt hàng. Đợt bàn giao tập trung vào trải nghiệm mua sắm, tính đúng tổng tiền và kiểm thử theo tiêu chí nghiệm thu."
	note := "Phạm vi: danh sách sản phẩm, chi tiết sản phẩm, giỏ hàng và kiểm thử đặt hàng. Chưa tích hợp thanh toán trực tuyến."
	project, err := projects.Create(ctx, ps.CreateCommand{
		ActorID: people.director.userID, PMEmployeeID: people.pm.employeeID,
		Code: "ANHIEN", Name: "Website bán hàng An Nhiên",
		StartDate: "2026-12-24", EndDate: "2026-12-30", Priority: "HIGH",
		Description: &description, Note: &note,
	})
	if err != nil {
		return errors.New("không tạo được dự án An Nhiên local")
	}
	_, err = projects.Appoint(ctx, ps.AppointCommand{ActorID: people.pm.userID, ProjectID: project.ID, EmployeeID: people.lead.employeeID})
	if err != nil {
		return errors.New("không chỉ định được PTCM An Nhiên local")
	}

	structureRepo, err := postgres.NewProjectStructureRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	structure := st.NewService(structureRepo)
	shoppingDescription := "Các màn hình giúp khách tìm sản phẩm, đọc thông tin và quản lý giỏ hàng."
	shopping, err := structure.CreateGroup(ctx, st.GroupCommand{ActorID: people.lead.userID, ProjectID: project.ID,
		Changes: st.GroupValues{Name: "Trải nghiệm mua sắm", Description: &shoppingDescription}})
	if err != nil {
		return errors.New("không tạo được nhóm mua sắm local")
	}
	qualityDescription := "Kiểm tra luồng đặt hàng, dữ liệu đầu vào và thông báo kết quả cho khách."
	quality, err := structure.CreateGroup(ctx, st.GroupCommand{ActorID: people.lead.userID, ProjectID: project.ID,
		Changes: st.GroupValues{Name: "Đặt hàng và đảm bảo chất lượng", Description: &qualityDescription}})
	if err != nil {
		return errors.New("không tạo được nhóm kiểm thử local")
	}
	startDate := "2026-12-24"
	tasks := make([]st.TaskDetail, 0, 4)
	for _, row := range []struct {
		name, description, criteria, hours, priority, endDate string
		groupID, skillID                                      int
	}{
		{"Hoàn thiện danh sách sản phẩm",
			"Xây dựng danh sách sản phẩm với ảnh, tên, giá và trạng thái còn hàng. Hỗ trợ tìm theo tên và lọc danh mục trên máy tính và điện thoại.",
			"1. Hiển thị đúng ảnh, tên, giá và tồn kho.\n2. Tìm theo tên và lọc danh mục chính xác; có hướng dẫn khi không có kết quả.\n3. Màn 375 px không tràn nội dung; tải lại vẫn đọc được dữ liệu.",
			"3.00", "HIGH", "2026-12-26", shopping.ID, skills[0]},
		{"Xây dựng giỏ hàng",
			"Cho khách thêm sản phẩm, thay đổi số lượng và xóa sản phẩm khỏi giỏ. Hiển thị đơn giá, thành tiền từng dòng và tổng tiền; có hướng dẫn khi giỏ trống.",
			"1. Thêm cùng sản phẩm cập nhật số lượng, không nhân dòng sai.\n2. Tổng tiền thay đổi đúng khi tăng, giảm hoặc xóa.\n3. Không nhận số lượng bằng 0 hoặc vượt tồn kho.\n4. Giỏ trống có hướng dẫn quay lại mua sắm.",
			"4.00", "HIGH", "2026-12-28", shopping.ID, skills[0]},
		{"Kiểm thử luồng đặt hàng",
			"Kiểm thử từ giỏ hàng đến xác nhận đặt hàng. Đối chiếu người nhận, sản phẩm, tổng tiền và thông báo; kiểm cả dữ liệu thiếu hoặc không hợp lệ.",
			"1. Có test case, bước thực hiện và kết quả mong đợi.\n2. Kiểm dữ liệu người nhận hợp lệ, thiếu số điện thoại và thiếu địa chỉ.\n3. Tổng tiền khớp giỏ; xác nhận lặp không tạo đơn trùng.\n4. Báo cáo ca đạt và lỗi kèm bước tái hiện.",
			"2.50", "HIGH", "2026-12-29", quality.ID, skills[1]},
		{"Hiển thị chi tiết sản phẩm",
			"Hoàn thiện ảnh, tên, giá, mô tả và tồn kho của sản phẩm. Khách chọn số lượng và thêm vào giỏ; sản phẩm hết hàng cần được thể hiện rõ.",
			"1. Hiển thị đầy đủ thông tin của đúng sản phẩm.\n2. Có nhãn Hết hàng và chặn thêm vào giỏ khi tồn kho bằng 0.\n3. Chọn số lượng trong giới hạn tồn kho.\n4. Đọc được trên màn 375 px.",
			"2.00", "MEDIUM", "2026-12-25", shopping.ID, skills[0]},
	} {
		task, err := structure.CreateTask(ctx, st.TaskCommand{ActorID: people.lead.userID, ProjectID: project.ID,
			Changes: st.Spec{GroupID: row.groupID, Name: row.name, Description: row.description, Criteria: row.criteria,
				Estimate: row.hours, Priority: row.priority,
				Requirements: []st.RequirementValue{{SkillID: row.skillID, Level: "INTERMEDIATE", Weight: 3, Mandatory: true}}},
			StartDate: &startDate, EndDate: &row.endDate})
		if err != nil {
			return errors.New("không tạo được công việc An Nhiên local")
		}
		tasks = append(tasks, task)
	}
	if err = assignExecutionDemo(ctx, conn, people, project.ID, tasks); err != nil {
		return err
	}
	return prepareDemoSubmissions(ctx, conn, people, tasks)
}

func prepareExecutionSkills(ctx context.Context, conn *pgx.Conn, people demoPeople) ([]int, error) {
	catalogRepo, err := postgres.NewSkillCatalogRepository(conn, 10*time.Second)
	if err != nil {
		return nil, err
	}
	catalog := sc.NewService(catalogRepo)
	category, err := catalog.Create(ctx, sc.Command{ActorID: people.director.userID, Kind: sc.Categories, Name: "Phát triển ứng dụng web"})
	if err != nil {
		return nil, errors.New("không tạo được nhóm kỹ năng web local")
	}
	skillRepo, err := postgres.NewSkillChangeRepository(conn, 10*time.Second)
	if err != nil {
		return nil, err
	}
	changes := sk.NewService(skillRepo)
	ids := make([]int, 0, 2)
	for i, row := range []struct{ name, years, note string }{
		{"React", "2.0", "Xây dựng giao diện component, quản lý state và xử lý biểu mẫu."},
		{"Kiểm thử chức năng", "1.5", "Viết test case, đối chiếu tiêu chí và kiểm thử luồng mua hàng."},
	} {
		skill, err := catalog.Create(ctx, sc.Command{ActorID: people.director.userID, Kind: sc.Skills, Name: row.name, CategoryID: category.ID})
		if err != nil {
			return nil, errors.New("không tạo được kỹ năng web local")
		}
		request, err := changes.Submit(ctx, sk.SubmitInput{ActorID: people.worker.userID, EmployeeID: people.worker.employeeID, SkillID: skill.ID,
			Key:         fmt.Sprintf("24122026-0000-4000-8000-%012d", i+1),
			Proposed:    sk.Values{Level: "INTERMEDIATE", Years: &row.years, Note: &row.note},
			Explanation: "Đề nghị công nhận kỹ năng dựa trên bài đánh giá và các đầu ra đã hoàn thành."})
		if err != nil {
			return nil, errors.New("không tạo được đề nghị năng lực web local")
		}
		_, err = changes.Approve(ctx, sk.DecisionInput{ActorID: people.director.userID, RequestID: request.RequestID, ExpectedVersion: request.Version,
			Reason: "Đã đối chiếu bài đánh giá và chấp thuận mức Trung cấp."})
		if err != nil {
			return nil, errors.New("không công nhận được năng lực web local")
		}
		ids = append(ids, skill.ID)
	}
	return ids, nil
}

func assignExecutionDemo(ctx context.Context, conn *pgx.Conn, people demoPeople, projectID int, tasks []st.TaskDetail) error {
	readRepo, err := postgres.NewManualAssignmentReadRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	reads, err := ma.NewReadService(readRepo)
	if err != nil {
		return err
	}
	items := make([]ma.DraftItem, 0, len(tasks))
	for _, task := range tasks {
		spec, err := reads.Context(ctx, ma.TaskQuery{ActorID: people.lead.userID, ProjectID: projectID, TaskID: task.ID})
		if err != nil {
			return errors.New("không đọc được đặc tả phân công local")
		}
		candidates, err := reads.Candidates(ctx, ma.CandidateQuery{DirectoryQuery: ma.DirectoryQuery{ActorID: people.lead.userID},
			ProjectID: projectID, TaskID: task.ID, EmployeeID: people.worker.employeeID})
		if err != nil || len(candidates.Items) != 1 {
			return errors.New("không xác định được ứng viên local")
		}
		items = append(items, ma.DraftItem{TaskID: task.ID, EmployeeID: people.worker.employeeID,
			SpecFingerprint: spec.SpecFingerprint, SkillFingerprint: candidates.Items[0].SkillFingerprint})
	}
	repo, err := postgres.NewManualAssignmentRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	_, err = ma.NewConfirmService(repo).Confirm(ctx, ma.ConfirmInput{ActorID: people.lead.userID, ProjectID: projectID,
		Key: "24122026-0000-4000-9000-000000000001", Items: items})
	if err != nil {
		return errors.New("không xác nhận được phân công local")
	}
	startRepo, err := postgres.NewManualAssignmentStartRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	start, err := ma.NewStartService(startRepo)
	if err != nil {
		return err
	}
	_, err = start.Start(ctx, ma.StartInput{ActorID: people.pm.userID, ProjectID: projectID, ExpectedStatus: "PLANNING"})
	if err != nil {
		return errors.New("không bắt đầu được dự án An Nhiên local")
	}
	return nil
}

func prepareDemoSubmissions(ctx context.Context, conn *pgx.Conn, people demoPeople, tasks []st.TaskDetail) error {
	readRepo, err := postgres.NewTaskExecutionReadRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	transitionRepo, err := postgres.NewTaskExecutionTransitionRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	transitions, err := te.NewTransitionService(transitionRepo)
	if err != nil {
		return err
	}
	for _, task := range tasks[1:] {
		state, err := readRepo.Execution(ctx, te.OwnTaskQuery{ActorID: people.worker.userID, TaskID: task.ID})
		if err != nil {
			return errors.New("không đọc được lượt thực hiện local")
		}
		_, err = transitions.Start(ctx, te.TransitionInput{ActorID: people.worker.userID, TaskID: task.ID,
			ExpectedState: te.ExpectedState{ExpectedAssignmentID: state.AssignmentID, ExpectedStatusHistoryID: state.LastStatusHistoryID}})
		if err != nil {
			return errors.New("không bắt đầu được công việc local")
		}
	}
	submitRepo, err := postgres.NewTaskSubmissionRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	submissions, err := te.NewSubmissionService(submitRepo)
	if err != nil {
		return err
	}
	// Các key cố định chỉ thuộc DB fixture mới; không dùng để gửi lại trên lượt dev hiện hành.
	submit := func(taskID, sequence int, summary string) (int, error) {
		state, err := readRepo.Execution(ctx, te.OwnTaskQuery{ActorID: people.worker.userID, TaskID: taskID})
		if err != nil {
			return 0, err
		}
		result, err := submissions.Submit(ctx, te.SubmitInput{ActorID: people.worker.userID, TaskID: taskID,
			ExpectedAssignmentID: state.AssignmentID, ExpectedStatusHistoryID: state.LastStatusHistoryID,
			Key: fmt.Sprintf("24122026-0000-4000-a000-%012d", sequence), ResultSummary: summary})
		return result.Receipt.SubmissionID, err
	}
	_, err = submit(tasks[2].ID, 1, "Đã lập bộ test case cho giỏ hàng và đặt hàng, đối chiếu tổng tiền và kiểm thông tin người nhận. Đã kiểm dữ liệu hợp lệ, thiếu số điện thoại và thiếu địa chỉ; cần đối chiếu thêm trường hợp xác nhận đặt hàng lặp.")
	if err != nil {
		return errors.New("không chuẩn bị được kết quả chờ nghiệm thu local")
	}
	first, err := submit(tasks[3].ID, 2, "Đã hoàn thiện ảnh, tên, giá và mô tả sản phẩm; hỗ trợ chọn số lượng và thêm vào giỏ. Đề nghị kiểm tra trạng thái sản phẩm hết hàng.")
	if err != nil {
		return errors.New("không tạo được lần nộp đầu local")
	}
	decisionRepo, err := postgres.NewTaskDecisionRepository(conn, 10*time.Second)
	if err != nil {
		return err
	}
	decisions, err := te.NewDecisionService(decisionRepo)
	if err != nil {
		return err
	}
	_, err = decisions.RequestChanges(ctx, te.RequestChangesInput{ActorID: people.lead.userID, SubmissionID: first,
		Reason: "Bổ sung nhãn Hết hàng và chặn nút thêm vào giỏ khi tồn kho bằng 0; kiểm lại giao diện điện thoại."})
	if err != nil {
		return errors.New("không lưu được yêu cầu chỉnh sửa local")
	}
	second, err := submit(tasks[3].ID, 3, "Đã bổ sung nhãn Hết hàng, chặn thêm vào giỏ khi tồn kho bằng 0 và kiểm bố cục màn 375 px. Ảnh, giá, mô tả và chọn số lượng đã được đối chiếu theo tiêu chí.")
	if err != nil {
		return errors.New("không tạo được lần nộp lại local")
	}
	comment := "Đáp ứng tiêu chí trang chi tiết sản phẩm; trạng thái hết hàng và giao diện điện thoại đã rõ ràng."
	_, err = decisions.Accept(ctx, te.AcceptInput{ActorID: people.lead.userID, SubmissionID: second, Comment: &comment})
	if err != nil {
		return errors.New("không nghiệm thu được kết quả local")
	}
	return nil
}

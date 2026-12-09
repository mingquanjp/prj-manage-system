# Chuẩn bị backend — snapshot 05–06/11/2026

[Hiện trạng và nguồn dùng tiếp](../README.md) · [Mục lục lịch sử](README.md)

Các ghi nhận dưới giữ đầu vào và kết quả của đợt chuẩn bị trước triển khai. Câu “chưa code”, số nguồn, estimate và checkpoint chỉ áp dụng tại mốc ghi; không dùng thay cách chạy hiện hành.

### Proposal auth — cập nhật 06/11/2026

**Jira DATN hiện hành:** dùng [board 1 trên site Jira riêng](https://datn-mingquanjp.atlassian.net/jira/software/projects/DATN/boards/1). Người dùng đã đối chiếu đủ 1 Epic và 20 ticket. Tích hợp GitHub trên site mới cần xác minh trong mục Development. Lượt import ngày 07/11/2026 trên site cũ, board 2, là bằng chứng lịch sử về ticket, Blocks và Rank. Xem [workflow Jira–GitHub](../ai/workflow.md) trước khi thao tác.

- [Feature đầu: đăng nhập và phiên truy cập](../proposals/backend-auth-session.md), D01 phối hợp D02: năm route login/me/csrf/logout/đổi mật khẩu lần đầu; chưa gồm tạo tài khoản, gửi thư, reset hoặc API dự án.
- Người dùng đã duyệt A01–A09: email công ty được trim/so không phân biệt hoa thường; phiên 8 giờ tuyệt đối; cookie/CSRF; mật khẩu mới ≥15 ký tự Unicode, ≤72 byte UTF-8; phiên hạn chế và thu hồi mọi phiên khi đổi lần đầu. Xem [baseline](../business-baseline-2026-10-20.md), security và proposal để biết giới hạn/phần hoãn.
- Hướng test là PostgreSQL local riêng (Docker, major 18), dữ liệu giả; hướng DB là migration tiến thêm, giữ 000001. Chưa dựng môi trường hoặc duyệt mapping/SQL auth cụ thể. Riêng 000002 thêm cờ đã diễn tập nhánh Neon tạm, chưa áp production theo mapping 5C.
- Proposal theo 10 mục template; WBS 9 nhóm/33 đơn vị công việc (gom thành [20 ticket theo đầu ra](../proposals/backend-auth-session-tickets.md)), 105 giờ cơ sở và 21 giờ dự phòng đề xuất; không phải thời gian còn lại hoặc cam kết ngày lịch. Đã soạn [OpenAPI auth](../api/auth.openapi.json) và ports tại proposal mục 5.3; chưa giao task Go/Jira hoặc có code/test auth runtime. Các sơ đồ/kiểm tra tài liệu không chứng minh runtime đã hoạt động.

### Phân miền backend — 05/11/2026

- [Bản đồ miền](../product/business-domains.md): đề xuất 6 miền nghiệp vụ và 1 phần hỗ trợ thông báo trong cùng backend/DB; ánh xạ đủ 62 FR, trách nhiệm 33 bảng thiết kế, phụ thuộc và các luồng cần phối hợp. Nguồn là FR/workflow, kiến trúc và quyết định DB hiện hành; không sao chép lại AC hay đổi schema.
- Review các ranh giới: D06 đề xuất/D04 chốt giao việc; D04 nghiệm thu/D05 hiệu chỉnh; D02 hành chính/D03 công nhận kỹ năng; D01 quyền hệ thống/D04 trách nhiệm dự án. Phân miền không thành microservice hoặc cho phép commit rời khi nghiệp vụ cần nguyên tử. Các điểm mở O01–O09 giữ tại FR.
- Đã kiểm tra mỗi FR có một nơi chủ trì, mỗi bảng DBML có một đầu mối, số lượng từng nhóm và liên kết; 9 test harness, kiểm kê 202 nguồn và `git diff --check` đạt. Chỉ kiểm kê/review tài liệu, chưa kiểm chứng code/DB/concurrency. Chưa chốt package/API/feature đầu/WBS/Jira hoặc sửa Go/SQL/FE; giữ thay đổi có sẵn, chưa stage/commit/push. Sau duyệt bản đồ mới chọn feature và viết proposal.

### Chuẩn bị yêu cầu backend — 05/11/2026

- [Bản FR/AC dự thảo](../product/functional-requirements.md): sau review có 62 FR đang dùng, 1 quy tắc BR và 2 yêu cầu dùng chung CR. Ba ID cũ chuyển loại, ba ID mới tách hành vi khác mục đích; có bảng ánh xạ, không tăng phạm vi nghiệp vụ. Đối chiếu UC dạng văn bản, phân biệt đích với FE mô phỏng/backend skeleton, ghi riêng điểm mở. Các nhóm đọc chưa phải miền/package Go đã chốt.
- Phạm vi đợt tài liệu: lập yêu cầu trước; không sửa Go/SQL/DBML, chọn dependency, chạy DB hoặc tạo Jira. Tiếp theo phân miền → chọn feature → proposal/API/WBS/estimate → chốt phần tự viết Go → triển khai từng task. Chưa bắt đầu bài thực hành config.
- Review nội dung: phân biệt đổi mật khẩu/reset, tra cứu tài khoản/cấp quyền và effort/tải; chuyển địa chỉ thành BR và lịch sử/chống lặp thành CR có phạm vi áp dụng. Bớt chi tiết lưu trữ/API/bố cục trong FR, giữ dẫn chiếu contract đã chốt; cập nhật bảng bao phủ UC và điểm mở theo ID mới. Chênh lệch phạm vi chọn tất cả giữa workflow/contract FE vẫn ghi mở, không tự sửa nguồn.
- Kiểm tra sau chuẩn hóa: 9 test harness và kiểm kê 201 nguồn đạt; kiểm tra cấu trúc/nguồn/AC của 62 FR + 1 BR + 2 CR, đủ ánh xạ UC/ID cũ–mới và đường dẫn nội bộ; `git diff --check` đạt. Các kiểm tra cấu trúc không thay review ngữ nghĩa. Không chạy lại UI/Go/DB vì không sửa code; giữ thay đổi Git/harness có sẵn, chưa stage/commit/push.

### Chuẩn bị Git/harness backend — 05/11/2026

- Mục tiêu đợt đầu: sửa phạm vi ignore binary và kiểm kê nguồn backend để entrypoint server không bị bỏ sót khi bàn giao Git.
- Nguồn: [chỉ dẫn agent](../../AGENTS.md), [kiến trúc](../../.claude/docs/architecture.md), [kiểm thử](../../.claude/docs/testing_verification.md); giữ nguyên nghiệp vụ hiện hành.
- Ngoài phạm vi: sửa config/URL DB/log khởi động, API nghiệp vụ, schema, dependency, chạy server/migration/seed hoặc kết nối DB. Config là phần người thực hiện tự viết với agent hướng dẫn và review, chưa hoàn thành trong đợt Git/harness.
- Tiêu chí đạt: binary ở gốc vẫn bị ignore; `cmd/server/main.go` không bị ignore; harness kiểm kê nguồn Go/SQL cùng module/Makefile và từ chối nguồn chưa có trong index khi dùng `--staged`; test hồi quy harness đạt.
- Bài thực hành **dự kiến, chưa bắt đầu**: validation config và table-driven test không đọc `.env`. Phạm vi kỹ thuật/tiêu chí sẽ chốt trong proposal/WBS và phân công task trước khi người dùng tự viết; không coi nội dung gợi ý trước đây là lệnh triển khai ngay. Cách nạp `.env`, xử lý hostname và che lỗi khởi động là các mục nền còn cần thiết kế riêng.
- Kết quả Git/harness: 9 test harness đạt; kiểm kê 200 file nguồn đạt; `git diff --check` đạt. Entry point server hiện được nhận diện là untracked, cần đưa vào commit khi người dùng yêu cầu. Đây chưa là xác nhận nguồn đã được commit/clone đầy đủ; không thay kiểm tra Go hoặc DB. Không sửa mã Go trong lượt này.

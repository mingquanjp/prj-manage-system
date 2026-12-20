# Thực hiện công việc và nghiệm thu đầu ra

Ngày lập: 20/12/2026. Mã thiết kế TEX (Task Execution and Acceptance). Nguồn đối chiếu: main `beb20ce` sau PR #112, migration hiện có tới 000010. Bộ TEX đang ở bước thiết kế, chưa triển khai API/schema/UI. [Epic DATN-82](https://datn-mingquanjp.atlassian.net/browse/DATN-82) gồm task DATN-83 tới DATN-91; [nguồn nhập và cách đối soát](../../scripts/jira/README-tex.md#5-snapshot-đã-nhập).

[OpenAPI](../api/task-execution.openapi.json) quy định HTTP; [SQL/test plan](backend-task-execution-sql-plan.md) quy định migration, giao dịch và ca kiểm; [brief UI](../design/task-execution-ui.md) quy định tương tác trên màn hình.

## 1. Nguồn và hiện trạng

Nguồn nghiệp vụ: phần hiện hành của [delivery-plan](../ai/delivery-plan.md), [FR-049 tới FR-052, FR-059/060 và CR-001/002](../product/functional-requirements.md), [UC004](../../.claude/docs/project_task_assignment_workflow.md), [effort mục 4](../../.claude/docs/work_effort_workflow.md), [quyền](../../.claude/docs/roles_permissions.md), [baseline 12/10](../business-baseline-2026-10-12.md) và [domain rules](../../.claude/docs/domain_rules.md). Thiết kế dữ liệu theo [dictionary 5A](../design/database-step5a-core-dictionary-2026-10-14.md) mục 6, 8 tới 11 và [5B](../design/database-step5b-supporting-dictionary-2026-10-14.md) mục 19, 21. Các phần hoãn giữ trạng thái chưa triển khai tại nguồn gốc.

Nguồn kỹ thuật: [kiến trúc](../../.claude/docs/architecture.md), [bảo mật](../../.claude/docs/security.md), [API design](../../.claude/docs/api_design.md), [MAS](backend-manual-assignment.md), [SQL MAS](backend-manual-assignment-sql-plan.md), [đầu vào DATN-81](../api/auth-runbook.md#đầu-vào-cho-hai-đợt-tiếp-nối), [evidence MAS](../../scripts/authdb/evidence/mas.md#datn-81), [web instructions](../../web/AGENTS.md), [web README](../../web/README.md), [screen contract UI14](../design/figma-make/screen-contracts.md), [workflow bàn giao](../ai/workflow.md).

MAS đã lưu phân công thật, cho PM bắt đầu dự án và nhân viên đọc việc đang được giao. Có ba điểm TEX cần xử lý:

- `MyTasksRepository` hiện JOIN `assignments.ended_at IS NULL`. Sau nghiệm thu, lượt giao kết thúc nên cần đường đọc đóng góp riêng; thêm DONE vào bộ lọc hiện tại sẽ không lấy lại được dữ liệu.
- `work_logs` vẫn dùng cấu trúc cũ; chưa có bảng lưu các lần nộp. Màn thực hiện/nghiệm thu trong demo chỉ được dùng để tham khảo bố cục.
- Guard chọn PTCM đang chặn mọi người từng có phân công trong dự án. Khi có lượt kết thúc thật, guard cần phân biệt task đã kết thúc với đầu ra còn phải nghiệm thu.

## 2. Mục tiêu và demo

Sau khi PM bắt đầu dự án, nhân viên mở công việc, bấm Bắt đầu, tạm dừng có lý do rồi tiếp tục và nộp kết quả. PTCM nhận thông báo, đối chiếu tiêu chí và yêu cầu chỉnh sửa. Nhân viên nhận thông báo, sửa rồi nộp lần hai để PTCM nghiệm thu. Khi tải lại, công việc ở trạng thái DONE, lượt giao đã kết thúc và tải công việc giảm; nhân viên vẫn xem được các lần nộp và kết luận của mình.

Nhật ký rỗng vẫn được nộp và nghiệm thu. Giao diện ghi "Chưa có thời gian ghi nhận"; không quy thành 0 giờ thực tế hoặc dùng thời gian dự kiến thay thế. Nghiệm thu một công việc không tự hoàn thành dự án. PTCM tự đối chiếu các minh chứng; hệ thống không xác minh nội dung ngoài ứng dụng.

## 3. Phạm vi và giới hạn FR

| Đầu ra | Phạm vi |
| --- | --- |
| F1 Người thực hiện | Bắt đầu, tạm dừng, tiếp tục, nộp và đọc các lần nộp; xem đóng góp thuộc lượt đã kết thúc |
| F2 PTCM | Hàng chờ theo dự án, đối chiếu tiêu chí, lần nộp và bản chụp nhật ký; trả sửa hoặc nghiệm thu một lần |
| F3 Thông báo và bàn giao | Nộp gửi PTCM; kết quả gửi người nộp; mở đúng task sau GET kiểm quyền, demo có UI, HTTP và PG thật |

Các FR được đối chiếu theo phạm vi sau. Chỉ cập nhật trạng thái đạt khi có đủ bằng chứng cho AC tương ứng.

| FR | Phần TEX cần kiểm | Giới hạn |
| --- | --- | --- |
| FR-049 | Đọc việc đang giao và đóng góp riêng sau DONE, không lộ nội dung của người nhận sau | Chưa kiểm đầy đủ các biến thể giao lại, hủy task hoặc đóng dự án chưa có luồng ghi thật |
| FR-050 | Bắt đầu, tạm dừng có lý do, tiếp tục; cho phép nhiều việc đang làm | Thao tác trạng thái không sinh nhật ký hoặc giờ làm |
| FR-051 | Nộp đúng lượt, giữ bản chụp nhật ký và lịch sử các lần nộp | Nhật ký rỗng hợp lệ; nội dung đã nộp không bị sửa |
| FR-052 | PTCM trả sửa hoặc nghiệm thu theo tiêu chí đã khóa | Không tự nghiệm thu, mở lại DONE hoặc thêm phạm vi dưới yêu cầu sửa |
| FR-059/060 | Ba sự kiện TEX, đọc thông báo chính chủ và mở tài nguyên sau kiểm quyền | Chỉ bổ sung sự kiện TEX vào các luồng thông báo đã có |

CR-001/002 được kiểm cùng các thao tác và quyền đọc lịch sử ở trên. Tổng hợp kết quả nghề nghiệp của FR-042 chưa thuộc đợt này; không nhận hoàn thành toàn D04, D05 hoặc toàn bộ thông báo.

Ngoài phạm vi: tạo/sửa/xóa nhật ký và giao diện hiệu chỉnh; tải tệp, storage/CV; bình luận; tự động kiểm PR; sửa đặc tả đã khóa; giao lại/thu hồi; mở lại DONE; hoàn thành/đóng/hủy dự án; phương pháp và engine gợi ý. TEX chỉ nâng cấu trúc nhật ký để chụp đúng dữ liệu tại lần nộp, chưa tạo API nhập giờ hoặc bảng lịch sử/hiệu chỉnh chưa dùng. Dùng các thư viện và primitives hiện có.

## 4. Các lựa chọn thiết kế

### TEX-A01: Trách nhiệm và quyền đọc

Server lấy người thao tác từ phiên và kiểm lại user/employee ACTIVE, liên kết đúng, phiên không limited. Chỉ người hiện được giao, đồng thời không là PTCM của dự án, được bắt đầu, tạm dừng, tiếp tục hoặc nộp khi dự án IN_PROGRESS. Vai trò PM, Giám đốc, HR hoặc Admin riêng lẻ không cho phép làm thay.

PTCM hiện hành được đọc các lần nộp và quyết định trong dự án phụ trách. Người từng thực hiện đầu ra đang xét không được tự nghiệm thu, kể cả đã kết thúc lượt giao hoặc có nhiều vai trò. PM chỉ được đọc đặc tả và trạng thái theo PST; quyền đó không mở minh chứng hoặc bản chụp nhật ký.

Sau DONE, giữ `current_assignee_id` cuối và kết thúc lượt giao với end_reason DONE. API đóng góp trả đặc tả đã khóa, mốc giao/kết thúc và các lần nộp thuộc đúng lượt của người đọc. Nội dung hay người thực hiện ở lượt khác không được đưa vào kết quả. ID người thao tác, người nộp và người nghiệm thu được giữ nguyên khi trách nhiệm thay đổi; tên/chức danh hiện hành không được trình bày như bản chụp danh tính quá khứ. Đọc đóng góp không cấp lại quyền thực hiện hoặc quyền xem toàn dự án.

Khi chỉ định PTCM, guard chặn người còn nhận task mở hoặc đã đóng góp vào đầu ra còn phải nghiệm thu trong dự án. Lịch sử ở task đã kết thúc không cấm người đó được chỉ định về sau. Khi nghiệm thu, server vẫn kiểm mọi đóng góp trên task cụ thể. Quy tắc này theo baseline; đợt TEX chưa có giao diện giao lại hoặc người nghiệm thu thay.

### TEX-A02: Trạng thái và bản đã đọc

Bắt đầu chỉ nhận ASSIGNED; Tạm dừng chỉ nhận IN_PROGRESS và bắt buộc lý do; Tiếp tục chỉ nhận PAUSED. Lệnh gửi expected_assignment_id và expected_status_history_id từ GET execution. Sau kiểm quyền, server kiểm dự án IN_PROGRESS, so lượt giao/dòng lịch sử mới nhất rồi mới xét trạng thái nguồn. Vì vậy, hai tab dùng cùng bản đã đọc chỉ có một tab thành công; tab còn lại nhận STALE_TASK. Cặp định danh này cũng phát hiện trạng thái đổi đi rồi quay lại giá trị cũ (ABA), không cần thêm version trên mọi bảng.

Nộp từ IN_PROGRESS dùng cùng bản đã đọc, với thứ tự kiểm trên sau khi tra bản ghi chống gửi trùng. Trả sửa/nghiệm thu dùng submission_id của lần đã đọc; server kiểm lần nộp chưa có kết luận và vẫn là lần đang chờ của lượt hiện hành. Sau kiểm quyền, lần đã có kết luận trả SUBMISSION_ALREADY_REVIEWED trước lỗi trạng thái chung. Nội dung, minh chứng và kết luận đã lưu không có API sửa. Khi chưa xác định kết quả commit, hệ thống không tự chạy lại giao dịch.

### TEX-A03: Nội dung nộp và bản chụp nhật ký

Tóm tắt kết quả, lý do tạm dừng và lý do trả sửa phải có từ 1 tới 2000 code point sau trim Unicode. Nhận xét nghiệm thu là tùy chọn, tối đa 2000 code point; chuỗi trắng chuyển thành null. Giữ nguyên nội dung bên trong, không tự chuẩn hóa NFC hoặc bỏ dấu.

Minh chứng có tối đa 10 URL, mỗi URL tối đa 2048 code point sau trim. URL phải tuyệt đối, dùng http/https và có host; không chứa user/password, ký tự điều khiển hoặc khoảng trắng. Giao diện tách mỗi dòng thành một URL, giữ thứ tự và giữ path/query. Hệ thống không tải nội dung URL hoặc lưu thông tin đăng nhập; form nhắc tránh đường dẫn chứa bí mật. Giới hạn byte của toàn bộ body vẫn áp dụng riêng.

Client chỉ gửi các trường đầu vào trong canonical, không gửi người thao tác, trạng thái, thời điểm, số lần nộp hoặc log_snapshot. Server chụp nhật ký hiệu lực thuộc đúng lượt với schema_version=2; nhật ký rỗng vẫn hợp lệ. Thay đổi nhật ký về sau không sửa bản chụp cũ. Tổng phút được tính từ các dòng, không lưu thêm total_minutes.

ACCEPTED và REJECTED là kết luận của một lần nộp. REJECTED giữ lần nộp cũ và đưa task về IN_PROGRESS để sửa, khác với trạng thái kết thúc REJECTED của đề nghị kỹ năng.

### TEX-A04: Gửi trùng và kết quả chưa rõ

Chỉ thao tác nộp dùng Idempotency-Key UUIDv4 chữ thường, trong phạm vi người nộp, operation TEX_SUBMIT và task, thời hạn 24 giờ. Server kiểm phiên và quyền trên đúng lượt trước khi tra bản ghi chống gửi trùng (ledger). Key cùng payload trả lại biên nhận (receipt) đã lưu trước khi xét dữ liệu cũ hay trạng thái hiện hành, kể cả sau trả sửa hoặc DONE. Lượt đã kết thúc vẫn được đối soát nếu thuộc chính người nộp; key không cấp quyền vào task của người khác. Dùng lại key cho payload khác hoặc key hết hạn trả 409; hệ thống không tự đổi key.

Hash dùng JSON array có kiểu `[1,task_id,expected_assignment_id,expected_status_history_id,summary,links]` sau chuẩn hóa ở A03, giữ thứ tự links. Biên nhận chỉ gồm submission_id, task_id, assignment_id và submitted_at. Bản ghi key và biên nhận được commit cùng lần nộp, không lưu bản giữ chỗ riêng. Phép POST tra kết quả nhận key trong body và khóa người thao tác trước ledger như MAS; không đưa key vào URL hoặc log. RESULT_NOT_FOUND vẫn là kết quả chưa rõ vì phép tra có thể tới trước lệnh nộp.

Bắt đầu, Tạm dừng, Tiếp tục và quyết định nghiệm thu dùng bản đã đọc hoặc kết luận đã có để chặn áp dụng lại, không thêm ledger. Khi mất phản hồi, người dùng đối soát bằng GET; chỉ thấy trạng thái mong muốn chưa đủ để khẳng định chính thao tác vừa gửi đã thành công. Frontend không tự gửi lại lệnh ghi. Riêng nộp có thể tra biên nhận bằng key; sau reload mất key thì chỉ hiển thị lịch sử server trả về.

### TEX-A05: Thông báo

Ba sự kiện dự kiến là TASK_SUBMITTED, TASK_CHANGES_REQUESTED và TASK_ACCEPTED, cùng resource TASK_SUBMISSION. Resource ID là submission_id để mở đúng lần nộp. Canonical thông báo duy nhất vẫn là [PCA](../api/profile-change-approval.openapi.json). Phần TEX được ghi trong extension planned; các loại đã triển khai chưa đổi.

Thông báo được lưu cùng giao dịch nghiệp vụ. Nội dung dùng mẫu cố định, không chứa tóm tắt, link, lý do, nhật ký hoặc thông tin liên hệ. Lịch sử trạng thái và lần nộp đã lưu dấu vết nên không thêm audit trùng sự kiện.

Khi nộp, thông báo gửi user liên kết với PTCM hiện hành. User bị khóa, phiên limited hoặc nhân viên nhận thông báo inactive không chặn người thực hiện nộp; PTCM phải có phiên hợp lệ khi mở hoặc quyết định. Nếu liên kết bị thiếu hoặc đổi sang người chưa nằm trong tập khóa, giao dịch trả REFERENCE_CONFLICT và rollback, không tự chọn PM thay.

Kết quả nghiệm thu/trả sửa được gửi tới user của người nộp. Trạng thái khóa/limited của người nhận không hạn chế quyền quyết định hợp lệ của PTCM; hệ thống không tạo tài khoản hoặc gửi thay.

### TEX-A06: URL đã được Quân xác nhận ngày 20/12

Nhân viên dùng `/my-tasks?task_id=<id>`, với hai tab Đang được giao và Đóng góp đã kết thúc. PTCM dùng `/projects/{id}?view=structure&task_id=<id>` ngay trong workspace dự án. Với đóng góp đã kết thúc, giao diện tra task_id, lấy các lượt thuộc chính người đọc rồi GET chi tiết đúng assignment. Nếu có nhiều lượt về sau, lựa chọn lượt nằm trong bộ nhớ màn hình. Khi reload mà không còn lượt mở, hiển thị đóng góp gần nhất và cho chọn các lượt trong quyền; lịch sử không cấp lại quyền trên lượt hiện hành của người khác.

Chọn thông báo sẽ GET lần nộp để kiểm quyền trước. Thành công mới xác định project/task/assignment, mở đúng URL và chọn lần nộp trong bộ nhớ màn hình; sau đó đánh dấu thông báo đã đọc và đóng panel. Reload đọc lại task và các lần nộp, không thêm submission_id vào URL đã chốt. Mất quyền tài nguyên vẫn cho đánh dấu thông báo chính chủ riêng. Giữ đích sau login, cổng đổi mật khẩu và khung thông báo hiện có; chưa có polling.

## 5. Thiết kế tổng thể

### 5.1. Kiến trúc và ranh giới

```mermaid
flowchart TB
    Self["Nhân viên · Việc của tôi / Đóng góp"] --> HTTP["Auth + HTTP TEX · DTO và lỗi"]
    Review["PTCM · Chi tiết task / Chờ nghiệm thu"] --> HTTP
    HTTP --> Service["Service TEX · Use case và ports"]
    Service --> Adapter["Adapter PostgreSQL · Khóa và transaction"]
    Adapter --> DB[("PST/MAS · tasks/assignments/history<br/>submissions/logs · notifications/keys")]
    Panel["Panel thông báo hiện có"] --> Notification["GET/read thông báo PCA"]
    Notification --> DB
    Panel -.->|"GET submission trước khi mở"| HTTP
```

Sơ đồ thể hiện luồng gọi. Transport gọi service; adapter PostgreSQL thực thi interface do service khai báo; composition root lắp các thành phần. Service độc lập với pgx và HTTP. Tái sử dụng phần auth, chuẩn hóa, phân loại lỗi và ghi thông báo đã có khi contract phù hợp. Mỗi thao tác ghi của repository chịu trách nhiệm trọn giao dịch; handler không ghép nhiều lần ghi rời nhau.

### 5.2. Dữ liệu

```mermaid
flowchart LR
    Task["tasks · Đặc tả khóa / status / accepted_at"] --> Project["projects · IN_PROGRESS / PTCM"]
    Assignment["assignments · Lượt giao / bộ ended"] --> Task
    Submission["task_submissions · Nội dung bất biến / kết luận một lần"] -->|"FK cùng assignment/task/employee"| Assignment
    Logs["work_logs · assignment / phút / deleted_at"] --> Assignment
    History["task_status_history · actor user"] --> Task
    Submission -.->|"snapshot v2 tại lúc nộp"| Logs
    Notice["notifications · recipient user"] -.->|"submission_id"| Submission
    Key["idempotency_records · receipt nộp"] -.-> Submission
```

Đặc tả khóa sau first_assigned_at nên GET trả các trường cần đối chiếu, không sao chép kỹ năng chính thức hoặc tiêu chí vào từng lần nộp. Bản chụp nhật ký giữ dữ liệu tại thời điểm nộp, tách với nhật ký hiện hành. Ràng buộc DDL và quyền ghi lịch sử/kết luận được quy định tại SQL mục 2 và 4.

### 5.3. Trạng thái và vai trò

```mermaid
flowchart LR
    A["ASSIGNED"] -->|"Nhân viên bắt đầu"| I["IN_PROGRESS"]
    I -->|"Tạm dừng có lý do"| P["PAUSED"]
    P -->|"Tiếp tục"| I
    I -->|"Nộp + snapshot + thông báo"| R["PENDING_REVIEW"]
    R -->|"PTCM trả sửa có lý do"| I
    R -->|"PTCM nghiệm thu + đóng lượt"| D["DONE"]
```

Mỗi chuyển trạng thái đều kiểm dự án IN_PROGRESS và quyền hiện hành. DONE không có nhánh quay lại. TEX giữ nguyên đặc tả, estimate, requirements và first_assigned_at. Công việc PAUSED hoặc PENDING_REVIEW vẫn tính tải; DONE được loại khỏi phép tính tải MAS.

## 6. Giao dịch, API và UI

### 6.1. Khóa và ranh giới nguyên tử

Trước giao dịch, đọc các ID của người thao tác, người thực hiện, PTCM và người nhận thông báo. Khóa users theo ID tăng dần, tiếp đến employees tăng dần, project, task, assignments rồi các lần nộp, nhật ký và key liên quan theo SQL. Sau khóa, kiểm lại các liên kết. Nếu chuyển sang người chưa được khóa thì trả REFERENCE_CONFLICT; không lấy thêm khóa ngược thứ tự. Khóa người thực hiện phối hợp với xác nhận phân công ở dự án khác; không khóa danh mục hoặc năng lực chính thức khi không dùng chúng. Thao tác chỉ định PTCM và các đường ghi tương lai phải theo cùng giao thức.

Các phần ghi phải cùng commit hoặc cùng rollback:

| Thao tác | Dữ liệu lưu trong giao dịch |
| --- | --- |
| Bắt đầu, tạm dừng, tiếp tục | Trạng thái task và lịch sử trạng thái |
| Nộp | Lần nộp, bản chụp nhật ký, PENDING_REVIEW và lịch sử, thông báo, key và biên nhận |
| Trả sửa | Kết luận REJECTED, người/thời điểm/lý do, task IN_PROGRESS và lịch sử, thông báo; lượt giao vẫn mở |
| Nghiệm thu | Kết luận ACCEPTED, người/thời điểm, DONE và accepted_at, lịch sử, bộ kết thúc lượt giao và thông báo; giữ người nhận cuối |

### 6.2. Nộp và đối soát

```mermaid
sequenceDiagram
    actor E as Nhân viên
    participant UI as Việc của tôi
    participant API as Service / PG adapter
    participant DB as PostgreSQL
    E->>UI: Xác nhận nộp bản đã đọc
    UI->>API: POST submit + key + expected history
    API->>DB: BEGIN / khóa người, project, task, assignment
    API->>DB: Kiểm quyền / tra key trước stale
    alt Key đã có và cùng payload
        DB-->>API: Receipt cũ, không ghi thêm
    else Yêu cầu mới hợp lệ
        API->>DB: Snapshot logs / submission / history / notification / receipt
        API->>DB: COMMIT
    end
    alt Xác nhận commit hoặc replay
        API-->>UI: Receipt
        UI->>API: GET lần nộp / trạng thái có quyền
    else Commit chưa rõ hoặc mất phản hồi
        UI-->>E: Chưa xác định kết quả, khóa gửi lại tự động
        E->>UI: Chủ động đối soát
        UI->>API: POST tra receipt với key cũ
        API->>DB: Khóa actor / đọc ledger
        API-->>UI: Receipt hoặc RESULT_NOT_FOUND / lỗi
    end
```

Lỗi validation, quyền, dữ liệu cũ hoặc ghi đã xác định thất bại làm rollback trước COMMIT. Gửi lại key sau khi có kết luận trả biên nhận cũ, không tạo thêm thông báo. Request bị hủy trước commit không được ghi ERROR như lỗi DB; timeout, SQL, kết nối và commit chưa rõ vẫn giữ phân loại riêng.

### 6.3. Quyết định nghiệm thu

```mermaid
sequenceDiagram
    actor P as PTCM hiện hành
    participant UI as Chi tiết task
    participant API as Service / PG adapter
    participant DB as PostgreSQL
    P->>UI: Đọc criteria và lần nộp
    UI->>API: GET submission có quyền
    P->>UI: Chấp nhận hoặc trả sửa
    UI->>API: POST quyết định theo submission_id
    API->>DB: BEGIN / khóa participants, project, task, assignment, submission
    API->>DB: Recheck PTCM / không self / chưa review / đang chờ
    alt Chấp nhận
        API->>DB: ACCEPTED + DONE + accepted_at + ended + history + notification
    else Trả sửa có lý do
        API->>DB: REJECTED + IN_PROGRESS + history + notification
    end
    API->>DB: COMMIT
    API-->>UI: Kết quả đã xác nhận hoặc COMMIT_OUTCOME_UNKNOWN
    UI->>API: GET đối soát, không tự POST lại
```

Sai quyền hoặc lần nộp đã có kết luận phải dừng trước khi ghi. Hai quyết định khóa cùng task và lần nộp nên chỉ một quyết định thành công. Nếu PTCM thay đổi trong lúc giao dịch chờ khóa, server phải thấy trách nhiệm mới; màn đang mở của người cũ không giữ lại quyền quyết định.

### 6.4. API và điểm ghép

Canonical TEX có 13 thao tác mới, đều ở trạng thái planned. Các API việc cá nhân MAS, task PST và hai API thông báo PCA giữ tại nguồn hiện có. Hàng chờ TEX trả task_id và submission_id để mở theo URL A06. Vì danh sách task PST chưa hỗ trợ lọc trạng thái, hàng chờ dùng API riêng; lọc một trang task không thể cho toàn bộ kết quả chờ nghiệm thu.

Danh sách đang giao tiếp tục dùng MAS. Chi tiết thực hiện chỉ dùng GET execution TEX, trả đủ đặc tả, người giao, trạng thái và bản đã đọc trong cùng snapshot. Người giao lấy từ assignment đã lưu, không suy từ PTCM hiện hành. Không ghép thêm GET chi tiết MAS; khi execution trả 404 mới tra đóng góp đã kết thúc theo A06.

| Method/path mới | Mục đích |
| --- | --- |
| GET `/api/my-tasks/{task_id}/execution` | Trạng thái, quyền thao tác và bản đã đọc của chính chủ |
| POST `/api/my-tasks/{task_id}/start` | Bắt đầu |
| POST `/api/my-tasks/{task_id}/pause` | Tạm dừng có lý do |
| POST `/api/my-tasks/{task_id}/resume` | Tiếp tục |
| POST `/api/my-tasks/{task_id}/submissions` | Nộp và lưu receipt theo key |
| POST `/api/my-tasks/{task_id}/submission-result` | Tra receipt, không ghi nghiệp vụ |
| GET `/api/my-contributions` | Danh sách lượt đã kết thúc của actor |
| GET `/api/my-contributions/{assignment_id}` | Chi tiết đóng góp đúng lượt |
| GET `/api/tasks/{task_id}/submissions` | Tìm lịch sử từ task, thu hẹp bằng assignment_id |
| GET `/api/task-submissions/{submission_id}` | Nội dung và kết luận lần nộp theo quyền |
| GET `/api/projects/{project_id}/task-reviews` | Hàng chờ PTCM hiện hành |
| POST `/api/task-submissions/{submission_id}/accept` | Nghiệm thu và đóng lượt |
| POST `/api/task-submissions/{submission_id}/request-changes` | Trả sửa, giữ lượt mở |

Mọi phản hồi có no-store; API nghiệp vụ không phát Set-Cookie. Kiểm auth, Origin/CSRF, JSON strict, Unicode và query allowlist theo canonical. Giới hạn body 64 KiB được đo từ byte thực đọc; auth/OAP/catalog giữ trần 8 KiB. Swagger chỉ công bố thao tác đã nối.

UI server tải dữ liệu qua adapter/resource bất đồng bộ và lấy quyền từ API. Refresh nền cùng phiên giữ nháp và bản đã đọc. Khi nhận 401/403 hoặc 404 tài nguyên, dọn dữ liệu theo phạm vi, hủy yêu cầu đang chờ và bỏ phản hồi cũ, kể cả khi lần gọi me tiếp theo lỗi 503. Thành công đã xác nhận mới hiện toast; lỗi dữ liệu cũ, quyền hoặc kết quả chưa rõ được giữ cạnh thao tác để đối soát bằng GET. Đóng/hủy không gửi POST. Các yêu cầu bàn phím, focus, nháp và màn nhỏ theo brief.

## 7. Kiểm chứng

[SQL mục 7](backend-task-execution-sql-plan.md#7-ma-trận-tex-db) quy định TEX-DB01 tới TEX-DB12. Khi triển khai, kiểm migration thật trên PG18 test thuộc runner sở hữu, gồm nâng từ head 10 đang có phân công, down/up trên DB case dùng một lần và metadata dirty. Ca cạnh tranh dùng hai connection, barrier và adapter thật khi đã có. Dữ liệu nhật ký chưa có adapter chỉ được tạo bằng writer test có kiểm soát và phải ghi rõ giới hạn bằng chứng.

Kiểm browser bằng agent-desktop với backend và PostgreSQL thật theo luồng demo mục 2. Sau nghiệm thu, đối chiếu đóng góp cá nhân, thông báo và tải; thử tải lại, đăng xuất và Back. Bổ sung hai tab, thay đổi quyền/phiên, bản cũ sau ABA, lỗi tại từng bước ghi, timeout, commit chưa rõ và màn 375 px. Ghi kết quả dọn môi trường. Các lệnh Go/PG/FE/static ở [tickets mục 4](backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi); đợt thiết kế chưa chạy DB hoặc browser sản phẩm.

## 8. Rủi ro và cổng bàn giao

| Rủi ro | Cách xử lý |
| --- | --- |
| DONE làm biến mất công việc | Đọc đóng góp theo assignment, không mở rộng JOIN hiện giao hoặc dựa current_assignee cho mọi lịch sử |
| Trạng thái quay lại giá trị cũ | So ID lịch sử mới nhất và lượt giao; lệnh nộp tra key trước khi xét bản cũ/trạng thái |
| Mất quyền hoặc PTCM đổi | Khóa và kiểm lại liên kết/trách nhiệm; UI dọn dữ liệu ngoài quyền, không mở quyền từ vai trò PM riêng |
| Nhật ký cũ chưa có mapping | Dừng migration để xác minh lượt giao và cách chuyển dữ liệu; không tự đổi giờ sang phút |
| Nhánh gợi ý sửa phần chung | Một người ghép router, thông báo và giao thức khóa; TEX độc lập với phương pháp, không tự mở RECOMMENDED |
| Lịch từ 24/12 tới 30/12 sát | Mục tiêu demo 24/12, đóng tính năng 26/12; báo phần thiếu và dành 27/12 tới 29/12 cho regression, giữ kiểm chứng và các luồng lõi đã chốt |

## 9. WBS và bàn giao

| WBS | Đầu ra | Phụ thuộc |
| --- | --- | --- |
| TEX-01 | Bàn giao bộ thiết kế, nguồn và kết quả review | Không |
| TEX-02 | Migration 11, guard và fixture bảo toàn head 10 | TEX-01 |
| TEX-03 | Đổi trạng thái, đọc việc đang giao và đóng góp chính chủ | TEX-02 |
| TEX-04 | Nộp, chụp nhật ký, chống gửi trùng và đọc các lần nộp | TEX-02 |
| TEX-05 | Nghiệm thu/trả sửa, hàng chờ và guard PTCM | TEX-03, TEX-04 |
| TEX-06 | 13 API HTTP, backend thông báo và Swagger | TEX-03, TEX-04, TEX-05 |
| TEX-07 | UI nhân viên, nộp và đóng góp | TEX-06 |
| TEX-08 | UI PTCM đối chiếu/quyết định | TEX-06 |
| TEX-09 | Ghép thông báo, kiểm xuyên luồng và bàn giao | TEX-07, TEX-08 |

T03/T04 có thể làm song song sau khi T02 bàn giao fixture và cả hai thống nhất ports/giao thức khóa. T04 kiểm nộp độc lập trên fixture IN_PROGRESS từ T02; replay sau quyết định có thể dùng fixture có nguồn khi T05 chưa xong. T05/T09 kiểm lại chuỗi Bắt đầu, nộp, trả sửa hoặc nghiệm thu rồi replay bằng adapter thật. T07/T08 làm song song sau T06. Tối đa hai task triển khai; DB và browser dùng chung chạy luân phiên. Chưa xác định estimate/remaining/actual, không tính công sức thiết kế đã làm thành remaining. Mã TEX dùng truy vết thiết kế; mapping Jira tại hướng dẫn nhập.

## 10. Bàn giao thiết kế

Quân xác nhận ngày 20/12/2026 các URL tại A06, tóm tắt bắt buộc và URL minh chứng tùy chọn tại A03. Phạm vi GR2 theo delivery-plan. Các lựa chọn kỹ thuật phải tuân thủ nguồn nghiệp vụ tại mục 1; TEX chưa có bằng chứng runtime.

Bộ nguồn đã được review nghiệp vụ, giao dịch/contract và nội dung tickets với ba sub-agent. Các điểm đã sửa gồm thứ tự lỗi khi hai tab cùng thao tác, giới hạn tìm kiếm sau trim, fixture độc lập cho T04 và tham chiếu riêng cho từng ticket. Lượt rà cuối về kiến trúc và độ đơn giản đã bỏ yêu cầu ghép hai GET cho chi tiết cá nhân: MAS giữ danh sách; execution TEX trả đủ chi tiết và người giao trong một snapshot. Hai sub-agent đã kiểm lại phần sửa này. Proposal, tickets, SQL plan và brief UI được biên tập theo humanizer; không còn P1/P2/P3 mở trong phần đã review. Đây là review thiết kế, chưa đánh giá độ phức tạp của code TEX chưa triển khai.

Kiểm tĩnh chạy lại ngày 20/12/2026: 78 test đạt, không skip; feature checker đạt 13 thao tác planned, 9 WBS, 9 ticket và 12 phụ thuộc; cả 5 sơ đồ Mermaid parse được. Mã sơ đồ giữ nguyên so với lượt đã xem đủ 5 preview. Harness đạt 703 nguồn sau khi thêm importer TEX, `git diff --check` đạt. Các lệnh ở tickets mục 4, parser dùng bundle VS Code local qua MERMAID_PREVIEW_DIR. Chưa chạy Go, PostgreSQL hoặc browser sản phẩm trong đợt tài liệu này.

[Importer TEX](../../scripts/jira/README-tex.md) dùng lại engine Jira hiện có, có journal riêng. Đã rà Epic và cả 9 ticket theo humanizer, kiểm lại description ADF cùng hai sub-agent. Lượt review ticket tiếp nối làm rõ T02 chỉ nâng log rỗng và T04 dùng fixture khi chưa có adapter quyết định; T05/T09 kiểm lại replay sau trả sửa và DONE bằng adapter thật. Hai điểm này đã được kiểm lại, không còn finding mở trong phần ảnh hưởng. Offline plan khớp 1 Epic, 9 Task và 12 Blocks; 122 test Python dùng Jira giả đã chạy lại và đạt trước bàn giao GitHub. Lượt APPLY và CHECK trên site thật xác nhận Epic DATN-82, task DATN-83 tới DATN-91, nội dung, parent/assignee/labels, 12 Blocks và Rank; journal không còn pending. Nguồn nhập khớp commit `d8e377edb52669674c4bdddbd6382767c1eeb971`; cách kiểm lại ở hướng dẫn importer. Nhập Jira không chứng minh runtime TEX.

Nguồn đối chiếu là main `beb20cec90a76e861c49a17318c525929f07551a` và các quyết định URL/minh chứng của Quân trong hội thoại ngày 20/12. SHA-256 sau nhận diện nội dung đã review; hash không thay phê duyệt hay bằng chứng runtime:

| Nguồn | SHA-256 |
| --- | --- |
| Canonical TEX | `7a30f27350d87b756232f25a26437abc3253f5135605a8a39c8ad115814c4fd3` |
| SQL/test plan | `6d723c597feb6c3b61f76c13fc1aad553e29846c5a17c5a0fad2d37024c6fc50` |
| Brief UI | `cde4d43ea8313fef749f894742b13b4be038ad9bb737cc1111ca82f0f8cd188d` |
| Tickets | `5a62680b05721bf1456b966a44a9b23f24dc37ba6e6a9135e09e12666fc1450d` |
| Canonical PCA + extension planned | `d47e0d275f8c3641ed7299d5f167a97a6082dce6e0c5a230df8f09c79ba434aa` |

### 10.1. DATN-83 — nguồn bàn giao và task tiếp nhận

PR [#113](https://github.com/mingquanjp/prj-manage-system/pull/113) đã merge bộ thiết kế và importer vào main `60168a1f183ce6eff726ef743f8581c9ceedb84f`. DATN-83 dùng phiên bản này để bàn giao; baseline MAS `beb20ce` ở đầu tài liệu vẫn là hiện trạng trước TEX. Snapshot nhập Jira `d8e377e` giữ nguyên theo [hướng dẫn đối soát](../../scripts/jira/README-tex.md#5-snapshot-đã-nhập), không dùng tài liệu cập nhật để nhập lại ticket.

Các nguồn chuẩn vẫn là proposal cho lựa chọn thiết kế, canonical TEX cho 13 thao tác planned, SQL/test plan cho schema/giao dịch/ma trận kiểm và brief UI cho tương tác. API MAS/PST và GET/read thông báo PCA giữ canonical hiện có; extension TEX của thông báo vẫn planned. Hash ở bảng trên nhận diện các nguồn dùng lại, không đổi thành kết quả runtime.

| WBS / Jira | Nguồn và đầu ra cần dùng |
| --- | --- |
| TEX-01 / [DATN-83](https://datn-mingquanjp.atlassian.net/browse/DATN-83) | Phần bàn giao này và cổng static tại tickets mục 4 |
| TEX-02 / [DATN-84](https://datn-mingquanjp.atlassian.net/browse/DATN-84) | SQL mục 1, 2, 6; TEX-DB01 tới TEX-DB03; điều kiện môi trường bên dưới |
| TEX-03 / [DATN-85](https://datn-mingquanjp.atlassian.net/browse/DATN-85) | TEX-A01/A02; SQL mục 3, 4.1, 4.2; trạng thái và đóng góp chính chủ |
| TEX-04 / [DATN-86](https://datn-mingquanjp.atlassian.net/browse/DATN-86) | TEX-A03/A04; SQL mục 2.2, 3, 4.3; nộp, snapshot, biên nhận và đối soát |
| TEX-05 / [DATN-87](https://datn-mingquanjp.atlassian.net/browse/DATN-87) | TEX-A01/A02/A05; SQL mục 3, 4.4; quyết định, hàng chờ và guard PTCM |
| TEX-06 / [DATN-88](https://datn-mingquanjp.atlassian.net/browse/DATN-88) | Canonical TEX toàn bộ, extension thông báo PCA và TEX-DB10/11; HTTP/DTO/Swagger |
| TEX-07 / [DATN-89](https://datn-mingquanjp.atlassian.net/browse/DATN-89) | Brief UI mục 1 tới 3, 5 tới 7; UI nhân viên và đóng góp |
| TEX-08 / [DATN-90](https://datn-mingquanjp.atlassian.net/browse/DATN-90) | Brief UI mục 1, 4 tới 7; UI PTCM và lịch sử nghiệm thu |
| TEX-09 / [DATN-91](https://datn-mingquanjp.atlassian.net/browse/DATN-91) | Brief UI mục 6, 7; SQL mục 7, 8; thông báo, E2E và bàn giao demo |

Phụ thuộc và hai cặp được làm song song giữ theo mục 9 và tickets mục 2; bảng này chỉ dẫn nguồn, không thay AC hoặc tạo công việc mới. T03/T04 phải thống nhất kiểu dữ liệu và thứ tự khóa trước khi triển khai phần chung. Fixture có nguồn chỉ chứng minh phạm vi ghi tại SQL mục 6; T05/T09 kiểm lại chuỗi và replay bằng adapter thật.

**Đầu vào DATN-84 cần xác minh trên PG test**

| Nội dung cần kiểm | Điều kiện tiếp tục hoặc dừng |
| --- | --- |
| Môi trường, owner và metadata | Runner xác nhận PG18 test sở hữu, head 000010 và không dirty; chưa đạt thì dừng trước khi driver đánh dấu dirty |
| Schema và dependency | Khớp inventory nguồn; kiểm drift, FK/index/trigger/function/view và bảng submissions ngoài bộ nguồn; có sai lệch thì dừng, không force version |
| Phân công đang có | Giữ dữ liệu MAS hợp lệ, kể cả project đã PM Start; đối chiếu task, lượt giao mở, người nhận, lịch sử và first_assigned_at theo SQL mục 1; không yêu cầu toàn D04 rỗng |
| Nhật ký legacy | Chỉ nâng work_logs rỗng; có dòng thì giữ dữ liệu và dừng để bàn giao mapping riêng ngoài T02 |
| Bảo toàn và rollback | Đối chiếu các miền, ID/liên kết, hash/phiên, key/thông báo, mã task/counter trước và sau; down chỉ trên DB case đủ điều kiện theo SQL mục 6 |

Preflight phải kiểm lại dưới khóa DDL trước ALTER, gồm trường hợp dữ liệu hoặc dependency thay đổi sau lần kiểm đầu. Repo hiện có migration tới 000010; điều đó chưa xác nhận head hoặc dữ liệu của DB nào. DATN-83 không chạy DB, migration, Go/FE hoặc browser; TEX-DB01 tới TEX-DB12 vẫn chờ bằng chứng tại các task tiếp nhận. Phương pháp gợi ý O02 tiếp tục chốt riêng, không chặn TEX.

**Kiểm chứng DATN-83 — 20/12/2026**

Chạy cổng static tại [tickets mục 4](backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi) trên macOS, Node v26.14.0; MERMAID_PREVIEW_DIR trỏ bundle VS Code local `/Applications/Visual Studio Code.app/Contents/Resources/app/extensions/mermaid-markdown-features/webview-out`:

| Kiểm đã chạy | Kết quả |
| --- | --- |
| `node scripts/check-feature-plan.mjs` với đủ file/đối số tại cổng static | Đạt: 13 thao tác planned, 9 WBS, 9 ticket, 12 phụ thuộc, 5/5 sơ đồ parse; không bỏ qua Mermaid |
| `node --test` với đủ 8 file test tại cổng static | 78 đạt, 0 lỗi, 0 skip |
| `node scripts/check-harness.mjs` | Đạt, 703 nguồn; chỉ kiểm kê nguồn/harness |
| `git diff --check` | Đạt |
| So 5 hash nguồn ở mục 10 với file và main `60168a1`; so mã Mermaid | Canonical TEX/PCA, SQL, brief, tickets và cả 5 sơ đồ giữ nguyên; không ghi đè snapshot nhập Jira |

Review độc lập kiểm nghiệp vụ, mapping nguồn, điều kiện migration và giới hạn bằng chứng. Góp ý thiếu brief mục 6 về dọn dữ liệu theo phiên ở bảng nguồn hai UI đã được bổ sung và kiểm lại; không còn finding P1/P2/P3 mở trong phần bàn giao đã review. Cổng static không kiểm mọi anchor/ngữ nghĩa; các mục SQL/brief và liên kết bàn giao mới đã được đọc đối chiếu riêng. Sơ đồ không sửa nên dùng lại lượt xem preview tại mục 10, không nhận đã render lại. Không chạy Go, PG, frontend hoặc browser trong DATN-83 và không dùng CI của PR #113 làm bằng chứng runtime TEX.

Đầu ra cho DATN-84 là bộ nguồn và điều kiện bắt đầu ở trên. Chỉ triển khai migration khi được giao và môi trường thực đạt guard; chưa tự chuyển Jira Done hoặc xác nhận các ca TEX-DB đã đạt.

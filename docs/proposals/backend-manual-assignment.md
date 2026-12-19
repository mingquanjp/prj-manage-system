# Phân công thủ công và bắt đầu dự án ngày 17/12/2026

Ngày lập: 11/12/2026. Mã thiết kế MAS (Manual Assignment and Start); bàn giao thiết kế [DATN-72](https://datn-mingquanjp.atlassian.net/browse/DATN-72) thuộc Epic [DATN-71](https://datn-mingquanjp.atlassian.net/browse/DATN-71). Snapshot thiết kế đối chiếu `5cf3eba`, sau bàn giao PST và giao diện server trong PR99; tại snapshot đó API còn planned và chưa có kết quả DB/HTTP/browser.

**Tiếp nối 20/12/2026:** main sau PR #111 (`ba7c1fc`) đã nối 10 API MAS và UI F1–F3; schema hiện hành là head10. Mục1 và thiết kế migration9 bên dưới mô tả đầu vào tại thời điểm lập, không phải kiểm kê DB hiện tại. Mã task do server cấp, chỉ đọc ở API và vẫn tham gia fingerprint đặc tả; client không gửi mã khi tạo/sửa. Quy tắc tiếp nối tại [SQL PST](backend-project-setup-sql-plan.md); kết quả/giới hạn đúng từng nguồn tại [evidence DATN-81](../../scripts/authdb/evidence/mas.md#datn-81), cách chạy tại [runbook](../api/auth-runbook.md#demo-mas). Không suy trạng thái Done hoặc mọi ca kiểm đã đạt từ trạng thái implemented của canonical.

**Đường đọc khi trao đổi thiết kế:** mục 2–3 → kiến trúc tổng thể mục 5.1–5.2 → dữ liệu mục 6.1 → sequence preview/xác nhận/đối soát mục 6.3–6.5 → trạng thái và nhận việc mục 6.6–6.7 → kiểm chứng và WBS mục 7–9. OpenAPI, SQL plan và brief UI giữ chi tiết của từng loại contract.

## 1. Nguồn và đầu vào

- [Delivery-plan](../ai/delivery-plan.md) mốc 17/12 và đầu vào sau PST: project/trách nhiệm, task Chờ phân công có estimate/criteria/requirements, năng lực chính thức MSK.
- [FR/AC](../product/functional-requirements.md): FR-033/043/045/046/065; phần đọc việc chính chủ của FR-049, sự kiện giao việc FR-059/060. FR-042 thêm tra cứu độc lập theo xác nhận 11/12; chưa có phần kết quả thực hiện/CV.
- [Workflow dự án](../../.claude/docs/project_task_assignment_workflow.md) UC003/003.2 và PM Start; [baseline nguồn nhân lực chung](../business-baseline-2026-10-13.md), [workflow gợi ý](../../.claude/docs/ai_recommendation_workflow.md) chỉ phần manual/quyền/tải, [domain rules](../../.claude/docs/domain_rules.md), [quyền](../../.claude/docs/roles_permissions.md).
- [Kiến trúc](../../.claude/docs/architecture.md), [bảo mật](../../.claude/docs/security.md), [API design](../../.claude/docs/api_design.md), [dictionary lõi](../design/database-step5a-core-dictionary-2026-10-14.md) mục 6, [dictionary thông báo/idempotency](../design/database-step5b-supporting-dictionary-2026-10-14.md).
- [Thiết kế PST](backend-project-setup.md), [SQL PST](backend-project-setup-sql-plan.md), [bàn giao PST](../../scripts/authdb/evidence/pst.md), [MSK](../../scripts/authdb/evidence/msk.md), [web instructions](../../web/AGENTS.md), [chuẩn giao diện](../../web/README.md), [screen contract](../design/figma-make/screen-contracts.md) UI12/14.

Theo mã nguồn, migration head dự kiến là 000008; môi trường DB chưa được truy cập trong đợt thiết kế. Assignments còn enum AI/MANUAL, matching_score/note/recommendation_item_id và chưa có bộ ended; project_members/work_logs cũng còn schema legacy. PST đã có project/task/requirements và guard PTCM tạm thời chặn mọi assignment cũ. Thông báo hiện đọc sáu sự kiện hồ sơ/kỹ năng. MAS cần mở validator, DTO và panel cùng thao tác ghi thông báo giao việc. Migration mới giữ dữ liệu PST, không áp lại 000008 hoặc yêu cầu toàn D04 rỗng.

## 2. Mục tiêu và luồng demo

PTCM chọn các công việc chờ phân công trong cùng dự án, xem ứng viên và đối chiếu kỹ năng chính thức với yêu cầu. Sau khi chọn người, PTCM xem tải dự kiến của toàn bộ bản nháp rồi xác nhận. Hệ thống lưu lượt giao, trạng thái công việc và thông báo trong cùng giao dịch. PM bắt đầu dự án khi đã có công việc được giao; nhân viên xem việc của mình.

Demo dùng dự án và công việc tạo qua PST, cùng kỹ năng chính thức từ MSK. Cần kiểm thêm trường hợp thiếu kỹ năng bắt buộc, một dòng lỗi làm hủy toàn bộ đợt giao, hai tab cùng xác nhận, mất quyền, mất phản hồi và tải lại trang. Dữ liệu ASSIGNED dựng sẵn chỉ phục vụ fixture riêng, không chứng minh thao tác phân công đã chạy.

## 3. Phạm vi và giới hạn FR

| Đầu ra | Phạm vi bàn giao |
| --- | --- |
| F1 Tra cứu và lập nháp | Tra cứu thông tin nghề nghiệp, kỹ năng chính thức và tải tổng hợp; chọn người cho từng công việc, xem tải tăng sau toàn bộ nháp |
| F2 Xác nhận phân công thủ công | Mỗi công việc giao một người; kiểm lại quyền và dữ liệu, lưu cả đợt nguyên tử, chống gửi trùng và khóa đặc tả từ lần giao đầu |
| F3 Bắt đầu dự án và nhận việc | PM bắt đầu dự án sau khi có ASSIGNED thật; nhân viên đọc việc hiện được giao và mở thông báo liên quan |

Đợt này chỉ giao lần đầu. Giao lại sau thu hồi thuộc phần tiếp nối. Mục tiêu kiểm gồm FR-043/046 ở phần giao đầu, phần MANUAL của FR-045/065 và PM Start của FR-033. Công việc chưa có thao tác Start/Pause/Resume; FR-049 vẫn Partial cho toàn vòng đời. FR-042 giữ Partial vì tra cứu chưa có lịch sử kết quả thực hiện và CV. FR-045 chưa có nhánh sau khi chạy gợi ý; FR-059/060 chỉ bổ sung sự kiện giao việc. Trạng thái Done cần bằng chứng triển khai và merge theo workflow.

Ngoài phạm vi MAS: scorer, Top-N, run, PerfScore và chuẩn hóa tải theo 80 giờ; CV/tệp/căn cứ task, lịch sử kết quả trong tra cứu; thay/thu hồi phân công; thay PM, hoàn thành/đóng/hủy dự án; nhật ký, nộp và nghiệm thu; schema effort mới, chuyển dữ liệu legacy chưa có mapping, Neon/HTTPS/deploy. Tận dụng dependency và cấu trúc hiện có; không cần framework snapshot hay workflow chung cho đợt này.

## 4. Các lựa chọn triển khai

### MAS-A01: Quyền và dữ liệu trả về

Server lấy người thao tác từ phiên, kiểm user/employee ACTIVE, liên kết giữa hai bản ghi và cờ must_change_password. Chỉ PTCM hiện hành của đúng dự án được tra ứng viên theo task, xem tải nháp và xác nhận phân công. Quyền PM, Giám đốc hoặc Admin riêng không cấp các thao tác đó.

Ứng viên phải có user/employee ACTIVE, must_change_password=false và không là PTCM của chính dự án đang giao, kể cả người kiêm PM. Không yêu cầu ứng viên là thành viên dự án. PM không kiêm PTCM và PTCM ở dự án khác vẫn có thể nhận việc.

Dữ liệu trả về gồm employee_id/code/fullname, tên vị trí/phòng/cấp bậc có thể null, mức kỹ năng chính thức, số năm liên quan và tải tổng hợp. Số năm là thông tin đã được công nhận, không suy từ số lượt giao. DTO tra cứu không dùng lại DTO hồ sơ HR/self và không trả JSONB thô. Email, điện thoại, địa chỉ, user_id, hash, ghi chú riêng tư, CV và nội dung task/log của dự án khác nằm ngoài projection này.

### MAS-A02: Dữ liệu nền và bản nháp

GET task context trả spec_fingerprint cho toàn bộ đặc tả và requirements. GET ứng viên trả skill_fingerprint riêng của từng người cho các mức kỹ năng cần đối chiếu, kể cả kỹ năng chưa có. Payload xác nhận giữ cả hai dấu SHA-256 để phát hiện dữ liệu đã đổi. Cấu trúc dữ liệu dùng để băm được quy định tại SQL plan. Dấu băm không gồm nhãn hiển thị, thứ tự mảng hoặc updated_at. Khi xác nhận, server đọc lại dữ liệu dưới khóa và tính lại hai dấu; chúng không phải token quyền hoặc chữ ký.

Payload xác nhận chứa employee_id đã chọn và hai dấu của bản đã đọc. Actor, status, score, run và quyền không do client quyết định. Server dùng hàm dựng dữ liệu có kiểu cố định và thư viện chuẩn; chưa cần bảng lưu snapshot hoặc nháp.

Các GET đọc quyền, số lượng, trang dữ liệu, kỹ năng và tải trong cùng giao dịch read-only REPEATABLE READ. Thứ tự theo ID ổn định; chuỗi tìm kiếm được hiểu theo nghĩa literal. Preview dùng POST để nhận bản nháp trong body nhưng chỉ đọc dữ liệu, không ghi key, assignment hay thông báo. Nháp nằm trong bộ nhớ theo phiên/dự án; hủy nháp không ghi nghiệp vụ và không lưu dữ liệu riêng tư/key vào localStorage hoặc URL.

Tải hiện hành là tổng estimate của công việc hiện được giao, ở trạng thái ASSIGNED/IN_PROGRESS/PAUSED/PENDING_REVIEW, thuộc dự án PLANNING/IN_PROGRESS. Số dự án được đếm DISTINCT trên cùng tập này. Khi xem nháp, hệ thống nhóm theo người, cộng tải hiện hành một lần rồi cộng estimate của toàn bộ công việc được chọn; số dự án chỉ tăng nếu người đó chưa có việc trong dự án này. Không lấy estimate trừ actual, dùng capacity 80 giờ hoặc tự đặt ngưỡng cảnh báo.

### MAS-A03: Xác nhận và chống gửi trùng

Idempotency-Key dùng UUIDv4 chữ thường, phạm vi actor + operation + project và thời hạn 24 giờ theo cơ chế PCA/MSK. Hash yêu cầu giữ dữ liệu có kiểu, sắp theo task_id, trim lý do theo Unicode và giữ hai dấu dữ liệu nền. Server kiểm phiên/quyền PTCM trước khi tra key. Nếu đã có kết quả, cùng hash trả lại assignment_id cũ trước các kiểm tra stale/terminal, không ghi thêm thông báo. Khác hash trả 409 IDEMPOTENCY_CONFLICT; key hết hạn trả 409 IDEMPOTENCY_KEY_EXPIRED. Kết quả đầy đủ được ghi cùng giao dịch; không commit bản ghi giữ chỗ hoặc xóa key hết hạn để cho dùng lại.

Trước khi khóa, repository đọc tập user/employee của người thao tác, ứng viên và người nhận. Thứ tự khóa là users tăng dần, employees tăng dần, project, categories/skills KEY SHARE, groups, tasks tăng dần, requirements/official liên quan rồi assignments. Dưới khóa, server kiểm lại liên kết, PTCM hiện hành và trạng thái ứng viên. Nếu liên kết trỏ sang user ngoài tập đã khóa thì trả lỗi, không khóa bổ sung theo thứ tự ngược. Khóa employee phối hợp với MSK approve khi official có hoặc chưa có, đồng thời tuần tự hóa các đợt giao cùng người ở hai dự án.

Công việc chỉ được giao khi PENDING_ASSIGNMENT, current_assignee NULL, chưa có lượt mở và first_assigned_at còn NULL. Đặc tả hoặc mức kỹ năng khác bản đã đọc thì trả 409; người dùng tải lại, server không tự ghi đè bản nền. Thiếu hoặc dưới mức kỹ năng bắt buộc cần lý do riêng cho từng dòng, dài 1 đến 2000 code point sau trim Unicode. Lý do không vượt điều kiện quyền, trạng thái hoặc giới hạn PTCM. Thiếu kỹ năng optional chỉ hiển thị; đáp ứng toàn bộ mandatory thì không bắt lý do. MAS chưa nhận phân công thủ công sau một run gợi ý.

Khi mọi dòng hợp lệ, giao dịch ghi assignment MANUAL với run/item NULL, cập nhật task sang ASSIGNED/current_assignee_id/first_assigned_at, thêm lịch sử trạng thái với actor user, thông báo TASK_ASSIGNED tới target user và kết quả key. first_assigned_at được giữ về sau. Mỗi task có một thông báo, kể cả nhiều task cùng người nhận; assignment/history đã ghi đủ dấu vết nên không tạo audit trùng. Một dòng lỗi làm rollback cả đợt. Chi tiết lỗi chỉ gồm index/task ID đã kiểm quyền; ID ngoài quyền nhận lỗi chung, không kèm tên task/người.

Nếu lỗi trước commit và đã xác nhận rollback, phản hồi thể hiện thất bại. Nếu không xác nhận được commit, trả 503 COMMIT_OUTCOME_UNKNOWN và yêu cầu đối soát, không tự gửi lại. UI dùng POST tra kết quả theo key trong body để tìm đúng đợt giao; GET trạng thái task không chứng minh đợt của mình đã lưu. Phép tra khóa actor trước khi đọc ledger để chờ confirm đã giữ khóa đó. Nếu phép tra đến trước confirm, RESULT_NOT_FOUND vẫn là kết quả chưa xác định, không chứng minh rollback.

Khi chưa rõ kết quả, UI giữ payload/key trong bộ nhớ và khóa việc đổi key hoặc tạo nháp mới. Người dùng chỉ gửi lại thủ công đúng key/payload cũ trong cửa sổ cho phép; không đổi key để né conflict. Sau reload mất key, GET chỉ hiển thị phân công hiện hành, không tuyên bố batch cũ thành công. Request bị hủy trước commit không ghi log ERROR; timeout DB và commit chưa rõ vẫn có phân loại riêng.

### MAS-A04: Schema và bảo toàn dữ liệu

Thêm migration 000009, giữ nguyên000001 đến 000008. Dữ liệu project/task/requirements/history PST và auth/OAP/PCA/MSK phải được bảo toàn. Preflight kiểm owner, head 8, dirty, drift và dependency trước khi metadata bị đánh dấu dirty; DDL kiểm lại dưới khóa.

Đường nâng tự động chỉ nhận assignments, project_members, recommendation_runs/items, work_logs và tham chiếu legacy tương ứng rỗng. Task đã có current_assignee/first_assigned_at hoặc projection ASSIGNED nhưng không có assignment cũng phải dừng để xác minh mapping. Không xóa dữ liệu, suy AI thành MANUAL, tạo lượt giao giả hoặc reset ID.

Assignments giữ ID/task/employee/assigned_by/assigned_at. Enum đích là MANUAL/RECOMMENDED; sau guard bỏ score/note/recommendation_item_id, thêm run_id/item_id/adjust_reason và bộ ended_at/ended_by/end_reason. CHECK yêu cầu bộ kết thúc cùng NULL hoặc đủ giá trị; partial unique giữ một lượt mở/task, các FK kiểm đúng liên kết. Run/items chưa có thao tác ghi mới; chỉ thêm UQ/FK cần cho liên kết đích và giữ rỗng, không triển khai engine. project_members chỉ được bỏ sau khi xác minh rỗng và dependency, tránh duy trì thêm một nguồn membership. Work_logs giữ schema legacy, chưa có endpoint ghi; schema effort nâng ở đợt riêng.

Guard PST khi chỉ định PTCM phải kiểm người đang có lượt mở hoặc task hiện được giao, không tự xóa lượt hoặc giao task cho PTCM. Khi chưa đủ dữ liệu execution/submission để phân loại đóng góp cũ, guard tiếp tục chặn; FR-031 phần này giữ Partial. Kiểm race bằng các adapter thật: confirm với appoint, sửa đặc tả và MSK approve.

Down chỉ chạy trên DB case dùng một lần và đủ điều kiện rỗng của MAS: không có assignment/key/notification, dự án chưa được Start bởi MAS. Dữ liệu PST có thể giữ nếu guard head 8 vẫn đúng. Down không đưa dự án IN_PROGRESS về PLANNING; khi từ chối phải giữ history/audit/notification. Ghi riêng kết quả metadata dirty theo driver, không force version.

### MAS-A05: PM bắt đầu dự án, việc cá nhân và thông báo

PM hiện hành chỉ bắt đầu project PLANNING khi có ít nhất 1 task ASSIGNED thật. Giao dịch đổi project sang IN_PROGRESS và thêm project history; task, assignment và nhật ký giữ nguyên. Gọi lại khi đã IN_PROGRESS trả 409 PROJECT_ALREADY_STARTED. Nếu mất phản hồi, UI đọc GET project để đối soát thay vì tự gửi lại. Khóa project phối hợp appoint/confirm, task được khóa theo ID. Đợt này chưa có UI hoàn thành hoặc hủy dự án.

List/detail việc cá nhân lấy người nhận từ phiên, chỉ trả task có assignment đang mở và khớp current_assignee_id. Người chỉ được giao task không được cấp quyền GET workspace PST. DTO riêng gồm code/name/status dự án, đặc tả và requirements của task, người giao và thời điểm; không có ghi chú dự án, dữ liệu hành chính hay task khác. ID employee do client gửi không cấp quyền xem việc người khác.

Task ASSIGNED thuộc project PLANNING hiển thị "Dự án chưa bắt đầu". Sau PM Start, nhân viên vẫn chỉ đọc ở đợt MAS; Start/Pause/Resume thuộc đợt tiếp nối. Khi mất phân công, quyền hoặc phiên thường, UI xóa dữ liệu/nháp và bỏ phản hồi cũ ngay, kể cả lần /auth/me tiếp theo lỗi 503.

Cặp TASK_ASSIGNED/TASK được mở đồng bộ trong canonical PCA, validator, DTO và panel. Nội dung thông báo dùng mẫu cố định, không có note, lý do hoặc dữ liệu riêng tư. Khi chọn thông báo, UI GET my-task theo quyền hiện hành; thành công mới đánh dấu read và đóng panel. Người mất quyền tài nguyên vẫn có thao tác read riêng cho thông báo của mình. Mở panel không tự read; chưa bổ sung polling, email hoặc sự kiện project Start.

### MAS-A06: URL và phạm vi đã xác nhận ngày 11/12

Giữ `/projects/{id}`; phân công tại `/projects/{id}/assignments`, việc chính chủ tại `/my-tasks?task_id=<id>` và tra cứu độc lập tại `/personnel?employee_id=<id>`. Tra cứu dành cho người hiện có trách nhiệm PM/PTCM, không suy từ role Admin/Giám đốc riêng. Đích sau login và cổng đổi mật khẩu giữ nguyên.

Mỗi đợt tối đa 20 task cùng dự án. Có thể thêm lựa chọn qua nhiều trang; "Chọn tất cả" chỉ áp dụng dòng đủ điều kiện ở trang đang xem và không vượt 20. Đổi filter khi có nháp phải xác nhận bỏ; chuyển trang giữ nháp. Chưa chọn tự động toàn bộ kết quả lọc ở các trang chưa hiển thị.

Tra cứu độc lập và ứng viên theo task cùng đọc nhận diện/công tác, official level/years và tải/số dự án tổng hợp. Kết quả thực hiện/CV hiển thị "Chưa hỗ trợ", không giả số0. Years lịch sử giữ giá trị canonical trong DB hoặc null, không áp ngược giới hạn 60 của input mới. Tra cứu độc lập không có nút phân công ngoài ngữ cảnh task hoặc cấp quyền đọc dự án khác.

<a id="5-kiến-trúc-và-sequence"></a>
## 5. Thiết kế tổng thể

### 5.1. Thành phần và đường đi của yêu cầu

MAS bổ sung tra cứu, phân công và đọc việc vào ứng dụng hiện có. Auth tiếp tục xác thực phiên; PST giữ dự án, trách nhiệm PM/PTCM và đặc tả công việc; MSK cung cấp năng lực chính thức. Nháp nằm ở trình duyệt. PostgreSQL lưu lượt giao và các thay đổi liên quan trong cùng giao dịch.

```mermaid
flowchart TB
    subgraph Browser["Trình duyệt · dữ liệu theo phiên"]
        Directory["PM/PTCM · Tra cứu nghề nghiệp"]
        Draft["PTCM · Chọn người, nháp và preview"]
        Work["PM · Bắt đầu dự án<br/>Nhân viên · Việc của tôi"]
        Panel["Khung thông báo hiện có"]
    end
    Gate["Auth + HTTP MAS<br/>Phiên, Origin/CSRF, DTO và lỗi"]
    Service["Service MAS<br/>Use case và repository port"]
    Adapter["Adapter PostgreSQL<br/>Snapshot hoặc giao dịch ghi"]
    DB[("PostgreSQL<br/>Auth/PST/MSK, assignments, history<br/>notifications, idempotency")]
    Notification["API thông báo hiện có · list và own-read"]
    Directory --> Gate
    Draft --> Gate
    Work --> Gate
    Gate --> Service
    Service -->|"gọi repository port"| Adapter
    Adapter --> DB
    Panel --> Notification
    Notification --> DB
    Panel -.->|"mở task qua GET có quyền"| Gate
```

Các mũi tên ở trên là luồng gọi khi chạy. Thông báo giao việc được adapter ghi trực tiếp cùng transaction confirm. API thông báo chỉ đọc/đánh dấu đọc; không có bước gửi thông báo qua HTTP sau commit. Sơ đồ mô tả thiết kế dự kiến, chưa xác nhận các API MAS đã triển khai.

### 5.2. Chiều phụ thuộc và trách nhiệm từng tầng

MAS theo [kiến trúc chung](../../.claude/docs/architecture.md). Repository port do service khai báo; adapter PostgreSQL thực thi port đó. Vì vậy, luồng gọi service đến adapter ở sơ đồ trên không có nghĩa service import package PostgreSQL.

```mermaid
flowchart LR
    HTTP["HTTP transport"] -->|"phụ thuộc interface use case"| Service["Service MAS<br/>Lệnh, kết quả, lỗi<br/>Repository port"]
    PG["Adapter PostgreSQL"] -->|"thực thi repository port"| Service
    Root["Composition root"] --> HTTP
    Root --> Service
    Root --> PG
```

Handler đọc/kiểm định dạng request, gọi service và ánh xạ kết quả sang DTO/mã HTTP. Service kiểm đầu vào và quy tắc use case qua các kiểu độc lập HTTP/pgx. Adapter thực hiện truy vấn, khóa và kiểm lại quyền/dữ liệu hiện hành trong giao dịch. Một phương thức repository phụ trách trọn vẹn mỗi mutation; không ghép các lần gọi ghi rời nhau ở handler hoặc service.

Có thể đặt các use case MAS trong một package service theo feature. Chỉ tách helper khi có trách nhiệm rõ và caller thực tế; sử dụng thư viện chuẩn để băm/serialize dữ liệu. Nháp, preview và tải tổng hợp chưa cần framework snapshot, bảng cache hoặc transaction runner mới.

### 5.3. Điểm ghép với mã nguồn hiện có

| Nơi ghép hiện có | Trách nhiệm khi triển khai MAS |
| --- | --- |
| [Composition root](../../internal/app/auth.go) | Khởi tạo repository/service MAS cùng các service hiện có; dùng chung cấu hình production, localdev và integration |
| [Router ứng dụng](../../internal/transport/http/auth_router.go), [route dự án](../../internal/transport/http/project_setup.go) | Thêm dependency và route con vào nhánh `/api/projects` đã có; không đăng ký một root dự án thứ hai. Route riêng my-tasks/personnel dùng cùng auth, no-store, Origin/CSRF |
| [Service PST hiện có](../../internal/service/projectsetup/project.go) | Service MAS sở hữu kiểu lệnh, kết quả, lỗi và repository port; tái sử dụng primitive phù hợp của auth/PST/MSK, giữ lỗi commit chưa rõ riêng |
| [Khóa người tham gia PST](../../internal/repository/postgres/project_setup_common.go), [khóa đặc tả](../../internal/repository/postgres/project_structure_write.go) | Mở rộng đúng phần cần cho batch; giữ thứ tự khóa tương thích và kiểm lại liên kết. Chỉ tách helper dùng chung khi có caller thật và cùng contract |
| [Guard PTCM](../../internal/repository/postgres/project_setup.go) | Cập nhật pstResponsibilityFree theo schema 9 và kiểm đối ứng appoint/confirm; không giữ guard legacy đã mất tác dụng sau migration |
| [Service thông báo](../../internal/service/notification/notification.go), [HTTP thông báo](../../internal/transport/http/notification.go) | Mở đúng cặp TASK_ASSIGNED/TASK cùng projection tối thiểu; đọc hồ sơ/kỹ năng vẫn hoạt động trước khi công bố thao tác ghi sự kiện mới |
| [Server workspace](../../web/src/features/session/ServerWorkspace.tsx), [navigation](../../web/src/features/session/server-navigation.ts), [panel thông báo](../../web/src/features/notifications/ServerNotificationMenu.tsx) | Ghép route/adapter/resource server và dọn dữ liệu theo phiên; menu tra cứu dựa vào GET directory có kiểm quyền, không suy từ /auth/me hoặc trang đầu project list |
| [PersonnelDirectory](../../web/src/features/personnel/PersonnelDirectory.tsx), [AssignmentWorkspace](../../web/src/features/assignment/AssignmentWorkspace.tsx) | Tái sử dụng bố cục/primitives khi phù hợp. Các màn hiện còn import demo nên cần adapter/callback server riêng; không mount store hoặc quyền demo trong server workspace |

### 5.4. Lựa chọn thiết kế và đánh đổi

| Lựa chọn | Lý do và giới hạn |
| --- | --- |
| Giữ nháp trong bộ nhớ, preview chỉ đọc | Không giữ transaction trong lúc PTCM chọn người. Preview không đặt chỗ; confirm phải kiểm lại toàn bộ dữ liệu |
| Một repository mutation cho cả batch | Assignment, trạng thái task, lịch sử, thông báo và kết quả key cùng commit hoặc rollback. Một dòng sai làm hủy toàn đợt |
| Dùng dấu đặc tả/kỹ năng và đọc lại dưới khóa | Phát hiện bản nền đã đổi mà không lưu bảng snapshot. Dấu băm không thay kiểm quyền, trạng thái hoặc điều kiện ứng viên |
| Tính tải từ task đang nhận | Tránh thêm nguồn dữ liệu tải phải đồng bộ. Đây là tổng estimate đang nhận, chưa phản ánh giờ rảnh hoặc hiệu suất |
| Dùng notification/idempotency hiện có | Giữ cùng cách đọc/read và đối soát. Chỉ mở rộng sự kiện sau khi backend đọc được; chưa cần broker, polling hoặc bảng batch mới |

<a id="6-bộ-contract"></a>
## 6. Thiết kế chi tiết

### 6.1. Dữ liệu và quan hệ cần giữ

Sơ đồ sau biểu diễn phần dữ liệu liên quan trực tiếp đến MAS. Mũi tên liền là hướng tham chiếu FK từ bản ghi con đến bản ghi được tham chiếu; nét đứt là liên kết logic. Đây là sơ đồ quan hệ rút gọn. Kiểu cột, FK ghép, CHECK và index được quy định tại [SQL plan mục 1–2](backend-manual-assignment-sql-plan.md#2-schema-tiến-thêm).

```mermaid
flowchart TB
    Employees["employees<br/>Hồ sơ công tác"] -->|"user_id"| Users["users"]
    Projects["projects<br/>PM/PTCM, trạng thái"] -->|"PM/PTCM employee"| Employees
    Groups["task_groups"] --> Projects
    Tasks["tasks<br/>Đặc tả và người nhận hiện hành"] -->|"nhóm cùng dự án · FK ghép"| Groups
    Tasks -->|"current_assignee_id nullable"| Employees
    Requirements["task_requirements<br/>Mức, trọng số, bắt buộc"] --> Tasks
    Requirements --> Skills["skills"]
    Official["employee_skills<br/>Năng lực đã công nhận"] --> Employees
    Official --> Skills
```

Các bản ghi phát sinh khi giao việc tham chiếu lại task và người tham gia. Hai bảng lịch sử được vẽ riêng để phân biệt lịch sử task với lịch sử dự án.

```mermaid
flowchart TB
    Assignments["assignments<br/>Lượt giao"] --> Tasks["tasks"]
    Assignments -->|"người nhận / người giao"| Employees["employees"]
    Assignments -->|"ended_by nullable"| Users["users"]
    TaskHistory["task_status_history"] --> Tasks
    TaskHistory -->|"actor user"| Users
    ProjectHistory["project_status_history"] --> Projects["projects"]
    ProjectHistory -->|"actor user"| Users
    Notifications["notifications"] -->|"recipient user"| Users
    Notifications -.->|"resource TASK<br/>không phải FK"| Tasks
    Keys["idempotency_records"] -->|"actor user"| Users
    Keys -.->|"DTO kết quả batch<br/>không phải FK"| Assignments
```

Mỗi task có thể có nhiều lượt giao trong mô hình đích, nhưng chỉ một lượt mở tại một thời điểm. MAS chỉ tạo lượt giao đầu `MANUAL`, với `run_id`/`item_id` NULL và cả bộ kết thúc NULL. Bộ kết thúc cùng liên kết recommendation chuẩn bị cho đợt sau; chưa có thao tác kết thúc lượt hoặc engine gợi ý. `project_members` chỉ được bỏ khi guard xác nhận rỗng; không duy trì thêm nguồn membership.

Người nhận và người giao trong assignment dùng employee ID; actor lịch sử, recipient thông báo, actor key và `ended_by` dùng user ID. Phải đi qua liên kết `employees.user_id`, kể cả khi hai ID khác nhau. `current_assignee_id` là dữ liệu đọc hiện hành trên task; transaction phải giữ nó khớp với lượt giao mở. Lịch sử trạng thái và lượt giao giữ dấu vết nghiệp vụ, không tạo thêm audit trùng.

Migration dự kiến 000009 kiểm preflight trước dirty và guard lại dưới khóa DDL. Giữ dữ liệu PST pending cùng auth/OAP/PCA/MSK; từ chối assignment/member/worklog/recommendation legacy có dữ liệu chưa có mapping. Down chỉ dành cho DB case đủ điều kiện ở [SQL mục 6](backend-manual-assignment-sql-plan.md#6-downup-và-consumer), không phải cách khôi phục dữ liệu sau khi đã giao việc.

### 6.2. API, quyền và nguồn contract

[Canonical MAS](../api/manual-assignment.openapi.json) giữ 10 thao tác và DTO/lỗi chi tiết; trạng thái triển khai đọc tại canonical và [evidence MAS](../../scripts/authdb/evidence/mas.md). Bảng dưới nối từng nhóm API với use case; không thay canonical.

| Thao tác | Người được phép / đầu ra |
| --- | --- |
| GET `/api/personnel`, GET `/api/personnel/{employee_id}` | PM/PTCM hiện có trách nhiệm ở ít nhất một dự án; đọc thông tin nghề nghiệp, kỹ năng và tải tổng hợp |
| GET `/api/projects/{project_id}/tasks/{task_id}/assignment-context` | PTCM hiện hành; đọc đặc tả, điều kiện giao và `spec_fingerprint` |
| GET `/api/projects/{project_id}/tasks/{task_id}/candidates` | PTCM hiện hành; đọc ứng viên và `skill_fingerprint` riêng của từng người theo task |
| POST `/api/projects/{project_id}/assignment-previews` | PTCM hiện hành; xem tác động toàn bộ nháp, chưa lưu |
| POST `/api/projects/{project_id}/assignments` | PTCM hiện hành; xác nhận giao đầu nguyên tử, trả 201 khi commit đã được xác nhận |
| POST `/api/projects/{project_id}/assignment-results` | PTCM hiện hành; tra đúng kết quả đã lưu bằng key trong body |
| POST `/api/projects/{project_id}/start` | PM hiện hành; bắt đầu dự án có công việc ASSIGNED thật |
| GET `/api/my-tasks`, GET `/api/my-tasks/{task_id}` | Chính chủ có phiên thường; chỉ đọc task hiện được giao, không cấp quyền workspace toàn dự án |

Danh sách chọn task dùng GET tasks PST; đối soát Start dùng GET project PST. Tra cứu độc lập không thay GET ứng viên theo task. Menu `/personnel` kiểm quyền bằng GET directory khi phiên thường sẵn sàng, theo [brief UI mục 1](../design/manual-assignment-ui.md#1-màn-hình-và-quyền); không suy PM/PTCM từ role hệ thống hoặc `/auth/me`.

Mọi response dùng no-store; API nghiệp vụ không cấp cookie mới. POST kiểm Origin/CSRF kể cả preview và tra kết quả. Body MAS tối đa 65536 byte thực đọc; auth/OAP/catalog vẫn 8192 byte. JSON kiểm UTF-8, NUL, khóa trùng và field ngoài allowlist; GET kiểm query theo canonical. Chỉ submit confirm dùng Idempotency-Key UUIDv4 chữ thường; key tra kết quả nằm trong body, không vào URL/log.

Canonical PCA giữ response đang triển khai và đặt cặp TASK_ASSIGNED/TASK ở phần planned riêng. MAS-T04 mở backend đọc cùng thao tác ghi thông báo; MAS-T06 mới công bố response mở rộng khi service/DTO đã tương thích. Swagger chỉ xuất operation đã nối. Đợt này không thêm dependency.

Chốt tiếp nối DATN-78: bộ lọc nghề nghiệp dùng GET `/api/departments` và `/api/positions`. Ngoài HR/Admin, phiên thường có trách nhiệm PM/PTCM hiện hành ở ít nhất một dự án được đọc ID/tên và phân trang của hai danh mục này. Server kiểm trách nhiệm cùng snapshot đọc; không cấp quyền sửa danh mục, đọc cấp bậc hoặc mở màn quản trị. [Canonical OAP](../api/organization-accounts-profile.openapi.json) giữ contract hai GET.

### 6.3. Đọc dữ liệu, lập nháp và preview

Các lần đọc riêng có thể quan sát dữ liệu ở thời điểm khác nhau. Mỗi lần GET/preview dùng read-only REPEATABLE READ để quyền, count/items, kỹ năng và tải trong lần đọc đó cùng snapshot. Hai dấu dữ liệu nền nối bản người dùng đã đọc với kiểm tra lúc confirm; không giữ transaction giữa các thao tác trên form.

```mermaid
sequenceDiagram
    actor P as PTCM
    participant UI as Giao diện phân công
    participant API as HTTP / Service
    participant Repo as Repository
    participant DB as PostgreSQL
    P->>UI: Chọn task chờ phân công
    UI->>API: GET context của task
    API->>Repo: Đọc context theo actor và project
    Repo->>DB: BEGIN read-only REPEATABLE READ<br/>Kiểm quyền và đọc đặc tả
    DB-->>Repo: Context và spec_fingerprint
    Repo-->>API: Kết thúc giao dịch đọc, trả context
    API-->>UI: 200 context
    UI->>API: GET candidates theo task
    API->>Repo: Đọc ứng viên, official và tải cùng snapshot
    Repo->>DB: Giao dịch đọc mới, kiểm quyền hiện hành
    DB-->>Repo: Trang ứng viên và skill_fingerprint từng người
    Repo-->>API: Kết thúc giao dịch đọc, trả projection
    API-->>UI: 200 trang ứng viên
    P->>UI: Chọn người, nhập lý do nếu cần
    Note over UI: Nháp và hai dấu trong bộ nhớ<br/>Tối đa 20 task cùng dự án
    UI->>API: POST assignment-previews với toàn bộ nháp
    API->>Repo: Kiểm và đọc preview cùng snapshot
    Repo->>DB: Giao dịch chỉ đọc, tính tải theo từng người
    DB-->>Repo: Tải hiện hành, dự kiến và cảnh báo
    Repo-->>API: Kết thúc giao dịch đọc
    API-->>UI: 200 preview hoặc lỗi quyền/dữ liệu
    Note over UI,DB: Preview không giữ chỗ<br/>Không ghi assignment, key hoặc thông báo
```

Tải preview nhóm theo người: tải hiện hành tính một lần rồi cộng estimate của mọi task được chọn; số dự án tăng tối đa một cho dự án đích. Không có điểm/rank, ngưỡng 80 giờ hoặc suy giờ rảnh. Dữ liệu fingerprint và công thức tải đầy đủ ở [SQL mục 3](backend-manual-assignment-sql-plan.md#3-read-model-và-dấu-nhận-diện-before); cách giữ/bỏ nháp ở [brief UI mục 3–4](../design/manual-assignment-ui.md#3-chọn-task-và-đối-chiếu-ứng-viên).

### 6.4. Xác nhận và ranh giới transaction

Service kiểm kiểu dữ liệu, chuẩn hóa payload và gọi một phương thức repository xác nhận batch. Repository đọc tập người tham gia, rồi khóa theo thứ tự đã thống nhất với PST/MSK. Kiểm actor/quyền PTCM trước tra key; replay hợp lệ được trả trước khi kiểm lại điều kiện task/ứng viên cho một lượt giao mới.

```mermaid
sequenceDiagram
    actor P as PTCM
    participant UI as Giao diện phân công
    participant API as HTTP / Service
    participant Repo as Repository
    participant DB as PostgreSQL
    P->>UI: Xác nhận nháp đã xem
    UI->>API: POST assignments với payload và key
    API->>API: Auth, Origin/CSRF, JSON/body<br/>Chuẩn hóa và hash
    API->>Repo: Xác nhận toàn bộ batch
    Repo->>DB: BEGIN, khóa người tham gia và project
    Repo->>DB: Kiểm lại actor, liên kết và PTCM hiện hành
    alt Actor hoặc quyền không còn hợp lệ
        Repo->>DB: ROLLBACK
        Repo-->>API: Lỗi quyền, không trả dữ liệu key
    else Actor còn quyền
        Repo->>DB: Tra kết quả key sau kiểm quyền
        alt Key còn hạn và cùng payload đã commit
            Repo-->>API: Kết thúc giao dịch<br/>Kết quả cũ, replayed=true
        else Key khác payload hoặc hết hạn
            Repo->>DB: ROLLBACK
            Repo-->>API: 409 conflict hoặc expired
        else Chưa có key, xác nhận mới
            Repo->>DB: Khóa catalog, group, tasks<br/>requirements/official, assignments
            Repo->>DB: Kiểm mọi dòng, hai fingerprint<br/>Điều kiện người nhận và lý do
            alt Một dòng không hợp lệ
                Repo->>DB: ROLLBACK toàn bộ batch
                Repo-->>API: Lỗi dữ liệu theo contract
            else Mọi dòng hợp lệ
                Repo->>DB: Ghi MANUAL, task ASSIGNED<br/>History và TASK_ASSIGNED
                Repo->>DB: Lưu đầy đủ kết quả key<br/>trong cùng transaction
                alt Lỗi ở bất kỳ bước ghi nào
                    Repo->>DB: ROLLBACK cả các dòng đã ghi trước đó
                    Repo-->>API: Lỗi dịch vụ đã phân loại
                else Toàn bộ bước ghi thành công
                    Repo->>DB: COMMIT
                    alt Đã xác nhận commit
                        Repo-->>API: Kết quả mới, replayed=false
                    else Chưa xác nhận được commit
                        Repo-->>API: COMMIT_OUTCOME_UNKNOWN
                    end
                end
            end
        end
    end
    API-->>UI: 201 khi commit đã rõ hoặc replay hợp lệ<br/>Còn lại trả lỗi tương ứng
    Note over UI: Kết quả chưa rõ phải đối soát, không tự gửi lại
```

Users và employees được khóa theo ID tăng dần trước project; catalog dùng KEY SHARE rồi đến group/tasks và các dữ liệu liên quan. Thứ tự và kiểm liên kết chi tiết tại [SQL mục 4](backend-manual-assignment-sql-plan.md#4-giao-thức-ghi-và-cạnh-tranh). Actor phải có phiên thường; người nhận chỉ cần user/employee hợp lệ, không buộc đang đăng nhập. Người nhận không được là PTCM hiện hành của chính dự án.

Task phải đủ điều kiện giao đầu; fingerprint lệch thì tải lại, không tự thay bản nền. Thiếu/dưới mandatory cần lý do riêng từng dòng sau trim Unicode; lý do không vượt điều kiện quyền/trạng thái. Mỗi task sinh đúng một thông báo tới user người nhận. Lỗi ở assignment, task, history, notification hoặc kết quả key đều phải rollback cả batch. Các phép thử concurrency/fault ở MAS-DB06–08 cần hai connection/barrier và adapter thật, không lấy sơ đồ làm bằng chứng transaction đã chạy.

### 6.5. Mất phản hồi và tra kết quả

Chưa nhận 201 không đủ để kết luận batch đã thất bại. UI giữ đúng payload/key trong bộ nhớ và chặn việc tạo ý định mới cho đến khi đối soát. Phép tra chỉ đọc kết quả đã lưu; nó không gọi lại confirm hoặc cập nhật phân công.

```mermaid
sequenceDiagram
    actor P as PTCM
    participant UI as Giao diện phân công
    participant API as HTTP / Service
    participant Repo as Repository
    participant DB as PostgreSQL
    Note over UI: Mất phản hồi hoặc COMMIT_OUTCOME_UNKNOWN<br/>Giữ payload/key, khóa nháp
    P->>UI: Chọn kiểm tra kết quả
    UI->>API: POST assignment-results với key trong body
    API->>Repo: Tra kết quả theo actor và project
    Repo->>DB: BEGIN READ COMMITTED read-write
    Repo->>DB: SELECT FOR UPDATE actor<br/>Kiểm lại actor/project/PTCM
    Note over Repo,DB: Confirm đã giữ cùng khóa actor<br/>thì phép tra chờ khóa đó
    alt Actor hoặc quyền không còn hợp lệ
        Repo->>DB: ROLLBACK
        Repo-->>API: 401/403/404 theo contract<br/>Không đọc kết quả ngoài quyền
    else Actor còn quyền
        Repo->>DB: Statement mới đọc ledger sau khi có khóa
        DB-->>Repo: Record còn hạn, hết hạn hoặc chưa có
        Repo-->>API: Kết thúc giao dịch, không ghi nghiệp vụ
        API-->>UI: 200 kết quả cũ / 409 expired<br/>404 RESULT_NOT_FOUND
        alt Có kết quả còn hạn
            UI->>UI: Hiển thị đúng ID/thời điểm của batch đã lưu
        else Chưa tìm thấy hoặc hết hạn
            UI->>UI: Giữ trạng thái chưa xác định, không tạo key mới
        end
    end
    Note over P,UI: Chỉ gửi lại thủ công đúng key/payload cũ<br/>trong thời hạn cho phép
```

READ COMMITTED cho phép statement đọc ledger thấy commit đã hoàn tất trong lúc chờ khóa actor. Nếu phép tra lấy khóa trước confirm, record vẫn có thể chưa tồn tại. Vì vậy `RESULT_NOT_FOUND` giữ nghĩa chưa xác định, không chứng minh rollback. Key hết hạn cũng không được tự thay bằng key mới để né conflict.

Sau reload/logout, nháp và key không còn. GET context chỉ cho biết phân công hiện hành; nó không chứng minh batch cũ của người này đã lưu. Nhánh lỗi và cách hiển thị chi tiết ở [brief UI mục 5](../design/manual-assignment-ui.md#5-mất-phản-hồi-và-đối-soát) và canonical. Start dùng GET project để đối soát trạng thái, không có key/replay của batch confirm.

### 6.6. Trạng thái dự án, task và lượt giao

Ba trạng thái được cập nhật ở hai use case khác nhau. Xác nhận phân công đổi task và tạo lượt giao. PM Start chỉ đổi trạng thái dự án; nhân viên chưa có thao tác bắt đầu công việc trong MAS.

```mermaid
flowchart TB
    Pending["Task PENDING_ASSIGNMENT<br/>Chưa có người nhận, chưa giao lần nào<br/>Project PLANNING hoặc IN_PROGRESS"]
    Assigned["Task ASSIGNED<br/>Có current_assignee và first_assigned_at<br/>Project giữ nguyên trạng thái"]
    Open["Lượt MANUAL đang mở<br/>run/item NULL, bộ ended NULL"]
    Running["Project IN_PROGRESS<br/>Task vẫn ASSIGNED, lượt giao vẫn mở<br/>Nhân viên chỉ đọc trong MAS"]
    Pending -->|"Confirm batch thành công"| Assigned
    Assigned ---|"Tạo cùng transaction confirm"| Open
    Assigned -->|"PM Start · chỉ khi project còn PLANNING"| Running
```

Sau lần giao đầu, đặc tả không được sửa qua đường PST. Guard chọn PTCM và confirm phải kiểm đối ứng: người đang nhận việc ở dự án không được chỉ định làm PTCM, và PTCM hiện hành không được nhận việc trong dự án đó. Race cần kiểm bằng adapter PST/MAS thật. Giao lại, thực hiện/nghiệm thu và kết thúc lượt giao thuộc đợt tiếp theo; sơ đồ này dừng ở phần MAS.

### 6.7. PM Start, thông báo và việc chính chủ

Thông báo được tạo khi giao việc, nên nhân viên có thể thấy việc ngay cả khi dự án còn PLANNING. Màn việc ghi rõ "Dự án chưa bắt đầu". PM Start là điều kiện chuyển dự án sang thực hiện, không phát thêm thông báo giao việc.

```mermaid
sequenceDiagram
    actor PM as PM
    participant UI as Giao diện dự án
    participant API as HTTP / Service
    participant Repo as Repository
    participant DB as PostgreSQL
    PM->>UI: Bắt đầu dự án
    UI->>API: POST project start
    API->>Repo: Kiểm use case Start
    Repo->>DB: Khóa actor/project/task<br/>Kiểm PM, PLANNING và ASSIGNED thật
    alt Không đủ điều kiện
        Repo->>DB: ROLLBACK
        Repo-->>API: Lỗi quyền hoặc trạng thái theo contract
        API-->>UI: Hiển thị lỗi, không báo thành công
    else Đủ điều kiện
        Repo->>DB: Update project IN_PROGRESS và thêm project history
        alt Lỗi update hoặc history
            Repo->>DB: ROLLBACK
            Repo-->>API: Lỗi dịch vụ đã phân loại
            API-->>UI: Hiển thị lỗi
        else Ghi thành công
            Repo->>DB: COMMIT
            alt Đã xác nhận commit
                Repo-->>API: Kết quả đã xác nhận
                API-->>UI: 200, task vẫn ASSIGNED
            else Chưa xác nhận được commit
                Repo-->>API: COMMIT_OUTCOME_UNKNOWN
                API-->>UI: 503, GET project để đối soát
            end
        end
    end
```

Nhân viên có thể mở thông báo trước hoặc sau PM Start. Chuỗi dưới độc lập với thao tác Start; GET tài nguyên thành công mới được điều hướng và gửi own-read, theo convention panel hiện có.

```mermaid
sequenceDiagram
    actor E as Nhân viên
    participant UI as Panel / Việc của tôi
    participant API as API my-task
    participant N as API thông báo
    Note over UI,N: Confirm đã commit lượt giao và TASK_ASSIGNED
    E->>UI: Mở khung thông báo
    UI->>N: GET notifications
    N-->>UI: Trang thông báo, total và unread_count
    Note over UI,N: Chỉ mở panel không đánh dấu read
    E->>UI: Chọn TASK_ASSIGNED
    UI->>API: GET my-task theo task_id
    API->>API: Qua service/repository kiểm own assignment<br/>và đọc projection cùng snapshot
    alt Được đọc task
        API-->>UI: 200 my-task
        UI->>UI: Mở /my-tasks?task_id và đóng panel
        UI->>N: POST own-read notification
        alt Read được xác nhận
            N-->>UI: 200 read, cập nhật count theo kết quả
        else Lỗi hoặc mất phản hồi read
            UI->>UI: Báo lỗi read, giữ khả năng retry thủ công
        end
        Note over UI,N: Lỗi read không chặn mở task đã có quyền<br/>Cho retry own-read thủ công
    else Không còn quyền task
        API-->>UI: Lỗi quyền, không mở task và dọn nội dung cũ
        Note over E,N: Vẫn có own-read riêng, không cấp quyền task
    end
```

GET việc chỉ trả projection chính chủ, không mở quyền workspace dự án. Thông báo hồ sơ/kỹ năng giữ mapping hiện có; từng cặp type/resource phải kiểm tường minh. Khi đổi phiên, limited hoặc mất quyền, UI dọn dữ liệu và abort GET/read đang chờ; phản hồi cũ không được khôi phục PII kể cả `/auth/me` tiếp theo lỗi 503. Focus, Escape, đóng panel và màn nhỏ theo [brief UI mục 6–7](../design/manual-assignment-ui.md#6-pm-bắt-đầu-dự-án-việc-cá-nhân-và-thông-báo).

### 6.8. Lỗi, triển khai và quan sát

| Tình huống | Hành vi cần giữ |
| --- | --- |
| Mất phiên/quyền hoặc ID ngoài phạm vi | Kiểm trước khi trả dữ liệu/key; 401/403/404 theo canonical, không lộ task hoặc người ở dự án khác |
| Bản nền đổi, task đã giao hoặc key conflict | Trả lỗi 409 đúng nguồn; không tự tải lại rồi ghi đè hoặc đổi key |
| Lỗi ghi trước commit đã rõ | Rollback mọi dòng và thông báo; lỗi DB/timeout ánh xạ riêng với lỗi nghiệp vụ |
| Commit chưa rõ hoặc mất phản hồi | Không success giả hoặc retry tự động; dùng phép tra đúng batch, GET project cho Start |
| Request bị hủy | Không ghi ERROR chỉ vì client hủy trước commit; giữ đúng phân loại timeout DB và commit chưa rõ |

Triển khai theo WBS mục 9: migration/guard trước, đọc và confirm có thể làm song song, sau đó Start/my-tasks, HTTP và UI. Backend đọc thông báo TASK phải sẵn sàng trước khi công bố writer; Swagger chỉ thêm operation đã nối. Log giữ request ID/mã lỗi cần thiết, không ghi raw key, payload, SQL hoặc dữ liệu riêng tư.

Kiểm thiết kế chỉ xác nhận nguồn thống nhất và sơ đồ hợp lệ. Khi triển khai, dùng ma trận MAS-DB01–12 trong SQL plan và cổng kiểm tại tickets: Go, PG thật, HTTP rồi browser theo phạm vi. Quyền, rollback, cạnh tranh và mất phản hồi cần bằng chứng thực chạy; phần chưa chạy phải ghi rõ ở bàn giao.


## 7. Rủi ro và kiểm chứng

Các ca kiểm bắt buộc gồm bảo toàn dữ liệu PST khi nâng schema, guard legacy trước dirty và dưới khóa DDL, xác nhận cạnh tranh theo key/task/người, official đổi, appoint PTCM và sửa đặc tả. Cần gây lỗi giữa các dòng để chứng minh rollback toàn bộ, kiểm thông báo hỗn hợp, own404/limited, mất phản hồi, PM Start và việc cá nhân chỉ đọc. Nếu chưa phân loại được lịch sử đóng góp thì guard tiếp tục chặn và FR-031 giữ Partial.

SQL plan và tickets chỉ rõ ca nào cần PostgreSQL, HTTP hoặc browser thật. Kết quả kiểm cấu trúc tài liệu và mock không thay các ca runtime đó.

## 8. Kế hoạch thực hiện và khả năng bàn giao

Theo [delivery-plan hiện hành](../ai/delivery-plan.md), Quân dành 30 đến 35 giờ/tuần và kết thúc GR2 khoảng 30/12. MAS giữ mốc 17/12 và phạm vi tra cứu độc lập, batch 20 theo trang, giao đầu, PM Start, đọc việc. Gợi ý và thực hiện/nghiệm thu được thiết kế ở các đợt tiếp nối. Phương pháp gợi ý chờ note của cô, dự kiến thứ Hai 14/12; mốc chốt 15/12 trong kế hoạch là dự kiến, không ép quyết định trước khi có đầu vào.

Tối đa hai task độc lập cùng triển khai. Sau migration, T03 đọc/preview và T04 xác nhận có thể chạy song song khi port và giao thức đã chốt. T05 cần thao tác giao thật của T04; T06 ghép sau T03/T04/T05. Sau T06 có thể làm T07/T08 rồi T09 khi có slot. Một người ghép router/navigation và file chung; DB/browser dùng môi trường chung chạy tuần tự. Dành 25 đến 30% ngân sách tới 30/12 cho đọc hiểu, review, kiểm/sửa lỗi, đánh giá và demo; số ticket hoặc thời gian agent không thay estimate của Quân.

T10 bàn giao schema/head thực tế, thứ tự khóa, fingerprints/official absence, tải, kiểu kết quả/lỗi và fixtures cho cả hai nhánh. Engine cần mở contract xác nhận cho run/item, chọn khác Top-1 và manual sau run. Execution cần kết thúc lượt giao khi DONE, bổ sung quyền đọc kết quả/lần nộp sau ended. Những thay đổi đó thuộc đợt tiếp nhận; MAS chưa có score/rank hoặc action execution.

## 9. WBS theo đầu ra

| WBS | Đầu ra | Phụ thuộc | Consumer |
| --- | --- | --- | --- |
| MAS-01 | Phiên bản contract, SQL và brief đã review | — | MAS-02 |
| MAS-02 | Migration9, guard và fixture bảo toàn PST | MAS-01 | MAS-03, MAS-04, MAS-05 |
| MAS-03 | Tra cứu độc lập/context/candidate/preview qua ports và PG | MAS-02 | MAS-06 |
| MAS-04 | Xác nhận/đối soát và backend đọc thông báo giao việc | MAS-02 | MAS-06 |
| MAS-05 | PM Start và đọc việc chính chủ | MAS-04 | MAS-06 |
| MAS-06 | Nối 10 API, auth/CSRF/DTO và Swagger dev | MAS-03, MAS-04, MAS-05 | MAS-07, MAS-08, MAS-09 |
| MAS-07 | UI tra cứu nghề nghiệp độc lập | MAS-06 | MAS-10 |
| MAS-08 | UI phân công/nháp/preview/confirm/reconcile | MAS-06 | MAS-10 |
| MAS-09 | UI PM Start/my-tasks/notification | MAS-06 | MAS-10 |
| MAS-10 | Browser xuyên luồng, FR và demo 17/12 | MAS-07, MAS-08, MAS-09 | Đợt gợi ý và thực hiện/nghiệm thu |

MAS-01 ghi nhận thiết kế đã làm, không scaffold hoặc tính lại thành remaining. Estimate/remaining/actual chưa xác định. Tối đa hai task chạy đồng thời: sau T02 chọn T03/T04 rồi T05; sau T06 chọn T07/T08 rồi T09. Router/nav/shared files do một agent ghép; DB/browser luôn tuần tự. Không nhận số task là số giờ làm được trong tuần.

## 10. Bàn giao thiết kế

### 10.1. Nguồn bàn giao DATN-72 ngày 12/12/2026

Nguồn bắt đầu là main tại [`bf13ed9cc275373201a2969af3faf22f0d5b5a33`](https://github.com/mingquanjp/prj-manage-system/tree/bf13ed9cc275373201a2969af3faf22f0d5b5a33), sau khi [PR #100](https://github.com/mingquanjp/prj-manage-system/pull/100) đã merge. Lượt này bổ sung phần bàn giao tại mục 10; giữ nguyên quyết định MAS-A01–A06, sơ đồ mục 5–6, canonical, SQL plan, brief UI và nội dung tickets đã nhập. Bộ nguồn vẫn có 10 operation planned, 10 WBS/ticket và 13 quan hệ phụ thuộc; API/UI MAS và migration 000009 chưa triển khai.

Snapshot nhập Jira là `bfcddeb78d4655290dd7560ce657959422427bf5`, khác phiên bản bàn giao trên main. Khi cần đối soát bộ đã nhập, dùng [snapshot và lệnh check của importer](../../scripts/jira/README-mas.md#3-snapshot-đã-nhập-và-cách-đối-soát), không đổi fingerprint hoặc chạy apply để đồng bộ tài liệu mới.

Bảng dưới nối [WBS mục 9](#9-wbs-theo-đầu-ra) và [phụ thuộc trong tickets](backend-manual-assignment-tickets.md#2-rank-và-mapping-wbs) với mã Jira thật. Ngày 12/12 đã đọc lại qua Atlassian: đủ 10 task dưới Epic DATN-71, đúng thứ tự Rank và 13 Blocks. DATN-72 đang In Progress; các task còn lại To Do. Đây là kết quả đọc Jira, không xác nhận các task đã triển khai.

| Mã thiết kế / WBS | Jira | Nguồn chính để tiếp nhận |
| --- | --- | --- |
| MAS-T01 / MAS-01 | [DATN-72](https://datn-mingquanjp.atlassian.net/browse/DATN-72) | Mục 10: phiên bản nguồn và kết quả kiểm thiết kế |
| MAS-T02 / MAS-02 | [DATN-73](https://datn-mingquanjp.atlassian.net/browse/DATN-73) | SQL plan mục 1–2, 6–8; MAS-DB01–03 |
| MAS-T03 / MAS-03 | [DATN-74](https://datn-mingquanjp.atlassian.net/browse/DATN-74) | Proposal mục 5, 6.2–6.3; SQL plan mục 3, 5, 7 |
| MAS-T04 / MAS-04 | [DATN-75](https://datn-mingquanjp.atlassian.net/browse/DATN-75) | Proposal mục 6.4–6.5; SQL plan mục 4–5; sự kiện planned tại canonical PCA |
| MAS-T05 / MAS-05 | [DATN-76](https://datn-mingquanjp.atlassian.net/browse/DATN-76) | Proposal mục 6.6–6.7; SQL plan mục 4–5, 7 |
| MAS-T06 / MAS-06 | [DATN-77](https://datn-mingquanjp.atlassian.net/browse/DATN-77) | Canonical MAS; điểm ghép mục 5.3; cổng kiểm HTTP tại tickets |
| MAS-T07 / MAS-07 | [DATN-78](https://datn-mingquanjp.atlassian.net/browse/DATN-78) | Brief UI mục 1–2, 7; canonical personnel |
| MAS-T08 / MAS-08 | [DATN-79](https://datn-mingquanjp.atlassian.net/browse/DATN-79) | Brief UI mục 3–5, 7; canonical context/candidates/preview/confirm/results |
| MAS-T09 / MAS-09 | [DATN-80](https://datn-mingquanjp.atlassian.net/browse/DATN-80) | Brief UI mục 6–7; canonical Start/my-tasks và notifications PCA |
| MAS-T10 / MAS-10 | [DATN-81](https://datn-mingquanjp.atlassian.net/browse/DATN-81) | SQL plan mục 7, cổng kiểm tickets mục 4, phạm vi FR tại mục 3 và đầu vào tiếp nối tại mục 8 |

Canonical HTTP là [OpenAPI MAS](../api/manual-assignment.openapi.json); thông báo tiếp tục dùng [OpenAPI PCA](../api/profile-change-approval.openapi.json). [SQL/test plan](backend-manual-assignment-sql-plan.md) giữ chuyển đổi, giao thức khóa và ma trận kiểm; [brief UI](../design/manual-assignment-ui.md) giữ URL, nháp và hành vi phiên. URL đã chốt là `/personnel`, `/projects/{id}/assignments`, `/my-tasks` và deep link tương ứng; đích login/cổng đổi mật khẩu giữ nguyên. Chưa công bố operation hoặc sự kiện planned trên Swagger hiện hành.

### 10.2. Điều kiện DATN-73 cần xác minh

DATN-73 dùng [SQL plan mục 1](backend-manual-assignment-sql-plan.md#1-preflight-head-8-và-bảo-toàn) để kiểm owner/system ID, head dự kiến 000008, dirty, drift và dependency trước khi đánh dấu dirty, rồi kiểm lại dưới khóa DDL. Các bảng assignments, project_members, recommendation_runs/items và work_logs phải rỗng; projection/history và notification/key/audit liên quan chưa rõ nguồn phải dừng để review mapping. Không suy điều kiện này đã đạt từ việc đọc migration hoặc thiết kế.

Dữ liệu PST hợp lệ và auth/OAP/PCA/MSK cần giữ nguyên, gồm liên kết user_id khác employee_id; không yêu cầu toàn miền dự án rỗng. [SQL plan mục 2](backend-manual-assignment-sql-plan.md#2-schema-tiến-thêm) là nguồn schema 9; [mục 6](backend-manual-assignment-sql-plan.md#6-downup-và-consumer) giữ điều kiện down/up và consumer. MAS-DB01–03 phải kiểm trên PostgreSQL test thật ở DATN-73; việc bàn giao này chưa xác nhận DB đã nâng hoặc dữ liệu legacy đã chuyển được.

### 10.3. Kiểm thiết kế và giới hạn

Ngày 12/12/2026, tại checkout từ `bf13ed9`, môi trường macOS 26.7.1 / Node v26.14.0:

- Cổng `static` tại [tickets mục 4](backend-manual-assignment-tickets.md#4-cổng-kiểm-theo-phạm-vi) đạt: checker đủ 10 operation planned, 10 WBS/ticket, 13 phụ thuộc và 10/10 sơ đồ parse được, `incomplete=false`; bộ test công cụ/contract/Swagger/harness đạt 76/76, không skip.
- Parser dùng bundle VS Code có sẵn qua `MERMAID_PREVIEW_DIR=/Applications/Visual Studio Code.app/Contents/Resources/app/extensions/mermaid-markdown-features/webview-out`. Không đổi sơ đồ trong lượt này; dùng lại kết quả xem bản render local ngày 11/12 phía dưới, không ghi thành lượt browser mới.
- Harness kiểm 630 nguồn đạt; `git diff --check` đạt. Các liên kết file/anchor mới trong mục 10 được đối chiếu; checker cấu trúc không thay kiểm ngữ nghĩa hoặc validator OpenAPI/JSON Schema tổng quát.

Nguồn, phạm vi và điều kiện tiếp nhận đã được đối chiếu với mục 1–9, canonical, SQL, brief UI, tickets, FR và workflow. Mốc MAS vẫn là 17/12; đầu vào gợi ý và thực hiện/nghiệm thu theo mục 8 và delivery-plan tới 30/12. Phương pháp gợi ý chờ note của cô, không được tự chốt trong MAS. Các giới hạn FR tại mục 3 giữ nguyên.

Tự review và hai sub-agent kiểm độc lập đã đối chiếu nghiệp vụ, kiến trúc, tài liệu và log kiểm tĩnh. Điểm dễ nhầm giữa bằng chứng cũ và hiện hành đã được xử lý bằng cách giữ nguyên ghi nhận ngày 11/12 trong phần lịch sử; review lại không còn finding P1/P2/P3 trong phạm vi đã đọc.

Chưa chạy DB, migration, HTTP hoặc browser sản phẩm MAS trong DATN-72. Go/PG/FE và các ca MAS-DB được thực hiện ở task tiếp nhận; bằng chứng cũ thuộc feature khác không thay kiểm chức năng MAS. Chưa commit/push hoặc cập nhật Jira trong lượt này.

<details>
<summary>Lịch sử bàn giao và kiểm thiết kế ngày 11/12/2026</summary>

Các kết quả dưới giữ nguyên nguồn và thời điểm của từng lượt trước PR #100; số test/harness và trạng thái Git/Jira trong đó không mô tả lại lượt bàn giao ngày 12/12.

Bộ thiết kế và importer được bàn giao tại DATN-72. Nguồn đã nhập Jira giữ ở commit `bfcddeb78d4655290dd7560ce657959422427bf5`; cách check lại tại [hướng dẫn MAS](../../scripts/jira/README-mas.md#3-snapshot-đã-nhập-và-cách-đối-soát). Lượt APPLY và CHECK độc lập ngày 11/12 đạt 11/11 issue, 13/13 Blocks, parent/assignee/labels/nội dung/Rank; Epic DATN-71, MAS-T01 đến MAS-T10 là DATN-72 đến DATN-81. Đã đọc lại qua kết nối Atlassian để xác nhận Epic, parent, thứ tự Rank và các phụ thuộc. Không cập nhật trạng thái hoặc description Jira trong lượt Git.

API/UI MAS và migration 000009 vẫn là thiết kế, chưa có runtime MAS. Bảng nguồn dưới nhận diện bản bàn giao hiện hành; snapshot và các kết quả trước nhập được giữ riêng để không dùng nhầm fingerprint. Các ghi nhận "chưa ghi Jira" phía dưới mô tả thời điểm kiểm tương ứng.

Bản thiết kế ngày 11/12 đã bổ sung đường đọc và 10 sơ đồ ở mục 5–6: luồng gọi, chiều phụ thuộc, quan hệ dữ liệu, preview, confirm, tra kết quả, trạng thái, PM Start và nhận việc qua thông báo. Mỗi phần dẫn lại nguồn chi tiết OpenAPI/SQL/brief. Giữ 10 API planned, 10 WBS/10 ticket, 13 cạnh phụ thuộc và các quyết định phạm vi; không thay contract, SQL plan hoặc brief trong lượt bổ sung sơ đồ.

Hai sub-agent kiểm độc lập nghiệp vụ và kiến trúc, đối chiếu nguồn thiết kế với mã nền. Đã sửa và kiểm lại ba điểm: rollback khi lỗi ghi nằm đúng sau bước ghi; PM Start tách commit xác nhận/chưa rõ sau COMMIT; mở task sau GET có quyền và own-read độc lập theo panel hiện có. Không còn finding P1/P2/P3 trong phần mới đã review. Kết quả review nguồn không thay bằng chứng runtime.

Kiểm thực chạy trên macOS/Node hiện có: checker đạt 10/10 sơ đồ, 10 operation planned, 10 WBS/10 ticket, 13 cạnh và incomplete=false; bộ test tool/contract/Swagger/harness đạt 76/76, không skip. Parser dùng bundle VS Code đã cài tại thư mục `webview-out`, truyền qua `--mermaid-dir` cho checker và `MERMAID_PREVIEW_DIR` cho test, theo [cổng kiểm](../../.agents/skills/datn-feature-planning/references/checks.md#mermaid). Không cài dependency hoặc sửa checker. Đã render 10/10 sơ đồ từ Markdown bằng bundle Mermaid local có sẵn, xem hình trong browser nền và chỉnh bố cục; đây chưa phải kiểm renderer GitHub hoặc VS Code Markdown Preview. Harness 628 nguồn, kiểm liên kết nội bộ và `git diff --check` đạt.

Chỉ proposal thay đổi trong lượt này; 11 file có thay đổi sẵn còn lại giữ nguyên nội dung. Chưa code nghiệp vụ, chạy DB/HTTP/browser sản phẩm MAS, ghi Jira hoặc commit/push. Nguồn được đối chiếu ở bảng dưới không đổi; proposal nhận hash từ đầu ra checker riêng. Các kết quả trước khi bổ sung sơ đồ được giữ trong phần lịch sử, không dùng số kiểm cũ làm kết quả mới.

Chuẩn bị nhập Jira: [importer MAS](../../scripts/jira/README-mas.md) dùng lại engine/transport/ADF hiện có, đọc trực tiếp Epic và 10 ticket với 13 Blocks. Đã biên tập đủ nội dung bằng humanizer, giữ lệnh/định danh/phụ thuộc, làm rõ ngoại lệ kỹ năng, role tổ hợp và trách nhiệm từng task. Review độc lập nội dung ADF và importer đã xử lý các vấn đề phát hiện. Kiểm offline/Jira giả: 109 Python tests, 76 test tool/contract, xuất manifest 0600 và từ chối ghi đè đạt; harness 631 nguồn và diff/link đạt. Chưa hỏi credential, đọc/ghi Jira thật, commit/push hoặc sinh mã DATN. Hash tickets trong bảng nguồn đã cập nhật theo bản biên tập; kết quả sơ đồ ở trên vẫn áp dụng vì không đổi mục 5–6.

<details>
<summary>Nguồn của bản đã review ngày 11/12</summary>

| Nguồn | SHA-256 |
| --- | --- |
| `docs/api/manual-assignment.openapi.json` | `c6ea6329a35682e0bc0ad94e95d7e237fcd4ad9343a4d2f1e5ccff61d21e0315` |
| `docs/proposals/backend-manual-assignment-sql-plan.md` | `442debf2ce1d640a2acff64953255815fb5711afddd1862b120db1dfd5a331c3` |
| `docs/proposals/backend-manual-assignment-tickets.md` | `e22d1fa8fdf8b2d5b12b53e875e5baccf5e3a6fda8457bec208b8ca793bf15e1` |
| `docs/design/manual-assignment-ui.md` | `39d0cfb80ed6a540562c34b83a9d597b067a30c217391d7cc3c26616847ec5ca` |
| `docs/api/profile-change-approval.openapi.json` | `6b671e9f15bf90437a6a22bbc521297dc9640140d18fabd6c0105ef3e94a533e` |
| `docs/ai/delivery-plan.md` | `55bd2073fdd09c0363a6bd096f77b2812d5d37c3a006b7e93538e89d56ad508c` |
| `.claude/docs/architecture.md` | `1530df59d5c07f23b4989ef4bf8783382ca7bf916dee7bbcb66fb36604659c3a` |
| `.claude/docs/security.md` | `7316a0b8ae0b1ce3f9d4669a1356e48f9191d59e81e842761bc9bf6432de6c9b` |
| `docs/product/functional-requirements.md` | `5a1c089102d95a85143d741b6f7d242ff57c4571d4fa1b12c09c1650eeb48bf8` |
| `.claude/docs/project_task_assignment_workflow.md` | `6ed3595eca39500a8b88b750236f02253ef5ef800c1e2ee27fcf15d1f07ea48d` |

</details>

<details>
<summary>Kết quả kiểm và nguồn của các lượt trước</summary>

Nguồn tickets trước lượt chuẩn bị importer: `d57b89f781d37b772a1a97ae0aed5c0ca4e1da255efab2d3ea077cf9edcf6ae5`. Bản biên tập và hash hiện hành ở ghi nhận tiếp nối phía trên; snapshot này giữ để tra lịch sử.

#### Review trước khi bổ sung sơ đồ

Đã rà đủ 10 mục proposal, 8 mục SQL plan, 7 mục brief UI, 10 ticket và 10 API/35 schema trong canonical. MAS giữ 10 operation planned, 10 WBS/10 ticket và 13 cạnh phụ thuộc. Bảng kiến trúc ở mục 5 chỉ rõ nơi ghép code và trách nhiệm từng tầng; các liên kết giữa proposal, canonical, SQL, UI và tickets được kiểm lại. Phần gợi ý chờ note của cô, dự kiến 14/12, không chặn luồng thủ công 17/12.

Lượt review này gồm kiến trúc/code nền, contract/nghiệp vụ và văn phong qua ba sub-agent độc lập. Các finding đã sửa và được kiểm lại: reason kiểm giới hạn sau trim; phản hồi lỗi đúng operation; context trả dấu đặc tả còn từng candidate trả dấu kỹ năng; điều kiện ứng viên không đòi phiên đăng nhập; dữ liệu dependency và các câu khó đọc. Chưa còn P1/P2 trong phần đã kiểm. Bản này có sửa contract reason/response ngoài phần biên tập, không được mô tả là chỉ đổi văn phong.

Kiểm thực chạy trên macOS/Node hiện có: checker bộ MAS và các nguồn lịch/kiến trúc/bảo mật/workflow đạt 10 operation, 10 WBS/10 ticket,13 cạnh, incomplete=false. Bộ test tool/contract/Swagger/harness có 74 PASS, 2 SKIP do thiếu parser Mermaid local ở hai ca công cụ; MAS không có Mermaid. Harness 628 nguồn, kiểm liên kết và `git diff --check` đạt. So sánh bốn file Markdown xác nhận code blocks, inline code, commands và link targets cũ giữ nguyên; diff JSON chỉ có prose cùng phần reason/response đã nêu. Các thay đổi có sẵn ngoài năm nguồn MAS được giữ nguyên.

Đây là bằng chứng kiểm thiết kế, chưa có Go/PG/HTTP/browser MAS hoặc JSON Schema validator tổng quát. Mã hiện có được đọc để đối chiếu điểm ghép, chưa thay đổi code. Chưa ghi Jira hoặc commit/push. Bộ nguồn này là đầu vào triển khai mốc 17/12; API chỉ công bố khi đã nối và đủ kiểm theo ticket. Nguồn phiên bản hiện hành ở bảng dưới, còn các kết quả trước biên tập được giữ trong phần lịch sử. Hash proposal do checker xuất riêng, không ghi tự tham chiếu.

#### Các lượt chuẩn bị ban đầu

Đã nhận xác nhận của Quân ngày 11/12: URL phân công/my-tasks, batch tối đa 20 theo trang và tra cứu độc lập `/personnel` với phạm vi nghề nghiệp; FR-042 Partial. Review proposal lượt1 phát hiện thiếu đối soát batch và dependency reader thông báo; đã bổ sung phép tra key chỉ đọc và đặt reader/writer trước integration. Giao lại sau thu hồi được ghi rõ ngoài phạm vi. Bộ [tickets](backend-manual-assignment-tickets.md) giữ WBS/consumer và cổng kiểm.

Đã hoàn thiện proposal, canonical 10 operation planned, SQL/test plan, brief UI và10 tickets/10 WBS/13 cạnh phụ thuộc. Review độc lập hai lượt đã xử lý các finding: đối soát đúng key; reader thông báo trước khi công bố writer; lookup không DML nhưng dùng READ COMMITTED read-write và SELECT ledger sau actor lock; NOT_FOUND vẫn unknown; body64KiB tính trên toàn payload, không tự chia batch. Review kiểm lại phần sửa không còn finding chặn trong phạm vi đã đọc. Không suy review là bảo đảm không thể còn lỗi.

Kiểm thực chạy trên macOS/Node hiện có tại source gốc: lệnh `check-feature-plan` đầy đủ ở tickets mục4 đạt10 operation/10 WBS/10 task/13 cạnh; không có Mermaid trong bộ này (sequence trình bày bằng bảng). Test tool/contract/Swagger/harness:74 PASS,2 SKIP do thiếu parser Mermaid local trong hai test công cụ, không nhận hai ca đó đã kiểm. Checker của MAS không bỏ qua bước Mermaid vì không có sơ đồ Mermaid. Harness 628 nguồn, `git diff --check` và phép kiểm bổ sung1671 liên kết file/anchor nội bộ đạt; link checker giản lược không thay Markdown renderer/OAS validator tổng quát. Kiểm cấu trúc độc lập xác nhận191 local refs của MAS resolve, POST có cookie+CSRF, response no-store; PCA paths/schema hiện hành giữ nguyên ngoài component/event planned mới.

Nguồn của lượt review bộ thiết kế ban đầu, trước điều chỉnh lịch GR2 phía trên. Bảng SHA-256 này giữ snapshot cũ, không nhận diện bản tickets sau chỉnh lịch; ghi nhận tiếp nối ở cuối mục này. Hash không tự chứng minh approval hoặc runtime:

| File | SHA-256 |
| --- | --- |
| `docs/api/manual-assignment.openapi.json` | `ee437495439d7639b05891cf5468f9d1654bceaa0a2bbfe6ddd98e118f311823` |
| `docs/api/profile-change-approval.openapi.json` | `6b671e9f15bf90437a6a22bbc521297dc9640140d18fabd6c0105ef3e94a533e` |
| `docs/proposals/backend-manual-assignment-sql-plan.md` | `e219ae5ca59a67a7bb88f91f34131dcdeade6702f8c7e335f064a8917fcf7286` |
| `docs/proposals/backend-manual-assignment-tickets.md` | `21a98f1a10f10bad4f9cafdf0ce678b2ad578c4296155bed09f0279718745429` |
| `docs/design/manual-assignment-ui.md` | `bfcd83d6efb53f2fe7177cb3d074ceab0ed9e891391a150fe493e0618ea2067b` |
| `docs/product/functional-requirements.md` | `5a1c089102d95a85143d741b6f7d242ff57c4571d4fa1b12c09c1650eeb48bf8` |
| `.claude/docs/project_task_assignment_workflow.md` | `6ed3595eca39500a8b88b750236f02253ef5ef800c1e2ee27fcf15d1f07ea48d` |
| `docs/business-baseline-2026-10-13.md` | `61d7df29a7a4577c2bc950a35ff620b9f1fd6a881b96d00813baec31d3a2f2e6` |

Proposal chứa bảng này không tự ghi hash của chính nó; hash cuối từ đầu ra checker. Chưa code nghiệp vụ, chạy DB/migration/HTTP/browser MAS, ghi Jira hoặc commit/push. Chưa nhận FR Done hay môi trường legacy đã nâng. Kịch bản demo đang có được giữ nguyên. Bước tiếp trong quyền hiện tại là review/chốt bộ nguồn; importer Jira chỉ chuẩn bị khi được giao, tái sử dụng hạ tầng hiện có và không suy mã DATN.


### Điều chỉnh lịch GR2 ngày 11/12

Quân chốt 30–35 giờ/tuần, kết thúc khoảng 30/12 và giữ cả gợi ý lẫn thực hiện/nghiệm thu. Đã cập nhật delivery-plan, mục 8–9 của proposal và các điểm bàn giao trong tickets T01/T03/T04/T09/T10; scope MAS, 10 operation planned, 10 WBS/10 ticket và 13 cạnh không đổi. Canonical, SQL plan và brief UI giữ nguyên; các thay đổi demo có sẵn được giữ nguyên. Lịch cũ được giữ trong phần lịch sử và đánh dấu không còn dùng để nhận việc.

Tự review và hai sub-agent review độc lập phần lịch/scope/dependency/FR/bằng chứng: không phát hiện P1/P2 trong phạm vi cập nhật; P3 về khoảng trắng trong đoạn mới đã sửa và kiểm lại. Đã chạy lại cổng static tại tickets mục 4: checker bộ MAS và các nguồn lịch/workflow đạt; 74 test PASS, 2 SKIP do thiếu parser Mermaid local ở hai ca công cụ, không nhận hai ca đó đã kiểm. Bộ MAS không có Mermaid. Harness 628 nguồn, kiểm liên kết bổ sung và `git diff --check` đạt. Đây là kiểm tài liệu/contract, không phải bằng chứng Go/PG/HTTP/browser của tính năng.

Hai nhánh tiếp nối mới có phạm vi/đầu ra để tách ticket tại delivery-plan, chưa có bộ contract/tickets sẵn sàng import. O02 và phạm vi chọn batch gợi ý ở O08 cần chốt trước phần phụ thuộc. Chưa code, chạy DB, ghi Jira hoặc commit/push. Nguồn của phần cập nhật lịch và tickets dưới đây được lấy sau khi xử lý P3; hash proposal do checker xuất riêng, không ghi tự tham chiếu.

| Nguồn cập nhật | SHA-256 |
| --- | --- |
| `docs/ai/delivery-plan.md` | `9a6fffd147eeab809e7496461b15fba351072a3477518b9da4eecccf097813ad` |
| `docs/proposals/backend-manual-assignment-tickets.md` | `66829dbd166dc3d3c265a863c739d99c4dfeae49e33ca65fac02050f9f240ce6` |

</details>

</details>

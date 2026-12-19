# SQL và kiểm thử: phân công thủ công, PM Start, tra cứu

Thiết kế SQL ban đầu của MAS cho ngày 17/12. [Proposal](backend-manual-assignment.md) giữ quyền và phạm vi; [canonical](../api/manual-assignment.openapi.json) giữ HTTP, [brief UI](../design/manual-assignment-ui.md) giữ hành vi màn hình. Phần nâng head8→9 dưới đây giữ thiết kế của migration000009, không sửa migration000001–000008.

**Tiếp nối 20/12/2026:** main sau PR #111 (`ba7c1fc`) có schema head10. Migration9 và guard legacy đã được kiểm theo nguồn ở [evidence MAS](../../scripts/authdb/evidence/mas.md#datn-81); migration10 cấp mã task tự động, giữ mã cũ và cập nhật consumer hiện hành theo [SQL PST](backend-project-setup-sql-plan.md). Các tham chiếu head8/head9 ở mục1–3/6 là mốc nâng/hạ của migration9; không dùng để hạ DB ứng dụng hoặc khẳng định schema hiện chạy chỉ ở head9. Mã task vẫn nằm trong response và spec_fingerprint, không còn là input tạo/sửa task. Kết quả kiểm hiện hành và giới hạn dùng lại ghi tại evidence, không đổi PASS lịch sử.

## 1. Preflight head 8 và bảo toàn

Dùng runner PostgreSQL18 thuộc quyền sở hữu đã xác minh. Trước integration, kiểm owner/system ID/head/dirty; migration mới dự kiến000009. Đối chiếu drift ở columns, types, defaults, FK, index, enums, triggers, RLS, views, functions và dependency trong vùng ALTER/DROP. Theo mẫu PST, cùng preflight function/guard được gọi trước khi metadata bị đánh dấu dirty và được kiểm lại sau ACCESS EXCLUSIVE lock trong giao dịch DDL.

Dữ liệu được giữ gồm users/employees/roles/sessions, catalog/official/request MSK, hồ sơ/PCA, notifications/idempotency cũ hợp lệ và projects/groups/tasks/requirements/history/audit PST. Giữ nguyên ID, hash, email, liên kết user khác employee, ngày, estimate, requirement ID và dữ liệu lịch sử.

Dừng nâng tự động nếu assignments, project_members, recommendation_runs/items hoặc work_logs có bất kỳ dòng nào; task có current_assignee/first_assigned_at hoặc trạng thái ngoài PENDING_ASSIGNMENT dù assignments rỗng; notification/key/audit liên quan assignment chưa rõ nguồn; dependency ngoài inventory hoặc projection/history mâu thuẫn. Cần review mapping trước khi chuyển dữ liệu; không tự sửa trạng thái, xóa dòng, tạo lượt giao hoặc suy AI thành RECOMMENDED. History PST có thể tồn tại, miễn nhất quán với dữ liệu thực. Từ chối một DB legacy chưa đồng nghĩa đã chuyển được dữ liệu đó.

Kiểm kê index và FK trỏ vào từ work_logs/comments/recommendation/assignment-history nếu có. Relation/view/function/trigger ngoài danh sách phải được review, không tự CASCADE. Down cũng kiểm preflight trước dirty và guard dưới khóa. Test cần chèn dòng hoặc dependency sau preflight để chứng minh guard DDL vẫn từ chối và giữ dữ liệu.

## 2. Schema tiến thêm

Chỉ thay assignments sau khi guard xác nhận bảng rỗng:

- Đổi enum assignment_type sang MANUAL/RECOMMENDED bằng enum replacement sau khi kiểm mọi consumer; migration cũ giữ nguyên. Consumer recommendation đang rỗng được giữ cho đợt sau, chưa khởi tạo engine.
- Giữ PK/identity assignment_id, task_id, employee_id, assigned_by_employee_id (PTCM) và assigned_at do server ghi. FK dùng NO ACTION để tránh mất lịch sử khi xóa task. Bỏ matching_score/note/recommendation_item_id; thêm adjust_reason TEXT NULL, run_id/item_id INT NULL.
- Thêm ended_at TIMESTAMPTZ NULL, ended_by INT NULL tham chiếu users và end_reason TEXT NULL. CHECK `(cả ba NULL) OR (cả ba NOT NULL AND ended_at>=assigned_at AND end_reason có nội dung)` phải `IS TRUE` để SQL UNKNOWN không lọt qua. Lượt mới có cả bộ NULL; MAS chưa có endpoint kết thúc lượt giao.
- CHECK yêu cầu MANUAL có item_id NULL; RECOMMENDED có run_id và item_id NOT NULL. FK `(run_id,task_id)` tham chiếu recommendation_runs; `(item_id,run_id,employee_id)` tham chiếu recommendation_items, kèm UQ đích tương ứng. MAS chỉ ghi MANUAL với run/item NULL. Điểm đọc từ run/item ở đợt sau, không lưu lặp hoặc sửa kết quả cũ.
- Giữ UQ `(assignment_id,task_id)` và `(assignment_id,task_id,employee_id)` cho quan hệ mà consumer cần; partial UQ(task_id) WHERE ended_at IS NULL giữ một lượt mở/task. Index theo employee/task/assigned_at cần đối chiếu index đã có để tránh trùng; hiệu quả chỉ được đánh giá sau EXPLAIN.
- Nếu có `adjust_reason`, trim Unicode rồi kiểm 1 đến 2000 code point. Manual đáp ứng mandatory không bắt lý do. Assignment không lưu toàn bộ snapshot ứng viên hoặc dữ liệu riêng tư.

Chỉ bỏ project_members khi rỗng và không có dependency lạ; không tạo thêm bảng members/draft/workload/batch. Work_logs giữ schema legacy và chưa có endpoint ghi. Schema effort/submissions và thao tác kết thúc lượt giao thuộc migration của đợt sau. Thêm index tasks(current_assignee_id,status,project_id) nếu chưa có để hỗ trợ truy vấn tải; service vẫn chịu trách nhiệm kiểm quyền và cách tính tổng.

Notifications và idempotency dùng bảng hiện có, giữ dữ liệu cũ. Backend phải đọc được TASK_ASSIGNED/TASK trước khi công bố thao tác ghi sự kiện đó. Không cần trigger kiểm toàn bộ nghiệp vụ hoặc hệ thống JSON schema chung.

## 3. Read model và dấu nhận diện before

Các phép đọc đi qua service/port; handler không query DB. Directory/context/candidates/preview/my-tasks dùng read-only REPEATABLE READ để quyền, count/items, tải và kỹ năng cùng một snapshot. Phép tra kết quả ở mục 4 là ngoại lệ: không ghi nghiệp vụ nhưng cần READ COMMITTED read-write để SELECT FOR UPDATE actor. Kiểm quyền trước count/page và tránh join roles làm nhân dòng.

- Directory dành cho phiên thường có ít nhất một trách nhiệm PM/PTCM hiện hành. Không thêm điều kiện trạng thái project hoặc suy quyền từ role hệ thống; điều kiện này khớp canLookupPersonnel của prototype đã duyệt. Danh sách chỉ gồm người có user/employee ACTIVE, không limited. Tra cứu độc lập chưa có task đích nên không loại mọi PTCM; ứng viên theo task mới loại PTCM của chính project và kiểm project mở.
- q tìm literal trên code/fullname/position, kể cả ký tự wildcard trong SQL. Các bộ lọc department_id/position_id/skill_id/min_level/min_years kết hợp AND; min_level/min_years cần skill_id. min_years từ0 đến 60, tối đa một chữ số lẻ; null không khớp min_years kể cả 0. Chưa có lọc kết quả nghiệm thu và không suy kinh nghiệm từ lượt giao. Years lịch sử trả giá trị canonical đã lưu, phân biệt null với 0 và không áp ngược trần 60 của input mới.
- Directory detail trả công tác có thể null, kỹ năng chính thức có phân trang riêng và tải/số project hiện hành. GET detail page/page_size chỉ phân trang skills. Hai cờ `execution_history_available:false`, `cv_available:false` cho biết phần chưa hỗ trợ; không trả số kết quả0 giả. List không tải toàn bộ skills của mọi người.
- Task context kiểm PTCM của project mở, kể cả sau confirm để đọc current assignment và đối soát. Task khác project trả 404. Response gồm đặc tả theo DTO PST phù hợp mục đích, requirements, `can_assign`, lý do chưa thể giao và current_assignment nullable. can_assign cần đủ điều kiện giao, không chỉ status.
- Ứng viên dùng một GET list cho cả trang danh sách và tra người cụ thể. Lọc employee_id chính xác tại page 1 trả total 0 hoặc1 để lấy snapshot của người ngoài trang đang xem. Mỗi người có kỹ năng thuộc tập requirement, các mức thiếu/dưới mandatory, tải và `skill_fingerprint`. Không lấy note/CV; response không cấp quyền xác nhận.

`spec_fingerprint` là SHA-256 dạng 64 ký tự hex chữ thường của JSON array UTF-8 có cấu trúc cố định: `[1,project_id,task_id,task_group_id,task_code,task_name,description,acceptance_criteria,estimate_hours,priority,planned_start_date,planned_end_date,[[skill_id,required_level,weight,is_mandatory],...]]`. Sắp requirements theo skill_id tăng dần; decimal có hai chữ số lẻ, raw text/null giữ đúng GET, ngày theo YYYY-MM-DD hoặc null. Server dùng cùng một hàm dựng dữ liệu cho đọc và confirm, serialize JSON một lần theo quy ước này. Hash không gồm updated_at, nhãn, thứ tự dòng DB hoặc task_req_id. Không cần ký token hoặc lưu bảng snapshot.

`skill_fingerprint` là SHA-256 của `[1,task_id,employee_id,[[skill_id,official_level_or_null],...]]`. Dữ liệu gồm toàn bộ requirement, sắp theo skill_id tăng dần và giữ trường hợp official chưa có. Years/note không tham gia vì điều kiện phân công so mức kỹ năng; thay requirement làm dấu đặc tả stale. Server dựng lại từ DB, không dùng hash/can_assign của client làm quyền. Hai dấu chỉ phát hiện bản nền đã đổi.

Tải là SUM estimate của task current_assignee, ở trạng thái ASSIGNED/IN_PROGRESS/PAUSED/PENDING_REVIEW và project PLANNING/IN_PROGRESS. Số project là COUNT DISTINCT trên cùng tập. Trách nhiệm PM/PTCM không cộng tải; không tính estimate trừ actual hoặc áp80 giờ/hạn hai dự án. Tổng decimal dùng số chính xác, API trả chuỗi hai chữ số lẻ và không ép tổng về giới hạn estimate của một task. Preview nhóm theo employee, cộng current một lần với toàn bộ estimate/count của nháp; số project tăng tối đa 1 nếu người đó chưa có việc ở project này. Không trả tên/ID task/project ngoài quyền.

## 4. Giao thức ghi và cạnh tranh

Các thao tác ghi liên quan người, official, assignment và trách nhiệm dự án cùng tuân thứ tự users tăng dần rồi employees tăng dần trước project. Đọc trước liên kết actor/candidate/recipient; kiểm phiên và quyền hiện hành trước khi tra key. Confirm mới khóa hợp nhất users/employees, project, category/skill KEY SHARE, group, task tăng dần, requirements/official rồi assignments. Lấy ID catalog sau project lock để khớp PST; nếu skill đổi nhóm giữa lúc đọc và khóa thì trả REFERENCE_CONFLICT, không xin khóa ngược thứ tự.

Kiểm lại từng liên kết sau khi có khóa. Nếu project pointer khác bản đã đọc hoặc candidate không còn liên kết đúng user thì trả lỗi; không khóa thêm user sau project. Khóa employee của candidate phối hợp các đợt MAS ở hai project và MSK ADD/approve, kể cả khi official chưa có. Replay chỉ kiểm actor/quyền project rồi tra key; ứng viên đổi trạng thái sau commit không chặn việc trả lại kết quả cũ. Kiểm eligibility/spec/skill áp cho confirm mới.

Confirm mới kiểm PTCM, project mở và điều kiện giao đầu: task PENDING, current NULL, first_assigned_at NULL, không có lượt mở. Server đối chiếu hai hash với đặc tả và official hiện hành. Cùng key/hash được tra trước stale/terminal; khác key cùng task chỉ một giao dịch thắng. adjust_reason cần1 đến 2000 code point sau trim nếu thiếu/dưới mandatory; optional không bắt lý do. Lý do không vượt điều kiện locked/limited/inactive/PTCM. Dữ liệu nền stale cần tải lại, không tự chuẩn hóa thành bản mới hoặc đổi dấu absence thành kỹ năng đã có.

Mỗi dòng hợp lệ ghi MANUAL với run/item NULL, cập nhật task ASSIGNED/currentassignee/first_assigned_at, thêm task status history với actor user và TASK_ASSIGNED tới recipient user. first_assigned_at lấy thời gian server một lần, không backdate. Mỗi task có một thông báo dù cùng người nhận nhiều task. Kết quả key lưu đủ assignment ID/task ID/employee ID/assigned_at cùng giao dịch; không bản ghi giữ chỗ hoặc audit trùng. Lỗi insert/update/history/notification/key phải rollback cả những dòng đã ghi trước đó.

Idempotency có operation `MANUAL_ASSIGN:<project_id>`, key UUIDv4 chữ thường và hash SHA-256 của dữ liệu có kiểu `[1,project_id,sorted_items]`: task ID, employee ID, specFingerprint, skillFingerprint và adjustReason đã chuẩn hóa hoặc null. Thời hạn 24 giờ tính từ created_at server. Giữ dòng hết hạn hoặc tombstone để trả EXPIRED, không xóa rồi cho dùng lại key. Replay trả 201 và `replayed:true`; lần đầu trả replayed false. Chỉ actor còn quyền PTCM của project được đọc kết quả. Lưu đủ status/code và DTO kết quả bất biến sau commit.

POST tra kết quả nhận key trong body, không đưa vào URL/log và không ghi nghiệp vụ. Giao dịch dùng READ COMMITTED read-write để SELECT FOR UPDATE actor, kiểm lại actor/project rồi SELECT ledger bằng statement mới sau khi có khóa. Không dùng READ ONLY hoặc REPEATABLE READ đã lấy snapshot trước khi chờ. Cùng khóa actor giúp phép tra đợi confirm đã giữ khóa đó; confirm chưa tới khóa vẫn có thể chạy sau phép tra. Có record còn hạn thì trả 200 với kết quả/thời điểm đã commit, không gọi đó là trạng thái hiện hành; hết hạn trả 409. Không tìm thấy record thì trả 404 RESULT_NOT_FOUND và giữ nghĩa chưa xác định. UI tiếp tục khóa nháp/key mới; chỉ gửi lại thủ công cùng key/payload trong cửa sổ. Task ASSIGNED của người khác không chứng minh batch mình đã lưu; không trả payload/hash/raw key.

PM Start khóa actor, project rồi task ASSIGNED dùng làm điều kiện chứng minh; kiểm lại PM/PLANNING. IN_PROGRESS trả 409 PROJECT_ALREADY_STARTED, trạng thái khác trả 409 PROJECT_NOT_EDITABLE; PLANNING chưa có ASSIGNED trả 409 NO_ASSIGNED_TASKS. Update project và project history cùng giao dịch, không đổi task/assignment hoặc ghi log/thông báo project Start. Khi mất phản hồi, GET project cho biết trạng thái mong muốn đã đạt; chỉ history mới chứng minh người thao tác nào đã thực hiện.

Guard appoint và danh sách ứng viên PTCM của PST cần đọc schema 9: người có lượt mở hoặc task mở trong project không được làm PTCM; PTCM hiện hành không được nhận task. Lượt cũ đã kết thúc nhưng chưa đủ execution/submission để phân loại đóng góp vẫn bị chặn, FR-031 giữ giới hạn này. Dùng adapter MAS và PST thật để kiểm đối ứng, thao tác ghi kiểm soát riêng không thay bằng chứng hai adapter.

## 5. Lỗi, quyền và redaction

Kiểm quyền hiện hành trước khi trả lỗi dữ liệu nền. PM/Giám đốc/Admin có quyền xem project nhưng không PTCM nhận 403 ở API phân công; người ngoài project nhận 404 chung, không kèm tên task. Directory thiếu trách nhiệm trả 403; own-task không có hoặc khác owner trả 404. Phiên limited nhận 403 PASSWORD_CHANGE_REQUIRED; thiếu/phiên bị thu hồi nhận 401. Công tác có position legacy NULL vẫn được đọc khi user/employee hợp lệ, không lỗi 500.

Envelope lỗi batch chỉ có tối đa 20 `{index,task_id,code}` sau khi kiểm mọi ID thuộc project có quyền. Index theo thứ tự request gốc, dù hash sắp theo task_id. Có ID ngoài quyền thì trả 404 chung, không lỗi chi tiết làm lộ sự tồn tại. DTO/log không chứa raw before/proposed, SQL, note, email hoặc dữ liệu riêng tư. Hủy request trước commit không ghi ERROR; SQL57014, connection, deadlock và timeout vẫn map đúng 503 hoặc500. Commit chưa xác nhận trả 503 COMMIT_OUTCOME_UNKNOWN qua kiểu lỗi riêng; không tự retry transaction.

## 6. Down/up và consumer

Down chỉ dùng DB case có thể bỏ sau test. Từ chối nếu có assignment, key MAS/notification TASK, history project Start của MAS, project IN_PROGRESS chưa rõ nguồn, dữ liệu recommendation/membership/worklogs hoặc dependency lạ. Không xóa record để đủ điều kiện down. Có thể giữ project PLANNING, task PENDING và PST history hợp lệ; khôi phục đúng schema 8/index/FK/enum/dropmembers mà không yêu cầu project rỗng. Khi lỗi giữa DDL, kiểm schema/dữ liệu đã rollback và metadata dirty riêng theo driver. Down không thay backup.

Seed/localdev nâng head 9 qua runner và giữ fixture lịch sử head 8. Demo cần Giám đốc/PM/PTCM, hai nhân viên, người kiêm PM=PTCM, HR/Admin/limited; official đáp ứng hoặc thiếu kỹ năng, nhiều trang và 21 task để kiểm giới hạn 20. Dữ liệu assignment dựng sẵn chỉ phục vụ ca tổng hợp tải, không thay thao tác giao thật hoặc bằng chứng execution. Không dùng fallback `.env`/DATABASE_URL/Neon.

## 7. Ma trận cần kiểm khi triển khai

| Ca | Bất biến / tầng kiểm | Task |
| --- | --- | --- |
| MAS-DB01 | Nâng head 8 có dữ liệu PST/auth/OAP/PCA/MSK lên head 9; bảo toàn dữ liệu, kiểm FK/type/index/partial unique và head consumer | T02 |
| MAS-DB02 | Từ chối assignment/member/worklog/run legacy, drift hoặc dependency trước dirty; guard DDL phát hiện dòng chen sau preflight và giữ dữ liệu | T02 |
| MAS-DB03 | Down/up với PST pending hợp lệ; từ chối down khi có MAS/Start; kiểm lỗi giữa DDL và metadata dirty | T02 |
| MAS-DB04 | Directory/context/ứng viên: nullable, quyền và projection đúng mục đích; tìm literal, trang rỗng, count cùng snapshot và years lịch sử | T03 |
| MAS-DB05 | Preview nhiều task cùng người hoặc nhiều project, official có/chưa có; chỉ đọc, không bảng tải hoặc ngưỡng 80 giờ/score | T03 |
| MAS-DB06 | Batch 1/20/21, task trùng/khác project và ngoại lệ mandatory; lỗi mọi bước ghi rollback cả đợt; result/history/thông báo đúng user nhận | T04 |
| MAS-DB07 | Cùng key đồng thời, replay, khác payload, hết hạn; khác key cùng task, tra kết quả khi confirm đang chạy và commit chưa rõ | T04 |
| MAS-DB08 | Hai connection/barrier với adapter thật: confirm cùng người xuyên project, confirm với PST edit/appoint và MSK approve; không deadlock/ghi đè | T04 |
| MAS-DB09 | PM Start kiểm quyền/race/history nguyên tử; my-tasks chính chủ và thu hồi quyền/PLANNING; thông báo hỗn hợp, read lặp và dữ liệu riêng tư | T04/T05 |
| MAS-DB10 | 10 method/path HTTP+PG: auth/CSRF/Origin, body 65536/65537 không Content-Length, query strict, DTO/no-store/không Set-Cookie, timeout và commit chưa rõ | T06 |
| MAS-DB11 | Browser tra cứu, nháp 20 qua trang, preview, xác nhận, thông báo, PM Start, own-read; quyền/limited/stale, mất phản hồi, reload/Back, focus/màn 375 px | T07/T08/T09 |
| MAS-DB12 | Regression 58 operation cũ và 10 MAS; Swagger chỉ công bố phần đã nối, kích hoạt sự kiện PCA đúng thời điểm; cleanup/FR/demo 17/12 | T10 |

Race dùng hai connection thật với barrier hoặc observer xác định, không sleep ngẫu nhiên. Bằng chứng đọc nguồn, mock/unit và runtime phải ghi đúng loại; lỗi mạng/DB được gây có kiểm soát không chứng minh mọi tình huống outage vật lý.

## 8. Cổng kiểm

Thiết kế: lệnh `check-feature-plan` và các test tool/contract tại [tickets mục 4](backend-manual-assignment-tickets.md#4-cổng-kiểm-theo-phạm-vi). Không thực thi SQL trong đợt này.

Khi được giao triển khai, chạy Go vet/test/build, xác minh runner PG18 rồi chạy integration tuần tự trên migrations/repository/transport/cmdserver; bổ sung package mới nếu có. Frontend chạy `pnpm check` và browser với backend/PG thật theo lượt riêng. Ownership/cleanup theo [runbook PG](../../scripts/authdb/README.md). File/lệnh thực chạy, nguồn, kết quả và phần chưa kiểm được ghi theo feature, tránh chép lại ở nhiều README.

Giới hạn 64 KiB áp cho toàn payload UTF-8, độc lập với 20 dòng và 2000 ký tự mỗi lý do. UI đo serialized bytes trước khi gửi. Nếu vượt, người dùng rút ngắn lý do hoặc giảm số task; hệ thống không cắt nội dung hay tự chia batch. Kiểm 65536/65537 byte, kể cả 20 lý do Unicode đều hợp lệ riêng nhưng tổng vượt giới hạn.

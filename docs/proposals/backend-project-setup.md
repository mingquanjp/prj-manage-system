# Thiết lập dự án và đặc tả công việc — D04

> **Vai trò tài liệu:** thiết kế PST và snapshot đầu vào ngày 05/12/2026. Kết quả triển khai tiếp nối, flow báo cáo và FR coverage xem [bàn giao DATN-70](../api/auth-runbook.md#12-datn-70--pst-t08--demo-thiết-lập-dự-án-ngày-10122026) và [ma trận PST](../../scripts/authdb/evidence/pst.md#datn-70--pst-t08--bàn-giao-thiết-lập-dự-án-ngày-1012). Snapshot planned tại T01 không thay trạng thái canonical hiện hành.

Ngày 05/12/2026. Bộ thiết kế cho mốc báo cáo **10/12/2026**, mã nguồn **PST** (Project Setup and Tasks). Nền thiết kế ban đầu là `main 64d4bb6` sau PR #80, migration head repo `000007`. Bộ nguồn đã merge tại PR #81; Jira gồm Epic DATN-62 và task DATN-63–70. [Bàn giao DATN-63](#bàn-giao-datn-63--pst-t01) ghi phiên bản đối chiếu và đầu vào triển khai. Thiết kế ban đầu giữ snapshot planned tại DATN-63; DATN-67 nối đủ 13 API vào HTTP/PostgreSQL, với [bằng chứng và đầu vào UI](../../scripts/authdb/evidence/pst.md#datn-67--pst-t05--13-api-thiết-lập-dự-án). Prototype dự án không phải bằng chứng backend hoặc browser server.

## 1. Nguồn và hiện trạng

Đọc [delivery-plan](../ai/delivery-plan.md), [FR](../product/functional-requirements.md) FR-029/031/032/037–040, [workflow dự án](../../.claude/docs/project_task_assignment_workflow.md) UC001–002, [quyền](../../.claude/docs/roles_permissions.md) mục 1–2/R06, [trạng thái](../../.claude/docs/domain_rules.md), [kiến trúc](../../.claude/docs/architecture.md), [bảo mật](../../.claude/docs/security.md), [dictionary lõi](../design/database-step5a-core-dictionary-2026-10-14.md) mục 2–5/9–10 và [mapping](../design/database-step5c-migration-map-2026-10-14.md). [Screen contracts](../design/figma-make/screen-contracts.md) UI-10/11 và [web README](../../web/README.md) giữ visual hiện có.

Auth/OAP/PCA/MSK đã có service, API và UI server. Ở nền thiết kế ban đầu, D04 có bảng legacy trong migration 000001 và màn mô phỏng ở `web/src/features/projects`, chưa có use case/route/adapter server dự án. Không đưa dữ liệu dự án từ demo store vào server. [Canonical HTTP](../api/project-setup.openapi.json), [SQL/test plan](backend-project-setup-sql-plan.md), [tickets](backend-project-setup-tickets.md) là ba đầu ra triển khai của proposal này.

## 2. Luồng và kết quả bàn giao

Giám đốc tạo dự án và chọn PM → PM mở dự án, chỉ định PTCM → PTCM tạo nhóm công việc → tạo task kèm yêu cầu kỹ năng → sửa đặc tả trước lần phân công đầu → tải lại và đổi vai để chứng minh dữ liệu/quyền hiện hành. Nhóm công việc là gói công việc/module, không là nhóm nhân sự.

Dừng ở **PENDING_ASSIGNMENT — Chờ phân công**. Ngày 17/12 mới nối phân công thủ công và PM bắt đầu triển khai khi có ít nhất một task ASSIGNED. Không seed assignment để nhận luồng Start đã đạt ngày 10/12. Phân công, execution/effort/nghiệm thu, thay PM, vòng đời dự án, gia hạn task, làm rõ sau phân công, xóa dự án/task, roster, engine/điểm/hạng, tệp/CV và notification mới không thuộc đợt này.

## 3. Lựa chọn đã xác nhận và ranh giới thiết kế

| ID | Quyết định / nguồn xác nhận |
|---|---|
| PST-A01 | Quân đồng ý ngày 05/12: mốc 10/12 dừng ở task Chờ phân công; Start chuyển cùng luồng phân công ngày 17/12. |
| PST-A02 | Quân đồng ý ngày 05/12: `/projects`, `/projects/{id}`; cấu trúc và task nằm trong workspace, giữ đích login/cổng đổi mật khẩu hiện hành. |
| PST-A03 | Quân đồng ý ngày 05/12: weight **số nguyên 1–5**, thể hiện mức quan trọng do PTCM đặt. Không đồng nghĩa công thức/chuẩn hóa/PerfScore đã được chọn; không round/clamp legacy. |
| PST-A04 | Quân xác nhận bổ sung ngày 05/12: Giám đốc xem danh sách/thông tin dự án để theo dõi; **trong workspace và API dự án của đợt này, nhóm/task/requirements chỉ PM hoặc PTCM của chính dự án**. Không mở execution/log/comment. Không thay quyền đọc projection căn cứ task được dẫn chiếu khi xét kỹ năng theo R06/FR-026; ngữ cảnh đó chưa nối ở đợt này. |
| PST-A05 | Chi tiết kỹ thuật trong phạm vi: 13 thao tác planned, body 64 KiB, pagination 20/max100, expected_before_values theo tài nguyên; không version/updated_at token, không Idempotency-Key trong đợt này. |

PST-A05 là thiết kế transport/transaction theo CR-002/O07/O08, không thay điều kiện nghiệp vụ đã duyệt. Tạo có mã duy nhất (project toàn hệ thống, task trong project; nhóm theo tên trong project); UI không tự gửi lại khi kết quả chưa rõ. Không mở endpoint retry hoặc tạo framework idempotency riêng. Hai tab tạo cùng định danh chỉ một lần thành công; không hứa replay trả kết quả lần đầu.

## 4. Quyền, dữ liệu đọc và URL

Phiên thường: user và employee ACTIVE, không must_change_password; quyền hiện hành từ DB. PM/PTCM là employee ID trên project, không role mới. ADMIN/HR không kế thừa DIRECTOR/PM/PTCM. Người tạo không mặc nhiên là PM/PTCM; PM được chọn mình làm PTCM. Vai trò tổ hợp là hợp các quyền hợp lệ, không mở quyền từ chức danh hoặc membership cũ.

| Nguồn | Được đọc | Được ghi trong đợt |
|---|---|---|
| DIRECTOR | Mọi project summary/detail thông tin dự án, PM/PTCM hiện hành và tiến độ tổng hợp | Tạo project kèm PM |
| PM hiện hành | Project đó, nhóm/task/requirements | Chỉ định/thay PTCM; không sửa cấu trúc nếu không kiêm PTCM |
| PTCM hiện hành | Project đó, nhóm/task/requirements | Tạo/sửa nhóm và task khi project PLANNING/IN_PROGRESS, task chưa từng được phân công |
| Phiên thường khác | `/projects` trả danh sách rỗng nếu không có trách nhiệm; không đọc item ngoài quyền | Không |

Danh sách project lọc quyền trước count và pagination. Giám đốc không có trách nhiệm vẫn mở `/projects/{id}` với phần thông tin, không gọi API nhóm/task rồi lộ cấu trúc. Summary/detail trả `permissions` do server dựng (appoint_technical_lead, read_structure, edit_structure; create_project ở collection); UI dùng để trình bày, mutation luôn kiểm lại. read_structure=(PM hoặc PTCM hiện hành); appoint_technical_lead=PM và project mở; edit_structure=PTCM và project mở. Frozen từng task kiểm riêng bằng spec_frozen. Không cấp thêm role hoặc thay `/auth/me` chỉ để menu dự án: mọi phiên thường có mục Dự án, list lọc theo quyền; limited luôn về `/change-password`. Không có project cho người chỉ được giao một task; màn công việc cá nhân thuộc đợt sau.

Quyền workspace/API dự án ở trên khác quyền đọc căn cứ khi xét kỹ năng: Giám đốc có thể đọc projection của task được dẫn chiếu theo R06/FR-026 sau khi luồng đó được triển khai, không dùng quyền này để mở cấu trúc dự án. Đợt PST không thêm endpoint hoặc UI căn cứ đó.

Picker PM chỉ DIRECTOR; picker PTCM chỉ PM của project. Cả hai dùng DTO nghề nghiệp tối thiểu: employee_id/code/fullname, tên vị trí/phòng/cấp bậc hiện hành, user/employee hợp lệ. Không email/phone/address/role list/CV hoặc workload giả. PTCM picker dùng guard của schema hiện có được mô tả tại mục5.1; kiểm lại dưới khóa lúc lưu. Bảo vệ đầu ra cũ phải được nối tiếp khi có adapter execution thật. Không chặn người chỉ vì có role ADMIN/HR/DIRECTOR hoặc thiếu địa chỉ; không tự chấm chuyên môn hay chọn người. Không mở tra cứu nhân sự toàn diện FR-042 trong đợt này.

URL list dùng `q`, `status`, `page`, `page_size`. Workspace dùng query `view=overview|structure`, `task_id`, `group_id`, `q`, `page`, `page_size`; chỉ ID/filter, không nháp/PII. `view=structure` và `task_id` phải qua GET đúng quyền; đóng chi tiết giữ filter/page. Không có route task độc lập, không thay home sau login. TaskDetail.project_id phải khớp project trên URL trước hiển thị hoặc dựng form, kể cả người dùng có quyền ở cả hai dự án; mismatch bỏ response, không mutation hoặc tự chuyển project. Group filter cũng phải thuộc project. Browser Back/logout/đổi người phải xóa dữ liệu không còn quyền.

## 5. Input và hành vi lưu

### 5.1. Dự án và trách nhiệm

Project create nhận project_code/name, pm_employee_id, start_date/planned_end_date, priority, description/note optional. Mã 1–30, tên 1–150 code point sau Go TrimSpace; mã unique **phân biệt hoa/thường**, không tự viết hoa/bỏ dấu/NFC. Mô tả/ghi chú mới tối đa 5000 code point, trắng về null. Ngày ISO thực YYYY-MM-DD, start≤end, không bắt ngày phải ở tương lai. Priority LOW/MEDIUM/HIGH/URGENT bắt buộc; không lấy default DB thay input. PM có user liên kết ACTIVE, employee ACTIVE, không cờ đổi mật khẩu; không cần role PM hoặc chức danh đặc biệt. Tạo PLANNING, technical_lead NULL, sao cặp ngày đầu vào thành ngày gốc; project và history khởi tạo cùng transaction.

PATCH project chỉ nhận `expected_before_values.technical_lead_employee_id` (nullable) và `changes.technical_lead_employee_id` (ID bắt buộc). PM hiện hành chỉ được chỉ định/thay PTCM khi project PLANNING/IN_PROGRESS, kiểm lại trạng thái dưới khóa kể cả no-op; COMPLETED/CLOSED/CANCELLED bị từ chối. Không có action bỏ trống trong đợt này. Không nhận PM/status/ngày/mã/tên qua PATCH. So đúng before đã đọc; không thay người khi dữ liệu nền cũ. No-op trả 200, không audit. Head 000007 chưa có task_submissions hay ended_at trên assignments. Đợt này không tạo các bảng/cột scaffold đó: người được chọn bị chặn nếu đang là current_assignee của task mở hoặc có bất kỳ assignment lịch sử trong dự án (dữ liệu chưa được migration/phân loại đầy đủ), trả RESPONSIBILITY_CONFLICT. Đây là guard an toàn cho đường trước phân công, không là quy tắc cấm vĩnh viễn người từng đóng góp làm PTCM. Khi nối phân công/execution, phải thay guard thô này bằng kiểm lượt giao/đầu ra cũ thật rồi chạy lại FR-031; chưa nhận đủ phần đầu ra cũ từ fixture task. Kể cả PM tự chọn vẫn kiểm. Không tự thu hồi assignment hoặc đổi actor lịch sử.

### 5.2. Nhóm công việc

Tên 1–150 sau trim, unique phân biệt hoa/thường trong project; description optional tối đa 5000, trắng về null. Create nhóm trống hợp lệ; update nhận đủ before và changes cho name/description, giữ ID/project. No-op200 không audit; stale409. Không delete/group parent/membership. Đổi nhóm task chỉ trong project và trong form đặc tả trước phân công; chuyển nhóm sau phân công theo FR-037 còn tiếp nối, không mở lách frozen spec.

### 5.3. Task và requirements

Task create bắt buộc name 1–150, task_group_id cùng project, description có nội dung/đầu ra và acceptance_criteria riêng (mỗi trường 1–2000 sau trim), estimate_hours chuỗi decimal dương tối đa 2 chữ số lẻ trong NUMERIC(10,2), priority; requirements 1–50 dòng (giới hạn request), mỗi skill chỉ một lần, required_level bốn mức MSK, weight integer 1–5, is_mandatory boolean tường minh. Không dùng Number/toFixed/float để làm hợp lệ estimate; canonical response luôn 2 chữ số lẻ. Giới hạn 2000 ký tự mỗi trường và 50 requirements để payload chuẩn do UI sinh (JSON.stringify, UTF-8) với toàn bộ before + changes nằm trong 64 KiB; test Unicode và ký tự escape cả create lẫn PATCH. Client dùng escaping/whitespace làm phình JSON vẫn có thể nhận 413 theo raw body cap, không thêm cơ chế xử lý riêng. Một task không ép tất cả skill mandatory hoặc tổng weight=1/100. Skill/category phải tồn tại; label đổi không làm đổi identity skill. UI nói weight là mức quan trọng, không phải điểm nhân viên hoặc kết quả gợi ý.

**Mã tự động — quyết định tiếp nối 17/12/2026:** backend cấp `task_code` theo `<project_code>-<số thứ tự trong dự án>`, ví dụ `PORTAL-12`. Người dùng không nhập hoặc sửa mã. `task_id` tiếp tục là khóa liên kết/API; mã hiển thị tách khỏi tên công việc. Mã hiện có giữ nguyên. Mỗi dự án lưu số tiếp theo; khởi tạo sau hậu tố số lớn nhất của mã cũ khớp chính xác tiền tố dự án và số decimal dương không có zero đầu, trong miền int32; không đổi mã khác định dạng. Cấp số cùng transaction tạo task dưới khóa dự án, không tái dùng sau xóa và không đòi dãy liền mạch. Giới hạn hậu tố 1–2147483647; mã trả về tối đa 41 code point để chứa mã dự án 30 ký tự. Hết số dừng rõ ràng, không đổi mã cũ để tiếp tục. Tìm kiếm dùng mã hoặc tên.

Create nhận cặp planned_start_date/planned_end_date cùng null hoặc đủ cặp, start≤end và trong kế hoạch project. Server lưu cặp gốc khi có; không sửa date qua PATCH đặc tả. Sau tạo, UI hiển thị ngày chỉ đọc; đặt ngày lần đầu/gia hạn có lý do thuộc FR-040 tiếp nối. Không chặn tạo vì chưa có ngày task; không suy estimate từ khoảng ngày.

PATCH task là một lần lưu **toàn bộ đặc tả**: expected_before_values và changes đều đầy đủ task_group_id/name/description/acceptance_criteria/estimate_hours/priority/requirements. Mã không thuộc payload tạo hoặc sửa; task_code do server trả và không đổi khi sửa đặc tả. Đối chiếu giá trị đã đọc (requirements theo skill_id, không theo thứ tự mảng), recheck task PENDING_ASSIGNMENT, first_assigned_at NULL và không có lịch sử assignment. Có lịch sử giao rồi thu hồi vẫn 409 SPEC_FROZEN. Không PATCH dates/status/current_assignee/first_assigned_at/project_id/actor. Giữ ID các requirement cùng skill; thêm/xóa skill trong tập hợp cùng transaction, không xóa/reinsert tùy tiện làm đổi ID đã giữ. Tạo task+requirements+history hoặc sửa task+requirements+audit cùng transaction; no-op200 không audit. Không PUT requirements riêng khiến người dùng phải lưu hai lần.

## 6. API, lỗi và orchestration

13 method/path trong canonical: GET/POST projects; GET/PATCH project item; hai GET picker; GET/POST task-groups; PATCH group item; GET/POST tasks; GET/PATCH task item. Route kỹ năng MSK dùng picker có sẵn, không nhân bản catalog. Handler parse/validate→service/port, repository SQL tường minh; không query DB trong handler hoặc import HTTP/pgx từ service. Tách trách nhiệm project setup và task structure khi cần, không xây framework CRUD hay scorer giả.

GET cho phép query đã kê trong spec, cấm trùng/khóa lạ; page 1/size 20/max 100, ID 1..MaxInt32. q trim tối đa 150 code point, trắng là không lọc; tìm không phân biệt hoa/thường và coi `%/_` là ký tự thường. Trường tìm: project_code/project_name, employee_code/fullname cho picker, group_name, task_code/task_name; sort ID tăng. Tìm không phân biệt hoa/thường không đổi quy tắc unique code/tên nhóm. Status enum hiện hành, không chỉ PLANNING dù writer đợt này chỉ tạo PLANNING. Count/items/roles/responsibility cùng REPEATABLE READ snapshot; page rỗng vẫn total đúng. Detail dùng explicit projection; không raw JSONB/audit. List không trả description/note/ngày gốc, các field này chỉ ở detail. Progress trả done_or_closed/total_effective và percent nullable: total0→null, hiển thị Chưa có dữ liệu; chỉ là số đếm, không trả task cho Director.

Mutation Origin/CSRF theo auth, Content-Type application/json, strict JSON/UTF-8/NUL/duplicate key/unknown field và **65536 byte thực đọc**, không chỉ Content-Length. Giữ auth/OAP/catalog 8192. Mọi response no-store, không Set-Cookie nghiệp vụ. Không thêm dependency, chuẩn cookie hoặc quyền server mới.

| Tình huống | HTTP / code |
|---|---|
| Sai shape/value/query/body JSON | 400 VALIDATION_ERROR; envelope code/message hiện hữu, frontend chỉ lỗi trường từ validation local |
| Phiên/limited | 401 UNAUTHENTICATED / 403 PASSWORD_CHANGE_REQUIRED |
| Không role cho collection create/picker hoặc không quyền thao tác trên item đã được đọc | 403 FORBIDDEN |
| Item không tồn tại hoặc không có quyền đọc tương ứng | 404 NOT_FOUND |
| Origin/CSRF | 403 FORBIDDEN (reuse lỗi Origin/CSRF hiện hành) |
| Trùng mã dự án/tên nhóm | 409 PROJECT_CODE_CONFLICT / GROUP_NAME_CONFLICT |
| Before cũ, project đóng, spec đóng băng, người không còn hợp lệ | 409 STALE_DATA / PROJECT_NOT_EDITABLE / SPEC_FROZEN / RESPONSIBILITY_CONFLICT / TARGET_INELIGIBLE |
| Group/skill biến mất hoặc khác project lúc lưu | 409 REFERENCE_CONFLICT |
| Body/media | 413 PAYLOAD_TOO_LARGE / 415 UNSUPPORTED_MEDIA_TYPE |
| DB unavailable/timeout; commit chưa xác nhận | 503 SERVICE_UNAVAILABLE / 503 COMMIT_OUTCOME_UNKNOWN |
| Lỗi lưu không phân loại được | 500 INTERNAL_ERROR |

Không trả pgx/SQL/raw before trong lỗi. Middleware kiểm phiên/business gate, role toàn hệ thống nếu operation yêu cầu và Origin/CSRF; transport parse/validate ID, query và body rồi gọi service. Service/repository kiểm quyền tài nguyên trong snapshot hoặc dưới khóa trước khi so before/state/FK và ghi/commit. Input sai định dạng có thể trả400 trước khi xác định scope tài nguyên; không thêm query quyền trong handler hoặc preflight riêng chỉ để đổi thứ tự lỗi. Commit unknown là typed outcome; không tự retry hoặc trả success dựa trên việc đã gọi Commit. UI xóa cache/detail/draft theo tài nguyên ngay khi GET404, abort và bỏ phản hồi cũ, kể cả /auth/me trả 503. ProjectInfo trả 200 nhưng read_structure=false cũng xóa cấu trúc/nháp; quyền ghi mất nhưng vẫn được đọc chỉ giữ read sau GET mới. Client abort trước commit không thành ERROR nội bộ giả; timeout server/DB và unknown commit vẫn phân loại riêng theo conventions hiện có.

## 7. Transaction, migration và lịch sử

[SQL plan](backend-project-setup-sql-plan.md) là nguồn chi tiết giao thức/guard/races. Snapshot participants, khóa users tăng ID→employees tăng ID→project→catalog categories/skills tăng ID→groups→tasks→requirements; sau khóa project phải recheck PM/PTCM trước thao tác. Trách nhiệm đã đổi sau snapshot thì từ chối typed conflict, không mở vòng lấy thêm user lock ngược thứ tự. Catalog dùng KEY SHARE, phối hợp writer MSK delete; thay PTCM cùng project và task write serialize bằng project lock. Reads cùng snapshot không giữ transaction lúc người dùng nhập.

Migration mới dự kiến 000008, kiểm lại head/owner/drift trước code, không sửa000001–7. Đường tự động chỉ khi **toàn bộ dữ liệu legacy D04 liên quan rỗng**, không xóa để làm xanh. Nếu có project/task/member/assignment/history/căn cứ thực hiện, dừng và review mapping riêng: không suy PTCM từ PM, ngày gốc từ ngày hiện hành, criteria từ mô tả, assignment từ member hoặc round weight. Users/auth/OAP/PCA/MSK phải giữ nguyên. Không ép hoàn tất thiết kế toàn D04 hay xóa bảng tương lai chỉ để có migration nhỏ.

Tạo project cần project_status_history mới, actor user_id; task_status_history đổi actor legacy employee_id qua employees.user_id chỉ trên đường rỗng đã guard. Lịch sử trạng thái là nguồn tạo project/task, không chép lại audit cùng sự kiện. Chỉ định PTCM, tạo/sửa group và sửa spec append audit_events allowlist trước/sau và actor trong cùng transaction, không cung cấp audit-read endpoint/UI giả. Thay đổi group/task không lưu mật khẩu/địa chỉ/email vào audit. Down chỉ DBcase hy sinh và rỗng theo guard; lỗi DDL rollback schema/data, dirty metadata kiểm riêng theo driver, không force version.

## 8. Kiểm chứng và FR coverage

PST-DB01–12 trong SQL plan cùng route inventory/adapter/browser; không cộng số unit tests thành E2E. Browser PG thật phải kiểm Giám đốc→PM→PTCM, PM tự kiêm, người ngoài/Admin/HR, hai tab stale, closed/frozen fixture, no-op/rollback, mất quyền→/auth/me trả 503, response unknown→GET, reload/logout/Back và 375 px/focus. Empty schema/legacy refusal, races dùng hai connection/barrier, không sleep ngẫu nhiên. Catalog delete–task create/update dùng hai adapter thật, không gọi writer giả là bằng chứng catalog adapter. Phần assignment đối ứng chưa có adapter sẽ ghi giới hạn, kiểm lại tại đợt 17/12.

| FR | Mục tiêu đợt / phần chưa nghiệm thu |
|---|---|
| FR-029 | Toàn AC tạo dự án kèm PM; chỉ nhận đạt sau UI/HTTP/PG và bàn giao |
| FR-031 | Partial: chỉ định/thay PTCM trước phân công; guard legacy có assignment từ chối; kiểm lượt giao/đầu ra cũ và race assignment thật còn tiếp nối |
| FR-032 | Partial: thông tin/nhóm/task/tiến độ theo quyền, chưa có luồng execution/đóng/hủy thật |
| FR-037 | Partial: tạo/sửa nhóm và chuyển task trước giao; chuyển nhóm sau giao tiếp nối |
| FR-038 | Tạo task/requirements/mốc gốc theo contract, weight 1–5 không là scorer |
| FR-039 | Partial: sửa trước giao/frozen guard; làm rõ sau phân công O06 chưa mở |
| FR-030/033–036/040–041, FR-042–057 | Không nghiệm thu từ đợt setup này |
| FR-059/060 | Giữ regression thông báo hồ sơ/kỹ năng; không thêm notification sự kiện setup |

Lịch 15–20 giờ/tuần dành khoảng 25% Quân đọc/review/thử/demo; chưa có số đo để cam kết cả 8 đầu ra trong số giờ này. Ngày 05–06 thiết kế/review;06–08 triển khai theo phụ thuộc;09 kiểm/retest/tập demo;10 báo cáo phần thực đạt. Nếu migration hoặc quyền chậm, ưu tiên tạo dự án→PTCM→một nhóm/task đã kiểm; ghi sửa đặc tả/ca lỗi còn thiếu, không bỏ guard hay fake API để giữ lịch.

## 9. WBS và triển khai song song

| WBS | Mã nguồn | Jira | Đầu ra | Consumer |
|---|---|---|---|---|
| PST-01 | PST-T01 | [DATN-63](https://datn-mingquanjp.atlassian.net/browse/DATN-63) | Bàn giao bộ thiết kế đã chuẩn bị | PST-02 |
| PST-02 | PST-T02 | [DATN-64](https://datn-mingquanjp.atlassian.net/browse/DATN-64) | Migration/fixture/guard legacy | PST-03, PST-04 |
| PST-03 | PST-T03 | [DATN-65](https://datn-mingquanjp.atlassian.net/browse/DATN-65) | Use cases dự án, picker, quyền đọc và trách nhiệm | PST-05 |
| PST-04 | PST-T04 | [DATN-66](https://datn-mingquanjp.atlassian.net/browse/DATN-66) | Use cases nhóm/task/requirements và catalog races | PST-05 |
| PST-05 | PST-T05 | [DATN-67](https://datn-mingquanjp.atlassian.net/browse/DATN-67) | 13 API, composition và Swagger dev | PST-06, PST-07 |
| PST-06 | PST-T06 | [DATN-68](https://datn-mingquanjp.atlassian.net/browse/DATN-68) | UI Giám đốc tạo, PM chỉ định, list/detail dự án | PST-08 |
| PST-07 | PST-T07 | [DATN-69](https://datn-mingquanjp.atlassian.net/browse/DATN-69) | UI PTCM nhóm/task/requirements trước phân công | PST-08 |
| PST-08 | PST-T08 | [DATN-70](https://datn-mingquanjp.atlassian.net/browse/DATN-70) | E2E, FR coverage, runbook và demo 10/12 | Đợt phân công17/12 |

Sau T02 có thể chạy T03/T04 song song; sau T05 chạy T06/T07 song song, tối đa hai task. Mỗi task branch/worktree/PR riêng khi được giao; người điều phối giữ router/navigation/file chung, test PG/browser dùng lượt. T01 ghi nhận bàn giao thiết kế hiện có, không scaffold hoặc tính lại công sức này thành remaining. Mã PST giữ truy vết nguồn, mã DATN dùng khi triển khai/Git. Bảng mapping không xác nhận trạng thái Done hoặc số giờ trên Jira.

## 10. Bàn giao thiết kế

Quân chốt PST-A01–A04 trong chat ngày 05/12/2026. Bộ thiết kế đối chiếu `main 64d4bb6` (PR80 đã merge); T01 dùng lại đầu ra này, không tạo khung code hoặc tính lại công sức thiết kế. Các kiểm thiết kế/offline bên dưới ghi nhận bước chuẩn bị trước nhập Jira; kết quả Jira thật và snapshot Git nằm ở cuối mục này.

### Review và giới hạn

Đã tự đối chiếu nguồn và review độc lập proposal, API–SQL, UI–tickets. Các lượt đầu đã xử lý state gate, guard legacy, audit tạo nhóm, dọn dữ liệu ngoài quyền, task deep link đúng project và body của toàn bộ before + changes.

Lượt rà lại ngày05/12 đã sửa và được ba sub-agent kiểm lại: giới hạn quyền mới đúng ngữ cảnh workspace dự án, giữ R06/FR-026; picker nhóm tải đủ trang; liên kết lệnh kiểm từ từng ticket; schema estimate dương; trường tìm kiếm và thứ tự parse/kiểm quyền khớp kiến trúc. Sổ quyết định và DB proposal đã dẫn chốt weight hiện hành. Không còn finding P1/P2/P3 mở từ các lượt review này; review không chứng minh runtime hoặc bảo đảm không còn lỗi.

Nguồn đã đối chiếu trước nhập Jira ghi dưới đây, được giữ tại snapshot `0207f6130405f59b25160b11a6c79bd7cbe7ec0b`. Hash SHA-256 lấy12 ký tự đầu để nhận diện nội dung lịch sử, không là chứng nhận phê duyệt hoặc hash của các cập nhật bàn giao sau đó. Proposal tự chứa bảng này nên không chèn hash của chính nó; hash proposal lấy ở output checker tương ứng.

| File | Phạm vi đã review | SHA-256 (12 đầu) |
|---|---|---|
| `docs/api/project-setup.openapi.json` | 13 thao tác, DTO/security/lỗi/ví dụ | `6e895d4a4692` |
| `docs/proposals/backend-project-setup-sql-plan.md` | Mục1–8, guard/lock/race/test layers | `cec4a9f98a3d` |
| `docs/proposals/backend-project-setup-tickets.md` | 8 task/WBS, AC/Rank/phụ thuộc/lệnh kiểm | `0111f9e138f9` |
| `web/README.md` | Brief PST, thiết kế đã duyệt và reuse project UI | `2313059c1dc1` |
| `docs/product/functional-requirements.md` | FR029–040, CR001/002, O02/O07/O08 | `5a1c089102d9` |
| `.claude/docs/project_task_assignment_workflow.md` | UC001–002 và ranh giới các luồng tiếp nối | `d4bc871936b0` |
| `.claude/docs/roles_permissions.md` | Trách nhiệm theo project, R06, quyền hiện hành | `42d9fc89eae1` |
| `.claude/docs/domain_rules.md` | Trạng thái/đặc tả/frozen/weight | `20a1d9ad79b1` |
| `.claude/docs/api_design.md` | Quy ước và mục3; planned/implemented | `c58154425660` |
| `.claude/docs/architecture.md` | Chiều phụ thuộc, composition, transaction | `f374ab727d70` |
| `.claude/docs/security.md` | Phiên/CSRF, quyền theo ID, PII/body | `c1200897d12a` |
| `docs/design/database-step5a-core-dictionary-2026-10-14.md` | Mục2–5 và9–10 | `b2855584ec11` |
| `docs/design/database-step5c-migration-map-2026-10-14.md` | Mapping projects/groups/tasks/requirements và legacy | `6d2fe4f49706` |
| `docs/design/database-proposal-2026-10-14.md` | Mục8: miền weight đã chốt và công thức còn mở | `97d3a352f0b4` |
| `docs/design/database-review-decisions-2026-10-14.md` | Chốt hiện hành05/12 và ghi nhận weight cũ được thay đúng phần | `4e221eb68892` |
| `docs/design/figma-make/screen-contracts.md` | UI10/11, quyền và giới hạn mock | `cb3dccb44e49` |
| `docs/ai/delivery-plan.md` | Phạm vi10/12, tiếp nối17/12, song song/WIP | `f554eda1cb69` |

### Kiểm thực chạy ngày05/12/2026

Tại gốc worktree, Node hiện có trên macOS, không thêm dependency:

```sh
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Kết quả kiểm cấu trúc:13 operation planned,8 WBS/task,9 cạnh phụ thuộc; ref/link nội bộ hợp lệ. Bộ61 tests:59 PASS,0 FAIL,2 SKIP do thiếu parser Mermaid local (hai ca parser/PCA của công cụ cũ). PST không có Mermaid, nên phần parser không áp dụng cho bộ này; không nhận hai ca skip là pass. Harness560 nguồn đạt, diff không lỗi whitespace.

Đã kiểm tại chỗ bằng Node assert: inventory/security/no-store/DTO không PII, giới hạn sau trim, mẫu decimal loại0/scale sai và trường tìm của năm GET. So byte payload tổng hợp của cả sáu mutation bằng JSON.stringify UTF-8, đủ50 requirements và ID/code/name/text ở giới hạn: tạo project61.250 byte; PATCH nhóm61.906; tạo task29.698 và PATCH task59.334, đều dưới65.536. Client serialization phình lớn vẫn nhận413 theo raw cap. Đây là kiểm tĩnh, không HTTP/body test thật. Sáu ví dụ mutation đã review shape/enum/nullable/before, chưa validate toàn OpenAPI bằng validator chuyên dụng; không cài thêm gói để thay kết luận này.

Chưa chạy Go/PG/FE/browser hoặc migration D04, chưa xác minh DB legacy thực; PST-DB01–12 là ca giao cho implementation. Không Jira, commit/push/PR hoặc thông báo/mail mới. Bằng chứng kỹ năng/hồ sơ cũ chỉ dùng để xác định đầu vào đã có, không thay bằng chứng D04. Các phần FR Partial và đầu vào assignment/execution tại mục8 vẫn giữ nguyên.


### Importer Jira — chuẩn bị offline ngày 05/12/2026

[Importer PST](../../scripts/jira/pst_import.py) dùng lại engine/transport/ADF hiện có, đọc trực tiếp bộ ticket; không có manifest chỉnh tay hoặc dependency mới. Bộ nhập gồm 1 Epic, 8 Task, 8 WBS, 9 Blocks, Rank T01–T08 và journal riêng `.local/jira-pst/state.json`. [Hướng dẫn chạy và khôi phục](../../scripts/jira/README-pst.md) phân biệt offline, plan, apply và check; chưa có mã DATN mới hoặc kết quả online.

Đã rà lại mô tả cho người đọc từng issue: giải nghĩa PM/PTCM, viết rõ hành vi/quyền/đầu ra và dẫn mục lệnh kiểm. Giữ bốn mức kỹ năng tách biệt trọng số 1–5; ứng viên PM không phải có phiên đang đăng nhập. Review độc lập importer và nội dung/ADF đã kiểm lại các sửa đổi; không còn finding mở từ lượt này. Phạm vi nghiệp vụ, 13 operation và đồ thị phụ thuộc giữ nguyên.

Kiểm tại gốc worktree trên macOS với Python 3.9.6 và Node 24.15.0, không thêm dependency:

```sh
python3 scripts/jira/pst_import.py --mode plan --offline
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/jira -p 'test_*.py' -q
```

Kết quả: offline chuyển đủ chín description sang ADF; 96 tests Jira giả PASS, gồm 10 tests PST, source/Rank/Blocks, read-only, mất phản hồi, source-base và journal riêng. Bộ kiểm tĩnh ở trên đạt 59 PASS, 2 SKIP do parser Mermaid local chưa có; kiểm lại harness sau khi bổ sung importer đạt 15/15 tests và kiểm kê 563 nguồn. `git diff --check` đạt. Không gọi Jira, hỏi token hoặc tạo journal PST thật; chưa chạy Go/PG/FE/browser, stage/commit/push. Link GitHub theo commit chỉ dùng sau khi nguồn đã được bàn giao và xác minh mở được.

### Bàn giao Jira và nguồn Git ngày 05/12/2026

Đã chạy plan → apply → check trên site DATN thật bằng importer PST: Epic [DATN-62](https://datn-mingquanjp.atlassian.net/browse/DATN-62), PST-T01–T08 tương ứng DATN-63–70. CHECK đạt 9/9 issue, 9/9 Blocks, nội dung, parent, assignee, labels và Rank; không còn mutation pending. Không ghi status, priority, sprint hoặc số giờ; không có token trong nguồn hay báo cáo.

Snapshot nguồn nhập được giữ tại commit `0207f6130405f59b25160b11a6c79bd7cbe7ec0b`. Tài liệu bàn giao hiện tại có thêm ghi nhận này nên không dùng nó để ép journal cũ khớp hash mới. [Hướng dẫn PST](../../scripts/jira/README-pst.md#2-snapshot-đã-nhập-và-cách-check-lại) có lệnh check từ checkout snapshot; giữ journal gốc, không sửa fingerprint. Description trên Jira vẫn dùng đường dẫn repo theo cấu hình lúc nhập; chưa cập nhật sang link remote.

Đợt bàn giao chỉ gồm thiết kế và công cụ Jira. 13 API vẫn planned; chưa có migration hoặc bằng chứng runtime D04. Nguồn triển khai bắt đầu tại [DATN-63](https://datn-mingquanjp.atlassian.net/browse/DATN-63), sau đó DATN-64; các cặp song song là DATN-65/66 và DATN-68/69 khi đủ phụ thuộc.

### Bàn giao DATN-63 — PST-T01

**Nguồn triển khai:** bộ thiết kế đã merge ở [PR #81](https://github.com/mingquanjp/prj-manage-system/pull/81), commit `20da2c145d6af720ada18acf73753b196d524868`. Ngày 05/12/2026 đối chiếu lại với `main 010f4c181bcdcc19331de22ecc0fd9728718d47c`: proposal, canonical, SQL plan, tickets và brief UI không đổi giữa hai commit. Đợt DATN-63 chỉ cập nhật thông tin bàn giao và mapping tại mục9; quyết định PST-A01–A05, DTO, schema dự kiến và phạm vi FR tại mục8 giữ nguyên.

| Task tiếp nhận | Nguồn áp dụng và đầu vào |
|---|---|
| DATN-64 / T02 | [SQL mục1–2/6–8](backend-project-setup-sql-plan.md#1-preflight-và-đường-nâng-cấp): preflight, DDL/guard, down/up và PST-DB01–03. Phải xác minh PG18 test sở hữu, head/dirty/drift/dependency thực trước khi nâng. |
| DATN-65 / T03 | Proposal mục4–7; SQL mục3–5: quyền đọc, picker PM/PTCM và transaction trách nhiệm. Nhận schema/fixture đã kiểm từ T02. |
| DATN-66 / T04 | Proposal mục5.2–7; SQL mục3–5/7: nhóm/task/requirements, frozen spec và race catalog bằng hai adapter thật. Nhận schema/fixture từ T02. |
| DATN-67 / T05 | [Canonical 13 thao tác](../api/project-setup.openapi.json), proposal mục6 và các port/outcome T03/T04; chỉ công bố Swagger khi route đã triển khai. |
| DATN-68 / T06, DATN-69 / T07 | [Brief PST](../../web/HISTORY.md#brief-pst--thiết-lập-dự-án-và-đặc-tả-công-việc-1012), proposal mục4–6 và API T05; giữ URL/quyền và ranh giới trách nhiệm giao diện đã chốt. |
| DATN-70 / T08 | Proposal mục8; SQL mục7–8 và đầu ra T06/T07: tổng hợp PST-DB01–12, runbook/demo và FR coverage theo kết quả thực. |

**Đầu vào legacy còn phải kiểm tại DATN-64:** repo hiện có migration đến `000007`; đây không phải xác nhận head của DB. Kiểm đầy đủ các bảng/tham chiếu đa hình trong SQL mục1 và dependency thực; chỉ nâng tự động khi toàn miền D04 rỗng. Có dữ liệu, drift hoặc linkage/actor chưa rõ thì dừng trước dirty để review mapping; guard phải kiểm lại dưới khóa DDL. Không suy PTCM/ngày gốc/criteria/actor hoặc làm tròn weight từ dữ liệu cũ. Bảo toàn dữ liệu auth/OAP/PCA/MSK; down chỉ DB case hy sinh rỗng theo guard. T02 bàn giao kết quả từ chối có bảo toàn khi gặp legacy, không nhận đó là nâng cấp dữ liệu thành công.

Giới hạn trách nhiệm tiếp nối vẫn ở proposal mục5.1 và SQL mục4: guard task mở/assignment legacy chưa chứng minh toàn AC2 của FR-031. DATN-65 giữ guard này; đợt assignment/execution thay bằng kiểm lượt giao/đầu ra thật. FR-031/032/037/039 còn Partial theo mục8; bàn giao thiết kế chưa xác nhận FR nào đạt runtime.

Nguồn Jira đã nhập vẫn là snapshot `0207f6130405f59b25160b11a6c79bd7cbe7ec0b`; không apply lại từ tài liệu đang cập nhật hoặc sửa fingerprint của journal. Không truy cập Jira/DB trong DATN-63; các ghi nhận nhập và review cũ ở trên là bằng chứng tại thời điểm tương ứng.

**Kiểm tĩnh DATN-63 ngày 05/12/2026:** tại gốc repo trên macOS arm64, Node `24.15.0`, chạy bốn lệnh ở [tickets mục4 — Kiểm tĩnh](backend-project-setup-tickets.md#kiểm-tĩnh--mọi-task). Checker đạt 13 operation `planned`, 8 WBS/task và 9 cạnh phụ thuộc; bộ test đạt 59 PASS, 0 FAIL, 2 SKIP do thiếu parser Mermaid local. PST không có Mermaid; hai ca skip không được tính PASS. Harness kiểm kê 567 nguồn đạt; `git diff --check` đạt. Đây là kiểm cấu trúc/contract và nguồn, không chứng minh SQL/HTTP/PG/browser D04. Không chạy Go/FE runtime hoặc migration trong task tài liệu này.

Kiểm thêm bằng `python3 scripts/jira/pst_import.py --mode plan --offline` trên Python `3.9.6`: đọc đủ 1 Epic, 8 Task và 9 Blocks, chuyển description sang ADF; không gọi Jira hoặc ghi journal. Nội dung Epic, tám task và bảng Rank/Blocks giữ nguyên so với main; 17 hash lịch sử đã đối chiếu lại với snapshot nhập, không ghi đè bằng hash mới.

Đã tự review và có hai lượt sub-agent review độc lập: nghiệp vụ/contract và nguồn/bằng chứng/cách viết. Phần thiết kế không đổi dùng lại review trước; phần bàn giao mới đã rà lại, không còn finding cần sửa từ các lượt này. Kết luận chỉ áp dụng cho tài liệu thiết kế, không thay kiểm thử triển khai. Chưa commit/push hoặc chuyển Jira Done.

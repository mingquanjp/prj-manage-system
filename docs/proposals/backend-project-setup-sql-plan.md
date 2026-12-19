# SQL và kế hoạch kiểm PostgreSQL — thiết lập dự án, nhóm và task

Ngày 05/12/2026. Thiết kế theo [proposal PST](backend-project-setup.md) và [canonical HTTP](../api/project-setup.openapi.json); không là script SQL thực thi độc lập. Nền repo `64d4bb6`, head `000007`; T02 phải kiểm lại trước khi chọn migration mới, dự kiến `000008`. Không sửa migration 000001–000007. Đợt chuẩn bị không chạy DB.

## Cập nhật mã công việc — 17/12/2026

Migration `000010` giữ nguyên ID, mã và liên kết cũ; mở `tasks.task_code` lên VARCHAR(41), cập nhật CHECK độ dài, thêm `projects.next_task_number` BIGINT NOT NULL mặc định1 với giới hạn1–2147483648 (giá trị cuối là đã hết số). Counter khởi tạo sau hậu tố số lớn nhất của mã cũ khớp tiền tố dự án và số decimal dương không zero đầu, trong miền int32; các mã còn lại giữ nguyên. Backfill giữ timestamp cũ bằng cách tắt đúng trigger updated_at hiện hành dưới khóa độc quyền rồi bật lại trong cùng transaction. Không sửa migration1–9.

Writer khóa dự án theo giao thức hiện hành, cấp số và tăng counter cùng transaction task/requirements/history; lỗi ghi rollback toàn bộ. Hậu tố đã cấp không dùng lại sau xóa task. PATCH không đổi mã. Counter không đưa vào projection dự án hoặc API. Down chỉ khi có thể thu về schema cũ mà không cắt mã hoặc mất trạng thái cấp số; kiểm riêng metadata dirty theo driver. Kiểm PG bổ sung: nâng có dữ liệu cũ, prefix dài/Unicode, số có zero đầu, create đồng thời, rollback cấp số, mã cũ không đổi qua PATCH và từ chối client gửi task_code.

## 1. Preflight và đường nâng cấp

Dùng runner [authdb](../../scripts/authdb/README.md) xác minh PostgreSQL 18 test thuộc quyền sở hữu, owner/system-ID/head/dirty và drift qua metadata thực. Không dùng DATABASE_URL/.env/Neon thay thế; không chạy các suite DB song song. Nâng DB rỗng qua migrations lịch sử, không dựng thẳng schema đích. Fixture user_id khác employee_id và dữ liệu auth/OAP/PCA/MSK được giữ.

Đường nâng tự động chỉ hỗ trợ **D04 rỗng**. Kiểm các bảng đã có ở head7: projects, project_members, task_groups, tasks, task_requirements, assignments, task_status_history, task_comments, work_logs, recommendation_runs và recommendation_items. Không được tồn tại project_status_history trước up. Head7 **chưa có task_submissions**; nếu thấy bảng đó hoặc dependency khác dự kiến, dừng drift, không giả là bảng mặc định cần truy vấn. T02 inventory cột/constraint/index/FK/view/trigger/function chính xác từ migration và pg_catalog trước viết DDL. Kiểm cả tham chiếu đa hình D04 trong notification/audit/key, không chỉ FK. Không cấm dữ liệu PCA/MSK chỉ vì chúng có rows.

Preflight phải từ chối trước dirty nếu D04 có dữ liệu hoặc schema không khớp; guard lặp lại dưới khóa ngay trong DDL. Không TRUNCATE/DROP dữ liệu hoặc force version. Dữ liệu dự án cũ cần mapping được review riêng: PTCM, ngày gốc, group NULL/chéo project, cây/type, criteria, actual_hours/effort, actor/history và weight không nguyên 1–5. Không suy PTCM từ PM, ngày gốc từ ngày hiện hành, assignment từ member, criteria từ mô tả hoặc ROUND/CLAMP weight. Từ chối có bảo toàn là đầu ra của T02; không nhận đã nâng thành công đường legacy có project.

## 2. DDL tiến thêm và bảo toàn

Migration khóa các bảng đổi và dependencies theo thứ tự cố định trong cửa sổ riêng; không tuyên bố online migration. Guard rỗng/drift chạy lại trước DDL. Dùng transaction DDL, lock_timeout 5s/statement_timeout 30s theo nền. Lỗi giữa DDL rollback schema/data; metadata dirty kiểm riêng theo driver.

| Bảng / type | Thay đổi và hàng rào |
|---|---|
| projects | Thêm technical_lead_employee_id nullable FK employees NO ACTION, note TEXT nullable; original_start_date/original_end_date DATE NOT NULL. Giữ ID/code/name/PM/status/priority và cặp ngày hiện hành. Không project.version hoặc created_by trùng history. |
| project_status_history | Bảng mới: history_id, project_id FK NO ACTION, actor_id FK users NOT NULL, old_status nullable, new_status NOT NULL, occurred_at server, reason nullable. CHECK old NULL hoặc khác new; index(project_id, occurred_at, history_id). |
| task_groups | Giữ ID/name/description; thêm UQ(task_group_id, project_id) cho FK ghép. Project FK đổi CASCADE thành NO ACTION. UQ(project_id, group_name) phân biệt hoa/thường giữ nguyên. |
| tasks | Group NOT NULL, FK(task_group_id, project_id) tới group cùng project NO ACTION; project FK NO ACTION. Thêm acceptance_criteria NOT NULL, first_assigned_at/accepted_at nullable, cặp original dates nullable. Bỏ parent_task_id/task_type/actual_hours và index/constraint phụ thuộc chỉ sau guard rỗng/dependency. Giữ current_assignee_id là projection tương lai, không API ghi riêng. Không task.version/spec_version. |
| task_status | Tám trạng thái workflow, thêm PAUSED/CANCELLED bằng type replacement cùng transaction trên consumers đã inventory (tasks/task_status_history). Bỏ default/cast/constraint phụ thuộc rồi khôi phục. Không ADD VALUE rồi dùng enum chưa commit hoặc chia nửa schema commit. Consumer ngoài dự kiến phải dừng. |
| task_requirements | Weight SMALLINT NOT NULL CHECK 1..5, bỏ default; is_mandatory NOT NULL bỏ default; giữ UQ(task_id, skill_id). Task/skill FK NO ACTION. Không cast DECIMAL có phần lẻ: guard đã từ chối đường có dữ liệu. |
| task_status_history | Đường rỗng đổi changed_by_employee_id thành actor_id FK users NOT NULL, changed_at thành occurred_at, note thành reason; bỏ change_source sau kiểm consumer. Task FK NO ACTION; CHECK old NULL hoặc khác new; index(task_id, occurred_at, history_id). Không gán employee_id thành user_id theo cùng số. |
| project_members / bảng tương lai | Giữ cấu trúc khi không cần sửa; PST không đọc/ghi membership để cấp quyền. Không DROP bảng tương lai hoặc ép migration toàn 33 bảng. |

Tên/code mới trim Unicode White_Space giống Go; CHECK không trắng/padding và độ dài theo canonical. Dùng cách liệt kê whitespace đã có trong MSK, không ASCII btrim thay TrimSpace. Unique code và group name **case-sensitive**, không lower/NFC/bỏ dấu. T02 kiểm collation và fixtures tiếng Việt/khác hoa. Không thêm index lower làm đổi nghĩa unique.

Dates current/original của task đều cùng NULL hoặc đủ cặp, từng cặp start≤end; có original phải có current. Cặp current trong ngày project do transaction kiểm, không CHECK chéo bảng. Create chụp cặp gốc; đợt này không PATCH dates. Estimate NUMERIC(10,2)>0; validation trước cast để PostgreSQL không làm tròn input quá hai chữ số lẻ. Task description/criteria mới tối đa 2000 code point sau trim, requirements tối đa 50 để payload chuẩn do UI sinh (JSON.stringify, UTF-8) với toàn bộ before + changes nằm trong 64 KiB. Client dùng serialization phình lớn vẫn có thể nhận413; raw body cap luôn áp dụng. Requirement level dùng enum chính thức, weight integer 1–5, mandatory tường minh. Invariant ít nhất một requirement khi commit do transaction service/repository bảo vệ; không thêm trigger/framework tổng quát.

Index dự kiến: projects(technical_lead_employee_id), group/task theo project và ID, requirements(skill_id) nếu chưa có. Đối chiếu index hiện hữu để tránh trùng. Không gọi index tối ưu khi chưa EXPLAIN trên dữ liệu phù hợp.

## 3. Read models và snapshot

Read-only REPEATABLE READ: actor/current roles/linkage, responsibility, count/items trong cùng snapshot. Lọc quyền trước count/page, không join user_roles nhân dòng. Giám đốc đọc list/info mọi project, PM/PTCM đọc project của mình; người khác list rỗng và item404. Actor là user_id; trách nhiệm dùng employee_id, kiểm linkage thay vì đồng nhất ID.

ProjectPage có items/total/page/page_size/can_create_project. ProjectInfo có thông tin, PM/PTCM tóm tắt, permissions theo caller và progress. Progress: n=DONE/CLOSED, d=task không CANCELLED, percent=floor(100*n/d); d=0 trả null. Giám đốc không nhận task/requirement/raw audit qua số đếm này. Mô tả/note/ngày gốc là thông tin dự án; execution/log/comment ngoài phạm vi.

Picker PM chỉ Giám đốc; picker PTCM chỉ PM project mở. Chọn employee ACTIVE có user ACTIVE và không limited, trả nhận diện/công tác tối thiểu. Position/department/job level có thể null theo projection legacy; không dùng tên chức danh để suy quyền. Không role PM toàn hệ thống, không đọc HR full profile để lọc phía client. PTCM eligibility dùng guard tạm ở mục4, không query task_submissions chưa tồn tại.

GET groups/tasks/detail chỉ PM/PTCM đúng project; chỉ có quyền Giám đốc muốn xem cũng bị404. Đọc requirements sort skill_id; decimal canonical hai số lẻ; before giữ text/null đã trả, không normalize lại. Count/items/requirements cùng snapshot; q tìm literal không phân biệt hoa/thường trên các trường canonical bằng parameters bound, trắng là không lọc. Sort ID tăng, page rỗng vẫn total đúng. Group filter chéo project trả404. Frontend đối chiếu TaskDetail.project_id với URL project trước hiển thị/form; mismatch không mutation dù actor được đọc cả hai. Skill/category labels là tên hiện hành, không gọi là snapshot lịch sử.

## 4. Giao thức khóa và mutation

Giữ thứ tự auth/PCA/MSK users→employees. Row locks: **users tăng user_id → employees tăng employee_id → project → skill_categories tăng ID → skills tăng ID → task_groups tăng ID → tasks tăng ID → task_requirements tăng skill_id**. Catalog dùng KEY SHARE để phối hợp adapter delete MSK. Không giữ transaction khi người dùng nhập.

1. Snapshot actor và candidate nếu có cùng linkage/project ID trước khóa. Khóa users/employees theo ID tăng dần, recheck actor normal/current role. Candidate mất status/cờ/link trả TARGET_INELIGIBLE; actor mất quyền theo gate. Khi project pointer đổi sau snapshot, kiểm lại dưới project lock và từ chối, không lấy thêm user lock ngược thứ tự.
2. Create project khóa actor+PM, kiểm DIRECTOR/PM eligible, insert PLANNING/PTCM NULL/ngày gốc và initial status history actor user. Unique code là hàng rào cuối. Lỗi write/history rollback cả bộ.
3. Appoint PTCM khóa actor+candidate rồi project FOR UPDATE. Kiểm PM hiện hành và PLANNING/IN_PROGRESS **kể cả no-op**, before PTCM so bằng IS NOT DISTINCT FROM. Candidate hiện là current_assignee của task mở hoặc có bất kỳ assignment legacy trong project thì RESPONSIBILITY_CONFLICT. Head7 chưa đủ ended_at/submissions để chứng minh đóng góp cũ đã kết thúc: guard từ chối dữ liệu chưa phân loại, không là quy tắc cấm vĩnh viễn người từng đóng góp. Đợt phân công/execution phải thay guard bằng kiểm lượt giao/đầu ra thật và retest FR-031; chưa nhận guard này là toàn AC2. Không scaffold bảng tương lai. Cùng candidate no-op200 không audit, vẫn kiểm gate/eligibility. Thay pointer+audit cùng transaction, không đổi PM/assignment/history.
4. Group create/edit khóa actor→project, kiểm PTCM/state; edit khóa group và before đầy đủ. Giữ group ID/project; no-op không audit, tạo/sửa có audit cùng transaction. Rename không sửa task/assignment.
5. Task create/edit khóa actor→project. Project lock serialize cấu trúc và trách nhiệm cùng project. Sau lock đọc tập catalog/group/task cần khóa; union old/new categories/skills tăng ID KEY SHARE, groups tăng ID rồi task/requirements. Nếu catalog đổi nhóm giữa snapshot và khóa, đọc lại và trả REFERENCE_CONFLICT thay vì xin thêm lock ID thấp. Kiểm group cùng project/skills tồn tại, không trạng thái INACTIVE giả cho catalog.
6. Edit chỉ task PENDING_ASSIGNMENT, first_assigned_at NULL và NOT EXISTS assignments. So toàn bộ đặc tả trước: canonical decimal, requirements như tập skill_id/level/weight/mandatory; không label/task_req_id/thứ tự mảng. Before không trim, changes normalize một lần. No-op không audit. DELETE requirement bị bỏ/UPDATE dòng còn/INSERT dòng thêm, giữ task_req_id của skill còn lại. Create task+requirements+initial history; update spec+requirements+audit cùng transaction. Bất kỳ write lỗi đều rollback.

User/employee locks phối hợp writer role/status/HR hiện có; project lock bảo vệ pointer PM/PTCM. Writer assignment/start/dates tương lai phải cùng users→employees→project→catalog→group/task và kiểm đối ứng frozen/PTCM. Fixture có assignment chỉ chứng minh guard, không race với adapter assignment thật chưa có. Race catalog delete–task create/update dùng cả adapter MSK và PST thật, pool ít nhất hai connections và barrier/lock observer, không sleep ngẫu nhiên.

## 5. Stale, lỗi và lịch sử

Expected before là giá trị GET, không updated_at/version. Quyền đọc/ghi kiểm trước stale để không lộ dữ liệu ngoài quyền. Project đóng→PROJECT_NOT_EDITABLE; từng assignment→SPEC_FROZEN; unique/refs map typed theo canonical. Không phân loại mọi context cancellation thành INTERNAL_ERROR.

Mutation context10s và rollback cleanup5s theo app hiện có; không auto retry. Lỗi trước commit xác định rollback→500/503 đúng nguồn. Commit không xác nhận→typed unknown/503 COMMIT_OUTCOME_UNKNOWN, không success hoặc rollback giả. GET theo quyền/code/project để đối soát. Creates không key/replay; UI không tái POST hay đổi mã để né conflict. Unknown PATCH khóa lưu lại, chỉ mở nháp mới sau GET đối soát; không tự rebase nháp cũ.

Audit operation: PROJECT_TECHNICAL_LEAD_CHANGED, TASK_GROUP_CREATED, TASK_GROUP_UPDATED, TASK_SPEC_UPDATED; entity PROJECT/TASK_GROUP/TASK. Actor user, thời điểm server, before/after đúng trường tác động. Project/task create dùng status history, không audit trùng. Tạo group có audit vì không có created_by/state history. Không UI audit-read hoặc history giả. Log chỉ request_id/code/operation cần thiết; không raw body/SQL/PII/nội dung dự án. Client abort xác định trước commit không log ERROR; DB timeout và commit unknown vẫn phân loại riêng.

## 6. Down, fixture và regression

Down chỉ DB case hy sinh và toàn D04 rỗng, kể cả history/audit PST/tham chiếu đa hình. Guard trước DDL và dưới lock. Không xóa rows để down; không nhận down là backup. Khôi phục schema head7 đúng type/default/column/FK/index trên đường hợp lệ, không tuyên bố phục hồi dữ liệu đã tạo. Enum replacement cùng transaction trên consumer đã inventory; không chạm enum MSK. Fault DDL kiểm schema/data và dirty metadata riêng, không force version.

Fixture lịch sử giữ nguyên. Seed/localdev/consumer head mới dùng dữ liệu tổng hợp, đủ Director, chỉ là PM, chỉ là PTCM, PM=PTCM, employee, HR/Admin-only và limited. Không credential thật vào Git/Jira. Nếu cập nhật `pnpm dev` dùng ownership/cleanup hiện hữu, không test Go làm server dev. Harness opt-in chỉ thêm khi triển khai UI/E2E được giao.

## 7. Ma trận kiểm cần thực hiện

| Ca | Bằng chứng / bất biến | Task |
|---|---|---|
| PST-DB01 | Empty D04 upgrade qua lịch sử; constraints/type/FK/index, auth/OAP/PCA/MSK không đổi | T02 |
| PST-DB02 | UserID≠employeeID; legacy D04 có dữ liệu/dependency/drift từ chối trước dirty; chen dữ liệu sau preflight bị guard DDL, giữ nguyên | T02 |
| PST-DB03 | Down/up rỗng; down có dữ liệu/audit từ chối; fault DDL rollback và metadata dirty theo driver | T02 |
| PST-DB04 | Director create dự án kèm PM+history; unique race; actor/candidate status/role/link đổi; fault atomic | T03 |
| PST-DB05 | PM appoint/self/replacement, state gate/no-op/stale, guard candidate task mở/assignment legacy và audit rollback; chưa adapter assignment/submission thật | T03 |
| PST-DB06 | Group/task/requirements create/edit/no-op; Unicode/date/decimal/weight/mandatory/FK; giữ requirement ID, fault audit/history atomic | T04 |
| PST-DB07 | Hai tab stale; frozen/closed fixtures; PTCM mất quyền cạnh tranh write dưới project lock; không nhận fixture là race assignment thật | T04 |
| PST-DB08 | MSK catalog delete và PST task create/update bằng hai adapter thật, hai connection/barrier; không orphan/partial | T04 |
| PST-DB09 | Visibility/candidate/group/task count/items/progress cùng snapshot, page rỗng, q literal và projection không PII | T03/T04 |
| PST-DB10 | 13 HTTP+PG route, DTO/quyền/lỗi/no-store/không Set-Cookie, strict body 65536/65537 không Content-Length; giữ route cũ8 KiB | T05 |
| PST-DB11 | Browser Giám đốc→PM→PTCM/kiêm nhiệm→group/task/edit/reload; picker đủ trang với hơn20 nhóm và task ở nhóm ngoài trang đang xem; task_id chéo URL, GET404/capability mất, stale/frozen/unknown/phiên/Back/focus 375 px | T06/T07/T08 |
| PST-DB12 | Inventory 13 PST và 45 operation hiện hữu (5 auth +16 OAP +10 PCA +14 MSK; hai notification đã nằm trong PCA), không đếm trùng; Swagger, cleanup/runbook/FR limits và đầu vào17/12 | T08 |

Fault kiểm soát ghi rõ điểm chèn, khác outage thật. Static/unit/HTTP giả không thay PG/browser; không cộng số test thành số luồng E2E.

## 8. Lệnh kiểm và bàn giao

Khi triển khai được giao, tại gốc repo:

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Integration chỉ sau check xác nhận PG18 owned; bổ sung package thực nếu có test mới nằm ngoài nhóm trên. Suite tuần tự. Tại `web/`: `pnpm check` và browser với backend PG test thật; đọc [hướng dẫn UI](../ai/ui-testing.md), tuân quyền foreground/credential và điều phối lượt.

Kiểm bộ thiết kế từ gốc repo:

```sh
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Bàn giao runtime cần lệnh/thư mục/môi trường thực, kết quả từng ca và cleanup; chưa chạy thì không ghi PASS. FR-031/032/037/039 giữ Partial đúng giới hạn. Không nhận FR-042/phân công/engine từ setup.

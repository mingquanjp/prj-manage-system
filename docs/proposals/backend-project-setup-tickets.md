# Tickets — thiết lập dự án và đặc tả công việc D04

Ngày 05/12/2026. **1 Epic, 8 Task**; mã PST giữ truy vết nguồn. Đã nhập Epic DATN-62 và task DATN-63–70; [mapping WBS → Jira và bàn giao nguồn](backend-project-setup.md#9-wbs-và-triển-khai-song-song) nằm trong proposal. Phạm vi đã xác nhận: dự án→PTCM→nhóm/task/requirements, dừng Chờ phân công cho báo cáo 10/12. Snapshot nhập được giữ riêng theo [hướng dẫn PST](../../scripts/jira/README-pst.md#2-snapshot-đã-nhập-và-cách-check-lại); không nhập lại từ bản cập nhật hoặc ấn định estimate/remaining/actual từ bộ tài liệu này.

Nguồn: [proposal](backend-project-setup.md), [canonical](../api/project-setup.openapi.json), [SQL/test plan](backend-project-setup-sql-plan.md), [brief UI](../../web/README.md#brief-pst--thiết-lập-dự-án-và-đặc-tả-công-việc-1012), [FR](../product/functional-requirements.md), [workflow](../ai/workflow.md).

## 1. Epic

**Summary:** Thiết lập dự án, trách nhiệm và đặc tả công việc trên UI thật

**Mục tiêu:** Giám đốc tạo dự án và chọn quản lý dự án (PM); PM chỉ định người phụ trách chuyên môn (PTCM); PTCM tạo/sửa nhóm và task kèm yêu cầu kỹ năng trước phân công. Dữ liệu giữ qua reload, quyền dựa server, chưa tổ chức đội thực hiện hoặc phân công nhân viên trong đợt này.

**Tiêu chí bàn giao:** Luồng UI/API/PostgreSQL chạy lại được, có hướng dẫn và bảng đối chiếu yêu cầu chức năng. Giám đốc xem thông tin, cấu trúc chỉ PM/PTCM. Trọng số nguyên 1–5 là mức quan trọng, chưa chốt công thức gợi ý phân công. Vòng đời dự án, phân công, thực hiện công việc và kiểm tra đóng góp trước đây thuộc đợt tiếp theo.

## 2. Rank và phụ thuộc

Nhận việc từ trên xuống khi đủ đầu vào; Blocks là dependency bắt buộc. Mỗi task bao gồm kiểm thử, review và xử lý các vấn đề phát hiện; không tách ticket chỉ để review.

| Rank | Mã nguồn | WBS | Is blocked by | Blocks |
|---|---|---|---|---|
| 1 | PST-T01 | PST-01 | — | PST-T02 |
| 2 | PST-T02 | PST-02 | PST-T01 | PST-T03, PST-T04 |
| 3 | PST-T03 | PST-03 | PST-T02 | PST-T05 |
| 4 | PST-T04 | PST-04 | PST-T02 | PST-T05 |
| 5 | PST-T05 | PST-05 | PST-T03, PST-T04 | PST-T06, PST-T07 |
| 6 | PST-T06 | PST-06 | PST-T05 | PST-T08 |
| 7 | PST-T07 | PST-07 | PST-T05 | PST-T08 |
| 8 | PST-T08 | PST-08 | PST-T06, PST-T07 | — |

Sau T02: T03/T04 song song. Sau T05: T06/T07 song song. Tối đa hai task, mỗi task branch/worktree/PR riêng; người điều phối ghép router, navigation và workspace chung; kiểm PG/browser luân phiên. Agent triển khai; Quân đọc, thử và review. Bài Go tự viết chỉ giao khi đã thống nhất nội dung. Không tính lại công sức thiết kế đã làm vào phần còn lại.

## 3. Task

### [PST-T01] Bàn giao contract, SQL plan và brief thiết lập dự án

**Mục tiêu**

Bàn giao snapshot thiết kế đã chuẩn bị để các task triển khai cùng một nguồn.

**Đầu vào và điều kiện bắt đầu**

Proposal PST-A01–A05, canonical 13 thao tác, SQL/test plan và brief UI đã review; các quyết định của Quân ngày 05/12/2026.

**Phạm vi thực hiện**

1. Đối chiếu nguồn phiên bản và mapping 8 WBS→ticket; giữ URL /projects và /projects/{id}, trọng số nguyên 1–5, dừng PENDING_ASSIGNMENT.
2. Bàn giao giới hạn quyền Giám đốc/quản lý dự án (PM)/người phụ trách chuyên môn (PTCM) và guard legacy cho T02–T07. Phân biệt thiết kế đã duyệt với chức năng đã chạy và được kiểm thử.
3. Dùng lại kết quả kiểm tĩnh còn khớp nguồn; đây là bàn giao thiết kế hiện có, không tạo thêm khung code hoặc tính lại công sức thiết kế đã làm.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| Nguồn thống nhất | 13 thao tác ở trạng thái dự kiến (planned), tám WBS, URL và giới hạn FR khớp nhau. |
| Legacy chưa kiểm | T02 nhận danh sách preflight và điều kiện dừng; không xác nhận DB đã nâng. |

**Tiêu chí hoàn thành**

- [ ] Proposal/canonical/SQL/brief/tickets nhất quán, kiểm tĩnh đạt; nguồn phiên bản và task tiếp nhận rõ.
- [ ] Review độc lập đã có kết quả, các vấn đề phát hiện được xử lý; bàn giao giới hạn theo đúng tầng.

**Phụ thuộc và cách thực hiện**

- Is blocked by: —.
- Blocks: PST-T02.
- WBS: PST-01.

**Kiểm tra và bằng chứng**

Kiểm tĩnh theo [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi); dùng lại bằng chứng nếu nội dung nguồn không đổi. Task này chỉ kiểm thiết kế, không chạy DB hoặc triển khai chức năng.

**Đầu ra bàn giao**

Bộ thiết kế và nguồn cho T02–T08.

**Ngoài phạm vi**

Code nghiệp vụ hoặc khung code, DB/migration, Jira và thao tác Git tự động.

**Tham chiếu**

Proposal mục 1–10; SQL mục 1–8; canonical toàn bộ. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T01`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

### [PST-T02] Triển khai migration dự án, task và guard dữ liệu legacy

**Mục tiêu**

Cấp schema thật cho luồng trước phân công, giữ các luồng đăng nhập, tổ chức/tài khoản/hồ sơ và kỹ năng đang hoạt động.

**Đầu vào và điều kiện bắt đầu**

Snapshot T01 và runner PG18 hiện có. Head dự kiến 000007 phải kiểm lại; chỉ nâng tự động khi các bảng thuộc miền dự án chưa có dữ liệu.

**Phạm vi thực hiện**

1. Kiểm owner, phiên bản migration, schema drift, dirty và dependency trước khi đánh dấu dirty; kiểm lại các điều kiện dưới khóa trong DDL. Không sửa migration 000001–000007; nếu có dữ liệu D04 thì dừng mapping, không tự xóa/đoán.
2. Thêm người phụ trách chuyên môn (PTCM), ngày gốc và lịch sử dự án; khóa ngoại ghép của nhóm công việc; tiêu chí nghiệm thu, ngày gốc và dấu mốc khóa đặc tả task; requirement trọng số SMALLINT 1–5 và cờ bắt buộc tường minh, trạng thái task và người thực hiện trong lịch sử theo SQL plan.
3. Kiểm nâng DB có miền dự án rỗng nhưng đã có dữ liệu đăng nhập, tổ chức, hồ sơ và kỹ năng; bảo toàn ID, hash, liên kết, phiên và dữ liệu chính thức. Kiểm từ chối dữ liệu dự án cũ hoặc dependency lạ. Chạy down/up trên DB test dùng một lần; phân biệt rollback DDL với metadata dirty theo driver.
4. Cập nhật seed/localdev/consumer head mới; fixture lịch sử giữ nguyên. Chưa tạo bảng task_submissions hoặc code phân công; không áp migration lên Neon.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| D04 rỗng, user_id khác employee_id | Nâng đúng schema, giữ auth/OAP/PCA/MSK và actor linkage. |
| Có project/member/task/assignment hoặc drift | Từ chối trước dirty và dưới guard DDL, không mất dữ liệu hoặc force version. |
| Down có dữ liệu hoặc fault giữa DDL | Từ chối/rollback schema và dữ liệu; metadata dirty ghi theo kết quả thực. |

**Tiêu chí hoàn thành**

- [ ] PST-DB01–03 có PostgreSQL thật: constraints/FK/index/type, empty upgrade, legacy refusal, down/up/fault/dirty.
- [ ] Consumer head/fixture và regression auth/OAP/PCA/MSK đạt; có lệnh chạy/dọn và giới hạn rollback.
- [ ] Diff và các vấn đề review phát hiện được xử lý và kiểm lại, không nhận mapping legacy chưa thực hiện.

**Phụ thuộc và cách thực hiện**

- Is blocked by: PST-T01.
- Blocks: PST-T03, PST-T04.
- WBS: PST-02.

**Kiểm tra và bằng chứng**

Go + PG tuần tự + kiểm tĩnh theo [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi). So metadata và dữ liệu trước/sau; không thay migration test bằng schema dựng tay.

**Đầu ra bàn giao**

Migration/fixture/guard cho T03 và T04.

**Ngoài phạm vi**

Chuyển project legacy chưa có mapping; Neon/deploy, assignment/execution và nghiệp vụ HTTP/UI.

**Tham chiếu**

SQL mục 1–2/6, PST-DB01–03; proposal mục 7. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T02`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

### [PST-T03] Triển khai tạo, tra cứu dự án và chỉ định PTCM

**Mục tiêu**

Giám đốc tạo dự án nguyên tử, quản lý dự án (PM) chỉ định người phụ trách chuyên môn (PTCM) đúng quyền và dữ liệu nền.

**Đầu vào và điều kiện bắt đầu**

Schema/fixture T02, auth ports hiện có, projection và error codes canonical.

**Phạm vi thực hiện**

1. Viết service, ports và repository cho danh sách, thông tin dự án, danh sách ứng viên PM/PTCM, tạo dự án và chỉ định PTCM. Service độc lập HTTP/pgx; DTO đọc tối thiểu, Giám đốc không mở cấu trúc từ quyền xem thông tin.
2. Tạo dự án PLANNING cùng PM, ngày gốc và lịch sử trong một transaction. Chuẩn hóa mã/tên/ngày; unique case-sensitive; ứng viên PM có liên kết user hợp lệ, user/employee ACTIVE và không bị buộc đổi mật khẩu; không yêu cầu ứng viên đang đăng nhập, không tự suy PM/PTCM từ actor.
3. Chỉ PM hiện hành được chỉ định PTCM khi dự án ở PLANNING hoặc IN_PROGRESS, kể cả trường hợp không đổi người. So chính xác PTCM đã đọc, gồm giá trị null. Khóa người tham gia theo ID tăng dần rồi khóa dự án. Từ chối ứng viên đang được giao task chưa kết thúc hoặc còn bản ghi phân công legacy theo SQL plan; không truy vấn bảng submission chưa có.
4. Đổi PTCM và ghi audit trong cùng transaction; không thay đổi dữ liệu thì không ghi audit. Danh sách, tổng số và quyền được đọc trong cùng snapshot. Kiểm ghi trùng đồng thời, ứng viên đổi trạng thái/cờ, actor mất quyền PM và lỗi ghi lịch sử/audit. Phân loại riêng kết quả commit chưa xác định.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| Giám đốc tạo với PM khác | Project/history cùng commit, người tạo không có quyền PM/PTCM. |
| PM chọn mình hoặc thay PTCM | Thành công khi đúng state/before/eligible; không đổi PM hoặc lịch sử cũ. |
| Chỉ có quyền Giám đốc, PM mất quyền, dự án đóng hoặc before cũ | Đúng permission/state/conflict, không lộ cấu trúc hoặc lưu một phần. |
| Ứng viên còn bản ghi phân công legacy | Trả RESPONSIBILITY_CONFLICT; kiểm tra đóng góp/đầu ra qua luồng thực hiện công việc thuộc đợt sau. |

**Tiêu chí hoàn thành**

- [ ] PST-DB04/05/09 phần dự án có PG thật; current permission/nullable/linkage/snapshot/atomicity và typed unknown đúng contract.
- [ ] Guard trước phân công triển khai được trên schema hiện có; FR-031 giữ Partial phần lượt giao/đầu ra cũ và race adapter assignment.
- [ ] Các vấn đề về nghiệp vụ, code và convention đã được review và xử lý; có ports/projections để T05 nối HTTP.

**Phụ thuộc và cách thực hiện**

- Is blocked by: PST-T02.
- Blocks: PST-T05.
- WBS: PST-03.

**Kiểm tra và bằng chứng**

Go + PG + tĩnh theo [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi); race hai connection/barrier. Không HTTP/UI trong T03, không gọi fixture task là submission runtime.

**Đầu ra bàn giao**

Ports/use cases/project projections/typed errors cho T05.

**Ngoài phạm vi**

Thay PM, full HR profile/FR-042, lifecycle/notification mới, execution hoặc quy tắc cấm vĩnh viễn người từng đóng góp làm PTCM.

**Tham chiếu**

Proposal mục 4–7; SQL mục 3–5; PST-DB04/05/09. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T03`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

### [PST-T04] Triển khai nhóm công việc, đặc tả task và yêu cầu kỹ năng

**Mục tiêu**

Người phụ trách chuyên môn (PTCM) tạo/sửa nhóm và task trước phân công, giữ spec và kỹ năng nhất quán.

**Đầu vào và điều kiện bắt đầu**

Schema T02, canonical và adapter catalog MSK đã merge; giao thức project/catalog locks tại SQL plan.

**Phạm vi thực hiện**

1. Viết service, ports và repository để đọc, tạo, sửa nhóm công việc và task. Kiểm lại trách nhiệm PTCM và quyền đọc trên đúng dự án; không dùng role toàn cục hoặc dữ liệu demo làm nguồn quyền.
2. Kiểm nhóm công việc thuộc cùng dự án; mã, tên, đầu ra, tiêu chí nghiệm thu, giờ ước lượng dương và cặp ngày theo canonical. Description và criteria tối đa 2000 code point mỗi trường; 1–50 yêu cầu kỹ năng không trùng, mức thuộc bốn mức đã chốt, trọng số nguyên 1–5 và cờ bắt buộc tường minh. Kiểm toàn bộ payload before + changes do UI sinh ở biên Unicode/escape nằm trong 64 KiB; mọi body vẫn chịu giới hạn byte thực. Không làm tròn số để hợp lệ.
3. Tạo task, yêu cầu kỹ năng và lịch sử; hoặc sửa toàn bộ đặc tả, yêu cầu kỹ năng và audit cùng transaction. So toàn bộ before, đối chiếu requirements theo tập skill_id; giữ task_req_id khi vẫn cùng kỹ năng. Không thay đổi dữ liệu thì không ghi audit.
4. Khóa đặc tả sau first_assigned_at hoặc khi đã có lịch sử phân công; thu hồi phân công không mở khóa lại. Không sửa ngày qua PATCH đặc tả; chỉ đổi nhóm trước lần giao đầu trong đợt này.
5. Đọc danh sách và tổng số trong cùng snapshot. Kiểm xóa danh mục cạnh tranh tạo/sửa task bằng adapter MSK và PST thật, actor mất PTCM, hai tab sửa dữ liệu cũ và lỗi từng bước ghi, audit, lịch sử, commit.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| Tạo/sửa task hợp lệ | PENDING_ASSIGNMENT với đủ requirements; dữ liệu/ID giữ qua reload, chưa phân công nhân viên. |
| Requirements trùng/weight ngoài 1–5/decimal quá scale/group khác project | Validate hoặc reference conflict, không lưu một phần. |
| Hai tab hoặc task từng giao rồi thu hồi | STALE_DATA/SPEC_FROZEN, không ghi đè spec đã giao. |
| Catalog delete cạnh tranh task write | FK/KEY SHARE và transaction cho một kết quả hợp lệ, không có bản ghi mất liên kết. |

**Tiêu chí hoàn thành**

- [ ] PST-DB06–09 phần structure có PG thật; read projections, atomicity/no-op/frozen và catalog race bằng hai adapter thật.
- [ ] Service không import HTTP/pgx; không xây framework CRUD tổng quát hoặc audit/state history trùng mục đích.
- [ ] Các vấn đề phát hiện khi review đã được xử lý và kiểm lại, bàn giao ports/fixtures/error cho T05.

**Phụ thuộc và cách thực hiện**

- Is blocked by: PST-T02.
- Blocks: PST-T05.
- WBS: PST-04.

**Kiểm tra và bằng chứng**

Go + PG + tĩnh theo [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi); race hai connection/barrier, không random sleep hoặc suite DB song song. Ghi riêng fixture assignment khác adapter tương lai.

**Đầu ra bàn giao**

Structure ports/projections/race fixtures cho T05/T07.

**Ngoài phạm vi**

Assignment, gia hạn/đặt ngày sau tạo, làm rõ sau giao, xóa task/group, cây task hoặc scorer.

**Tham chiếu**

Proposal mục 5.2–7; SQL mục 2–5; PST-DB06–09. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T04`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

### [PST-T05] Tích hợp 13 API thiết lập dự án với auth và PostgreSQL

**Mục tiêu**

Cấp API thật cho UI Giám đốc/quản lý dự án (PM)/người phụ trách chuyên môn (PTCM), giữ các API đã merge.

**Đầu vào và điều kiện bắt đầu**

Use cases/ports T03/T04, canonical gồm 13 thao tác và auth/CSRF/composition root hiện có.

**Phạm vi thực hiện**

1. Nối đúng 13 method/path canonical: projects list/create/detail/appoint, hai picker, groups list/create/edit và tasks list/create/detail/edit. Handler chỉ parse/map/call service, không query DB.
2. DTO allowlist, normal session/business gate, resource scope, Origin/CSRF, JSON strict/Unicode/NUL/duplicate keys/query và body tối đa 64 KiB theo số byte thực đọc. Giữ route auth/OAP/catalog 8 KiB.
3. Map typed errors/no-store/không Set-Cookie, timeouts và commit unknown; không ghi ERROR cho request bị hủy trước commit hoặc tự retry mutation.
4. Composition/config/router inventory; Swagger dev chỉ publish operations đã wire từ canonical. Regression auth/OAP/PCA/MSK và notifications.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| Giám đốc/PM/PTCM/role tổ hợp/HR/Admin/limited | Quyền list/info/structure/ghi đúng nguồn; ngoài quyền trả 404 hoặc 403 theo contract. |
| 65536/65537 byte không Content-Length, JSON/query/media/CSRF sai | 400/403/413/415 đúng nguồn, không write. |
| Stale/no-op/unique/refs/frozen/DB/unknown | Đúng DTO/code/status, không báo thành công khi chưa xác nhận, không cấp cookie hoặc tự gửi lại mutation. |

**Tiêu chí hoàn thành**

- [ ] 13 method/path có HTTP+PG thật, inventory/DTO/security/error/body/no-store khớp canonical.
- [ ] PST-DB10 và regression route cũ đạt; Swagger planned/implemented phản ánh runtime thực, không chỉ đổi cờ.
- [ ] Review code, nghiệp vụ và convention; các vấn đề phát hiện đã được xử lý và kiểm lại; bàn giao input/output/lỗi cho T06/T07.

**Phụ thuộc và cách thực hiện**

- Is blocked by: PST-T03, PST-T04.
- Blocks: PST-T06, PST-T07.
- WBS: PST-05.

**Kiểm tra và bằng chứng**

Go + PG + tĩnh theo [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi); kiểm body thực và DTO qua HTTP/PG, unit mapper không thay transaction.

**Đầu ra bàn giao**

13 API và route/Swagger/input/error fixtures cho hai task UI.

**Ngoài phạm vi**

UI, Start/lifecycle, thay PM, PUT requirements riêng hoặc API chưa triển khai.

**Tham chiếu**

Canonical toàn bộ; SQL PST-DB10; proposal mục 6. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T05`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

### [PST-T06] Nối UI dự án và chỉ định PTCM theo quyền server

**Mục tiêu**

Giám đốc tạo project và quản lý dự án (PM) chỉ định người phụ trách chuyên môn (PTCM) trên UI thật, thông tin/quyền đúng sau reload.

**Đầu vào và điều kiện bắt đầu**

13 API T05, ProjectList/Workspace/CreateProject/Responsibilities và navigation hiện có; đọc web/AGENTS.md và brief web README.

**Phạm vi thực hiện**

1. Nối /projects và /projects/{id}, danh sách/tìm kiếm/lọc/phân trang và thông tin/tiến độ. Người chỉ có quyền Giám đốc xem thông tin, không tải nhóm/task. Menu mọi phiên thường, limited giữ cổng đổi mật khẩu, đích sau đăng nhập không đổi.
2. Form tạo dự án chọn PM từ danh sách tải đủ trang; form chỉ định PTCM giữ snapshot before và tuân điều kiện ứng viên do server kiểm. Tách server/demo, hủy form không POST, không actor/status hoặc mô hình PM global.
3. Xử lý validation/unique/stale/no-op/closed/unknown bằng GET đối soát, không tự replay. Refresh cùng phiên không remount nháp; mất quyền/401/403/404 thì xóa dữ liệu và abort phản hồi cũ theo đúng resource kể cả /auth/me trả 503; ProjectInfo trả 200 nhưng read_structure=false dọn cấu trúc/nháp.
4. Định nghĩa ranh giới file chung với T07: người điều phối giữ ServerWorkspace/navigation và shared workspace; task này phụ trách danh sách, thông tin, tạo dự án và chỉ định PTCM. Kiểm xác nhận bỏ nháp, focus, Escape và click ngoài và 375 px.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| Create→PM appoint→reload | Thông tin/PM/PTCM hiện hành đúng DB; Giám đốc không tự có thao tác chuyên môn. |
| PM tự kiêm hoặc không kiêm PTCM | Capabilities và cấu trúc theo đúng trách nhiệm, không role demo. |
| Mất quyền/limited /auth/me trả 503/unknown response | Dọn dữ liệu ngoài quyền và GET đối soát; không demo fallback hoặc tự gửi lại. |

**Tiêu chí hoàn thành**

- [ ] Adapter/resource tests và pnpm check đạt; browser+PG kiểm tạo/chỉ định/reload/quyền/stale/unknown/phiên.
- [ ] PST-DB11 phần project, focus/dirty/mobile 375 px và home/limited regression có kết quả thực.
- [ ] Các vấn đề phát hiện khi review đã được xử lý và kiểm lại; bàn giao luồng demo, tài khoản tổng hợp và hướng dẫn chạy cho T08.

**Phụ thuộc và cách thực hiện**

- Is blocked by: PST-T05.
- Blocks: PST-T08.
- WBS: PST-06.

**Kiểm tra và bằng chứng**

Tại `web/`: `pnpm check`; browser backend PG thật theo [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi) và brief. Tĩnh tại root; test HTTP giả không chứng minh dữ liệu được lưu trong DB.

**Đầu ra bàn giao**

UI Giám đốc/PM, navigation server và kịch bản demo đầu cho T08.

**Ngoài phạm vi**

Dashboard mới, roster, thay PM, lifecycle/Start, mở cấu trúc từ quyền Giám đốc riêng, màn audit hoặc quyền HR full profile.

**Tham chiếu**

Proposal mục 4/5.1; brief web README; SQL PST-DB11. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T06`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

### [PST-T07] Nối UI PTCM tạo và sửa nhóm, task, yêu cầu kỹ năng

**Mục tiêu**

Người phụ trách chuyên môn (PTCM) dựng cấu trúc và đặc tả task trước phân công trên workspace thật.

**Đầu vào và điều kiện bắt đầu**

API T05, ProjectStructure/TaskEditor/detail primitives, catalog MSK GET và brief UI. Phối hợp file chung với T06.

**Phạm vi thực hiện**

1. Nối danh sách nhóm/task, tìm kiếm, lọc nhóm và phân trang tại `/projects/{id}?view=structure`; dùng `task_id` để mở chi tiết. Chỉ hiển thị hoặc mở form sau GET có quyền và `TaskDetail.project_id` khớp dự án trên URL. Nếu không khớp thì không mở hoặc gửi mutation, kể cả người dùng có quyền ở cả hai dự án. Đóng chi tiết giữ nguyên bộ lọc và trang.
2. Form nhóm/task tải đủ các trang lựa chọn trong đúng dự án; giữ nhóm hiện tại kể cả khi nằm ngoài trang danh sách. Danh mục kỹ năng cũng tải đủ trang. Mỗi yêu cầu giữ `skill_id`, chọn một trong bốn mức kỹ năng, trọng số nguyên 1–5 và cờ bắt buộc tường minh. Giờ ước lượng giữ dạng chuỗi decimal. Ngày bắt đầu/kết thúc là tùy chọn nhưng phải đủ cặp lúc tạo, chỉ đọc sau tạo.
3. Khi sửa, gửi toàn bộ đặc tả gồm `expected_before_values`, `changes` và requirements theo canonical. Giữ snapshot và nháp khi refresh nền trong cùng phiên. Task đã khóa đặc tả hoặc dự án đã đóng không mở form; không tách sửa mô tả hay requirements để bỏ qua điều kiện này.
4. Phân biệt lỗi nhập liệu, không có thay đổi, dữ liệu nền đã đổi, tham chiếu mất, mã trùng, lỗi dịch vụ và kết quả lưu chưa rõ. Mất phản hồi thì khóa gửi lại và dùng GET đối soát. Mất PTCM thì bỏ quyền ghi và nháp ngay; nếu mất cả quyền đọc thì xóa cấu trúc, hủy GET và bỏ phản hồi cũ, kể cả `/auth/me` trả 503. GET 404 dọn đúng tài nguyên; `ProjectInfo` trả 200 nhưng `read_structure=false` cũng dọn cấu trúc và nháp.
5. Tách dữ liệu demo và server; chưa mở thao tác phân công, Start hoặc CV. Kiểm xác nhận bỏ nháp, hủy form, focus, Escape, click ngoài, hướng dẫn trọng số và màn 375 px.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| Tạo/sửa nhóm/task rồi reload | DB giữ toàn bộ đặc tả/requirements/ID; trạng thái Chờ phân công, chưa mở thao tác phân công. |
| Hai tab stale/catalog mất/frozen | Thông báo đúng, GET đối soát, giữ nháp đã đọc và không ghi đè dữ liệu mới. |
| Giám đốc riêng, quản lý dự án (PM) không kiêm PTCM, chéo dự án hoặc mất quyền | Quyền đọc/ghi do server quyết định; dọn dữ liệu ngoài quyền và không mở dữ liệu demo thay thế. |
| Hơn 20 nhóm, task thuộc nhóm ngoài trang; skill ngoài trang | Chọn/hiển thị đúng nhóm và kỹ năng khi tạo/sửa, không dựng lựa chọn từ một trang danh sách. |
| Decimal/weight/date sai | Báo lỗi đúng trường, không tự làm tròn để hợp lệ. |

**Tiêu chí hoàn thành**

- [ ] Adapter/resource tests và pnpm check đạt; browser+PG chứng minh tạo và sửa trong phạm vi/reload/stale/ref/frozen/quyền và unknown.
- [ ] PST-DB11 phần cấu trúc; toàn bộ before + changes body 64 KiB/Unicode/decimal, task_id chéo URL, GET 404/capability mất, dirty/focus/mobile 375 px và phản hồi cũ được kiểm đúng tầng.
- [ ] Các vấn đề về nghiệp vụ, code và convention đã được review và xử lý; có kịch bản/runbook cho T08.

**Phụ thuộc và cách thực hiện**

- Is blocked by: PST-T05.
- Blocks: PST-T08.
- WBS: PST-07.

**Kiểm tra và bằng chứng**

Kiểm frontend, browser với PG thật và kiểm tĩnh theo [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi); regression navigation/project info của T06 khi ghép. DB/browser luân phiên, fixture phân công không thay bằng chứng luồng phân công thật.

**Đầu ra bàn giao**

UI nhóm/task/requirements và deep link cho T08/đợt phân công.

**Ngoài phạm vi**

Phân công/Start/effort/score, post-assignment group move/clarification, gia hạn, delete hoặc viết lại toàn FE.

**Tham chiếu**

Proposal mục 4/5.2–5.3; brief web README; SQL PST-DB11. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T07`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

### [PST-T08] Kiểm xuyên luồng dự án và bàn giao demo ngày 10/12

**Mục tiêu**

Bàn giao luồng thiết lập lặp lại được với bằng chứng UI/HTTP/PG và giới hạn đúng FR.

**Đầu vào và điều kiện bắt đầu**

UI T06/T07 và backend T02–T05 đã bàn giao, môi trường PG test/fixture tổng hợp đủ vai trò.

**Phạm vi thực hiện**

1. Kiểm trên browser: Giám đốc tạo dự án → quản lý dự án (PM) chỉ định người phụ trách chuyên môn (PTCM) → PTCM tạo, sửa nhóm/task → reload, đổi vai, logout và Back. Bao gồm PM kiêm PTCM, PM không kiêm, Giám đốc riêng, HR, Admin và phiên chỉ được đổi mật khẩu.
2. Tổng hợp PST-DB01–12 đúng tầng; bổ sung stale/no-op/closed/frozen/quyền/unknown/cleanup còn thiếu. Catalog race dùng MSK/PST adapter thật; assignment/execution chưa có không nhận đã kiểm.
3. Đối chiếu 13 method/path với router/canonical/Swagger dev và regression auth/OAP/PCA/MSK/notifications; chạy cổng Go/PG/FE/contract/harness theo môi trường thật.
4. Cập nhật runbook/tài khoản tổng hợp/demo 10/12, FR Done/Partial và đầu vào 17/12. Chốt dữ liệu task Chờ phân công, không seed ASSIGNED để nhận Start hoặc nhận công thức đã chốt.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
|---|---|
| Demo từ môi trường sạch | Lệnh/tài khoản/đổi vai rõ, DB thật và cleanup có kết quả. |
| Stale/role/DB/network hoặc commit unknown | Không success giả, overwrite, auto retry hoặc dữ liệu ngoài quyền. |
| Bàn giao FR | FR031/032/037/039 Partial đúng phần; lifecycle/assignment/engine và thông báo toàn app chưa được nghiệm thu. |

**Tiêu chí hoàn thành**

- [ ] Go/PG/FE/tĩnh/browser có kết quả, lỗi chặn được xử lý/retest; ma trận PST-DB01–12 chỉ nhận đúng phần đã chạy.
- [ ] Runbook/demo/coverage/giới hạn đủ dùng lại; đầu vào 17/12 rõ, không suy mức hoàn thành từ số lượng test.
- [ ] Đã tự review và review độc lập nghiệp vụ, code, convention và bằng chứng; các vấn đề phát hiện đã được xử lý; bàn giao theo workflow, không auto Git/Jira Done.

**Phụ thuộc và cách thực hiện**

- Is blocked by: PST-T06, PST-T07.
- Blocks: —.
- WBS: PST-08.

**Kiểm tra và bằng chứng**

Toàn bộ [cổng kiểm mục 4](backend-project-setup-tickets.md#4-cổng-kiểm-theo-phạm-vi); dùng lại bằng chứng còn khớp nguồn, ghi riêng fake/fault kiểm soát và runtime. Chỉ ghi kết quả sau khi chạy kiểm tra.

**Đầu ra bàn giao**

Runbook, ma trận FR/evidence, fixture và demo setup; đầu vào cho phân công thủ công/Start.

**Ngoài phạm vi**

Chốt công thức, assignment/execution mới, Neon/deploy/pentest toàn app hoặc commit/push/merge/Jira tự động.

**Tham chiếu**

Proposal mục 2/8–10; SQL PST-DB01–12; delivery-plan10/12 và17/12. [Proposal](backend-project-setup.md); [SQL plan](backend-project-setup-sql-plan.md); [canonical](../api/project-setup.openapi.json); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `PST-T08`; nguồn `docs/proposals/backend-project-setup-tickets.md`.

## 4. Cổng kiểm theo phạm vi

Các lệnh dưới đây là yêu cầu cho task triển khai; đợt thiết kế chỉ chạy nhóm kiểm tĩnh. Mỗi bàn giao ghi thư mục/môi trường/lệnh/kết quả thực, phần chưa chạy và cleanup. Không credential/PII thật trong log/evidence.

### Kiểm tĩnh — mọi task

Tại gốc repo:

```sh
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Static/link/ref/parser kiểm thiết kế, không thay bằng chứng HTTP/PG/browser. Swagger chỉ public operation đã triển khai.

### Go và PostgreSQL — T02–T05, T08

Tại gốc repo:

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Chỉ integration sau check xác nhận PG18 test owned. Bổ sung package test mới nếu ngoài nhóm trên. Không DATABASE_URL/.env/Neon; không suite DB song song. Race hai connection/barrier, không random sleep; ghi rõ hai adapter thật hay writer/fixture kiểm soát.

### Frontend/browser — T06–T08

Tại `web/`: `pnpm check`. Kiểm thêm browser backend PG test thật, dữ liệu tổng hợp; ghi bước/kết quả/giới hạn và cleanup. Adapter tests HTTP giả chỉ chứng minh logic frontend. Dùng [hướng dẫn UI](../ai/ui-testing.md), giữ quy định foreground/credential và điều phối lượt. Không chạy migration/seed DB thật từ tác vụ chỉ chỉnh tài liệu/UI.

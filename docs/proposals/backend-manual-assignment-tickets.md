# Bộ ticket: tra cứu và phân công thủ công ngày 17/12

Mỗi ticket ghi đầu ra, điều kiện bắt đầu và cách nghiệm thu. Nhận việc theo Rank khi các phụ thuộc đã bàn giao. Trước khi bàn giao, review diff, xử lý vấn đề còn chặn và ghi kết quả kiểm cùng giới hạn; trạng thái Done theo [workflow](../ai/workflow.md).

MAS-T01 đến MAS-T10 là mã truy vết thiết kế. Mã Jira được ghi nhận sau khi nhập; chưa có estimate, remaining hoặc actual. Cổng kiểm dùng chung ở mục 4. Kiến trúc và bảo mật theo nguồn dẫn trong proposal; frontend đọc web instructions và brief UI trước khi sửa.

## 1. Epic

**Summary:** Tra cứu nhân sự, phân công thủ công và bắt đầu dự án

PM và PTCM tra cứu thông tin nghề nghiệp, kỹ năng chính thức và tải đang nhận. PTCM chọn người cho từng công việc, xem tải dự kiến rồi xác nhận tối đa 20 công việc cùng dự án trong một đợt. PM bắt đầu dự án khi đã có công việc được giao; nhân viên mở thông báo và xem việc của mình.

Mốc demo là 17/12/2026. Tra cứu chưa có lịch sử kết quả thực hiện hoặc CV nên FR-042 giữ Partial. Gợi ý nhân sự, thay/thu hồi phân công và thực hiện/nghiệm thu thuộc đợt tiếp theo. Theo [delivery-plan](../ai/delivery-plan.md), Quân dành 30 đến 35 giờ/tuần, hướng tới hoàn thành GR2 khoảng 30/12 và giữ cả gợi ý lẫn thực hiện/nghiệm thu. T10 bàn giao đầu vào cho hai nhánh này; ngân sách tuần không được tự điền thành estimate của ticket hoặc tính lại thiết kế đã làm thành giờ còn lại.

## 2. Rank và mapping WBS

| Rank | Mã nguồn | WBS | Is blocked by |
| --- | --- | --- | --- |
| 1 | MAS-T01 | MAS-01 | — |
| 2 | MAS-T02 | MAS-02 | MAS-T01 |
| 3 | MAS-T03 | MAS-03 | MAS-T02 |
| 4 | MAS-T04 | MAS-04 | MAS-T02 |
| 5 | MAS-T05 | MAS-05 | MAS-T04 |
| 6 | MAS-T06 | MAS-06 | MAS-T03, MAS-T04, MAS-T05 |
| 7 | MAS-T07 | MAS-07 | MAS-T06 |
| 8 | MAS-T08 | MAS-08 | MAS-T06 |
| 9 | MAS-T09 | MAS-09 | MAS-T06 |
| 10 | MAS-T10 | MAS-10 | MAS-T07, MAS-T08, MAS-T09 |

## 3. Task

### [MAS-T01] Bàn giao contract, SQL plan và brief phân công thủ công

**Mục tiêu**

Bàn giao bộ thiết kế thống nhất để các task migration, API và UI dùng đúng nguồn.

**Đầu vào và điều kiện bắt đầu**

Proposal MAS-A01 đến MAS-A06, OpenAPI 10 thao tác, SQL/test plan và brief UI. Phạm vi URL, tối đa 20 công việc theo trang và tra cứu độc lập đã được Quân xác nhận ngày 11/12/2026.

**Phạm vi thực hiện**

1. Đối chiếu 10 thao tác planned, 10 WBS, URL, quyền và phạm vi giao lần đầu. Kiểm các sơ đồ tổng thể, dữ liệu và sequence tại proposal mục 5–6 với contract/SQL/brief.
2. Bàn giao danh sách T02 cần xác minh: head 8, các bảng legacy phải rỗng và dữ liệu PST phải giữ. Việc đọc schema chưa xác nhận DB đã nâng cấp.
3. Ghi phiên bản nguồn, kết quả review và kiểm tĩnh để task sau dùng lại. Giữ mốc MAS 17/12 và đầu vào cho gợi ý, thực hiện/nghiệm thu tới 30/12; task này không tạo khung code hoặc tính lại công sức thiết kế đã làm.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Nguồn thiết kế thống nhất | Các nguồn cùng phiên bản và quyết định; trạng thái planned được phân biệt với phần đã triển khai. |
| Legacy chưa kiểm | T02 nhận danh sách cần xác minh và điều kiện dừng; chưa ghi nhận DB đã nâng. |

**Tiêu chí hoàn thành**

- [ ] Proposal, canonical, SQL plan, brief UI và tickets cùng phiên bản, kiểm tĩnh đạt; T02 đến T10 có nguồn và giới hạn rõ ràng.

**Phụ thuộc và cách thực hiện**

- Is blocked by: —.
- Blocks: MAS-T02.
- WBS: MAS-01.

**Kiểm tra và bằng chứng**

Đối chiếu bộ nguồn, sơ đồ và mapping WBS. Chạy cổng `static` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi). Kết quả chỉ áp dụng cho thiết kế; DB và chức năng được kiểm ở các task triển khai.

**Đầu ra bàn giao**

Proposal, contract, SQL plan, brief UI và phiên bản nguồn cho T02 đến T10.

**Ngoài phạm vi**

Code nghiệp vụ hoặc scaffold, DB/migration, Jira và thao tác Git tự động.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 4–6 và 9; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 1–2, 6–8; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T01`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T02] Nâng schema lượt giao và guard legacy, bảo toàn dữ liệu PST

**Mục tiêu**

Nâng schema lượt giao, bảo toàn dữ liệu dự án/công việc PST và các luồng auth, tổ chức, hồ sơ, kỹ năng đang hoạt động.

**Đầu vào và điều kiện bắt đầu**

Bộ thiết kế T01 và runner PostgreSQL 18 test đã được xác minh quyền sở hữu. Kiểm lại head dự kiến 000008; DB có dữ liệu PST hợp lệ vẫn phải nâng được.

**Phạm vi thực hiện**

1. Thêm migration 000009. Kiểm owner, head, drift và dependency trước khi đánh dấu dirty, rồi kiểm lại dưới khóa DDL. Giữ nguyên migration 000001 đến 000008.
2. Nâng assignments theo SQL mục 2: loại lượt giao, bộ trường kết thúc, run/item/adjust_reason, FK ghép và ràng buộc một lượt mở mỗi task. Chỉ bỏ project_members khi bảng rỗng; tải và nháp không có bảng riêng.
3. Từ chối dữ liệu assignment, membership, worklog hoặc recommendation legacy chưa có mapping, cũng như trạng thái task mâu thuẫn với lượt giao. Giữ ID, giá trị, lịch sử và liên kết PST/auth/OAP/PCA/MSK.
4. Kiểm down/up trên DB dùng một lần, lỗi giữa DDL và metadata dirty. Cập nhật head cho seed/localdev/consumer, giữ fixture lịch sử. Chuyển dữ liệu chưa có mapping và schema effort thuộc đợt khác.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Có project/task PST hợp lệ | Nâng được schema, giữ dữ liệu và liên kết đúng khi user_id khác employee_id. |
| Legacy có dữ liệu hoặc dependency lạ | Preflight và guard DDL đều từ chối; dữ liệu và version không bị ép thay đổi. |
| Down có giao việc/Start | Down từ chối và giữ dữ liệu; chỉ dùng DB case đủ điều kiện để kiểm đường xuống. |

**Tiêu chí hoàn thành**

- [ ] MAS-DB01 đến MAS-DB03 có PostgreSQL thật cho constraints, bảo toàn dữ liệu, từ chối legacy, down/up, lỗi DDL và metadata dirty; regression đạt.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T01.
- Blocks: MAS-T03, MAS-T04.
- WBS: MAS-02.

**Kiểm tra và bằng chứng**

MAS-DB01 đến MAS-DB03: đối chiếu schema/dữ liệu trước và sau, kiểm metadata dirty và chạy migration thật. Chạy cổng `pg` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi); ghi cách chạy/dọn DB và giới hạn rollback.

**Đầu ra bàn giao**

Schema 9, preflight/guard và fixture bảo toàn dữ liệu cho T03, T04 và T05.

**Ngoài phạm vi**

Neon, mapping legacy chưa review, schema effort/submissions và nghiệp vụ execution/gợi ý.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 4, 6.1 và 7; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 1–2, 6–7; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T02`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T03] Triển khai tra cứu nhân sự, ứng viên theo task và xem tải dự kiến

**Mục tiêu**

Cung cấp dữ liệu nghề nghiệp để PM/PTCM tra cứu và PTCM chọn người theo yêu cầu công việc, tách khỏi hồ sơ hành chính.

**Đầu vào và điều kiện bắt đầu**

Schema T02, năng lực chính thức MSK, task/requirements PST và quyền hiện hành. DTO và bộ lọc theo canonical của context/candidates/preview/personnel.

**Phạm vi thực hiện**

1. Service khai báo repository port, độc lập HTTP/pgx. Mỗi phép đọc kiểm quyền, count/items, kỹ năng và tải trong cùng snapshot; tìm kiếm literal và chỉ nhận bộ lọc được cho phép.
2. Tra cứu độc lập kiểm trách nhiệm PM/PTCM hiện hành. Tra ứng viên theo task kiểm thêm quyền PTCM của dự án và điều kiện người nhận, loại PTCM của chính dự án. Công tác có thể null; giữ số năm lịch sử. Không trả ghi chú kỹ năng, liên hệ, CV hoặc nội dung công việc dự án khác.
3. Dựng dấu đặc tả và dấu kỹ năng theo dữ liệu có kiểu tại SQL mục 3, kể cả khi chưa có năng lực chính thức. Tra employee_id chính xác để lấy người ngoài trang đang xem; chi tiết nghề nghiệp phân trang kỹ năng riêng.
4. Preview tối đa 20 công việc, nhóm theo người để cộng tải hiện hành một lần và tính đúng số dự án. Preview chỉ đọc, chưa giữ chỗ hoặc ghi assignment/key/thông báo. Nếu thiếu lý do cho ngoại lệ kỹ năng bắt buộc, preview trả cảnh báo; confirm mới yêu cầu lý do.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Nhiều trang/null/legacy position và years | Count/items cùng snapshot; phân trang không làm kỹ năng bị coi là vắng mặt. Số năm lịch sử giữ nguyên, không áp trần 60 của input mới. |
| Nhiều task cùng người | Cộng tải hiện hành một lần với toàn nháp; tải thật chưa đổi. |
| PM tra cứu hoặc actor mất trách nhiệm | PM không kiêm PTCM của dự án chỉ được tra cứu. Mất trách nhiệm thì không được đọc hoặc xác nhận ngoài quyền. |

**Tiêu chí hoàn thành**

- [ ] MAS-DB04/05 có PostgreSQL thật: projection/quyền, snapshot, tìm/lọc/phân trang và fingerprints đúng. Service không import HTTP/pgx.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T02.
- Blocks: MAS-T06.
- WBS: MAS-03.

**Kiểm tra và bằng chứng**

MAS-DB04/05: tìm ký tự % và _ theo nghĩa literal, trang rỗng, năng lực chưa có, dữ liệu lịch sử và snapshot bằng hai connection. Chạy cổng `pg` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi).

**Đầu ra bàn giao**

Ports và dữ liệu đọc/preview cho T06, T07 và T08. Mô tả trường hợp chưa có năng lực, cách tạo fingerprint và cách tính tải để đợt gợi ý dùng tiếp; chưa sinh điểm hoặc xếp hạng.

**Ngoài phạm vi**

Điểm/xếp hạng/run gợi ý, lịch sử kết quả thực hiện, CV, ghi phân công và HTTP/UI.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 4, 5 và 6.2–6.3; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 3 và 5; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T03`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T04] Triển khai xác nhận phân công, tra kết quả và thông báo giao việc

**Mục tiêu**

Xác nhận cả đợt phân công lần đầu trong một transaction và tra lại đúng kết quả khi mất phản hồi. Backend đọc được thông báo giao việc trước khi công bố thao tác ghi.

**Đầu vào và điều kiện bắt đầu**

Schema T02, giao thức khóa MAS và bảng notification/idempotency hiện có. Có thể làm song song T03 khi port đã chốt.

**Phạm vi thực hiện**

1. Kiểm 1 đến 20 dòng cùng dự án, task không trùng, hash có kiểu và key UUIDv4 hạn 24 giờ. Kiểm actor/PTCM hiện hành trước khi tra key; replay hợp lệ được xử lý trước stale và điều kiện người nhận của lượt giao mới.
2. Đọc tập người tham gia rồi khóa users, employees, project, catalog, group/task theo SQL mục 4. Kiểm lại task, đặc tả, năng lực kể cả chưa có, trạng thái/cờ người nhận và lý do ngoại lệ kỹ năng bắt buộc.
3. Ghi lượt MANUAL, task/history/first_assigned_at, TASK_ASSIGNED tới user nhận và toàn bộ kết quả key cùng transaction. Không commit bản kết quả giữ chỗ hoặc thêm audit trùng lịch sử.
4. Mở validator/service/DTO cho TASK_ASSIGNED/TASK. Kiểm đọc/count/own-read với thông báo hồ sơ, kỹ năng và task cùng tồn tại. T06 nối HTTP và kích hoạt canonical khi bên đọc đã tương thích.
5. Tra kết quả bằng key trong body. RESULT_NOT_FOUND vẫn là chưa xác định, không phải xác nhận rollback và không cho đổi key. Phân biệt rollback đã rõ với commit chưa rõ; không tự retry.
6. Kiểm cùng/khác key, cùng task và hai dự án giao cùng người. Race với PST appoint/edit và MSK approve dùng adapter thật, hai connection/barrier. Gây lỗi từng bước ghi để kiểm rollback cả đợt. Lý do kiểm sau trim Unicode: 2000 code point kèm padding, 2001, chuỗi rỗng/trắng, thiếu và null; không dùng raw length trước chuẩn hóa.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Cùng key/payload hoặc key khác payload/hết hạn | Chỉ một lần ghi; replay trả ID cũ. Khác payload hoặc key hết hạn trả lỗi theo contract. |
| Một dòng stale/ineligible/thiếu lý do | Rollback cả đợt, kể cả lịch sử, thông báo và kết quả key. |
| Tra kết quả chưa có record khi confirm chưa tới khóa actor | UI báo chưa xác định và giữ key cũ; không suy rollback hoặc tạo key mới. |
| Thông báo hồ sơ, kỹ năng và task cùng tồn tại | Đọc danh sách, count và own-read vẫn hoạt động, không lỗi 500 vì loại mới. |

**Tiêu chí hoàn thành**

- [ ] MAS-DB06 đến MAS-DB08 và phần 09 có PostgreSQL thật qua các adapter đã nêu; liên kết actor/target, nguyên tử batch, chống trùng và đối soát đúng.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T02.
- Blocks: MAS-T05, MAS-T06.
- WBS: MAS-04.

**Kiểm tra và bằng chứng**

MAS-DB06/07/08 và phần thông báo của MAS-DB09: race qua adapter thật, lỗi ghi có kiểm soát và commit chưa rõ. Kiểm các biên lý do đã nêu, gồm padding và null. Chạy cổng `pg` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi).

**Đầu ra bàn giao**

Ports xác nhận/tra kết quả, kiểu kết quả/lỗi, backend đọc thông báo và fixture cho T06/T10. MAS chỉ giao MANUAL từ đầu; đợt gợi ý bổ sung run/item và nhánh RECOMMENDED hoặc manual sau run, giữ các kiểm tra hiện hành.

**Ngoài phạm vi**

Thay/thu hồi phân công, engine gợi ý và HTTP/UI. Log không chứa payload/key hoặc dữ liệu riêng tư.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 4, 6.4–6.5 và 6.8; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 4–5; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T04`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T05] Triển khai bắt đầu dự án và đọc việc được giao chính chủ

**Mục tiêu**

PM bắt đầu dự án sau phân công thật; nhân viên đọc đúng công việc đang được giao mà không được xem toàn workspace dự án.

**Đầu vào và điều kiện bắt đầu**

Schema T02, thao tác xác nhận T04, trạng thái/lịch sử dự án PST và canonical Start/my-tasks. Ca xuyên luồng cần giao việc bằng T04.

**Phạm vi thực hiện**

1. Viết service/port/repository cho PM Start. Kiểm PM hiện hành, dự án PLANNING và có ít nhất một task ASSIGNED thật. Cập nhật project/history cùng transaction; task giữ ASSIGNED, không sinh worklog hoặc thông báo mới.
2. List/detail my-tasks lấy người nhận từ phiên, kiểm lượt giao mở khớp current_assignee. Chỉ trả tóm tắt dự án và đặc tả task cần dùng, không ghi chú PM hoặc công việc khác.
3. Kiểm phiên thường/limited, role tổ hợp và liên kết user/employee. Task trong dự án PLANNING chỉ đọc và hiển thị dự án chưa bắt đầu; sau PM Start, MAS vẫn chưa có thao tác thực hiện task.
4. Kiểm hai tab Start, quyền thay đổi, lỗi ghi history và commit. GET project dùng đối soát trạng thái; IN_PROGRESS không tự chứng minh người nào đã Start.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| PLANNING chưa có ASSIGNED | Trả NO_ASSIGNED_TASKS; project và history giữ nguyên. |
| Confirm thật rồi PM Start | Project chuyển IN_PROGRESS; task vẫn ASSIGNED, không phát sinh worklog. |
| Task người khác/mất phiên | Service/port từ chối trả task ngoài quyền. T06 ánh xạ 404/401/403 theo contract; T09 dọn dữ liệu UI cũ, không mở toàn workspace. |

**Tiêu chí hoàn thành**

- [ ] MAS-DB09 phần Start/my-tasks có PostgreSQL thật; ca ghép giao bằng T04 trước PM Start, không chỉ dùng fixture ASSIGNED.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T04.
- Blocks: MAS-T06.
- WBS: MAS-05.

**Kiểm tra và bằng chứng**

MAS-DB09 phần Start/my-tasks: hai connection/barrier cho race, giao việc qua T04 trước PM Start và gây lỗi history/commit có kiểm soát. Chạy cổng `pg` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi).

**Đầu ra bàn giao**

Ports, dữ liệu đọc và kiểu kết quả/lỗi của PM Start/my-tasks cho T06 và T09.

**Ngoài phạm vi**

Start/Pause/Resume task, nhật ký/nộp/nghiệm thu và hủy/đóng project.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 4, 6.6–6.8; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 4–5; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T05`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T06] Nối mười API MAS với auth, CSRF và PostgreSQL

**Mục tiêu**

Cung cấp 10 API MAS cho frontend, giữ các route đang dùng và khả năng đọc thông báo hồ sơ, kỹ năng, task.

**Đầu vào và điều kiện bắt đầu**

Ports đọc của T03, xác nhận/tra kết quả/thông báo của T04 và Start/my-tasks của T05. Canonical MAS có 10 thao tác planned; TASK_ASSIGNED/TASK còn planned trong canonical PCA.

**Phạm vi thực hiện**

1. Nối đủ 10 method/path theo canonical vào router hiện có, gồm route con của dự án. Handler đọc/kiểm request và gọi service, không query DB.
2. Áp phiên thường và quyền tài nguyên, DTO allowlist, no-store và không Set-Cookie nghiệp vụ. Kiểm JSON strict, giới hạn thực đọc 64 KiB, UTF-8/NUL, khóa trùng, field/query/header và Origin/CSRF. Giữ giới hạn 8 KiB của auth/OAP/catalog.
3. Kiểm HTTP + PG cho replay, RESULT_NOT_FOUND, key hết hạn, stale, lỗi từng dòng, DB timeout và commit chưa rõ. Response chỉ báo thành công khi kết quả đã được xác nhận.
4. Kích hoạt response PCA cho TASK_ASSIGNED/TASK khi bên đọc/ghi đã tương thích. Mapping tường minh các cặp hồ sơ, kỹ năng và task; không đưa loại mới vào nhánh else cũ. Swagger chỉ xuất operation đã nối và giữ 58 operation hiện có.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Body 65536/65537 không Content-Length | Trong giới hạn vẫn kiểm JSON; vượt giới hạn trả 413 và không ghi nghiệp vụ. |
| PM-only/Director/Admin/employee/limited | Quyền đúng từng route; directory không cấp quyền xác nhận hoặc đọc hồ sơ HR. |
| Mất phản hồi và lookup | Không tự gửi lại. Lookup trả 200 nếu có record, 404 nếu vẫn chưa xác định; key không nằm trong log/URL. |

**Tiêu chí hoàn thành**

- [ ] MAS-DB10 và phần HTTP của MAS-DB09 có PostgreSQL thật; 10 method/path khớp canonical. Regression 58 route auth/OAP/PCA/MSK/PST đạt.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T03, MAS-T04, MAS-T05.
- Blocks: MAS-T07, MAS-T08, MAS-T09.
- WBS: MAS-06.

**Kiểm tra và bằng chứng**

MAS-DB10 và phần HTTP của MAS-DB09: kiểm request/response với PostgreSQL thật. Mock service chỉ kiểm lớp HTTP. Chạy cổng `pg` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi).

**Đầu ra bàn giao**

10 API và contract thông báo đã nối cho T07, T08 và T09.

**Ngoài phạm vi**

UI, endpoint execution và công bố operation còn planned.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 5.3, 6.2 và 6.8; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 5 và 7; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T06`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T07] Nối UI tra cứu nghề nghiệp độc lập cho PM và PTCM

**Mục tiêu**

PM/PTCM tra cứu thông tin nghề nghiệp tại /personnel bằng API thật, với phạm vi dữ liệu tách khỏi hồ sơ hành chính.

**Đầu vào và điều kiện bắt đầu**

API directory T06, bố cục PersonnelDirectory/primitives và brief UI. Đọc web instructions/README trước khi sửa.

**Phạm vi thực hiện**

1. Nối danh sách, tìm kiếm, bộ lọc, phân trang và chi tiết theo employee_id. Phân trang kỹ năng trong chi tiết riêng; picker danh mục tải đủ trang.
2. Hiển thị công tác có thể null, số năm null/0/lịch sử và tải đúng đơn vị. Kết quả thực hiện/CV ghi chưa hỗ trợ; không dựng số 0, điểm hoặc ngưỡng 80 giờ.
3. Mở menu sau GET directory có quyền theo brief UI; không suy từ role hệ thống hoặc trang đầu danh sách dự án. Khi 401/403/limited hoặc mất trách nhiệm, dọn dữ liệu và hủy GET ngay, kể cả /auth/me tiếp theo lỗi 503.
4. Đóng chi tiết giữ bộ lọc. Dùng AbortSignal/generation để bỏ phản hồi cũ; kiểm bàn phím/focus và màn 375 px. Khi API lỗi, hiển thị lỗi thay vì dữ liệu demo.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| PM/PTCM tìm và reload detail | Dữ liệu được khôi phục từ server; không lộ liên hệ, CV hoặc nội dung dự án khác. |
| Người ngoài quyền mở URL | Dọn nội dung ngay khi mất quyền, kể cả /auth/me chưa thành công; không hiện dữ liệu demo cũ. |
| Số năm lịch sử và nhiều trang kỹ năng | Giữ giá trị và null; trang list/detail độc lập, không suy thiếu kỹ năng từ một trang. |

**Tiêu chí hoàn thành**

- [ ] Adapter/resource tests và pnpm check đạt. Browser/PG kiểm tra cứu, lọc, phân trang, quyền, reload và focus ở 375 px; FR-042 ghi Partial.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T06.
- Blocks: MAS-T10.
- WBS: MAS-07.

**Kiểm tra và bằng chứng**

MAS-DB11 phần tra cứu: browser với backend/PostgreSQL thật; adapter/resource tests chỉ kiểm logic frontend. Chạy cổng `fe` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi).

**Đầu ra bàn giao**

UI tra cứu và checklist kiểm cho T10.

**Ngoài phạm vi**

Hồ sơ HR, CV/kết quả thực hiện và phân công từ directory ngoài ngữ cảnh task.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 5.3 và 6.2–6.3; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 3 và 7; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T07`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T08] Nối UI chọn người, xem tải và xác nhận phân công thủ công

**Mục tiêu**

PTCM chọn người, xem tải và xác nhận phân công lần đầu tại /projects/{id}/assignments. Nháp tối đa 20 công việc và có cách đối soát đúng đợt giao.

**Đầu vào và điều kiện bắt đầu**

API context/candidates/preview/confirm/lookup T06, workspace/primitives và brief UI.

**Phạm vi thực hiện**

1. Dùng list task PST và GET context. Giữ lựa chọn qua các trang, tối đa 20 task; chọn tất cả chỉ áp dụng trang đang xem. Đổi bộ lọc phải xác nhận bỏ nháp; không tự cắt lựa chọn còn 20.
2. Tra ứng viên theo task, dùng employee_id chính xác khi người đã chọn nằm ngoài trang. Giữ hai fingerprint và nháp cùng phiên; lý do ngoại lệ thuộc đúng task/người. Refresh nền không thay bản đã đọc.
3. Đo byte UTF-8 của payload serialize trước preview/confirm. Nếu vượt 64 KiB, yêu cầu rút ngắn lý do hoặc giảm số task; không cắt nội dung hoặc chia batch. Preview toàn nháp trả tải hiện hành/dự kiến; confirm giữ key UUIDv4 trong bộ nhớ. Khi chưa rõ kết quả, khóa nháp và việc đổi key rồi tra kết quả. RESULT_NOT_FOUND vẫn chưa xác định; chỉ gửi lại thủ công đúng key/payload cũ.
4. Khi đổi phiên/dự án, mất PTCM hoặc limited, dọn dữ liệu/nháp/key và abort request cũ, kể cả /auth/me tiếp theo lỗi 503. Hủy không POST; nháp/key không vào localStorage hoặc URL.
5. Kiểm dialog, xác nhận bỏ nháp, Escape/focus và màn 375 px. Phân biệt đang tải, lỗi, rỗng; chưa có thao tác gợi ý nhân sự.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| 1/20/21 task hoặc chọn qua nhiều trang | Giữ nháp qua trang và đúng số lượng tối đa 20; không chọn toàn bộ kết quả lọc. |
| Bản nền đổi, thiếu lý do cho ngoại lệ kỹ năng bắt buộc hoặc người nhận không còn đủ điều kiện | Cả batch thất bại; hiển thị lỗi để người dùng sửa, không tự đổi người hoặc before. |
| Timeout/lookup chưa có hoặc reload mất key | Tiếp tục đối soát, không tự gửi lại hoặc lấy ASSIGNED làm bằng chứng batch của mình đã commit. |

**Tiêu chí hoàn thành**

- [ ] pnpm check, adapter/resource và browser/PG kiểm preview, xác nhận, đối soát, stale, 20/21 task, phiên và màn 375 px. Payload/key không được ghi vào URL/storage.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T06.
- Blocks: MAS-T10.
- WBS: MAS-08.

**Kiểm tra và bằng chứng**

MAS-DB11 phần phân công: browser với backend/PG thật, hai tab và lỗi có kiểm soát. HTTP giả chỉ kiểm adapter/resource. Chạy cổng `fe` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi).

**Đầu ra bàn giao**

UI chọn người, nháp, xác nhận và đối soát cho T10.

**Ngoài phạm vi**

Engine/điểm gợi ý, thay/thu hồi phân công. Nhánh giao đầu MANUAL chưa hoàn thành toàn FR-045/046.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 6.3–6.5; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 3–5 và 7–8; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T08`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T09] Nối UI bắt đầu dự án, việc cá nhân và thông báo giao việc

**Mục tiêu**

PM bắt đầu dự án và nhân viên nhận thông báo, xem việc đã được giao. MAS chưa có thao tác thực hiện task.

**Đầu vào và điều kiện bắt đầu**

API Start/my-tasks/thông báo T06, panel hiện có và brief UI MAS.

**Phạm vi thực hiện**

1. Nối Bắt đầu dự án tại overview theo quyền PM và trạng thái hiện hành. Có xác nhận; mất phản hồi thì GET project để đối soát, không tự gửi lại hoặc bắt đầu task.
2. Nối /my-tasks list/detail theo task_id và phiên. Dự án PLANNING hiển thị chưa bắt đầu; sau PM Start vẫn chỉ đọc, không mở quyền toàn dự án.
3. Mở allowlist TASK_ASSIGNED/TASK. GET task chính chủ có quyền thành công rồi mở đúng task/đóng panel và gửi own-read. Lỗi read không chặn task đã được phép mở; retry read thủ công. Giữ filter/page/count và thông báo hồ sơ/kỹ năng.
4. Dọn dữ liệu riêng tư, GET/read đang chờ khi đổi phiên, mất quyền hoặc limited; bỏ phản hồi cũ. Kiểm Escape, click ngoài, nút đóng, focus, màn 375 px và regression shell.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Confirm thật, nhận thông báo rồi PM Start | Thông báo mở đúng task. Sau PM Start project đổi trạng thái, task vẫn ASSIGNED; owner tải lại vẫn đọc được. |
| Link cũ hoặc own GET/read503 | Không mở nội dung ngoài quyền hoặc báo read thành công giả; own-read riêng vẫn theo quyền. |
| Chỉ mở panel hoặc mất phiên | Mở panel không đổi trạng thái đọc; đổi phiên phải xóa cache người trước. |

**Tiêu chí hoàn thành**

- [ ] pnpm check và browser/PG kiểm xác nhận thật, người nhận mở thông báo, PM Start và đọc việc. Thông báo hồ sơ/kỹ năng và kiểm quyền vẫn hoạt động.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T06.
- Blocks: MAS-T10.
- WBS: MAS-09.

**Kiểm tra và bằng chứng**

MAS-DB11 phần Start/my-tasks/thông báo: giao việc bằng thao tác confirm thật rồi kiểm browser; fixture chỉ đọc không thay ca xuyên luồng. Chạy cổng `fe` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi).

**Đầu ra bàn giao**

UI F3 và checklist cho T10, đầu vào cho thực hiện/nghiệm thu. API MAS chỉ đọc việc hiện giao; quyền đọc đóng góp/kết quả sau DONE và kết thúc lượt giao cần được bổ sung ở đợt tiếp nhận.

**Ngoài phạm vi**

Polling/email, sự kiện project Start mới và Start/Pause/Resume/log/nộp của task.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 6.6–6.8; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 4–5 và 7; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T09`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

### [MAS-T10] Kiểm xuyên luồng và bàn giao demo phân công ngày 17/12

**Mục tiêu**

Bàn giao demo tra cứu và phân công thủ công chạy lại được, kèm kết quả kiểm, FR coverage và các giới hạn còn lại.

**Đầu vào và điều kiện bắt đầu**

UI T07/T08/T09, backend đầy đủ, PostgreSQL 18 test đã xác minh quyền sở hữu và tài khoản tổng hợp đủ vai.

**Phạm vi thực hiện**

1. Kiểm browser: tra cứu, task PST, ứng viên, nháp/preview, xác nhận, thông báo, PM Start, my-tasks, reload/logout/Back. Dùng năng lực chính thức MSK và task tạo qua PST.
2. Kiểm nguyên tử cả đợt, ngoại lệ kỹ năng bắt buộc, giới hạn 20/21, chọn qua trang, stale, quyền/limited, mất phản hồi/lookup và race adapter thật theo MAS-DB01 đến MAS-DB12. Dùng lại bằng chứng còn khớp nguồn.
3. Đối chiếu 10 method/path MAS, 58 route hiện có và sự kiện thông báo với router/canonical/Swagger. Ghi riêng kết quả kiểm tĩnh, HTTP, PostgreSQL và browser.
4. Cập nhật runbook, fixture/tài khoản, cleanup, flow demo và FR Partial. Bàn giao schema/head thực tế, thứ tự khóa, fingerprint, tải, kiểu kết quả/lỗi và fixture cho gợi ý lẫn thực hiện/nghiệm thu theo delivery-plan. Ghi giới hạn giao đầu MANUAL và đọc việc hiện giao. Lỗi mới liên kết task gốc hoặc Bug; không mở thêm phạm vi để kịp lịch.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Batch thành công và một dòng lỗi | Các bản ghi assignment/task/history/notification/key cùng được lưu hoặc cùng rollback; không có kết quả thành công một phần. |
| Chạy lại/dọn | Có hướng dẫn, tài khoản tổng hợp, nguồn và kết quả cleanup; không đưa bí mật/dữ liệu cá nhân vào bằng chứng. |
| Báo phạm vi | FR-042/045/049 và thông báo ghi Partial đúng phạm vi; chưa nhận engine, execution, tra cứu kết quả hoặc CV. |

**Tiêu chí hoàn thành**

- [ ] Có kết quả Go/PG/FE/kiểm tĩnh/browser, ma trận MAS-DB, FR coverage và cleanup. Lỗi chặn đã sửa và kiểm lại.

**Phụ thuộc và cách thực hiện**

- Is blocked by: MAS-T07, MAS-T08, MAS-T09.
- Blocks: —.
- WBS: MAS-10.

**Kiểm tra và bằng chứng**

MAS-DB01 đến MAS-DB12: ghi nguồn/revision của bằng chứng dùng lại và phần chưa chạy. Chạy cổng `all` tại [mục 4](#4-cổng-kiểm-theo-phạm-vi). E2E cần browser với backend/PostgreSQL thật, không lấy mock thay kết quả xuyên luồng.

**Đầu ra bàn giao**

Runbook, ma trận bằng chứng/FR và demo 17/12; đầu vào cho gợi ý, thực hiện/nghiệm thu tới 30/12. Triển khai hai nhánh tiếp nối thuộc đợt sau MAS.

**Ngoài phạm vi**

Code execution/CV/scorer, Neon/deploy và thao tác Git/Jira Done tự động.

**Tham chiếu**

[Proposal](backend-manual-assignment.md) mục 2–3 và 7–9; [canonical](../api/manual-assignment.openapi.json); [SQL/test plan](backend-manual-assignment-sql-plan.md) mục 7–8; các ca MAS-DB tương ứng; [brief UI](../design/manual-assignment-ui.md); [FR/AC](../product/functional-requirements.md); [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `MAS-T10`; nguồn `docs/proposals/backend-manual-assignment-tickets.md`.

## 4. Cổng kiểm theo phạm vi

`static`: tại gốc, kiểm bộ thiết kế và các nguồn đã đọc:

```sh
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-manual-assignment.md --tickets docs/proposals/backend-manual-assignment-tickets.md --openapi docs/api/manual-assignment.openapi.json --sql-plan docs/proposals/backend-manual-assignment-sql-plan.md --source docs/design/manual-assignment-ui.md --source docs/ai/delivery-plan.md --source .claude/docs/project_task_assignment_workflow.md --source .claude/docs/ai_recommendation_workflow.md --source .claude/docs/work_effort_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-project-contract.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-swagger.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Kiểm cấu trúc/ref/WBS/link không thực thi SQL/HTTP hoặc thay review nghiệp vụ. Với VS Code dùng bundle `webview-out`, đặt `MERMAID_PREVIEW_DIR` theo [hướng dẫn parser](../../.agents/skills/datn-feature-planning/references/checks.md#mermaid) trước khi chạy; không cài dependency để kiểm sơ đồ.

`pg`: thêm Go và PostgreSQL thật; chỉ sau runner xác minh major18/owner/đích test sở hữu. Tại gốc:

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Bổ sung package test mới nếu ngoài danh sách trên. Suite DB chạy tuần tự, không `DATABASE_URL`/`.env`/Neon hoặc bỏ guard để làm xanh. Race dùng hai connection/barrier xác định; ghi rõ adapter thật hay thao tác ghi kiểm soát riêng, không lấy phần kiểm soát đó thay bằng chứng adapter. Cleanup theo [runner](../../scripts/authdb/README.md), ghi lệnh thực/môi trường/kết quả/từng giới hạn.

`fe`: thêm tại `web/`: `pnpm check` và browser backend/PostgreSQL test thật, dữ liệu tổng hợp. Kiểm [brief UI](../design/manual-assignment-ui.md) với màn 375px, focus, phiên và kết quả chưa rõ; adapter HTTP giả chỉ chứng minh logic frontend. Đọc [quy trình UI](../ai/ui-testing.md) trước dùng công cụ, điều phối browser/DB luân phiên.

`all`: chạy các cổng trên theo thứ tự phù hợp, ghép browser/PG với thao tác ghi thật; ghi nguồn/revision của bằng chứng dùng lại. Lỗi gây có kiểm soát và outage vật lý là hai mức kiểm khác nhau. Không ghi log key/secret/credential/PII hoặc mặc định commit/push/Jira Done từ ticket.

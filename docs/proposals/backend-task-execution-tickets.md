# Bộ ticket: thực hiện công việc và nghiệm thu

Bộ TEX gồm 9 ticket, nhận việc khi các phụ thuộc đã bàn giao. Mã TEX-T01 tới TEX-T09 dùng để truy vết thiết kế, chưa phải mã Jira. Chưa có estimate/remaining/actual; công sức thiết kế đã làm không tính vào remaining. Mục tiêu demo 24/12 và đóng tính năng 26/12 theo [delivery-plan](../ai/delivery-plan.md) cần được đối chiếu với tiến độ thực tế.

## 1. Epic

**Summary:** Nhân viên thực hiện, nộp kết quả và PTCM nghiệm thu công việc

Nhân viên bắt đầu, tạm dừng, tiếp tục công việc trong dự án đang triển khai rồi nộp tóm tắt và link minh chứng tùy chọn. PTCM đối chiếu tiêu chí, yêu cầu chỉnh sửa hoặc nghiệm thu. Nhân viên xem được các lần nộp và đóng góp sau DONE. Mỗi lần nộp hoặc quyết định được lưu cùng thông báo trong một giao dịch. Nhật ký rỗng vẫn được nộp và nghiệm thu; đợt này chưa có giao diện tạo/sửa/xóa nhật ký, tải tệp, giao lại hoặc engine gợi ý.

## 2. Rank và mapping WBS

| Rank | Mã nguồn | WBS | Is blocked by |
| --- | --- | --- | --- |
| 1 | TEX-T01 | TEX-01 | — |
| 2 | TEX-T02 | TEX-02 | TEX-T01 |
| 3 | TEX-T03 | TEX-03 | TEX-T02 |
| 4 | TEX-T04 | TEX-04 | TEX-T02 |
| 5 | TEX-T05 | TEX-05 | TEX-T03, TEX-T04 |
| 6 | TEX-T06 | TEX-06 | TEX-T03, TEX-T04, TEX-T05 |
| 7 | TEX-T07 | TEX-07 | TEX-T06 |
| 8 | TEX-T08 | TEX-08 | TEX-T06 |
| 9 | TEX-T09 | TEX-09 | TEX-T07, TEX-T08 |

T03/T04 và T07/T08 có thể làm song song theo từng cặp; tối đa hai task triển khai. DB và browser dùng chung kiểm luân phiên. T03/T04 thống nhất ports và giao thức khóa trước khi sửa phần chung.

## 3. Task

### [TEX-T01] Bàn giao contract, SQL plan và brief thực hiện/nghiệm thu

**Mục tiêu**

Bàn giao cùng một bộ nguồn để migration, API và hai UI triển khai đúng luồng đã chốt.

**Đầu vào và điều kiện bắt đầu**

Proposal TEX-A01 tới TEX-A06, canonical 13 thao tác mới, SQL/test plan và brief UI. Quân đã xác nhận URL và cách nhập minh chứng ngày 20/12/2026. Nguồn đối chiếu là main beb20ce, schema dự kiến ở head 10.

**Phạm vi thực hiện**

1. Đối chiếu proposal, canonical, SQL plan, brief và tickets về quyền chính chủ/PTCM, chuyển trạng thái, biên nhận nộp và quyền đọc sau DONE. Giữ API MAS/PST/PCA tại nguồn hiện có; 13 thao tác TEX vẫn planned.
2. Bàn giao các đầu vào T02 cần xác minh: chủ sở hữu DB, phiên bản migration, sai lệch schema, phân công MAS phải bảo toàn, dữ liệu work_logs cũ và các đối tượng phụ thuộc. Đường nâng TEX chỉ nhận work_logs rỗng; có dữ liệu thì dừng để bàn giao mapping riêng. Kiểm trước dirty và kiểm lại trong DDL.
3. Ghi phiên bản nguồn, kết quả review, lệnh kiểm tĩnh và giới hạn để các task sau dùng lại.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Nguồn thiết kế thống nhất | 13 thao tác planned, 9 WBS và các phụ thuộc/URL/FR khớp nhau. |
| Legacy chưa xác minh | T02 nhận điều kiện dừng; chưa nhận DB đã nâng hoặc TEX đã chạy. |

**Tiêu chí hoàn thành**

- [ ] Proposal, canonical, SQL plan, brief và mapping 9 WBS nhất quán; kiểm tĩnh đạt và nhiệm vụ tiếp nhận rõ.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: —.
- Blocks: TEX-T02.
- WBS: TEX-01.

**Kiểm tra và bằng chứng**

Chạy cổng static tại [mục 4](#4-cổng-kiểm-theo-phạm-vi), đối chiếu sơ đồ, nguồn và mapping WBS. Task này chỉ kiểm thiết kế, không chạy DB hoặc browser.

**Đầu ra bàn giao**

Bộ thiết kế và phiên bản nguồn cho T02–T09.

**Ngoài phạm vi**

Code/scaffold, DB/migration, Jira và thao tác Git tự động.

**Tham chiếu**

[Proposal](backend-task-execution.md) mục 1, 3, 4 và 9; [canonical](../api/task-execution.openapi.json) toàn bộ; [SQL/test plan](backend-task-execution-sql-plan.md) mục 1 và 8; [brief UI](../design/task-execution-ui.md) mục 1. Cách bàn giao theo [workflow](../ai/workflow.md).

**Truy vết nhập Jira:** `TEX-T01`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T02] Nâng schema lần nộp và snapshot, bảo toàn phân công hiện có

**Mục tiêu**

Cấp schema cho thực hiện/nghiệm thu, bảo toàn các lượt phân công, mã công việc và dữ liệu các miền đã bàn giao.

**Đầu vào và điều kiện bắt đầu**

Bộ thiết kế T01 và runner PostgreSQL 18 test hiện có. Xác minh đúng DB test, chủ sở hữu và head dự kiến 000010 trước khi chạy. DB có phân công MAS thật và dự án đã được PM bắt đầu vẫn phải nâng được.

**Phạm vi thực hiện**

1. Thêm migration 000011, giữ nguyên migration 1 tới 10. Kiểm chủ sở hữu, phiên bản, dirty, sai lệch schema và dependency trước khi đánh dấu dirty; kiểm lại dưới khóa trong DDL. Chỉ nâng work_logs rỗng; có dữ liệu thì dừng để bàn giao mapping riêng, ngoài T02. Không yêu cầu toàn miền D04 rỗng.
2. Nâng bảng log rỗng sang liên kết assignment, đơn vị phút và deleted_at theo SQL mục 2. Tạo task_submissions với khóa ngoại ghép đúng người/lượt/task, bản chụp v2, nhóm trường kết luận và ràng buộc chỉ một ACCEPTED mỗi task. Phân biệt SQL NULL với JSON null; không dùng riêng review_result NULL để xác định một lần đang chờ.
3. Đối chiếu trước/sau các ID, hash, phiên, dữ liệu chính thức, đề nghị, key/thông báo MAS, lịch sử và bộ đếm mã task. Kiểm down/up trên DB case dùng một lần, dữ liệu/dependency xuất hiện sau preflight, lỗi giữa DDL và metadata dirty theo driver.
4. Cập nhật seed, localdev, migrate, nơi dùng schema và fixture theo head mới; giữ fixture lịch sử. Bàn giao fixture IN_PROGRESS có nguồn để T04 kiểm độc lập khi T03 chưa xong. Chưa tạo API nhập giờ, bảng lịch sử/hiệu chỉnh nhật ký hoặc engine.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Có dữ liệu MAS hợp lệ | Nâng được và giữ nguyên liên kết, kể cả user_id khác employee_id. |
| Log legacy/drift/dependency lạ | Dừng trước dirty hoặc dưới guard DDL; không xóa, đoán mapping hoặc force version. |
| Snapshot/review/FK sai hoặc down có dữ liệu TEX | Constraint/down guard từ chối, không mất dữ liệu. |

**Tiêu chí hoàn thành**

- [ ] TEX-DB01 tới TEX-DB03 có kết quả PG thật cho ràng buộc, bảo toàn dữ liệu, guard, down/up, lỗi DDL và dirty; regression các miền đạt.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T01.
- Blocks: TEX-T03, TEX-T04.
- WBS: TEX-02.

**Kiểm tra và bằng chứng**

Chạy cổng pg tại [mục 4](#4-cổng-kiểm-theo-phạm-vi), đối chiếu dữ liệu trước/sau và metadata. Dùng migration thật; DDL dựng tay không thay bằng chứng nâng cấp.

**Đầu ra bàn giao**

Migration 11, fixture rỗng và fixture có MAS; fixture IN_PROGRESS có nguồn cùng guard cho T03/T04.

**Ngoài phạm vi**

Chuyển dữ liệu log legacy, Neon, CRUD effort, workflow nghiệp vụ HTTP/UI.

**Tham chiếu**

[SQL/test plan](backend-task-execution-sql-plan.md) mục 1, 2, 6 và TEX-DB01 tới TEX-DB03; [proposal](backend-task-execution.md) mục 5.2 và 7. Bảo toàn phân công theo [SQL MAS](backend-manual-assignment-sql-plan.md).

**Truy vết nhập Jira:** `TEX-T02`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T03] Triển khai bắt đầu, tạm dừng, tiếp tục và đọc đóng góp chính chủ

**Mục tiêu**

Người đang được giao thực hiện đúng trạng thái; người đã kết thúc lượt vẫn đọc đúng đóng góp của mình.

**Đầu vào và điều kiện bắt đầu**

Schema và fixture T02, ports auth và giao thức MAS. Thống nhất kiểu task, assignment và lịch sử trạng thái mới nhất với T04 trước khi làm song song.

**Phạm vi thực hiện**

1. Viết service, ports và repository cho Bắt đầu/Tạm dừng/Tiếp tục, GET execution và danh sách/chi tiết đóng góp. Chỉ người hiện được giao, không là PTCM cùng dự án, được thao tác khi dự án IN_PROGRESS; tạm dừng có lý do.
2. Dưới khóa, kiểm dự án trước, so expected_assignment_id/expected_status_history_id rồi mới kiểm trạng thái nguồn. last_status_history_id từ GET là giá trị expected tương ứng. Hai tab cùng bản đọc hoặc trạng thái đổi đi rồi quay lại (ABA) phải trả STALE_TASK cho lệnh cũ. Trạng thái và lịch sử lưu cùng giao dịch; không tạo giờ, timer, thông báo hoặc audit trùng.
3. Dùng projection riêng cho việc đang giao và lượt đã kết thúc; không trả nội dung của lượt người sau hoặc mở toàn dự án. GET execution trả đủ chi tiết và người giao từ assignment trong cùng snapshot, không buộc UI ghép GET chi tiết MAS. Count và danh sách cùng snapshot; lọc chính xác task_id để mở deep link sau DONE.
4. Phân loại lỗi dữ liệu cũ, trạng thái, quyền, DB, hủy yêu cầu và commit chưa rõ cho tầng HTTP dùng tiếp. Service độc lập với HTTP và pgx.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| PLANNING/không đúng người/PTCM cùng dự án | Không thực hiện hoặc lộ dữ liệu ngoài quyền. |
| Hai tab cùng Bắt đầu hoặc Tạm dừng/Tiếp tục rồi quay lại trạng thái cũ | Chỉ một lệnh dùng đúng bản đọc thành công; lệnh cũ nhận STALE_TASK trước lỗi trạng thái nguồn. |
| DONE, đổi phiên hoặc mở lượt người khác | Chỉ đọc đóng góp thuộc lượt của chính mình, không cấp lại quyền thực hiện. |

**Tiêu chí hoàn thành**

- [ ] TEX-DB04 và phần tương ứng của TEX-DB08 tới TEX-DB10 có PG thật cùng unit validation. Lịch sử lưu nguyên tử, quyền đọc lượt đã kết thúc không lộ dữ liệu người khác, thao tác trạng thái không sinh giờ.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T02.
- Blocks: TEX-T05, TEX-T06.
- WBS: TEX-03.

**Kiểm tra và bằng chứng**

Cổng pg tại [mục 4](#4-cổng-kiểm-theo-phạm-vi), ca cạnh tranh dùng hai connection và barrier. T03 có thể dùng fixture lượt đã kết thúc để kiểm đọc, phải ghi rõ nguồn; T05/T09 kiểm lại sau khi adapter nghiệm thu thật kết thúc lượt.

**Đầu ra bàn giao**

Ports đổi trạng thái/đọc dữ liệu, kiểu kết quả/lỗi và fixture cho T05/T06.

**Ngoài phạm vi**

HTTP/UI, ghi/sửa nhật ký, reassign/unassign và thay đổi trạng thái ngoài Start/Pause/Resume.

**Tham chiếu**

[Proposal](backend-task-execution.md) TEX-A01/A02; [SQL/test plan](backend-task-execution-sql-plan.md) mục 3, 4.1, 4.2 và TEX-DB04/08/09/10; [canonical](../api/task-execution.openapi.json) các operation execution, Start/Pause/Resume và contributions; [FR-049/050, CR-001/002](../product/functional-requirements.md).

**Truy vết nhập Jira:** `TEX-T03`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T04] Triển khai nộp kết quả, snapshot và đối soát theo key

**Mục tiêu**

Nộp kết quả không tạo bản trùng khi gửi lại, giữ nguyên lịch sử và tra được kết quả khi mất phản hồi.

**Đầu vào và điều kiện bắt đầu**

Schema T02, phân công và PM Start thật từ MAS, giao thức khóa và kiểu dùng chung đã thống nhất với T03. Nếu T03 chưa bàn giao, dùng fixture IN_PROGRESS có nguồn của T02 để kiểm submit độc lập; ghi rõ đây chưa phải bằng chứng adapter Start.

**Phạm vi thực hiện**

1. Viết service, ports và repository cho nộp, tra biên nhận, danh sách/chi tiết lần nộp. Danh sách lấy theo task_id; assignment_id thu hẹp về một lượt trong quyền, chính chủ chỉ đọc lượt của mình. Tóm tắt bắt buộc và URL http/https tùy chọn theo canonical; không nhận actor, status hoặc log_snapshot từ client.
2. Chụp nhật ký hiệu lực đúng assignment thành snapshot v2, kể cả rỗng. Nội dung lần nộp giữ nguyên khi nhật ký thay đổi về sau; không lưu tổng trùng hoặc tạo log giả.
3. Dùng key UUIDv4 chữ thường trong 24 giờ; hash từ payload có kiểu sau chuẩn hóa. Kiểm quyền rồi tra key trước dữ liệu cũ/trạng thái. Key cùng payload trả biên nhận cũ sau trả sửa hoặc DONE; khác payload/hết hạn trả đúng lỗi. Với key mới, kiểm dự án, bản đã đọc rồi trạng thái nguồn theo thứ tự đã chốt.
4. Lưu lần nộp, PENDING_REVIEW và lịch sử, thông báo PTCM, key và biên nhận cùng giao dịch. Người nhận bị khóa/limited/inactive không chặn nộp nếu liên kết đúng; không cho nộp thay.
5. Khi tra biên nhận, khóa người thao tác và kiểm quyền trên lượt giao trước ledger. RESULT_NOT_FOUND vẫn là kết quả chưa rõ. Kiểm key trùng/khác, một lần đang chờ, bản cũ, bản chụp nhật ký và lỗi ở từng bước ghi hoặc commit.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Nộp hợp lệ với nhật ký rỗng hoặc có dữ liệu | Một lần nộp và thông báo; giữ đặc tả và lượt giao; task chờ nghiệm thu. |
| Gửi lại cùng key sau khi có kết luận, hoặc key mới khi đang chờ | Trả biên nhận cũ hoặc lỗi xung đột theo contract; không thêm lần nộp/thông báo. |
| Lỗi ghi DB, thông báo, key hoặc commit chưa rõ | Rollback toàn bộ khi xác định thất bại; nếu chưa rõ kết quả thì trả loại lỗi riêng, không tự chạy lại. |

**Tiêu chí hoàn thành**

- [ ] TEX-DB05/06 và phần tương ứng của TEX-DB08 tới TEX-DB10 có PG thật. Validation, hash, dữ liệu lưu và dữ liệu đọc thống nhất; service không import HTTP hoặc pgx.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T02.
- Blocks: TEX-T05, TEX-T06.
- WBS: TEX-04.

**Kiểm tra và bằng chứng**

Cổng pg tại [mục 4](#4-cổng-kiểm-theo-phạm-vi); ca cạnh tranh dùng hai connection, barrier và adapter submit thật. Có thể dùng fixture IN_PROGRESS từ T02 khi T03 chưa xong. Khi chưa có adapter T05, T04 dùng fixture quyết định có nguồn để kiểm replay sau trả sửa/DONE; ghi rõ giới hạn này. T05/T09 phải kiểm lại Start, submit, trả sửa hoặc nghiệm thu rồi replay bằng adapter thật. Writer log test chỉ chứng minh bản chụp, chưa chứng minh chức năng tạo/sửa/xóa nhật ký.

**Đầu ra bàn giao**

Ports nộp/đọc/tra kết quả, biên nhận và fixture cho T05/T06.

**Ngoài phạm vi**

HTTP/UI, sửa lần nộp cũ, tải tệp, tích hợp GitHub và tạo/sửa/xóa nhật ký.

**Tham chiếu**

[Proposal](backend-task-execution.md) TEX-A03/A04/A05 và mục 6.2; [SQL/test plan](backend-task-execution-sql-plan.md) mục 2.2, 4.3 và TEX-DB05/06/08/09/10; [canonical](../api/task-execution.openapi.json) submit, submission-result và đọc submissions; [FR-051, CR-001/002](../product/functional-requirements.md).

**Truy vết nhập Jira:** `TEX-T04`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T05] Triển khai giao dịch PTCM nghiệm thu hoặc yêu cầu chỉnh sửa

**Mục tiêu**

PTCM quyết định một lần trên kết quả đã nộp. Trả sửa giữ lượt giao mở; nghiệm thu kết thúc đúng lượt và giảm tải công việc.

**Đầu vào và điều kiện bắt đầu**

Use cases và fixture T03/T04; lần nộp thật có bản chụp nhật ký, task PENDING_REVIEW. Giao thức khóa các bên tham gia theo SQL TEX/MAS.

**Phạm vi thực hiện**

1. Viết hàng chờ theo dự án và service, ports, repository cho nghiệm thu/trả sửa. Kiểm lại PTCM hiện hành, phiên thường và mọi đóng góp của người duyệt trên task để chặn tự nghiệm thu, kể cả lượt cũ hoặc nhiều vai trò.
2. Khóa task, lượt giao và lần nộp; kết luận đã có không được sửa. Trả sửa phải có lý do, lưu REJECTED, đưa task về IN_PROGRESS, ghi lịch sử và thông báo người nộp cùng giao dịch. Nộp lại tạo ID mới.
3. Nghiệm thu lưu ACCEPTED, DONE/accepted_at, ended_at/ended_by/end_reason của lượt giao, lịch sử và thông báo cùng giao dịch. Giữ current_assignee cuối và đặc tả đã khóa; không tự hoàn thành dự án, cộng kỹ năng hoặc giờ làm.
4. Hoàn thiện guard chỉ định PTCM của PST: chặn người còn nhận task mở hoặc có đóng góp vào đầu ra còn phải nghiệm thu; cho phép lịch sử task đã kết thúc. Không thêm giao diện giao lại hoặc người duyệt thay.
5. Kiểm hai lệnh nghiệm thu, nghiệm thu cạnh tranh trả sửa, đổi PTCM/quyền/cờ, tự nghiệm thu từ lượt cũ và liên kết người gửi/nhận. Dùng adapter thật, hai connection và barrier; gây lỗi tại từng bước ghi, thông báo và commit.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Trả sửa, nộp lại rồi nghiệm thu | Giữ lần cũ chỉ đọc và đúng người/thời điểm kết luận; DONE kết thúc lượt, task không còn tính tải. |
| Hai tab quyết định hoặc người duyệt từng thực hiện đầu ra | Chỉ một quyết định thành công; lệnh còn lại nhận lỗi đã xử lý, người tự duyệt bị từ chối quyền; không có thông báo trùng. |
| Người nộp bị khóa/limited hoặc nhật ký rỗng | PTCM vẫn quyết định nếu đủ quyền; trạng thái người nhận và thiếu nhật ký không tự chặn nghiệm thu. |

**Tiêu chí hoàn thành**

- [ ] TEX-DB07 và phần tương ứng của TEX-DB08 tới TEX-DB10 đạt PG thật. Không có port sửa kết luận đã lưu; hàng chờ/count cùng snapshot; guard chỉ định PTCM và regression PST đạt.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T03, TEX-T04.
- Blocks: TEX-T06.
- WBS: TEX-05.

**Kiểm tra và bằng chứng**

Cổng pg tại [mục 4](#4-cổng-kiểm-theo-phạm-vi). Kiểm ca cạnh tranh với adapter T03/T04, chỉ định PTCM và xác nhận phân công thật. Kiểm chuỗi Start, submit, trả sửa hoặc nghiệm thu rồi replay key nộp bằng adapter thật, khép phần T04 chỉ kiểm bằng fixture. Dữ liệu lượt cũ dựng để kiểm phải ghi là fixture, chưa phải bằng chứng đã có chức năng giao lại.

**Đầu ra bàn giao**

Ports quyết định/hàng chờ và fixture cho T06; bằng chứng kết thúc lượt thật để kiểm lại quyền đọc đóng góp chính chủ.

**Ngoài phạm vi**

HTTP/UI, thay/thu hồi người thực hiện, mở lại DONE, thêm phạm vi dưới yêu cầu sửa, hiệu chỉnh giờ và vòng đời dự án.

**Tham chiếu**

[Proposal](backend-task-execution.md) TEX-A01/A02 và mục 6.3; [SQL/test plan](backend-task-execution-sql-plan.md) mục 4.4 và TEX-DB07 tới TEX-DB10; [canonical](../api/task-execution.openapi.json) queue, accept và request-changes; [FR-052](../product/functional-requirements.md); [UC004 và trách nhiệm PTCM](../../.claude/docs/project_task_assignment_workflow.md).

**Truy vết nhập Jira:** `TEX-T05`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T06] Nối 13 API thực hiện/nghiệm thu và mở rộng thông báo backend

**Mục tiêu**

Cung cấp API dùng PostgreSQL thật cho UI nhân viên và PTCM; giữ các luồng auth/OAP/PCA/MSK/PST/MAS và khung thông báo đang hoạt động.

**Đầu vào và điều kiện bắt đầu**

Ports, kiểu kết quả/lỗi T03 tới T05 và canonical TEX; middleware auth/CSRF, composition root và router hiện có.

**Phạm vi thực hiện**

1. Nối đủ 13 method/path của canonical. Handler chỉ đọc đầu vào, dựng DTO, gọi service và ánh xạ lỗi; không query DB. API đọc việc đang giao MAS và task PST giữ ở canonical gốc.
2. Kiểm phiên thường, quyền chính chủ/PTCM, ID ngoài quyền và allowlist của DTO/query. Mọi POST kiểm Content-Type, Origin/CSRF, JSON strict, key JSON trùng, Unicode và body 64 KiB thực đọc. Riêng submit kiểm header UUIDv4 key; lookup nhận key trong body theo canonical. Giữ trần 8 KiB của các route cũ tương ứng.
3. Mở validator, service, DTO và phép đọc PG cho ba sự kiện TEX với resource TASK_SUBMISSION trước khi nối phần ghi thông báo. Canonical PCA tiếp tục giữ GET/read duy nhất. Message không chứa tóm tắt, link, nhật ký, lý do hoặc thông tin liên hệ.
4. Kiểm HTTP với PG cho trả lại/tra biên nhận, dữ liệu cũ, lần đã có kết luận, no-store và không Set-Cookie. Giữ phân loại lỗi timeout, request bị hủy và commit chưa rõ; Swagger chỉ xuất thao tác đã nối.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Chính chủ, PTCM, vai trò khác và phiên limited | Đúng 401/403/404 theo nguồn; không mở quyền nhờ Admin hoặc lộ dữ liệu ngoài phạm vi. |
| Body 65536/65537 byte không Content-Length, JSON/media/query/key sai | Đúng 400/403/413/415 trước khi ghi; giữ giới hạn route cũ. |
| Gửi lại cùng key, lỗi DB hoặc commit chưa rõ | Đúng status, DTO và mã lỗi; không báo thành công giả, phát cookie hoặc nhân thông báo. |

**Tiêu chí hoàn thành**

- [ ] TEX-DB10/11 phần 13 route và hai API thông báo mở rộng có HTTP với PG thật; danh sách route, router, Swagger và regression khớp canonical.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T03, TEX-T04, TEX-T05.
- Blocks: TEX-T07, TEX-T08.
- WBS: TEX-06.

**Kiểm tra và bằng chứng**

Cổng pg và static tại [mục 4](#4-cổng-kiểm-theo-phạm-vi). Đối chiếu canonical và route inventory bằng kiểm HTTP/PG; Swagger hiển thị được chưa chứng minh API chạy đúng. Kiểm hai lệnh Start dùng cùng bản đọc và tìm kiếm đủ 150 ký tự sau trim, kể cả đầu vào có padding.

**Đầu ra bàn giao**

13 API, DTO, mã lỗi và backend thông báo tương thích cho T07/T08/T09.

**Ngoài phạm vi**

UI, endpoint nhập giờ/upload hoặc thao tác ngoài canonical.

**Tham chiếu**

[Canonical TEX](../api/task-execution.openapi.json) toàn bộ; [canonical thông báo PCA](../api/profile-change-approval.openapi.json); [SQL/test plan](backend-task-execution-sql-plan.md) mục 4.5, 5 và TEX-DB10/11; [proposal](backend-task-execution.md) mục 6.4; [bảo mật](../../.claude/docs/security.md).

**Truy vết nhập Jira:** `TEX-T06`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T07] Nối UI nhân viên thực hiện, nộp và xem đóng góp sau nghiệm thu

**Mục tiêu**

Nhân viên thực hiện công việc trên dữ liệu thật, đọc các lần nộp và giữ quyền xem đóng góp sau DONE.

**Đầu vào và điều kiện bắt đầu**

API T06, màn việc cá nhân MAS, ResultPanel/SubmissionHistory và thành phần giao diện dùng chung. Đọc web/AGENTS và brief TEX trước sửa.

**Phạm vi thực hiện**

1. Nối Bắt đầu/Tạm dừng/Tiếp tục và form nộp tại /my-tasks?task_id=id. Danh sách đang giao giữ API MAS; chi tiết chỉ GET execution TEX. Nếu execution trả 404, tra đóng góp theo task_id để mở lượt đã kết thúc trong quyền; không thay bằng demo hoặc workspace dự án.
2. Giữ nháp và cặp expected history/assignment qua refresh nền cùng phiên. Key và payload chỉ ở bộ nhớ; hủy không POST. Tóm tắt, link, Unicode, số code point và byte body theo canonical.
3. Hiển thị lỗi validation, bản cũ và kết quả chưa rõ. Cho tra biên nhận theo key, không tự gửi lại hoặc đổi key. Nếu đã có biên nhận nhưng GET chi tiết lỗi, giữ biên nhận và báo chưa tải được chi tiết; không nói giao dịch đã rollback.
4. Dọn dữ liệu, nháp và các yêu cầu đọc/tra đang chờ khi mất quyền, limited hoặc đổi phiên, kể cả khi me tiếp theo lỗi 503. Kiểm xác nhận bỏ nháp, Escape, focus, màn 375 px, tải lại và Back.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Bắt đầu, tạm dừng, tiếp tục, nộp rồi tải lại | Trạng thái và các lần nộp khớp server; không sinh giờ hoặc sửa bản chụp cũ. |
| PTCM trả sửa hoặc nghiệm thu | Nộp lại tạo ID mới, kết luận cũ vẫn đọc được; DONE mở đúng lượt đóng góp đã kết thúc. |
| Mất phản hồi, đổi phiên hoặc mở deep link | Không báo thành công khi chưa rõ, tự gửi lại hoặc giữ dữ liệu phiên cũ; chỉ hiển thị dữ liệu từ GET có quyền. |

**Tiêu chí hoàn thành**

- [ ] Adapter/resource tests và pnpm check đạt. Browser với PG thật kiểm đủ F1, đóng góp sau DONE, bản cũ, kết quả chưa rõ, phiên và màn 375 px; không lưu payload/key vào URL hoặc storage.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T06.
- Blocks: TEX-T09.
- WBS: TEX-07.

**Kiểm tra và bằng chứng**

Cổng fe tại [mục 4](#4-cổng-kiểm-theo-phạm-vi), dùng adapter nộp/quyết định thật; phối hợp T08 khi kiểm browser. Adapter gọi HTTP giả chỉ kiểm logic frontend.

**Đầu ra bàn giao**

F1 UI và checklist cho T09.

**Ngoài phạm vi**

UI nhật ký/hiệu chỉnh/tải tệp, thiết kế lại toàn frontend, mở lại DONE hoặc tự nghiệm thu.

**Tham chiếu**

[Brief UI](../design/task-execution-ui.md) mục 1, 2, 3, 5, 6 và 7; [proposal](backend-task-execution.md) TEX-A06; [canonical](../api/task-execution.openapi.json) các API chính chủ; [FR-049/050/051](../product/functional-requirements.md); [web instructions](../../web/AGENTS.md).

**Truy vết nhập Jira:** `TEX-T07`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T08] Nối UI PTCM đối chiếu đầu ra và quyết định nghiệm thu

**Mục tiêu**

PTCM đối chiếu đúng lần nộp với tiêu chí của công việc và xem được lịch sử các vòng chỉnh sửa.

**Đầu vào và điều kiện bắt đầu**

API T06, workspace/chi tiết PST, thành phần hàng chờ/dialog hiện có và brief TEX. Quyền lấy từ API server.

**Phạm vi thực hiện**

1. Nối hàng chờ trong workspace và chi tiết tại /projects/{id}?view=structure&task_id=id. Hàng chờ phân trang riêng, không chỉ lọc một trang task PST. Đóng chi tiết giữ bộ lọc và trang đang xem.
2. Đọc tiêu chí/đặc tả đã khóa, đúng người và lượt thực hiện, nội dung/minh chứng/bản chụp của lần nộp. Lịch sử phân trang theo task_id phải mở được sau DONE và reload khi hàng chờ không còn dòng. Nhật ký rỗng không chặn nghiệm thu; không thêm phạm vi hoặc cho PM duyệt chỉ nhờ vai trò PM.
3. Form trả sửa bắt buộc lý do; nghiệm thu có nhận xét tùy chọn. Giữ submission_id đã đọc qua refresh. Hiển thị lỗi tự nghiệm thu, đã có kết luận, dữ liệu cũ hoặc mất quyền; kết quả chưa rõ được đối soát bằng GET, không tự POST lại.
4. Dọn ngay dữ liệu ngoài quyền và nháp, hủy yêu cầu đang chờ và bỏ phản hồi cũ khi vai trò/trách nhiệm/limited thay đổi, kể cả khi me tiếp theo lỗi 503. Kiểm dialog, focus và màn 375 px.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Trả sửa, nộp lại rồi nghiệm thu | Đúng người, thời điểm và kết luận của từng lần nộp; giữ kết quả cũ. |
| Hai tab, người duyệt từng làm task hoặc PTCM bị thay | Từ chối quyết định không còn hợp lệ, hiển thị rõ lỗi dữ liệu cũ/quyền; không tự gửi lại. |
| Nhật ký rỗng hoặc người nộp bị khóa | Không tự đặt thêm điều kiện chặn quyết định ngoài contract. |

**Tiêu chí hoàn thành**

- [ ] Adapter/resource tests và pnpm check đạt. Browser với PG thật kiểm F2, hai tab, quyền/phiên, kết quả chưa rõ, focus, màn 375 px và regression navigation.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T06.
- Blocks: TEX-T09.
- WBS: TEX-08.

**Kiểm tra và bằng chứng**

Cổng fe tại [mục 4](#4-cổng-kiểm-theo-phạm-vi), ít nhất hai tab quyết định với backend và PG thật. Guard/store demo không chứng minh quyền server.

**Đầu ra bàn giao**

F2 UI và checklist cho T09.

**Ngoài phạm vi**

Người nghiệm thu riêng hoặc PM duyệt thay, ghi giờ, giao lại, thêm phạm vi, hoàn thành/đóng dự án và thiết kế lại frontend.

**Tham chiếu**

[Brief UI](../design/task-execution-ui.md) mục 1, 4, 5, 6 và 7; [proposal](backend-task-execution.md) TEX-A01/A06; [canonical](../api/task-execution.openapi.json) task-reviews, submissions và hai quyết định; [FR-052](../product/functional-requirements.md); [web instructions](../../web/AGENTS.md).

**Truy vết nhập Jira:** `TEX-T08`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

### [TEX-T09] Ghép thông báo và bàn giao demo thực hiện/nghiệm thu

**Mục tiêu**

Bàn giao demo chạy lại được từ phân công tới thực hiện, nộp, trả sửa, nộp lại và nghiệm thu.

**Đầu vào và điều kiện bắt đầu**

UI F1/F2 từ T07/T08, backend thông báo T06 và MAS đã bàn giao; tài khoản tổng hợp đủ vai trò và runner PG test.

**Phạm vi thực hiện**

1. Mở allowlist UI cho ba sự kiện TEX với resource TASK_SUBMISSION. GET lần nộp có quyền, mở đúng URL và lần nộp rồi mới đánh dấu đọc. Mở panel không tự đọc; mất quyền tài nguyên vẫn cho đánh dấu thông báo chính chủ riêng. Hủy/dọn yêu cầu read khi đổi phiên.
2. Kiểm browser từ xác nhận phân công và PM bắt đầu dự án. Nhân viên thực hiện, tạm dừng/tiếp tục rồi nộp; PTCM nhận thông báo và trả sửa; nhân viên nhận kết quả, nộp lại và được nghiệm thu. Sau đó đối chiếu đóng góp, tải, reload và Back theo brief mục 7. Kiểm thông báo PCA/MSK/MAS/TEX cùng tồn tại, bộ lọc/count, focus và màn 375 px.
3. Tổng hợp TEX-DB01 tới TEX-DB12, 13 method/path và hai API thông báo; chạy regression Go/PG/FE/static. Xác nhận có bằng chứng replay key nộp sau trả sửa và DONE bằng adapter thật. Dùng lại bằng chứng còn khớp nguồn, ghi ngày, phiên bản và phân biệt adapter thật với lỗi được tạo có kiểm soát.
4. Cập nhật runbook hiện hữu, tài khoản demo, cách dọn, FR coverage, giới hạn và đầu vào cho gợi ý. FR-049 vẫn chưa đủ mọi biến thể thay/hủy chưa có luồng ghi; đợt này không chứng minh chức năng nhật ký, PerfScore hoặc gợi ý.

**Hành vi và tình huống cần đạt**

| Tình huống | Kết quả mong đợi |
| --- | --- |
| Nghiệm thu rồi đọc đóng góp và tải sau DONE | Một kết luận/thông báo, lượt giao kết thúc; giữ current_assignee cuối, quyền đọc đóng góp còn và tải giảm đúng. |
| Dữ liệu cũ, mất quyền, lỗi mạng/DB hoặc commit chưa rõ | Không lưu một phần, báo thành công giả, tự gửi lại hoặc lộ dữ liệu cũ; ghi bằng chứng đúng loại kiểm. |
| Chạy lại và dọn môi trường | Có lệnh, tài khoản tổng hợp và bước đổi vai; ghi kết quả dọn cùng các ca chưa kiểm. |

**Tiêu chí hoàn thành**

- [ ] Có kết quả Go/PG/FE/contract/harness và browser F1 tới F3; runbook và bảng FR/bằng chứng truy được phiên bản nguồn, các phần đã đạt và chưa kiểm.
- [ ] Diff đã được review; lỗi chặn đã sửa và kiểm lại. Bàn giao lệnh, kết quả, môi trường và giới hạn theo [workflow](../ai/workflow.md).

**Phụ thuộc và cách thực hiện**

- Is blocked by: TEX-T07, TEX-T08.
- Blocks: —.
- WBS: TEX-09.

**Kiểm tra và bằng chứng**

Cổng all tại [mục 4](#4-cổng-kiểm-theo-phạm-vi). Kiểm browser bằng agent-desktop với PG thuộc runner sở hữu, suite DB chạy tuần tự. Adapter giả không thay bằng chứng lưu DB; ngắt socket có kiểm soát không được ghi thành DB outage thực.

**Đầu ra bàn giao**

Runbook, demo và bằng chứng cho luồng nhân viên, PTCM và thông báo; đầu vào cho nhánh gợi ý và bàn giao ngày 30/12.

**Ngoài phạm vi**

Công thức gợi ý, nhập/hiệu chỉnh nhật ký, tải tệp, hoàn thành dự án, deploy/Neon và tự động thao tác Jira/Git.

**Tham chiếu**

[Proposal](backend-task-execution.md) mục 2, 3 và 7; [SQL/test plan](backend-task-execution-sql-plan.md) mục 5 và ma trận TEX-DB01 tới TEX-DB12; [brief UI](../design/task-execution-ui.md) mục 6 và 7; [FR coverage](../product/functional-requirements.md); [delivery-plan](../ai/delivery-plan.md); [workflow bàn giao](../ai/workflow.md).

**Truy vết nhập Jira:** `TEX-T09`; nguồn `docs/proposals/backend-task-execution-tickets.md`.

## 4. Cổng kiểm theo phạm vi

`static`, tại gốc repo. Chọn parser Mermaid local tin cậy theo [hướng dẫn](../../.agents/skills/datn-feature-planning/references/checks.md); nếu không tìm tự động được thì đặt MERMAID_PREVIEW_DIR trỏ tới thư mục bundle trước khi chạy:

```sh
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-task-execution.md --tickets docs/proposals/backend-task-execution-tickets.md --openapi docs/api/task-execution.openapi.json --sql-plan docs/proposals/backend-task-execution-sql-plan.md --source docs/design/task-execution-ui.md --source docs/api/profile-change-approval.openapi.json --source docs/ai/delivery-plan.md --source .claude/docs/project_task_assignment_workflow.md --source .claude/docs/work_effort_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-project-contract.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-swagger.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Dùng parser Mermaid từ bundle VS Code đã cài, không thêm dependency. Cổng static kiểm cấu trúc, ref, liên kết, WBS và cú pháp sơ đồ; vẫn cần review nghiệp vụ, chưa chứng minh runtime.

`pg`: thêm Go và PostgreSQL thật. Tại gốc, kiểm môi trường trước; chỉ sau runner xác nhận PG18 test sở hữu mới chạy integration tuần tự:

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
```

Bổ sung package test mới vào lệnh khi cần. DB tests chỉ dùng runner, không lấy DATABASE_URL/.env/Neon hoặc schema dựng tay thay migration. Ca cạnh tranh dùng hai connection và barrier, không sleep ngẫu nhiên; ghi rõ adapter thật hay writer test cùng giới hạn. Dọn theo [runner](../../scripts/authdb/README.md), trong đúng phạm vi đã giao. Phân biệt lỗi tạo có kiểm soát với outage vật lý; commit chưa rõ không được tự chạy lại.

`fe`: tại `web/` chạy `pnpm check` và adapter/resource tests. Kiểm browser với backend/PG thật, dữ liệu tổng hợp theo [brief](../design/task-execution-ui.md). Dùng agent-desktop theo [hướng dẫn UI](../ai/ui-testing.md) để kiểm bàn phím, focus, Escape, bấm ngoài, xác nhận bỏ nháp và màn 375 px. HTTP giả chỉ kiểm logic frontend. Ghi bước, kết quả, nguồn, môi trường, cách dọn và phần chưa chạy.

`all`: toàn bộ cổng trên, browser F1 tới F3 dùng các luồng ghi thật, ma trận TEX-DB01 tới TEX-DB12 và FR, cùng regression các miền. Chỉ dùng lại bằng chứng còn khớp nguồn; giữ ngày/commit của lần kiểm cũ. Runbook giữ cách chạy, evidence giữ kết quả và giới hạn. Bàn giao và cập nhật trạng thái công việc theo [workflow](../ai/workflow.md).

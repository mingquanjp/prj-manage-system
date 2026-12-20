# SQL và kiểm thử thực hiện/nghiệm thu

Nguồn: [proposal TEX](backend-task-execution.md), [canonical](../api/task-execution.openapi.json), [dictionary5A](../design/database-step5a-core-dictionary-2026-10-14.md) mục 6 và 8 đến 11, [SQL MAS](backend-manual-assignment-sql-plan.md), [baseline](../business-baseline-2026-10-12.md). Tài liệu đối chiếu main `beb20ce`, dự kiến schema ở phiên bản 000010. Đây là kế hoạch thiết kế; chưa chạy PostgreSQL hoặc migration TEX.

## 1. Preflight và bảo toàn

Migration mới dự kiến mang số 000011; giữ nguyên các migration từ 000001 đến 000010. Trước khi driver đánh dấu dirty, runner phải xác minh PostgreSQL 18 thuộc quyền sở hữu, phiên bản schema, trạng thái dirty, sai lệch schema và các dependency. DDL kiểm lại các điều kiện đó dưới khóa. Không force version hoặc dùng DATABASE_URL, .env hay Neon thay runner test.

Đường nâng cấp nhận dữ liệu MAS hợp lệ đang có trong projects, tasks và assignments, kể cả dự án IN_PROGRESS do PM Start và task ASSIGNED. Các key, thông báo và lịch sử cũ được giữ nguyên.

Đối chiếu người hiện được giao trên task với lượt giao đang mở, first_assigned_at, trạng thái và lịch sử. Nếu không khớp thì dừng để review mapping; không tự đóng hoặc mở assignment để chữa dữ liệu. Cũng phải dừng khi có dữ liệu work_logs legacy, bảng task_submissions ngoài bộ nguồn, trạng thái execution hoặc accepted_at không có nguồn, hay dependency lạ. TEX giữ nguyên dữ liệu và schema recommendation legacy; việc chúng tồn tại không xác nhận engine đã được triển khai.

Khóa DDL theo inventory hiện có. Sau khi khóa và trước ALTER, kiểm lại các quan hệ, index, FK, trigger, function và view. Dùng barrier để kiểm trường hợp dữ liệu hoặc dependency được thêm giữa preflight và DDL.

Kiểm cả DB rỗng và DB đã có dữ liệu hợp lệ của auth, OAP, PCA, MSK, PST và MAS. So sánh trước và sau nâng cấp: ID và liên kết user khác employee, hash, session, dữ liệu chính thức, request, key, thông báo, assignment, mã task và counter, ngày, estimate, tiêu chí, requirements và lịch sử. Identity phải cấp tiếp đúng; không reset sequence.

## 2. Schema tiến thêm

### 2.1. work_logs

Chỉ nâng work_logs khi bảng rỗng và khớp inventory. Thay các cột legacy task_id, employee_id, hours_spent, work_note và source bằng assignment_id tham chiếu assignments, work_date DATE, duration_minutes INT từ 1 đến 1440, description TEXT có nội dung, over_daily_limit_reason và deleted_at có thể NULL, cùng created_at và updated_at. Giữ timelog_id và identity. Chỉ bỏ cột legacy sau khi guard đạt; không tự chuyển giờ sang phút hoặc đoán lượt giao. Đợt này chưa tạo endpoint nhập giờ, seed nhật ký sản phẩm hay bảng history và correction.

Giữ UQ(timelog_id,assignment_id) và index(assignment_id,work_date) WHERE deleted_at IS NULL theo dictionary; kiểm index tương đương trước khi thêm. FK không dùng CASCADE để xóa lịch sử. Constraint tại bảng chỉ kiểm cấu trúc; service effort sau này kiểm ngày và tổng thời lượng của một employee trong ngày. Test TEX có thể dùng writer kiểm soát để tạo log đúng cấu trúc, nhưng phải ghi rõ chưa có adapter nhập nhật ký thật.

### 2.2. task_submissions

| Cột | Kiểu và ràng buộc |
| --- | --- |
| submission_id | INT identity PK |
| assignment_id,task_id,employee_id | INT NOT NULL; FK ghép tới assignments(assignment_id,task_id,employee_id), không CASCADE |
| submitted_by | INT NOT NULL FK users, service so employees.user_id đúng người nộp |
| submitted_at | TIMESTAMPTZ NOT NULL server |
| result_summary | TEXT NOT NULL, chuẩn TEX-A03, từ 1 đến 2000 code point |
| evidence_links | JSONB NOT NULL default []; mảng có tối đa 10 chuỗi URL theo canonical |
| log_snapshot | JSONB NOT NULL; schema_version=2 và mảng logs hợp lệ |
| review_result | TEXT nullable, ACCEPTED hoặc REJECTED |
| reviewed_by_employee_id | INT nullable FK employees |
| reviewed_at | TIMESTAMPTZ nullable, không trước submitted_at |
| review_comment | TEXT nullable; REJECTED bắt buộc từ 1 đến 2000 code point; ACCEPTED tùy chọn, tối đa 2000 |

CHECK nhóm review yêu cầu tất cả trường đều NULL, kể cả comment, hoặc có đủ result, reviewer, time và comment theo từng kết quả. Dùng `(predicate) IS TRUE` để SQL UNKNOWN không vượt qua ràng buộc. Các CHECK của summary, links và snapshot phải phân biệt SQL NULL với JSON null và kiểm đúng kiểu object, array, number, string.

Object snapshot chỉ có schema_version và logs. Mỗi phần tử logs có đủ các trường timelog_id, assignment_id, work_date, duration_minutes, description và over_daily_limit_reason, đúng kiểu đã quy định. ID và phút là số nguyên dương, ngày ISO hợp lệ; trường lý do có thể NULL. assignment_id của từng dòng phải bằng assignment cha. Snapshot không chứa source, employee, task hoặc tổng thời lượng riêng.

Service dựng snapshot bằng kiểu dữ liệu có cấu trúc và sắp work_date,timelog_id tăng dần; client không gửi JSON snapshot. Function và CHECK trong DB chỉ kiểm contract cố định này, không dựng JSON framework hoặc truy vấn bảng trong CHECK.

Tạo UQ(submission_id,assignment_id) cho liên kết minh chứng kỹ năng về sau; index(task_id,submitted_at DESC,submission_id DESC) và index(assignment_id,submitted_at DESC,submission_id DESC). Partial unique(task_id) WHERE review_result='ACCEPTED' bảo vệ mỗi task chỉ có một kết quả đạt. Không đặt unique cho mọi dòng review_result IS NULL vì lần nộp chưa kết luận của task bị hủy về sau vẫn phải được giữ. Khóa task và assignment cùng điều kiện PENDING_REVIEW bảo vệ lần nộp đang chờ; các port ghi không cho chèn thêm khi chưa có quyết định.

ID, lượt giao, nội dung nộp và snapshot được giữ nguyên. Các port chỉ cho nhóm review chuyển từ NULL sang kết luận một lần; không sửa hoặc xóa kết luận đã có và actor cũ. Kiểm bất biến qua mọi port ghi của ứng dụng, không mô tả thành bảo vệ trước SQL quản trị ngoài ứng dụng. Lịch sử chỉ được thêm. Không tạo audit_events trùng chuyển trạng thái, lần nộp hoặc quyết định đã được lưu ở bảng nghiệp vụ.

### 2.3. tasks và assignments

Dùng lại enum trạng thái, accepted_at, first_assigned_at, current_assignee_id và lịch sử đã có. Kiểm schema head 10 có PAUSED và CANCELLED trước khi dùng, không sửa enum từ giả định về migration 1. Không thêm current_assignment_id hoặc task.version.

Khi DONE, giữ current_assignee_id cuối. Server dùng cùng thời điểm quyết định để ghi accepted_at và bộ ended_at, ended_by, end_reason='DONE' của assignment. Bộ kết thúc chỉ ghi một lần, không sửa khi đọc hoặc thay PTCM. Tải vẫn tính bằng SUM estimate theo trạng thái MAS; DONE không tính tải dù còn giữ người cuối.

Giữ schema idempotency và các FK recommendation hiện có. Dùng namespace TEX_SUBMIT, phạm vi task và định dạng scope, key theo repository đã bàn giao; không tạo ledger thứ hai.

## 3. Đọc và projection

Mỗi GET dùng transaction chỉ đọc REPEATABLE READ để kiểm quyền, đếm tổng, lấy trang dữ liệu, trạng thái mới nhất và snapshot nhất quán. Kiểm lại phiên thường từ DB; dùng ID để giữ thứ tự ổn định khi timestamp bằng nhau. Trang mặc định là 1, mỗi trang 20 dòng và tối đa 100 dòng; page là int32 dương, offset tính bằng int64. Chuỗi q được trim Unicode, giới hạn 150 code point và tìm theo nghĩa literal. Từ chối ID hoặc bộ lọc lạ, lặp. Trang rỗng vẫn trả total đúng và items[]. Không JOIN roles làm nhân dòng.

| Phép đọc | Quyền và nguồn |
| --- | --- |
| GET execution | Chính chủ lượt đang mở khớp current_assignee; trả thông tin task, đặc tả, assignment_id, assigned_at, assigned_by, last_status_history_id và allowed_actions trong cùng snapshot. assigned_by lấy từ assignment đã lưu, không từ PTCM hiện hành; UI không cần ghép GET chi tiết MAS |
| GET danh sách và chi tiết đóng góp | Actor là employee của assignment đã kết thúc; lọc task_id để mở deep link sau DONE. Chi tiết có đặc tả đã khóa và mốc giao, kết thúc đúng lượt; không trả lượt hiện hành của người sau hoặc task khác |
| GET danh sách submissions theo task | PTCM hiện hành đúng project đọc mọi lần nộp của task, kể cả DONE sau reload; chính chủ chỉ đọc các assignment của mình. Bộ lọc assignment_id tùy chọn phải cùng task và trong quyền; không có hoặc ngoài quyền trả 404. PM-only và Director không được đọc từ vai trò đó |
| GET submission | Quyền như dòng trên; trả snapshot, summary, links, quyết định và đặc tả để đối chiếu, không trả nhật ký hiện hành hoặc dữ liệu hành chính |
| GET hàng chờ của project | PTCM hiện hành, project IN_PROGRESS; chỉ lấy submission chưa review của task PENDING_REVIEW và lượt mở khớp current_assignee. Không lọc một trang tasks PST để dựng toàn bộ hàng chờ |

Lịch sử chuyển trạng thái được ghi cùng thao tác và kiểm tại PostgreSQL. API đợt này chỉ trả last_status_history_id làm điều kiện bản đã đọc. UI hiển thị mốc giao, kết thúc và các lần nộp, quyết định đúng assignment. Bảng lịch sử chưa có FK tới lượt giao; timestamp trùng không đủ để phân quyền toàn bộ timeline. Đợt này không thêm cột boundary, snapshot trạng thái hoặc helper chia đoạn lịch sử cho timeline.

Điều kiện phiên của người review chỉ áp cho actor đang quyết định. Người nộp hoặc người nhận bị inactive, locked, limited sau khi nộp không làm đầu ra mất hiệu lực hay chặn PTCM quyết định. Hệ thống không cấp phiên thay; chính chủ vẫn cần phiên hợp lệ để đọc dữ liệu của mình.

## 4. Giao thức khóa và mutation

### 4.1. Thứ tự chung

Trước transaction, đọc ID của actor, người thực hiện hoặc người nộp, PTCM hiện hành và người nhận qua employees.user_id. Dữ liệu đọc trước chỉ xác định tập cần khóa, không thay kiểm quyền sau khóa. Trong READ COMMITTED, thứ tự là users theo ID tăng dần, employees tăng dần, project, task, assignments theo ID, submissions theo ID, logs theo ID, rồi ghi ledger và notification mới. Không khóa catalog, group hoặc official khi use case không dùng đến.

Khóa employee của actor và người thực hiện để phối hợp với MAS confirm và các writer effort về sau. Mọi đường ghi log phải giữ cùng thứ tự employee, project, task và assignment trước khi ghi; nhờ đó submit không bỏ sót log vừa commit.

Sau khóa, kiểm lại phiên, liên kết của actor, PTCM trên project và lượt giao hiện hành. Nếu liên kết chuyển sang ID ngoài tập đã khóa thì rollback và trả 409 REFERENCE_CONFLICT; không xin thêm khóa user sau project hoặc tự gửi lại thao tác. Có thể bỏ người không dùng khỏi tập trước khi khóa, nhưng các nhánh vẫn theo cùng thứ tự. Khóa project và task phải tương thích với PST appoint, MAS Start và confirm. Quyền đã bị thu hồi trước lúc lấy khóa phải được kiểm từ DB, không lấy principal phía client làm kết luận cuối.

### 4.2. Start/Pause/Resume

GET trả assignment_id và last_status_history_id; client giữ chúng thành expected_assignment_id và expected_status_history_id trong lệnh. Sau khi kiểm quyền chính chủ và liên kết, loại người đang là PTCM cùng dự án, server kiểm theo thứ tự:

1. Project phải IN_PROGRESS; nếu không, trả 409 INVALID_PROJECT_STATE.
2. Lượt giao hiện hành phải còn mở và khớp expected_assignment_id; dòng lịch sử trạng thái mới nhất phải khớp expected_status_history_id. Khác bản đã đọc trả 409 STALE_TASK.
3. Trạng thái nguồn phải đúng thao tác: Start từ ASSIGNED, Pause từ IN_PROGRESS, Resume từ PAUSED. Sai trạng thái trả 409 INVALID_TASK_STATE.

Vì kiểm bản đã đọc trước trạng thái nguồn, tab cũ nhận STALE_TASK ngay cả khi tab khác vừa thực hiện cùng thao tác. Pause bắt buộc reason; Start và Resume không nhận reason hoặc trường ngoài contract. Cập nhật trạng thái và lịch sử cùng transaction; giữ nguyên accepted_at và bộ ended, không sinh log, thông báo hoặc audit. Hai tab dùng cùng bản đã đọc chỉ một thao tác thắng; chuỗi Pause rồi Resume quay về trạng thái cũ vẫn làm bản trước đó stale.

### 4.3. Submit và receipt

Kiểm phiên và quyền sở hữu expected assignment trước khi tra ledger; cho phép replay lượt đã kết thúc của chính actor. Khóa actor để tuần tự hóa thao tác với ledger. Key đã tồn tại được xử lý trước khi kiểm project, bản đã đọc và trạng thái nguồn. Receipt phải trỏ đúng actor, task và assignment; replay không yêu cầu task còn IN_PROGRESS, assignment còn mở hoặc người nhận vẫn đủ điều kiện review.

Với key mới, sau quyền và liên kết, kiểm project IN_PROGRESS trước, rồi so expected assignment và latest history, cuối cùng kiểm task IN_PROGRESS theo cùng thứ tự lỗi tại mục 4.2. PTCM hiện hành phải có liên kết user đúng và không xung đột tự nghiệm thu. Locked, limited hoặc inactive của người nhận không chặn nộp; trạng thái đó chỉ chặn họ thao tác review. Liên kết thiếu hoặc đổi ngoài tập đã khóa làm rollback và trả 409 REFERENCE_CONFLICT, không tự chọn PM thay.

Hash theo TEX-A04; chuẩn hóa summary và links một lần bằng thư viện chuẩn, giữ thứ tự links và không tự gửi lại transaction. Cùng transaction phải ghi submission với log_snapshot từ các log hiệu lực đúng lượt, task PENDING_REVIEW, lịch sử, TASK_SUBMITTED tới user của PTCM hiện hành và receipt trong ledger. Lỗi ở bất kỳ bước nào rollback toàn bộ. Submit mới trả 201, replay trả 200; response có idempotent_replay kiểu bool cùng ID và thời điểm cũ. GET submission trả quyết định hiện hành riêng, không sửa receipt đã lưu.

POST tra receipt là phép đọc có body và vẫn kiểm Origin, CSRF. Khóa actor trước ledger để chờ submit đang giữ khóa đó. Trong cùng transaction, kiểm actor có assignment hiện hành hoặc đã kết thúc thuộc task_id trước khi tra key; task không có hoặc ngoài quyền trả 404. Ledger sau đó phải khớp actor, task, key và assignment của chính actor. Không yêu cầu assignment còn mở hoặc project còn IN_PROGRESS.

Chỉ trả 409 RESULT_NOT_FOUND khi task đã qua kiểm quyền nhưng key chưa tồn tại. Kết quả này chưa chứng minh rollback vì phép tra có thể đến trước submit. Key hết hạn trả 409 IDEMPOTENCY_KEY_EXPIRED; không xóa ledger hoặc tự mở key mới.

### 4.4. Review

Khóa người tham gia, project, task, assignment và submission. Actor phải có phiên thường, là PTCM hiện hành và không có assignment đóng góp nào trên task đang xét, kể cả lượt cũ; không được review kết quả của mình. Sau kiểm quyền, nếu submission đã có kết luận thì trả 409 SUBMISSION_ALREADY_REVIEWED và giữ nguyên quyết định, lịch sử, thông báo. Nếu chưa có kết luận, submission phải là lần đang chờ của task PENDING_REVIEW, project IN_PROGRESS và assignment hiện hành đang mở. Trường hợp lệch trả 409 STALE_SUBMISSION hoặc INVALID_PROJECT_STATE theo canonical.

Request-changes yêu cầu reason từ 1 đến 2000 code point sau trim. Ghi REJECTED cùng reviewer, time, comment; đổi task về IN_PROGRESS, thêm lịch sử và thông báo TASK_CHANGES_REQUESTED tới submitted_by. Giữ accepted_at và bộ ended NULL; current_assignee, first_assigned và đặc tả không đổi. Nộp lại tạo ID mới, giữ kết luận của lần cũ.

Accept có comment tùy chọn. Cùng commit ghi ACCEPTED với reviewer, time, comment; task DONE và accepted_at; bộ ended của assignment có actor user, end_reason DONE; lịch sử và TASK_ACCEPTED. Giữ người được giao cuối. Nghiệm thu không tự tăng mức kỹ năng, đổi project sang COMPLETED hoặc tính effort từ thời gian đã trôi qua.

Guard PST appoint dùng cùng khóa project, task và employee. Chặn người đang nhận task mở hoặc có đóng góp vào đầu ra còn phải nghiệm thu; lịch sử task đã kết thúc không cấm họ được chọn PTCM về sau. Review kiểm lại mọi assignment liên quan task. Kiểm cạnh tranh giữa appoint, submit, review và confirm bằng adapter thật; không thêm reviewer hoặc tự phục hồi PTCM cũ.

### 4.5. Lỗi và log

Lỗi trước commit đã xác nhận rollback không được để lại receipt, thông báo, trạng thái hoặc lịch sử ghi dở. Hết hạn chờ pool, query, SQL 57014 hoặc DB không khả dụng trả 503 SERVICE_UNAVAILABLE theo nguồn. Dữ liệu không nhất quán hoặc lỗi SQL chưa phân loại trả 500 INTERNAL_ERROR; không đưa SQL và lỗi thô vào DTO hay log.

Lỗi commit chưa xác nhận thành công hoặc rollback trả 503 COMMIT_OUTCOME_UNKNOWN bằng kiểu outcome riêng; không gộp với context.Canceled hay timeout chung, không tự retry. Caller hủy trước commit không được ghi ERROR như lỗi DB; hủy trong pha commit cũng không chứng minh rollback. Dùng lại cách phân loại đã sửa ở MAS khi phù hợp, không xây mapper tổng quát mới.

## 5. Thông báo và canonical dùng chung

Canonical PCA là nguồn duy nhất của API GET, đánh dấu đã đọc và schema thông báo đã triển khai. Extension `x-planned-extensions.task-execution` mô tả ba cặp TEX với resource TASK_SUBMISSION; chưa đưa chúng vào enum implemented hoặc Swagger trước T06. T06 mở validator, service, DTO và phép đọc PostgreSQL cho dữ liệu trộn trước khi nối writer, rồi cập nhật canonical và Swagger theo phần đã nối. Không tạo endpoint thông báo trong canonical TEX.

Message dùng mẫu cố định: “Có kết quả công việc chờ nghiệm thu.”, “Kết quả công việc cần chỉnh sửa.”, “Kết quả công việc đã được nghiệm thu.” Không ghi tên, link, summary, log hoặc lý do trong message. ResourceID=submission_id, recipient là user. T07, T08 và T09 phải GET submission có quyền trước, mở URL đã chốt và chọn đúng lần nộp trong state, rồi mới đánh dấu đã đọc. Nếu không mở được tài nguyên, vẫn giữ thao tác đánh dấu thông báo chính chủ riêng. Mở panel, đổi bộ lọc hoặc trang không tự đánh dấu đọc. GET hoặc read trả 503 chỉ cho thử đọc lại thủ công, không gửi lại thao tác nghiệp vụ.

## 6. Down/up, consumer và fixture

Chỉ chạy down trên DB case dùng một lần, có preflight trước dirty và guard dưới khóa. Từ chối nếu task_submissions hoặc work_logs có dòng, có key TEX_SUBMIT, thông báo TEX, trạng thái execution, accepted_at, lịch sử TEX hoặc lượt kết thúc do TEX. Không xóa dữ liệu để vượt guard. Giữ key, thông báo, assignment mở của MAS và project đã PM Start nếu chúng còn hợp lệ với schema 10 và chưa execution.

Kiểm dependency trỏ tới bảng mới, không CASCADE. Down hợp lệ bỏ bảng submissions, đưa log rỗng về schema 10, rồi up bằng migration thật. Fault giữa DDL phải rollback schema và dữ liệu; ghi trạng thái metadata dirty theo kết quả driver, không force version.

Cập nhật seed, localdev, migrate, các test và inventory lên head 11; giữ fixture lịch sử head 10 và checkpoint của người dùng. Tạo dữ liệu tổng hợp qua PST, MAS confirm và PM Start thật. Writer kiểm soát chỉ dùng cho fault, legacy, dữ liệu log, fixture trạng thái T02 hoặc fixture quyết định T04 khi chưa có adapter tương ứng; ghi rõ nguồn và giới hạn.

T02 cung cấp fixture task IN_PROGRESS có nguồn để T04 kiểm submit độc lập khi T03 chưa xong. T04 có thể dùng fixture quyết định có nguồn để kiểm replay sau trả sửa hoặc DONE khi T05 chưa bàn giao; fixture này không chứng minh adapter quyết định. T05 và T09 phải kiểm lại chuỗi Start, submit, trả sửa hoặc nghiệm thu rồi replay bằng adapter thật. Các ca transition, submit và decision từ T03 đến T09 dùng adapter thật của hành vi đang kiểm; fixture chuẩn bị không được mô tả thành bằng chứng cho adapter chưa chạy. Không reset DB root, localdev hoặc Neon; chưa tạo request correction, history effort hay bảng chuẩn bị engine.

## 7. Ma trận TEX-DB

| Mã | Ca cần chứng minh | Task nhận |
| --- | --- | --- |
| TEX-DB01 | Nâng head 10 lên 11; kiểm cột, kiểu, FK, CHECK và index; phân biệt SQL NULL với JSON null, kiểm cấu trúc snapshot | T02 |
| TEX-DB02 | Bảo toàn auth, OAP, PCA, MSK, PST, MAS, counter và mã task; nâng cả DB rỗng và DB có assignment hợp lệ; guard legacy, drift, dependency trước dirty và dưới khóa DDL | T02 |
| TEX-DB03 | Down rồi up trên DB case đủ điều kiện; từ chối dữ liệu TEX hoặc dependency còn dùng; fault DDL và metadata dirty | T02 |
| TEX-DB04 | Start/Pause/Resume và nhiều task đang làm; hai tab, bản đã đọc cũ và ABA; trạng thái cùng lịch sử lưu nguyên tử, không sinh log hoặc giờ | T03 |
| TEX-DB05 | Nộp mới, replay, key xung đột hoặc hết hạn; key cũ được tra trước stale sau trả sửa hoặc DONE; gửi đồng thời cùng hay khác key chỉ có một lần chờ; lookup đến trước và sau submit | T04; T05/T09 kiểm lại replay sau quyết định bằng adapter thật |
| TEX-DB06 | Summary, link, Unicode và body; snapshot rỗng hoặc có dữ liệu, loại log đã xóa và log khác assignment; snapshot cũ giữ nguyên khi writer sửa log | T04 |
| TEX-DB07 | Trả sửa, nộp lại, nghiệm thu; chỉ quyết định một lần; kết thúc assignment, accepted_at, lịch sử và thông báo nguyên tử, không audit trùng; tải giảm sau DONE | T05 |
| TEX-DB08 | Hai connection với barrier: hai accept, accept với trả sửa, hai submit, Pause với submit và thay role, cờ hoặc PTCM; dùng adapter appoint, confirm, submit, review thật | T03 đến T05 |
| TEX-DB09 | Chính chủ lượt hiện hành hoặc đã kết thúc, người kiêm nhiệm, PM-only, Admin, HR, Director và ID ngoài quyền; tổng và trang cùng snapshot; projection không lộ lượt sau | T03 đến T05 |
| TEX-DB10 | Fault từng bước ghi, thông báo và ledger; DB timeout, caller hủy, commit chưa rõ; không lưu dở, tự gửi lại hoặc thành công giả | T03 đến T06 |
| TEX-DB11 | HTTP của 13 route: DTO, bảo mật, query, body 65536 và 65537 byte không Content-Length; thông báo PCA, MSK, MAS, TEX trộn; regression router và Swagger | T06 |
| TEX-DB12 | Browser F1 đến F3 dùng writer thật; hai tab, kết quả chưa rõ, phiên, deep link, 375 px, focus; cleanup và FR coverage | T07 đến T09 |

Kiểm race bằng hai connection và barrier, không sleep ngẫu nhiên. Ghi tên test, package, adapter thật hoặc writer kiểm soát đã dùng. Test thay đổi log chỉ chứng minh snapshot với writer test; CRUD effort vẫn chưa triển khai. Đóng socket sau commit là fault kiểm soát, không phải DB vật lý ngừng hoạt động. Đợt thiết kế không ghi PASS cho các ca runtime này.

## 8. Cổng kiểm và bàn giao

Các lệnh Go, PostgreSQL, frontend và kiểm tĩnh tập trung tại [tickets mục 4](backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi). T02 bàn giao schema và fixture cho T03, T04; hai task này bàn giao port trước T05. T06 bàn giao HTTP và DTO cho hai UI. T09 tổng hợp runbook, phiên bản nguồn, môi trường, lệnh, kết quả, giới hạn và cleanup. Thiết kế không cấp quyền chạy migration hoặc truy cập DB; chỉ ghi kết quả HTTP, PostgreSQL, browser sau khi kiểm thật đúng môi trường.

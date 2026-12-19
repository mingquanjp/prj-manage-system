# Giao diện tra cứu nghề nghiệp và phân công thủ công

Nguồn: [proposal MAS](../proposals/backend-manual-assignment.md), [canonical](../api/manual-assignment.openapi.json), [SQL/test plan](../proposals/backend-manual-assignment-sql-plan.md), [quy trình web](../../web/README.md), [web instructions](../../web/AGENTS.md). Quân xác nhận URL, batch 20 theo trang và phạm vi dữ liệu ngày 11/12/2026. Đây là thiết kế UI; kết quả browser được ghi khi triển khai.

## 1. Màn hình và quyền

| URL | Người dùng / hành vi |
| --- | --- |
| `/personnel` | Phiên thường, hiện có trách nhiệm PM/PTCM ở ít nhất một dự án; tra cứu độc lập, không cấp quyền phân công |
| `/personnel?employee_id=<id>` | Chi tiết nghề nghiệp; đóng detail giữ q/page/page_size/filter của danh sách |
| `/projects/{id}/assignments` | PTCM hiện hành của project PLANNING/IN_PROGRESS; dùng workspace hiện có, PM/Giám đốc/Admin riêng không có thao tác |
| `/my-tasks` | Chính chủ có phiên thường, đọc việc hiện giao; không nhận employee_id từ URL |
| `/my-tasks?task_id=<id>` | GET có quyền rồi mở một task chính chủ; không cấp quyền workspace toàn dự án |

Giữ đích sau login, cổng đổi mật khẩu, nền trung tính/điểm nhấn xanh và primitives hiện có. Mode server dùng adapter và dữ liệu API; không mount store/danh tính demo hoặc thay dữ liệu mẫu khi API lỗi.

/auth/me hiện không trả quyền PM/PTCM theo dự án. Để mở menu tra cứu, khi phiên thường sẵn sàng UI gọi GET `/api/personnel` với page 1 và page_size 1. Kết quả có quyền thành công mới bật menu; danh sách rỗng vẫn cho biết actor được phép tra cứu. Không giữ dữ liệu người trong lần gọi kiểm quyền này. HTTP 403 thì ẩn menu, dọn nội dung/nháp đang mở và abort GET cũ; HTTP 401 xử lý theo phiên. HTTP 503 hiển thị lỗi tải, không suy được cấp quyền hoặc mở dữ liệu cũ. Thực hiện theo phiên/thao tác tải lại, không polling hoặc suy từ role và trang đầu danh sách project. Vào URL trực tiếp vẫn phải GET theo quyền server.

## 2. Tra cứu độc lập

Tái sử dụng bố cục PersonnelDirectory với adapter async riêng. Danh sách gồm mã/tên, công tác có thể null, số task, tổng giờ ước lượng đang nhận và số dự án có việc. Bộ lọc q, department_id, position_id, skill_id, min_level, min_years; hai điều kiện min cần skill_id. Picker danh mục tải đủ trang hoặc tìm kiếm server, không coi100 mục đầu là toàn bộ danh mục. GET phòng ban và vị trí cho phép HR/Admin hoặc người đang giữ trách nhiệm PM/PTCM của ít nhất một dự án, theo chốt tiếp nối DATN-78; server kiểm lại trách nhiệm trong snapshot đọc. Quyền này chỉ phục vụ chọn bộ lọc, không mở menu quản trị, mutation danh mục hoặc GET cấp bậc. Contract hai GET ở [canonical OAP](../api/organization-accounts-profile.openapi.json).

Chi tiết dùng GET directory detail, phân trang kỹ năng chính thức riêng. Hiển thị bốn mức và years: null là "Chưa cung cấp",0 là "0 năm". Dữ liệu lịch sử còn hợp lệ giữ nguyên giá trị, không ép giới hạn input mới hoặc hiển thị note riêng tư. Kết quả thực hiện/CV ghi "Chưa hỗ trợ", không ghi0 đóng góp hoặc dựng nút tệp.

Chi tiết nghề nghiệp không mở hồ sơ HR. Response không có địa chỉ/email/phone/hash/user ID hay nội dung task/project ngoài quyền. Tải là tổng estimate tồn đọng, không phải giờ rảnh, remaining hoặc KPI; chưa có điểm/rank hoặc ngưỡng 80 giờ/hạn 2 project. Tách trạng thái chưa chọn người, đang tải, lỗi và danh sách rỗng.

## 3. Chọn task và đối chiếu ứng viên

PTCM vào từ workspace dự án, dùng GET tasks PST để tìm/lọc/phân trang và GET assignment-context cho task được chọn. Hiển thị trạng thái, tiêu chí, estimate, requirements và can_assign. Chỉ công việc giao đầu đủ điều kiện mới được chọn; task đã frozen/assigned hiển thị lý do. Status PENDING riêng chưa đủ để cho giao.

Ban đầu không chọn task nào. "Chọn tất cả trên trang này" lấy các dòng đủ điều kiện đang hiển thị. Lựa chọn được giữ qua các trang nhưng tổng tối đa 20. Nếu thêm cả trang làm vượt 20, báo người dùng chọn bớt và giữ nguyên nháp, không tự cắt một phần. Đổi filter khi có lựa chọn cần xác nhận bỏ; hủy đổi thì giữ filter/nháp cũ. Hiển thị tổng số đã chọn và những task nằm ngoài trang hiện tại.

Tra ứng viên trong ngữ cảnh từng task, với q/filter/page, đối chiếu requirement/official, kỹ năng bắt buộc thiếu/dưới mức và tải. Nếu người đã chọn nằm ngoài trang đang xem, tra employee_id chính xác ở page 1 để lấy snapshot; không suy người đó thiếu từ trang hiện tại. Danh sách chưa có score/rank/run/Top1. Ứng viên cần user/employee ACTIVE, không limited và không là PTCM chính dự án. GET tra cứu độc lập không thay GET ứng viên đã kiểm quyền task.

Mỗi task chọn một người; một người có thể nhận nhiều task trong nháp. Giữ nguyên task/skill fingerprints từ GET đến khi người dùng chủ động bỏ hoặc tải lại nháp. Refresh nền cùng phiên không đổi before hoặc dựng lại form. Nếu thiếu/dưới mandatory, hiển thị lý do ngoại lệ và yêu cầu 1 đến 2000 ký tự sau trim Unicode khi xác nhận. Ngoại lệ không vượt locked/inactive/limited/PTCM. Thiếu optional được hiển thị nhưng không bắt lý do.

## 4. Preview và xác nhận

POST preview đọc tải hiện hành và tải sau toàn bộ nháp, nhóm theo người và trả thời điểm quan sát. Preview chưa tăng tải thật hoặc giữ chỗ; server kiểm lại spec/skills/quyền khi xác nhận. Đổi người hoặc lý do làm preview cũ hết hiệu lực hiển thị và cần tải preview mới. Preview thành công không tự chọn người hoặc gửi xác nhận.

Trước preview/confirm, đo byte UTF-8 của payload serialize. Tối đa 20 task và lý do hợp lệ riêng vẫn có thể vượt 64 KiB; báo người dùng rút ngắn lý do hoặc giảm số task. Giữ nguyên nội dung đã nhập, không tự chia batch.

Nút "Xác nhận phân công" mở bảng tóm tắt người/task/ngoại lệ/tải. Một lần bấm gửi tối đa 20 dòng với Idempotency-Key UUIDv4 giữ trong bộ nhớ. Key không lấy từ URL/storage hoặc đổi khi mạng lỗi. Chỉ báo thành công khi nhận kết quả xác nhận, hiển thị assignment ID/task rồi tải lại project tasks. Sau giao, đặc tả bị khóa; chưa mở nút thu hồi hoặc thao tác không có API.

Khi một dòng lỗi, giữ nháp và hiển thị index/task đã có quyền; cả đợt chưa được lưu. STALE_DATA hoặc ứng viên không còn đủ điều kiện cần người dùng bỏ/tải lại snapshot và lập nháp mới sau khi đã xác định thao tác thất bại. Không tự đổi người hoặc cập nhật before.

## 5. Mất phản hồi và đối soát

COMMIT_OUTCOME_UNKNOWN, timeout hoặc mất mạng sau gửi đều cần đối soát. UI khóa confirm, đổi key và nháp mới; giữ payload/key trong bộ nhớ. Nút "Kiểm tra kết quả" gọi POST assignment-results chỉ đọc theo key, không tự POST confirm để thử.

- Có record: hiển thị ID/thời điểm của batch đã commit, rồi tải lại trạng thái hiện hành. Record lịch sử không thay dữ liệu task hiện tại.
- RESULT_NOT_FOUND: hiển thị "Chưa xác định được kết quả" và tiếp tục khóa nháp. Phép tra có thể chạy trước confirm hoặc khi confirm chưa tới khóa;404 không chứng minh rollback.
- Người dùng có thể chọn "Gửi lại cùng yêu cầu" sau giải thích. Lần gửi thủ công giữ **đúng key/payload**, vẫn kiểm actor/quyền và thời hạn 24 giờ. Không tự retry. Key hết hạn cần đối soát assignment/history có quyền hoặc liên hệ hỗ trợ trước khi tạo ý định mới.
- Reload/logout làm mất key/nháp. GET sau đó chỉ cho biết task/assignment hiện hành, không chứng minh batch cũ của người này đã thành công chỉ từ ASSIGNED.

Hủy request phía browser không xác nhận DB đã rollback. Các lỗi nghiệp vụ đã xác định thất bại được xử lý khác kết quả chưa rõ. Không phát lại mutation từ effect/focus/pageshow hoặc cơ chế retry GET.

## 6. PM bắt đầu dự án, việc cá nhân và thông báo

PM hiện hành thấy "Bắt đầu dự án" ở overview theo quyền/trạng thái. Chưa có ASSIGNED thì giải thích cần phân công. POST start chỉ gửi từ thao tác xác nhận; thành công đổi project sang IN_PROGRESS, task vẫn ASSIGNED. Start/Pause/Resume/log/nộp của nhân viên chưa thuộc MAS. Mất phản hồi Start cần GET project để đối soát, không tự gửi lại hoặc suy người nào đã Start từ trạng thái đơn.

MyTasks có list/filter/page riêng, detail qua query task_id. Task thuộc project PLANNING hiển thị "Dự án chưa bắt đầu"; sau project Start vẫn chỉ đọc. Detail không có task khác, ghi chú dự án hoặc liên hệ riêng tư. own404 phải dọn nội dung cũ.

Panel giữ filter/page/count/focus hiện có. TASK_ASSIGNED/TASK mở `/my-tasks?task_id=<id>` sau GET chính chủ thành công, rồi mới read/đóng. Mở panel không tự read. Nếu mất quyền tài nguyên, người dùng vẫn có own-read riêng; lỗi GET/read được hiển thị và read chỉ retry thủ công. Giữ thông báo hồ sơ/kỹ năng, chưa thêm sự kiện Start, polling/email hoặc trang thông báo mới.

## Hoàn thiện thao tác — 17/12/2026

Mã công việc mới do backend cấp; UI không nhập hoặc sửa mã, dùng mã trả về từ canonical PST tách khỏi tên. Dữ liệu cũ giữ mã hiện có. Quy tắc cấp số và bảo toàn xem [proposal PST mục5.3](../proposals/backend-project-setup.md#53-task-và-requirements).

Trang phân công dùng tiêu đề gọn, giữ ngữ cảnh mã/tên ở workspace cha và không lặp link Thông tin dự án dưới tab. Start nằm cạnh trạng thái dự án; điều kiện chưa đạt giữ cảnh báo cạnh vùng thao tác. Toast chỉ báo thao tác đã thành công; no-op trung tính, lỗi trường nằm cạnh trường, stale/unknown giữ trên màn và cho GET đối soát theo contract. Login dùng cùng màu xanh/nền trung tính của workspace, giữ đích login và cổng đổi mật khẩu hiện hành.

## 7. Phiên, nháp và khả năng sử dụng

Khi 401/403/limited hoặc mất capability, dọn ngay list/detail/draft/payload/key và abort GET/read đang chờ. /auth/me lỗi 503 tiếp theo không phục hồi dữ liệu ngoài quyền. Dùng generation theo session/project để bỏ phản hồi cũ. Refresh nền cùng phiên giữ nháp; đổi người phải xóa. Nháp và key không lưu trong localStorage/URL. Đóng form, rời route, Back nội bộ và logout có xác nhận bỏ nháp theo convention; nếu browser reload chưa có blocker thì ghi đúng giới hạn.

Label, Tab, Escape, nút đóng, click ngoài và focus theo Dialog hiện có. Bỏ nháp trả focus về trigger; tiếp tục chỉnh thì về field đang sửa. Kiểm viewport 375 px, bảng cuộn trong vùng của nó và vị trí summary/action dùng được. Câu chữ UI dùng tiếng Việt cho người thao tác, không đưa tên package/SQL/key/debug hoặc nhật ký agent lên màn hình.

Browser cần kiểm chuỗi tra cứu, chọn người, preview, xác nhận, nhận thông báo, PM Start và đọc việc; thêm hai tab conflict, chọn qua trang 20/21, mất quyền/limited/me503, stale spec/skill, mất phản hồi, reload/logout/Back. Dùng backend/PostgreSQL thật với dữ liệu tổng hợp. Unit/adapter chỉ chứng minh phần frontend; ca xuyên luồng nằm ở T07 đến T10 và MAS-DB11/12.

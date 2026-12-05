# Ma trận màn hình, dữ liệu và hành động

Ngày 20/10/2026. Đọc cùng [brief](ui-brief.md), [Guidelines](Guidelines.md) và [quy tắc](../../../.claude/docs/domain_rules.md). Các mã UI dưới đây phục vụ kiểm tra thiết kế, không tăng danh mục UC. Một hàng có thể được thể hiện bằng trang, tab hoặc drawer dùng chung.

## 1. Danh mục màn hình

| ID | Màn hình / tư cách | Nội dung và hành động chính | Kiểm tra và trạng thái cần có | Nguồn |
|---|---|---|---|---|
| UI-01 | Tài khoản — Admin | Danh sách tài khoản, username/trạng thái/vai trò; tạo tài khoản kèm hồ sơ; khóa/mở; cấp/thu hồi vai trò | Tạo đồng thời user/employee; không tài khoản mồ côi; bảo vệ Admin active cuối; khóa khẩn cấp không tự bàn giao. Chính sách cấp/reset mật khẩu còn mở | [Quyền](../../../.claude/docs/roles_permissions.md), [quyết định 20/10](../../business-baseline-2026-10-20.md) |
| UI-02 | Hồ sơ nhân sự — HR; góc nhìn Giám đốc theo mục đích | HR xem/cập nhật hành chính, quản lý CV, vô hiệu hóa; Giám đốc xem hồ sơ/căn cứ xét kỹ năng | HR chọn cấp bậc từ job_levels, có thể Chưa cập nhật; không nhập tự do. HR không sửa official skill; Giám đốc không có nút HR từ vai trò Giám đốc. Vô hiệu hóa bị chặn khi còn task/trách nhiệm mở; khác khóa tài khoản | [Hồ sơ](../../../.claude/docs/employee_profile_workflow.md) |
| UI-03 | Hồ sơ cá nhân — chủ hồ sơ | Xem hồ sơ, nút mở đề nghị sửa fullname/phone/address, lịch sử kết quả; email công ty/cơ cấu chỉ đọc | Address thiếu hiện “Chưa cập nhật”/nhắc bổ sung; không xóa trắng. Pending không đổi hồ sơ; HR từ chối có lý do; không thêm rút/bổ sung yêu cầu như luồng kỹ năng | [Hồ sơ](../../../.claude/docs/employee_profile_workflow.md), [API](../../../.claude/docs/api_design.md) |
| UI-04 | Yêu cầu thông tin cá nhân — HR | Danh sách pending/lịch sử; so giá trị hiện tại, trước và đề nghị; chấp thuận/từ chối | Dữ liệu nền đổi thì báo xung đột, không ghi đè. Từ chối cần lý do; chấp thuận có thể không lý do | [Hồ sơ](../../../.claude/docs/employee_profile_workflow.md) |
| UI-05 | CV cá nhân / CV nhân sự — chủ hồ sơ, HR; căn cứ Giám đốc | Upload, danh sách phiên bản, tải theo quyền; chủ hồ sơ xác nhận bản hiện tại; trạng thái trích xuất và retry kỹ thuật | PDF text/DOCX ≤10 MiB; tệp hợp lệ dùng được khi parse lỗi; Nhân viên chủ động upload; HR hỗ trợ qua “Bổ sung CV thay nhân viên”, không chọn hiện tại thay; không nút duyệt/từ chối CV | [CV](../../../.claude/docs/cv_extraction_approval_workflow.md) |
| UI-06 | Yêu cầu kỹ năng — chủ hồ sơ / Giám đốc | Bổ sung/điều chỉnh (suy ADD/UPDATE theo official, không chọn loại/gỡ); kỹ năng, mức/năm theo dữ liệu hiện hành, giải trình; nhiều căn cứ task, tối đa một CV trực tiếp, tệp tùy chọn; bổ sung khi pending, rút, xem quyết định | Không cần task nội bộ; tối đa một pending/người/skill; terminal bất biến; không tự nâng kỹ năng từ CV. Loại/giới hạn tệp ngoài CV chưa chốt | [Kỹ năng](../../../.claude/docs/skill_approval_workflow.md) |
| UI-07 | Xét duyệt kỹ năng MANUAL/CV — Giám đốc | Mã/vị trí/ngày gửi, lịch sử cùng kỹ năng; so official/đề nghị, hướng dẫn mức đề nghị; đóng góp và tình trạng nộp/nghiệm thu hiện ngay; ý kiến chuyên môn trước quyết định; map dòng trích xuất; duyệt/từ chối có lý do | Không tự duyệt; thiếu chuyên môn cần ghi nhận ý kiến ngoài hệ thống; không thêm cấp duyệt. Pending có bổ sung thì màn hình duyệt cũ bị chặn. NO_CHANGE khác APPROVED | [Kỹ năng](../../../.claude/docs/skill_approval_workflow.md), [CV](../../../.claude/docs/cv_extraction_approval_workflow.md) |
| UI-08 | Danh mục tổ chức — HR | Phòng ban, vị trí và cấp bậc: danh sách, thêm, sửa, xóa khi không còn tham chiếu | Cấp bậc do HR cấu hình, không nhập tự do/enum cố định; NULL hiện Chưa cập nhật. Không cây phòng ban mới; không suy role hay mức kỹ năng từ vị trí/cấp bậc; lỗi tham chiếu hiển thị rõ | [Quyền](../../../.claude/docs/roles_permissions.md), [dictionary](../database-step5b-supporting-dictionary-2026-10-14.md) |
| UI-09 | Danh mục kỹ năng — Giám đốc | Nhóm kỹ năng và kỹ năng; kỹ năng thuộc nhóm; thêm/sửa/xóa khi hợp lệ | Không INACTIVE; không đổi nghĩa kỹ năng đã dùng hoặc xóa còn tham chiếu. Không đồng nhất CRUD danh mục với công nhận kỹ năng một người | [Kỹ năng](../../../.claude/docs/skill_approval_workflow.md), [dictionary](../database-step5b-supporting-dictionary-2026-10-14.md) |
| UI-10 | Dự án — Giám đốc/PM/PTCM theo quyền | Giám đốc tạo với mã/tên/ngày/ưu tiên và PM bắt buộc, thay PM; PM chỉ định PTCM/theo dõi/vòng đời; PTCM xem và điều hành chuyên môn | Trong workspace dự án, Director chỉ đọc thông tin/tiến độ tổng hợp; cấu trúc chỉ PM/PTCM đúng project theo chốt05/12/2026. Quyền đọc projection căn cứ task khi xét kỹ năng theo R06 giữ nguyên, chưa nối ở đợt setup. Người tạo không tự thành PM; PM không tự thành PTCM. Không roster/sprint/gửi duyệt plan. Thay PM không chờ bàn giao; PM/PTCM mới không đổi actor lịch sử | [Dự án](../../../.claude/docs/project_task_assignment_workflow.md) |
| UI-11 | Cấu trúc nhóm và task — PTCM | Nhóm trong dự án; task gồm mã/tên/mô tả có đầu ra/criteria/estimate/priority, ngày tùy chọn đủ cặp; ≥1 requirement, skill/level/weight/mandatory | Unique mã task/project, nhóm/project, skill/task; estimate >0; ngày trong project. Weight nguyên 1–5 do PTCM đặt theo chốt05/12/2026; công thức/chuẩn hóa còn mở. Không deliverable riêng; không sửa frozen scope sau giao | [Dự án](../../../.claude/docs/project_task_assignment_workflow.md), [quy tắc](../../../.claude/docs/domain_rules.md) |
| UI-12 | Phân công — PTCM | Task đủ điều kiện → gợi ý theo task hoặc manual → draft → confirm; thay/thu hồi theo trạng thái | Toàn công ty; lọc PTCM cùng dự án; mandatory gate ở gợi ý; manual override kỹ năng có lý do; batch atomic; run có thời điểm; không R05 ack | [Gợi ý](../../../.claude/docs/ai_recommendation_workflow.md), [phân công](../../../.claude/docs/project_task_assignment_workflow.md) |
| UI-13 | Tra cứu nghề nghiệp — PM/PTCM | Danh sách/tìm kiếm riêng; nhận diện/công tác, official skills, kinh nghiệm/kết quả và tải tổng hợp được phép; ngữ cảnh task tái sử dụng trong manual | Không cấp quyền cho nhân viên thường; không CV gốc/contact/tên task/log dự án khác. Không tự biến assignment chưa thực hiện thành kinh nghiệm | [Quyền](../../../.claude/docs/roles_permissions.md) |
| UI-14 | Công việc cá nhân và nghiệm thu — người hiện được giao / PTCM | Người thực hiện Start/Pause/Resume, log, nộp tóm tắt và link tùy chọn; PTCM xem submission/criteria và chấp nhận hoặc yêu cầu chỉnh sửa | Thiếu log không chặn nộp/nghiệm thu; snapshot nộp chỉ đọc; trả kết quả về IN_PROGRESS để sửa rồi nộp lại; không nộp thay/timer/reviewer riêng/mở lại DONE | [Thực hiện](../../../.claude/docs/project_task_assignment_workflow.md), [effort](../../../.claude/docs/work_effort_workflow.md) |
| UI-15 | Đóng góp, nhật ký và yêu cầu hiệu chỉnh — chính chủ/PTCM | Log ngày/phút/nội dung; Edit/Delete trực tiếp khi được phép; ADD/UPDATE/DELETE qua yêu cầu khi khóa; PTCM duyệt, chính chủ rút pending; thông báo nội bộ | >480 phút cần lý do, >1440 chặn xuyên dự án; không ngày tương lai; old assignment giữ tác giả; pending không đổi tổng; ADD approved nối log kết quả; không restore. CLOSED/CANCELLED chỉ đọc | [Effort](../../../.claude/docs/work_effort_workflow.md), [API](../../../.claude/docs/api_design.md) |

## 2. Hành động theo trạng thái dự án

| Trạng thái / nhãn | Hành động được phép |
|---|---|
| PLANNING — Lập kế hoạch | PTCM cấu trúc/phân công; PM bắt đầu khi có ≥1 task ASSIGNED hoặc hủy có lý do; chưa thực hiện task/ghi effort |
| IN_PROGRESS — Đang thực hiện | PTCM cấu trúc task mới/phân công/nghiệm thu/hiệu chỉnh; nhân viên thực hiện; PM theo dõi, hủy hoặc hoàn thành khi đủ điều kiện |
| COMPLETED — Đã hoàn thành | Đọc, hiệu chỉnh effort có duyệt; PM đóng khi hết pending. Không tạo/thực hiện task hoặc bình luận mới; Giám đốc vẫn thay PM theo quyền |
| CLOSED — Đã đóng | Dữ liệu nghiệp vụ chỉ đọc theo quyền; vẫn đánh dấu thông báo đã đọc |
| CANCELLED — Đã hủy | Dữ liệu nghiệp vụ chỉ đọc; giữ task DONE, hủy task mở; không tạo kết luận nghiệm thu không đạt giả |

PM hoàn thành khi ≥1 task DONE và mọi task còn lại DONE/CANCELLED. PM đóng chuyển DONE → CLOSED cùng lúc. Không tự hoàn thành dự án từ nút nghiệm thu một task. Dự án không có task hiệu lực hiển thị trạng thái rỗng, không tự 100%.

## 3. Hành động theo trạng thái task

| Trạng thái / nhãn | Người thực hiện | PTCM / PM |
|---|---|---|
| PENDING_ASSIGNMENT — Chờ phân công | Không thực hiện | PTCM phân công nếu project PLANNING/IN_PROGRESS |
| ASSIGNED — Đã phân công | Start khi project IN_PROGRESS; chỉ đọc nhật ký, chưa tạo/sửa/xóa | PTCM thay/thu hồi; PM hủy có lý do |
| IN_PROGRESS — Đang thực hiện | Pause có lý do; ghi/sửa/xóa log theo quyền; nộp | PTCM thay/thu hồi; PM hủy |
| PAUSED — Tạm dừng | Resume trước khi ghi/sửa/xóa nhật ký; vẫn đọc log đã có | PTCM thay/thu hồi; PM hủy |
| PENDING_REVIEW — Chờ nghiệm thu | Xem kết quả đã nộp; log khóa, dùng hiệu chỉnh | PTCM chấp nhận → DONE hoặc yêu cầu chỉnh sửa → IN_PROGRESS; phải trả lại trước thay/thu hồi; PM hủy |
| DONE — Đã nghiệm thu | Xem đóng góp, hiệu chỉnh dữ liệu cũ qua yêu cầu khi project cho phép | Không mở lại; đóng dự án đổi sang CLOSED |
| CLOSED — Đã đóng | Chỉ đọc | Chỉ đọc |
| CANCELLED — Đã hủy | Hiệu chỉnh dữ liệu cũ qua yêu cầu nếu project IN_PROGRESS/COMPLETED | Không thực hiện tiếp; giữ lịch sử |

Mọi hàng chịu quyền/trạng thái dự án ở bảng trên. Nhánh “Yêu cầu chỉnh sửa” khác “Thu hồi phân công”; không nút nhân viên tự “Trả việc”. Kéo thả Kanban không tự chuyển trạng thái.

Chốt tiếp nối 21/10 cho UI-14/UI-15: Bắt đầu là xác nhận bắt tay thực hiện, không thêm bước xác nhận nhận việc. Chỉ thao tác nhật ký trực tiếp khi task/project IN_PROGRESS; Start/Resume không sinh giờ, không timer. Quy tắc này thay quyền ghi khi ASSIGNED/PAUSED của R01 cũ.

Chốt bố cục tiếp nối 21/10 cho UI-10/UI-14: PM và PTCM có Danh sách/Kanban toàn dự án, cùng tìm/lọc và chi tiết task. Năm cột: Chờ phân công / Đã phân công / Đang xử lý (IN_PROGRESS + PAUSED có nhãn Tạm dừng) / Chờ nghiệm thu / Đã nghiệm thu. CLOSED/CANCELLED xem qua danh sách; không kéo thả chuyển trạng thái. Kanban không cấp thêm quyền phân công/nghiệm thu cho PM-only. Hàng chờ nghiệm thu nằm trong dự án; trả sửa/nộp lại giữ lịch sử, snapshot cũ chỉ đọc, chấp nhận không tự hoàn thành dự án.

## 4. Form và cách hiện dữ liệu

- Tạo tài khoản: mã nhân viên tự cấp theo chốt 28/10, hiển thị dự kiến chỉ đọc trước lưu và mã được cấp sau lưu. Tên đăng nhập e001 theo mã nhân viên chỉ là quy ước demo tạm thời, cũng hiển thị chỉ đọc; định danh/quy tắc đăng nhập backend chưa chốt; không đổi tài khoản cũ hoặc tái dùng mã khóa/vô hiệu hóa. Mật khẩu/kênh cấp còn hoãn; hồ sơ bắt buộc fullname/email công ty/position_id; phone/department/job_level_id tùy chọn theo dictionary. Mục “Quyền hệ thống” do Admin cấp, gồm Quản trị viên/Quản lý nhân sự/Giám đốc (ADMIN/HR/DIRECTOR); nhân viên có quyền nền. Vị trí/cấp bậc không tự cấp quyền; không gán PM/PTCM ở form này. Không thêm must_change_password. HR quản lý hành chính sau tạo.
- Địa chỉ phải bổ sung khi hoàn thiện hồ sơ, không bắt Admin nhập lúc tạo. UI cá nhân/HR hiện address hoặc “Chưa cập nhật” và nhắc bổ sung, không chặn đăng nhập/nhận việc/thực hiện task. Form mặc định chỉ đọc, “Đề nghị cập nhật” mở modal/drawer có hủy; trường address không đổi thì bỏ khỏi patch, bổ sung/sửa phải có nội dung sau trim, không nút xóa hoặc gửi NULL/rỗng. Before có thể NULL khi bổ sung lần đầu; HR duyệt/ghi trực tiếp giữ kiểm tra xung đột. Không ép patch chỉ sửa fullname/phone phải kèm address; không thêm trạng thái hoàn thiện hồ sơ hoặc lộ address ở UI-12/UI-13.
- Tạo dự án: PM bắt buộc ngay trong form; thất bại không tạo dự án dở. PTCM có thể chỉ định sau, chưa có PTCM thì hiện lý do chưa thể tạo task/phân công.
- Yêu cầu kỹ năng: theo chốt 27/10, nhân viên chỉ bổ sung/điều chỉnh; suy ADD/UPDATE theo official, không có bộ chọn loại/gỡ. REMOVE chỉ giữ cho thiết kế/lịch sử cũ, không tạo mới từ form. Phần kỹ năng chính thức và đề nghị phải tách rõ. Năm chưa biết không hiển thị thành 0.
- CV: phân biệt bản hiện tại, trạng thái xử lý trích xuất và kết quả xét kỹ năng. APPROVED/PARTIALLY_APPROVED/REJECTED/NO_CHANGES là kết quả kỹ năng, không nhãn phê duyệt tệp.
- Hiệu chỉnh: so trước/đề nghị và lý do; người gửi tự gửi. Khi dữ liệu nền đã đổi, giữ nội dung để đọc, báo xung đột và cho từ chối/rút rồi gửi mới theo quyền.
- Tổng giờ là tổng phút hiệu lực/60; làm tròn khi hiển thị. Tổng effort dự án gồm phần task hủy, báo riêng; không lấy estimate trừ actual để suy lịch rảnh.
- Thông báo chỉ dẫn tới tài nguyên còn được đọc; người đã mất quyền nhận thông báo lỗi quyền, không mở lại dữ liệu vì có link cũ.

## 5. Thành phần dùng chung và trường hợp lỗi

Dùng chung shell/menu theo quyền, bộ lọc, bảng, badge, form, drawer căn cứ, dialog xác nhận và thông báo. Mỗi màn hình cần loading/rỗng/lỗi/không có quyền, lỗi từng trường, lỗi dữ liệu đã đổi, hủy form và lưu thành công. Nút không hợp lệ hiển thị lý do khi cần giải thích; ẩn hành động hoàn toàn ngoài quyền.

Chỉ đưa trường/chỉ số đã có nguồn vào mock. Công thức/chuẩn hóa weight và chi tiết DTO chưa được contract chốt được ghi trong kết quả sửa, không biến thành yêu cầu mới. Menu/màu/layout là quyết định giao diện có thể tinh chỉnh mà không đổi nghiệp vụ.

## Tiếp nối 28/10 — ba thao tác trong dự án/task

- UI-10: vùng Quản lý dự án cho Giám đốc có Thay PM (PLANNING/IN_PROGRESS/COMPLETED), dialog chọn người đang hoạt động và lưu một lần; xem PM trước/sau trong lịch sử. Không quyền PTCM tự phát sinh khi thay PM.
- Chi tiết task: PTCM có Gia hạn (hoặc Đặt thời hạn nếu chưa có kế hoạch), lý do bắt buộc, giữ start đã có/estimate/đặc tả. Hiển thị kế hoạch gốc/hiện hành và lịch sử cho người được đọc task; không ép sửa hạn mới cho phép ghi log.
- Chi tiết cá nhân và dự án dùng cùng tab Trao đổi, cùng nguồn dữ liệu cho người hiện được giao/PTCM hiện hành. PM-only/Giám đốc/Admin không có tab này chỉ từ quyền tương ứng; task/project kết thúc giữ lịch sử chỉ đọc theo quyền. Không biến phản hồi trao đổi thành nghiệm thu.
- Theo [baseline tiếp nối](../../business-baseline-2026-10-20.md#quyết-định-tiếp-nối-28102026--thay-pm-hạn-task-và-trao-đổi). Đợt 28/10 chưa làm rõ scope, thông báo dùng chung hoặc CV làm căn cứ/tệp thật; phần thông báo được bổ sung ở mục 29/10 bên dưới.

## Thông báo dùng chung — phạm vi frontend 29/10

- Chuông ở header mở khung gọn khoảng 420px dưới chuông, không chuyển khỏi trang đang làm. Khung giới hạn chiều cao/cuộn nội bộ, vừa viewport nhỏ, đóng bằng Escape/bấm ngoài/nút đóng; Escape/nút đóng trả focus về chuông, bấm ngoài giữ tương tác tại vị trí người dùng chọn. Không có trang danh sách riêng trong MVP; link danh sách cũ mở khung. Có bộ lọc Tất cả/Chưa đọc của chính người dùng; có dấu chưa đọc, thời điểm, ngữ cảnh được phép và thao tác đánh dấu đã đọc. Mở khung không tự đọc. Bấm nội dung mở được đúng tài nguyên thì đóng khung và đánh dấu đã đọc; thao tác đọc không duyệt hoặc sửa dữ liệu miền.
- Giao/thay/thu hồi thông báo người bị tác động; kết quả nộp mới gửi PTCM của dự án, trả sửa/nghiệm thu gửi người nộp. Đề nghị hồ sơ gửi HR, đề nghị kỹ năng gửi Giám đốc đang hoạt động có quyền xử lý (không gửi chính người đề nghị); kết quả duyệt gửi chính chủ. Không tạo thêm quyền phê duyệt từ việc nhận thông báo.
- Thông báo hiệu chỉnh được gom vào danh sách chung, dùng đúng bản ghi/trạng thái đọc đã có; không có hộp thông báo với trạng thái đọc độc lập tại màn hiệu chỉnh.
- Bấm mở đối chiếu quyền hiện hành: task đúng phạm vi dự án/cá nhân, yêu cầu đúng chính chủ/người có quyền xử lý, hiệu chỉnh theo quyền đóng góp/PTCM. Mất quyền hoặc mất tài nguyên báo không thể mở; vẫn đánh dấu thông báo của mình đã đọc được. Không công bố giải trình, thông tin liên hệ, nội dung CV hoặc phản hồi riêng tư trong message. Ngữ cảnh chi tiết chỉ hiện khi còn quyền tài nguyên.
- Bản demo chỉ phát thông báo từ các thao tác thành công trong phiên; không dựng thông báo lịch sử từ fixture. Reset/reload khôi phục mẫu; không email/push/realtime. Không có thông báo CV/AI/auth chưa xây, mention hoặc thông báo bình luận mới trong đợt này.
- Nguồn: domain_rules mục 5, dictionary 5B mục 21, roles_permissions và security. Không thay cấu trúc database; đây là phạm vi UI/read model demo, chưa là giao dịch hay kiểm soát quyền server.


## Đăng nhập và phiên UI mô phỏng — chốt triển khai 29/10/2026

- Điểm vào `/login`: chọn danh tính và “Đăng nhập mô phỏng”, nhãn prototype rõ ràng. Chưa nhập/lưu/phát mật khẩu, cookie/token hoặc thông tin xác thực; chưa chốt định danh đăng nhập, thời lượng phiên hoặc kênh cấp tài khoản. Không có đăng ký công khai, quên mật khẩu hoặc tự cấp quyền.
- Chưa mở phiên thì không render workspace; link nội bộ được giữ để quay lại sau đăng nhập, vẫn kiểm tra quyền hiện hành. Đích ngoài app hoặc quay vòng `/login` bị loại. Trang quản trị trái quyền hiện thông báo và lối về Công việc của tôi; dự án không được xem giữ thông báo không tìm thấy, không lộ nội dung.
- Đăng xuất trở về đăng nhập; hết phiên giữ link đang mở để vào lại. Nút “Mô phỏng hết phiên” nằm trong Điều khiển prototype, không phải thời lượng tự động đã chốt. Tài khoản khóa/hồ sơ inactive không vào phiên; đổi quyền hệ thống làm phiên demo cũ mất hiệu lực, cần vào lại với quyền hiện hành.
- Phiên và dữ liệu nghiệp vụ cùng ở bộ nhớ nhưng tách trách nhiệm: đăng xuất/hết phiên không reset nghiệp vụ. Reload mất phiên và khôi phục fixture; khôi phục mẫu cũng kết thúc phiên demo. Kiểm tra client không thay xác thực/phân quyền server theo security/roles_permissions.
- Khi có nháp phân công chưa xác nhận: mở tài nguyên thông báo, đăng xuất, đổi danh tính hoặc chủ động mô phỏng hết phiên phải hỏi trước. “Ở lại chỉnh sửa”/đóng/Escape giữ nháp; hủy mở thông báo không đánh dấu đã đọc. Chỉ sau xác nhận bỏ mới điều hướng/đọc thông báo. Chưa bảo vệ sidebar, browser back/reload hay mọi form khác; không lưu nháp bền vững.


## Khép các điểm review FE — 29/10/2026

- UI-12: checkbox đầu bảng chọn tất cả công việc chờ phân công thuộc đúng tập dòng đang trình bày. Trong chế độ theo nhóm, mỗi checkbox chỉ chọn/bỏ nhóm đó, giữ lựa chọn nhóm khác; bảng thường theo tập lọc. Có trạng thái chọn một phần, nhãn truy cập nêu nhóm; không tự giao việc khi chọn.
- Prototype: task mẫu chờ nghiệm thu đi kèm lần nộp đúng người/lượt giao; task mẫu DONE có kết luận/mốc kết thúc tương ứng. Nêu rõ lịch sử minh họa trong nội dung mẫu. Reset khôi phục cùng dữ liệu như mở app, không tạo thông báo quá khứ từ fixture và không chạy seed DB.
- Thay PM/gia hạn dùng Dialog chung khi bỏ nội dung chưa lưu; ở lại giữ nội dung, bỏ không thay dữ liệu nghiệp vụ. Luồng nhân viên đề nghị kỹ năng vẫn chỉ bổ sung/điều chỉnh theo chốt 27/10.

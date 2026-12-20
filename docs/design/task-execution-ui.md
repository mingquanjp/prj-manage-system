# Giao diện thực hiện và nghiệm thu công việc

Nguồn: [proposal TEX](../proposals/backend-task-execution.md), [canonical](../api/task-execution.openapi.json), [SQL/test plan](../proposals/backend-task-execution-sql-plan.md), [web instructions](../../web/AGENTS.md), [chuẩn giao diện](../../web/README.md), [screen contract UI14](figma-make/screen-contracts.md). Quân xác nhận URL và cách nhập minh chứng ngày 20/12/2026. Đây là brief thiết kế; chưa nối API hoặc kiểm browser sản phẩm.

## 1. Màn hình và nguồn quyền

| Ngữ cảnh | URL và hành vi |
| --- | --- |
| Nhân viên hiện được giao | `/my-tasks?task_id=<id>`; GET execution TEX là nguồn chi tiết và quyền thao tác |
| Đóng góp đã kết thúc | Vẫn `/my-tasks?task_id=<id>`; lọc danh sách contributions theo task_id rồi GET đúng assignment của actor, không gọi workspace PST |
| PTCM nghiệm thu | `/projects/{id}?view=structure&task_id=<id>`; hàng chờ nằm trong workspace, không tạo trang riêng |

Giữ đích sau login, cổng đổi mật khẩu, shell, menu và thiết kế xanh trên nền trung tính. Quyền phải lấy từ server. PM-only chỉ đọc đặc tả và trạng thái PST, không có tab minh chứng, snapshot hoặc thao tác nghiệm thu. Admin, HR và Director không có quyền thay PTCM từ vai trò đó. Tách adapter, dữ liệu và callback giữa server với demo; lỗi API không chuyển sang dữ liệu demo.

My-tasks có hai lựa chọn Đang được giao và Đóng góp đã kết thúc, giữ trong state màn. Danh sách đang giao và bộ lọc URL tiếp tục dùng MAS; chi tiết dùng execution TEX, không gọi thêm GET chi tiết MAS hoặc ghép trạng thái từ danh sách vào bản đã đọc. API contributions nhận task_id, project_id, page và page_size; không gửi nguyên query MAS sang API mới.

Khi mở deep link, GET execution trước. Nếu trả 404, tiếp tục GET contributions với task_id để tìm đóng góp đã kết thúc. Có dữ liệu hợp lệ thì mở lượt gần nhất và cho chọn lượt; không có thì báo không tìm thấy hoặc không có quyền. Mỗi lần đổi lượt phải tải đúng assignment và bỏ nháp của lượt trước. Không lấy current_assignee hoặc dữ liệu hiện hành của người khác để dựng lịch sử.

PTCM có lựa chọn Chờ nghiệm thu trong workspace, dùng GET hàng chờ TEX và phân trang riêng trong state. Không lọc một trang task PST rồi coi đó là toàn bộ hàng chờ. Bấm task mở URL đã chốt; đóng chi tiết giữ trang, bộ lọc và trả focus về đúng dòng.

Sau reload, GET /api/tasks/{task_id}/submissions có phân trang tải lại lịch sử từ task_id, kể cả khi task đã DONE và rời hàng chờ. Chính chủ thêm bộ lọc assignment_id cho lượt đang xem. Không phụ thuộc ID từ hàng chờ cũ hoặc chỉ trang đầu, không thêm URL mới.

## 2. Thực hiện công việc

Hiển thị mã và tên công việc, trạng thái project và task, người giao, thời điểm giao, đặc tả cùng tiêu chí và requirements đã khóa. Đóng góp đã kết thúc có thêm mốc kết thúc lượt. Mã task do backend cấp, chỉ đọc. Không lặp khối Thông tin dự án dưới tab hoặc sửa bố cục ngoài vùng cần nối.

GET execution trả assignment_id, last_status_history_id và allowed_actions. Khi mở form hoặc bắt đầu thao tác, giữ cặp ID của bản đã đọc trong state theo phiên và lượt; refresh nền không thay chúng trong nháp. Server kiểm project IN_PROGRESS, rồi cặp expected assignment và history, sau đó mới kiểm trạng thái nguồn. Tab cũ nhận STALE_TASK trước INVALID_TASK_STATE và phải tải lại để đối soát. Không có nút tự đánh dấu DONE hoặc kéo Kanban để đổi trạng thái.

| Trạng thái | Hành động chính chủ |
| --- | --- |
| ASSIGNED trong project PLANNING | Đọc; giải thích dự án chưa bắt đầu |
| ASSIGNED trong project IN_PROGRESS | Bắt đầu |
| IN_PROGRESS | Tạm dừng, Nộp kết quả |
| PAUSED | Tiếp tục; chưa nộp |
| PENDING_REVIEW | Đọc lần nộp đang chờ; không nộp thêm hoặc sửa snapshot |
| Đóng góp đã kết thúc, gồm DONE | Chỉ đọc đúng lượt, không có thao tác thực hiện |

Tạm dừng mở dialog có lý do bắt buộc. Bắt đầu và Tiếp tục dùng cách xác nhận hiện hành; mỗi ý định chỉ có một request đang gửi. Hiển thị hướng dẫn ngắn: “Trạng thái không tự ghi nhận thời gian làm việc.” Server cho phép nhiều task IN_PROGRESS, không tạo timer hoặc thêm bước xác nhận nhận việc.

## 3. Nộp kết quả

Tái sử dụng ResultPanel, SubmissionHistory và các primitive phù hợp. Màn server không import nghiệp vụ demo hoặc gọi callback ghi đồng bộ của demo. Chỉ tách component hay helper khi có trách nhiệm rõ.

- Tóm tắt kết quả bắt buộc, từ 1 đến 2000 code point sau trim Unicode. Hướng dẫn người nộp đối chiếu đầu ra và tiêu chí đã giao.
- Link minh chứng tùy chọn, mỗi dòng một URL; bỏ dòng trắng. Tối đa 10 link, mỗi link tối đa 2048 code point. Dùng URL parser chuẩn để kiểm http/https, host và từ chối user, password, ký tự điều khiển, khoảng trắng. Nhắc không gửi token hoặc link chứa bí mật; chưa tải tệp hoặc tự fetch, kiểm trạng thái PR.
- Nhật ký tại lần nộp do server chụp. Bộ rỗng hiện “Chưa có thời gian ghi nhận. Bạn vẫn có thể nộp kết quả.” Không có ô nhập giờ, số 0 giả hoặc nút ghi nhật ký chưa nối.

Kiểm giới hạn theo code point, không cắt nội dung để hợp lệ. Dựng payload một lần và đo số byte UTF-8 của JSON đã serialize trước khi gửi để báo giới hạn 64 KiB; backend vẫn kiểm byte thực đọc. Giữ thứ tự link, không dùng Number/toFixed cho estimate hoặc lấy giờ để suy trạng thái. Màn xác nhận hiển thị summary, links và lưu ý nội dung nộp được giữ nguyên. Server dựng snapshot trong giao dịch nộp và lưu khi commit; bản xem trước ở FE chưa phải snapshot đã lưu.

Chỉ sinh key UUIDv4 trong bộ nhớ cho một ý định nộp hợp lệ. Payload không có actor, source, status, time hoặc log_snapshot. Hủy form hay bước xác nhận không POST. Trong lúc gửi, vô hiệu hóa nút để ngăn bấm lặp. Chỉ sau khi nhận receipt mới báo đã nộp và GET submission, trạng thái. Nếu đã nhận receipt nhưng GET sau đó lỗi, giữ thông báo “Đã nhận mã lần nộp, chưa tải được chi tiết”; không báo rollback hoặc gửi lại.

## 4. Đối chiếu và nghiệm thu

PTCM mở chi tiết task và GET lần nộp cụ thể. Hiển thị:

1. Đặc tả và tiêu chí đã khóa, người thực hiện và lượt giao.
2. Tóm tắt, link minh chứng, ngày nộp, snapshot nhật ký của đúng lần đó.
3. Các lần nộp trước, kết luận, người quyết định và thời điểm; phân trang khi cần. GET theo task vẫn đọc được khi hàng chờ hết dòng hoặc assignment đã đóng.
4. Hai hành động Yêu cầu chỉnh sửa và Nghiệm thu khi server cho phép.

Trả sửa bắt buộc lý do từ 1 đến 2000 code point và nhắc sửa trong tiêu chí đã giao; không có form thêm phạm vi công việc. Nhận xét nghiệm thu tùy chọn, tối đa 2000 code point. Dialog xác nhận giữ submission_id đã đọc dù refresh nền có dữ liệu mới. Sau thành công, tải lại chi tiết và hàng chờ. REJECTED đưa task về Đang thực hiện, giữ lần nộp cũ chỉ đọc. ACCEPTED chuyển thành Đã nghiệm thu và đóng assignment; không hiện thao tác PM Complete hay Close chưa có API.

Không tự nghiệm thu, kể cả PM kiêm PTCM hoặc người đã có đóng góp ở lượt trước. Người nhận thông báo bị khóa hoặc limited không chặn nộp; họ chỉ được mở và quyết định sau khi có phiên hợp lệ. UI dùng can_review để hiển thị thao tác, server vẫn kiểm lại quyền hiện hành. Thiếu nhật ký không được làm vô hiệu hóa nút nghiệm thu hoặc suy chất lượng đầu ra; không thêm Q/T hay PerfScore.

## 5. Lỗi và kết quả chưa rõ

| Tình huống | Hành vi |
| --- | --- |
| Dữ liệu nhập, media hoặc body không hợp lệ | Báo lỗi cạnh trường hoặc vùng thao tác; giữ nháp hợp lệ, không cắt dữ liệu |
| STALE_TASK hoặc STALE_SUBMISSION, kể cả ABA | Giữ cảnh báo và yêu cầu tải lại; không tự đổi expected để gửi lại |
| SUBMISSION_ALREADY_REVIEWED | GET quyết định hiện hành, không POST quyết định khác |
| Đã xác định rollback | Báo chưa lưu, cho sửa hoặc tải lại theo lỗi; không hiện toast thành công |
| Timeout, mất phản hồi hoặc COMMIT_OUTCOME_UNKNOWN khi nộp | Khóa gửi lại và việc đổi key. Nút Đối soát gọi POST lookup với key cũ. RESULT_NOT_FOUND vẫn chưa xác định kết quả; không mở key mới hoặc tự POST submit |
| Chưa rõ kết quả chuyển trạng thái hoặc nghiệm thu | GET execution hoặc submission để đối soát; chỉ nêu trạng thái, kết luận hiện hành, không khẳng định thao tác của mình thắng |
| GET hoặc read trả 503 | Báo lỗi tải và cho thử đọc lại thủ công; không chuyển sang dữ liệu demo hoặc tự gọi thao tác ghi |

Key và payload không vào URL, storage hoặc log. Reload làm mất key thì chỉ hiển thị dữ liệu server. Muốn nộp lần mới phải mở form từ trạng thái hiện hành và xác nhận lại; không phát lại nháp cũ. Khi màn còn kết quả chưa rõ, chỉ cho đối soát hoặc rời màn theo cảnh báo; không tự tạo key để né pending hay conflict. Với key đã tồn tại, server tra kết quả trước khi kiểm project, bản đã đọc và trạng thái nguồn.

Dùng FeedbackMessage theo convention hiện hành: toast cho thành công đã xác nhận, thông tin trung tính cho no-op. Lỗi nhập đặt cạnh trường; lỗi stale, quyền hoặc kết quả chưa rõ giữ tại vùng thao tác đến khi người dùng xử lý. Câu hướng dẫn dùng lời người dùng hiểu, không đưa tên SQL, package, hash hoặc nhật ký agent vào UI.

## 6. Thông báo và dữ liệu theo phiên

Ba sự kiện TEX dùng resource TASK_SUBMISSION. Khi chọn thông báo, GET submission có quyền trước, xác định đúng task, project và assignment, rồi mở URL và chọn lần nộp trong state. Chỉ sau khi mở được mới đánh dấu đã đọc và đóng panel. Nếu không có quyền mở tài nguyên, vẫn cho đánh dấu thông báo chính chủ bằng thao tác riêng. Nếu read thất bại, giữ lỗi và cho thử read lại; không gửi lại submit hoặc quyết định. Đổi bộ lọc, trang hay chỉ mở panel không đánh dấu đọc. Link minh chứng dùng anchor với rel noopener/noreferrer, không HTML tùy ý hoặc iframe.

Khi nhận 401, 403 hoặc trạng thái limited, dọn ngay dữ liệu đặc quyền, nháp và key; abort các GET, lookup, read đang chờ và bỏ phản hồi cũ, kể cả lần me tiếp theo trả 503. Nếu hàng chờ dự án trả 404, dọn cả hàng chờ, chi tiết và nháp nghiệm thu của dự án đó, dù actor vẫn có quyền PM đọc đặc tả PST. Với 404 của submission hoặc chi tiết, chỉ xóa dữ liệu không còn quyền; giữ các lịch sử khác của actor và không tự mở tài nguyên thay thế.

Dùng generation theo session, project và assignment để loại phản hồi cũ. Không đợi me thành công mới dọn khi mất quyền. Refresh nền cùng phiên giữ form và nháp, không remount cả màn.

## 7. Khả năng sử dụng và kiểm browser

Gắn nhãn và lỗi đúng trường, kiểm thao tác Tab, Enter và focus. Dialog dùng Escape, bấm ngoài và nút đóng theo primitive; có nháp phải xác nhận bỏ. Hủy đóng trả về form hoặc trường phù hợp. Sau quyết định, focus về trạng thái hoặc dòng còn hợp lệ khi task rời hàng chờ, không rơi vào body. Kiểm màn 375 px, nội dung và link dài xuống dòng, bảng cuộn trong vùng của nó. Tải lại hợp lệ giữ phản hồi và bộ lọc; logout rồi Back không khôi phục PII.

Kiểm browser với writer thật và PostgreSQL test: PM Start, nhân viên Start/Pause/Resume và nộp không có log, PTCM nhận thông báo rồi trả sửa, nhân viên nhận thông báo và nộp lần 2, PTCM nghiệm thu. Sau đó kiểm thông báo kết quả, đóng góp chính chủ sau DONE, tải giảm, reload, logout và Back.

Bổ sung hai tab và ABA, đổi hoặc mất PTCM, limited kèm me 503, kết quả chưa rõ, GET 503, read 503, thông báo cũ, focus và mobile. Snapshot có log được kiểm ở backend bằng writer PostgreSQL kiểm soát; không gọi đó là UI ghi nhật ký đã chạy. T04 có thể dùng fixture IN_PROGRESS do T02 bàn giao khi T03 chưa xong; T05 và T09 phải kiểm lại Start rồi submit bằng hai adapter thật. Điều phối agent-desktop, browser và PostgreSQL luân phiên theo [hướng dẫn](../ai/ui-testing.md); HTTP giả không thay chuỗi browser với DB thật.

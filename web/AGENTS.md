# Frontend — mở rộng từ pilot đã duyệt

Áp dụng [quy ước comment chung](../docs/ai/code-comments.md); dùng JSDoc khi caller cần tài liệu.

- React/TypeScript/Vite/Tailwind; primitives dùng mô hình shadcn/Radix và token tùy chỉnh. Không bê cấu hình Make sang local.
- `src/demo/` là adapter dữ liệu mô phỏng, không API/auth thật. Không coi kiểm tra quyền client là bảo mật production.
- Theo chuẩn visual hiện hành tại README, UI tiếng Việt, thao tác bàn phím/focus rõ. Không thêm KPI, roster, reviewer, sprint hay tính năng từ ảnh tham khảo.
- PM/PTCM là trách nhiệm theo dự án. PM không kiêm PTCM không phân công; PTCM không tự nhận việc.
- Đọc [web/README](README.md): chuẩn thiết kế đã duyệt, cách chạy và kiểm tra theo phạm vi. [DESIGN-PILOT](DESIGN-PILOT.md) là báo cáo pilot đã hoàn thành phạm vi, không kế hoạch feature hiện hành.
- Chỉ mở rộng phần người dùng đã giao; xác định mục tiêu, nguồn, giới hạn và tiêu chí đạt từ ticket, brief hoặc trao đổi trước khi sửa. Không suy duyệt phong cách là duyệt mọi màn hình.
- Dùng pnpm/lockfile; chọn check theo rủi ro trong README, không kiểm thử mọi ngoại lệ MVP cho thay đổi layout.
- Không thêm dependency cho một tính năng chưa được yêu cầu.

## Convention và cổng chất lượng

- Áp dụng [quy tắc code đơn giản chung](../AGENTS.md#viết-code-đơn-giản); dưới đây là cách áp dụng riêng cho frontend.
- JSX dùng `&&` cho vùng hiển thị có điều kiện; nhiều trạng thái thì tính nội dung bằng `if/else` trước khi render, tránh lồng nhiều nhánh trong JSX. Chỉ tách component khi có trách nhiệm UI rõ ràng.
- Component PascalCase; biến/hàm camelCase, hook useX; boolean is/has/can. Tên chỉ rõ đơn vị phút/giờ khi dễ nhầm. Không đổi tên hàng loạt chỉ để đẹp.
- Giữ code theo feature; type/helper ở gần nơi dùng, chỉ đưa ra dùng chung khi có nhu cầu thực. Import tương đối trong feature, alias cho đường dẫn xa; tránh barrel re-export hàng loạt. Không thêm tầng rỗng.
- State dẫn xuất tính từ nguồn hiện có; không giữ nhiều bản có thể lệch nhau. Hàm cập nhật state/reducer phải thuần; thời điểm/ID phát sinh tại biên thao tác.
- UI/bình luận tiếng Việt, định danh tiếng Anh; bình luận giải thích lý do/ràng buộc, không chép lại code.
- `pnpm lint` và `pnpm format:check` chỉ đọc; `pnpm format` ghi lại định dạng. Không thêm eslint-disable, tăng ngưỡng cảnh báo hoặc loại file nguồn chỉ để cổng xanh; ngoại lệ cần lý do và review.
- Chuẩn công cụ, phạm vi formatter và check theo rủi ro xem README; không áp dụng giới hạn dòng/tham số máy móc thay review trách nhiệm.
- Phản hồi UI dùng `components/feedback/FeedbackMessage`: toast chỉ cho kết quả đã xác nhận thành công; no-op là thông tin trung tính. Validation đặt cạnh trường; lỗi stale, quyền hoặc kết quả lưu chưa rõ giữ tại vùng thao tác cùng cách xử lý, không tự biến mất hoặc tự retry. Đóng/đổi phiên phải dọn phản hồi của phiên cũ.
- Kiểm web ưu tiên Playwright CLI/Skill và test theo phạm vi tại `e2e/`, xem README; không coi smoke HTTP giả là PG/E2E nghiệp vụ thật. Kiểm Chrome/desktop theo [hướng dẫn agent-desktop](../docs/ai/ui-testing.md). Xác minh đúng cửa sổ, host/backend và dữ liệu test; đọc kết quả mới sau thao tác. Kiểm công cụ không thay kiểm browser với backend/DB thật.

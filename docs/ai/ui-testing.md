# Kiểm UI: Playwright và agent-desktop

## Chọn công cụ và môi trường

Kiểm web mới ưu tiên Playwright CLI + official skill và Playwright Test theo [hướng dẫn frontend](../../web/README.md#playwright-cli-và-smoke-e2e). agent-desktop tiếp tục dùng cho native/Accessibility hoặc ca cần kiểm trên Chrome desktop.

Dùng `agent-desktop` khi cần đọc hoặc thao tác Chrome/ứng dụng desktop qua Accessibility. Ưu tiên control có tên/ref thay tọa độ. Browser API/DOM chuyên dụng vẫn phù hợp khi cần network, viewport hoặc truy vấn DOM; không thay mọi kiểm tra bằng một công cụ duy nhất. Chrome là trình duyệt kiểm web thông thường của dự án, không chuyển sang Safari chỉ vì chẩn đoán một lỗi hệ điều hành.

Trước kiểm, đọc brief và runbook feature để xác định URL, backend, tài khoản tổng hợp và kết quả cần đạt. UI server không được fallback demo. Chỉ dùng PG test đã được runner xác minh và phạm vi được giao; việc cài công cụ không cấp quyền migration/seed hoặc truy cập DB khác. Không chạy nhiều suite DB cùng lúc.

## agent-desktop: điểm vào khi cần native/Accessibility

Máy đã cài CLI, MCP `agent-desktop` và hai skill `agent-desktop`, `agent-desktop-macos`. Không cài lại mỗi task hoặc thêm package vào `web/package.json`. Kiểm phiên bản hiện chạy thay vì giả định từ tài liệu này; bản xác minh ban đầu là `1.4.0` trên macOS Apple Silicon.

1. Đọc skill tương ứng trước lần dùng đầu tiên. Qua MCP gọi `desktop_skills_get` với `name: "desktop"`, rồi `name: "platform"`; đọc schema tool để biết tham số.
2. Gọi `desktop_status`: Accessibility cần `granted`; chụp ảnh cần thêm Screen Recording. Nếu thiếu quyền, nhờ người dùng bật đúng ứng dụng chạy công cụ; không tự thay quyền bảo mật macOS. `automation: unknown` riêng lẻ không chứng minh thiếu Accessibility.
3. Liệt kê cửa sổ đúng app, xác định trang test rồi mới snapshot. Không dùng lại PID, window ID hoặc ref từ chat trước.

Nếu chat chưa nạp MCP, có thể dùng CLI đã cài với cùng hướng dẫn:

```sh
agent-desktop version
agent-desktop status
agent-desktop skills get desktop
agent-desktop skills get platform
agent-desktop list-windows --app "Google Chrome"
```

MCP cấu hình mới có thể cần mở lại Codex để nạp. CLI vẫn dùng được nếu lệnh có trong PATH; không sửa toàn bộ cấu hình Codex hoặc mở cổng remote debugging để chữa lỗi MCP chưa nạp.

## Quan sát, thao tác, xác minh

- Chọn đúng cửa sổ/tab test bằng thông tin mới đọc. Nếu có nhiều cửa sổ, dùng `window_id` từ inventory; không thao tác tab cá nhân chỉ vì đang được focus. Quan sát vùng cần kiểm, tránh in cả cây chứa tab hoặc dữ liệu riêng tư khác.
- Snapshot phải đủ phạm vi và `complete: true` mới dùng để kết luận. Control không có trong cây bị cắt không có nghĩa là không tồn tại. Dùng skeleton/drill khi cây lớn.
- Dùng ref có snapshot/session đầy đủ. Sau UI thay đổi, lấy snapshot mới trước thao tác kế tiếp; đọc disposition khi lỗi. Không gửi lại click/submit/decision chỉ vì timeout hoặc kết quả chưa rõ. GET đối soát theo contract của feature.
- Sau nhập, đọc lại giá trị; sau click, đọc trạng thái/kết quả mới. `ok: true`, AXPress thành công hoặc ô nhập đổi giá trị chưa chứng minh backend đã lưu. Ca persistence phải kiểm reload/GET và bằng chứng DB phù hợp.
- Mặc định headless. Nếu cần đưa cửa sổ ra trước, chuột/bàn phím vật lý hoặc tool trả `POLICY_DENIED`, chỉ dùng headed sau khi người dùng cho phép rõ thao tác đó. Global flags MCP được cố định lúc khởi động; có thể dùng một lệnh CLI headed đã được cho phép, không tự đổi cả server sang headed.
- App đang ẩn/ở Space khác có thể không cung cấp control AX dù inventory vẫn có cửa sổ. Đây là tình huống khác timeout inventory: nhờ người dùng đưa đúng cửa sổ ra trước hoặc xin phép thực hiện; không force quit để chữa cửa sổ ẩn.
- Mỗi task giữ session/ref riêng; các chat có thao tác UI phải dùng luân phiên. Session/interaction lease không làm một chuỗi nhiều bước trở thành transaction. Không coi công cụ mới là cho phép nhiều agent cùng sửa một cửa sổ.
- Không lưu credential/token/PII vào command arguments, trace, ảnh hoặc Git. Với bước bí mật được phép tự động hóa, dùng stdin theo skill; bước đổi credential cần người dùng thao tác theo quy định công cụ đang dùng. Không bật trace/screenshot toàn desktop mặc định.

## Chẩn đoán timeout inventory macOS

### Nhận diện

Lỗi có thể báo `TIMEOUT`, `global_window_inventory_unstable` và `global_window_owner_churn`, dù app không bận. Một trường hợp đã xác minh là `NSRunningApplication.launchDate` lệch thời điểm tiến trình từ libproc; bản `1.4.0` so chúng với sai số 5 giây và có thể coi tiến trình ổn định là đã đổi identity. `launch` hoặc `close-app` cũng có thể báo identity không khớp. Một app lỗi có thể ảnh hưởng inventory toàn desktop, kể cả khi task dùng app khác.

Đây là một nguyên nhân có thật, không phải kết luận cho mọi timeout. Không mặc định Safari luôn là app gây lỗi. Xem [upstream issue #374](https://github.com/vercel-labs/agent-desktop/issues/374) và quy trình so AppKit với process token trong issue.

### Xử lý

1. Kiểm quyền bằng `status`, ghi mã lỗi/details tối thiểu; không thu nội dung desktop không liên quan. Nếu disposition cho retry an toàn, thử lại tối đa một lần theo recovery, rồi chẩn đoán thay vì lặp vô hạn hoặc liên tục tăng timeout.
2. So inventory toàn desktop với inventory từng app. Kiểm launch date AppKit và thời điểm tiến trình libproc/process token để xác định app/PID bị lệch; chỉ cần tên app, identity và độ lệch, không cần URL hoặc nội dung cửa sổ. Phân biệt lỗi này với app thật sự đổi tiến trình, app không phản hồi hoặc quyền bị từ chối.
3. Nếu xác nhận timestamp bị lệch, đề xuất thoát bình thường và mở lại **đúng app gây lỗi**. Nhắc lưu form/tài liệu và xin phép trước khi đóng app của người dùng. Không force quit, không tự đóng hàng loạt app hoặc nới/bỏ guard identity của công cụ.
4. Nếu chính `close-app` bị lỗi identity chặn, không lặp hoặc thêm `--force`. Để người dùng thoát app, hoặc dùng cơ chế quit bình thường của macOS trong phạm vi đã cho phép, sau khi kiểm lại bundle ID và instance tiến trình. Không dùng PID cũ mà chưa xác minh.
5. Mở lại app, kiểm timestamp không còn lệch; thử inventory toàn desktop và app đích. Sau đó kiểm đọc field, nhập/click và snapshot xác nhận trên trang tổng hợp riêng của Chrome. Không yêu cầu restart Codex hay cả máy nếu chỉ restart đúng app đã đủ.

Nếu chưa xác định nguyên nhân, báo giới hạn và dùng công cụ browser khác phù hợp; không ghi UI PASS từ việc MCP kết nối được. Nếu tái diễn, kiểm release/issue chính thức trước khi cập nhật; không tự vá binary, bỏ bảo vệ PID/ref hoặc duy trì fork riêng chỉ để làm xanh lượt kiểm.

## Ghi bằng chứng

Runbook feature ghi nguồn code, công cụ/trình duyệt, URL/backend/DB, dữ liệu tổng hợp, bước/kết quả thực và cách dọn. Phân biệt smoke test công cụ, UI mock, HTTP/PG và browser với backend thật. Viewport nhỏ phải xác minh kích thước thực; resize cửa sổ hoặc đặt override không có hiệu lực chưa chứng minh responsive đạt. Chụp ảnh chỉ khi có ích cho ca kiểm và không chứa dữ liệu riêng tư.

Kiểm công cụ không thay `pnpm check`, contract tests, kiểm Go hoặc regression DB mà ticket yêu cầu. Không nhận toàn bộ nghiệp vụ hoặc mọi trình duyệt từ một trang thử nhập/click.

## Nguồn công cụ

- [Repository và cài đặt chính thức](https://github.com/vercel-labs/agent-desktop)
- [macOS: quyền và khả năng headless](https://agent-browser.dev/desktop/platforms/macos)
- [Lỗi launch-date và inventory](https://github.com/vercel-labs/agent-desktop/issues/374)

Skill đi kèm phiên bản CLI là nguồn cú pháp và cách recovery của công cụ; hướng dẫn này bổ sung quy trình kiểm và ranh giới bằng chứng của dự án.

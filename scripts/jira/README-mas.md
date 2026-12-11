# Chuẩn bị và nhập bộ ticket MAS vào Jira

[Importer MAS](mas_import.py) đọc [bộ ticket phân công thủ công](../../docs/proposals/backend-manual-assignment-tickets.md), dùng lại `jira_batch.py`, transport, credential và bộ chuyển ADF hiện có. Chạy bằng Python 3.9+, thư viện chuẩn. Đích cấu hình là `https://datn-mingquanjp.atlassian.net`, project DATN, board 1.

Bộ nguồn gồm 1 Epic, 10 Task, 10 WBS và 13 Blocks. MAS-T01 đến MAS-T10 là mã truy vết; mã Jira thật được ghi lại sau khi nhập. Rank từ T01 đến T10 khi đủ phụ thuộc. Sau T02 có thể làm T03/T04 song song; T05 cần T04. Sau T06, T07/T08/T09 độc lập nhưng tối đa hai task cùng triển khai. DB/browser dùng chung chạy theo lượt.

Hiện mới chuẩn bị script và kiểm offline, chưa đọc hoặc ghi Jira thật. Script phục vụ nhập lần đầu; không đồng bộ description hay tiến độ sau khi ticket đã bắt đầu làm.

## 1. Xem trước không kết nối Jira

Chạy tại gốc repo:

```sh
python3 scripts/jira/mas_import.py --mode plan --offline
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/jira -p 'test_*.py' -v
```

Offline kiểm cấu trúc, WBS, Rank, hai chiều phụ thuộc và chuyển description sang ADF, giữ bảng tình huống/checkbox. Chế độ này không hỏi email/token, kết nối Jira hoặc tạo journal.

Muốn xem toàn nội dung sẽ gửi, thêm `--manifest-out /tmp/datn-mas-manifest.json` với đường dẫn chưa tồn tại. File sinh ra mode 0600, không ghi đè. Nội dung lấy từ bộ ticket; chỉnh tại Markdown rồi chạy lại, không sửa manifest hoặc commit nó như nguồn thứ hai. Liên kết nội bộ có fragment được giữ, gồm mục 4 chứa lệnh kiểm.

## 2. Chọn nguồn và liên kết trước lượt nhập

Khi chưa có commit đã push, description giữ đường dẫn repo kèm "link remote chờ bàn giao". Script vẫn cho xem trước và nhập theo cách này; các ticket đã tạo sẽ giữ đúng nội dung đó.

Để dùng liên kết mở được từ Jira, bàn giao nguồn lên GitHub trước, xác minh commit đã push rồi thêm cùng giá trị vào các lệnh plan/apply/check:

```text
--source-base https://github.com/mingquanjp/prj-manage-system/blob/FULL_COMMIT_SHA
```

Thay FULL_COMMIT_SHA bằng SHA 40 ký tự thật. Script kiểm 12 nguồn local khớp commit: tickets, proposal, SQL plan, canonical MAS/PCA, brief UI, FR, workflow Git/Jira, workflow dự án, delivery-plan, kiến trúc và bảo mật. Kiểm local không chứng minh commit có trên remote; người chạy xác minh URL trước khi nhập.

Giữ nguyên nguồn, source-base và tài khoản trong cả lượt. Mọi thay đổi nguồn làm fingerprint khác journal sẽ dừng để đối soát. Sau import, lưu snapshot nguồn của lượt đó để chạy check lại; không sửa fingerprint, xóa journal hoặc dùng apply để cập nhật nội dung đã tạo.

## 3. Nhập khi được phép ghi Jira

Các lệnh dưới chỉ chạy sau khi được giao thao tác Jira; hiện chưa thực hiện:

```sh
python3 scripts/jira/mas_import.py --mode diagnose
python3 scripts/jira/mas_import.py --mode plan
python3 scripts/jira/mas_import.py --mode apply
python3 scripts/jira/mas_import.py --mode check
```

- `diagnose` chỉ đọc metadata site/project/board, không dùng manifest hoặc journal.
- `plan` chỉ đọc, đối soát issue đã có và liệt kê phần còn thiếu.
- `apply` kiểm lại plan rồi hỏi `YES`; tạo phần thiếu, parent Epic, assignee là tài khoản xác thực, labels, 13 Blocks và Rank của 10 Task.
- `check` chỉ đọc, đối soát đủ 11 issue, nội dung/type/parent/assignee/labels, chiều Blocks và Rank. Kết quả này không chứng minh ứng dụng MAS đã chạy.

Email/token nhập ở terminal tương tác; token được ẩn và chỉ giữ trong bộ nhớ. Không gửi token qua chat, shell argument, file hoặc ảnh. Script không đọc `.env`. Nếu token có scope cần gateway, dùng cùng `--cloud-id UUID_SITE_DATN` cho các lệnh online theo [hướng dẫn chung](README.md).

Labels của đợt là `manual-assignment`, `datn-mas-v1` và `source-mas-*`. Apply chỉ tạo issue/link và xếp Rank của task MAS; không sửa description đã có, xóa issue, gửi comment hoặc thay status, priority, sprint, deadline, estimate, remaining, actual. Rank giữ thứ tự tương đối của các đợt cũ; vị trí của chúng so với task MAS có thể đổi.

## 4. Journal và xử lý mất phản hồi

Journal cố định `.local/jira-mas/state.json`, mode 0600, Git-ignore và có lock chống hai process cùng dùng. Script từ chối symlink và journal của đợt khác. Giữ state để theo dõi mapping, snapshot nguồn và thao tác chưa rõ kết quả.

- Mất phản hồi tạo issue: chạy plan và đối soát source label/nội dung. Search index có thể trễ. Chỉ sau khi xác minh issue chưa tồn tại mới dùng `--mode apply --retry-create MAS-Txx` hoặc `MAS-EPIC`; phải xác nhận `RETRY MAS-Txx` hoặc `RETRY MAS-EPIC`, rồi `YES`.
- Mất phản hồi link: đọc lại hai đầu; chỉ retry có chủ ý sau `RETRY LINK`. Rank chưa rõ thì dừng và đọc lại plan trước lượt apply mới.
- Duplicate, parent/nội dung/assignee lệch, link đảo/dư hoặc nguồn đổi: dừng để review, không ghi đè hoặc tự xóa.
- Lock bỏ lại: xác minh tiến trình đã kết thúc trước khi dọn đúng lock; giữ `state.json`. Không chạy nhiều lượt nhập song song hoặc đổi journal để né đối soát.

Cơ chế đối soát và giới hạn search/API theo [README Jira](README.md). Tests dùng Jira giả kiểm logic importer; trạng thái site thật chỉ được xác nhận qua plan/check online sau này.

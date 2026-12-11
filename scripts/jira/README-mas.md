# Chuẩn bị và nhập bộ ticket MAS vào Jira

[Importer MAS](mas_import.py) đọc [bộ ticket phân công thủ công](../../docs/proposals/backend-manual-assignment-tickets.md), dùng lại `jira_batch.py`, transport, credential và bộ chuyển ADF hiện có. Chạy bằng Python 3.9+, thư viện chuẩn. Đích cấu hình là `https://datn-mingquanjp.atlassian.net`, project DATN, board 1.

Bộ nguồn gồm 1 Epic, 10 Task, 10 WBS và 13 Blocks. MAS-T01 đến MAS-T10 là mã truy vết; mapping Jira của bộ đã nhập nằm ngay dưới. Rank từ T01 đến T10 khi đủ phụ thuộc. Sau T02 có thể làm T03/T04 song song; T05 cần T04. Sau T06, T07/T08/T09 độc lập nhưng tối đa hai task cùng triển khai. DB/browser dùng chung chạy theo lượt.

Đã nhập và CHECK trên Jira thật ngày 11/12/2026: Epic [DATN-71](https://datn-mingquanjp.atlassian.net/browse/DATN-71), MAS-T01 đến MAS-T10 tương ứng DATN-72 đến DATN-81. Đủ 11 issue, 13 Blocks, nội dung, parent, assignee, labels và Rank; journal không còn thao tác pending. Script phục vụ nhập lần đầu, không đồng bộ description hoặc tiến độ sau khi ticket đã bắt đầu làm.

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

## 3. Snapshot đã nhập và cách đối soát

Bộ đã nhập dùng nguồn tại commit `bfcddeb78d4655290dd7560ce657959422427bf5`, không có `--source-base`. Các description trên Jira giữ đường dẫn repo và "link remote chờ bàn giao". Bản cập nhật bàn giao sau commit này không thay nội dung đã nhập.

Để kiểm lại, dùng checkout riêng từ snapshot đó (chọn đường dẫn khác nếu đã tồn tại):

```sh
git fetch origin bfcddeb78d4655290dd7560ce657959422427bf5
git worktree add --detach /Users/quanjp/.codex/worktrees/mas-import-check/ai-staffing bfcddeb78d4655290dd7560ce657959422427bf5
cd /Users/quanjp/.codex/worktrees/mas-import-check/ai-staffing
python3 scripts/jira/mas_import.py --mode check
```

Không cần sao chép journal sang checkout kiểm: check tìm issue theo source label và đối soát. Giữ journal gốc `.local/jira-mas/state.json`. Không thêm `--source-base`, sửa fingerprint hoặc chạy apply để ép nguồn mới khớp bộ đã nhập. Cách dùng liên kết remote ở mục 2 chỉ áp dụng lượt nhập mới thực sự dùng nguồn đó.

## 4. Các lệnh online

Bộ MAS đã nhập đủ; chạy `check` từ snapshot mục 3 để đối soát. Các mode khác chỉ dùng khi cần chẩn đoán hoặc có phần thiếu đã được xác minh và được giao xử lý:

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

## 5. Journal và xử lý mất phản hồi

Journal cố định `.local/jira-mas/state.json`, mode 0600, Git-ignore và có lock chống hai process cùng dùng. Script từ chối symlink và journal của đợt khác. Giữ state để theo dõi mapping, snapshot nguồn và thao tác chưa rõ kết quả.

- Mất phản hồi tạo issue: chạy plan và đối soát source label/nội dung. Search index có thể trễ. Chỉ sau khi xác minh issue chưa tồn tại mới dùng `--mode apply --retry-create MAS-Txx` hoặc `MAS-EPIC`; phải xác nhận `RETRY MAS-Txx` hoặc `RETRY MAS-EPIC`, rồi `YES`.
- Mất phản hồi link: đọc lại hai đầu; chỉ retry có chủ ý sau `RETRY LINK`. Rank chưa rõ thì dừng và đọc lại plan trước lượt apply mới.
- Duplicate, parent/nội dung/assignee lệch, link đảo/dư hoặc nguồn đổi: dừng để review, không ghi đè hoặc tự xóa.
- Lock bỏ lại: xác minh tiến trình đã kết thúc trước khi dọn đúng lock; giữ `state.json`. Không chạy nhiều lượt nhập song song hoặc đổi journal để né đối soát.

Cơ chế đối soát và giới hạn search/API theo [README Jira](README.md). 109 tests Python đã kiểm logic importer bằng Jira giả. Lượt APPLY và CHECK độc lập ngày 11/12 xác nhận bộ MAS trên site thật; kết quả này không chứng minh API/UI/transaction MAS đã triển khai.

# Chuẩn bị và nhập bộ ticket D04 vào Jira

[Importer PST](pst_import.py) đọc trực tiếp [bộ ticket D04](../../docs/proposals/backend-project-setup-tickets.md), dùng lại engine `jira_batch.py`, transport và bộ chuyển ADF hiện có. Không thêm dependency. Đích cấu hình là site `https://datn-mingquanjp.atlassian.net`, project **DATN**, board **1**.

Bộ nguồn gồm **1 Epic, 8 Task, 8 WBS và 9 Blocks**. Đã nhập và CHECK trên Jira thật ngày 05/12/2026: Epic DATN-62, PST-T01–T08 tương ứng DATN-63–70; đủ nội dung, parent, assignee, labels, Blocks và Rank. `PST-T01`–`PST-T08` vẫn là mã truy vết thiết kế; dùng mã DATN thật khi đặt branch/commit/PR. Rank đi từ T01 đến T08 khi đủ phụ thuộc. Sau T02 có thể làm T03/T04 song song; sau T05 làm T06/T07 song song.

## 1. Xem trước không kết nối Jira

Chạy tại gốc repo bằng Python 3.9+:

```sh
python3 scripts/jira/pst_import.py --mode plan --offline
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/jira -p 'test_*.py' -v
```

Offline kiểm cấu trúc, WBS, Rank, hai chiều phụ thuộc và chuyển từng description sang ADF, gồm bảng tình huống và checkbox. Không hỏi credential, gọi Jira hoặc tạo journal. Muốn xuất nội dung đọc thêm, dùng `--manifest-out /tmp/datn-pst-manifest.json` với đường dẫn mới; file mode 0600, không ghi đè. Manifest sinh từ nguồn, không chỉnh tay hoặc commit như nguồn thứ hai.

## 2. Snapshot đã nhập và cách check lại

Bộ đã nhập dùng nguồn tại commit `0207f6130405f59b25160b11a6c79bd7cbe7ec0b`, không có `--source-base`. Vì vậy description giữ đường dẫn repo và mục tham chiếu kèm “link remote chờ bàn giao”. Script không tự thay description đã tạo. Không thêm source-base hoặc sửa fingerprint của journal để cố làm khớp tài liệu mới.

Proposal và phần mở đầu bộ ticket sau lượt nhập có cập nhật bàn giao DATN-63 nên hash đã đổi; snapshot nhập không đổi. Để check bộ trên Jira, dùng checkout riêng từ snapshot trên (chọn đường dẫn mới nếu thư mục đã tồn tại):

```sh
git fetch origin 0207f6130405f59b25160b11a6c79bd7cbe7ec0b
git worktree add --detach /private/tmp/ai-staffing-pst-import-check 0207f6130405f59b25160b11a6c79bd7cbe7ec0b
cd /private/tmp/ai-staffing-pst-import-check
python3 scripts/jira/pst_import.py --mode check
```

Không cần sao chép journal gốc sang checkout kiểm: `check` tìm issue theo source label rồi đối soát nội dung và quan hệ. Giữ journal gốc `.local/jira-pst/state.json`. Dọn checkout bằng `git worktree remove /private/tmp/ai-staffing-pst-import-check` từ checkout còn lại, sau khi xác nhận thư mục sạch.

Với lượt nhập mới thực sự dùng liên kết remote, `--source-base` chỉ nhận URL GitHub blob với SHA 40 ký tự trong repo `mingquanjp/prj-manage-system`, khớp tám nguồn local. Giữ nguyên giá trị cả lượt. Script không push hoặc xác minh commit tồn tại trên remote. Quy tắc này không đổi cách check bộ PST đã nhập ở trên.

## 3. Các lệnh online khi được phép nhập Jira

Bộ PST đã nhập đủ; dùng `check` từ snapshot mục 2 để đối soát. `apply` chỉ dành cho phần thực sự còn thiếu sau khi đã đọc plan, không dùng để sửa description hoặc tiến độ.

```sh
python3 scripts/jira/pst_import.py --mode diagnose
python3 scripts/jira/pst_import.py --mode plan
python3 scripts/jira/pst_import.py --mode apply
python3 scripts/jira/pst_import.py --mode check
```

- `diagnose`: chỉ đọc metadata site, project và board, không dùng manifest/journal.
- `plan`: chỉ đọc, đối soát issue đã có và liệt kê phần còn thiếu.
- `apply`: sau khi xem plan, xác nhận `YES` để tạo phần thiếu, parent Epic, assignee là tài khoản xác thực, labels, 9 Blocks và Rank của tám Task.
- `check`: chỉ đọc, đối soát nội dung/type/parent/assignee/labels, đủ chín issue, chiều Blocks và Rank.

Giữ cấu hình của lượt nhập (PST hiện không dùng source-base). Nếu token có scope cần gateway, dùng cùng `--cloud-id UUID_SITE_DATN` cho các lệnh online theo [hướng dẫn chung](README.md). Email/token nhập trong terminal tương tác, token ẩn; không gửi vào chat, tham số shell hoặc file. Script không đọc `.env`.

Apply không cập nhật description đã có, không xóa issue hoặc gửi comment, status, priority, sprint, deadline, estimate, remaining hay actual. Các đợt cũ giữ nội dung và thứ tự tương đối; vị trí của chúng so với các task PST có thể thay đổi khi xếp Rank.

## 4. Journal và mất phản hồi

Journal riêng cố định `.local/jira-pst/state.json`, mode 0600 và Git-ignore; có lock độc quyền, từ chối symlink. Không dùng journal auth/OAP/PCA/MSK cho đợt PST.

- Mất phản hồi tạo issue: plan và đối soát theo source label/nội dung. Search index có thể trễ. Chỉ sau khi xác minh issue chưa tồn tại mới dùng `--mode apply --retry-create PST-Txx` (Epic: `PST-EPIC`); phải xác nhận `RETRY PST-Txx` rồi `YES`.
- Mất phản hồi link: đọc lại hai đầu; chỉ retry có chủ ý sau xác nhận `RETRY LINK`. Rank chưa rõ: dừng, đọc lại bằng plan trước lượt apply mới.
- Duplicate, sai parent, nội dung thay đổi, link đảo/dư hoặc nguồn lệch: dừng để review; không ghi đè hoặc tự xóa.
- Lock bỏ lại: xác minh tiến trình đã kết thúc trước khi dọn đúng lock, giữ `state.json`. Không chạy nhiều lượt nhập song song hoặc ép retry để vượt đối soát.

Chi tiết transport, preflight và khôi phục được tái sử dụng theo [README Jira](README.md). Tests dùng Jira giả chỉ chứng minh logic importer; trạng thái Jira thật phải được xác nhận bằng plan/check online sau này.

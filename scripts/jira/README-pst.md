# Chuẩn bị và nhập bộ ticket D04 vào Jira

[Importer PST](pst_import.py) đọc trực tiếp [bộ ticket D04](../../docs/proposals/backend-project-setup-tickets.md), dùng lại engine `jira_batch.py`, transport và bộ chuyển ADF hiện có. Không thêm dependency. Đích cấu hình là site `https://datn-mingquanjp.atlassian.net`, project **DATN**, board **1**.

Bộ nguồn gồm **1 Epic, 8 Task, 8 WBS và 9 Blocks**. `PST-T01`–`PST-T08` là mã nguồn thiết kế; mã DATN chỉ có sau khi tạo và đối soát trên Jira. Rank đi từ T01 đến T08 khi đủ phụ thuộc. Sau T02 có thể làm T03/T04 song song; sau T05 làm T06/T07 song song.

## 1. Xem trước không kết nối Jira

Chạy tại gốc repo bằng Python 3.9+:

```sh
python3 scripts/jira/pst_import.py --mode plan --offline
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/jira -p 'test_*.py' -v
```

Offline kiểm cấu trúc, WBS, Rank, hai chiều phụ thuộc và chuyển từng description sang ADF, gồm bảng tình huống và checkbox. Không hỏi credential, gọi Jira hoặc tạo journal. Muốn xuất nội dung đọc thêm, dùng `--manifest-out /tmp/datn-pst-manifest.json` với đường dẫn mới; file mode 0600, không ghi đè. Manifest sinh từ nguồn, không chỉnh tay hoặc commit như nguồn thứ hai.

## 2. Nguồn và liên kết trong description

Giữ nguyên nội dung nguồn từ lúc plan đến check. Chưa bàn giao Git thì link được ghi bằng đường dẫn repo và mục tham chiếu, kèm “link remote chờ bàn giao”; script không bịa URL hoặc mã DATN. Nên bàn giao nguồn trước khi apply để người đọc Jira mở được các mục kiểm tra và thiết kế.

Khi đã có commit **đã push và mở được trên GitHub**, thêm cùng giá trị vào mọi lệnh plan/apply/check:

```text
--source-base https://github.com/mingquanjp/prj-manage-system/blob/FULL_COMMIT_SHA
```

Thay SHA bằng 40 ký tự thật. Script kiểm tám nguồn local khớp nội dung trong commit: tickets, proposal, SQL plan, OpenAPI PST, FR, workflow Jira–GitHub, workflow dự án và web README. Script không push hoặc xác minh commit tồn tại trên remote. Đổi nội dung hoặc source-base giữa lượt sẽ bị guard từ chối; không xóa journal để vượt guard.

## 3. Các lệnh online khi được phép nhập Jira

Các lệnh dưới đây là hướng dẫn cho lượt nhập sau; việc chuẩn bị script chưa ghi lên Jira.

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

Thêm cùng `--source-base` đã chọn vào plan/apply/check. Nếu token có scope cần gateway, dùng cùng `--cloud-id UUID_SITE_DATN` cho các lệnh online theo [hướng dẫn chung](README.md). Email/token nhập trong terminal tương tác, token ẩn; không gửi vào chat, tham số shell hoặc file. Script không đọc `.env`.

Apply không cập nhật description đã có, không xóa issue hoặc gửi comment, status, priority, sprint, deadline, estimate, remaining hay actual. Các đợt cũ giữ nội dung và thứ tự tương đối; vị trí của chúng so với các task PST có thể thay đổi khi xếp Rank.

## 4. Journal và mất phản hồi

Journal riêng cố định `.local/jira-pst/state.json`, mode 0600 và Git-ignore; có lock độc quyền, từ chối symlink. Không dùng journal auth/OAP/PCA/MSK cho đợt PST.

- Mất phản hồi tạo issue: plan và đối soát theo source label/nội dung. Search index có thể trễ. Chỉ sau khi xác minh issue chưa tồn tại mới dùng `--mode apply --retry-create PST-Txx` (Epic: `PST-EPIC`); phải xác nhận `RETRY PST-Txx` rồi `YES`.
- Mất phản hồi link: đọc lại hai đầu; chỉ retry có chủ ý sau xác nhận `RETRY LINK`. Rank chưa rõ: dừng, đọc lại bằng plan trước lượt apply mới.
- Duplicate, sai parent, nội dung thay đổi, link đảo/dư hoặc nguồn lệch: dừng để review; không ghi đè hoặc tự xóa.
- Lock bỏ lại: xác minh tiến trình đã kết thúc trước khi dọn đúng lock, giữ `state.json`. Không chạy nhiều lượt nhập song song hoặc ép retry để vượt đối soát.

Chi tiết transport, preflight và khôi phục được tái sử dụng theo [README Jira](README.md). Tests dùng Jira giả chỉ chứng minh logic importer; trạng thái Jira thật phải được xác nhận bằng plan/check online sau này.

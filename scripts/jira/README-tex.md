# Nhập bộ ticket thực hiện và nghiệm thu vào Jira

[Importer TEX](tex_import.py) đọc [bộ ticket](../../docs/proposals/backend-task-execution-tickets.md), dùng cho project DATN, board 1 tại `https://datn-mingquanjp.atlassian.net`. Đã nhập và CHECK đủ 1 Epic, 9 Task và 12 Blocks: Epic [DATN-82](https://datn-mingquanjp.atlassian.net/browse/DATN-82), TEX-T01 tới TEX-T09 tương ứng DATN-83 tới DATN-91. Nguồn để đối soát lại ở [mục 5](#5-snapshot-đã-nhập).

Script dùng lại `jira_batch.py`, transport, nhập token và chuyển ADF hiện có. Chạy bằng Python 3.9+ với thư viện chuẩn. Description lấy trực tiếp từ Markdown, gồm bảng tình huống, tiêu chí chưa hoàn thành và liên kết nguồn.

## 1. Xem trước offline

Tại gốc repo:

```sh
python3 scripts/jira/tex_import.py --mode plan --offline
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/jira -p 'test_*.py' -v
```

Offline kiểm WBS, Rank, phụ thuộc hai chiều và chuyển description sang ADF; không hỏi token, gọi Jira hoặc tạo journal. Các test dùng Jira giả để kiểm điều phối và lỗi mất phản hồi.

Để xem toàn bộ nội dung, thêm `--manifest-out /tmp/datn-tex-manifest.json` với đường dẫn chưa tồn tại. File sinh ra có mode 0600 và không bị ghi đè. Sửa nội dung tại Markdown rồi sinh lại; manifest không phải nguồn để chỉnh tay hoặc đưa vào Git.

Rank theo T01 tới T09. Sau T02, T03/T04 làm song song; sau T06, T07/T08 làm song song. Tối đa hai task triển khai; DB và browser dùng luân phiên.

## 2. Liên kết và phiên bản nguồn

Khi nguồn chưa được bàn giao trên GitHub, description ghi đường dẫn repo kèm "link remote chờ bàn giao". Muốn liên kết mở được từ Jira, xác minh nguồn đã push rồi thêm cùng giá trị sau vào các lệnh plan/apply/check:

```text
--source-base https://github.com/mingquanjp/prj-manage-system/blob/FULL_COMMIT_SHA
```

Thay FULL_COMMIT_SHA bằng SHA 40 ký tự thật. Script kiểm 13 nguồn local khớp commit: bộ ticket, proposal, SQL plan, canonical TEX/PCA, FR, workflow Jira/Git, workflow dự án, workflow effort, brief UI, delivery-plan, kiến trúc và bảo mật. Kiểm local chưa xác nhận commit tồn tại trên remote; người chạy mở URL để xác minh trước khi nhập.

Giữ nguyên nguồn, source-base và tài khoản trong cả lượt. Journal gắn với fingerprint nguồn; nguồn thay đổi thì dừng đối soát. Sau import, giữ snapshot của lượt nhập để chạy check lại. Không xóa journal, đổi fingerprint hoặc chạy apply để đồng bộ description sau khi task đã bắt đầu làm.

## 3. Nhập và đối soát trên Jira

Bộ TEX đã nhập đủ. Dùng check từ snapshot tại mục 5 để đối soát; chỉ dùng apply khi có phần thiếu đã được xác minh và được giao xử lý:

```sh
python3 scripts/jira/tex_import.py --mode plan
python3 scripts/jira/tex_import.py --mode apply
python3 scripts/jira/tex_import.py --mode check
```

- `plan` chỉ đọc metadata và issue, báo phần đã có hoặc còn thiếu.
- `apply` kiểm lại plan rồi yêu cầu gõ `YES`. Script tạo phần thiếu, parent Epic, assignee là tài khoản xác thực, labels, 12 Blocks và Rank của 9 Task.
- `check` chỉ đọc để đối soát đủ 10 issue, nội dung, type/parent/assignee/labels, chiều Blocks và Rank.

Nếu cần kiểm site/project/board riêng, chạy `python3 scripts/jira/tex_import.py --mode diagnose`. Email và token nhập tại terminal tương tác; token được ẩn và chỉ giữ trong bộ nhớ. Script không đọc `.env`. Với token có scope cần gateway, dùng cùng `--cloud-id UUID_SITE_DATN` cho các lệnh online theo [hướng dẫn chung](README.md).

Labels của đợt là `task-execution`, `datn-tex-v1` và `source-tex-*`. Apply chỉ tạo issue/link và xếp Rank của task TEX. Script không sửa ticket đã có, gửi comment, chuyển trạng thái hoặc đặt priority, sprint, deadline, estimate, remaining hay actual. Thứ tự tương đối của các task cũ được giữ; vị trí của chúng so với TEX có thể đổi.

## 4. Journal và lỗi mất phản hồi

Journal cố định ở `.local/jira-tex/state.json`, mode 0600, được Git ignore và có lock. Script từ chối symlink hoặc journal của đợt khác.

- Mất phản hồi tạo issue: chạy plan, tìm theo source label và kiểm nội dung. Search có thể trễ; chưa thấy issue chưa đủ để tạo lại. Chỉ khi xác minh chưa tạo mới dùng `--mode apply --retry-create TEX-Txx` hoặc `TEX-EPIC`, xác nhận `RETRY TEX-Txx` hoặc `RETRY TEX-EPIC`, rồi `YES`.
- Mất phản hồi tạo link: đọc lại hai đầu; nếu vẫn thiếu, lượt apply yêu cầu `RETRY LINK` trước khi thử lại. Rank chưa rõ thì đọc lại bằng plan trước lượt apply mới.
- Có duplicate, sai parent/nội dung/assignee, link đảo chiều hoặc nguồn đổi: dừng để review. Script không ghi đè hoặc tự xóa.
- Lock bị bỏ lại: xác minh tiến trình đã kết thúc trước khi dọn đúng lock; giữ state.json và không nhập song song.

Giới hạn search/API và cách bảo vệ credential dùng chung tại [README Jira](README.md). Offline và Jira giả chỉ kiểm logic importer; kết quả nhập thật của bộ TEX được ghi tại mục 5, không chứng minh chức năng TEX đã chạy.

## 5. Snapshot đã nhập

Nguồn nhập khớp commit `d8e377edb52669674c4bdddbd6382767c1eeb971`, không dùng `--source-base`. Description trên Jira giữ đường dẫn repo kèm "link remote chờ bàn giao". Cập nhật tài liệu bàn giao sau commit này không thay nội dung đã nhập.

Lượt APPLY và CHECK đã xác nhận đủ 10 issue, nội dung, type/parent/assignee/labels, 12 Blocks đúng chiều và Rank T01 tới T09. Đọc lại qua kết nối Atlassian cũng thấy đủ issue, parent và Blocks, đúng thứ tự Rank. Journal không còn pending và lock đã được giải phóng; không tự chuyển trạng thái hoặc đặt estimate.

Sau khi nguồn đã push, dùng checkout riêng để kiểm lại (chọn đường dẫn khác nếu đã tồn tại):

```sh
git fetch origin d8e377edb52669674c4bdddbd6382767c1eeb971
git worktree add --detach /private/tmp/tex-import-check d8e377edb52669674c4bdddbd6382767c1eeb971
cd /private/tmp/tex-import-check
python3 scripts/jira/tex_import.py --mode check
```

Không thêm `--source-base`. Check tìm theo source label và đối soát; không cần sao chép journal. Giữ journal gốc `.local/jira-tex/state.json`, không sửa fingerprint hoặc chạy apply từ nguồn mới để ép khớp. Kết quả này xác nhận việc nhập Jira, chưa có bằng chứng runtime TEX.

# TaskAssign — Quản lý dự án và hỗ trợ phân công nhân sự

Đồ án tốt nghiệp xây dựng hệ thống quản lý dự án, công việc và hồ sơ năng lực, hỗ trợ phụ trách chuyên môn lựa chọn người thực hiện phù hợp.

Hướng nghiệp vụ dành cho doanh nghiệp nhỏ–vừa: **năng lực đã công nhận → yêu cầu công việc → tra cứu/gợi ý → xác nhận phân công → thực hiện → nghiệm thu**. Hệ thống hỗ trợ quyết định, không tự động giao việc.

Chạy local bằng `pnpm dev` tại `web/`. [Bản đồ tài liệu](docs/README.md) dẫn nguồn nghiệp vụ, contract, hướng dẫn sử dụng và bằng chứng; [mục lục lịch sử](docs/archive/README.md) giúp tra các quyết định và bàn giao cũ.

## Hiện trạng triển khai

Mốc đối chiếu 10/12/2026: đã có UI/API/PostgreSQL cho đăng nhập, tổ chức/tài khoản/hồ sơ, kỹ năng thủ công và thiết lập dự án đến **Chờ phân công**. Bản giao diện server10/12 có kết quả kiểm riêng ở [evidence UI](scripts/authdb/evidence/ui-2026-12-10.md). Merge hoặc có màn hình prototype không đồng nghĩa toàn bộ FR đã hoàn thành.

| Luồng | Bàn giao và giới hạn |
| --- | --- |
| Auth, cấp tài khoản, tổ chức | [Runbook auth/OAP](docs/api/auth-runbook.md); cấp lại/gửi lại, đổi mật khẩu tự nguyện và quản trị quyền còn phần tiếp nối |
| Hồ sơ cá nhân và HR | [Đề nghị/xét duyệt F1–F3](docs/api/auth-runbook.md#8-datn-46--pca-t10--demo-hồ-sơ-ngày26112026), [HR sửa trực tiếp F4](docs/api/auth-runbook.md#9-datn-48--pca-t12--ui-hr-hồ-sơ-hành-chính) |
| Kỹ năng MANUAL | [Demo và FR coverage](docs/api/auth-runbook.md#11-datn-61--msk-t12--demo-kỹ-năng-ngày03122026); căn cứ hiện mới có văn bản |
| Dự án/nhóm/task/requirements | [Demo PST](docs/api/auth-runbook.md#12-datn-70--pst-t08--demo-thiết-lập-dự-án-ngày-10122026); chưa assignment/Start/execution |
| Phân công, nhật ký/nghiệm thu, CV, gợi ý | Còn prototype/thiết kế hoặc chưa triển khai; không coi dữ liệu mô phỏng là API/DB thật |

## Phạm vi nghiệp vụ

Đây là **thiết kế đích đã chốt**, không phải danh sách tính năng đều đã chạy.

### Vai trò và trách nhiệm

| Vai trò / trách nhiệm | Phạm vi chính |
|---|---|
| Quản trị viên — Admin | Quản lý tài khoản; tạo tài khoản kèm hồ sơ nhân viên ban đầu trong cùng thao tác |
| Nhân sự — HR | Quản lý hồ sơ hành chính/CV; duyệt cập nhật thông tin cá nhân; quản lý phòng ban, vị trí và cấp bậc |
| Giám đốc — Director | Quản lý nhóm/danh mục kỹ năng, xét duyệt kỹ năng có căn cứ; tạo dự án kèm chọn PM và thay PM |
| Quản lý dự án — PM | Chỉ định PTCM; theo dõi, bắt đầu, hoàn thành, đóng hoặc hủy dự án theo điều kiện |
| Phụ trách chuyên môn — PTCM | Thiết lập nhóm/task, yêu cầu kỹ năng; phân công, thay/thu hồi người thực hiện và nghiệm thu; duyệt hiệu chỉnh nhật ký sau khóa |
| Nhân viên | Quản lý thông tin/CV của mình, gửi đề nghị cập nhật; thực hiện task được giao, ghi nhật ký và nộp kết quả |

Admin, HR và Director là vai trò hệ thống. **PM/PTCM là trách nhiệm theo từng dự án**, không phải role toàn hệ thống; một người có thể kiêm nhiệm. Quyền cá nhân của nhân viên không đồng nghĩa được xem hồ sơ người khác.

### Nguyên tắc cốt lõi

- Dự án có cấu trúc **nhóm công việc → công việc**, không có cây task nhiều cấp. Task là đơn vị phân công và nghiệm thu.
- Giám đốc chọn PM ngay khi tạo dự án; người tạo không tự trở thành PM. PM không kiêm PTCM không có quyền phân công/nghiệm thu.
- PTCM không nhận/thực hiện task trong chính dự án phụ trách; chỉ định PTCM phải tránh công việc đang được giao và xung đột với đầu ra cũ của chính người đó. Không có reviewer thay thế.
- Nguồn ứng viên là nhân sự toàn công ty đủ điều kiện, không cần lập đội dự án trước. Nhánh thủ công và gợi ý dùng chung dữ liệu chính thức; quyết định cuối cùng thuộc PTCM.
- Kỹ năng chỉ trở thành năng lực chính thức sau xét duyệt của Giám đốc. CV/trích xuất không tự công nhận kỹ năng; không có bước phê duyệt tệp CV.
- Tra cứu PM/PTCM giới hạn ở thông tin nghề nghiệp, năng lực, kinh nghiệm/kết quả và tải tổng hợp được phép. Không mở dữ liệu liên hệ, địa chỉ, CV gốc hoặc toàn bộ task/nhật ký dự án khác.
- Nhân viên tự ghi nhật ký theo ngày, thời lượng và nội dung; không dùng timer, không tự sinh giờ từ trạng thái. Nghiệm thu đầu ra tách khỏi độ đầy đủ của nhật ký.
- Địa chỉ phải bổ sung khi hoàn thiện hồ sơ nhưng không bắt Admin nhập lúc tạo. Chủ hồ sơ đề nghị cập nhật, HR duyệt hoặc sửa trực tiếp; thiếu địa chỉ không chặn làm việc.
- Phương pháp gợi ý định hướng luật và chấm điểm giải thích được, không bắt buộc học máy. Công thức và tham số chấm điểm còn cần chốt; trọng số yêu cầu task nguyên1–5 đã chốt riêng tại PST; không coi số demo là ràng buộc nghiệp vụ.

Không mở rộng thành HRM đầy đủ, chấm công/lương, sprint, duyệt kế hoạch, tối ưu lịch, tích hợp GitHub/Slack, OCR hoặc tự động giao việc. Xem [phạm vi sản phẩm](.claude/docs/product_scope.md) và [phân quyền](.claude/docs/roles_permissions.md) để biết ranh giới đầy đủ.

## Công nghệ

| Thành phần | Công nghệ / trạng thái |
|---|---|
| Frontend | React 19, TypeScript, Vite, Tailwind CSS 4, React Router |
| UI | Primitives tùy biến theo mô hình shadcn/Radix; chuẩn visual tại web/README |
| Backend | Go; chi v5 cho HTTP, pgx v5 cho PostgreSQL |
| Database | PostgreSQL; cấu hình hiện có hỗ trợ Neon, không hardcode nhà cung cấp |
| Migration | golang-migrate, SQL nhúng bằng `embed.FS` |
| Kiểm tra | Node test runner cho harness/model demo; Go test/vet/build cho backend |

Phiên bản Go tối thiểu theo [`go.mod`](go.mod). Frontend dùng **Node 24.x**, **pnpm 11.x**, pin **pnpm 11.19.0** tại `web/package.json`; giữ lockfile khi cài đặt. Cách chạy và cổng kiểm chi tiết tại [web README](web/README.md).

## Chạy local

Cần Node24/pnpm11, Go theo go.mod, Python3 và Docker Desktop đang chạy. Từ root repo:

```bash
cd web
pnpm install --frozen-lockfile
pnpm dev
```

Mở [http://127.0.0.1:5174](http://127.0.0.1:5174). Swagger trên cùng backend tại [http://127.0.0.1:8080/docs/](http://127.0.0.1:8080/docs/). Một lệnh khởi động FE + Go auth local, không tự dừng sau20phút. Ctrl+C dừng cả hai. Runner chỉ dùng PostgreSQL local sở hữu, tạo DB giả riêng theo lượt chạy và dọn khi dừng; không đọc `.env` thật hoặc dùng Neon. Khởi động lại không giữ thay đổi dữ liệu local. Xem [hướng dẫn FE auth](web/README.md#chạy-fe-auth-thật--datn-19--auth-t18).

Chỉ xem các màn nghiệp vụ prototype, không cần Go/Docker/DB:

```bash
pnpm dev:demo
```

Hai chế độ dùng cùng cổng 5174, chạy từng chế độ một. Server dùng quyền và dữ liệu PostgreSQL; prototype dùng danh tính/dữ liệu mô phỏng. Tài khoản, cách đổi vai và các bước trình bày tại [runbook demo](docs/api/auth-runbook.md), [tài khoản tổng hợp](docs/api/demo-accounts.md).

### Cách xem luồng chính

Chọn luồng hồ sơ, kỹ năng hoặc dự án trong runbook, đăng nhập đúng vai và kiểm lại dữ liệu sau reload. Đối với prototype, thay đổi chỉ giữ trong bộ nhớ; điểm gợi ý mẫu không phải engine thật.

## Backend và database

- Localdev do `pnpm dev` quản lý. Runner tạo/dọn DB tổng hợp riêng mỗi lượt; xem [hướng dẫn local](web/README.md#chạy-fe-auth-thật--datn-19--auth-t18).
- Integration chỉ dùng [runner PG18 sở hữu](scripts/authdb/README.md), chạy tuần tự. Không lấy `DATABASE_URL` hoặc `.env` thay DB test.
- Source hiện có migration đến `000008`; migration cũ bất biến. Dictionary/DBML là thiết kế đích, không là snapshot toàn bộ DB đang chạy. Không tự áp migration/seed/rollback lên DB thật.
- Chạy `cmd/server` với môi trường riêng cần xác nhận đích trước; biến cấu hình theo [bàn giao config](docs/proposals/backend-auth-session-implementation.md#632-tích-hợp-loaderstartup--datn-4--auth-t03-08112026). Mail thực dùng [runbook Gmail](cmd/gmail-setup/README.md). Swagger dev theo [hướng dẫn API](docs/api/README.md).
- [Ghi nhận chuẩn bị backend 05–06/11](docs/archive/backend-preparation-2026-11.md) là lịch sử, không dùng các số head hoặc câu chưa triển khai cũ làm hướng dẫn hiện nay.

## Kiểm tra chất lượng

### Frontend

Từ `web/`:

```bash
pnpm check
```

Lệnh chạy harness/kiểm kê nguồn, lint, format check, typecheck, các test frontend/model và build. Kiểm browser/PG vẫn là lượt riêng, không được suy từ adapter tests.

### Backend

Từ thư mục gốc:

```bash
go vet ./...
go test ./... -count=1
go build ./...
```

Lệnh Go mặc định chạy các test không cần DB. Các integration tests có build tag `integration` kiểm migration, repository và HTTP theo phạm vi feature trên PostgreSQL 18 test local sở hữu. Dùng [runner và lệnh DATN-18](scripts/authdb/README.md#tích-hợp-http-và-postgresql--datn-18--auth-t17) để xác minh đích và cấp biến test. Bằng chứng backend không thay kiểm browser/FE hoặc xác nhận Neon đã nâng schema.

### Tài liệu và harness

```bash
node --test scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Harness kiểm tra điểm vào, nguồn cần thiết, đường dẫn và Git ignore; không chứng minh nội dung nghiệp vụ hoặc UI/API đúng. Chế độ `--staged` dành cho bước chuẩn bị bàn giao Git, không tự stage/commit.

`make check` có chạy fmt/tidy và có thể sửa file; không dùng như lệnh kiểm tra chỉ đọc hoặc thay cổng frontend. Chi tiết mức kiểm tra theo loại thay đổi tại [web/README.md](web/README.md).

## Cấu trúc repository

Các thư mục mã nguồn hiện có:

```text
.
├── web/
│   ├── src/
│   │   ├── components/           # UI primitives và thành phần dùng chung
│   │   ├── demo/                 # Model, fixture và test dữ liệu mô phỏng
│   │   └── features/             # Dự án và phân công
│   └── README.md                 # Cách chạy, kiểm tra và nguồn lịch sử FE
├── cmd/
│   ├── server/                  # Khởi chạy HTTP server
│   ├── migrate/                 # Công cụ migration
│   └── seed/                    # Công cụ dữ liệu mẫu legacy
├── internal/
│   ├── config/                  # Cấu hình và guard vận hành
│   ├── repository/postgres/     # Kết nối PostgreSQL
│   └── transport/http/          # Router, health và test
├── migrations/                  # SQL legacy và embed
├── db/seed/                     # SQL dữ liệu mẫu legacy
├── scripts/                     # Kiểm tra harness
├── .claude/docs/                # Workflow và đặc tả triển khai
├── docs/                        # Mục lục nguồn, quyết định và thiết kế DB/UI
└── AGENTS.md                    # Chỉ dẫn agent; CLAUDE.md trỏ cùng nguồn
```

Service/domain và adapter PostgreSQL/HTTP đã có theo feature. Matching và các phần tiếp nối vẫn theo [kiến trúc](.claude/docs/architecture.md), không coi package dự kiến là code đã triển khai.

## Tài liệu và nguồn chuẩn

Bắt đầu tại **[docs/README.md](docs/README.md)** để chọn đúng tài liệu theo miền.

| Cần tìm | Nguồn |
|---|---|
| Phạm vi, vai trò và workflow | [Phạm vi](.claude/docs/product_scope.md), [phân quyền](.claude/docs/roles_permissions.md), [dự án/phân công](.claude/docs/project_task_assignment_workflow.md) |
| Quyết định DB hiện hành | [Sổ quyết định — ưu tiên phần hiện hành/Bàn giao](docs/design/database-review-decisions-2026-10-14.md) |
| Chốt tạo tài khoản và địa chỉ | [Bổ sung 20/10/2026](docs/business-baseline-2026-10-20.md) |
| Bảng, quan hệ và trường dữ liệu | [Tổng quan 33 bảng](docs/design/database-proposal-2026-10-14.md), [dictionary 5A](docs/design/database-step5a-core-dictionary-2026-10-14.md), [dictionary 5B](docs/design/database-step5b-supporting-dictionary-2026-10-14.md), [DBML](docs/design/database-proposal-2026-10-14.dbml) |
| Chuẩn bị chuyển đổi schema | [Mapping hiện trạng → đích](docs/design/database-step5c-migration-map-2026-10-14.md) |
| Frontend và harness | [web/README.md](web/README.md), [AGENTS.md](AGENTS.md) |
| Kiến trúc, API, bảo mật | [Kiến trúc](.claude/docs/architecture.md), [API contract](.claude/docs/api_design.md), [bảo mật](.claude/docs/security.md) |

README là bản giới thiệu và hướng dẫn vào dự án, **không thay nguồn quyết định**. Quyết định đã xác nhận và phần hiện hành/Bàn giao ưu tiên nội dung cũ bị thay thế. Code legacy, Make/export và nghiên cứu không tự ghi đè nghiệp vụ mới; tài liệu lịch sử không phải checklist tính năng đã hoàn thành.

## Quy trình phát triển và nhánh Git

- Theo [workflow solo Jira–GitHub](docs/ai/workflow.md) và [mẫu giao việc](docs/ai/task-template.md); PR dùng [template chung](.github/pull_request_template.md). Ví dụ nhánh `feature/DATN-2-auth-contract`, commit/PR `docs(auth): finalize authentication contract [DATN-2]`; mã `AUTH-T01` là mã nội bộ, không thay mã Jira.
- `main`: bản tích hợp hiện hành; xem nhánh này khi đánh giá trạng thái mới nhất.
- Mỗi đợt feature/fix có phạm vi riêng, đối chiếu nguồn → triển khai → kiểm tra phù hợp → review → bàn giao; không tự mở rộng nghiệp vụ/schema/công thức.
- Chỉ dẫn cho agent tại [AGENTS.md](AGENTS.md); chuẩn UI và sổ từng đợt frontend tại [web/README.md](web/README.md).
- Commit dùng tiếng Anh; giao diện và bình luận code dùng tiếng Việt. Không đưa bí mật, `node_modules` hoặc `dist` vào Git.
- Các nhánh mốc dưới đây được giữ để tham khảo và trình bày; không tự xóa khi chưa được đồng ý.

| Nhánh mốc | Nội dung |
|---|---|
| `feature/ui-business-baseline-sync` | Mốc đồng bộ tài liệu nghiệp vụ và thiết kế DB |
| `feature/harness-handoff-checks` | Mốc xây dựng harness tối thiểu |
| `feature/project-setup-ui` | Mốc UI thiết lập dự án, nhóm/task và phân công |

Các mốc đã nằm trong lịch sử `main`, không phải feature còn chờ tích hợp.

<details>
<summary>Tag bảo toàn ba nhánh legacy — không dùng làm nguồn triển khai</summary>

| Tag | Commit gốc / ý nghĩa |
|---|---|
| `archive/documentation-inconsistencies-2026-10-21` | `cfa26cd` — tài liệu cũ đã được thay thế; mô tả pooling còn phù hợp được sửa riêng |
| `archive/two-level-task-hierarchy-2026-10-21` | `704b8e7` — giữ lịch sử quyết định hai tầng; không lấy lại sửa trực tiếp migration 000001 |
| `archive/migrate-reset-and-seed-hardening-2026-10-21` | `1ff7b0e` — sửa an toàn được áp dụng có chọn lọc; không lấy lại seed/role/quy trình duyệt cũ |

Các tag cho phép truy vết hoặc khôi phục commit cũ, không có nghĩa toàn bộ nội dung đó đã được merge hoặc còn phù hợp nghiệp vụ.

</details>

# PostgreSQL test — cách chạy, guard và bằng chứng

Runner này dùng cho auth, OAP, PCA, MSK, PST và MAS. Bắt đầu ở phần vận hành bên dưới; chỉ mở evidence của miền đang làm. Không dùng DB test thay môi trường ứng dụng lâu dài hoặc DB thật.

## Tra bằng chứng theo miền

| Miền | Lịch sử kiểm và bàn giao |
| --- | --- |
| Giao diện mới — 10/12/2026 | [Evidence](evidence/ui-2026-12-10.md) |
| MAS — tra cứu và phân công thủ công | [Evidence](evidence/mas.md) |
| PST — thiết lập dự án và công việc | [Evidence](evidence/pst.md) |
| MSK — kỹ năng thủ công | [Evidence](evidence/msk.md) |
| PCA — đề nghị và quản trị hồ sơ | [Evidence](evidence/pca.md) |
| OAP — tổ chức, cấp tài khoản và hồ sơ | [Evidence](evidence/oap.md) |
| Auth — phiên và đổi mật khẩu lần đầu | [Evidence](evidence/auth.md) |

## Điều kiện và tài nguyên

Cần Python 3 stdlib, Go theo go.mod, Docker local qua Unix socket và image chính thức `postgres:18`. Lần `up` đầu tải image; container dùng image ID bất biến đã tải, state lưu ID để kiểm lại. Tag major nhận patch mới khi tạo mới; không khẳng định patch/digest đã pin cho mọi máy. PostgreSQL 18 dùng volume tại `/var/lib/postgresql` theo [tài liệu image chính thức](https://github.com/docker-library/docs/blob/master/postgres/README.md).

| Tài nguyên | Giá trị |
|---|---|
| Container | `ai-staffing-auth-test` |
| Volume | `ai-staffing-auth-test-data` |
| Endpoint host | `127.0.0.1:55438` → container `5432` |
| Database | `ai_staffing_auth_test` |
| User/DB owner | `ai_staffing_test` |
| State bí mật | `.local/authdb/state.json`, quyền 0600, Git ignore |

Password ngẫu nhiên chỉ dùng local test, sinh khi tạo mới; không in URL/password. User bootstrap của image là superuser trong cluster test riêng; không là mô hình quyền runtime production. Không dùng credential này cho app hoặc mailbox thật. Docker admin vẫn có thể inspect credential container: đây không phải kho bí mật production.


## Ứng dụng local và test dùng DB riêng

`pnpm dev` tại web gọi [runner local](../dev.py), tái dùng guard Docker/owner/cluster ở module này để dựng DB ngẫu nhiên `auth_dev_*` riêng. `cmd/localdev` chạy HTTP auth thực liên tục đến Ctrl+C và chỉ dọn DB vừa tạo; không dùng `auth_case_*` hoặc nạp fixture test làm runtime. DB gốc theo thiết kế giữ0bảng; kiểm thử `auth_case_*` và localdev không dùng chung dữ liệu. Không tự quét DB còn lại sau crash. Các lệnh `stop`/`destroy` bên dưới sẽ ngắt cả localdev đang dùng cluster; cần dừng `pnpm dev` trước, không chạy destroy để sửa UI.


## Lệnh từ root repo

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py stop
# Khởi động lại cùng container/volume, không reset dữ liệu:
python3 scripts/authdb/manage.py up
# Xóa tài nguyên TEST sở hữu, mất dữ liệu test; không xóa image:
python3 scripts/authdb/manage.py destroy --confirm ai-staffing-auth-test
```

Không chạy `go run ./scripts/authdb/probe.go` trực tiếp: probe không có guard sở hữu Docker, chỉ được runner gọi sau khi kiểm đích.

`check` chỉ SELECT metadata: major/name/user/DB owner/số bảng public/cluster system ID. Không chạy migration, seed hoặc đọc dữ liệu nhân viên. Probe psql dùng TCP/password trong container; probe Go dùng TCP loopback từ host và đối chiếu cùng metadata/cluster. Không chỉ dùng pg_isready hoặc mở port làm bằng chứng credential/đích đúng.

`stop` giữ volume và state. `destroy` yêu cầu xác nhận tên, kiểm engine/container ID/image ID/nhãn owner trên container + volume/mount/port trước xóa. Chỉ xóa hai tài nguyên tên cố định, không prune hay dọn theo APP_ENV. Sai guard thì dừng.

Nếu tên container/volume đã tồn tại mà thiếu state: runner từ chối nhận làm tài nguyên của mình. Không xóa tài nguyên khác để vượt lỗi. Nếu tạo/xóa bị ngắt giữa chừng, có thể còn tài nguyên riêng chưa đủ state; giữ lại và đối chiếu thủ công ID/label/quyền sở hữu trước xử lý, không sửa state để nhận tài nguyên không rõ nguồn.


## Bàn giao runner cho DATN-7 và các DB tests sau

```sh
# Chỉ dùng khi task test/migration cụ thể đã được phép:
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -count=1
```

Runner kiểm đích trước, cấp `TEST_DATABASE_URL` từ state sở hữu và `AUTH_TEST_DB_SYSTEM_ID` từ metadata cluster đã đối chiếu vào subprocess, loại `DATABASE_URL`, `APP_ENV` và biến `PG*` từ shell. Nếu shell đã có `TEST_DATABASE_URL` khác state thì từ chối, không ghi đè âm thầm. Lệnh test phải yêu cầu biến test này, tự fail khi thiếu và không gọi loader dotenv. Không xuất URL/credential trong assertion, stdout hoặc lỗi driver.

`run` là wrapper chạy lệnh được người phát triển tin cậy, **không phải sandbox**: nó không ngăn một chương trình tùy ý tự đọc `.env` hoặc nối DB khác. Không đưa lệnh không review vào wrapper. Hai guard sở hữu/URL là điều kiện trước thao tác; không bảo vệ khỏi Docker admin thay container đồng thời.

Ghi nhận DATN-6 là bàn giao wrapper và kiểm môi trường; DATN-7 đã thêm integration runner dùng `TEST_DATABASE_URL` trực tiếp với pgx/migrate driver, không gọi `cmd/migrate up` vì lệnh đó đọc `DATABASE_URL` và có thể nạp dotenv dev. Không đổi/bỏ RequireDev để chạy test.


## Kiểm tra công cụ

```sh
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/authdb -p 'test_*.py' -v
node --test scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
```

Unit tests dùng Docker giả, không là bằng chứng PostgreSQL thật. Bằng chứng local thực chạy được ghi riêng tại proposal mục 6.1.7. Không tự chạy `destroy` trong test suite. Không dùng seed ứng dụng hoặc Neon làm DB test.


## Regression và head hiện hành

Head hiện hành của source là `000010` (mã công việc tự động theo dự án). Migration này giữ mã cũ và trạng thái cấp số, xem [SQL plan PST](../../docs/proposals/backend-project-setup-sql-plan.md#cập-nhật-mã-công-việc--17122026). Head `000009` thuộc DATN-73. Migration này giữ dữ liệu PST hợp lệ nhưng dừng khi có dữ liệu phân công legacy chưa được mapping; điều kiện nâng/down và bằng chứng ở [MAS](evidence/mas.md). Các số head cũ trong evidence chỉ có hiệu lực ở snapshot đó. Xác minh lại phiên bản/owner/drift trước mỗi đợt migration, không force version hoặc dùng `DATABASE_URL`/`.env`/Neon thay runner.

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Chỉ chạy khi được giao kiểm DB và guard xác nhận PG18 test thuộc sở hữu. Chạy suite và browser harness tuần tự. Lệnh trên là hướng dẫn tái hiện, không xác nhận một lượt chạy mới đã PASS. Khởi động/dừng browser harness theo runbook của miền; dọn đúng PID/DB case của lượt đó trước khi chuyển lượt.

## Tra cứu từ liên kết cũ

<details>
<summary>Chuyển tới snapshot theo ticket</summary>

<a id="review-giao-diện-mới--10122026"></a> <a id="lệnh-kiểm-và-chạy-lại"></a> <a id="review-và-giới-hạn"></a>
- [Review giao diện mới — 10/12/2026](evidence/ui-2026-12-10.md#review-giao-diện-mới--10122026)
<a id="datn-70--pst-t08--bàn-giao-thiết-lập-dự-án-ngày-1012"></a> <a id="ma-trận-pst-db0112"></a> <a id="lệnh-chạy-và-kết-quả"></a> <a id="kết-quả-kiểm-ngày-07122026"></a>
- [DATN-70 / PST-T08 — Bàn giao thiết lập dự án ngày 10/12](evidence/pst.md#datn-70--pst-t08--bàn-giao-thiết-lập-dự-án-ngày-1012)
<a id="datn-67--pst-t05--13-api-thiết-lập-dự-án"></a> <a id="đầu-vào-cho-datn-6869"></a> <a id="lệnh-thực-chạy-và-cleanup"></a> <a id="ma-trận-pst-db10-và-mức-bằng-chứng"></a> <a id="giới-hạn-bàn-giao"></a>
- [DATN-67 / PST-T05 — 13 API thiết lập dự án](evidence/pst.md#datn-67--pst-t05--13-api-thiết-lập-dự-án)
<a id="datn-65--pst-t03--tạo-tra-cứu-dự-án-và-chỉ-định-ptcm"></a> <a id="ports-và-hành-vi-cho-task-tiếp-nhận"></a> <a id="chạy-và-dọn"></a> <a id="ma-trận-kiểm-và-kết-quả"></a>
- [DATN-65 / PST-T03 — Tạo, tra cứu dự án và chỉ định PTCM](evidence/pst.md#datn-65--pst-t03--tạo-tra-cứu-dự-án-và-chỉ-định-ptcm)
<a id="datn-64--pst-t02--schema-thiết-lập-dự-án-và-task"></a> <a id="cách-nâng-kiểm-và-dọn"></a> <a id="bằng-chứng-và-giới-hạn"></a>
- [DATN-64 / PST-T02 — Schema thiết lập dự án và task](evidence/pst.md#datn-64--pst-t02--schema-thiết-lập-dự-án-và-task)
<a id="datn-66--pst-t04--nhóm-công-việc-và-đặc-tả-task-trước-phân-công"></a> <a id="hành-vi-và-đầu-vào-cho-tầng-http"></a> <a id="chạy-và-dọn-1"></a> <a id="ma-trận-kiểm"></a> <a id="kết-quả-lượt-kiểm-ngày06122026"></a>
- [DATN-66 / PST-T04 — Nhóm công việc và đặc tả task trước phân công](evidence/pst.md#datn-66--pst-t04--nhóm-công-việc-và-đặc-tả-task-trước-phân-công)
<a id="datn-61--msk-t12--ma-trận-bàn-giao-kỹ-năng"></a> <a id="fr-coverage-và-đầu-vào-d04"></a> <a id="lệnh-và-kết-quả-lượt-datn-61"></a>
- [DATN-61 / MSK-T12 — Ma trận bàn giao kỹ năng](evidence/msk.md#datn-61--msk-t12--ma-trận-bàn-giao-kỹ-năng)
<a id="datn-60--msk-t11--thông-báo-kỹ-năng-và-hồ-sơ-trên-ui-server"></a> <a id="chạy-và-dọn-2"></a> <a id="kịch-bản-kiểm"></a> <a id="kiểm-tự-động-và-bằng-chứng"></a> <a id="phân-loại-request-bị-hủy"></a>
- [DATN-60 / MSK-T11 — Thông báo kỹ năng và hồ sơ trên UI server](evidence/msk.md#datn-60--msk-t11--thông-báo-kỹ-năng-và-hồ-sơ-trên-ui-server)
<a id="datn-5859--msk-t0910--browser-ui-kỹ-năng-trên-postgresql-test"></a> <a id="chạy-hai-terminal"></a> <a id="fixture-để-kiểm-bằng-tay"></a> <a id="fault-và-signal-trong-harness"></a> <a id="kết-quả-kiểm-và-phạm-vi-bàn-giao--30112026"></a> <a id="giới-hạn-số-năm-và-rà-validation"></a> <a id="ma-trận-browser--postgresql"></a> <a id="đối-soát-và-cleanup"></a> <a id="giới-hạn-và-đầu-ra-tiếp-nhận"></a>
- [DATN-58/59 / MSK-T09–10 — Browser UI kỹ năng trên PostgreSQL test](evidence/msk.md#datn-5859--msk-t0910--browser-ui-kỹ-năng-trên-postgresql-test)
<a id="datn-52--msk-t03--api-danh-mục-kỹ-năng"></a> <a id="chạy-lại"></a> <a id="ma-trận-kiểm-1"></a> <a id="đầu-ra-và-giới-hạn"></a> <a id="kiểm-bản-ghép-datn-52-và-datn-54"></a>
- [DATN-52 / MSK-T03 — API danh mục kỹ năng](evidence/msk.md#datn-52--msk-t03--api-danh-mục-kỹ-năng)
<a id="datn-51--msk-t02--migration-kỹ-năng"></a> <a id="cách-chạy-và-đầu-vào"></a> <a id="bằng-chứng-msk-db0103"></a> <a id="bảo-toàn-và-rollback"></a>
- [DATN-51 / MSK-T02 — migration kỹ năng](evidence/msk.md#datn-51--msk-t02--migration-kỹ-năng)
<a id="datn-48--pca-t12--tiếp-nối-ui-hr"></a>
- [DATN-48 / PCA-T12 — tiếp nối UI HR](evidence/pca.md#datn-48--pca-t12--tiếp-nối-ui-hr)
<a id="datn-47--pca-t11--api-hr-sửa-trực-tiếp-hồ-sơ"></a>
- [DATN-47 / PCA-T11 — API HR sửa trực tiếp hồ sơ](evidence/pca.md#datn-47--pca-t11--api-hr-sửa-trực-tiếp-hồ-sơ)
<a id="datn-46--pca-t10--ma-trận-pg-và-regression"></a>
- [DATN-46 / PCA-T10 — ma trận PG và regression](evidence/pca.md#datn-46--pca-t10--ma-trận-pg-và-regression)
<a id="migration-auth-integration--datn-7--auth-t06"></a>
- [Migration auth integration — DATN-7 / AUTH-T06](evidence/auth.md#migration-auth-integration--datn-7--auth-t06)
<a id="truy-vấn-auth-integration--datn-8--auth-t07"></a>
- [Truy vấn auth integration — DATN-8 / AUTH-T07](evidence/auth.md#truy-vấn-auth-integration--datn-8--auth-t07)
<a id="transaction-auth-integration--datn-9--auth-t08"></a>
- [Transaction auth integration — DATN-9 / AUTH-T08](evidence/auth.md#transaction-auth-integration--datn-9--auth-t08)
<a id="đổi-mật-khẩu-lần-đầu-integration--datn-10--auth-t09"></a>
- [Đổi mật khẩu lần đầu integration — DATN-10 / AUTH-T09](evidence/auth.md#đổi-mật-khẩu-lần-đầu-integration--datn-10--auth-t09)
<a id="tích-hợp-http-và-postgresql--datn-18--auth-t17"></a>
- [Tích hợp HTTP và PostgreSQL — DATN-18 / AUTH-T17](evidence/auth.md#tích-hợp-http-và-postgresql--datn-18--auth-t17)
<a id="datn-24--migration-m1-cho-danh-mục-hồ-sơ-và-audit"></a>
- [DATN-24 — Migration M1 cho danh mục, hồ sơ và audit](evidence/oap.md#datn-24--migration-m1-cho-danh-mục-hồ-sơ-và-audit)
<a id="datn-25--repositoryservice-crud-danh-mục"></a>
- [DATN-25 — Repository/service CRUD danh mục](evidence/oap.md#datn-25--repositoryservice-crud-danh-mục)
<a id="datn-26--http-danh-mục-và-swagger-dev"></a>
- [DATN-26 — HTTP danh mục và Swagger dev](evidence/oap.md#datn-26--http-danh-mục-và-swagger-dev)
<a id="datn-28--api-hồ-sơ-chính-chủ"></a> <a id="triển-khai-và-đầu-vào-cho-oap-t07"></a> <a id="ca-kiểm-chứng"></a> <a id="lệnh-tái-hiện"></a>
- [DATN-28 — API hồ sơ chính chủ](evidence/oap.md#datn-28--api-hồ-sơ-chính-chủ)
<a id="datn-30--m2-bỏ-username-sequence-và-email-unique"></a> <a id="schema-và-consumer"></a> <a id="down-dirty-và-phục-hồi"></a> <a id="lệnh-và-phạm-vi-kiểm-chứng"></a> <a id="bằng-chứng-thực-chạy--17112026"></a>
- [DATN-30 — M2 bỏ username, sequence và email unique](evidence/oap.md#datn-30--m2-bỏ-username-sequence-và-email-unique)
<a id="datn-31--transaction-tạo-tài-khoản-và-hồ-sơ"></a> <a id="đầu-ra-cho-oap-t11"></a> <a id="commit-timeout-và-ghép-mail"></a> <a id="kiểm-thử-và-lệnh-tái-hiện"></a> <a id="bằng-chứng-thực-chạy--17112026-1"></a>
- [DATN-31 — Transaction tạo tài khoản và hồ sơ](evidence/oap.md#datn-31--transaction-tạo-tài-khoản-và-hồ-sơ)
<a id="datn-33--api-admin-cấp-và-tra-cứu-tài-khoản"></a> <a id="cấu-hình-chạy"></a> <a id="hành-vi-bàn-giao-oap-t12"></a> <a id="lệnh-kiểm-tra"></a> <a id="bằng-chứng-thực-chạy--18112026"></a>
- [DATN-33 — API Admin cấp và tra cứu tài khoản](evidence/oap.md#datn-33--api-admin-cấp-và-tra-cứu-tài-khoản)
<a id="datn-35--ma-trận-bàn-giao-postgresql-oap"></a>
- [DATN-35 — ma trận bàn giao PostgreSQL OAP](evidence/oap.md#datn-35--ma-trận-bàn-giao-postgresql-oap)
<a id="datn-38--pca-t02--schema-đề-nghị-hồ-sơ-và-thông-báo"></a> <a id="tái-hiện-và-bằng-chứng"></a>
- [DATN-38 — PCA-T02 — schema đề nghị hồ sơ và thông báo](evidence/pca.md#datn-38--pca-t02--schema-đề-nghị-hồ-sơ-và-thông-báo)
<a id="datn-39--pca-t03--gửi-và-đọc-đề-nghị-hồ-sơ"></a> <a id="đầu-ra-và-cách-nối-tiếp"></a> <a id="kiểm-và-tái-hiện"></a>
- [DATN-39 — PCA-T03 — gửi và đọc đề nghị hồ sơ](evidence/pca.md#datn-39--pca-t03--gửi-và-đọc-đề-nghị-hồ-sơ)
<a id="datn-40--pca-t04--hr-duyệt-và-từ-chối-đề-nghị-hồ-sơ"></a> <a id="đầu-ra-cho-datn-41"></a> <a id="lệnh-tái-hiện-1"></a>
- [DATN-40 — PCA-T04 — HR duyệt và từ chối đề nghị hồ sơ](evidence/pca.md#datn-40--pca-t04--hr-duyệt-và-từ-chối-đề-nghị-hồ-sơ)
<a id="datn-41--pca-t05--năm-api-đề-nghị-hồ-sơ"></a>
- [DATN-41 — PCA-T05 — năm API đề nghị hồ sơ](evidence/pca.md#datn-41--pca-t05--năm-api-đề-nghị-hồ-sơ)
<a id="datn-42--pca-t06--thông-báo-chính-chủ"></a>
- [DATN-42 — PCA-T06 — thông báo chính chủ](evidence/pca.md#datn-42--pca-t06--thông-báo-chính-chủ)
<a id="datn-54--msk-t05--thông-báo-kỹ-năng"></a> <a id="chạy-lại-1"></a> <a id="kết-quả-và-phạm-vi-kiểm"></a> <a id="kiểm-bản-ghép-datn-52-và-datn-54-1"></a>
- [DATN-54 / MSK-T05 — thông báo kỹ năng](evidence/msk.md#datn-54--msk-t05--thông-báo-kỹ-năng)
<a id="datn-55--msk-t06--đọc-năng-lực-và-gửi-đề-nghị-kỹ-năng"></a> <a id="hợp-đồng-cho-msk-t07t08"></a> <a id="lệnh-thực-chạy"></a> <a id="kết-quả-và-phạm-vi-kiểm-1"></a> <a id="regression-vị-trí-legacy--29112026"></a>
- [DATN-55 / MSK-T06 — đọc năng lực và gửi đề nghị kỹ năng](evidence/msk.md#datn-55--msk-t06--đọc-năng-lực-và-gửi-đề-nghị-kỹ-năng)
<a id="datn-56--msk-t07--giám-đốc-quyết-định-đề-nghị-kỹ-năng"></a> <a id="hợp-đồng-cho-msk-t08"></a> <a id="chạy-lại-2"></a> <a id="ma-trận-và-giới-hạn-bằng-chứng"></a>
- [DATN-56 / MSK-T07 — Giám đốc quyết định đề nghị kỹ năng](evidence/msk.md#datn-56--msk-t07--giám-đốc-quyết-định-đề-nghị-kỹ-năng)
<a id="datn-57--msk-t08--sáu-api-năng-lực-và-đề-nghị-kỹ-năng"></a> <a id="chạy-lại-3"></a> <a id="ma-trận-kiểm-2"></a> <a id="kết-quả-và-review"></a> <a id="kiểm-bổ-sung-no_changes--30112026"></a>
- [DATN-57 / MSK-T08 — sáu API năng lực và đề nghị kỹ năng](evidence/msk.md#datn-57--msk-t08--sáu-api-năng-lực-và-đề-nghị-kỹ-năng)

</details>

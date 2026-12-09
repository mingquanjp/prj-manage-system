# Bằng chứng Auth — phiên và đổi mật khẩu lần đầu

[Bản đồ tài liệu](../../../docs/README.md) · [Runner PG hiện hành](../README.md) · [Cách chạy/demo](../../../docs/api/auth-runbook.md)

Các mục dưới giữ snapshot nguồn, lệnh thực chạy, kết quả và giới hạn tại ngày ghi nhận. Đường dẫn worktree, PID, head, số test và câu “chưa triển khai” trong từng mục là thông tin lịch sử; không dùng làm cấu hình mặc định hiện nay. Kiểm tĩnh, fixture, HTTP, PostgreSQL và browser là các tầng bằng chứng khác nhau.

## Migration auth integration — DATN-7 / AUTH-T06

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py run -- go test -tags=integration ./migrations -count=1 -v -timeout=4m
```

`go test ./...` thông thường không chạy bộ DB này (build tag `integration`). Khi chạy integration mà thiếu/sai URL hoặc thiếu cluster ID thì fail, không skip/fallback. Không gọi trực tiếp để bỏ guard. Go test dùng dependency hiện có, không dotenv/seed ứng dụng.

Mỗi ca xác minh cluster PG18/name/user/owner, CREATE một database `auth_case_<random>` bằng template0 trong cluster test đã chốt; chỉ đăng ký tên để cleanup sau CREATE thành công. Driver dùng `stdlib.OpenDB(*cfg)` với database case đã đổi và kiểm `current_database()` trước migration; không dùng `cfg.ConnString()` vì có thể trả URL gốc. Cleanup đóng các runner/connection trước DROP đúng database vừa tạo, kiểm lại cluster và DB owner, không FORCE/prune. Nếu bị kill/panic ngoài cleanup hoặc drop lỗi, giữ tài nguyên để đối chiếu, không nhận database có sẵn làm của mình.

DB gốc `ai_staffing_auth_test` giữ 0 bảng; migration/dữ liệu giả chỉ nằm trong database case. Ca kiểm cuối xác nhận DB gốc trống và không còn database case. Bộ test chạy tuần tự, không chạy hai lượt trên cùng cluster cùng lúc. Không dùng DB case làm DB runtime lâu dài cho task sau; mỗi bộ test tiếp theo cần fixture riêng qua cùng guard.

Phạm vi thực kiểm:

- MIG-01: DB rỗng qua 000001/000002/000003, up lại ErrNoChange.
- MIG-02: legacy giả version 1 qua cờ và auth; so snapshot nội bộ, không xuất hash/email.
- MIG-03: version 2 có true/false giữ nguyên khi nâng và down/up auth.
- MIG-04: SQL test riêng trong bộ nhớ lỗi sau DDL/backfill; đóng connection, xác minh rollback hai bảng, legacy giữ nguyên, version 3 dirty=true và lần up tiếp bị chặn. Không sửa file migration hoặc force version.
- MIG-05: down/up auth trên case hy sinh; role cấp bổ sung và phiên không phục hồi giả.
- Preflight: kiểm projection legacy/type/enum/PK/unique/FK, link thiếu/trùng, email lower/trim trùng, auth table có sẵn và cờ theo version. Các ca drift được từ chối trước nâng version. Đây là preflight rehearsal test, chưa phải công cụ kiểm kê/áp Neon.
- PK/FK/unique/NOT NULL/CHECK, identity/default, sáu cột phiên/index user_id và NO ACTION. Ca FK dùng user riêng không có employee để không nhận lỗi từ FK legacy thay auth.

Migration 000003 được nhúng vào binary migrate như các file SQL khác. **Không chạy `cmd/migrate up` lên Neon/DB phát triển chỉ vì file đã có**: mapping dữ liệu thật, preflight/drift/backup/consumer và quyền áp đích thật cần xác nhận riêng. Rollback auth làm mất dữ liệu hai bảng; không bảo đảm phục hồi quyền/phiên bằng up. Đợt này không diễn tập down 000002, không kiểm auth runtime/race; xem kết quả và giới hạn tại proposal mục 6.1.8.


## Truy vấn auth integration — DATN-8 / AUTH-T07

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres -count=1 -v -timeout=4m
```

`-p 1` chạy hai package tuần tự vì cả hai có ca xác minh cluster đã dọn hết database case. Dùng một lượt integration tại một thời điểm trên cluster.

Trong test mới, `authdb.NewFixture(t)` tạo database case đã migrate 000003. `AddAccount` ghi user, employee và role trong cùng transaction. Có thể chủ động bỏ employee để kiểm ca thiếu liên kết. `AddSession` nạp phiên với hash và thời điểm do test chọn. `NewCase(t)` dành cho ca cần database rỗng, ví dụ kiểm lỗi truy vấn khi thiếu bảng. Dữ liệu fixture được dọn cùng database case.

Bộ repository kiểm hợp đồng đọc trên PostgreSQL thật. Bằng chứng và ranh giới với service/HTTP ở [proposal mục 6.1.9](../../../docs/proposals/backend-auth-session-implementation.md#619-truy-vấn-định-danh-và-quyền-hiện-hành--datn-8--auth-t07-08112026).


## Transaction auth integration — DATN-9 / AUTH-T08

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./migrations ./internal/repository/postgres -count=1 -timeout=4m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
```

Lệnh cuối chạy riêng sau toàn bộ suite để xác nhận DB gốc vẫn trống và không còn DB case, không phụ thuộc thứ tự đăng ký các test trong package. Giữ một lượt integration tại một thời điểm. `authdb.Case.Connect(t)` mở thêm connection từ bản sao config của DB case đã xác minh, kiểm lại cluster/name/owner và đăng ký cleanup. Không dùng `ConnString()` để chuyển DB đích.

Sáu nhóm transaction mới kiểm login/phiên cũ, nền thay đổi, logout, rollback, 13 ca cạnh tranh và commit mất phản hồi. Barrier xác nhận blocker/waiter thực bằng `pg_blocking_pids`; ticker chỉ thăm dò quan hệ khóa có timeout, không dùng sleep để giả định request đã chờ khóa. Clock điều khiển an toàn giữa goroutine, gồm biên hết hạn trong khi chờ user/session. Test gây lỗi bằng trigger chỉ tạo trong database case. Mô phỏng mất phản hồi gọi commit PostgreSQL thật rồi trả lỗi I/O từ wrapper để kiểm adapter không báo thành công giả; chưa thử cắt mạng thực.

Đã chạy các cổng Go cùng bộ integration ở trên trên PostgreSQL 18 test sở hữu, không đổi schema/migration. [Proposal mục 6.1.10](../../../docs/proposals/backend-auth-session-implementation.md#6110-transaction-tạo-và-thu-hồi-phiên--datn-9--auth-t08-09112026) ghi bằng chứng và giới hạn cho DATN-10/DATN-18. Kiểm tĩnh harness/contract không thay bằng chứng transaction.

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration ./migrations ./internal/repository/postgres ./internal/testutil/authdb
node --test scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```


## Đổi mật khẩu lần đầu integration — DATN-10 / AUTH-T09

Dùng bộ lệnh PostgreSQL 18, kiểm cleanup và các cổng Go/harness ở mục DATN-9 ngay trên. Để chạy riêng nhóm DATN-10 trên cùng môi trường đã xác minh:

```sh
python3 scripts/authdb/manage.py run -- go test -race -tags=integration ./internal/repository/postgres -run '^(TestReadPasswordChangeBasis|TestChangeInitialPassword.*)$' -count=1 -timeout=4m
```

Chỉ chạy một lượt integration tại một thời điểm. Các ca cạnh tranh dùng hai connection thực thi, với connection quan sát riêng khi cả hai worker đều bận. Clock điều khiển thời điểm test. `pg_blocking_pids` xác nhận PostgreSQL đang chờ khóa trước khi nhả transaction đầu hoặc dịch clock. Trigger gây lỗi nằm trong database case. [Proposal mục 6.1.11](../../../docs/proposals/backend-auth-session-implementation.md#6111-transaction-đổi-mật-khẩu-lần-đầu--datn-10--auth-t09-09112026) ghi phạm vi bàn giao và ranh giới với kiểm thử HTTP.


## Tích hợp HTTP và PostgreSQL — DATN-18 / AUTH-T17

Năm API chạy qua cùng composition root `buildHandler` của startup. HTTP integration dùng pool thật trên từng DB case. Test guard dùng router/middleware và repository thật, endpoint thăm dò chỉ tồn tại trong test. Nguồn và ma trận bằng chứng ở [proposal mục 6.2.13](../../../docs/proposals/backend-auth-session-implementation.md#6213-tích-hợp-năm-api-với-postgresql--datn-18--auth-t17-12112026).

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
# Chạy sau suite để xác nhận DB test gốc/case đã dọn:
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
```

Giữ một lượt DB integration tại một thời điểm. Hai request cạnh tranh dùng pool và barrier PostgreSQL, fake clock atomic; không sleep để đoán thứ tự. Test lỗi ghi dùng trigger riêng trong DB case. Test mất phản hồi commit thực hiện commit DB thật rồi wrapper driver trả lỗi I/O để đối chiếu HTTP 503 với trạng thái đã commit. Chưa cắt mạng thật hoặc kiểm cookie qua browser. Password/email/tài khoản fixture đều giả; không in URL, cookie, hash hoặc mật khẩu khi test thất bại.

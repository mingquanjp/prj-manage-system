# Runbook auth và demo tổ chức, hồ sơ, kỹ năng, dự án

Demo nhanh thực hiện/nghiệm thu với dữ liệu có sẵn: [An Nhiên](#demo-anhien).

Demo dự án ngày10/12/2026: xem [phần12](#12-datn-70--pst-t08--demo-thiết-lập-dự-án-ngày-10122026).

Demo kỹ năng ngày03/12/2026: xem [phần11](#11-datn-61--msk-t12--demo-kỹ-năng-ngày03122026). Phần1–3/5 giữ hướng dẫn chung; phần4/6–10 giữ bằng chứng các đợt trước; không dùng fixture hoặc migration head lịch sử làm cấu hình MSK hiện hành.

Điểm vào để chạy, demo và đối chiếu bằng chứng auth/OAP/PCA. Thiết kế tại [proposal auth](../proposals/backend-auth-session.md), [proposal OAP](../proposals/backend-organization-accounts-profile.md), [proposal PCA](../proposals/backend-profile-change-approval.md); HTTP tại các OpenAPI canonical tương ứng. Runbook không thay contract. Phần4/6 giữ bằng chứng lịch sử DATN-21; phần7 tiếp nối DATN-35; phần8 bàn giao F1–F3 PCA/DATN-46. Chưa có reset, gửi lại hoặc đổi mật khẩu tự nguyện; phạm vi hồ sơ hiện hành xem phần8–9, không suy từ các ghi nhận lịch sử bên dưới.

## 1. Chạy hằng ngày

Cần Docker Desktop, Python 3, Go theo go.mod, Node 24 và pnpm 11. Backend local cần [cấu hình Gmail](../../cmd/gmail-setup/README.md) ngay khi khởi động. [Runner](../../scripts/dev.py) mặc định dùng `~/.config/taskassign/gmail-oauth.json` nếu chưa đặt `GMAIL_OAUTH_CREDENTIALS_FILE`. Giữ file riêng tư ngoài repo. Thao tác cấp tài khoản có thể gửi thư thật.

Chạy từ root repo:

```sh
cd web
pnpm install --frozen-lockfile
pnpm dev
```

Mở FE tại `http://127.0.0.1:5174/`, Swagger tại `http://127.0.0.1:8080/docs/`. Giữ đúng host `127.0.0.1`, không thay bằng `localhost`; Origin/cookie/CSRF vẫn được kiểm. FE và Swagger cùng host chia sẻ phiên, nên login/logout bên này có thể ảnh hưởng bên kia.

Runner xác minh PostgreSQL18 local thuộc sở hữu, tạo DB `auth_dev_*`, nâng đến head của source và nạp dữ liệu tổng hợp. Không đọc `.env` thật hoặc dùng Neon. Ctrl+C dừng FE/BE và dọn đúng DB vừa tạo; chạy lại tạo fixture ban đầu, không phục hồi dữ liệu lượt trước. Cách vận hành và khắc phục tại [web README](../../web/README.md#chạy-fe-auth-thật--datn-19--auth-t18); runner test `auth_case_*` là môi trường riêng tại [runbook PG](../../scripts/authdb/README.md).

Tài khoản/mật khẩu fixture và cách đổi vai được duy trì một chỗ ở [tài khoản demo](demo-accounts.md). HR về danh mục tổ chức, phiên thường khác về hồ sơ; menu theo quyền và trách nhiệm dự án. Phiên limited luôn qua cổng đổi mật khẩu. Chỉ xem prototype thì dừng dev và dùng `pnpm dev:demo`; lỗi server không được fallback sang demo.

Riêng luồng tạo tài khoản gửi thư thật: chuẩn bị hộp thư được phép và OAuth theo [runbook Gmail](../../cmd/gmail-setup/README.md), kiểm kết nối trước khi demo mail. Không ghi token, cookie, mật khẩu người dùng đã đổi hoặc URL DB vào evidence. Khi cần đổi credential qua công cụ browser, người dùng tự nhập/submit; agent chỉ kiểm kết quả.

## 2. Kịch bản demo và kiểm browser

Dùng dữ liệu local, không lưu HAR/payload/cookie/password vào evidence. Ghi ngày, browser, phiên bản code và kết quả quan sát; hướng dẫn dưới đây không tự là test pass.

| Ca | Thao tác | Kết quả cần quan sát |
|---|---|---|
| B01 thường | Login LOCAL-001, reload, mở danh mục tổ chức | Danh tính/quyền HR và dữ liệu từ server; không mở dữ liệu mock |
| B02 logout | Đăng xuất, Back, reload | Về login, không khôi phục phiên đã revoke; FE lấy CSRF trước POST logout |
| B03 hạn chế | Login LOCAL-002 trước đổi; reload và mở URL nghiệp vụ | Vẫn /change-password; ADMIN cũng không vào nghiệp vụ |
| B04 đổi | Nhập current/new/xác nhận, submit | 204 sau commit, xóa cookie/principal/CSRF/form, về login; không tự login |
| B05 sau đổi | Thử mật khẩu cũ, login mật khẩu mới, reload và mở /change-password | Cũ bị từ chối; mới vào đích theo role; reload còn phiên, không mở đổi tự nguyện |
| B06 nhiều phiên | Giữ phiên cũ ở browser khác trước đổi; kiểm lại sau đổi | Phiên cũ mất hiệu lực; user khác giữ phiên (DB suite đối chiếu riêng) |
| B07 responsive | Form đổi ở 390×844, lỗi bắt buộc, focus/bàn phím | Không tràn trang, nhãn/lỗi rõ; không ghi mật khẩu vào screenshot |
| B08 lỗi | Đối chiếu các ca bên dưới | Không giả success, không dùng quyền client/fallback demo |

Khi công cụ browser yêu cầu người dùng tự đổi credential: người dùng tự nhập và submit mật khẩu mới, rồi tự login mới; agent chỉ kiểm màn kết quả. Không thu thập mật khẩu để hoàn tất test.

Lỗi kiểm ở đúng tầng: Origin/CSRF sai →403 không mutation; phiên thiếu/revoked/inactive/hết hạn →401; DB lỗi →503/500, không giả401; limiter →429/Retry-After. Dùng integration và fake clock/barrier cho lỗi/race, không thêm endpoint gây lỗi production hoặc dừng DB đang dùng để tạo lỗi tùy tiện. FE HTTP giả kiểm cách hiển thị và không retry; không chứng minh lỗi mạng thật. Mất phản hồi sau POST có thể đã commit: không tự gửi lại, chỉ đối soát bằng GET hoặc login thủ công theo màn hướng dẫn.

## 3. Chạy kiểm tra tái hiện

Từ root, chạy các lệnh này khi không có lượt DB integration/harness khác. `pnpm dev` dùng DB auth_dev riêng; integration chỉ dùng auth_case, không chung dữ liệu.

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
node --test scripts/check-project-contract.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node --test scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Nếu cluster đang dừng, chạy `python3 scripts/authdb/manage.py up` trước check. Tại web chạy `pnpm check`. Khi chuẩn bị commit theo yêu cầu riêng mới kiểm staged diff và harness `--staged`. Không dùng make check như cổng chỉ đọc.

Guard dùng TEST_DATABASE_URL từ state sở hữu, loại DATABASE_URL/PG*; không tự copy URL từ Neon hoặc bỏ guard khi lỗi. Mỗi case tạo/migrate/dọn DB riêng; race dùng connection thực và barrier pg_blocking_pids/fake clock, không sleep đoán thứ tự. [Runbook DB](../../scripts/authdb/README.md) giữ chi tiết fixture, mapping, đường rỗng/legacy, rollback/dirty và cleanup.

## 4. Bằng chứng DATN-21 — 14/11/2026

Mốc đầu lượt: kế thừa commit `a194f74` (DATN-20), nhánh `feature/DATN-21-auth-e2e-runbook`. Dữ liệu browser đang dùng DB local của runner có sẵn, không reset mật khẩu người dùng đã đổi. Trạng thái dưới chỉ ghi kết quả thực chạy; đã bổ sung kiểm Chrome LOCAL-002 sau khi người dùng tự login bằng mật khẩu mới. Review read-only từ sub-agent đã đối chiếu lệnh/nguồn/giới hạn; phát hiện runbook bị ignore đã được sửa bằng allowlist riêng, harness 305 nguồn và diff check đạt.

| Cổng/ca | Kết quả lượt này | Giới hạn |
|---|---|---|
| Go vet/test/build | Đạt cả ba lệnh ở mục 3 | Unit thường không chạy DB tag integration |
| FE pnpm check | Đạt lint/format/typecheck/build, 153 test FE và 14 harness | HTTP giả không chứng minh transaction/browser |
| Contract/harness | 25 test đạt (11 contract + 14 harness); 305 nguồn sau thêm runbook | Kiểm tĩnh không chứng minh ngữ nghĩa runtime |
| PostgreSQL guard | PG 18, owner đúng, DB gốc 0 bảng | Không kiểm Neon |
| DB integration/race | Đạt bốn package migrations, repository/postgres, transport/http, cmd/server với -race/-p1 | Trigger/lỗi commit có kiểm soát; không cắt mạng thật |
| Cleanup sau suite | Đạt TestAuthRepositoryRootRemainsEmpty chạy riêng | DB gốc trống và không còn DB auth_case; auth_dev runtime tách riêng |
| B01/B02 IAB | Login LOCAL-001→reload→URL nghiệp vụ chưa nối→logout→Back→reload đều đúng | Qua FE 5174→Go 8080→PG 18; chưa là kiểm HTTPS |
| B05 mật khẩu cũ | LOCAL-002 dùng mật khẩu cũ bị từ chối | Không chứng minh login mới; người dùng giữ mật khẩu mới riêng |
| B03/B04 lịch sử DATN-20 | Browser hạn chế/reload/deep link; người dùng đổi rồi login mới, agent quan sát màn kết quả | Không tính là chạy lại DATN-21 |
| B06 lịch sử DATN-20 và DB suite | Browser giữ phiên cũ đã về login sau đổi; DB test kiểm mọi phiên cùng user mất hiệu lực và user khác giữ phiên | Không nhận toàn bộ B06 là đã kiểm trên browser |
| B05 Chrome LOCAL-002 sau đổi | Người dùng login mới; agent thấy LOCAL-002/Quản trị viên, reload giữ đúng danh tính; /change-password chuyển về /; logout về login, Back vẫn login | Reload cuối sau logout và console bị extension Chrome chặn; không ghi pass hai bước này |
| B07 form đổi trên màn nhỏ | Chờ kiểm | Không gắn pass |

### Ma trận AUTH-S01–S10

Đây là truy vết bằng chứng, không chứng nhận an toàn toàn hệ thống. Nguồn ca tại [proposal 6.4.1](../proposals/backend-auth-session.md#641-bằng-chứng-bảo-mật-cần-có-khi-triển-khai); chi tiết backend tại [DATN-18](../proposals/backend-auth-session-implementation.md#6213-tích-hợp-năm-api-với-postgresql--datn-18--auth-t17-12112026).

| Mã | Bằng chứng có thể tái hiện | Phần chưa kiểm/ranh giới |
|---|---|---|
| S01 | service/handler login; PostgreSQL lifecycle/errors và projection; B05 cũ bị từ chối | Không hứa thời gian bcrypt giống hệt mọi hash legacy |
| S02 | cookie header tests; HTTP PostgreSQL lifecycle/expiry/revoke; B01/B02 | Secure qua HTTPS/proxy production chưa kiểm |
| S03 | TestLimitedSessionRoutes và PostgreSQL restricted guard; B03 lịch sử | Không chứng nhận API nghiệp vụ chưa có |
| S04 | Origin/HMAC/rotation tests, lifecycle CSRF sai không revoke; logout browser qua proxy | Không gọi đó là pentest mọi nguồn cross-site |
| S05 | TestAuthHTTPPostgresLivePrincipal và projection; ID/role/cờ/status từ DB | Không toàn RBAC nghiệp vụ |
| S06 | initial password change + contention/expiry, rollback; DB hai connection/barrier | B06 browser lịch sử không thay race DB |
| S07 | failure atomicity/unknown commit outcome/unavailable; unit random; FE uncertain outcome | Mất phản hồi ở driver được mô phỏng sau commit thật; chưa cắt mạng thật |
| S08 | policy Unicode/byte, limiter boundaries/concurrency/Retry-After và shared limiter; FE controller | 429 UI chủ yếu HTTP giả, không tuyên bố browser mọi ca |
| S09 | redaction tests marker giả; rà nguồn auth FE không storage/log credential | Không thu thập HAR/secret; chưa audit log hạ tầng production |
| S10 | route Chi/OpenAPI, DTO/header tests, năm route integration và browser nền | Không validator response schema đầy đủ hoặc toàn FE đã nối |

## 5. Dừng, cleanup, rollback và khắc phục

- **Dừng bình thường:** Ctrl+C terminal pnpm dev. Runner dừng đúng child group, đóng HTTP/pool rồi dọn đúng auth_dev vừa tạo; container/volume giữ lại. Không kill theo tên hoặc dọn theo wildcard.
- **Port bận:** dùng `lsof -nP -iTCP:5174 -iTCP:8080 -sTCP:LISTEN` chỉ để xác định; đối chiếu cwd/tiến trình trước xử lý. Dừng terminal DATN cũ bằng Ctrl+C; không kill project khác hoặc dùng cổng tự nhảy.
- **ECONNREFUSED8080:** kiểm runner/health và terminal lỗi. pnpm dev khởi động cả FE/BE; Vite đơn lẻ không tự có backend. Không trỏ credential sang backend dự án khác.
- **Origin403:** dùng đúng 127.0.0.1/scheme/port; không bỏ guard, không giả forwarded header. Server thường cần APP_ORIGIN đã validate, local constructor chỉ hai origin cố định.
- **CSRF403:** sau login/rotation phải lấy token mới; không tái dùng token từ phiên trước hoặc lưu localStorage. FE tự bootstrap qua API.
- **Docker/guard lỗi:** mở Docker Desktop, chạy check. Không sửa state để nhận container/DB không rõ sở hữu, không fallback DATABASE_URL. Không chia sẻ `.local/authdb/state.json`.
- **Crash/kill9/cleanup lỗi:** giữ nguyên tên/metadata đã biết để đối soát owner/cluster; không FORCE DROP/prune hoặc xóa auth_dev/auth_case theo prefix. Các DB còn lại cần xử lý cụ thể sau xác nhận, không tự động nhận làm tài nguyên mới.
- **Rollback ứng dụng:** dừng runner, chọn lại commit/PR đã review theo quy trình Git được người dùng giao, rồi chạy lại; không reset/stash thay đổi người dùng. DB local theo lượt chạy không là backup.
- **Rollback migration:** chỉ diễn tập trên DB case hy sinh bằng bộ migration tests. Down 000003 làm mất role/phiên; up không khôi phục dữ liệu đó. Dirty migration phải điều tra, không force version cho xanh. Không chạy down/reset Neon từ runbook này.
- **Dọn toàn môi trường test:** không cần cho chạy hằng ngày. Dừng app/harness trước; chỉ khi được giao xóa dữ liệu mới dùng lệnh destroy có confirm tên ở runbook DB. Không dùng destroy để chữa lỗi UI.

## 6. Điều kiện trước vận hành và bàn giao DATN-21 (lịch sử)

Checklist đang mở của ticket:

- [x] Cổng Go, FE, contract/harness; DB integration/race và cleanup.
- [x] Browser luồng thường qua proxy, logout/Back/reload.
- [x] Runbook, truy vết bằng chứng và review từ sub-agent.
- [x] Browser LOCAL-002 sau login bằng mật khẩu mới: reload, /change-password, logout/Back.
- [ ] Reload cuối sau logout LOCAL-002: bước tự động bị UI extension Chrome chặn, chưa có kết quả quan sát.
- [ ] Form đổi mật khẩu trên viewport nhỏ; nếu cần tạo lại fixture phải chốt dừng runner trước, không reset DB đang dùng.
- [ ] Rà console browser trong lượt sau đổi: UI extension Chrome chặn trước khi đọc log; không coi rà mã nguồn/redaction tests là đã quan sát mọi log runtime.

Chưa kiểm HTTPS thật, reverse proxy deploy, mất mạng HTTP/DB thật hoặc log hạ tầng. Cần cấu hình cùng-origin production, Secure cookie và CSP FE rồi kiểm riêng trước vận hành. Swagger chỉ dev, production 404 đã có test; không bật docs công khai để thay kiểm thử bảo mật.

Không tự commit/push/deploy/chuyển Jira Done. DATN-21 chỉ sẵn sàng nghiệm thu sau khi kết quả browser bắt buộc và suite/cleanup được ghi đầy đủ, lỗi chặn đã xử lý. SMTP/quên mật khẩu/API hồ sơ/dự án, áp migration Neon và toàn FR-003/004 nằm ngoài bàn giao này.

## 7. DATN-35 / OAP-T13 — demo xuyên UI, DB và Gmail

Snapshot đầu lượt: `7377dc6` (DATN-34), nhánh `feature/DATN-35-oap-e2e-handoff`. Bằng chứng dưới không xác nhận PR đã merge hoặc tự chuyển Jira Done. Nguồn test DB chi tiết: [runbook PostgreSQL](../../scripts/authdb/README.md); các bước UI và giới hạn DATN-27/29/34 tại [web README](../../web/README.md).

### Chuẩn bị trước báo cáo

1. Mở Docker Desktop, kiểm hai cổng 5174/8080 chưa bị dùng; không dừng dự án khác. Từ root chạy `python3 scripts/authdb/manage.py check`. Nếu tài nguyên test đã có nhưng đang dừng, dùng `up` theo runbook DB rồi check lại.
2. Đặt `GMAIL_OAUTH_CREDENTIALS_FILE` ngoài repo rồi chạy `go run ./cmd/gmail-setup check`. Nếu cần cấp quyền lại, chủ hộp thư tự authorize theo runbook Gmail. Không gửi thư chẩn đoán thêm khi check thành công và không cần đối soát đường gửi.
3. Chạy `pnpm --dir web dev` trong cùng terminal có biến OAuth; giữ terminal này xuyên demo. Chuẩn bị mailbox nhận do mình kiểm soát, chưa tồn tại trong DB lượt chạy. Không dùng địa chỉ `.invalid` với Gmail thật.
4. Chỉ chia sẻ cửa sổ TaskAssign khi demo. Người nhận tự mở thư và nhập credential ngoài phần ghi hình/chụp ảnh. Evidence không chứa email cá nhân, nội dung thư, mật khẩu, token, message ID hoặc HAR.
5. Dữ liệu local theo lượt chạy: không restart giữa cấp tài khoản và login. Sau restart phải tạo lại tài khoản trên DB mới; không replay thư/POST cũ hoặc coi mail cũ là tài khoản còn tồn tại.

### Kịch bản báo cáo bằng UI (8–10 phút)

| Bước | Người thao tác | Thao tác và điều cần giải thích |
|---|---|---|
| 1 | HR local | Login → Danh mục; tạo phòng ban/vị trí/cấp bậc, reload để thấy DB giữ dữ liệu. Đổi tên giữ định danh; danh mục không sinh quyền. |
| 2 | Admin local | Login → Tài khoản; tạo nhân viên với các danh mục vừa tạo, roles trống; giải thích preview chỉ dự kiến, mã sau lưu mới chính thức. |
| 3 | Admin/nhận thư | UI báo tài khoản đã tạo và Google nhận gửi. Người nhận tự kiểm inbox/Spam; accepted không tự chứng minh thư tới inbox. Không chiếu mật khẩu. |
| 4 | Nhân viên mới | Login bằng mật khẩu tạm → cổng đổi. Reload/deep link vẫn không mở nghiệp vụ. Tự nhập current/new/xác nhận, đổi thành công về login. |
| 5 | Nhân viên mới | Tự kiểm mật khẩu cũ bị từ chối, login bằng mật khẩu mới → `/profile`; tên/mã/danh mục thật, phone/address chưa có; lịch sử đề nghị ghi chưa nối. |
| 6 | Nhân viên mới | Reload, logout, Back/reload: phiên cũ không mở hồ sơ. Không có dữ liệu mẫu hoặc principal người trước. |
| 7 (nếu còn giờ) | HR | Xóa danh mục đang được nhân viên tham chiếu bị chặn; hai tab sửa tên cũ nhận stale, tải lại trước khi sửa tiếp. |

Swagger chỉ dùng khi cần giải thích contract; không thay demo UI. Luồng tạo chỉ gửi một lần có chủ ý. Nếu mail failed/unknown hoặc mất response create: giữ tài khoản, dùng danh sách đối soát; không tạo lại/gửi lại để thử vận may. Nếu chưa nhận thư, giới hạn hiện tại chưa có recovery; dừng nhánh login mới và ghi chưa đạt.

### Kết quả thực chạy — 18–19/11/2026

| Cổng/ca | Kết quả | Ranh giới |
|---|---|---|
| Go vet/test/build | Đạt cả ba lệnh sau bổ sung test inventory | Unit không thay DB |
| FE | `pnpm check` đạt 176 tests FE/model sau sửa lỗi focus, 14 harness, lint/format/typecheck/build | Không React E2E tự động |
| Contract/harness/Swagger | 32 contract/harness và5 Swagger tests đạt; harness396 nguồn, diff check đạt | Kiểm tĩnh/VM, không render browser |
| PG18 | Owner/cluster đúng; DB gốc 0 bảng trước/sau suite | Không Neon |
| Integration bốn package | migrations20.494s, postgres49.963s, HTTP4.465s, server10.969s đều đạt | Fault injection/barrier; không cắt mạng vật lý |
| Router/Swagger | `TestApplicationOAPRouteInventoryMatchesCanonicalSwagger` đạt; Swagger local8080 khớp 16 operation OAP + 5 auth canonical | Đối chiếu method/path và nội dung operation; từng HTTP/DB ở suite integration |
| F1 browser | Tạo ba loại, rename phòng ban, reload còn dữ liệu; hai tab stale từ chối ghi đè; xóa phòng ban đang dùng bị chặn | Cùng FE5174 → Go8080 → PG18 sở hữu |
| F2 browser + Gmail | Một tài khoản mới có mã EMP000001, roles trống, cần đổi; UI báo Google nhận gửi; reload giữ row và không giữ mail outcome. Người nhận xác nhận đã dùng mail/mật khẩu được cấp để login | Xác nhận mailbox từ người dùng + browser thấy phiên hạn chế; không chụp/đọc body thư |
| Quyền browser | HR deep link accounts bị từ chối; Admin deep link danh mục chỉ đọc | Backend recheck/race ở suite DB |
| Login hạn chế | Browser thấy đúng EMP000001 ở cổng đổi; reload và deep link /profile, /accounts đều về /change-password | Không tự điền credential mới |
| Form390px | Viewport390, document scrollWidth375; nhãn/policy và form không tràn ngang; override đã reset | Không nhận mọi thiết bị/focus hoặc mọi nhánh validation là đã kiểm |
| Đổi → login mới → hồ sơ | Người dùng tự đổi/login mới; DB xác nhận cờ false. Browser thấy EMP000001 đúng tên/vị trí/phòng ban/cấp bậc vừa tạo; phone/address chưa có, lịch sử ghi chưa nối | Agent không biết password mới; không nhận toàn FR-009 |
| Reload/deep link sau đổi | Reload giữ hồ sơ; /change-password quay về /profile; employee vào accounts/catalog bị từ chối | Không form đổi tự nguyện hoặc mock fallback |
| Logout/Back/reload | Sau logout, Back và reload đều /login, không còn dữ liệu hồ sơ | Thử lại mật khẩu tạm cũ trên browser chưa được người dùng xác nhận riêng; HTTP/DB regression đã kiểm credential cũ mất hiệu lực |

Lệnh mới kiểm inventory: `go test ./internal/transport/http -run '^TestApplicationOAPRouteInventoryMatchesCanonicalSwagger$' -count=1`. Test so object JSON, kiểm đủ16 method/path và nội dung từng operation. Test mới và toàn bộ Go vet/test/build chạy lại đều đạt. Sau suite DB, `TestAuthRepositoryRootRemainsEmpty` qua runner đạt0.535s: DB gốc trống/không sót auth_case; auth_dev browser tách riêng, giữ cùng lượt xuyên cấp tài khoản/đổi/login.

Rà redaction: DTO account chỉ allowlist8 trường, profile11 trường; secret/command/result nội bộ có JSON/format/log guard. `TestSendAccountMIMEAndTokenReuse` kiểm sender không lộ marker khi format/log, `TestSendClassifiesFailureAndNeverReplays` kiểm token/provider lỗi an toàn và tối đa một POST gửi. HTTP+DB kiểm lỗi provider không lọt response, commit trước mail và không tạo session khi cấp tài khoản. Không thu thập runtime mail body/password hoặc nhận đây là audit log production.

**Lỗi phát hiện và xử lý19/11 (nguồn luồng DATN-20/19):** refresh do focus có thể dựng lại form limited; refresh signed-out chồng nhau có thể mất thông báo lỗi/cooldown. Người dùng gặp khó hiểu sau thử đổi/login; READ ONLY metadata cho thấy tại thời điểm lỗi cờ còn true, chưa commit đổi; browser có cooldown429. Không kết luận429 là password mới sai. Đã giữ phase/form khi kiểm nền, busy chặn mutation tới khi me xác nhận; giữ thông báo/Retry-After và bổ sung giải thích countdown. Hai test hồi quy mới đạt, `pnpm check`176 tests đạt. Người dùng thử lại đổi/login mới thành công; DB cờ false và browser hồ sơ/reload/logout/Back được quan sát sau sửa. Không reset limiter, credential, DB hoặc gửi lại thư; không tự tạo Jira Bug. Phần success message sau204 có controller test; agent không quan sát trực tiếp thời điểm thông báo sau đổi vì người dùng tự thao tác credential.

Ảnh local không credential/PII: `/tmp/datn35-catalog-in-use.jpg`, `/tmp/datn35-limited-mobile.jpg`, `/tmp/datn35-profile-header.jpg` (chỉ tiêu đề/tên tổng hợp, không chụp email công tác). Không đưa ảnh/mail body vào Git/Jira. Giữ localdev đang chạy phục vụ người dùng thử/demo, hiện đã logout. Dừng đúng terminal bằng Ctrl+C sẽ dọn DB lượt này; không gọi việc còn giữ auth_dev phục vụ demo là đã cleanup runtime. DB suite/case đã dọn riêng.

### Truy vết FR và ranh giới nghiệm thu

Đây là mức bao phủ trong snapshot kiểm, không thay trạng thái Jira hoặc tự nhận FR Done trước merge/bàn giao. Các dòng đủ bằng chứng là ứng viên Done trong phạm vi đã chốt, chờ bàn giao phù hợp workflow; các dòng Partial còn thiếu chức năng ghi rõ. FR không sửa lại AC để khớp code.

| FR | Mức bao phủ OAP | Bằng chứng/điều còn thiếu |
|---|---|---|
| FR-005.AC1–AC4 | Đủ bằng chứng phạm vi hiện hành: DB/HTTP/UI, gửi Gmail thật và người nhận login/đổi/login mới | Lỗi mail/commit ở test có kiểm soát; không có cấp lại/gửi lại, phải bàn giao giới hạn trước dùng thực tế. |
| FR-006 | Đủ phần cấp mã/preview trên PG test và UI | Race/rollback/sequence từ OAP-DB07/08; không áp dữ liệu Neon. |
| FR-007 | Đủ phần tra cứu tài khoản trên PG test và UI | Projection không phone/address/credential; không bao gồm sửa quyền/khóa. |
| FR-015 | Đủ CRUD danh mục trong phạm vi hiện hành | OAP-DB05/06, HTTP và browser F1; FK dữ liệu thật giữ liên kết. |
| FR-009 | Partial | Chỉ đọc dữ liệu chính thức và BR-001; chưa có lịch sử đề nghị, cập nhật/duyệt. |
| FR-064 | Partial | Chỉ roles ban đầu khi tạo; chưa cấp/thu hồi role tài khoản cũ, trách nhiệm/Admin cuối. |
| FR-003/004 | Partial | Có kiểm phiên/quyền hiện hành và đổi lần đầu; chưa API quản trị thu hồi/reset hoặc đổi tự nguyện. |

### Giới hạn và bước tiếp

- Không kiểm HTTPS/proxy production, cookie Secure thực, Neon, deploy, log hạ tầng hoặc pentest toàn app. Collation/mapping legacy chỉ được kiểm trên PG test; dữ liệu đích cần preflight riêng.
- Mail fault dùng fake provider/port ở test, commit ambiguity dùng fault sau commit thật; không coi đó là mất mạng vật lý hoặc thu hồi OAuth thật. Không cố làm hỏng kết nối Gmail để demo lỗi.
- Mở rộng hồ sơ đề nghị/HR duyệt hoặc miền kỹ năng theo FR/bản đồ miền là ứng viên tiếp theo; chốt proposal/phạm vi riêng. Storage/CV và công thức phân công vẫn cần quyết định tương ứng, không chốt trong DATN-35.
- Dừng bằng Ctrl+C dọn đúng DB lượt chạy. Không destroy container/volume, FORCE/drop wildcard hoặc dùng down như backup. M1/M2 rollback/dirty và khả năng mất dữ liệu theo runbook DB; không thực thi rollback trên DB demo đang có tài khoản cần dùng.

## 8. DATN-46 / PCA-T10 — demo hồ sơ ngày26/11/2026

### Snapshot và điều kiện chạy

Bản kiểm bắt đầu từ main `2278de8` (đã merge PR56/57/58 của DATN-43/44/45), nhánh `feature/DATN-46-profile-e2e-handoff`. Nguồn: [proposal PCA mục4–9](../proposals/backend-profile-change-approval.md), [OpenAPI](profile-change-approval.openapi.json), [SQL/test plan](../proposals/backend-profile-change-approval-sql-plan.md). Không mở lại URL/quyền/nghiệp vụ; F4/FR-012 và PCA-DB11 không thuộc nghiệm thu này. Thay đổi ngoài phạm vi tại checkout gốc được giữ nguyên.

Môi trường thực chạy25/11: macOS arm64, Go1.27.4, Node24.15.0, pnpm11.19.0, PostgreSQL18 test owner/cluster đã qua guard; browser chính là in-app browser. Không dùng `.env`, Neon hoặc Gmail. Dependency nguyên lockfile, `pnpm install --frozen-lockfile` đạt. Không có biến runtime/dependency/migration mới.

Để tập/demo F1–F3, dùng harness opt-in với DB case hy sinh, frontend **5174 → backend18080**. Không chạy đồng thời integration hoặc `pnpm dev` chiếm5174. Harness tự kết thúc sau40phút; lên báo cáo cần khởi động lại trước buổi demo, không dùng tiến trình từ hôm trước. `pnpm dev` thường là5174→8080 và dùng fixture khác; không trộn tài khoản giữa hai môi trường.

```sh
# Terminal1 tại root checkout có state runner sở hữu
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration,profileuidemo -p 1 ./cmd/server -run '^TestProfileUIDemoServer$' -count=1 -v -timeout=45m
```

Chờ `Profile UI test ready: 18080 PID=...`. Nếu code ở worktree chưa merge, chạy runner tại checkout giữ state, thêm `go -C /private/tmp/ai-staffing-DATN-46 test ...` thay `go test ...`; không copy state/URL/password.

```sh
# Terminal2 tại web/ của cùng bản code
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5174 --strictPort
```

Tài khoản harness: `employee@example.invalid`, `hr@example.invalid`, `limited@example.invalid`; mật khẩu tổng hợp ban đầu `12345678` (chỉ môi trường hy sinh, không credential vận hành). Login tại `http://127.0.0.1:5174/login`. Employee/HR có ID user khác employee; employee bắt đầu phone/address NULL. Limited có ADMIN+HR nhưng vẫn chỉ đổi mật khẩu/phiên. Không cần đổi credential hoặc gửi mail để demo PCA.

### Kịch bản báo cáo trên UI

| Bước | Thao tác | Điểm trình bày/kết quả cần thấy |
|---|---|---|
| 1 — chủ hồ sơ | Login employee, `/profile`, chỉ ra địa chỉ chưa cập nhật; mở Đề nghị cập nhật | Official/công tác lấy từ server; email/cơ cấu chỉ đọc, BR-001 nhắc bổ sung |
| 2 — gửi | Địa chỉ `Địa chỉ demo 26/11 — Hà Nội`, ghi chú tổng hợp; Gửi đề nghị | Chi tiết PENDING có trước/đề nghị/hiện tại; official chưa đổi. Đóng rồi reload vẫn có lịch sử |
| 3 — HR | Logout, login HR, mở chuông và filter chưa đọc, chọn thông báo đề nghị | Mở khung không tự đọc; click tải chi tiết đúng quyền rồi mới read. HR thấy ba cột để đối chiếu |
| 4 — chấp thuận | Chấp thuận → Xác nhận | Kết luận/người xử lý/thời gian được lưu; action xử lý lại bị gỡ, official thay đúng trường |
| 5 — owner | Logout, login employee; mở thông báo kết quả, đóng chi tiết rồi reload | Official địa chỉ mới; lịch sử APPROVED và kết luận đúng. Thông báo chung không chứa nội dung đề nghị |
| 6 — từ chối | Employee gửi thay đổi phone tổng hợp; HR từ chối kèm lý do; owner mở kết quả | Official phone giữ nguyên, lịch sử REJECTED, owner xem được lý do |
| 7 — kiểm quyền | Employee mở URL HR hoặc ID đề nghị HR; logout rồi Back | Không đọc người khác; không mở mock workspace; Back không phục hồi PII |

Phần chính khoảng8–10phút, phần lỗi chọn thêm nếu cô hỏi: mở cùng một PENDING ở hai tab HR, xử lý tab1 rồi tab2; tab2 phải yêu cầu đối soát, không ghi lần hai. Có thể chuẩn bị hai pending cùng trường: duyệt đầu, đề nghị sau stale; pending khác trường vẫn duyệt được. Demo thao tác tuần tự cho dễ theo dõi; race đồng thời hai connection được chứng minh bằng integration, không gọi hai click UI tuần tự là race DB.

### Bằng chứng browser thực chạy25/11

| ID | Kết quả quan sát trên UI/PG thật |
|---|---|
| B01 | Employee gửi request1 address NULL→có; detail PENDING giữ current NULL. HR mở notification, readcount1→0, approve; employee nhận kết quả và official mới/lịch sử APPROVED. Reload/profile GET lấy dữ liệu server |
| B02 | Request2 phone NULL→`demo-reject`; HR reject có lý do; employee mở notification thấy REJECTED/lý do, phone official vẫn NULL; filter chưa đọc đúng1 |
| B03 — lỗi đã sửa | Owner HR giữ `/profile`, tab khác duyệt request3: detail APPROVED nhưng sau đóng lịch sử vẫn PENDING. Sửa liên kết DATN-43/45: GET detail hợp lệ tải lại official/lịch sử; terminal xóa thông báo submit cũ. Retest request5 sau **reload bản code mới**: cùng phiên/hai tab, official `demo-sync-v2`, lịch sử APPROVED tự khớp, không cần reload thủ công. Request4 còn giữ closure cũ do HMR nên không dùng làm bằng chứng pass |
| B04 | Request6/7 cùng phone before: approve6, tab khác còn snapshot6 xử lý nhận already-resolved; approve7 stale, official không bị ghi đè. Request8 address khác trường approve thành công dù phone đã đổi; reload7 rồi reject vẫn được |
| B05 | Giữ form nháp fullname, đổi tab rồi quay lại vẫn còn bản nháp; hủy/bỏ nội dung không submit. GET lịch sử/official bổ sung không thay form bằng nền mới |
| B06 | Request9 dùng fault opt-in `PCA43_LOST`: handler commit201 thật rồi đóng socket. FE báo chưa xác định, khóa submit, không tự replay; đóng và GET lịch sử thấy đúng một request9 PENDING, official phone chưa đổi. Đây là fault có kiểm soát, không mất mạng vật lý |
| B07 | Employee đổi query sang request3 của HR: không tìm thấy self; vào reviewURL bị từ chối. Logout/Back về login. Đổi user bỏ lịch sử/draft cũ. Limited ADMIN+HR deep link/reload vẫn change-password, không chuông/nghiệp vụ; không thay mật khẩu |
| B08 | Harness SIGUSR2 bỏ HR của fixture đã login: click notification request9 từ danh sách cũ bị từ chối/không mở PII; own read thủ công vẫn được, unread11→10; Escape trả focus chuông; reload gỡ menu HR, catalogURL bị chặn |
| B09 | Kiểm màn nhỏ: viewport yêu cầu390×844 nhưng runtime đo thực319px; document scrollWidth319, panel287, không tràn. Escape/đóng trả focus chuông; override đã reset. Bằng chứng390px và phân trang hơn20 dòng của DATN-45 giữ riêng, không gọi là chạy lại ở lượt này |

Harness hoàn tất PASS474.04s (package474.519s):3 requests của employee, tổng request ID1–9 đã thao tác trên UI gồm6 của HR;17 notifications/10 unread trước dọn. Guard sau dọn: PG18 đúng owner/system-ID7705732357505970219, DB gốc0bảng,0 DB case. Dừng Vite và đóng các tab thử nghiệm. Không lưu screenshot credential hoặc body hồ sơ thật. Browser Chrome riêng thử đăng nhập/đọc được nhưng click không tác động, Vite ghi lỗi extension `M_ID`; bỏ lượt đó, không nhận kiểm tương tác Chrome pass. In-app browser hoàn tất các ca trên.

**Review và smoke bản cuối:** sub-agent phát hiện thêm nhánh nút “Tải lại chi tiết” chưa dùng đường đồng bộ; đã gom cùng callback với effect, không đổi contract. Tự review và sub-agent đọc lại xác nhận không còn blocker P1/P2 trong diff; sub-agent chạy riêng22 focused tests/typecheck trước lần gom cuối, không thay browser. Agent chính chạy lại `pnpm check` sau gom:214FE+15harness/lint/format/typecheck/build PASS. Smoke PG/browser cuối: mở self detail1 chưa tồn tại nhận404; tab khác cùng HR gửi request1; nút Tải lại chi tiết lấy được PENDING và lịch sử; tab khác approve, owner giữ profile mở notification kết quả rồi đóng: official và lịch sử APPROVED tự khớp. Logout/Back về login. Harness PASS66.48s (package67.036s),0request employee/1request HR,2notifications/1unread; guard sau dọn0case/DB gốc0bảng,5174/18080 không còn listener. Không gọi retry404→có tài nguyên là ca phục hồi DB outage.

### Cổng và ma trận bằng chứng

| Lệnh thực | Kết quả/giới hạn |
|---|---|
| `go vet ./...`; `go test ./... -count=1`; `go build ./...` | PASS trước kiểm và chạy lại cả ba sau sửa inventory. Unit không thay PG |
| `go vet -tags=integration,profileuidemo ./cmd/server` | PASS harness opt-in |
| `python3 scripts/authdb/manage.py check` | PASS PG18/owner/system-ID/DB gốc0 bảng |
| `python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-46 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m` | Lượt1 FAIL cleanup vì DB case bỏ lại không có connection; không lỗi nghiệp vụ được ghi nhận từ lượt đó. Sau người dùng cho phép dọn đúng case, lượt2 PASS: migrations14.335s, repository36.359s, HTTP5.377s, server19.682s |
| Tại `web/`: `pnpm check` | PASS trước sửa213FE+15harness; sau sửa214FE+15harness, lint/format/typecheck/build đạt. Test resource mới kiểm terminal và bỏ kết quả sau clear; browser mới là bằng chứng khép component cùng phiên |
| `node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs` | PASS49 tests; bốn file ticket yêu cầu là42 tests trong bộ này |
| `node scripts/check-harness.mjs`; `git diff --check` | PASS kiểm kê464 nguồn và diff sau bổ sung runbook. Chưa kiểm staged/commit vì chưa được giao |

Chi tiết PCA-DB01–10/12 và auth/OAP regression nối tới test thật tại [ma trận DATN-46 PG](../../scripts/authdb/evidence/pca.md#datn-46--pca-t10--ma-trận-pg-và-regression). Không cộng số unit tests thành số luồng E2E.

Runtime Swagger đã GET qua harness và đối chiếu nguyên operation canonical/no-store: auth5, OAP16, PCA request5, notifications2. Inventory router ghép kiểm29method/path gồm28API+health trong `TestProfileChangeHTTPCompleteInventoryAndSwagger`; đây là adapter/route test có dependency fake, phần thực thi PG ở suite/composition/browser. Ba F4 không publish; render Swagger không thay chứng minh UI/DB.

### FR coverage và giới hạn bàn giao

| FR/AC | Mức bao phủ F1–F3 | Nguồn bằng chứng/giới hạn |
|---|---|---|
| FR-009.AC1–2 | Đủ bằng chứng phạm vi đọc official/công tác/lịch sử và quyền self, ứng viên Done sau bàn giao/merge | B01–03/B07, HTTP self/request/PG projections; BR-001 NULL và trường chỉ đọc. Không sửa official trực tiếp |
| FR-010.AC1–2 | Đủ bằng chứng phạm vi gửi patch/hủy/xem kết quả, ứng viên Done sau bàn giao/merge | B01/B02/B05/B06, PCA-DB04/05; không thêm rút/bổ sung pending |
| FR-011.AC1–2 | Đủ bằng chứng phạm vi HR duyệt/từ chối/chống stale/terminal, ứng viên Done sau bàn giao/merge | B01/B02/B04, PCA-DB06–09, HTTP quyền Admin-only/Director và lỗi. Không nói tất cả tổ hợp role đã chạy browser |
| FR-059 | Partial toàn FR | Sự kiện hồ sơ/own/filter/count đã kiểm B01/B02/B08 +PCA-DB10; sự kiện phân công/kỹ năng/effort chưa thuộc PCA |
| FR-060 | Đủ hành vi trong tài nguyên hồ sơ; Partial toàn phạm vi tài nguyên ứng dụng | GET quyền trước mở/read, own read sau mất quyền, focus B08/B09; chưa khép các miền khác |
| FR-012/013/064 | Không nhận hoàn tất từ task này | F4/skills/quản trị quyền cũ là đầu ra khác; không dùng số màn để tính toàn app80–85% |

Không diễn tập browser DB vật lý outage hoặc read204 đã commit rồi mất phản hồi; DB timeout503/commit ambiguity được kiểm ở HTTP+PG với fault có kiểm soát, FE lỗi read được kiểm adapter/deferred và bằng chứng DATN-45. Không gắn browser pass cho chúng. Không có HTTPS/Secure-cookie production, Neon/deploy/pentest, Gmail hoặc mọi sự kiện thông báo; không thay credential người dùng. Log quan sát chỉ mã lỗi/request_id chung, không raw SQL/payload; có log hủy GET do điều hướng/HMR, không nhận chúng là bằng chứng outage. Cảnh báo React do đổi dependency array khi HMR đã được loại khỏi lượt retest bằng reload; không gọi là lỗi runtime bản build.

Lỗi B03 được ghi tại đây và bàn giao về consumer DATN-43/45; đã sửa/retest trong diff DATN-46, chưa tạo Bug/Jira tự động. Bước tiếp: Quân đọc diff/thử kịch bản, bàn giao Git khi được yêu cầu; F4 DATN-47/48 là đầu ra riêng rồi mới xem miền tiếp theo theo delivery-plan. Không chốt công thức phân công, tự merge hoặc chuyển Done.

### Dừng, khởi động lại và rollback

`kill -USR1 <PID>` đúng PID harness đã in để đối soát/dọn case; Ctrl+C Vite. Chạy guard và kiểm không còn case trước integration tiếp. Nếu gặp case bỏ lại, đối chiếu owner/connection/tiến trình, xin phép dọn đúng case nếu nguồn không thuộc lượt hiện hành; không DROP wildcard/FORCE hoặc destroy cluster để làm xanh test. Dữ liệu harness mất khi dọn, lần khởi động mới trở về fixture; không hứa lưu demo qua đêm.

Migration000006/preflight/guard/down được kiểm ở PCA-DB01–03; dùng runner trên case hy sinh theo SQL plan, không gọi `cmd/migrate` hoặc down trên DB demo thật. Down từ chối khi có request/key/notification; không phải backup/khôi phục hồ sơ. Notification legacy có dữ liệu chưa có mapping vẫn phải dừng; Neon và kế hoạch backup đích cần quyền/review riêng.

## 9. DATN-48 / PCA-T12 — UI HR hồ sơ hành chính

Nguồn thực thi: main750cae4 đã merge API DATN-47; nhánh `feature/DATN-48-hr-personnel-ui`. Thiết kế vẫn theo proposal PCA/SQL9.4/OpenAPI canonical, không thay FR hoặc mở FR-013. `/personnel/employees` tìm theo mã/họ tên/email và phân trang; `/{employee_id}` tải chi tiết HR riêng. Menu HR cộng quyền theo server; giữ đích login/cổng limited hiện hành. Không có action CV, vô hiệu hóa, quyền/reset hoặc dữ liệu demo trên màn server.

### Chạy và trình bày F4

Dùng DB test sở hữu sau guard; không chạy harness và suite DB cùng lúc. Khi code ở worktree, giữ runner ở checkout có state và dùng `go -C /private/tmp/ai-staffing-DATN-48`; sau merge bỏ `-C`. Không sao chép state hoặc đọc `.env`/Neon.

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-48 test -tags=integration,profileuidemo -p 1 ./cmd/server -run '^TestProfileUIDemoServer$' -count=1 -v -timeout=45m
```

Tại `web/` worktree:

```sh
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5174 --strictPort
```

Đợi `Profile UI test ready: 18080 PID=...`. Fixture tổng hợp `employee@example.invalid`, `hr@example.invalid`, `limited@example.invalid`, `admin@example.invalid`; mật khẩu ban đầu theo phần8. Đây là DB case dùng một lần, không Gmail thật. `SIGUSR2` đổi HR của đúng fixture, `SIGUSR1` dừng/đối soát/dọn; Ctrl+C dừng Vite. Không dùng cổng5175 nếu không đổi Origin harness tương ứng.

1. HR → Hồ sơ nhân sự → tìm nhân viên → xem chi tiết. List không chứa phone/address; chi tiết mới có liên hệ theo quyền HR.
2. Chỉnh sửa fullname/phone/address/email/cơ cấu. Code/status chỉ đọc. Bản nháp giữ snapshot lúc mở; không gửi trường không đổi, không gửi actor/role/status/code. Phone trống là NULL; address chưa có giữ nguyên được nhưng không xóa trắng khi sửa. Chọn danh mục thật, gồm các trang sau100 mục.
3. Lưu → thông báo sau200. Reload đối soát official; email thay đổi thực sự thu hồi mọi phiên của target và dùng email mới khi login. HR sửa chính mình cũng phải login lại. Canonical email không đổi không rewrite padding/audit/revoke từ backend.
4. Hai tab cùng hồ sơ: sửa tab1, gửi snapshot cũ tab2 → stale, đóng/tải lại; không ghi đè. Đề nghị cùng trường tạo trước direct edit cũng stale khi approve; khác trường vẫn duyệt được.
5. Mất phản hồi/503 sau PATCH: không nhận success hoặc gửi lại; đóng/tải lại GET đối soát. Kết quả200 đã xác nhận không bị đổi thành thất bại chỉ vì lần GET sau lỗi.401/403 bỏ dữ liệu phiên/quyền cũ, không fallback demo.

Fault chỉ trong harness build tag: fullname `PCA48_DB` gây lỗi PG57014 trong transaction (không là DB vật lý outage); `PCA48_LOST` chạy PATCH qua adapter PG thật,200 rồi đóng socket trước phản hồi. Sau lỗi chỉ dùng GET đối soát. Không dùng marker trên dữ liệu thật. Khi dừng, harness đếm audit hành chính và xác minh actor là HR fixture; không in payload/contact/credential.

Audit được ghi atomically phía server. Không có API đọc audit trong bộ contract này nên không dựng bảng lịch sử giả trên UI. FR-012.AC2 được đối chiếu bằng DB audit, không được mô tả thành màn tra cứu lịch sử đã nối. Kết quả thực chạy và giới hạn được bổ sung sau kiểm; trạng thái Jira/merge không tự đổi.

### Kết quả và giới hạn DATN-48 (25–26/11/2026)

Môi trường: macOS arm64, Go1.27.4, Node24.15.0/pnpm11.19.0, PostgreSQL18 test sở hữu (owner đúng, system-ID7705732357505970219, public_tables0 qua guard). Không dùng `.env`, Neon, Gmail thật hoặc credential người dùng. Lượt offline install thiếu tarball, sandbox registry/Go cache bị chặn đã chạy lại bằng quyền phù hợp; không nhận các lượt lỗi môi trường/typecheck đang sửa là PASS. Giữ dependency/lockfile hiện hành.

| Bằng chứng browser + PG thật ngày25/11 | Kết quả |
|---|---|
| HR login/menu → list/detail | Quan sát4 hồ sơ từ DB; list không phone/address; detail user101/employee1001 hiển thị NULL đúng nghĩa. Đích login HR vẫn danh mục. |
| Sửa fullname/address → reload | Đạt: official mới giữ sau reload; không tạo request/notification. Có thông báo200 sau lưu; phone/department/job_level NULL giữ nguyên. |
| Hai tab cùng trường | Tab1 lưu, tab2 gửi before cũ → lỗi stale, khóa form và yêu cầu GET đối soát; không ghi đè. |
| Actor audit và cleanup | Harness PASS2402.079s;2 audit `UPDATE_ADMINISTRATIVE_PROFILE`, actor HR fixture khớp;0 request/notification. DB case dọn; guard sau dọn đạt26/11. Đây không là bằng chứng browser đọc lịch sử audit. |
| Phần chưa khép ở lượt agent ban đầu | Các ca email/session/quyền/fault/responsive/đề nghị và kiểm form bổ sung chưa hoàn tất khi công cụ browser mất khả dụng. Lượt kiểm thủ công do Quân xác nhận ngày26/11 được ghi riêng bên dưới; không suy PASS từ unit/review. |

Công cụ in-app browser mất khả dụng khi tiếp nối (`Local browser access is unavailable for this chat`), reset vẫn lỗi; native fallback hết phiên/timeout. Chrome do người dùng sử dụng nên tránh thao tác tranh cửa sổ. Lượt harness tự hết40phút và dọn đúng fixture. Không báo chặn do DB; regression PG vẫn đạt và guard sau dọn hợp lệ.

| Cổng thực chạy | Kết quả đúng tầng |
|---|---|
| `go vet ./...`, `go test ./... -count=1`, `go build ./...` tại worktree | PASS; unit/build không thay integration. |
| `python3 scripts/authdb/manage.py check` tại checkout giữ state | PASS trước integration và sau browser cleanup, đúng PG18/owner/system-ID/public_tables0. |
| `python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-48 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m` | PASS tuần tự:124.346s/170.034s/25.425s/63.223s. Regression auth/OAP/PCA, không chạy song song với harness. |
| `go vet -tags=integration,profileuidemo ./cmd/server` | PASS kiểm nguồn harness build tag; không nhận compile/vet là fault browser đã chạy. |
| `pnpm check` tại `web/` | PASS229 FE/model tests (15 focused mới),15 harness tests, lint/format/typecheck/build; không skip. Bao gồm hủy catalog GET theo phiên, không replay và no-op; HTTP fake không thay browser/PG. |
| Bốn file Node contract/harness theo ticket; `node scripts/check-harness.mjs`; `git diff --check` | PASS42 tests;481 nguồn và diff cuối đạt. Kiểm tĩnh/kiểm kê không thay runtime. |

**PCA-DB11:** đã chạy lại `TestAdministrativeProfileRaceActualApprove` và `TestAdministrativeProfileRaceApproveBeforeDirect` trong `./internal/repository/postgres` của suite trên. Hai connection/barrier quan sát lock, **cả direct edit và Submit/Approve PCA adapter thật**, hai thứ tự cùng/khác trường; không writer giả/sleep ngẫu nhiên. Bằng chứng HTTP/PG email/revoke/audit/rollback từ các test DATN-47 đã được chạy lại trong suite, xem [ma trận PG](../../scripts/authdb/evidence/pca.md#datn-47--pca-t11--api-hr-sửa-trực-tiếp-hồ-sơ); không đổi chúng thành ca browser đã đạt. Race login đồng thời đổi email chưa có ca trực tiếp; HTTPS/Neon/deploy/DB vật lý outage chưa kiểm.

| FR | Phạm vi bàn giao hiện tại |
|---|---|
| FR-012.AC1 | Đủ bằng chứng trong phạm vi bàn giao F4: UI/adapter list/search/pagination/detail và7 trường PATCH; PG/HTTP cùng browser agent và lượt kiểm thủ công do Quân xác nhận26/11. Ứng viên Done sau bàn giao/merge theo workflow, không tự đổi Jira. |
| FR-012.AC2, BR-001 | Audit đúng actor/atomic/no-op và không tạo employee request được kiểm PG; NULL/address có browser agent, phần kiểm thủ công tiếp nối được Quân xác nhận. Đủ phạm vi AC lưu lịch sử phía server; không mở quyền/status/skills hoặc quảng cáo giao diện audit-read chưa có. Ứng viên Done sau merge/bàn giao. |
| FR-013/064, toàn app/notifications | Ngoài phạm vi; không suy hoàn thành từ F4. |

Bước tiếp hiện hành: Quân đã xác nhận các ca kiểm thủ công tiếp nối PASS và giao commit/push/tạo PR ngày26/11. Bàn giao Git theo yêu cầu này; merge và Jira Done vẫn do Quân quyết định theo workflow.

**Review cuối:** agent chính đọc diff và sub-agent review độc lập hai lượt; đã sửa lower Unicode email khác Go (chỉ tối ưu no-op ASCII, Unicode để server canonical), class input theo convention, xác nhận bỏ nháp/focus, thêm AbortSignal cho catalog GET và hiển thị no-op. Focused adapter/resource tests15/15 nằm trong229tests. Không có finding P1/P2 còn mở từ review nguồn; review không tự khép browser. Các ca browser còn thiếu ở lượt agent được tiếp nhận từ xác nhận kiểm thủ công của Quân bên dưới. Không tự merge hoặc chuyển Jira Done.

### Tiếp nhận kiểm thủ công và bàn giao Git — 26/11/2026

Sau khi nhận hướng dẫn chạy đúng worktree/harness PG test và checklist trong chat, Quân báo lượt kiểm cơ bản ổn. Agent yêu cầu xác nhận thêm năm nhóm ca quan trọng; Quân xác nhận: “Mình đã thử các ca trên và đều PASS, harness dọn cũng PASS”, rồi giao cập nhật evidence, commit/push/tạo PR. Bảng dưới là **kết quả browser kiểm thủ công do Quân báo**, không phải agent trực tiếp quan sát lại hoặc test tự động. Không thu thập mật khẩu, cookie, CSRF, HAR, ảnh hay payload; không tự đặt PID, thời lượng, số audit/request cho lượt này.

| Nhóm kiểm thủ công theo hướng dẫn | Kết quả do Quân xác nhận |
|---|---|
| Email đổi thật và phiên cũ | PASS: phiên cũ hết hiệu lực; login bằng email mới được. Hướng dẫn có cả target và HR tự đổi email; không tự login hoặc đổi mật khẩu. |
| Direct edit và đề nghị cũ | PASS: cùng trường stale, không ghi đè official mới; khác trường vẫn approve được. Đây là luồng UI tiếp nối; race đồng thời được chứng minh riêng bằng PG hai adapter thật. |
| `PCA48_DB` | PASS: lỗi PG trong transaction không lưu, không báo success; GET đối soát giữ dữ liệu trước đó. Không gọi là DB vật lý outage. |
| `PCA48_LOST` | PASS: báo chưa rõ kết quả, không replay; GET thấy dữ liệu đã commit. Đây là đóng socket có kiểm soát sau200 ở harness, không suy mọi dạng lỗi mạng đã kiểm. |
| Mất HR, Admin-only, limited | PASS: không mở hồ sơ ngoài quyền; limited vẫn ở cổng đổi mật khẩu. |
| Responsive và focus | PASS theo checklist mobile/focus đã hướng dẫn; không tự gán viewport/thiết bị hoặc ảnh đo từ agent cho lượt thủ công. |
| Dọn harness | Quân xác nhận PASS; không gán thời lượng hoặc số bản ghi cho lượt này. |

Kết hợp kiểm tự động/PG, browser agent ngày25/11 và xác nhận kiểm thủ công26/11: không còn ca browser chặn đã nêu trong câu hỏi xác nhận; phạm vi F4/FR-012 đủ bàn giao review/merge. Không bổ sung bằng chứng chi tiết chưa được cung cấp cho các kiểm tra mở rộng như trên100 lựa chọn qua browser (đã có adapter test), mọi tổ hợp role, race login–email đồng thời, read204 mất phản hồi, DB vật lý outage, HTTPS/Neon/deploy/pentest. Không nhận FR-013/064 hoặc toàn app.

## 10. Sửa lỗi tìm kiếm và hạn đọc request — 27/11/2026

Nhánh `bug/profile-search-request-timeout` từ main `68eb83a` xử lý bốn finding của lượt review27/11, tách khỏi refactor và convention chưa commit ở checkout gốc. Không thêm biến môi trường, dependency, route hoặc migration.

- Nút Tìm kiếm hồ sơ nhân sự dùng `type="submit"`, click và Enter cùng đi qua form hiện hành. Primitive Button vẫn mặc định button để không đổi hành vi các nút Hủy/điều hướng khác.
- `internal/app.NewHTTPServer` dùng chung cho `cmd/server` và `cmd/localdev`: đọc header tối đa10s, đọc toàn request gồm header/body tối đa15s, ghi30s và idle60s. Hạn đọc ngăn client giữ body dang dở; không thay deadline xử lý service/DB/mail hoặc giới hạn body auth/OAP8KiB và PCA64KiB. Đây là cấu hình cho các route hiện hành, không phải thiết kế upload tương lai.
- Comment RejectInput phân biệt input nội bộ với lý do được trả qua projection có quyền; comment health bỏ ước lượng Neon cold start. Không thay DTO hoặc quyền.

### Kiểm thực chạy

Môi trường: macOS arm64, Go1.27.4, Node24.15.0, pnpm11.19.0 và PostgreSQL18 test sở hữu. Guard trước/sau xác nhận đúng owner/cluster, DB test gốc0bảng; không dùng `.env`, Neon hoặc DB localdev. Snapshot kiểm tại `/private/tmp/ai-staffing-review-fixes`; runner giữ state sở hữu ở checkout gốc.

| Kiểm | Kết quả và tầng bằng chứng |
|---|---|
| `go vet ./...`; `go test -race ./... -count=1`; `go build ./...` | PASS trên bản sửa. Không gọi unit/race detector là browser hoặc mọi lịch xen kẽ DB. |
| `go test ./internal/app -run '^TestHTTPServer' -count=1 -v -timeout=20s` | PASS TCP Content-Length/chunked dang dở kết thúc do deadline; body đầy đủ vẫn xử lý sau cửa sổ đọc. Test rút ngắn read deadline để chạy nhanh; không có DB. |
| Sub-agent chạy `go test -race ./internal/app -run '^TestHTTPServer' -count=3 -timeout=30s` | PASS7.459s, lặp ba lượt các ca TCP và cleanup. |
| Kiểm bổ sung đúng15s với router/login handler thật, overlay ngoài repo | Content-Length/chunked đều kết thúc15.003s,400/no-store/không cookie; Login use case không được gọi. Package PASS15.484s. Port giả chỉ chứng minh HTTP chặn trước nghiệp vụ, không là bằng chứng DB/bcrypt. |
| `pnpm check` tại `web/` | PASS229 FE/model/adapter tests,15 harness tests, lint/format/typecheck/build; không skip. Không thêm test tĩnh chỉ kiểm một prop JSX. |
| `node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs`; `node scripts/check-harness.mjs`; `git diff --check` | PASS42 tests,483 nguồn và diff; không thay HTTP/PG/browser. |

Lệnh bổ sung đã chạy cho kiểm login đúng15s (artifact tạm của lượt kiểm, không là nguồn test đã commit):

```sh
go test -overlay /private/tmp/review-fixes-full-timeout/overlay.json ./internal/app -run '^TestFullReadTimeoutWithLoginHandler$' -count=1 -v -timeout=45s
```

Nguồn regression bền vững là `internal/app/server_test.go`; thử nghiệm overlay dùng `NewHTTPServer` không rút ngắn timeout và `NewAuthRouter`, hai ca chỉ TCP loopback chạy song song, không DB.

**Browser agent với PostgreSQL thật:** chạy harness opt-in và Vite của nhánh sửa, FE127.0.0.1:5174 → backend18080; fixture HR tổng hợp, không Gmail. Từ Hồ sơ nhân sự4dòng: nhập email employee rồi click Tìm kiếm → URL có q/page1 và đúng1hồ sơ employee; thay bằng email HR rồi Enter → đúng1hồ sơ HR; reload giữ URL/từ khóa/kết quả; Đăng xuất → login cùng thông báo đã đăng xuất. Agent quan sát trực tiếp, không thay bằng SSR hoặc mock HTTP. Lượt này chỉ đọc dữ liệu hồ sơ, không sửa nghiệp vụ; login/logout vẫn thay đổi phiên. Harness đối soát0request/0notification/0audit; SIGUSR1 dừng/dọn PASS150.34s. Vite riêng đã dừng, không kill tiến trình khác.

Trong lúc browser chuyển/rời màn, harness có một số log mã INTERNAL_ERROR; không xuất dữ liệu thô hoặc quan sát lỗi trên các kết quả tìm kiếm/đăng xuất nêu trên. Lượt này chưa đối chiếu từng log để kết luận nguyên nhân, không nhận chất lượng phân loại log toàn hệ thống đã được nghiệm thu.

Sau dọn browser, chạy tuần tự:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-review-fixes test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Cả bốn package PASS: migrations14.291s, repository41.175s, HTTP6.337s, server21.355s. Không chạy suite DB cùng lúc với harness browser hoặc một suite DB khác. Regression auth/OAP/PCA giữ các ca body/permission/transaction hiện có; không suy đã kiểm lại toàn bộ luồng browser.

Agent chính tự review diff; hai sub-agent review độc lập không còn finding chặn trong phạm vi bốn điểm sửa. Review hỗ trợ không phải phê duyệt GitHub hoặc runtime proof. Chưa kiểm lại toàn bộ F1–F4 qua browser, mail thật, HTTPS/Neon/deploy/pentest hoặc mọi tình huống mạng; không tự commit/push/PR/merge/Done.

## 11. DATN-61 / MSK-T12 — Demo kỹ năng ngày03/12/2026

### Chuẩn bị và tài khoản

Nguồn bản ghép: `main 6ee263b`, đã có PR78 và F1–F3 MSK. Giữ phạm vi văn bản theo [proposal mục3/6–10](../proposals/backend-manual-skills.md); chưa có CV, tệp hoặc căn cứ task. Đây là demo backend/DB thật trong môi trường test dùng một lần, không phải prototype.

Cần Docker Desktop, Go theo go.mod, Python3, Node24 và pnpm11. Nếu thiếu dependency FE, chạy `pnpm install --frozen-lockfile` tại `web/`. Runner giữ state tại checkout gốc, còn `go -C` và Vite phải cùng trỏ checkout chứa DATN-61. Chỉ bắt đầu khi `manage.py check` xác minh PG18/owner/DB gốc rỗng. Không chạy integration cùng lúc với harness. Hai terminal đã dùng trong lượt kiểm này:

```sh
# Terminal 1 — backend/PG test, chờ dòng Skill request UI ready
cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
SKILL_UI_TEST_PORT=5175 GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration,profileuidemo -p 1 ./cmd/server -run '^TestSkillRequestUIDemoServer$' -count=1 -timeout=55m -v

# Terminal 2 — frontend cùng checkout; dùng Node24/pnpm11
cd /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing/web
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5175 --strictPort
```

Tên thư mục datn-60 được giữ vì tái sử dụng checkout sạch; nhánh nguồn là `feature/DATN-61-skills-demo-handoff`. Sau merge, có thể thay cả hai đường dẫn source bằng checkout main tương ứng. Không copy state runner hoặc file credential giữa các checkout.

URL thống nhất: **http://127.0.0.1:5175/login**, backend test18080. Không dùng localhost thay host này. Mật khẩu fixture tổng hợp cho tất cả tài khoản dưới đây là `12345678`; chỉ dùng trong DB test, không lưu trong browser. Không cần Gmail/OAuth để chạy harness này.

| Vai | Tài khoản tổng hợp | Dùng để |
|---|---|---|
| Nhân viên | employee@example.invalid | Gửi ADD/UPDATE, xem official/lịch sử và kết quả |
| Giám đốc1 | director@example.invalid | CRUD danh mục, xem thông báo, quyết định đề nghị người khác |
| Giám đốc2 | director2@example.invalid | Kiểm hai người xử lý; dùng cửa sổ/browser có phiên độc lập |
| HR | hr@example.invalid | Regression hồ sơ; không có quyền quản trị/duyệt kỹ năng |
| Admin | admin@example.invalid | Kiểm không có quyền Giám đốc mặc định |
| Phiên hạn chế | limited@example.invalid | Chỉ kiểm cổng đổi mật khẩu, không cần đổi credential để demo MSK |

Fixture có125 kỹ năng,23 official,32 đề nghị kỹ năng ban đầu và thông báo hồ sơ trộn. Đây là dữ liệu nền do SQL/adapter seed tạo, không tính là thao tác browser của buổi demo. Dùng tên mới trong bảng dưới để phân biệt dữ liệu vừa tạo. Khởi động lại harness tạo DB mới: dữ liệu và phiên của lượt trước không còn.

`pnpm dev` tại `web/` vẫn dùng UI5174/backend8080 và có nhân viên/Giám đốc tổng hợp. Startup local hiện cần cấu hình Gmail OAuth hợp lệ như hướng dẫn local; không dùng cách này để hứa chạy từ máy sạch không có credential. Harness5175 độc lập OAuth, có Giám đốc thứ hai và fault phục vụ kiểm chứng. Không trộn hai backend/fixture.

### Flow báo cáo 10–15 phút

Các bước dưới là kịch bản chạy lại; kết quả thực quan sát được ghi riêng trong ma trận DATN-61 tại runbook DB.

| Bước | Thao tác trình bày | Kết quả cần chỉ ra và lời giải thích |
|---|---|---|
| 1 — Danh mục | Login Giám đốc1; `/skill-catalogs/categories` thêm `Demo 03/12`; `/skill-catalogs/skills` thêm `Go demo 03/12` thuộc nhóm đó | Danh mục lưu thật. Tên có thể sửa nhưng định danh giữ nguyên; chưa công nhận kỹ năng cho nhân viên |
| 2 — Gửi ADD | Logout, login nhân viên; `/skills` chọn kỹ năng vừa tạo. Chọn Trung cấp,1.5năm, ghi chú `Xây API tổng hợp`; giải trình `Tự xây API và kiểm transaction trong bài thực hành tổng hợp` | Chưa có official nên server suy ADD. Hướng dẫn bốn mức cạnh lựa chọn, số năm không tự suy mức. Sau gửi chỉ có PENDING, official chưa xuất hiện |
| 3 — Duyệt ADD | Logout, login Giám đốc1. Mở chuông, chọn đề nghị; xem before/proposed/current. Approve với lý do `Đã đối chiếu phần triển khai và kết quả kiểm thử tổng hợp` | GET kiểm quyền trước khi mở/read. Official, terminal và thông báo owner lưu cùng transaction; không tự duyệt request của mình |
| 4 — Kết quả | Login nhân viên; chọn thông báo kết quả, xem chi tiết và official rồi reload | Official Trung cấp/1.5năm; lịch sử giữ actor/thời điểm/lý do; pending trước đó không được coi là official |
| 5 — UPDATE được duyệt | Đề nghị Nâng cao/2.0năm, note giữ nguyên, giải trình `Bổ sung xử lý cạnh tranh và đối soát sau lỗi`. Giám đốc approve với lý do `Đủ căn cứ cho phần điều chỉnh` | Before lấy từ official hiện hành; sau approve official đổi sang Nâng cao/2.0 |
| 6 — UPDATE bị từ chối | Nhân viên đề nghị Chuyên gia/3.0năm, giải trình `Đề nghị đánh giá khả năng định hướng giải pháp`. Giám đốc reject với lý do `Chưa đủ căn cứ về định hướng và hỗ trợ người khác` | Owner nhận kết quả REJECTED, official vẫn Nâng cao/2.0; quyết định cũ vẫn đọc được |
| 7 — Bảo toàn và giới hạn | Reload, logout, Back; trình bày ma trận FR và phần tiếp theo | Không khôi phục dữ liệu ngoài phiên. Căn cứ hiện chỉ văn bản; không trình diễn link task/CV giả. Kỹ năng chính thức là đầu vào dữ liệu cho D04, chưa phải công thức gợi ý |

Nếu còn thời gian: mở cùng request PENDING trên hai tab, quyết định tab1 rồi thử tab2 để minh họa conflict; không bấm lại sau mất phản hồi. Không dùng lỗi/fault làm flow chính của buổi báo cáo.

### Dọn, khắc phục và giới hạn

Kết thúc backend bằng `kill -USR1 <PID-binary-test>` lấy từ log ready. Chờ đối soát/cleanup PASS, rồi Ctrl+C Vite và chạy `manage.py check` lại. Không kill9, force version hoặc DROP DB bằng tay để làm xanh guard. Nếu port đã có listener, xác minh lượt đang dùng trước khi dừng; không để Vite tự nhảy port vì Origin không còn khớp.

Lỗi phiên/CSRF: kiểm đúng host/port và backend hiện hành, về login và đăng nhập lại. Nếu mất response submit/decision, tải GET lịch sử/chi tiết để đối soát; không gửi lại mù. Fault markers/signals chỉ thuộc harness, phải khôi phục trước đổi vai và dọn. Các lỗi có kiểm soát, thời điểm thực chạy và FR coverage xem [ma trận DATN-61](../../scripts/authdb/evidence/msk.md#datn-61--msk-t12--ma-trận-bàn-giao-kỹ-năng).

Các marker stale/version/DB/mất phản hồi dùng kỹ năng fixture C05–C09. Không dùng writer `MSK_UI_STALE` trên kỹ năng vừa tạo trong flow báo cáo: đối soát official cuối của nhóm kỹ năng tạo qua UI giả định chỉ adapter approve mới thay official, còn writer stale là phép kiểm nền độc lập.

Không nhận toàn D03 hoặc toàn notifications từ luồng MANUAL; không có bằng chứng HTTPS, Neon, deploy, pentest hoặc mọi outage vật lý. Điểm mở về storage/CV/task và công thức vẫn theo delivery-plan, không được quyết định trong runbook.

## 12. DATN-70 / PST-T08 — Demo thiết lập dự án ngày 10/12/2026

### Chuẩn bị và mở ứng dụng

Dùng checkout chứa cả DATN-68/69. Mở Docker Desktop; cần Go theo `go.mod`, Python3, Node24 và pnpm11. Nếu chưa có dependency frontend, chạy `pnpm install --frozen-lockfile` tại `web/` một lần. Giữ cấu hình local/OAuth hiện có theo [hướng dẫn chạy hằng ngày](../../web/README.md#chạy-fe-auth-thật--datn-19--auth-t18); luồng dự án không gửi thư.

Tại `web/` của checkout cần demo, chạy một lệnh:

```sh
pnpm dev
```

Chờ frontend và backend sẵn sàng, mở **http://127.0.0.1:5174/login**. Lệnh dựng backend8080 cùng DB local tạm, nâng schema và nạp tài khoản mẫu; không cần mở thêm server hoặc harness. Không dùng `pnpm dev:demo` để báo cáo persistence. Giữ terminal chạy trong suốt lượt diễn tập và báo cáo.

### Tài khoản chuyển vai

Các mật khẩu dưới đây là fixture local công khai, chỉ dùng cho ứng dụng local: **`12345678`**. Không cần nhận thư hoặc đổi mật khẩu để demo dự án; không lưu mật khẩu vào browser.

| Vai dùng trong flow | Email | Trách nhiệm |
| --- | --- | --- |
| Giám đốc | `director@example.invalid` | Tạo dự án và chọn PM; xem thông tin dự án |
| PM | `pm@example.invalid` | Chỉ định PTCM; đọc cấu trúc dự án mình quản lý |
| PTCM | `ptcm@example.invalid` | Tạo/sửa nhóm công việc và đặc tả task trong dự án được chỉ định |

Picker hiển thị mã/tên nhân viên, không hiện email: chọn **LOCAL-006 · Quản lý dự án demo** cho PM và **LOCAL-007 · Phụ trách chuyên môn demo** cho PTCM.

PM/PTCM là trách nhiệm theo dự án, không phải role toàn hệ thống. Bộ local hiện hành gán sẵn hai tài khoản cho An Nhiên; với dự án mới của flow này, vẫn cần Giám đốc chọn PM rồi PM chỉ định PTCM. Mỗi lần đổi vai, bấm **Đăng xuất** rồi đăng nhập tài khoản tiếp theo.

Để thử thêm giới hạn quyền localdev, dùng nhân viên `employee@example.invalid`; HR/Admin/limited dùng đúng email ở [bảng bảy tài khoản local](demo-accounts.md#2-bảy-tài-khoản-local-dựng-sẵn). Harness kiểm lỗi dùng bộ `hr@example.invalid`, `admin@example.invalid`, `limited@example.invalid` riêng tại backend18080; không dùng các email harness đó để đăng nhập `pnpm dev`.

### Flow báo cáo 10–15 phút

Các bước dưới là kịch bản chạy lại, không phải kết quả kiểm thử đã ghi nhận.

| Bước | Thao tác | Kết quả cần trình bày |
| --- | --- | --- |
| 1 — Chuẩn bị kỹ năng | Giám đốc mở Danh mục kỹ năng. Tạo hai kỹ năng `Go API demo` và `Kiểm thử API demo` trong nhóm `Nền tảng`. | Task chọn danh mục kỹ năng thật; tên kỹ năng không phải điểm nhân viên hoặc kết quả gợi ý. |
| 2 — Tạo dự án | Vào `/projects` → **Tạo dự án**. Nhập mã `DEMO-1012`, tên `Cổng quản lý dự án nội bộ`, PM là tài khoản `pm@example.invalid`, ngày bắt đầu `2026-12-10`, kết thúc `2026-12-31`, ưu tiên Cao. Lưu rồi reload và mở dự án. | Dự án có PM, trạng thái Lập kế hoạch; chưa có PTCM/task. Tiến độ hiện Chưa có dữ liệu. Người tạo không tự thành PM/PTCM; Giám đốc riêng không có thao tác cấu trúc hoặc chỉ định PTCM. |
| 3 — Chỉ định PTCM | Đăng xuất, login PM. Mở cùng dự án → **Chỉ định / thay PTCM**, chọn tài khoản `ptcm@example.invalid`; lưu rồi reload. Mở **Nhóm và công việc**. | PTCM được lưu theo đúng dự án. PM không kiêm PTCM chỉ đọc cấu trúc, không có nút tạo/sửa nhóm/task. |
| 4 — Tạo nhóm và task | Login PTCM, mở đúng dự án trên. **Tạo nhóm** `Backend`, rồi **Tạo công việc** tên `API danh sách dự án`; ghi lại mã hệ thống trả sau khi tạo (dữ liệu cũ vẫn giữ mã đã nhập). Mô tả đầu ra `API trả danh sách dự án theo quyền người dùng`; tiêu chí `Lọc đúng dự án được phép đọc; kiểm thử các vai và phân trang`. Nhập estimate `8.5`, ưu tiên Cao, chọn nhóm Backend. Ngày task có thể để trống cả cặp; nếu nhập dùng `2026-12-11` đến `2026-12-12`. | Form tách đầu ra và tiêu chí nghiệm thu. Giờ là giá trị decimal, không suy từ khoảng ngày; ngày task phải đủ cặp và nằm trong ngày dự án. |
| 5 — Yêu cầu kỹ năng | Chọn `Go API demo`: Trung cấp, trọng số3, bật Bắt buộc; `Kiểm thử API demo`: Cơ bản, trọng số2, bỏ Bắt buộc. Lưu rồi reload, mở lại task. | Task ở **Chờ phân công**; estimate hiển thị `8.50`. Mức, trọng số và cờ bắt buộc lưu đúng. Trọng số nguyên1–5 thể hiện tầm quan trọng, không cần cộng thành100; chưa có điểm/rank hoặc công thức phân công. |
| 6 — Sửa đặc tả | Mở sửa task, đổi estimate thành `10.25` và bổ sung tiêu chí; lưu một lần rồi reload. Giữ cùng mã task để đối chiếu. | Task/requirements được cập nhật cùng lần lưu trước phân công; ngày task chỉ đọc khi sửa. Không có thao tác Phân công/Start hoặc nhật ký trong đợt này. |
| 7 — Đổi vai và kết thúc | Login lại PM kiểm nhóm/task vừa lưu; login Giám đốc kiểm thông tin dự án. Đăng xuất, dùng Back rồi reload. | Dữ liệu còn trong cùng lượt chạy nhưng quyền theo vai/trách nhiệm; logout/Back không mở lại dữ liệu phiên trước. |

Ví dụ phụ nếu còn thời gian: PM chỉ định **chính mình** làm PTCM trên dự án đang lập kế hoạch, rồi mở cấu trúc để thấy thao tác tạo/sửa. Tài khoản PTCM cũ mất trách nhiệm tương ứng. Việc kiêm nhiệm không cho phép tự nhận task ở dự án phụ trách; phân công chưa được triển khai trong đợt này.

### Khi gặp lỗi và khi dừng

- Dùng thống nhất host `127.0.0.1`, UI5174 và backend8080. Nếu báo lỗi xác nhận phiên/CSRF, kiểm lại host/port và lượt backend, về login đăng nhập lại; không mở đồng thời harness cùng cổng. Cookie dùng chung giữa các tab trên cùng host; đăng nhập vai khác làm các tab chuyển sang phiên mới.
- Nếu đã có `DEMO-1012`, mở dự án đã tạo để tiếp tục; muốn thử tạo mới trong cùng lượt chạy thì dùng mã mới. Không bấm tạo/lưu lại khi phản hồi chưa rõ. Sau lỗi mất phản hồi, dùng nút tải lại hoặc GET danh sách/chi tiết để đối soát trước khi thao tác tiếp.
- Muốn minh họa stale, mở cùng task trên hai tab PTCM: tab1 lưu, tab2 giữ dữ liệu cũ rồi lưu. Tab2 phải báo xung đột, không ghi đè; tải lại để xem dữ liệu mới. Không dùng fault markers trong flow báo cáo chính; cách kiểm lỗi và giới hạn xem [runbook UI dự án](../../web/HISTORY.md#datn-6869--ui-dự-án-và-cấu-trúc-server).
- **Ctrl+C terminal `pnpm dev` sẽ dừng FE/backend và dọn DB của lượt chạy.** Khởi động lần sau có lại tài khoản/danh mục mẫu; dự án, nhóm và task vừa tạo không được phục hồi. Trước báo cáo có thể dựng môi trường sạch và làm lại flow trên; không nhầm DB local tạm với dữ liệu lưu bền qua các lượt chạy.

### Phạm vi bàn giao và đầu vào ngày 17/12

Đợt10/12 bàn giao tạo dự án kèm PM, chỉ định PTCM và thiết lập nhóm/task/requirements trước phân công. FR-029/038 được đánh giá theo ma trận bằng chứng thực; FR-031/032/037/039 còn Partial ở phần đầu ra cũ, vòng đời, chuyển nhóm/sửa sau phân công và execution. Không nhận toàn D04 hoặc thông báo toàn app.

Đầu vào17/12 là task **PENDING_ASSIGNMENT** có tiêu chí, estimate và yêu cầu kỹ năng, cùng năng lực chính thức đã có từ MSK. Bước tiếp theo theo [delivery-plan](../ai/delivery-plan.md) là tra cứu ứng viên/phân công thủ công và PM Start sau khi có task ASSIGNED. Chưa seed ASSIGNED để trình diễn Start, chưa chốt công thức/chuẩn hóa/PerfScore hoặc mở CV/task evidence, Neon/HTTPS/deploy.

### FR coverage và kết quả bàn giao DATN-70

Kết quả từng tầng, lệnh thực chạy và cleanup tại [ma trận PST-DB01–12](../../scripts/authdb/evidence/pst.md#datn-70--pst-t08--bàn-giao-thiết-lập-dự-án-ngày-1012). Nguồn kiểm main76cee74 ngày07/12/2026; bảng dưới đánh giá AC trong môi trường đã kiểm, không tự chuyển trạng thái Jira hoặc nhận toàn D04.

| FR | Mức đạt trong đợt10/12 | Phần tiếp nối |
| --- | --- | --- |
| FR-029 | Đủ bằng chứng AC1–2: tạo kèm PM, ngày/unique/atomic; hủy/lỗi không tạo dở, Director không tự có trách nhiệm | Thay PM là FR-030 riêng |
| FR-038 | Đủ bằng chứng AC1–2: task/requirements atomic, PENDING_ASSIGNMENT, mức/weight1–5/mandatory, ước lượng giờ và cặp ngày tùy chọn | Không suy công thức gợi ý đã chốt |
| FR-031 | Partial: chỉ định/thay/tự kiêm và history; guard task mở/assignment legacy | Kiểm lượt giao/đầu ra cũ thật khi nối assignment/execution |
| FR-032 | Partial: list/info/cấu trúc/progress projection đúng quyền | Execution và vòng đời chưa nối, progress terminal còn dựa fixture/test |
| FR-037 | Partial: nhóm và chuyển nhóm task cùng project trước phân công | Chuyển nhóm sau phân công |
| FR-039 | Partial: sửa trước giao, guard frozen kể cả trạng thái pending bằng fixture | Adapter assignment thật, cách làm rõ sau giao O06 |
| FR-059/060 | Regression hồ sơ/kỹ năng qua tests hiện có | Không có sự kiện thông báo dự án mới, chưa nhận toàn notifications |

FR-030/033–036/040–041, tra cứu ứng viên/phân công/execution và engine chưa được nghiệm thu từ đợt này. Không tạo dữ liệu ASSIGNED giả để nhận PM Start. Lịch sử actor đã đối soát qua PG; chưa mở UI đọc audit/history riêng.

## 13. DATN-78/79 — Tra cứu nghề nghiệp và phân công thủ công

Dùng source có cả DATN-78 và DATN-79. UI server mở `/personnel` cho người có trách nhiệm PM/PTCM và `/projects/{id}/assignments` cho PTCM hiện hành. Quyền được kiểm từ API, không chọn vai trò mô phỏng. [Brief MAS](../design/manual-assignment-ui.md) giữ quy tắc; [evidence MAS](../../scripts/authdb/evidence/mas.md) giữ kết quả và giới hạn đã kiểm.

### Chạy với dữ liệu tự tạo

Tại `web/`, chạy `pnpm dev` và dùng [bảy tài khoản local](demo-accounts.md#2-bảy-tài-khoản-local-dựng-sẵn). Tiếp tục flow dự án ở mục12: Giám đốc tạo dự án chọn PM → PM chỉ định PTCM → PTCM tạo nhóm và task có kỹ năng. PM/PTCM có menu tra cứu sau khi API xác nhận trách nhiệm. Trong workspace, PTCM mở **Phân công công việc** để chọn task/người, xem tải và xác nhận. Flow này tạo thêm dự án mới; để thử ngay trên dữ liệu có sẵn, dùng [An Nhiên](#demo-anhien).

### Chạy lại bộ ca có fixture và fault

Bộ này dùng DB case PG18 riêng qua runner đã sở hữu; không dùng DB localdev, `.env` hoặc Neon. Dừng lượt localdev đang dùng cổng5174 trước khi chạy. Không chạy suite DB khác cùng harness.

Terminal backend, tại checkout giữ state runner:

```sh
# Đặt tới checkout chứa cả hai ticket; không đặt tới checkout runner cũ.
MAS_UI_SOURCE=/duong-dan/toi/checkout-hien-hanh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$MAS_UI_SOURCE" test -tags=integration,assignmentuidemo -p 1 ./cmd/server -run '^TestManualAssignmentUIDemoServer$' -count=1 -v -timeout=55m
```

Terminal frontend, tại `web/` của cùng checkout:

```sh
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5174 --strictPort
```

Chờ `Assignment UI ready: 18080`, rồi mở <http://127.0.0.1:5174/login>. Giữ đúng host `127.0.0.1`; không trộn cookie/Origin với `localhost` hoặc backend8080. Harness in project ID và PID hiện chạy, không dùng lại PID của lần trước.

| Tài khoản fixture | Công dụng |
| --- | --- |
| `ptcm@example.invalid` | PTCM dự án MAS-UI, thao tác phân công và tra cứu |
| `pm@example.invalid` | Tra cứu nghề nghiệp, đọc dự án; không phân công khi chưa kiêm PTCM |
| `employee@example.invalid` | Có kỹ năng chính thức; nhận công việc trong ca kiểm |
| `director@example.invalid`, `hr@example.invalid`, `admin@example.invalid` | Kiểm không có quyền tra cứu/phân công chỉ nhờ role hệ thống |
| `limited@example.invalid` | Chỉ được đổi mật khẩu/đăng xuất theo cổng phiên hạn chế |

Mật khẩu fixture ban đầu là `12345678`, chỉ dùng cho dữ liệu tổng hợp của harness. Không đổi/lưu vào trình quản lý mật khẩu. Có27 task, hơn100 lựa chọn danh mục và25 kỹ năng chính thức của nhân viên. Năm lịch sử `88.8` chỉ kiểm đọc bảo toàn dữ liệu cũ; nhập bộ lọc mới vẫn tối đa60.

### Thao tác và kết quả cần thấy

1. **Tra cứu:** đăng nhập PM hoặc PTCM, mở Tra cứu nhân sự. Thử tìm/lọc, trang sau, chọn danh mục cuối picker. Mở nhân viên → phân trang kỹ năng → Escape/Đóng; bộ lọc danh sách giữ nguyên. NULL khác0, tải là tổng ước lượng việc còn mở; CV/kết quả thực hiện ghi Chưa hỗ trợ.
2. **Chọn việc:** bằng PTCM, mở dự án MAS-UI → Phân công công việc. Chọn tất cả đủ điều kiện trên trang1, sang trang2: tổng vẫn20; thêm việc thứ21 phải bị chặn và giữ nguyên lựa chọn. Đổi bộ lọc có nháp phải hỏi bỏ; hủy giữ nháp.
3. **Đối chiếu:** chọn một task, mở task trong nháp và chọn nhân viên. Chuyển trang ứng viên không mất người đã chọn. Người thiếu kỹ năng bắt buộc cần lý do riêng cho task đó; thiếu kỹ năng tham khảo không bắt buộc giải thích.
4. **Xem tải:** xem tác động của toàn bộ nháp. Chưa xác nhận thì chưa có lượt giao. Đổi người/lý do làm preview hết hiệu lực; phải xem lại. Không tự chọn người hoặc chia batch.
5. **Xác nhận:** đọc bảng tóm tắt rồi xác nhận một lần. Thành công có mã phân công; reload thấy task Đã phân công/đặc tả khóa. Tra cứu lại nhân viên để đối chiếu tải tăng đúng tổng task, số dự án không nhân theo số dòng.
6. **Hai tab:** chuẩn bị cùng task ở hai tab trước khi lưu. Chỉ một tab thành công; tab còn lại báo công việc đã giao hoặc dữ liệu cũ, không ghi đè. Người dùng chủ động bỏ/tải lại nháp sau lỗi đã xác định.
7. **Phiên và giao diện:** thử URL trực tiếp bằng tài khoản ngoài quyền/limited; logout và Back không khôi phục dữ liệu. Kiểm Tab, Escape, nút đóng, xác nhận bỏ nháp và màn375px. Nội dung bảng cuộn trong vùng riêng.

### Fault chỉ trong harness

Signal gửi tới **PID vừa in bởi harness**, sau khi xác minh đúng tiến trình test. Mỗi signal bật/tắt hoặc chỉ tác động đúng lần gửi kế tiếp:

| Signal / dữ liệu | Ca kiểm |
| --- | --- |
| `SIGUSR2` | Chuyển trách nhiệm PTCM sang tài khoản PM, đồng thời `/auth/me` trả503. Tải lại dữ liệu: phải dọn ngay nội dung/nháp ngoài quyền. Gửi lần nữa khôi phục. |
| `SIGHUP` | Bật/tắt limited của PTCM kèm me503; nghiệp vụ không được giữ dữ liệu cũ. |
| `SIGALRM` | Bật/tắt503 cho GET nghề nghiệp/dự án; UI hiển thị lỗi, không thay bằng dữ liệu demo. |
| `SIGQUIT` | Làm mất phản hồi confirm kế tiếp **sau commit thật**. UI khóa nháp; Kiểm tra kết quả phải tìm được đúng mã lượt giao. |
| `SIGWINCH` | Ngắt confirm kế tiếp trước handler. Tra kết quả chưa thấy vẫn là chưa rõ, không mở nháp/key mới. Chỉ nút gửi lại thủ công giữ cùng yêu cầu cũ. |
| Lý do `MAS_UI_DB` | Trigger PG từ chối ghi; không có phân công/thông báo thành công. Đây là fault có kiểm soát, không phải outage vật lý. |

Khi chưa xác định kết quả, giữ tab để **Kiểm tra kết quả**. Không thấy record chưa chứng minh rollback; không đổi người, key hoặc lập batch mới. Reload/logout làm mất nháp/key trong bộ nhớ, trạng thái Đã phân công sau đó không chứng minh batch cũ thuộc lần gửi của mình.

Dừng backend bằng `kill -USR1 <PID-harness>` và chờ test/cleanup PASS, rồi Ctrl+C Vite. Kiểm lại runner và root-empty theo [hướng dẫn PG](../../scripts/authdb/README.md). Không dùng down/reset hoặc xóa DB khác để làm sạch. PM Start, việc cá nhân và thông báo task được nối tiếp tại [mục14](#14-datn-80--pm-bắt-đầu-dự-án-và-việc-cá-nhân); bằng chứng DATN-78/79 chỉ giữ phạm vi hai màn tra cứu/phân công đã kiểm.


### Chọn lượt kiểm để tránh chạy trùng

- Khi sửa adapter/resource, chạy các test ngay tại feature; chúng kiểm payload, byte, nháp và phản hồi cũ mà không cần mở browser. Sau khi ghép thay đổi, chạy `pnpm check` một lần trên bản cuối.
- Khi sửa API/quyền, chạy HTTP+PG tập trung qua runner trước. Ví dụ nhóm `TestCatalogApplicationProjectResponsibilityRead|TestMASApplicationPostgres` trong `./cmd/server`; chạy tuần tự, không để browser harness cùng dùng cluster. Cổng regression đầy đủ vẫn thực hiện theo phạm vi ticket trước bàn giao.
- Một lượt browser dùng chung fixture cho tra cứu → chọn người → preview → confirm → reload/đối soát. Dùng agent-desktop cho tương tác, dialog, focus và phiên; đọc trạng thái mới sau thao tác. Biên payload, rollback và race dùng test đúng tầng, không nhập lại mọi tổ hợp qua UI.
- Dùng ref mới, ưu tiên control có tên. Với bảng AX có hàng/cột lặp, lấy checkbox từ snapshot đầy đủ rồi thao tác ngay; khi stale thì quan sát lại. Không retry Confirm chỉ vì công cụ chưa xác minh được click. Hộp cảnh báo mật khẩu fixture của Chrome phải được đóng trước khi thao tác ứng dụng.
- Ghi source, ca đã chạy và cleanup trong evidence. Chỉ chạy lại phần bị ảnh hưởng khi source đổi; không dùng kết quả trước sửa để xác nhận phần mới. Giữ cửa sổ Chrome test ổn định, chỉ foreground khi đã được cho phép.


## 14. DATN-80 — PM bắt đầu dự án và việc cá nhân

Dùng source đã có DATN-78–80. Chạy `pnpm dev` để tự dựng dự án theo mục12–13, hoặc dùng cùng harness `TestManualAssignmentUIDemoServer` và hai terminal tại mục13. Giữ `127.0.0.1:5174` → backend18080 khi dùng harness; không chạy cùng localdev8080 hoặc suite DB khác. Tài khoản/mật khẩu tổng hợp theo bảng mục13; không cần thêm cấu hình runtime.

### Flow báo cáo và kiểm lại

1. **PM trước phân công:** đăng nhập `pm@example.invalid`, mở tổng quan dự án MAS-UI. Chọn Bắt đầu dự án → hủy: trạng thái vẫn Lập kế hoạch. Xác nhận khi chưa giao việc phải báo cần ít nhất một công việc đã phân công. PTCM/Admin/Giám đốc riêng không thay PM thực hiện thao tác này.
2. **Giao việc thật:** bằng `ptcm@example.invalid`, phân công MAS-UI-1 cho `employee@example.invalid` theo mục13. Chỉ xác nhận một lần, chờ mã lượt giao; không dùng fixture thông báo thay kết quả Confirm.
3. **Người nhận trước PM Start:** đăng nhập nhân viên, mở chuông. Mở/lọc/phân trang không tự đánh dấu đọc. Chọn thông báo giao việc: sau GET chính chủ thành công mới mở `/my-tasks?task_id=<id>` và đánh dấu đọc. Chi tiết có đặc tả/người giao/thời điểm giao, ghi Dự án chưa bắt đầu; chưa có nút thực hiện.
4. **PM bắt đầu:** đăng nhập PM, mở tổng quan → Bắt đầu dự án → xác nhận. Dự án chuyển Đang thực hiện; công việc vẫn Đã phân công. Không phát thêm thông báo giao việc hoặc sinh nhật ký giờ.
5. **Người nhận sau PM Start:** quay lại nhân viên, tải lại Việc của tôi. Dự án đổi trạng thái, task vẫn chỉ đọc. Tìm/lọc/phân trang; mở/đóng chi tiết giữ bộ lọc. Nút Cùng dự án lọc trên công việc chính chủ, không mở toàn workspace dự án.
6. **Quyền/phiên:** mở ID không có hoặc không thuộc chính chủ phải không hiện chi tiết cũ. Logout rồi Back/reload không khôi phục dữ liệu. Limited chỉ còn cổng đổi mật khẩu; màn không nhận `employee_id` từ URL để xem thay người khác.
7. **Panel và giao diện:** mở thông báo hồ sơ/kỹ năng vẫn tới đúng màn. Escape/click ngoài/nút đóng trả focus phù hợp; mở task chuyển focus sang chi tiết. Kiểm desktop và viewport375px, bảng cuộn trong vùng riêng.

### Ca lỗi có kiểm soát

Chỉ gửi signal tới PID test vừa in, sau khi xác minh đúng tiến trình. Không dùng signal này với production/localdev.

| Signal | Cách kiểm |
| --- | --- |
| `SIGALRM` | Bật/tắt503 cho GET nghề nghiệp/dự án/việc cá nhân/thông báo. Tải lại phải báo lỗi, không fallback demo. |
| `SIGTTIN` | Bật/tắt503 riêng cho POST đánh dấu đọc. Task được phép mở vẫn mở; không báo read thành công. Tắt fault, mở chuông và chủ động tải lại/đánh dấu đọc để đối soát. |
| `SIGQUIT` | Mất phản hồi sau commit Confirm hoặc PM Start kế tiếp. Với Start, giữ trạng thái chưa rõ và GET thông tin dự án để đối soát; không tự POST lại hoặc suy ai đã Start từ trạng thái. |
| `SIGWINCH` | Ngắt trước Confirm hoặc Start kế tiếp. GET project còn Lập kế hoạch không chứng minh POST đã rollback; không tự gửi lại Start. |
| `SIGTTOU` | Bật/tắt mất trách nhiệm PM kèm me503. Thao tác/tải lại theo quyền cũ phải dọn dữ liệu, không giữ cửa sổ Start từ snapshot cũ. |
| `SIGXCPU` | Bật/tắt limited người nhận kèm me503. Tải lại own task hoặc thông báo phải dọn dữ liệu người nhận trước khi kiểm phiên hoàn tất. |

Harness chuẩn bị thông báo hồ sơ/kỹ năng qua Submit/Reject thật chỉ để kiểm regression đọc/mở hỗn hợp. Công việc và thông báo TASK vẫn phát sinh từ Confirm trong lượt browser. Fault socket/503 có kiểm soát không đại diện mọi lỗi mạng hoặc DB vật lý outage.

### Dừng và phạm vi bàn giao

Gửi `SIGUSR1` tới đúng PID harness, chờ test và đối soát PASS, rồi dừng Vite. Cleanup kiểm assignment/thông báo/task khớp, không có ghi từ marker DB lỗi; nếu đã Start thì lịch sử đúng PM và task vẫn ASSIGNED. Kiểm lại runner/root-empty theo hướng dẫn PG.

Kết quả thực chạy, source và ca chưa kiểm được ghi tại [evidence MAS](../../scripts/authdb/evidence/mas.md). MyTasks chỉ đọc việc hiện giao; lịch sử đóng góp sau kết thúc lượt giao, Start/Pause/Resume task, nhật ký và nộp/nghiệm thu thuộc đợt tiếp nhận. FR-049 vẫn Partial.

## 15. Mã công việc tự động và UI tiếp nối 17/12/2026

Dùng source có migration10 và canonical PST mới. Nếu `pnpm dev` đang chạy từ bản cũ, Ctrl+C, chờ runner dọn DB riêng của lượt đó rồi chạy lại từ `web/`. Dữ liệu demo theo lượt chạy được tạo lại theo [tài khoản local](demo-accounts.md); không áp migration lên DB khác để giữ fixture. Giữ URL `http://127.0.0.1:5174/login`.

1. Login dùng màu xanh/nền trung tính; thử sai mật khẩu để kiểm lỗi tại form. Đăng nhập đúng, logout phải có toast. Lỗi cần xử lý hoặc kết quả chưa rõ vẫn giữ tại màn, không chỉ hiện tạm trong toast.
2. Chuẩn bị dự án/PM/PTCM theo mục12. PTCM tạo nhóm rồi tạo task: không có ô nhập mã. Ghi lại mã server trả, ví dụ `PORTAL-1`; mã tách khỏi tên. Tạo task tiếp theo nhận số mới; sửa tên/nhóm và reload vẫn giữ mã.
3. Với task mã cũ, form sửa chỉ hiển thị mã để đọc. Không sửa DB hoặc renumber dữ liệu để biến mã cũ thành định dạng mới.
4. Mở Phân công công việc: tên/mã dự án nằm ở header workspace, tab Thông tin dự án là đường quay về; không lặp thêm link dưới tab. Giao việc theo mục13.
5. PM thấy Start cạnh trạng thái ở tổng quan. Trước phân công, xác nhận báo cần ít nhất một việc đã giao. Sau Confirm thật, Start chuyển dự án Đang thực hiện và có toast; task vẫn Đã phân công. Nhân viên đọc việc của mình theo mục14.
6. Lưu không có thay đổi hiển thị thông tin trung tính. Stale/không đủ điều kiện/unknown cần xử lý tại vùng thao tác; unknown chỉ GET đối soát, không tự gửi lại.

Harness riêng vẫn theo mục13–14; nếu5174 đang là lượt localdev của người dùng, có thể dùng `ASSIGNMENT_UI_TEST_PORT=5175` cho backend harness và Vite `--port 5175` với proxy18080. Không dùng phiên đăng nhập/DB của lượt localdev làm fixture test. Bằng chứng và giới hạn lượt17/12 tại [evidence MAS](../../scripts/authdb/evidence/mas.md#bổ-sung-datn-80--mã-công-việc-và-phản-hồi-ui-17122026).

<a id="demo-mas"></a>
## 16. DATN-81 — Demo trọn luồng tra cứu và phân công thủ công

Hướng dẫn hiện hành từ main sau PR #111 (`ba7c1fc`), schema head **10**. Mốc 17/12 là ngày demo dự kiến của bộ MAS; ngày kiểm thực tế và nguồn dùng lại nằm tại [evidence MAS](../../scripts/authdb/evidence/mas.md). Các mục13–15 giữ ca kiểm từng màn và fault riêng. Luồng dưới dùng `pnpm dev` để tự tạo dữ liệu từ đầu; không cần harness hoặc dữ liệu của lượt trước.

### Mở môi trường và chuẩn bị

Mở Docker Desktop; dùng Go theo `go.mod`, Python3 và Node24/pnpm11. Lượt `pnpm dev` cần cấu hình local hiện có theo [hướng dẫn server](../../web/README.md#chạy-fe-auth-thật--datn-19--auth-t18), gồm cấu hình mail mà backend yêu cầu khi khởi động, dù flow này không gửi thư. Không chép credential vào runbook hoặc coi checkout sạch là máy đã có cấu hình. Từ `web/` của checkout cần trình bày, chạy:

```sh
pnpm install --frozen-lockfile # chỉ cần khi chưa cài hoặc lockfile thay đổi
pnpm dev
```

Chờ backend8080 và frontend5174 sẵn sàng rồi mở **http://127.0.0.1:5174/login**. Giữ đúng host `127.0.0.1`; không trộn `localhost`, proxy18080 của harness hoặc `pnpm dev:demo`. Nếu cổng đang có lượt chạy khác, dừng đúng lượt đó trước khi khởi động; không để Vite mới gọi backend cũ. Terminal phải chạy suốt buổi demo. Không chạy integration PG cùng lúc.

Chuyển vai bằng **Đăng xuất → đăng nhập**, không dùng nhiều tab để giữ các tài khoản khác nhau vì chúng chia sẻ cookie. Mật khẩu fixture ban đầu là **`12345678`**, chỉ dùng cho local, không lưu vào browser. Nếu đã đổi trong lượt hiện tại thì dùng mật khẩu mới.

| Thứ tự | Tài khoản local | Dùng trong demo |
| --- | --- | --- |
| 1 | `director@example.invalid` | Tạo dự án, chọn PM |
| 2 | `pm@example.invalid` | Chỉ định PTCM, bắt đầu dự án |
| 3 | `ptcm@example.invalid` | Tạo nhóm/task, tra cứu và phân công |
| 4 | `employee@example.invalid` | Nhận thông báo, xem việc cá nhân |

Đây là tài khoản `pnpm dev` trong [bảng tài khoản local](demo-accounts.md#2-bảy-tài-khoản-local-dựng-sẵn). HR/Admin/limited local dùng email trong bảng đó; không lấy `hr/admin/limited@example.invalid` của harness để đăng nhập backend8080. PM/PTCM chỉ có quyền sau khi được chọn cho đúng dự án. `pnpm dev` có sẵn An Nhiên để demo TEX; kịch bản dưới tạo dự án PORTAL riêng để kiểm từ đầu. Dữ liệu của cả lượt sẽ được dọn khi kết thúc runner.

### Kịch bản chính, khoảng 10–15 phút

Để trình bày cả nguồn kỹ năng đã công nhận, chuẩn bị trước một kỹ năng mới qua flow MSK: Giám đốc tạo `Kỹ năng demo phân công` trong một nhóm → nhân viên gửi ADD Cơ bản/1.0năm với giải trình văn bản → Giám đốc approve có lý do → nhân viên reload thấy official. Theo [flow kỹ năng mục11](#11-datn-61--msk-t12--demo-kỹ-năng-ngày03122026), pending không sửa official. Dùng kỹ năng vừa duyệt đó thay `Kỹ năng đang sử dụng` ở bước3; nếu chỉ diễn tập riêng MAS có thể dùng kỹ năng seed sẵn, nhưng không mô tả seed là thao tác xét duyệt vừa thực hiện.

| Bước / vai | Thao tác | Kết quả cần trình bày |
| --- | --- | --- |
| 1. Giám đốc | Vào Dự án, tạo mã `PORTAL`, tên `Cổng quản lý dự án nội bộ`, thời gian 01–31/12/2026; chọn PM **LOCAL-006**. Nếu mã đã tồn tại trong lượt này, mở lại dự án đó hoặc chọn mã mới. | Dự án Lập kế hoạch; dữ liệu giữ sau reload. Giám đốc chưa có quyền chuyên môn chỉ nhờ role. |
| 2. PM | Mở dự án, chỉ định PTCM **LOCAL-007**. Mở Bắt đầu dự án → xác nhận khi chưa giao việc, đọc cảnh báo rồi đóng. | Chưa bắt đầu được khi chưa có công việc đã phân công; việc chỉ định không tự giao task. |
| 3. PTCM | Tạo nhóm `Chức năng tài khoản`. Tạo hai task, ví dụ `Xây dựng màn đăng nhập` và `Kiểm tra phân quyền`, mỗi việc 2.50 giờ; điền mô tả/tiêu chí nghiệm thu, chọn kỹ năng đã công nhận ở phần chuẩn bị (hoặc `Kỹ năng đang sử dụng` để diễn tập MAS riêng), mức Cơ bản, trọng số3 và bắt buộc. | Task Chờ phân công; mã do server cấp như `PORTAL-1`/`PORTAL-2`. Không nhập mã hoặc lấy số năm suy mức kỹ năng. |
| 4. PTCM | Mở Tra cứu nhân sự, tìm **LOCAL-005**, xem kỹ năng chính thức và tải đang nhận; thử lọc/tải lại rồi quay về dự án. | Nhận diện/công tác/kỹ năng/tải lấy từ server. CV/kết quả thực hiện chưa hỗ trợ; tải là tổng giờ ước lượng việc còn mở, không phải giờ rảnh. |
| 5. PTCM | Tại Phân công công việc, chọn hai task vừa tạo. Chọn **LOCAL-005** cho mỗi dòng, xem đối chiếu rồi Xem tải dự kiến. | Một người nhận hai việc: tăng2 task/5.00 giờ, số dự án tăng tối đa1. Preview chỉ đọc, chưa phát thông báo hoặc giao việc. Kỹ năng Cơ bản đã công nhận đáp ứng yêu cầu đã chọn. |
| 6. PTCM | Đọc bảng tóm tắt, xác nhận một lần và chờ kết quả. Reload, mở lại task và tra cứu nhân viên. | Cả hai task Đã phân công; đặc tả khóa từ lần giao đầu. Tải tăng đúng tổng; không tự phân công khi chỉ mở preview. |
| 7. Nhân viên | Đăng nhập, mở chuông rồi chọn thông báo của task vừa giao. | Mở panel không tự đọc. Chọn nội dung chỉ mở sau GET chính chủ thành công, tới `/my-tasks?task_id=<id>`. Task Đã phân công, dự án chưa bắt đầu; không mở toàn workspace dự án. |
| 8. PM | Về tổng quan dự án, Bắt đầu dự án → xác nhận. | Project chuyển Đang thực hiện. Task vẫn Đã phân công; không tự chạy task hoặc ghi giờ. |
| 9. Nhân viên | Tải lại Việc của tôi, mở/đóng chi tiết; logout rồi Back. | Thấy trạng thái dự án mới, task vẫn chỉ đọc. Bộ lọc được giữ khi đóng detail; logout/Back không hiện dữ liệu phiên trước. |

Với một lượt demo đã có dữ liệu, không bấm xác nhận lại để cố lặp kết quả. Tạo dự án/task mới hoặc tiếp tục đọc dữ liệu hiện hành; mã cũ được giữ nguyên khi sửa tên. Nếu cần minh họa thiếu kỹ năng bắt buộc, chọn người khác trong một nháp mới: preview phải nêu thiếu và chỉ xác nhận khi có lý do cho từng dòng. Không dùng lý do để vượt quyền hoặc trạng thái.

### Kiểm bổ sung, đối soát và dọn

Biên20/21, chọn qua trang, hai tab, quyền/limited và fault mạng/DB dùng [harness mục13](#13-datn-7879--tra-cứu-nghề-nghiệp-và-phân-công-thủ-công); PM Start/own-read dùng [mục14](#14-datn-80--pm-bắt-đầu-dự-án-và-việc-cá-nhân). Không gây lỗi DB hoặc đổi quyền trực tiếp trên lượt local đang trình bày. Khi dùng harness, dừng localdev trước hoặc chọn cổng5175 theo mục15, giữ tài khoản/backend của từng lượt riêng biệt.

Khi Confirm mất phản hồi, giữ tab và dùng Kiểm tra kết quả; không tự đổi key hoặc lập nháp mới. Lookup chưa thấy vẫn là chưa rõ. Với PM Start, chủ động GET thông tin dự án; trạng thái Đang thực hiện chỉ xác nhận trạng thái hiện tại, không chứng minh ai đã Start. Reload/logout làm mất key/nháp trong bộ nhớ; GET sau đó không khôi phục kết luận thành công cho batch cũ.

Kết thúc `pnpm dev` bằng Ctrl+C tại terminal đã mở, chờ runner dọn DB local của lượt đó. Harness dùng `SIGUSR1` tới đúng PID vừa in và chờ PASS, sau đó dừng Vite; kiểm runner/root-empty theo [hướng dẫn PG](../../scripts/authdb/README.md). Không down/reset hoặc xóa DB ngoài lượt để chuẩn bị demo. Kết quả kiểm/dọn được ghi một lần tại evidence MAS; hướng dẫn này không tự xác nhận đã PASS.

### Đầu vào cho hai đợt tiếp nối

| Phần tiếp nhận | Nguồn và ranh giới cần giữ |
| --- | --- |
| Schema và mã task | Head10; migration9 là bước nâng assignments của MAS, migration10 cấp mã tự động và giữ mã cũ. Dùng [SQL MAS](../proposals/backend-manual-assignment-sql-plan.md) mục1–6 và [SQL PST](../proposals/backend-project-setup-sql-plan.md); không sửa migration lịch sử hoặc giả đã chuyển legacy bị guard từ chối. |
| Quyền, khóa và chống gửi trùng | [Proposal MAS](../proposals/backend-manual-assignment.md) mục4/6 và SQL MAS mục4–5; ports tại `internal/service/manualassignment/`. Giữ thứ tự khóa, kiểm quyền hiện hành, key24 giờ và phân biệt rollback với commit chưa rõ. |
| Gợi ý nhân sự | Dùng projection task/requirements, kỹ năng chính thức và tải của MAS; fingerprint theo SQL mục3. Engine vẫn chờ phương pháp được duyệt. Không biến tải thành capacity/KPI, dùng dấu hash làm quyền hoặc sửa run cũ từ dữ liệu mới. |
| Thực hiện/nghiệm thu | Bắt đầu từ assignment MANUAL thật, project IN_PROGRESS và task ASSIGNED. Lượt giao hiện chưa có thao tác kết thúc; my-tasks chỉ đọc việc hiện giao. Lưu submission, trả sửa/DONE, kết thúc lượt và quyền đọc sau ended cần contract của đợt sau theo [workflow thực hiện](../../.claude/docs/work_effort_workflow.md). |

Luồng này chưa nhận scorer/Top-N, execution hoặc toàn D04. Độ phủ FR và ca chưa kiểm xem evidence MAS; FR-042/045/049 và thông báo được đánh giá theo phần thực nối, không từ số màn có thể mở.

## 17. DATN-89/90 — nhân viên thực hiện và PTCM nghiệm thu

Luồng này cần checkout có cả UI DATN-89 và DATN-90, cùng backend từ PR #120. Hai UI dùng URL hiện có; không cần migration hoặc biến runtime mới. `pnpm dev` vẫn là cách chạy ứng dụng local thông thường. Harness dưới đây dành riêng cho kiểm thử lặp lại trên PostgreSQL test, không phải dữ liệu dev bền vững.

<a id="demo-anhien"></a>
### Demo nhanh với dữ liệu An Nhiên

Chạy `pnpm dev` từ `web/` rồi mở `http://127.0.0.1:5174/login`. Mỗi lượt mới có sẵn dự án đã bắt đầu, đúng PM/PTCM/người thực hiện; [bảng dữ liệu và tài khoản](demo-accounts.md#7-demo-thực-hiện-và-nghiệm-thu-có-sẵn) giữ chi tiết. Không cần nhập lại dự án, phân công hoặc dùng harness18080. Khi cập nhật source, dừng lượt cũ bằng Ctrl+C và đợi dọn xong trước khi chạy lại; seed không tự chen thêm dữ liệu vào một lượt đang dùng.

| Vai / bước | Thao tác | Kết quả cần thấy |
| --- | --- | --- |
| Nhân viên | Việc của tôi → ANHIEN-1, đọc mô tả và tiêu chí; Bắt đầu → Tạm dừng với lý do `Chờ thống nhất cách hiển thị sản phẩm hết hàng` → Tiếp tục | Đúng trạng thái sau reload; không tự ghi giờ |
| Nhân viên | Nộp: `Đã hoàn thiện danh sách với ảnh, tên, giá, tồn kho; hỗ trợ tìm tên và lọc danh mục. Đề nghị kiểm tra giao diện điện thoại.` Link có thể để trống; xác nhận một lần | Chờ nghiệm thu, có lần nộp server |
| PTCM | Dự án An Nhiên → Nhóm và công việc → Chờ nghiệm thu → ANHIEN-1 → Yêu cầu chỉnh sửa: `Bổ sung kiểm tra màn 375 px: ảnh không méo, tên và giá không tràn khung.` | Lý do bắt buộc, giữ vòng cũ; task trở lại Đang thực hiện |
| Nhân viên | Đọc lý do, nộp lại: `Đã chỉnh bố cục màn 375 px, giữ tỷ lệ ảnh, xuống dòng tên và kiểm lại tìm kiếm/lọc theo tiêu chí.` | Có vòng nộp mới, không sửa kết luận cũ |
| PTCM | Mở lần nộp mới nhất → Nghiệm thu; nhận xét tùy chọn `Đáp ứng tiêu chí, bố cục điện thoại rõ ràng.` | Task DONE, ra khỏi hàng chờ; dự án không tự hoàn thành |
| Nhân viên | Việc của tôi → Đóng góp đã kết thúc → ANHIEN-1; reload | Đọc cả hai vòng và kết luận, không còn action thực hiện |

Nếu chỉ muốn thử một thao tác: ANHIEN-2 sẵn sàng nộp, ANHIEN-3 đang chờ PTCM, ANHIEN-4 có sẵn lịch sử trả sửa rồi nghiệm thu. Các trạng thái chuẩn bị không phải bằng chứng thao tác browser vừa thực hiện. Hiện vào màn trực tiếp để demo TEX; điều hướng thông báo TEX tiếp nối DATN-91. Chưa UI ghi giờ/upload, gợi ý tự động hoặc reset một dự án đang chạy.

### Dựng và dọn môi trường kiểm

Bật Docker Desktop. Tại checkout sở hữu runner, kiểm PG18 trước; không lấy `.env`, DATABASE_URL hoặc Neon thay DB test. Ví dụ lượt kiểm trên máy Quân dùng runner ở `/Users/quanjp/Projects/ai-staffing`, source ghép tại `/private/tmp/ai-staffing-TEX-89-90-check`.

Terminal backend:

```sh
cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
EXECUTION_UI_TEST_PORT=5175 TZ=UTC python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-TEX-89-90-check test -tags=integration,executionuidemo -p 1 ./cmd/server -run '^TestTaskExecutionUIDemoServer$' -count=1 -v -timeout=100m
```

Chờ `Execution UI ready: 18080`; log cho biết PID test và ID dự án/task của lượt này. Source ghép phải chứa `task_execution_ui_demo_test.go` từ DATN-89. Thay đường dẫn `-C` bằng checkout đã có đủ hai UI khi chạy lại sau bàn giao.

Terminal frontend:

```sh
cd /private/tmp/ai-staffing-TEX-89-90-check/web
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5175 --strictPort
```

Mở `http://127.0.0.1:5175/login`, giữ cùng host/port trong cả lượt. Không dùng cookie localhost hoặc FE đang trỏ backend khác. Dừng backend bằng `kill -USR1 <PID test vừa in>`, đợi đối soát và PASS rồi dừng Vite. Không dùng PID lịch sử, kill9 hoặc xóa DB khác; harness tự dọn đúng case của nó và giữ container/volume test.

### Tài khoản và dữ liệu tổng hợp

Mật khẩu fixture của các tài khoản dưới là `12345678`; chỉ dùng cho DB dùng một lần này, không phải tài khoản ngoài môi trường test.

| Tài khoản | Ngữ cảnh |
| --- | --- |
| `mas-worker@example.invalid` | Nhân viên đang được giao |
| `mas-lead@example.invalid` | PTCM của dự án |
| `mas-pm@example.invalid` | PM, đọc PST; không xem minh chứng hoặc nghiệm thu |
| `mas-admin@example.invalid` | Tổ hợp Admin/HR/Giám đốc, không có quyền thay PTCM |
| `mas-limited@example.invalid` | Phiên buộc đổi mật khẩu |

Harness tạo 26 task và phân công/PM Start qua API thật. Năm task đầu chưa Start để thao tác trên browser; 21 lần nộp còn lại được chuẩn bị qua HTTP thật để kiểm phân trang. Task cuối có lượt cũ của PTCM để kiểm chặn tự nghiệm thu; task thứ năm có lượt cũ của chính chủ cạnh lượt đang mở. Hai lượt cũ là fixture có kiểm soát, không chứng minh UI giao lại đã tồn tại.

### Flow tự kiểm

1. Nhân viên mở **Việc của tôi**, chọn task đầu. Bắt đầu → tạm dừng có lý do → tiếp tục. Trạng thái không sinh giờ; nhật ký rỗng không chặn nộp.
2. Nộp tóm tắt và link http/https tùy chọn. Hủy không gửi; nội dung gửi có bước xác nhận. Reload phải thấy Chờ nghiệm thu và lịch sử server.
3. Đăng xuất, vào PTCM. Mở dự án → **Nhóm và công việc** → **Chờ nghiệm thu**. Hàng chờ có phân trang riêng; mở task từ trang hai rồi đóng phải giữ trang và trả focus về dòng.
4. Mở task nhân viên vừa nộp. Đối chiếu tiêu chí, nội dung, minh chứng và nhật ký của đúng lần nộp. Yêu cầu chỉnh sửa phải có lý do.
5. Nhân viên đăng nhập lại, đọc lý do, nộp vòng mới. PTCM nghiệm thu với nhận xét tùy chọn. Lần cũ không đổi; task DONE, đóng lượt thực hiện.
6. Nhân viên reload deep link `/my-tasks?task_id=<id>` sau DONE: đọc đúng đóng góp và các lần nộp của mình, không có thao tác thực hiện. PM mở chi tiết dự án chỉ thấy phần PST.
7. Kiểm hai tab, Back với nháp, Escape/bấm ngoài/nút đóng, logout rồi Back và màn 375 px. Không xem việc đóng dialog hay toast là bằng chứng persistence; kiểm lại bằng reload/GET và đối soát cuối harness.

### Fault có kiểm soát

Gửi signal tới đúng PID test; các cờ toggle phải tắt lại trước đổi ca. Không có endpoint điều khiển production.

| Signal | Tác dụng |
| --- | --- |
| `SIGQUIT` | Đóng phản hồi mutation TEX kế tiếp sau khi handler xác nhận commit. Submit dùng **Đối soát kết quả** với key cũ; quyết định dùng GET kết luận. Không POST lại. |
| `SIGWINCH` | Ngắt mutation kế tiếp trước handler. Client vẫn phải coi kết quả chưa rõ; lookup chưa thấy biên nhận không chứng minh rollback. |
| `SIGALRM` | Bật/tắt GET TEX 503. Biên nhận đã nhận vẫn được giữ; tải lại bằng thao tác đọc thủ công. |
| `SIGXCPU` | Bật/tắt trigger lỗi PostgreSQL khi ghi lịch sử trạng thái; kiểm rollback, không success giả. |
| `SIGUSR2` | Đổi PTCM sang PM hoặc khôi phục, kèm me503; kiểm queue404 dọn dữ liệu review. |
| `SIGHUP` / `SIGTTIN` | Limited nhân viên / PTCM, kèm me503; dọn nháp và dữ liệu ngay khi API từ chối. |
| `SIGTTOU` | Khóa/khôi phục người nộp. Harness đồng thời gây me503; ca PTCM quyết định cần phiên đã được xác nhận, không có kiểm me mới xen vào. |
| `SIGUSR1` | Dừng server, đối soát DB và dọn đúng case. |

Chuỗi thông báo TEX trên UI và tổng hợp demo toàn đợt tiếp nối ở DATN-91. Kết quả, nguồn fixture và giới hạn từng tầng tại [evidence TEX](../../scripts/authdb/evidence/tex.md); không nhận harness fault là outage vật lý.

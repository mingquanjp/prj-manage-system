# Swagger UI dev và các contract API

Cách chạy hằng ngày, kịch bản FE và ma trận kiểm chứng: [runbook auth FE–backend](auth-runbook.md). Các harness dưới đây chỉ phục vụ kiểm riêng, không thay `pnpm dev`.

Swagger lấy contract từ các nguồn canonical dưới đây qua [embed.go](embed.go) và [HTTP transport](../../internal/transport/http/swagger.go). Router ứng dụng đầy đủ công bố các nhóm sau; router kiểm riêng chỉ công bố phần đã lắp dependency. Không tạo bản contract viết tay hoặc annotation trong handler.

| Nhóm trên Swagger | Số thao tác | Nguồn canonical |
|---|---|---|
| Xác thực | 5 | [Auth](auth.openapi.json) |
| Tổ chức, tài khoản và hồ sơ | 16 | [OAP](organization-accounts-profile.openapi.json) |
| Đề nghị hồ sơ | 5 | [PCA](profile-change-approval.openapi.json) |
| Thông báo hồ sơ, kỹ năng và công việc | 2 | [PCA](profile-change-approval.openapi.json) |
| Hồ sơ hành chính HR | 3 | [PCA](profile-change-approval.openapi.json) |
| Danh mục kỹ năng | 8 | [MSK](manual-skills.openapi.json) |
| Năng lực và đề nghị kỹ năng | 6 | [MSK](manual-skills.openapi.json) |
| Thiết lập dự án và đặc tả công việc | 13 | [PST](project-setup.openapi.json) |
| Tra cứu, phân công thủ công và bắt đầu dự án | 10 | [MAS](manual-assignment.openapi.json) |
| Thực hiện và nghiệm thu công việc | 13 | [TEX](task-execution.openapi.json) |

Các mục mang mã DATN bên dưới ghi phạm vi và bằng chứng tại thời điểm bàn giao, không phải giới hạn của router hiện tại. Bằng chứng xuyên luồng mới nhất của từng miền được dẫn tại [bản đồ tài liệu](../README.md); spec hiển thị được không chứng minh DB hoặc browser đã được kiểm.

## Mở tài liệu cùng ứng dụng local

Từ `web/`, chạy `pnpm dev`, rồi mở:

- FE: `http://127.0.0.1:5174/`.
- Swagger trên **chính backend Go**: `http://127.0.0.1:8080/docs/` (`/docs` redirect về `/docs/`).

Không cần chạy Swagger harness hoặc thêm terminal backend. Localdev lắp router/DB chung cho các nhóm API trên và tài liệu; limiter auth giữ policy riêng. Để FE và Swagger đều thử mutation được, chỉ command localdev nhận đúng hai Origin `http://127.0.0.1:5174` và `http://127.0.0.1:8080`; vẫn kiểm cookie/CSRF, không CORS/Origin wildcard, không nhận localhost thay127.0.0.1. Cookie theo host, không theo port: FE và Swagger local chia sẻ cùng phiên, đăng xuất ở một nơi ảnh hưởng nơi còn lại; login lại phải lấy CSRF mới.

`cmd/server` bình thường vẫn chỉ chấp nhận `APP_ORIGIN` cấu hình. Chỉ APP_ENV=dev mở docs, production404. Chạy backend production không tự bật ngoại lệ local hoặc Swagger. Cổng8080 bị chiếm thì runner dừng, không kill dự án khác. Cách chạy/dừng/dữ liệu giả tại [web README](../../web/README.md#chạy-fe-auth-thật--datn-19--auth-t18).

## Demo trên DB test riêng

Harness thủ công có build tag riêng `swaggerdemo`, dùng production composition root và fixture PostgreSQL thật. Không đọc dotenv, không fallback DATABASE_URL, không gọi migration/seed ứng dụng hoặc dùng DB case làm môi trường lâu dài. Runner xác minh Docker/cluster test trước khi harness tạo database case và nâng schema trong case.

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration,swaggerdemo ./cmd/server -run '^TestSwaggerDemoServer$' -count=1 -v -timeout=25m
```

Mở `http://127.0.0.1:18080/docs/`. Cổng chỉ bind loopback; nếu đã bị dùng thì dừng thay vì chiếm cổng. Hai tài khoản **giả**:

| Email | Mục đích |
|---|---|
| `quan1652005@gmail.com` | Phiên thường với quyền HR |
| `quan1652005+limited@gmail.com` | ADMIN buộc đổi mật khẩu |

Mật khẩu ban đầu cho cả hai: `12345678`, chốt riêng cho demo local để dễ nhập; chỉ lưu bcrypt hash trong database case. Hai email chỉ là định danh trong dữ liệu demo, không gửi thư hoặc kết nối Gmail. Mỗi lượt dựng lại fixture ban đầu; thay đổi không được giữ lâu dài. Khi thử đổi mật khẩu lần đầu vẫn phải nhập mật khẩu mới đáp ứng policy ít nhất 15 ký tự Unicode/tối đa 72 byte UTF-8, ví dụ `QuanDemo2026Moi!`; không dùng lại `12345678` làm mật khẩu mới.

Harness in PID, tự dừng sau 20 phút. Để dừng sớm và cho cleanup đóng server/pool rồi xóa đúng DB case, chạy `kill -USR1 <PID-đã-in>` từ terminal khác. Không kill -9, không chạy song song bộ integration khác trên cluster này. Dòng PASS của harness chỉ có nghĩa đã đóng/dọn harness, **không chứng minh người dùng đã thử đủ các luồng trên browser**.

## Harness FE auth riêng — DATN-19

**Ứng dụng local chạy liên tục:** từ `web/`, dùng `pnpm dev` để mở cả FE+Go, `pnpm dev:demo` để xem prototype. Runner này backend8080/docs chạy cùng ứng dụng, không dùng Go test và không có timer20phút; Ctrl+C dọn DB giả theo lượt chạy.

**Kiểm harness tạm:** FE dùng proxy `/api` tại `http://127.0.0.1:5174`, backend vẫn bind18080. Chạy cùng lệnh runner phía trên nhưng chọn `-run '^TestFrontendDemoServer$'`; harness đặt APP_ORIGIN chính xác5174, không nới Origin/cookie/CSRF. Không dùng harness Swagger18080 hoặc chạy cả hai cùng lúc. Nếu dùng harness này với FE, dừng localdev rồi chạy Vite riêng với `TASKASSIGN_API_TARGET=http://127.0.0.1:18080 VITE_AUTH_MODE=server`; mặc định proxy ứng dụng hiện là8080. Hướng dẫn FE, mode và cách tự kiểm tại [web README](../../web/README.md#chạy-fe-auth-thật--datn-19--auth-t18). Form đổi mật khẩu FE chưa thuộc DATN-19.

## Thử request

1. Mở POST login → Try it out → nhập email/password test → Execute. Trình duyệt tự nhận cookie HttpOnly từ response; không nhập cookie vào Authorize hoặc copy session secret.
2. GET me → Execute: 200 với principal hiện hành. GET csrf → Execute: 200 và `csrf_token`.
3. Authorize → mục `csrfHeader` → nhập token CSRF → Authorize → Close. Bỏ trống mục `cookieAuth`; cookie do trình duyệt tự gửi. Không thêm tiền tố Bearer.
4. POST logout → Execute: 204. GET me tiếp theo: 401.
5. Với email limited: login trả cờ true và role hiệu lực rỗng. Lấy CSRF mới rồi POST change-password bằng current/new theo policy. Thành công 204, cookie bị xóa. Mật khẩu cũ không login được; đăng nhập lại bằng mật khẩu mới để có phiên thường.

Origin/Cookie do trình duyệt quản lý. Để Swagger không chặn form vì ô Origin required bị trống, bootstrap điền origin hiện tại làm default trên object hiển thị; endpoint OpenAPI canonical vẫn nguyên nội dung nguồn. Đây không phải quyền sửa Origin gửi đi. Bootstrap bỏ hai header này khỏi request do Swagger xây dựng, không giả lập nguồn và không sửa middleware. CSRF phải khớp phiên mới nhất; sau mỗi login lấy token mới và thay giá trị Authorize cũ. Authorization chỉ trong bộ nhớ trang; `persistAuthorization=false`. Response/body có thể còn hiển thị khi trang mở: đóng/reload trang trước chia sẻ máy/ảnh, không chia sẻ credential/token thật. Thử request làm thay đổi dữ liệu thật trong DB đích.

UI tiếng Anh là giao diện gốc của Swagger; hướng dẫn và mô tả nghiệp vụ bằng tiếng Việt. UI không có tài khoản tự cấp, không tự mở quyền nghiệp vụ, không tự fetch spec ngoài. `requestInterceptor` chỉ cho contract local và các operation auth/danh mục đã công bố cùng origin, gồm PATCH/DELETE item hợp lệ; `validatorUrl=null`, `queryConfigEnabled=false`, không Petstore/validator/CDN khi chạy.

## API tra cứu và phân công thủ công — DATN-77

Nhóm MAS tại `/docs/manual-assignment.openapi.json` công bố đúng các dependency đã lắp trong router. Nhóm MAS có 10 operation; tổng API ứng dụng theo bảng hiện hành ở đầu tài liệu. Quyền PM/PTCM được kiểm theo trách nhiệm dự án hiện hành; vai trò Admin/Giám đốc riêng không cấp quyền phân công.

Đọc assignment-context và candidates để lấy dấu dữ liệu nền, gửi nháp tới preview rồi xác nhận tối đa 20 task cùng dự án. Confirm dùng `Idempotency-Key` UUIDv4 chữ thường; lần đầu và replay hợp lệ trả 201. Tra kết quả gửi key trong body tới `assignment-results`; 404 `RESULT_NOT_FOUND` vẫn là chưa rõ kết quả, không chứng minh rollback hoặc cho phép tự đổi key. Preview và lookup cũng cần Origin/CSRF.

PM Start chuyển dự án sang IN_PROGRESS nhưng task vẫn ASSIGNED; GET project dùng đối soát khi mất phản hồi. My-tasks MAS đọc việc chính chủ; các lệnh thực hiện thuộc nhóm TEX bên dưới. Thông báo dùng canonical PCA với các cặp tài nguyên đã bàn giao theo từng feature; read không cấp quyền mở tài nguyên.

[Lệnh kiểm, bằng chứng HTTP/PostgreSQL và giới hạn](../../scripts/authdb/evidence/mas.md#datn-77--mas-t06--mười-api-mas).

## DATN-52 — tám API danh mục kỹ năng

Swagger dev có nhóm **Danh mục kỹ năng** tại `/docs/skill-catalog.openapi.json`, lọc tám operation nhóm kỹ năng/kỹ năng từ canonical MSK khi dependency đã lắp. Mọi phiên thường được GET để chọn; chỉ Giám đốc được POST/PATCH/DELETE. Production không mở nhóm tài liệu này.

Đăng nhập Giám đốc, lấy CSRF từ phiên hiện hành, tạo nhóm rồi tạo kỹ năng thuộc nhóm. Trước PATCH/DELETE, đọc tên và category_id hiện hành để gửi đúng `expected_before`. No-op không sinh audit; stale hoặc còn tham chiếu trả409. Sáu API năng lực/đề nghị kỹ năng được công bố riêng tại nhóm DATN-57 bên dưới. Lệnh, kết quả HTTP/PG và giới hạn ở [runbook DATN-52](../../scripts/authdb/evidence/msk.md#datn-52--msk-t03--api-danh-mục-kỹ-năng).

## DATN-47 — ba API HR hồ sơ hành chính

Khi composition root đã lắp dependency F4, Swagger dev có nhóm **Hồ sơ hành chính HR** từ `/docs/administrative-profile.openapi.json`. Spec được lọc từ [canonical PCA](profile-change-approval.openapi.json), chỉ gồm GET list, GET administrative-profile và PATCH employee. Giữ nguyên các nhóm auth/OAP/đề nghị/thông báo; không mở tài liệu production.

Đăng nhập HR có phiên thường, lấy CSRF, đọc chi tiết trước PATCH và gửi đúng tập trường before/changes. Đổi email thực sự thu hồi mọi phiên target; HR tự đổi email có thể nhận200 rồi request tiếp theo401, cần đăng nhập bằng email mới. No-op không thu hồi phiên. Không nhập credential thật vào evidence hoặc nhận200 khi kết quả commit chưa rõ; GET đối soát trước thao tác mới. Bằng chứng HTTP/PG và giới hạn tại [runbook DATN-47](../../scripts/authdb/evidence/pca.md#datn-47--pca-t11--api-hr-sửa-trực-tiếp-hồ-sơ); nhóm Swagger này chưa phải UI quản lý hồ sơ DATN-48.

## Tài nguyên và CSP

Vendored `swagger-ui-dist` **5.34.1**, Apache-2.0, chỉ bundle JS/CSS cần thiết. [Manifest](../../internal/transport/http/swagger/vendor.json) ghi URL tarball chính thức, integrity SHA-512 của archive và SHA-256 từng file; LICENSE/NOTICE được giữ cạnh assets, không mở directory listing. Archive đã kiểm khớp metadata npm trước khi trích file. Checksum không thay kiểm tra lỗ hổng hoặc chữ ký publisher; chưa nhận một lượt scan vulnerability dependency này là đã chạy.

Không sửa bundle vendor; cập nhật bằng gói version cụ thể từ npm chính thức, xác minh integrity, thay đúng assets + license/notice + manifest, rồi kiểm lại CSP và browser. Không dùng `latest` ở runtime/build hoặc thêm Node/Go dependency cho server. Nhúng spec/assets vào binary tăng kích thước binary, nhưng production không có route docs.

CSP chỉ áp cho docs: `default-src 'none'`, script/style từ self, connect từ self, ảnh self/data, chặn base/form/frame. `style-src-attr 'unsafe-inline'` dành cho style attribute do Swagger/React render; không mở inline script hoặc eval. Header nosniff, frame DENY, Referrer-Policy same-origin và Cache-Control no-store được đặt cho docs. Không thay CSP/headers của frontend/API ngoài đợt này.

## Kiểm tra

```sh
go vet ./...
go test ./... -count=1
go build ./...
node --test scripts/check-swagger.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
```

Go httptest kiểm dev/prod, asset/method allowlist, MIME, security headers, HEAD và spec phục vụ khớp byte nguồn. Node kiểm checksum vendor và bootstrap request policy bằng VM; không phải rendering/browser test. Integration HTTP/DB hồi quy dùng lệnh [DATN-18](../../scripts/authdb/evidence/auth.md#tích-hợp-http-và-postgresql--datn-18--auth-t17). Bằng chứng browser thực và giới hạn mỗi lượt phải ghi riêng, không suy từ static tests.

Lượt triển khai 12/11/2026 đã đạt Go vet/test/build; vet build tag integration/swaggerdemo; 28 kiểm thử Node Swagger/contract/harness; kiểm kê harness và git diff check. Integration HTTP transport + cmd/server với `-race -tags=integration -p 1` đạt trên PostgreSQL test sở hữu. Harness demo đã mở loopback và HEAD `/docs/` trả 200 cùng CSP/security headers; chưa tính là browser proof. Công cụ browser hiện báo local browser use bị tắt trong Work settings nên rendering/CSP, cookie tự gửi và CSRF qua Swagger trên trình duyệt vẫn chờ kiểm; mất mạng thật, proxy FE và scan dependency cũng chưa thực hiện. Review read-only của agent hỗ trợ không phát hiện lỗi actionable sau khi sửa allowlist embed và default Origin.

Tham khảo chính thức: [phân phối Swagger UI](https://swagger.io/docs/open-source-tools/swagger-ui/usage/installation/), [cấu hình](https://swagger.io/docs/open-source-tools/swagger-ui/usage/configuration/), [giới hạn header cookie của browser](https://swagger.io/docs/open-source-tools/swagger-ui/usage/limitations/).


## DATN-26 — 12 API danh mục qua HTTP/PostgreSQL

[OpenAPI OAP](organization-accounts-profile.openapi.json) giữ thiết kế 16 operation.
Runtime hiện nối 12 operation của departments/positions/job-levels: GET/POST
collection, PATCH/DELETE item. Bốn operation tài khoản/hồ sơ chưa triển khai,
không công bố trong Swagger dev. `/docs/openapi.json` giữ contract auth canonical;
`/docs/catalog.openapi.json` là phần paths/components tới được của danh mục,
được lọc từ canonical OAP. Cả hai chỉ phục vụ trong dev.

Cách thử qua backend local `http://127.0.0.1:8080/docs/`:

1. Chạy `pnpm dev` trong `web/` theo runbook hiện hành, dùng DB local test sở hữu.
2. Ở nhóm Xác thực, login bằng tài khoản HR test local và lấy CSRF token.
3. Chọn Danh mục tổ chức, Authorize lại bằng token hiện hành. Cookie vẫn được
   trình duyệt giữ; không nhập Cookie/Origin thủ công. Chuyển nhóm không lưu
   authorization vào storage; token không được giữ thay khi UI được dựng lại.
4. GET collection → POST `{"name":"Phòng ban thử nghiệm"}` → ghi lại id/name.
   POST trả201 và Location; không có GET item riêng trong đợt này.
5. PATCH item với `name` mới và `expected_before_name` đúng tên vừa đọc.
   Dùng tên nền cũ sẽ nhận409 STALE_DATA; trùng tên trong cùng danh mục nhận409
   DUPLICATE_NAME. Rename no-op trả200 nhưng không sinh audit/timestamp giả.
6. DELETE item với JSON `expected_before_name` hiện hành →204 body rỗng.
   Mục còn employee tham chiếu, kể cả inactive, nhận409 CATALOG_IN_USE.
7. Admin-only được GET, không được mutation; HR+Admin cộng quyền từ server.
   Phiên limited bị403 PASSWORD_CHANGE_REQUIRED trên mọi API danh mục.

GET nhận page/page_size/q theo contract, không query lạ/trùng; q tìm literal
không phân biệt hoa/thường, `%`/`_` không là wildcard. Mutation yêu cầu JSON
strict, Origin/CSRF và body thực tối đa8192byte, kể cả request chunked.
Mọi response catalog no-store, không cấp/gia hạn cookie, không CORS wildcard.
Actor lấy từ principal middleware; repository kiểm lại ACTIVE/cờ/role dưới khóa.

Kiểm tự động:

```sh
go vet ./...
go test ./... -count=1
go build ./...
node --test scripts/check-swagger.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
```

Chạy mỗi lượt DB tuần tự qua runner đã xác minh PG18/owner. Bằng chứng, phạm vi
fault injection và kết quả thực chạy ở [runbook PostgreSQL](../../scripts/authdb/evidence/oap.md#datn-26--http-danh-mục-và-swagger-dev).
Swagger httptest/VM không thay browser rendering, cookie hoặc CSP qua browser.
UI danh mục vẫn prototype, chưa nối API; không dùng ticket này nhận OAP-T05 đạt.
Không thêm migration, biến môi trường, dependency hoặc truy cập Neon.


## DATN-28 — API hồ sơ chính chủ

GET `/api/employees/{id}` đã nối qua composition root thật và được thêm vào nhóm
**Tổ chức và hồ sơ** tại backend `/docs/`. URL spec vẫn là
`/docs/catalog.openapi.json` để giữ cơ chế local hiện hữu; khi application có đủ
dependency, spec gồm 12 operation danh mục và 1 operation hồ sơ, lọc từ canonical
OAP cùng components được tham chiếu. Không công bố ba operation tài khoản chưa nối.
Ghi nhận DATN-26 ở trên mô tả phạm vi tại thời điểm bàn giao cũ.

Cách thử: login phiên thường trong nhóm Xác thực, lấy `employee_id` từ response
login hoặc GET `/api/auth/me`, rồi gọi GET hồ sơ với ID đó. Không dùng `user_id`
thay `employee_id`; GET này không cần CSRF và không tạo/gia hạn cookie. Người không
có role đặc biệt vẫn đọc được chính chủ. HR/Admin không có ngoại lệ để đọc ID khác:
ID người khác và ID không tồn tại cùng404. Phiên hạn chế trả403, phiên không hợp lệ
trả401; lỗi DB giữ500/503 theo nguồn.

Response chỉ có 11 trường theo SelfProfile. Phone/address/department/job_level
chưa có giữ JSON null; position bắt buộc. Company email chuẩn hóa khi đọc bằng
helper auth, không UPDATE email legacy. Không có credential, role, CV, lịch sử
đề nghị hoặc audit. Tất cả response no-store; không log PII/body lỗi DB.

Kiểm route/DTO/canonical subset bằng Go httptest; kiểm interceptor Swagger bằng
`scripts/check-swagger.test.mjs`. Các kiểm này không thay browser rendering hoặc
HTTPS production. HTTP + PostgreSQL test và bàn giao OAP-T07 xem
[runbook PostgreSQL](../../scripts/authdb/evidence/oap.md#datn-28--api-hồ-sơ-chính-chủ).
Chưa nối UI hồ sơ; không tự mở thêm quyền đọc toàn bộ hồ sơ hoặc sửa hồ sơ.

## DATN-35 — inventory toàn phạm vi OAP

Trạng thái hiện hành thay các ghi nhận phạm vi cũ DATN-26/28 ở trên: router ứng dụng đã nối đủ16 operation OAP và5 auth. Swagger dev tại backend8080 công bố `/docs/catalog.openapi.json` từ canonical OAP, gồm:

| Collection/path | Method |
|---|---|
| `/api/departments`, `/api/positions`, `/api/job-levels` | GET/POST trên mỗi collection (6 operation) |
| `/api/departments/{id}`, `/api/positions/{id}`, `/api/job-levels/{id}` | PATCH/DELETE trên mỗi item (6 operation) |
| `/api/employees` | POST tạo tài khoản/hồ sơ |
| `/api/employees/next-code` | GET mã dự kiến, không tiêu số |
| `/api/employees/{id}` | GET hồ sơ chính chủ |
| `/api/users` | GET danh sách tài khoản |

Ngày18/11/2026 đối chiếu JSON public từ backend local8080: từng operation OAP/auth khớp canonical, tổng16+5. Test `TestApplicationOAPRouteInventoryMatchesCanonicalSwagger` đối chiếu toàn bộ method/path của Chi router ghép và nội dung paths Swagger với canonical, không chỉ đếm operation. Test không chứng minh runtime SQL/DTO; HTTP+PG suite có bằng chứng riêng tại [runbook DB](../../scripts/authdb/evidence/oap.md#datn-35--ma-trận-bàn-giao-postgresql-oap).

UI danh mục/tài khoản/hồ sơ đã nối server mode; [runbook demo UI](auth-runbook.md#7-datn-35--oap-t13--demo-xuyên-ui-db-và-gmail) là điểm vào báo cáo. Thử POST tạo bằng Swagger cũng có thể gửi Gmail thật theo cấu hình backend, chỉ dùng mailbox được phép; không lặp POST khi mất phản hồi. Swagger vẫn chỉ dev, không mở production docs hoặc CORS.

## DATN-41 — năm API đề nghị hồ sơ

Backend ứng dụng công bố thêm nhóm **Đề nghị hồ sơ** tại `/docs/`; `/docs/profile-change.openapi.json` lọc đúng năm operation đã tích hợp từ [canonical PCA](profile-change-approval.openapi.json), cùng các components tới được. Hai operation thông báo và ba operation HR sửa trực tiếp còn planned, không xuất hiện trong nhóm này. Năm auth và16 OAP giữ nguyên.

Đăng nhập phiên thường rồi lấy CSRF như hướng dẫn trên. Gửi đề nghị cần `Idempotency-Key` UUIDv4 mới, body theo canonical và đúng employee_id chính chủ; approve dùng `{}`, reject dùng `{reason}` và phải là HR hiện hành. Không lấy user_id thay employee_id. Khi mất phản hồi mutation, GET danh sách/chi tiết để đối soát, không tự gửi lại. Body PCA tối đa65536 byte thực đọc; auth/OAP vẫn8192.

Go httptest/HTTP+PostgreSQL test, inventory router và test bootstrap VM đạt ngày23/11/2026; nguồn/lệnh/giới hạn tại [runbook DATN-41](../../scripts/authdb/evidence/pca.md#datn-41--pca-t05--năm-api-đề-nghị-hồ-sơ). Chưa kiểm browser rendering/CSRF qua Swagger cho PCA hoặc nối UI PCA; không dùng spec render thay runtime proof.

## DATN-54 — thông báo hồ sơ và kỹ năng

Nhóm Swagger **Thông báo hồ sơ và kỹ năng** dùng hai API chính chủ hiện có: GET danh sách và POST đánh dấu đã đọc. Canonical PCA giữ sáu loại sự kiện và hai resource tương ứng; không thêm endpoint hoặc quyền xem đề nghị từ thao tác read.

Dữ liệu kỹ năng cần được tạo bởi luồng gửi/duyệt khi các luồng đó được nối. Fixture trong [runbook DATN-54](../../scripts/authdb/evidence/msk.md#datn-54--msk-t05--thông-báo-kỹ-năng) chỉ kiểm đọc/read trên PostgreSQL test, không nhận là luồng gửi/duyệt hoặc UI thông báo đã hoàn thành.

## DATN-57 — sáu API năng lực và đề nghị kỹ năng

Swagger dev có nhóm **Năng lực và đề nghị kỹ năng** tại `/docs/skill-change.openapi.json` khi dependency đã lắp. Sáu operation lấy từ canonical MSK; nhóm danh mục giữ nguyên. Production không mở tài liệu.

Đăng nhập nhân viên, lấy CSRF hiện hành, đọc official theo employee_id của mình và gửi ADD/UPDATE với `Idempotency-Key` UUIDv4 chữ thường. Dùng GET list/detail `scope=self` để đối soát; pending chưa thay official. Giám đốc dùng `scope=review`, đọc version rồi approve/reject với lý do; không tự duyệt. Sau lỗi `COMMIT_OUTCOME_UNKNOWN`, GET đối soát trước thao tác mới, không tự gửi lại.

Lệnh, kết quả HTTP/PostgreSQL và giới hạn tại [runbook DATN-57](../../scripts/authdb/evidence/msk.md#datn-57--msk-t08--sáu-api-năng-lực-và-đề-nghị-kỹ-năng). UI gửi/xét duyệt chưa thuộc đầu ra này.

## DATN-67 — 13 API thiết lập dự án

Swagger dev có nhóm **Thiết lập dự án và đặc tả công việc** tại `/docs/project-setup.openapi.json`, lấy trực tiếp từ [canonical PST](project-setup.openapi.json). Router lắp cả hai service sẽ công bố 13 operation; khi kiểm router lắp riêng, chỉ hiển thị 6 operation dự án hoặc 7 operation nhóm/task tương ứng. Production không mở tài liệu. Các nhóm API hiện hữu được giữ nguyên.

Dùng phiên Giám đốc để tạo dự án/chọn PM, phiên PM để chỉ định PTCM, rồi phiên PTCM để tạo nhóm và task. PM/PTCM là trách nhiệm theo employee ID trong dự án; role Giám đốc riêng không mở cấu trúc. Cookie và CSRF theo cách thử request ở trên. Task tạo ở Chờ phân công; chưa có action Start hoặc phân công.

[Lệnh kiểm, bằng chứng HTTP/PostgreSQL và giới hạn DATN-67](../../scripts/authdb/evidence/pst.md#datn-67--pst-t05--13-api-thiết-lập-dự-án) tách kiểm bootstrap/contract khỏi browser. Chưa có UI dự án server hoặc bộ fixture local riêng để demo PST; hai task UI tiếp nhận phần đó. Không nhận Swagger render hoặc fixture phân công là luồng nghiệp vụ đã đạt.

## DATN-88 — API thực hiện/nghiệm thu và thông báo TEX

Nhóm **Thực hiện và nghiệm thu công việc** tại `/docs/task-execution.openapi.json` lấy từ canonical TEX. Router đầy đủ có thêm 13 thao tác, tổng 81; router lắp từng service chỉ công bố các thao tác tương ứng. Các nhóm API hiện hữu và cấu hình Swagger chỉ dev được giữ nguyên.

Nhân viên đọc bản execution trước Start/Pause/Resume hoặc nộp kết quả. Các lệnh gửi đúng assignment và history đã đọc; submit dùng UUIDv4 chữ thường trong `Idempotency-Key`, lần mới trả 201 và replay trả 200. Khi chưa rõ kết quả nộp, POST `submission-result` nhận key trong body để tra biên nhận; `RESULT_NOT_FOUND` trả 409 và chưa xác nhận rollback. Quyết định PTCM đối soát bằng GET, không tự gửi lại.

Hai API thông báo PCA đọc thêm `TASK_SUBMITTED`, `TASK_CHANGES_REQUESTED`, `TASK_ACCEPTED` với resource `TASK_SUBMISSION`. Đây là quyền đọc/đánh dấu thông báo chính chủ, không cấp quyền mở hoặc quyết định lần nộp. UI điều hướng thông báo TEX thuộc DATN-91.

[Lệnh kiểm, bằng chứng HTTP/PostgreSQL và giới hạn](../../scripts/authdb/evidence/tex.md#datn-88--tex-t06--13-api-và-thông-báo-backend). Swagger và HTTP tests không thay bằng chứng browser của hai UI tiếp nối.

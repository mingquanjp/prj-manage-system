# Bằng chứng MSK — kỹ năng thủ công

[Bản đồ tài liệu](../../../docs/README.md) · [Runner PG hiện hành](../README.md) · [Cách chạy/demo](../../../docs/api/auth-runbook.md)

Các mục dưới giữ snapshot nguồn, lệnh thực chạy, kết quả và giới hạn tại ngày ghi nhận. Đường dẫn worktree, PID, head, số test và câu “chưa triển khai” trong từng mục là thông tin lịch sử; không dùng làm cấu hình mặc định hiện nay. Kiểm tĩnh, fixture, HTTP, PostgreSQL và browser là các tầng bằng chứng khác nhau.

## DATN-61 / MSK-T12 — Ma trận bàn giao kỹ năng

Nguồn kiểm: `main 6ee263b` đã merge PR78, diff DATN-61; Go1.27.4 darwin/arm64, Node24.15.0/pnpm11.19.0, PostgreSQL18 test sở hữu. [Runbook phần11](../../../docs/api/auth-runbook.md#11-datn-61--msk-t12--demo-kỹ-năng-ngày03122026) giữ tài khoản, flow báo cáo, cách chạy/dọn. Ma trận dưới ánh xạ yêu cầu sang test thực; kết quả thực chạy của lượt này ghi riêng, không suy PASS từ tên test hoặc review nguồn.

| Ca | Bằng chứng thực thi / nguồn dùng lại |
|---|---|
| MSK-DB01 | `TestMSKEmptyDownUp`, `TestMSKRequestJSONStateFKAndIndexes`, `TestMSKLegacyNoteExceptionAndNameBoundaries`: schema/FK/index/NULL/state và head7 |
| MSK-DB02 | `TestMSKLegacyPreservesValuesApprovalAndExistingDomains`, `TestMSKPreflightRefusesBeforeDirty`, `TestMSKNameNormalizationParityWithPostgres`: linkage user≠employee, actor import, bảo toàn auth/OAP/PCA và guard legacy |
| MSK-DB03 | `TestMSKDownRefusesEachDataKindBeforeDDL`, `TestMSKDownRefusesUnreviewedDependency`, `TestMSKDDLFailureAndPostPreflightGuard`, `TestMSKDownDDLFailureRollsBack`: down/guard/dirty/rollback DDL, không coi down là backup |
| MSK-DB04 | `TestSkillCatalogCRUDPermissionsAndReferences`, `TestSkillCatalogSnapshotLiteralAndAudit`: CRUD, tên Unicode, literal search/snapshot, audit/no-op và chặn tham chiếu |
| MSK-DB05 | `TestSkillCatalogConcurrentUniqueAndCategoryReference`, `TestSkillChangeRaceActualCatalogDelete`: hai connection/barrier và adapter thật, cả hai thứ tự xóa–submit |
| MSK-DB06 | `TestSkillChangeSubmitReplayAndRead`, `TestSkillChangeLegacyNoteUpdateTerminalReplay`, `TestSkillChangeLegacyPositionSubmitListDetail`, `TestSkillChangeNewSubmissionYearsBoundaries`: ADD/UPDATE, NULL/0, before/no-op, note/vị trí legacy, giới hạn mới0–60 |
| MSK-DB07 | `TestSkillChangeConcurrentKeyAndPending`, `TestSkillChangeReplayCorruptionFailsClosed`, `TestSkillChangeHistoricalYearsReadReplayAndApprove`: cùng key/khác key/pending, fail closed, năm lịch sử qua đọc/replay/approve |
| MSK-DB08 | `TestSkillChangeDecisionConcurrentSingleWinner`, `TestSkillChangeDecisionStaleVersionAndOfficial`, `TestSkillChangeDecisionTargetAndSelfRules`: một người thắng, stale/version/absence, không self, inactive/locked target |
| MSK-DB09 | `TestSkillChangeActorAndRecipientRecheck`, `TestSkillChangeDirectorActorAndRecipientSnapshot`, `TestSkillChangeDecisionActorRecheckAfterLock`, `TestSkillChangeDecisionTargetRecheckAfterLock`, `TestSkillChangeDecisionLinkageRecheckAfterLock`: recheck quyền/cờ/linkage/recipient |
| MSK-DB10 | `TestSkillChangeAtomicFaultsAndCommitOutcomes`, `TestSkillChangeDecisionFaultsAndCommitOutcomes`, `TestSkillChangeDecisionLegacyNoteActualApprove`: nguyên tử request/key/official/terminal/notification, lỗi từng write/commit, raw note; không audit trùng quyết định |
| MSK-DB11 | HTTP+PG catalog application tests, `TestSkillChangeHTTPSixRoutesPersistReplayAndDTO`, `TestSkillChangeHTTPRightsAndCurrentSession`, `TestSkillChangeHTTPStrictBoundaryAndProtection`, `TestSkillChangeHTTPDecisionBoundaryAndTargetRules`, `TestSkillChangeHTTPNoChangesDoesNotWrite`, `TestSkillChangeHTTPFaultAndUnknownCommit`, `TestSkillChangeHTTPDatabaseTimeout`, `TestSkillChangeHTTPYearsLimitKeepsHistoricalBefore`, `TestSkillNotificationApplicationPostgres`; chi tiết từng task bên dưới |
| MSK-DB12 | Browser F1–F3 DATN-61, có writer UI submit/decision thật. Dùng lại ca giới hạn/phiên/legacy đã kiểm DATN-53/58/59/60 đúng tầng và phiên bản; ghi rõ phần kiểm lại và phần kế thừa |

Đối chiếu route:8 danh mục (`GET/POST /api/skill-categories`, `PATCH/DELETE /api/skill-categories/{id}`, tương tự `/api/skills`) và6 năng lực/đề nghị (`GET /api/employees/{id}/skills`, `POST /api/employees/{id}/skill-change-requests`, `GET /api/skill-change-requests`, `GET /api/skill-change-requests/{id}`, `POST .../{id}/approve`, `POST .../{id}/reject`). Hai API thông báo hiện hữu là `GET /api/notifications`, `POST /api/notifications/{id}/read`; chúng nằm trong10 PCA, không cộng thành endpoint mới. Inventory toàn router45 operation nghiệp vụ +health; tests `TestSkillCatalogCompleteRouteInventory`, `TestSkillChangeSwaggerCanonicalSubset`, `TestSkillChangeSwaggerDependencyAndDevGate`, `TestNotificationSwaggerOperationInventory` đối chiếu router/canonical/Swagger dev.

### FR coverage và đầu vào D04

| FR | Mức bàn giao và phần tiếp nối |
|---|---|
| FR-016 | Đạt AC1–2 trong phạm vi quản lý danh mục hiện hành: CRUD/reference/audit và quyền Giám đốc; không trạng thái ACTIVE/INACTIVE danh mục, CRUD không tự công nhận năng lực. Browser lượt này có create/rename/reload/reference, các nhánh CRUD còn lại dùng regression PG và bằng chứng DATN-53 |
| FR-017 | Partial toàn FR: đọc official tách pending, bốn mức và không suy từ năm đã có; tương tác với task/tra cứu/giao việc ở AC2 thuộc D04 chưa kiểm |
| FR-023 | Đạt luồng MANUAL theo AC1 và unique pending hiện hành. Chưa kiểm phối hợp writer CV, schema hiện chỉ nhận MANUAL; không nhận trọn liên thông CV từ unique index |
| FR-024 | Partial: giải trình/căn cứ văn bản ngoài hệ thống; chưa gắn đóng góp task, CV hoặc tệp thật |
| FR-026 | Partial: before/proposed/current, mã/vị trí/ngày, hướng dẫn mức, lịch sử và ý kiến chuyên môn văn bản; chưa có căn cứ task/nộp/nghiệm thu/CV |
| FR-027 | Đạt quyết định MANUAL theo AC1–2: approve/reject có lý do, version/before, no-op submit; không tự duyệt hoặc sửa terminal. NO_CHANGE không phải trạng thái được tạo cho MANUAL; không suy đã kiểm quyết định từ nguồn CV |
| FR-059/060 | Partial theo sự kiện: hồ sơ/kỹ năng, own-list/read, filter/count và GET kiểm quyền đã nối; chưa nhận các sự kiện dự án/task/effort hoặc toàn app |
| FR-025/028 | Chưa nhận toàn bộ: không supplement/withdraw; lịch sử MANUAL hiện có không thay lịch sử CV/REMOVE hoặc mọi nguồn |

D04 nhận các ID danh mục ổn định, liên kết nhân viên–kỹ năng và mức/năm/note chính thức sau approve; pending/rejected không dùng làm đầu vào năng lực. API hiện có phục vụ self/Director theo mục đích, không phải API tra cứu ứng viên PM/PTCM. D04 phải thiết kế projection/quyền riêng, không mở lại PII hồ sơ hành chính hoặc dùng snapshot pending. CV/task/storage, công thức/điểm/hạng không được chốt từ đợt này.

### Lệnh và kết quả lượt DATN-61

Tại gốc source chạy Go vet/test/build; tại `web/` chạy `pnpm check`. Sau guard PG chạy tuần tự đúng bốn package như mục DATN-60 bên dưới; khi kiểm branch này, thay đường dẫn source bằng checkout DATN-61 đang dùng. Bộ kiểm tĩnh gồm năm file bắt buộc và `scripts/check-swagger.test.mjs` (58 tests); năm file bắt buộc riêng là48. Harness browser dùng build tags `integration,profileuidemo`, độc lập suite integration thường. Không copy state/credential runner giữa checkout.

Kết quả thực chạy ngày03/12/2026:

| Phạm vi | Kết quả |
|---|---|
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` đạt; tagged vet/compile harness đạt sau thêm assertion |
| FE/tĩnh | `pnpm check` đạt288 frontend/model +15 harness tests, lint/format/typecheck/build;58 tests contract/harness/Swagger đạt, không skip. Build giữ cảnh báo chunk>500kB |
| PostgreSQL | Bốn package tuần tự PASS: migrations43.433s, repository123.372s, HTTP14.338s, server39.734s. Gồm các ca MSK-DB01–11 trong ma trận và auth/OAP/PCA regression |
| Browser F1–F3 | Browser trong app, UI5175→backend18080/PG18 thật. Tạo nhóm `Demo 03/12`, skill `Go demo 03/12`; reload/search thấy DB. ADD#33 Trung cấp/1.5 được approve; UPDATE#34 Nâng cao/2.0 được approve; UPDATE#35 Chuyên gia/3.0 bị reject, current giữ Nâng cao/2.0. Mỗi lần qua chuông→GET→quyết định→thông báo owner; reload terminal đúng |
| Danh mục và input | Biên60.1 bị UI chặn,1.5 được gửi; A01 pending trùng bị chặn. Skill đang tham chiếu không xóa được; đổi tên sang `Go demo 03/12 chuẩn`, reload giữ liên kết |
| Quyết định/lỗi | Request#7 hai tab cùng phiên: approve tab1 thắng, reject tab2 được tải lại terminal. #6 marker stale giữ PENDING; #10 marker version yêu cầu tải lại. #4 không có action self-decision. #5 inactive chặn approve, reject thành công. Trigger `MSK_UI_DB` làm submit lỗi và khóa gửi lại; #8 `MSK_UI_LOST` approve không báo success, GET đối soát thấy APPROVED |
| Phiên/focus | USR2 bỏ DIRECTOR, HUP limited, mỗi ca me503: thao tác cũ không giữ list/detail/nháp. Đã khôi phục flags. Escape trả focus chuông; logout/Back về login, không khôi phục workspace |
| Đối soát PG/cleanup | Harness PASS369.71s (package369.960s):35 request/35 key,5 pending/5 approved/25 rejected,99 skill notifications;3 profile request/3 key/5 profile notifications.3 audit danh mục/1 browser-created skill; official khớp approved cuối gồm level/years/note/actor/time. Counter1 lost-response,1 stale writer,1 version writer. DB fault không còn row; không nhân terminal notification. Vite dừng,5175/18080 trống |
| Localdev/guard | `TestPrepareHeadLocaldev` PASS0.904s kiểm seed hiện hành; sau đó `TestAuthRepositoryRootRemainsEmpty` PASS0.309s. Check sau browser xác nhận PG18/owner/public_tables=0 |

Giới hạn phép kiểm: hai tab browser dùng cùng Giám đốc; cạnh tranh hai người/connection thật được kiểm ở `TestSkillChangeDecisionConcurrentSingleWinner`, không gọi hai tab là hai người. Stale/version dùng writer fixture, DB fault dùng trigger57014, lost-response đóng socket sau commit thật; không nhận outage vật lý. Không dùng fault stale trên skill tạo mới qua UI. Lượt này chỉ mở panel trộn hồ sơ/kỹ năng; mở thông báo hồ sơ/own-read/read503/filter/page/count dùng lại DATN-60 vì code tương ứng không đổi. Mobile375px dùng lại kết quả DATN-60 và resource tests; viewport override lượt DATN-61 không có hiệu lực (DOM vẫn1280px), không ghi thành PASS375 mới. Không kiểm mọi trình duyệt,HTTPS/Neon/deploy/pentest hoặc log toàn app sạch.

Tự review và hai sub-agent review đã đối chiếu nghiệp vụ/code/convention/bằng chứng; không còn finding chặn. Các góp ý về phạm vi assertion stale và văn phong hướng dẫn được xử lý. Không phát hiện lỗi sản phẩm mới cần mở Bug trong lượt này; các giới hạn trên vẫn giữ nguyên. Chưa commit/push hoặc tự chuyển Jira Done.

Lệnh thực tại source DATN-61 (checkout tái sử dụng giữ tên datn-60):

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration,profileuidemo ./cmd/server
go test -tags=integration,profileuidemo ./cmd/server -run '^$' -count=1
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

FE tại `web/`: `PATH=/Users/quanjp/.nvm/versions/node/v24.15.0/bin:$PATH pnpm check`. Go dùng `GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache`. Tại checkout giữ state runner:

```sh
cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
# Sau suite mới chạy hai terminal browser theo runbook phần11; dừng/dọn xong mới chạy guard:
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./cmd/localdev -run '^TestPrepareHeadLocaldev$' -count=1 -timeout=1m
GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```


## DATN-60 / MSK-T11 — Thông báo kỹ năng và hồ sơ trên UI server

Nguồn: [proposal MSK mục 6.3–6.4/7](../../../docs/proposals/backend-manual-skills.md#63-thông-báo), [canonical notifications PCA](../../../docs/api/profile-change-approval.openapi.json) và [brief UI](../../../web/HISTORY.md#brief-datn-60--msk-t11--thông-báo-kỹ-năng). UI dùng lại panel PCA và API thông báo hiện có; GET chi tiết được phép rồi mới mở/read, không suy quyền từ thông báo hoặc URL. Không gửi Gmail, không polling và không thêm endpoint sản phẩm.

### Chạy và dọn

Chỉ chạy một lượt DB test tại một thời điểm. Runner tại checkout gốc giữ state sở hữu; trước khi chạy, `manage.py check` phải xác nhận PG18, owner đúng và `public_tables=0`. Không dùng DATABASE_URL/.env/Neon thay runner. Hai terminal dùng cùng source DATN-60, Node24/pnpm11 theo lockfile:

```sh
# Terminal 1, tại checkout giữ state runner
cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
SKILL_UI_TEST_PORT=5175 GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration,profileuidemo -p 1 ./cmd/server -run '^TestSkillRequestUIDemoServer$' -count=1 -timeout=55m -v

# Terminal 2, sau khi backend báo ready
cd /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing/web
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5175 --strictPort
```

Mở `http://127.0.0.1:5175/login`, không dùng host localhost cho cùng lượt. Khi nguồn đã merge, thay đường dẫn source bằng checkout main đang dùng; không trộn frontend mới với binary Go cũ. Cổng5174/8080 của localdev không bị thay đổi.

Fixture tổng hợp dùng lại tài khoản/bộ skill ở mục DATN-58/59 bên dưới; mật khẩu chỉ dành cho test là `12345678`. Nhân viên `employee@example.invalid`, Giám đốc `director@example.invalid`, người duyệt thứ hai `director2@example.invalid`, HR `hr@example.invalid`; không dùng tài khoản/mail thật. Harness bổ sung ba đề nghị hồ sơ qua adapter submit/approve/reject thật: profile request1 APPROVED address,2 REJECTED address,3 PENDING fullname. ID lấy lại từ log ready mỗi lượt; cùng số request giữa hai miền không phải cùng tài nguyên.

`SIGALRM` gửi cho PID binary test trong log ready xoay chế độ thông báo:0 bình thường →1 GET list503 →2 read503 trước handler →3 read handler thật trả204 rồi đóng socket →0 bình thường. Hai503 là lỗi dịch vụ do wrapper test tạo, không phải DB vật lý ngừng hoạt động. Mode3 kiểm read đã lưu nhưng browser không nhận response; không tự nhận mọi lỗi mạng đã được kiểm. Wrapper chỉ có trong build tag `integration,profileuidemo`.

Các signal cũ vẫn giữ:USR2 bỏ/khôi phục DIRECTOR và làm me503,HUP bật/tắt limited và me503,QUIT bật/tắt ACTIVE của employee. Khôi phục fault trước chuyển tài khoản. Kết thúc bằng `kill -USR1 <PID-binary-test>`, chờ đối soát skill/profile/notification và cleanup PASS rồi Ctrl+C Vite. Chạy lại `manage.py check`; không kill9 hoặc xóa DB bằng tay để thay cleanup.

### Kịch bản kiểm

1. Nhân viên vào `/skills`, gửi đề nghị mới bằng form thật. Official vẫn giữ nguyên; ghi request_id vừa tạo.
2. Logout/login Giám đốc, mở chuông. Kiểm chỉ mở/filter/page không giảm unread; chọn thông báo gửi mở `/skill-reviews?request_id=<id>`. GET có quyền thành công mới read và đóng panel.
3. Nhập lý do rồi chấp thuận. Logout/login nhân viên, mở thông báo kết quả; chi tiết terminal, official và lịch sử khớp. Reload và mở lại đúng URL phải tải dữ liệu hiện hành. Lặp nhánh từ chối bằng đề nghị khác, official giữ nguyên.
4. Kiểm trang trộn hồ sơ/kỹ năng, all/unread, trang2 và count; thông báo hồ sơ vẫn mở HR/profile đúng quyền. Nút đánh dấu đã đọc không mở request hoặc thực hiện quyết định.
5. Kiểm notification gửi cũ sau mất DIRECTOR; không mở nội dung ngoài quyền. Khi phiên thường còn hợp lệ, own-read vẫn độc lập quyền request. Me503 không giữ workspace đặc quyền; đổi user/logout/Back bỏ phản hồi cũ.
6. Dùng từng mode SIGALRM để kiểm list503/read503/lost-read; lỗi hiển thị đúng, GET đối soát và retry read chỉ do người dùng, không gửi lại submit/decision. Escape/nút đóng trả focus về chuông; bấm ngoài đóng panel; mở tài nguyên chuyển focus tới chi tiết; kiểm375px.

### Kiểm tự động và bằng chứng

Nguồn kiểm: `main a9c20c0` sau PR #75/#77 và diff DATN-60, ngày02/12/2026. Tests adapter/resource dùng HTTP giả chứng minh logic frontend; fixture dựng sẵn không thay chuỗi browser với writer submit/decision thật. Frontend kiểm bằng Node24.15.0/pnpm11.19.0; PostgreSQL18 test sở hữu, `public_tables=0` trước lượt.

| Phạm vi | Kết quả đã chạy |
|---|---|
| Frontend | `pnpm check` đạt288 tests frontend/model,15 harness tests; lint/format/typecheck/build đạt. Build vẫn cảnh báo chunk hơn500kB, không tăng ngưỡng hoặc đổi dependency. |
| Contract/harness | Bộ48 tests MSK/PCA/OAP/auth/harness đạt; kiểm kê555 nguồn và `git diff --check` đạt. |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` đạt; tagged vet và compile-only harness đạt. |
| Regression PostgreSQL | Sau bản sửa mapper cancellation, bốn package chạy tuần tự đạt: migrations26.034s, repository78.372s, HTTP11.342s, server34.848s; gồm auth/OAP/PCA/MSK. |
| Guard cuối | `manage.py check` xác nhận PG18/owner đúng và `public_tables=0`; `TestAuthRepositoryRootRemainsEmpty` PASS0.270s sau toàn bộ suite. Không còn DB case test bỏ lại. |
| Browser + PostgreSQL | Chrome kiểm submit ADD#33 và Giám đốc mở thông báo/chấp thuận; browser trong app kiểm phần còn lại trên cùng DB case để tránh cửa sổ Chrome bị ngắt. Owner mở thông báo#33, thấy terminal/official2.5; reload giữ kết quả. Gửi UPDATE#34 qua form với proposed3.0/before2.5, Giám đốc mở thông báo/từ chối, owner nhận kết quả với official2.5 giữ nguyên. |
| Mixed và read | Owner thấy hồ sơ/kỹ năng cùng trang; profile#2 mở `/profile?request_id=2`, HR mở profile#3 tại `/personnel/profile-requests/3`. Mở/filter/page2 không tự read; read thành công lấy count mới. Khi mất DIRECTOR, own-read vẫn thành công nhưng mở request cũ bị403. |
| Lỗi và phiên | List503 không giả rỗng; read503 báo chưa rõ và chỉ thử lại thủ công. Hai read mất phản hồi sau204: GET đối soát thấy đã đọc/count giảm; lỗi sau điều hướng còn thông báo ở header khi đóng chi tiết. Mất DIRECTOR/limited rồi me503 dọn workspace, không mở request/read tự động. Logout/Back không khôi phục workspace cũ. |
| Focus/mobile | Escape và nút đóng trả focus về chuông; bấm ngoài đóng panel. HR detail nhận focus heading sau mở. Viewport đặt375×812, panel328×560 nằm trong viewport, không tràn ngang; đã trả viewport mặc định. |
| Harness và dọn | `TestSkillRequestUIDemoServer` PASS875.83s, package876.115s. Đối soát34 skill requests/34 keys,8 PENDING/2 APPROVED/24 REJECTED,93 skill notifications;3 profile requests/3 keys/5 profile notifications. Recipient, actor và terminal-notification duy nhất đạt. Fault counters đúng1 list503,1 read503,2 lost-read204; không có lượt tự gửi lại từ UI. Vite đã dừng sau cleanup. |
| Review | Tự review và sub-agent review nghiệp vụ/quyền/code/comment. Đã sửa foreground kiểm quyền bị me nền busy chặn và thêm regression dùng AuthSession thật; GET nền cũ không khôi phục principal. Kiểm read chờ CSRF bị hủy trước POST; giữ guard busy khi mutation. |

Giới hạn: hai503 là wrapper dịch vụ, không phải DB vật lý outage; lỗi GET tài nguyên401/403/404/503 và phản hồi cũ được kiểm adapter/opener, browser kiểm trực tiếp403/limited và GET danh sách503. Chưa kiểm mọi timing của phiên bằng browser hoặc mọi trình duyệt/thiết bị; bộ regression dùng promise điều khiển cho các timing này. Không kiểm HTTPS/Neon/deploy hoặc toàn FR-059/060.

### Phân loại request bị hủy

Mapper thông báo, đề nghị hồ sơ và hồ sơ chính chủ dùng chung `abortCanceledRequest` với auth/MSK. Chỉ khi context HTTP bị hủy và lỗi là `context.Canceled` thuần (có thể được bọc), server ghi DEBUG `REQUEST_CANCELED` rồi ngắt response; không ghi JSON500/503 hoặc để net/http trả200 rỗng. Lỗi DB, timeout và lỗi ghép vẫn ghi ERROR; kết quả commit chưa rõ giữ status/thông báo đối soát riêng của từng contract, không tự retry.

PCA không còn dùng mọi `context.Canceled` làm dấu hiệu dịch vụ mất kết nối: hủy nội bộ khi request còn sống và lỗi persistence ghép với canceled trả500 thay503; timeout vẫn503. Đây là phân loại lỗi kỹ thuật, không đổi transaction hay quyết định nghiệp vụ.

`TestRequestCancellationErrorMapping` kiểm sáu mapper, status/code/log/header/redaction và lỗi ghép/commit chưa rõ. `TestCanceledRequestAbortsThroughRouter` kiểm năm đường HTTP qua listener loopback và middleware, xác nhận connection ngắt thay vì response200. Hai test và các test mapping notification/PCA/self hiện có đạt. Dịch vụ trong router test là stub; kiểm này không thay bằng chứng transaction PostgreSQL. Sub-agent review lại bản sửa không thấy finding chặn. Lượt browser trước bản sửa không được gọi lại là “log sạch”, vì chưa truy ngược từng request_id hoặc chạy lại browser cho thay đổi log này.

Sau bản sửa log, chạy lại Go vet/unit/build,48 tests contract, harness555 nguồn và diff check đều đạt; kết quả PG/guard ở bảng trên là lượt chạy lại sau sửa. Không sửa frontend hoặc chạy lại browser trong lượt bổ sung này.

Các lệnh ở gốc source DATN-60:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration,profileuidemo ./cmd/server
go test -tags=integration,profileuidemo ./cmd/server -run '^$' -count=1
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Tại `web/`: `pnpm check`. Khi chạy Go, dùng GOCACHE ở lệnh dựng harness nếu cần. Compile-only có `-run '^$'` không phải bằng chứng PostgreSQL. Lệnh regression PG và guard cuối đã chạy tại checkout giữ state runner, sau khi harness dừng và cleanup đạt:

```sh
cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-60-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```


## DATN-58/59 / MSK-T09–10 — Browser UI kỹ năng trên PostgreSQL test

Nguồn: [proposal MSK mục 6–7](../../../docs/proposals/backend-manual-skills.md#6-contract-hành-vi), [canonical MSK](../../../docs/api/manual-skills.openapi.json) và [harness opt-in](../../../cmd/server/skill_request_ui_demo_test.go). Harness dùng composition root/API/service/adapter PostgreSQL thật, không gửi Gmail. Đây là cách kiểm riêng; `pnpm dev` không bật marker hoặc signal fault này.

### Chạy hai terminal

Chỉ chạy một lượt DB/browser tại một thời điểm. Docker phải sẵn sàng; runner tại checkout gốc giữ state test sở hữu. `manage.py check` phải xác nhận PG18, DB/user/owner/system-ID đúng và DB gốc có `public_tables=0`; dừng khi guard từ chối, không thay URL bằng DATABASE_URL/Neon hoặc đọc/in credential trong state. Harness tự tạo/migrate/seed một DB case và tự dọn sau khi kết thúc.

Lệnh tái hiện cấu hình lượt ngày 30/11/2026: backend và FE dùng bản ghép có cả `/skills` và `/skill-reviews`. Source Go của bản ghép và hai worktree khớp nhau. Port 5175 được chọn vì `pnpm dev` của người dùng đang giữ 5174/8080; giữ nguyên các process đó.

```sh
# Terminal 1: checkout giữ state runner
cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
SKILL_UI_TEST_PORT=5175 GOCACHE=/private/tmp/ai-staffing-DATN-58-harness-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-58-59-ui-check/ai-staffing test -tags=integration,profileuidemo ./cmd/server -run '^TestSkillRequestUIDemoServer$' -count=1 -timeout=55m -v

# Terminal 2: FE bản ghép, sau khi terminal 1 báo ready
cd /Users/quanjp/.codex/worktrees/datn-58-59-ui-check/ai-staffing/web
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5175 --strictPort
```

Mở `http://127.0.0.1:5175/login`. Bản riêng DATN-58 chỉ có self UI, bản riêng DATN-59 chỉ có review UI; dùng bản ghép để kiểm xuyên hai vai. Dependency FE dùng pnpm/lockfile theo [web README](../../../web/README.md), không thêm package để chạy harness.

Sau khi cả hai UI và harness đã có trong cùng checkout `main`, chạy tại checkout đó với cặp lệnh sau. Mặc định là FE5174 → backend18080, Origin chính xác `http://127.0.0.1:5174`; không dùng backend8080 cho lượt này.

```sh
# Terminal 1: gốc checkout main đang giữ state runner
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-58-harness-go-cache python3 scripts/authdb/manage.py run -- go test -tags=integration,profileuidemo ./cmd/server -run '^TestSkillRequestUIDemoServer$' -count=1 -timeout=55m -v

# Terminal 2: web/ của cùng checkout main
cd web
VITE_AUTH_MODE=server TASKASSIGN_API_TARGET=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 5174 --strictPort
```

Nếu cần 5175, đặt `SKILL_UI_TEST_PORT=5175` cho terminal 1 và đổi `--port 5175` ở terminal 2 cùng lúc. Harness chỉ hỗ trợ hai Origin cố định này; cấu hình production không đổi.

### Fixture để kiểm bằng tay

Mọi tài khoản dưới đây là dữ liệu tổng hợp, dùng mật khẩu `12345678`. ID luôn lấy lại từ dòng ready của lượt đang chạy; bảng này mô tả DB case mới chưa có thao tác browser.

| Email | user_id / employee_id | Mục đích |
|---|---|---|
| `employee@example.invalid` | 101 / 1001 | Official, gửi đề nghị và lịch sử self |
| `director@example.invalid` | 102 / 1002 | Duyệt và kiểm không tự duyệt |
| `director2@example.invalid` | 103 / 1003 | Người duyệt thứ hai, cạnh tranh hai tab |
| `hr@example.invalid` | 104 / 1004 | HR không có quyền review kỹ năng |
| `admin@example.invalid` | 105 / 1005 | Admin không có quyền review kỹ năng |
| `limited@example.invalid` | 106 / 1006 | Bắt buộc đổi mật khẩu |
| `inactive@example.invalid` | 107 / 1007 | Target ngừng hoạt động sau khi gửi; không dùng để login |

Danh mục có 125 kỹ năng. Self có 23 official và 30 đề nghị trong lịch sử để kiểm nhiều trang. Skill1 là BASIC/năm NULL, skill2 là BASIC/`0.0`. Skill122 `Y99 - Chọn kỹ năng ngoài trang 100` chưa có official, dùng kiểm picker tải đủ danh mục. Skill125 `Z99 - Ghi chú nguyên bản cuối trang` có note hơn 2000 code point và padding Unicode; chỉ đổi mức/năm phải giữ nguyên raw note. Official ban đầu là fixture SQL được ghi rõ trong test; request và quyết định lịch sử đều đi qua service/repository thật.

| request_id | skill_id | Target và trạng thái ban đầu |
|---|---|---|
| 1 | 1 | Employee, PENDING UPDATE |
| 2 | 23 | Employee, APPROVED |
| 3 | 24 | Employee, REJECTED |
| 4 | 25 | Director tự gửi, PENDING; Director không được tự quyết định |
| 5 | 26 | Target1007 INACTIVE, PENDING; approve bị chặn, reject vẫn được |
| 6 | 27 | Employee, PENDING; đối chiếu stale |
| 7 | 28 | Employee, PENDING; cạnh tranh quyết định hai tab |
| 8 | 29 | Employee, PENDING; mất phản hồi quyết định |
| 9 | 30 | Employee, PENDING; lỗi ghi PG |
| 10 | 31 | Employee, PENDING; version cũ |

Mở self tại `/skills` và review tại `/skill-reviews`; thêm `?request_id=7` để mở request tương ứng theo quyền hiện hành. Request11–32 là lịch sử REJECTED tổng hợp để kiểm phân trang.

### Fault và signal trong harness

Nhập đúng nguyên văn marker vào **Giải trình** khi employee1001 gửi, hoặc **Lý do** khi Director quyết định. Dùng kỹ năng/request mới còn phù hợp với ca kiểm; marker không thay validation/quyền/idempotency của API.

| Marker | Tác động thật trong test |
|---|---|
| `MSK_UI_DB` | Trigger khi ghi request phát PG SQLSTATE57014; transaction phải rollback và API trả503. |
| `MSK_UI_LOST` | Handler chạy thật; chỉ sau201/200 mới đóng socket. Browser phải khóa gửi lại và dùng GET đối soát. |
| `MSK_UI_STALE` | Writer fixture đổi official ngay trước handler để kiểm STALE_DATA; không phải API sửa official của sản phẩm. Reject vẫn không đòi before khớp. |
| `MSK_UI_VERSION` | Chỉ cho quyết định: writer tăng version của request PENDING trước handler để kiểm STALE_REQUEST; không giả có API bổ sung pending. |

Lấy PID của binary test từ dòng `Skill request UI ready`, không dùng PID của Vite, `go test` hoặc runner Python. Gửi signal bằng `kill -USR2 <PID>`, thay `<PID>` bằng PID vừa đọc:

- `SIGUSR2`: bỏ/khôi phục DIRECTOR của user102; khi mất quyền, `/api/auth/me` trả503 để kiểm UI xóa dữ liệu đặc quyền ngay sau403.
- `SIGHUP`: bật/tắt `must_change_password` của user102; khi limited, `/api/auth/me` cũng trả503. Gửi lại cùng signal để phục hồi trước ca tiếp theo.
- `SIGQUIT`: bật/tắt ACTIVE của employee1001 để kiểm401 và dọn dữ liệu theo phiên. Target1007 vẫn INACTIVE riêng, không bị signal này đổi.
- `SIGUSR1`: kết thúc lượt. Chờ test đối soát actor/request/notification/idempotency rồi cleanup DB case và báo PASS; sau đó Ctrl+C Vite, chạy lại `manage.py check` tại checkout giữ state. Không dùng kill9 hoặc dọn DB/container/volume bằng tay để thay cleanup.

Hạn tự dừng của harness là50phút. Signal quyền/limited tác động `/api/auth/me` toàn harness; khôi phục chúng trước khi chuyển tài khoản. Sau mỗi lượt, fixture bị dọn; không coi dữ liệu đó là dữ liệu ứng dụng hằng ngày.

### Kết quả kiểm và phạm vi bàn giao — 30/11/2026

Source kiểm từ `main edfb47d` (PR #74), macOS arm64, Go1.27.4, Node24.15.0/pnpm11.19.0 và PostgreSQL18 test sở hữu. Browser dùng Chrome qua extension trên FE5175 → backend18080; toàn bộ dữ liệu là fixture tổng hợp. Không dùng HTTP giả để xác nhận lưu DB.

| Phạm vi | Kết quả thực chạy |
|---|---|
| FE bản ghép | `pnpm check` đạt280 tests FE/model và15 harness tests; lint/format/typecheck/build đạt. Build còn cảnh báo chunk hơn500kB. |
| FE từng ticket | DATN-58 đạt265 tests FE/model; DATN-59 đạt259; mỗi bản đạt15 harness tests và các cổng FE. Source dùng chung và các file feature được đối chiếu khớp bản ghép. |
| Contract/harness | Bộ48 tests MSK/PCA/OAP/auth/harness, `node scripts/check-harness.mjs` (555 nguồn) và `git diff --check` đạt. |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` đạt; tagged vet và compile harness đạt. Compile `-run '^$'` không thay kiểm PG/browser. |
| Regression PostgreSQL | Bốn package đạt tuần tự: migrations31.702s / repository101.946s / HTTP11.261s / server35.041s; gồm auth/OAP/PCA/MSK. |
| Review | Tự review và hai reviewer độc lập kiểm self/shared API, review/navigation, nghiệp vụ và convention. Finding focus picker→form, cảnh báo version bị GET chồng xóa và trạng thái GET khi mở lại cùng ID đã sửa, có regression; focus/version được kiểm lại browser. README lặp brief được thay bằng brief đúng58/59. Không còn finding P1/P2 từ review nguồn ở mốc bàn giao. |

Lệnh Go tại gốc source kiểm (dùng `GOCACHE=/private/tmp/ai-staffing-DATN-58-harness-go-cache`):

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration,profileuidemo ./cmd/server
go test -tags=integration,profileuidemo ./cmd/server -run '^$' -count=1
```

Lệnh regression PG đã chạy tại checkout gốc giữ state runner, sau khi lượt browser trước đã dừng. Không chạy suite DB đồng thời với harness:

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-58-harness-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-58-59-ui-check/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Tại `web/` chạy `pnpm check`. Kiểm tĩnh tại gốc:

```sh
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

#### Giới hạn số năm và rà validation

Theo chốt30/11, đề nghị mới nhận0–60 năm, tối đa một chữ số thập phân; NULL khác0, không làm tròn hoặc ép về trần. Form server và prototype dùng cùng giới hạn. Snapshot before, dữ liệu đọc, request đã lưu và replay key hợp lệ vẫn giữ miền lịch sử; không chạy migration hoặc cập nhật dữ liệu cũ. Backend kiểm trần sau tra key và trước ghi mới, giữ hash/replay24h, quyền và transaction hiện hành.

Rà thêm tên nhóm/kỹ năng (trim Unicode1–100, nhóm bắt buộc, unique), bốn mức, giải trình/lý do bắt buộc1–2000, note/minh chứng/ý kiến tùy chọn và ngoại lệ raw note cũ. Không thêm ngưỡng độ dài để tự xác nhận chất lượng căn cứ, bắt buộc URL/task hoặc suy mức từ năm; phần đánh giá thuộc người duyệt. Workflow, proposal, SQL plan và canonical được đồng bộ; miền schema lịch sử không phải trần nhập mới.

Các regression mới: `TestNewSubmissionYearsBoundsAndHistoricalBefore`, `TestSkillChangeNewSubmissionYearsBoundaries`, `TestSkillChangeHistoricalYearsReadReplayAndApprove`, `TestSkillChangeHTTPYearsLimitKeepsHistoricalBefore`. PostgreSQL thật chứng minh mới60→60.0,60.1/61/999.9 bị chặn không ghi, before/current999.9 giữ nguyên, key cũ replay trước/sau approve và điều chỉnh mới từ before cũ xuống60. FE kiểm giới hạn và parser đọc lịch sử, prototype kiểm submit mới/approve cũ; focused17 tests đạt sau sửa thông báo lỗi prototype.

Go vet/unit/build, bộ48 contract tests, harness/diff và các cổng FE/PG trong bảng trên đạt sau sửa. Cleanup guard `TestAuthRepositoryRootRemainsEmpty` đạt0.545s sau regression. Tự review và review độc lập không còn finding mới; điểm thông báo lỗi prototype nêu trần lưu trữ đã sửa/kiểm lại. Chưa kiểm lại browser sau đổi vị trí rubric/câu chữ và trần60; ma trận browser bên dưới thuộc lượt trước các điều chỉnh này. Lệnh tái hiện dùng source hiện tại của cùng worktree, cần khởi động lại backend để nạp Go mới.

#### Ma trận browser + PostgreSQL

Các ca dưới đây được quan sát trực tiếp qua UI; kết quả PG cuối lượt kiểm actor/recipient/terminal/idempotency riêng. Số unit tests không được cộng thành số luồng E2E.

| Ca | Kết quả quan sát |
|---|---|
| Official và lookup ngoài trang | Official có hơn20 mục; NULL hiển thị “Chưa cung cấp”, `0.0` giữ riêng. Picker đọc125 kỹ năng; khi official đang trang1 vẫn chọn được skill125 ở cuối danh mục và dựng đúng before. Skill122 ngoài100 mục đầu được đọc là chưa có official. |
| ADD, UPDATE và reload | ADD skill122 tạo request33 PENDING. UPDATE skill125 tạo request35 với before nămNULL/proposed`0.0`; reload deep link khôi phục PENDING, current vẫnNULL trước quyết định. |
| Năm và note legacy | Nhập1.25 bị chặn, focus thông báo lỗi; nhập0 gửi chuỗi`0.0`. Note2005 code point gồm padding Unicode giữ nguyên khi chỉ đổi năm, qua before/proposed/current sau approve và reload. |
| Pending trùng và stale submit | Gửi tiếp skill122 bị báo đang có đề nghị chờ, không báo success. UPDATE skill2 dùng markerSTALE bị chặn và yêu cầu đọc lại nền. Không tự đổi key/gửi lại. |
| Mất phản hồi submit | Skill32 markerLOST đóng socket sau commit thật; form khóa gửi lại và hướng dẫn GET đối soát. Tải lịch sử thủ công tìm thấy request34 PENDING. |
| Self history/deep link | FilterREJECTED, trang2 hiện23 đề nghị tổng; mở request3, reload đọc đúng lý do/người xử lý. Đóng giữ filter/page trên URL; phân trang official độc lập. |
| Approve/reject và dữ liệu hiện hành | Request35 được approve có reason/opinion ghi nguồn; terminal/current`0.0` và raw note giữ nguyên sau reload. Request5 targetINACTIVE bị chặn approve nhưng reject thành công. Request6 markerSTALE bị chặn approve; reject giữ nền fixture mới sau reload. |
| Không tự duyệt | Request4 do Director gửi không có action approve/reject; không mở quyền từ deep link. |
| Version và hai tab | Request10 markerVERSION giữ cảnh báo sau GET mới. Request7 được tab1 approve; tab2 giữ snapshot cũ thử reject, nhận conflict và tải terminalAPPROVED, không đổi lý do/người xử lý của tab1. |
| Lỗi PG và mất phản hồi decision | Request9 markerDB báo chưa rõ, không báo thành công; GET thủ công vẫnPENDING/chưa có official. Request8 markerLOST khóa action; GET đối soát raAPPROVED/current. Không tự replay. |
| Review filter/page/history | Hàng chờ mặc địnhPENDING; lọc mọi trạng thái+employee1001+skill28 chỉ ra request7. Đóng detail giữ bộ lọc; mở lịch sử cùng người/kỹ năng đọc được terminal. Hàng chờ mọi trạng thái page_size10 chuyển trang2 với tổng34 lúc kiểm. |
| Mất DIRECTOR/limited + me503 | Đang có nháp, signal bỏDIRECTOR hoặc bậtlimited rồi confirm: list/detail/draft bị xóa, chỉ còn màn chưa thể xác nhận phiên; me503 không khôi phục quyền/dữ liệu. Sau phục hồi, form mới trống. |
| Role và phiên | Admin-only/HR mở review bị từ chối, không có menu; HR vẫn landing tổ chức. Limited DIRECTOR+ADMIN vào cả hai URL vẫn cổng đổi mật khẩu, không đổi credential. Admin mở self request33 không đọc được nội dung employee. Thu hồi phiên employee khi có nháp rồi submit vềlogin; Back không khôi phục dữ liệu. Logout Director/employee và Back vẫnlogin. |
| Focus/nháp/mobile | Picker→form focus vào mức, Tab ở trong dialog; form→detail sau submit focus trong detail. Đóng review từ nút mở trả focus đúng `Xem #10`. Escape mở xác nhận bỏ nháp; tiếp tục giữ nội dung và bỏ nháp không quyết định. Chuyển tab cùng phiên giữ nháp self. Viewport375×812: document375, form/dialog343; không tràn trang, đã reset viewport sau kiểm. |

#### Đối soát và cleanup

Lượt browser cuối chạy source bản ghép, kết thúc graceful bằng `SIGUSR1`: `TestSkillRequestUIDemoServer` PASS865.125s. Đối soát35requests (6PENDING/4APPROVED/25REJECTED),98notifications và35keys; actor/recipient đúng fixture, notification terminal duy nhất và không có ghi dở của faultDB. Bộ đếm fault:2lostResponses,2staleWrites,1versionWrites. Counter chỉ xác nhận fault đã chạy, không thay quan sát UI trong bảng.

Một DB case từ lượt bị gián đoạn trước đó làm guard cleanup ban đầu không đạt. Quân cho phép dọn đúng case; owner test và0connection được xác minh lại trước khi xóa, không FORCE hoặc đụng DB khác. Sau lượt browser cuối, `manage.py check` xác nhận PG18 đúng owner/system-ID và DB gốc0bảng; cleanup guard đạt0.972s, không còn DB case bỏ lại:

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-58-harness-go-cache python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-58-59-ui-check/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=30s
```

Vite5175 và harness18080 đã dừng; giữ nguyên các process/localdev5174/8080 có sẵn của người dùng.

#### Giới hạn và đầu ra tiếp nhận

DATN-58/59 bàn giao self F2 và Director F3 trong phạm vi văn bản, không tự chuyển Jira Done; hoàn tất workflow sau merge/bàn giao. DATN-60/T11 tiếp nhận map type/resource kỹ năng trên khung thông báo: chuông hiện báo chưa tải được thông báo kỹ năng trong lượt này; không nhận notifications UI đã đạt từ35/98 row fixture. Log lượt kiểm vẫn có lỗi từ vùng thông báo chưa nối và GET hồ sơ bị hủy; không nhận toàn ứng dụng “log sạch”.

Bảo vệ Unicode, body byte, response cũ/abort và mọi tổ hợp lỗi được kiểm bổ sung ở adapter/resource tests và HTTP/PG DATN-57; không gọi toàn bộ boundary này là đã thao tác browser. Viewport giả lập không thay thiết bị vật lý. FaultDB là trigger có kiểm soát; lost-response là đóng socket sau commit, không đại diện mọi outage/mạng. Chưa kiểm Neon/HTTPS/deploy/pentest, CV/task/tệp, bổ sung/rút pending hoặc mọi tổ hợp vai/trình duyệt. FR-024/026 vẫn Partial đúng phần văn bản; không nhận toàn bộ FR từ hai UI này.


## DATN-52 / MSK-T03 — API danh mục kỹ năng

Nguồn: [MSK mục 5–6.2](../../../docs/proposals/backend-manual-skills.md), [canonical MSK](../../../docs/api/manual-skills.openapi.json), [SQL/test plan mục 3/5/7](../../../docs/proposals/backend-manual-skills-sql-plan.md). Tám API nhóm kỹ năng/kỹ năng cho mọi phiên thường đọc, chỉ Giám đốc ghi; mutation kiểm lại quyền dưới khóa và ghi audit cùng transaction. Không thêm migration hoặc dependency.

### Chạy lại

Bản kiểm từ main `c72d3bd` sau PR #68; ngày 28/11/2026, macOS arm64, Go 1.27.4, Node 24.15.0, PostgreSQL 18. Chạy runner tại checkout giữ state test sở hữu; thay đường dẫn worktree khi chạy lại. Các suite PG chạy lần lượt.

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-52-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-52 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestSkillCatalog' -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-52-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-52 test -tags=integration -p 1 ./cmd/server -run '^TestSkillCatalogApplication' -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-52-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-52 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Tại gốc worktree, các lệnh Go dùng `GOCACHE=/private/tmp/ai-staffing-DATN-52-go-cache`:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration ./internal/repository/postgres ./internal/transport/http ./cmd/server
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

### Ma trận kiểm

| Ca | Bằng chứng thực chạy |
|---|---|
| MSK-DB04: CRUD, quyền hiện hành, tên Unicode100/101, raw before, no-op, FK request terminal/official inactive độc lập | `TestSkillCatalogCRUDPermissionsAndReferences` và `TestSkillCatalogApplicationPostgresCRUDAndRoles` |
| Tìm literal `%`/`_`, lọc nhóm, name/id order, count/items cùng snapshot và page rỗng | `TestSkillCatalogSnapshotLiteralAndAudit`; connection khác ghi xen giữa count/items |
| MSK-DB05 phần danh mục: unique race và xóa nhóm–tạo kỹ năng, hai thứ tự | `TestSkillCatalogConcurrentUniqueAndCategoryReference`: hai adapter thật, hai actor/connection và barrier; kiểm không orphan |
| Quyền/cờ/trạng thái đổi trong lúc chờ khóa; skill chuyển nhóm sau snapshot | `TestSkillCatalogActorChangeAndCategoryMoveStale`; không ghi theo before cũ |
| Audit đúng actor/entity/before-after; lỗi CREATE/UPDATE/DELETE, audit bỏ qua và commit trì hoãn | `TestSkillCatalogCRUDPermissionsAndReferences`, `TestSkillCatalogSnapshotLiteralAndAudit`, `TestSkillCatalogApplicationAuditFailure`; đối soát dữ liệu PG sau lỗi |
| Commit xác nhận rollback khác mất phản hồi | Unit `TestSkillCatalogCommitClassification` và PG fault trong `TestSkillCatalogSnapshotLiteralAndAudit`; commit thật rồi wrapper làm mất phản hồi không là mọi sự cố mạng |
| MSK-DB11 phần tám API: strict JSON/UTF-8/duplicate key, query, quyền, Origin/CSRF, DTO/no-store/no-cookie, body8192/8193 không Content-Length | `TestSkillCatalogHTTPStrictBody`, `TestSkillCatalogHTTPRolesQueriesAndErrors`, `TestSkillCatalogApplicationChunkedBodiesAndSecurity` |
| DB500/timeout503, hoạt động lại sau nhả khóa | `TestSkillCatalogApplicationDatabaseFailures` qua production composition và PostgreSQL thật |
| Router/Swagger | `TestSkillCatalogCompleteRouteInventory` kiểm40 operation gồm các route cũ và health; `TestSkillCatalogSwaggerCanonicalSubset`, `TestSkillCatalogSwaggerDependencyAndDevGate` cùng Node Swagger tests |

Focused PG đạt: repository 1.654s; HTTP/server 12.430s. Regression bốn package đạt lần lượt migrations 24.716s / repository 73.188s / HTTP 11.766s / server 42.897s; gồm auth/OAP/PCA. Go vet/test/build và tagged vet đạt. Contract/harness/Swagger đạt 57/57 tests, không skip; kiểm kê 506 nguồn và diff check đạt. Mỗi DB case do fixture tạo/dọn qua runner. Không đọc `.env` hoặc dùng DATABASE_URL/Neon thay môi trường test.

Tám operation danh mục được công bố từ canonical tại `/docs/skill-catalog.openapi.json` khi dependency đã lắp và APP_ENV=dev. Sáu operation năng lực/đề nghị vẫn planned, không xuất trong nhóm Swagger này. Bằng chứng HTTP/PG không thay kiểm browser.

### Đầu ra và giới hạn

MSK-T04 nhận DTO/list/filter và lỗi cho UI; MSK-T06 nhận giao thức khóa cùng fixture tham chiếu. Xóa kỹ năng–submit bằng adapter submit thật phải kiểm tiếp ở MSK-T06. Các request fixture tại ticket này chỉ chứng minh FK; không nhận đó là luồng gửi/duyệt, UI hoặc Neon.



### Kiểm bản ghép DATN-52 và DATN-54

Bản ghép kiểm tại `/private/tmp/ai-staffing-MSK-52-54-check` từ cùng main `c72d3bd`, chứa diff của hai ticket. Source Go của DATN-52 được đối chiếu khớp bản ghép; DATN-54 chỉ mở validator thông báo và canonical/Swagger tương ứng.

```sh
GOCACHE=/private/tmp/ai-staffing-MSK-combined-go-cache go -C /private/tmp/ai-staffing-MSK-52-54-check test ./... -count=1
GOCACHE=/private/tmp/ai-staffing-MSK-combined-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-MSK-52-54-check test -tags=integration -p 1 ./cmd/server -run '^(TestSkillCatalogApplication|TestSkillNotificationApplication|TestAuthHTTPPostgresLifecycle|TestProfileChangeApplicationComposition|TestAdministrativeProfileApplicationComposition|TestNotificationApplicationPostgres)$' -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-MSK-combined-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-MSK-52-54-check test -tags=integration -p 1 ./cmd/server -run '^Test(SkillCatalogApplication|SkillNotificationApplication)' -count=1 -timeout=5m
```

Unit toàn bản ghép và 57 kiểm contract/harness/Swagger đạt. HTTP/PG bản ghép đạt: hồi quy auth/hồ sơ/thông báo 14.240s; năm nhóm API mới 14.263s. Các lượt DB chạy tuần tự. Đây là bằng chứng API/PostgreSQL, không phải browser hoặc writer gửi/duyệt kỹ năng.

Kiểm bổ sung bằng Go race detector trên cùng nguồn:

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-52-go-cache go -C /private/tmp/ai-staffing-DATN-52 test -race ./internal/service/skillcatalog ./internal/repository/postgres ./internal/transport/http -count=1
GOCACHE=/private/tmp/ai-staffing-DATN-54-go-cache go -C /private/tmp/ai-staffing-DATN-54 test -race ./internal/service/notification ./internal/transport/http -count=1
GOCACHE=/private/tmp/ai-staffing-MSK-combined-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-MSK-52-54-check test -race -tags=integration -p 1 ./internal/repository/postgres ./cmd/server -run '^Test(SkillCatalog|SkillNotification)' -count=1 -timeout=5m
```

Các nhóm unit và HTTP/PostgreSQL trên đạt, không phát hiện data race trong lượt chạy; PG repository 18.249s, server 29.090s. Kiểm cleanup tiếp nối đạt 0.768s, đúng PG18/owner/system-ID, DB gốc rỗng và không còn DB case. Source review độc lập service/repository và HTTP/thông báo không có finding mới; review không thay bằng chứng runtime. Giới hạn về writer submit/decision và browser vẫn giữ nguyên.



Kiểm cleanup cuối chỉ đọc metadata (chạy qua runner tại checkout giữ state):

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-MSK-combined-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-MSK-52-54-check test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=30s
```

Guard và phép kiểm cleanup đạt (0.690s): PG18 đúng owner/system-ID, DB gốc không có bảng và không còn DB case `auth_case_*`. Không cần xóa cưỡng bức hoặc force version.


## DATN-51 / MSK-T02 — migration kỹ năng

Nguồn: [proposal MSK mục 4–5/10](../../../docs/proposals/backend-manual-skills.md), [SQL/test plan mục 1–4/6–8](../../../docs/proposals/backend-manual-skills-sql-plan.md). Nhánh từ `main 4b4971d` sau PR #67. Migration tiến thêm `000007_manual_skills`; SQL 000001–000006 giữ nguyên.

### Cách chạy và đầu vào

Chạy runner tại checkout đang giữ state PG18 sở hữu. Worktree dưới đây là đường dẫn của lượt DATN-51; thay bằng worktree nhận bàn giao khi chạy lại. Không chạy suite đồng thời với suite PG/browser khác.

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-51-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-51 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/seed ./cmd/localdev -count=1 -timeout=5m
```

Runner cấp kết nối test đã xác minh; không gọi `cmd/migrate` hoặc nạp `.env` để thay thế. DB case do fixture tạo và dọn; sau suite chạy lại `check` để xác minh DB gốc vẫn rỗng và đúng cluster/owner. Không DROP/FORCE/prune DB bỏ lại chưa xác minh.

`Case.OpenMSKMigrator(t, migrations.FS, importActorID)` nhận user ID tổng hợp tường minh cho fixture legacy. Actor 0 chỉ hợp lệ khi không có official cần archive. Không mặc định actor import là người duyệt cũ. Khi chuẩn bị vận hành trên môi trường riêng đã được cho phép, CLI nhận `up --msk-import-actor=<user_id>`; đây chỉ là kênh truyền ID đã xác minh, không thay bước đối chiếu mapping hoặc cho phép áp Neon.

Preflight chạy trước dirty dưới advisory lock; cùng guard được kiểm lại dưới table lock trong DDL. Tên trắng/padding/trùng, skill INACTIVE, schema/dependency lệch, approval/link/time không đủ hoặc thiếu actor import đều dừng để review. Guard kiểm cả đích audit để không mất provenance trước khi bỏ cột cũ.

### Bằng chứng MSK-DB01–03

| Ca | Test thực | Phạm vi |
|---|---|---|
| MSK-DB01 | `TestMSKEmptyDownUp`, `TestMSKRequestJSONStateFKAndIndexes`, `TestMSKLegacyNoteExceptionAndNameBoundaries` | Đi qua lịch sử tới head 7; CHECK JSON/NULL/state, FK/index/unique pending và note legacy |
| MSK-DB02 | `TestMSKLegacyPreservesValuesApprovalAndExistingDomains`, `TestMSKPreflightRefusesBeforeDirty`, `TestMSKNameNormalizationParityWithPostgres` | User ID khác employee ID, actor import khác người duyệt cũ, snapshot auth/OAP/PCA, tên/approval/dependency và Go–PG lower |
| MSK-DB03 | `TestMSKDownRefusesEachDataKindBeforeDDL`, `TestMSKDownRefusesUnreviewedDependency`, `TestMSKDDLFailureAndPostPreflightGuard`, `TestMSKDownDDLFailureRollsBack` | Down rỗng/có dữ liệu, dependency lạ, fault DDL và barrier sau preflight; metadata dirty đo riêng |

Kết quả thực chạy ngày 28/11/2026, macOS arm64, Go 1.27.4 / Node 24.15.0 / PostgreSQL 18:

- Guard trước/sau suite đạt: owner `ai_staffing_test`, system-ID `7705732357505970219`, DB gốc `public_tables=0`.
- Focused `-run '^TestMSK'` trên package migrations đạt 11.678s: 10 nhóm kiểm, gồm 35 ca preflight từ chối và các ca JSON/state/FK/down/fault. Đây là PG thật, không phải unit hoặc compile-only.
- Lượt regression cuối theo lệnh sáu package ở trên đạt tuần tự: migrations 26.490s; repository 48.411s; HTTP 6.887s; server 21.502s; seed 0.834s; localdev 0.679s. Bao gồm auth/OAP/PCA hiện có, seed head 7 và giữ fixture lịch sử đúng mốc. Test M1 chỉ chạy seed danh mục tương thích; seed năng lực hiện hành được kiểm ở `cmd/seed`.
- Các lệnh Go và Node bên dưới đạt; contract/harness 48/48 tests, không skip; kiểm kê 496 nguồn và diff check đạt. Tagged vet bổ sung cho migrations/migrate/seed/localdev/test utility cũng đạt.
- Tự review và review độc lập đã xử lý các lỗi guard audit, FK/UNIQUE, enum khác schema và dependency khi down; các ca hồi quy tương ứng đạt trong suite PG. Review không thay bằng chứng runtime.

Tại gốc worktree DATN-51; các lệnh Go của lượt này dùng `GOCACHE=/private/tmp/ai-staffing-DATN-51-go-cache`:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration ./migrations ./cmd/migrate ./cmd/seed ./cmd/localdev ./internal/testutil/authdb
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Kiểm cleanup bổ sung sau sáu package (chỉ đọc metadata, không tạo/dọn DB):

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-51-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-51 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=30s
```

Cleanup bổ sung đạt 0.293s: DB gốc rỗng, không còn DB case `auth_case_*`. Không dùng FORCE/prune hoặc xóa DB ngoài fixture.

### Bảo toàn và rollback

Nâng legacy map `approved_by_employee_id` qua `employees.user_id`, giữ official ID/giá trị/note/thời điểm và ghi `SKILL_LEGACY_IMPORTED` bằng actor import riêng. Không yêu cầu người duyệt lịch sử còn quyền/trạng thái hiện hành; không tạo đề nghị giả. Trigger `updated_at` được tạm tắt riêng cho backfill trong transaction để không thay thời điểm cũ.

Down chỉ dành DB case hy sinh: từ chối nếu còn skill, official, request, key, notification hoặc audit MSK. Không suy lại source/status cũ, không xóa dữ liệu để làm down thành công. Lỗi DDL rollback schema/data nhưng driver có thể giữ metadata dirty; không force version. Down không thay backup/restore.

Đầu ra cho DATN-52/DATN-54 là schema/fixture/guard; chưa có API/UI MSK, mapping dữ liệu đích, kiểm Neon hoặc luồng CV/task. Fixture tổng hợp không phải bằng chứng mapping môi trường thật.


## DATN-54 / MSK-T05 — thông báo kỹ năng

Hai API thông báo hiện có đọc được cả sự kiện hồ sơ và kỹ năng. Mỗi loại được kiểm đúng resource tương ứng; sai cặp được trả lỗi chung, không trả nội dung. Read vẫn chỉ dựa trên chủ thông báo và phiên thường, không cấp quyền mở đề nghị. Không thêm endpoint, migration, dependency hoặc polling.

Nguồn: [MSK mục 6.3](../../../docs/proposals/backend-manual-skills.md#63-thông-báo), [canonical PCA](../../../docs/api/profile-change-approval.openapi.json). Bản kiểm từ main `c72d3bd` sau PR #68, ngày 28/11/2026; macOS arm64, Go 1.27.4, Node 24.15.0, PostgreSQL 18.

### Chạy lại

Chạy runner ở checkout giữ state PG18 sở hữu; thay đường dẫn worktree nếu cần. Các suite DB chạy lần lượt.

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-54-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-54 test -tags=integration -p 1 ./internal/repository/postgres ./cmd/server -run '^TestSkillNotification' -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-54-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-54 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Tại gốc worktree, các lệnh Go dùng `GOCACHE=/private/tmp/ai-staffing-DATN-54-go-cache`:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration ./internal/repository/postgres ./internal/transport/http ./cmd/server
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

### Kết quả và phạm vi kiểm

| Ca | Bằng chứng thực chạy |
|---|---|
| Sáu loại trộn, user ID khác employee ID, own-read sau mất role, đọc lặp giữ read_at | `TestSkillNotificationMixedOwnRead`, `TestSkillNotificationApplicationPostgres` |
| Filter, page rỗng, total/unread/items cùng snapshot khi insert/read xen giữa | `TestSkillNotificationMixedSnapshot` dùng connection khác và điểm đồng bộ giữa count/items; kiểm DB sau mutation |
| Cặp type/resource hoặc type không hợp lệ | `TestSkillNotificationInvalidPersistedPair`, HTTP trả500 không lộ message hoặc tên trường DB |
| Rollback và mất xác nhận commit | `TestSkillNotificationCommitFault` kiểm trạng thái PG sau lỗi; wrapper mất phản hồi không đại diện mọi sự cố mạng |
| Quyền, limited, Origin/CSRF, body/no-store, 503/500 và writer hồ sơ | Regression `TestNotificationApplicationPostgres` cùng các test thông báo hiện có |

Focused PG đạt: repository 2.614s, server 0.934s. Regression bốn package đạt lần lượt 24.076s / 47.368s / 6.731s / 21.535s. Go vet/test/build và tagged vet đạt; 56/56 kiểm contract/harness/Swagger đạt, không skip. Guard sau suite xác nhận PG18 đúng owner/system-ID, DB gốc không có bảng. DB case do fixture tạo và dọn qua runner; không dùng `.env`, DATABASE_URL hoặc Neon thay thế.

Các dòng thông báo kỹ năng trong phép kiểm là fixture cho API đọc/read. Việc gửi và duyệt đề nghị tạo thông báo thật thuộc MSK-T06/T07; UI mở đúng tài nguyên thuộc MSK-T11. Không nhận bằng chứng các phần đó từ lượt này.

### Kiểm bản ghép DATN-52 và DATN-54

Kết quả bản ghép này dùng chung với [mục DATN-52](#kiểm-bản-ghép-datn-52-và-datn-54); không phải một lượt kiểm bổ sung.

## DATN-55 / MSK-T06 — đọc năng lực và gửi đề nghị kỹ năng

`internal/service/skillchange` bàn giao ports `Official`, `Submit`, `List`, `Read`; adapter `NewSkillChangeRepository` kiểm quyền/linkage hiện hành tại PostgreSQL. Đề nghị mới chỉ ghi request PENDING, key kết quả đầy đủ và thông báo Giám đốc trong cùng transaction; không sửa năng lực chính thức hoặc tạo audit lặp với request. Nguồn là [proposal mục 6.1–6.3](../../../docs/proposals/backend-manual-skills.md#61-quyền-và-projection), [SQL plan mục 3–5](../../../docs/proposals/backend-manual-skills-sql-plan.md#3-danh-mục-và-official) và [OpenAPI MSK](../../../docs/api/manual-skills.openapi.json).

Bản kiểm ngày 28/11/2026 từ main `e7dd1c9` đã có DATN-52/54. Môi trường macOS arm64, Go 1.27.4, Node 24.15.0; runner xác minh PostgreSQL 18, owner `ai_staffing_test`, system-ID `7705732357505970219`, DB gốc không có bảng. Các DB case dùng dữ liệu tổng hợp, được fixture/runner tự dọn.

### Hợp đồng cho MSK-T07/T08

- `Values` giữ mức enum và năm dưới dạng chuỗi decimal hoặc NULL. Before nhận đúng chuỗi canonical từ server (`"1.0"`); proposed cho phép `"1"` rồi chuẩn hóa. NULL không gộp với `"0.0"`.
- UPDATE có raw note bằng before.note giữ nguyên note legacy, kể cả padding hoặc dài hơn 2000 code point. ADD và note thay đổi thực sự mới trim/trắng về NULL/giới hạn mới. Repository vẫn so before với official dưới khóa; không có cờ client để bỏ kiểm tra này.
- `PrepareSubmit` tạo payload có kiểu cố định và SHA-256 sau chuẩn hóa. Key UUIDv4 lowercase được tra trước stale/pending; replay chỉ nhận đúng owner/skill/payload/reference/TTL 24 giờ, không tạo tác động mới. `Read` và `List` nhận scope `self` hoặc `review`; chỉ DIRECTOR được review. Self lọc employee_id khác người hiện hành trả `ErrForbidden`, kể cả ID không tồn tại.
- Repository khóa users và employees theo ID tăng dần rồi category/skill/request/official. Recipients được chụp trước khóa và kiểm lại sau khóa; bỏ actor, không nhân dòng theo role. Không có Giám đốc đủ điều kiện vẫn lưu request để hàng chờ đọc được.
- Projection vị trí công tác giữ nguyên tên legacy từ OAP, kể cả padding; giới hạn ID/text/độ dài vẫn được kiểm. Quy tắc tên không padding chỉ áp dụng cho nhóm kỹ năng và kỹ năng.
- Caller phải giữ phân loại `ErrCommitUnknown`: lỗi này không xác nhận thành công hay rollback. Không tự retry mutation hoặc trả success. Các lỗi quyền, stale, pending, key, validation/no-op, unavailable/persistence là kiểu lỗi riêng để transport ánh xạ đúng contract.

### Lệnh thực chạy

Lệnh Go tại gốc worktree dùng cache ghi được ở thư mục tạm:

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache go vet ./...
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache go test ./... -count=1
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache go build ./...
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache go vet -tags=integration ./internal/repository/postgres
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache go test -race ./internal/service/skillchange ./internal/repository/postgres -count=1
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Chạy runner tại checkout giữ state sở hữu; thay đường dẫn worktree nếu cần. Tất cả lượt DB chạy tuần tự:

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-55 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestSkillChange' -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-55 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-55 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestSkillChange(RealPGLockTimeout|ReplayCorruptionFailsClosed)$' -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-55 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestSkillChangeReplayCorruptionFailsClosed$' -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-55 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=30s
```

### Kết quả và phạm vi kiểm

| Phần | Bằng chứng thực chạy |
|---|---|
| MSK-DB06 — ADD/UPDATE, NULL khác 0, raw note, không sửa official | `TestSkillChangeSubmitReplayAndRead`, `TestSkillChangeLegacyNoteUpdateTerminalReplay`; đối chiếu trực tiếp PG sau submit |
| MSK-DB07 — replay/conflict/expired/reference/owner/payload | Hai test trên và `TestSkillChangeReplayCorruptionFailsClosed`; reference sai owner dùng cùng skill/payload để cô lập kiểm quyền, reference sai payload dùng cùng owner/skill |
| MSK-DB05 — xóa skill cạnh tranh submit | `TestSkillChangeRaceActualCatalogDelete`: hai adapter thật, hai connection, barrier trước commit và xác nhận `pg_blocking_pids`, kiểm cả hai thứ tự. Participant locks serialize theo protocol; không phải writer SQL thay adapter |
| MSK-DB06/07 — same key/different key/rollback follower | `TestSkillChangeConcurrentKeyAndPending`; đúng một request/key/notification sau cạnh tranh, không ghi official |
| MSK-DB09 — actor/recipient thay trạng thái/cờ/role/linkage | `TestSkillChangeActorAndRecipientRecheck`, `TestSkillChangeDirectorActorAndRecipientSnapshot`, `TestSkillChangeActorLinkageRecheck`; actor cũng Director không tự nhận, nhiều role không nhân thông báo, cấp role sau snapshot vẫn đọc được queue |
| Nguyên tử và lỗi commit | `TestSkillChangeAtomicFaultsAndCommitOutcomes`: request/notification/key fault, constraint trì hoãn, rollback đã xác nhận và commit PG thật nhưng mất phản hồi. Đối soát số dòng PG; replay key thủ công kiểm đúng request cũ |
| Vị trí công tác legacy | `TestSkillChangeLegacyPositionSubmitListDetail`: submit/list/detail self và review/replay đọc nguyên ` Developer `; DB giữ raw vị trí, official không đổi và chỉ có một request/key/thông báo |
| Projection/snapshot/quyền | `TestSkillChangeReadSnapshotsAndCurrentPermissions`: count/items cùng snapshot khi writer khác xen giữa, page rỗng vẫn total, Director mất role và limited/locked bị chặn. Lookup official theo skill_id được kiểm tại `TestSkillChangeSubmitReplayAndRead` và `TestSkillChangeLegacyNoteUpdateTerminalReplay` |
| Timeout PostgreSQL thật | `TestSkillChangeRealPGLockTimeout`: giữ actor row lock bằng connection khác, xác nhận chờ bằng PG rồi hết timeout adapter; trả unavailable và không ghi dở, không suy thành mất phiên |
| Unit và nguồn | 6 service tests cho Unicode/decimal/legacy/hash/no-op/redaction/ports/vị trí legacy; 2 repository tests cho phân loại commit/constraint/deadline. Contract giữ sáu operation đề nghị/official planned |

Go vet/test/build đạt. Focused PG đầu đạt 6.942s; suite đầy đủ đạt migrations 25.057s / repository 57.712s / HTTP 7.407s / server 34.605s. Bổ sung kiểm timeout khóa PG và cô lập replay binding đạt 2.819s; kiểm lại binding owner sau review đạt 1.801s. Tagged vet repository và race detector cho service/repository đạt; không phát hiện data race trong lượt unit này. 48 kiểm contract/harness đạt, không skip; harness kiểm kê 515 nguồn và diff check đạt. Guard sau suite đúng owner/system-ID, DB gốc rỗng; kiểm không còn DB case đạt 0.304s.

Fixture terminal trong phép kiểm chỉ chứng minh đọc/replay giữ note legacy; không phải bằng chứng adapter approve/reject. Lỗi commit dựng bằng wrapper sau commit PG thật không đại diện mọi sự cố mạng vật lý. Chưa nối HTTP/UI hoặc writer quyết định; sáu operation vẫn planned, Swagger không quảng cáo thêm route. Không có migration mới, email, CV/task/tệp, rút/bổ sung pending hoặc ghi official trực tiếp. Không truy cập Neon/.env/DATABASE_URL, không nhận kiểm HTTPS/deploy từ suite local này.

### Regression vị trí legacy — 29/11/2026

Vị trí công tác dùng kiểm tra projection riêng ngay trong `ValidateSummary`, giữ nguyên padding legacy từ OAP; tên kỹ năng/nhóm vẫn phải đúng chuẩn MSK. Không thêm helper hoặc thay đổi SQL/schema/quyền. `TestSummaryPreservesLegacyPosition` kiểm raw position hợp lệ và giữ chặn text/tên nhóm/kỹ năng sai; `TestSkillChangeLegacyPositionSubmitListDetail` kiểm submit, list/detail self và review, replay, số tác động và dữ liệu DB không bị trim.

Lệnh bổ sung tại source DATN-55:

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache go test ./internal/service/skillchange -run '^TestSummaryPreservesLegacyPosition$' -count=1
```

Qua runner tại checkout chính, sau guard PG18 đúng owner/cluster:

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-55-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-55 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestSkillChangeLegacyPositionSubmitListDetail$' -count=1 -timeout=1m
```

Focused unit/PG đạt; PG0.943s. Chạy lại các lệnh Go vet/unit/build, tagged vet, race service/repository,48 kiểm contract/harness và diff check ở mục trên đều đạt. Full PG suite cùng lệnh đã ghi đạt tuần tự migrations26.682s/repository58.239s/HTTP7.525s/server34.648s, gồm regression auth/OAP/PCA và kỹ năng. Sub-agent review fix và kiểm service `-race` độc lập đạt, không còn finding chặn. Đây là bằng chứng service/PG, chưa có HTTP/UI đề nghị kỹ năng hoặc kiểm browser mới.


## DATN-56 / MSK-T07 — Giám đốc quyết định đề nghị kỹ năng

Service `skillchange` bổ sung `Approve`/`Reject` và `DecisionInput` cho MSK-T08. Adapter `SkillChangeRepository` ghi official khi chấp thuận, terminal request và thông báo owner trong cùng transaction. Nguồn áp dụng: [proposal mục 6.1–6.3](../../../docs/proposals/backend-manual-skills.md#61-quyền-và-projection), [SQL plan mục 5/7](../../../docs/proposals/backend-manual-skills-sql-plan.md#5-khóa-và-transaction-nghiệp-vụ) và [OpenAPI approve/reject](../../../docs/api/manual-skills.openapi.json). Base `main d8b744c` có DATN-53/55 đã merge; không thay migration hoặc dependency.

### Hợp đồng cho MSK-T08

- Caller lấy actor từ phiên server và truyền request ID, version đã đọc, lý do bắt buộc cùng ý kiến chuyên môn tùy chọn. `PrepareDecision` trim Unicode; lý do 1–2000 code point, ý kiến trắng về NULL và tối đa 2000. Input nội bộ không dùng làm DTO/log.
- Chụp actor/owner/linkage trước khóa; khóa users, employees theo ID tăng dần, rồi category/skill KEY SHARE, request và official. Dưới khóa kiểm lại phiên thường/DIRECTOR, linkage và không tự duyệt. Role tổ hợp không vượt các điều kiện này.
- Kiểm PENDING trước version: `ErrAlreadyResolved` tương ứng `REQUEST_ALREADY_RESOLVED`; `ErrStaleRequest` tương ứng `STALE_REQUEST`. Version là phiên bản nội dung, không tăng khi kết thúc request.
- Approve yêu cầu employee đích ACTIVE (`ErrTargetInactive` → `TARGET_INACTIVE`) và toàn bộ before khớp official, kể cả absence, năm NULL/0 và raw note. ADD tạo dòng; UPDATE giữ ID official. `approved_by` là user ID người duyệt, `approved_at` bằng thời điểm quyết định. Reject không đòi before còn khớp hoặc employee đích ACTIVE. Cả hai không sửa status/cờ của target; user target locked/limited vẫn nhận đúng một thông báo bằng user ID.
- Request giữ reason/opinion, resolver/time, before/proposed. Không cập nhật proposed/căn cứ hoặc sinh audit trùng lịch sử miền. Thông báo chung không chứa reason/opinion/note.
- `ErrCommitUnknown` không xác nhận thành công hay rollback; caller đối soát qua read/list có quyền, không tự gửi lại. Không thêm key cho decision. Các lỗi validation/quyền/stale/unavailable/persistence tiếp tục được phân loại riêng; thành công chỉ trả sau commit xác nhận.

### Chạy lại

Tại worktree `/private/tmp/ai-staffing-DATN-56`:

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache go vet ./...
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache go test ./... -count=1
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache go build ./...
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache go vet -tags=integration ./internal/repository/postgres
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache go test -race ./internal/service/skillchange ./internal/repository/postgres -count=1
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Runner state nằm tại checkout chính `/Users/quanjp/Projects/ai-staffing`; chạy ở đó, tuần tự:

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-56 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestSkillChangeDecision' -count=1 -timeout=2m
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-56 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-56-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-56 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=30s
```

Khi source và state cùng checkout, bỏ `-C` và dùng đường dẫn hiện tại. Không copy credential/state giữa worktree hoặc dùng DATABASE_URL/.env/Neon thay runner. Fixture tạo DB case tổng hợp và tự dọn; không reset DB localdev hoặc xóa DB còn lại của lượt khác.

### Ma trận và giới hạn bằng chứng

| Phần | Test PostgreSQL |
|---|---|
| MSK-DB08/10 — ADD, UPDATE, reject, terminal/replay | `TestSkillChangeDecisionApproveRejectAndReplay`: approval user ID/time, reason/opinion, owner notification, không thêm audit/key; gọi terminal với version cũ vẫn already resolved |
| MSK-DB08 — version, full before/absence | `TestSkillChangeDecisionStaleVersionAndOfficial`: level/years/note, ADD có official mới và UPDATE mất official; lỗi giữ PENDING và dữ liệu hiện hành |
| MSK-DB08/09 — actor, self, target và linkage | `TestSkillChangeDecisionTargetAndSelfRules`, `TestSkillChangeDecisionGatesAndOwnerLinkage`; race sau snapshot dùng `TestSkillChangeDecisionActorRecheckAfterLock`, `TestSkillChangeDecisionTargetRecheckAfterLock`, `TestSkillChangeDecisionLinkageRecheckAfterLock` |
| MSK-DB08 — chỉ một quyết định thắng | `TestSkillChangeDecisionConcurrentSingleWinner`: approve/approve, approve/reject và reject/approve, hai Giám đốc, đúng một owner notification |
| MSK-DB09/10 — cùng giao thức submit/decision | `TestSkillChangeDecisionAndSubmitShareLockOrder`: approve trước submit mới trả stale; reject trước submit mới cho ADD pending; replay giữ khóa trước approve vẫn kết thúc đúng |
| MSK-DB10 — raw note và projection legacy | `TestSkillChangeDecisionLegacyNoteActualApprove`: note padding/dài hơn 2000 không đổi qua submit → approve adapter thật → official/detail self/review → replay; giữ vị trí legacy, official ID và NULL khác 0 |
| MSK-DB10 — lỗi từng bước/commit | `TestSkillChangeDecisionFaultsAndCommitOutcomes`: trigger fault official insert/update, terminal, notification, constraint trì hoãn tới commit; known rollback và lỗi sau commit PG thật; không success/retry hoặc lưu nửa chừng |

Race dùng hai connection, barrier và `pg_blocking_pids`, không sleep ngẫu nhiên. Các đường submit/approve/reject là adapter thật; SQL thay role/status/linkage hoặc official là writer có kiểm soát để dựng cạnh tranh/stale, không đại diện endpoint quản trị mới. Unit bổ sung validation Unicode/version, projection, redaction, typed errors không retry và timeout/cancel trước transaction.

Kết quả ngày 29/11/2026: macOS arm64, Go 1.27.4; runner xác minh PostgreSQL 18, owner `ai_staffing_test`, system-ID `7705732357505970219`. Go vet/test/build, tagged vet repository và race service/repository đều đạt; 48 kiểm contract/harness đạt, không skip. Focused PG decision đạt 12.285s; sau bổ sung ca target đổi trạng thái trong lúc chờ khóa, full suite bốn package đạt tuần tự: migrations 40.403s, repository 131.327s, HTTP 8.974s, server 35.564s. Suite gồm regression auth/OAP/PCA/danh mục/thông báo và các ca decision mới. Kiểm cleanup `TestAuthRepositoryRootRemainsEmpty` đạt 0.372s; guard sau suite xác nhận đúng cluster/owner và DB gốc 0 bảng. Harness kiểm kê 530 nguồn và diff check đạt.

Tự review và sub-agent review độc lập không còn finding chặn về nghiệp vụ, code hoặc convention. Góp ý mô tả snapshot đọc/khóa mutation và phạm vi bằng chứng trong runbook đã được chỉnh. Review không thay kết quả runtime ở các test nêu trên.

Đây là bằng chứng service/PostgreSQL; chưa có HTTP/UI năng lực và đề nghị kỹ năng hoặc browser mới. Sáu operation official/request vẫn planned, Swagger giữ nguyên. Note terminal tại DATN-55 trước đây dùng fixture; DATN-56 bổ sung approve thật trong test nêu trên. Commit mất phản hồi dùng wrapper sau commit PG thật, không mô phỏng mọi outage vật lý. Bất biến terminal được kiểm qua ports, không tuyên bố cấm DBA sửa SQL. Không mở CV/task/tệp, tự duyệt, REMOVE, direct edit official, email, HTTPS/Neon/deploy.


## DATN-57 / MSK-T08 — sáu API năng lực và đề nghị kỹ năng

Sáu API official/submit/list/detail/approve/reject nối `skillchange.Service` và adapter PostgreSQL từ DATN-55/56. Actor lấy từ phiên; handler không query DB. Nguồn HTTP: [canonical MSK](../../../docs/api/manual-skills.openapi.json), quyền/semantics tại [proposal mục 6](../../../docs/proposals/backend-manual-skills.md#6-contract-hành-vi). Tám API danh mục giữ nguyên; nhóm Swagger dev năng lực tại `/docs/skill-change.openapi.json` chỉ mở khi dependency có mặt.

- Official chỉ chính chủ, bao gồm lookup `skill_id` cùng snapshot; list/detail nhận scope self/review. Director không được đọc official của người khác qua URL employee; HR/Admin không bypass review.
- Submit trả201, kể cả replay hợp lệ sau terminal. Approve/reject trả200 sau commit xác nhận. Không auto retry mutation; `503 COMMIT_OUTCOME_UNKNOWN` cần GET đối soát, không đồng nghĩa rollback.
- JSON strict64KiB thực đọc; key submit UUIDv4 chữ thường; query allowlist riêng từng route. Giữ8KiB của auth/OAP/catalog và64KiB PCA. DTO giữ decimal string/null, note legacy nguyên vẹn, không mở hồ sơ hành chính hoặc credential. Response nghiệp vụ no-store, không cấp cookie.

### Chạy lại

Tại worktree DATN-57 (có thể bỏ GOCACHE nếu môi trường cho phép cache mặc định):

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache go vet ./...
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache go test ./... -count=1
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache go build ./...
node --test scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Runner state ở checkout chính; chạy tuần tự từ `/Users/quanjp/Projects/ai-staffing`:

```sh
python3 scripts/authdb/manage.py check
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-57 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-57 test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=30s
python3 scripts/authdb/manage.py check
```

Không copy state/credential giữa worktree hoặc dùng DATABASE_URL/.env/Neon thay runner. Fixture dùng dữ liệu tổng hợp, DB case tự dọn. Các lỗi commit có kiểm soát không đại diện mọi lỗi mạng vật lý. Bằng chứng HTTP/PostgreSQL không thay browser; UI kỹ năng và xét duyệt thuộc task tiếp nhận.

### Ma trận kiểm

| Phạm vi | Test |
| --- | --- |
| Sáu route, pending/official, pending trùng, replay trước/sau terminal, DTO và phân trang | `TestSkillChangeHTTPSixRoutesPersistReplayAndDTO` |
| Self/review/Director, Admin/HR không bypass, limited/locked/mất role, không self-decision | `TestSkillChangeHTTPRightsAndCurrentSession` |
| Body thực65536/65537 không Content-Length, media/query/key/Unicode/duplicate key/Origin/CSRF | `TestSkillChangeHTTPStrictBoundaryAndProtection`, `TestSkillChangeHTTPDecisionBoundaryAndTargetRules` và unit `TestSkillChangeStrictSubmit`, `TestSkillChangeKeyRejectsNonHexBeforeService` |
| No-op nguyên giá trị hoặc sau chuẩn hóa trả400 NO_CHANGES; official giữ nguyên, không tạo request/key/notification/audit | `TestSkillChangeHTTPNoChangesDoesNotWrite` |
| Stale/key hết hạn; note legacy/vị trí legacy/NULL khác0 qua approve và replay | `TestSkillChangeHTTPConflictAndLegacyValues` |
| Target inactive/locked/limited; approve stale rồi reject giữ official | `TestSkillChangeHTTPDecisionBoundaryAndTargetRules`, `TestSkillChangeHTTPApproveStaleRejectKeepsCurrent` |
| Rollback notification, commit mất xác nhận của submit/approve/reject, GET đối soát không retry | `TestSkillChangeHTTPFaultAndUnknownCommit` |
| DB chờ khóa quá hạn | `TestSkillChangeHTTPDatabaseTimeout` |
| Composition root, login/CSRF thật, catalog → submit → approve → official | `TestSkillChangeApplicationComposition` |
| Router đủ45 operation và health; Swagger canonical/dev/dependency | `TestSkillCatalogCompleteRouteInventory`, `TestSkillChangeSwaggerCanonicalSubset`, `TestSkillChangeSwaggerDependencyAndDevGate` |

MSK-DB10/11 phần HTTP dùng auth/service/repository PostgreSQL thật. Writer SQL chỉ dựng official/role/status/time của fixture để tạo stale/permission/expired, không đại diện endpoint quản trị mới. Timeout dùng connection thứ hai giữ khóa và deadline, không sleep ngẫu nhiên. Commit unknown dùng wrapper sau commit PostgreSQL thật; không nhận wrapper là outage mạng vật lý. Regression transaction/races hai connection của MSK-T06/T07 nằm trong suite repository.

### Kết quả và review

Ngày29/11/2026, macOS arm64 / Go1.27.4 / Node24.15.0; PostgreSQL18 test được runner xác nhận owner `ai_staffing_test`, system-ID `7705732357505970219`. Các cổng Go vet/test/build và tagged vet HTTP/server đạt. Lượt unit cuối có đầy đủ tests transport mới; race focused transport/inventory đạt1.794s. Full integration chạy tuần tự đạt: migrations38.495s, repository109.054s, HTTP12.416s, server38.792s. Không skip hoặc dùng HTTP giả thay PG ở các ca integration. Contract/harness/Swagger58 tests đạt; harness kiểm kê537 nguồn và `git diff --check` đạt.

Các lệnh bổ sung đã chạy tại worktree:

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache go vet -tags=integration ./internal/transport/http ./cmd/server
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache go test -race ./internal/transport/http -run '^TestSkillChange|^TestSkillCatalogCompleteRouteInventory' -count=1
```

Tự review và sub-agent review nghiệp vụ/code/convention đã xử lý finding regex UUID bị đổi nhầm khi đổi tên biến; regression ký tự ngoài hex kiểm chặn trước service. Bộ dựng key hết hạn giữ TTL đúng24h và test envelope dùng request-ID middleware. Lượt review nguồn cuối không còn finding cần xử lý; review không thay kiểm runtime. Không có browser mới tại ticket backend này; canonical/Swagger khớp14 MSK operation, inventory router45 operation nghiệp vụ cộng health.

Cleanup `TestAuthRepositoryRootRemainsEmpty` đạt0.572s; guard sau suite xác nhận đúng cluster/owner và DB gốc0 bảng. Không chạy suite DB song song, không dùng DB localdev/Neon hoặc đưa secret/PII thật vào evidence. Chưa commit/push tại thời điểm bàn giao triển khai.

### Kiểm bổ sung NO_CHANGES — 30/11/2026

`TestSkillChangeHTTPNoChangesDoesNotWrite` đọc before qua GET official rồi gửi hai payload: giá trị giữ nguyên và giá trị tương đương sau chuẩn hóa năm/note. Cả hai trả `400 NO_CHANGES` qua HTTP/service thật, dùng PostgreSQL test cho phiên và official; không tạo request, idempotency record, notification hoặc audit. GET sau mỗi lần giữ nguyên toàn bộ official, gồm ID, người duyệt và thời điểm duyệt. Test không dùng stub trả sẵn `ErrNoChanges`.

Mapping pending trùng nằm tại `TestSkillChangeHTTPSixRoutesPersistReplayAndDTO`; stale/key hết hạn/legacy tại `TestSkillChangeHTTPConflictAndLegacyValues`. Không gộp ca no-op vào test không thực hiện ca đó.

Sau guard PG18 owner đạt, chạy tuần tự từ checkout có runner state:

```sh
GOCACHE=/private/tmp/ai-staffing-DATN-57-go-cache python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-57 test -tags=integration -p 1 ./internal/transport/http ./cmd/server -run '^TestSkillChangeHTTP|^TestSkillChangeApplicationComposition$' -count=1 -timeout=3m
```

HTTP đạt 8.162s, composition đạt 1.249s. Go vet/test/build, tagged vet HTTP/server, 58 tests contract/harness/Swagger và diff check đạt. Lượt này chỉ thêm test/evidence; full suite migration/repository đã đạt ở trên được dùng lại, không ghi thành kết quả chạy mới.

Cleanup `TestAuthRepositoryRootRemainsEmpty` đạt 0.575s; guard cuối xác nhận owner và DB gốc 0 bảng. Tự review test và mapping evidence không còn điểm P3 đã nêu.

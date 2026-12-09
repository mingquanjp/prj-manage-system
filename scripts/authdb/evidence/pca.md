# Bằng chứng PCA — đề nghị và quản trị hồ sơ

[Bản đồ tài liệu](../../../docs/README.md) · [Runner PG hiện hành](../README.md) · [Cách chạy/demo](../../../docs/api/auth-runbook.md)

Các mục dưới giữ snapshot nguồn, lệnh thực chạy, kết quả và giới hạn tại ngày ghi nhận. Đường dẫn worktree, PID, head, số test và câu “chưa triển khai” trong từng mục là thông tin lịch sử; không dùng làm cấu hình mặc định hiện nay. Kiểm tĩnh, fixture, HTTP, PostgreSQL và browser là các tầng bằng chứng khác nhau.

## DATN-48 / PCA-T12 — tiếp nối UI HR

Suite PG18 sở hữu chạy lại tuần tự ngày25/11 trên worktree DATN-48 từ main750cae4: migrations124.346s, repository170.034s, HTTP25.425s, server63.223s PASS. Lệnh và bằng chứng đúng tầng tại [runbook F4 phần9](../../../docs/api/auth-runbook.md#9-datn-48--pca-t12--ui-hr-hồ-sơ-hành-chính). `TestAdministrativeProfileRaceActualApprove` và `TestAdministrativeProfileRaceApproveBeforeDirect` dùng hai adapter direct edit/Approve thật, cả hai thứ tự và cùng/khác trường; khép phần kiểm lại PCA-DB11 ở tầng PG, không nhận writer có kiểm soát là approve.

Harness `TestProfileUIDemoServer` thêm fixture Admin-only, marker `PCA48_DB` (trigger PG57014) và `PCA48_LOST` (commit200 rồi đóng socket), chỉ opt-in `integration,profileuidemo`. Lượt browser chỉ chạy save/reload/stale, chưa dùng marker, nên không ghi fault browser PASS. Harness hết40phút/dọn PASS2402.079s,2 audit đúng actor HR,0 request/notification; guard26/11 sau cleanup PG18 owner/system-ID/public_tables0 đạt. Lượt agent ban đầu chưa đủ nghiệm thu UI vì browser mất khả dụng. Tiếp nối26/11, Quân xác nhận tự kiểm các nhóm browser còn chặn theo hướng dẫn đều PASS và cleanup PASS; evidence được ghi riêng ở runbook F4, không nhận đó là agent rerun PG hoặc tự đặt số bản ghi. Đủ phạm vi FR-012 bàn giao/merge, không tự Done, tác động schema/Neon hoặc nhận FR-013.


## DATN-47 / PCA-T11 — API HR sửa trực tiếp hồ sơ

Phạm vi F4 theo [proposal PCA](../../../docs/proposals/backend-profile-change-approval.md), [OpenAPI canonical](../../../docs/api/profile-change-approval.openapi.json) và SQL plan mục9.4. Ba API HR giữ projection riêng; không mở rộng GET self hoặc quyền Admin-only. DATN-48 tiếp nhận UI; không coi kết quả API là bằng chứng browser.

Nhánh triển khai từ main `d76e4ae` sau PR59. Không thêm migration/dependency; giữ nguyên migrations000001–000006 và checkout gốc có thay đổi ngoài phạm vi. Guard ngày25/11/2026 xác minh PG18, owner `ai_staffing_test`, public_tables0, system-ID7705732357505970219. Kiểm tĩnh nền42test đạt trước triển khai; chưa phải kết quả kiểm backend F4.

Lệnh tái hiện từ checkout gốc giữ state test sở hữu; các nhóm DB chạy tuần tự, không đồng thời với browser harness:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-47 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Tại worktree DATN-47:

```sh
go vet ./...
go test ./... -count=1
go build ./...
node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

| Ca PCA-DB11 / HTTP | Test thực | Mức kiểm |
|---|---|---|
| Legacy/no-op/NULL/inactive/locked target; audit đúng actor và đúng trường thực đổi | `TestAdministrativeProfileProjectionMutationAndNoop` | Service + PG; email canonical không đổi giữ raw và hai phiên hiện hữu |
| HR tự đổi email | `TestAdministrativeProfileActorEqualsTarget`, `TestAdministrativeProfileSelfEmailRequiresNewLogin` | PG + HTTP composition; không tự cấp cookie, request tiếp theo401 rồi login email mới |
| Audit/revoke lỗi; commit có/không xác nhận | `TestAdministrativeProfileAuditRollbackAndCommitUnknown` | Trigger PG thật và wrapper transaction; GET đối soát, không retry; không nhận wrapper là mất mạng vật lý |
| Danh mục/nullable và list cùng snapshot, q literal, page rỗng | `TestAdministrativeProfileCatalogAndListSnapshot` | PG, count/items REPEATABLE READ; không lấy role join nhân row |
| Direct edit/approve cùng và khác trường, cả hai thứ tự | `TestAdministrativeProfileRaceActualApprove`, `TestAdministrativeProfileRaceApproveBeforeDirect` | Hai connection/barrier, **adapter Submit/Approve PCA thật DATN-40**, không dùng writer giả thay approve |
| Email unique và catalog delete | `TestAdministrativeProfileRaceEmailUnique`, `TestAdministrativeProfileRaceCatalogDelete` | Hai connection/barrier; catalog delete hai thứ tự, không orphan/half-audit |
| Quyền/cờ/status đổi trong lúc chờ khóa | `TestAdministrativeProfileActorRecheckUnderLock` | PG; không dùng principal client làm quyền cuối |
| Ba route, DTO/no-store/no-cookie, stale/conflict/inactive, body65536/65537 không Content-Length | `TestAdministrativeHTTPPostgresThreeRoutesAndEmailRevocation`, `TestAdministrativeProfileApplicationComposition` | HTTP + PG thật, composition có login và CSRF |
| Audit500, timeout503 và commit thật rồi mất xác nhận503 | `TestAdministrativeHTTPPostgresThreeRoutesAndEmailRevocation`, `TestAdministrativeHTTPPostgresTimeoutAndUnknownCommit` | PG trigger/lock thật; commit wrapper không là bằng chứng mất mạng vật lý |
| StrictJSON/Unicode/quyền/Origin/CSRF và Swagger/inventory | `TestAdministrativeHTTPStrictJSONAndBody`, `TestAdministrativeHTTPGatesErrorsAndProjection`, `TestAdministrativeHTTPMutationProtection`, `TestAdministrativeSwaggerCanonicalAndDependency`, `TestProfileChangeHTTPCompleteInventoryAndSwagger` | httptest/contract; inventory32 gồm5auth+16OAP+10PCA+health, không thay HTTP/PG |

Kết quả thực chạy ngày25/11/2026 (macOS arm64, Go1.27.4, Node24.15.0):

- `go vet ./...`, `go test ./... -count=1`, `go build ./...`: PASS. Vet bổ sung build tag `integration` cho repository/HTTP/server: PASS.
- Lệnh integration toàn bộ ở trên: PASS migrations15.832s, repository39.806s, HTTP6.210s, server20.673s. Bốn package chạy tuần tự; regression auth/OAP/PCA cùng suite. Kiểm cleanup case trong suite đạt; guard sau suite vẫn đúng owner/system-ID/public_tables0.
- Lệnh Node năm file ở trên:50test PASS (42contract/harness +8Swagger). `node scripts/check-harness.mjs`:475file PASS; `git diff --check`: PASS. Đây là kiểm tĩnh/kiểm kê, không thay runtime.
- Tự review và sub-agent review độc lập: không còn góp ý P1/P2 chặn ở diff đã kiểm. Reviewer tự chạy focused unit service/HTTP đạt; PG được agent chính thực chạy, không gọi review là kiểm chứng DB hoặc approval trên GitHub. Đã sửa assertion số trường DTO và fixture Swagger sau thêm nhóm optional, chạy lại đạt.

Review bổ sung trước bàn giao: một sub-agent mới đọc lại service/repository/HTTP/Swagger và test, không phát hiện lỗi P1/P2 chặn. Đã sửa mô tả tổng quan OpenAPI còn ghi thông báo/F4 planned; chạy lại50test Node và diff check đạt. Chạy thêm lệnh dưới đây tuần tự qua runner đã guard: PASS repository13.997s, HTTP3.784s, server6.774s, không có báo cáo data race. Đây là race detector Go kết hợp các DB barrier, không chứng minh mọi lịch thực thi có thể có. Trường hợp login đồng thời với đổi email chưa có test cạnh tranh trực tiếp; hiện đã kiểm thu hồi các phiên có sẵn, login cũ/mới và đối chiếu giao thức khóa chung của `FinalizeLogin`.

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-47 test -race -tags=integration -p 1 ./internal/repository/postgres ./internal/transport/http ./cmd/server -run '^TestAdministrative' -count=1 -timeout=5m
```

Không dùng unit/fake thay PG. Không áp Neon, gửi thư, thay role/status hoặc tự tạo notification cho direct edit. Down migration không phải backup; ticket không cần down hoặc reset schema để chạy API. DB case integration do fixture tạo/dọn; nếu guard phát hiện case bỏ lại, xác minh trước và không dọn rộng. Chưa commit/push/PR hoặc chuyển Jira Done trong lượt triển khai này.

Đầu ra DATN-48: service `organization.AdministrativeProfileService`, typed patch `AdministrativeValues` tách present/null, ba route và nhóm Swagger dev `/docs/administrative-profile.openapi.json`. PATCH chỉ gửi cùng tập khóa before/changes, không gửi actor/status/role. Khi mất xác nhận commit, tải lại chi tiết để đối soát, không tự replay. Các response list không phone/address; chi tiết không credential/role/audit thô. UI F4, browser xuyên sửa hành chính, HTTPS/production/Neon/deploy chưa kiểm trong ticket này. Không nhận backend F4 là toàn FR-012 đã nghiệm thu qua UI.


## DATN-46 / PCA-T10 — ma trận PG và regression

Snapshot main2278de8 đã ghép F1–F3. Kịch bản/bằng chứng browser, lệnh/môi trường/FR và giới hạn tại [runbook PCA phần8](../../../docs/api/auth-runbook.md#8-datn-46--pca-t10--demo-hồ-sơ-ngày26112026). Bảng này nối ma trận [SQL plan PCA mục6](../../../docs/proposals/backend-profile-change-approval-sql-plan.md#6-ma-trận-kiểm-chứng-dự-kiến) tới test hiện hữu; không thay contract hoặc nhân bản test thành task mới.

Ngày25/11/2026 thực chạy từ checkout giữ state sở hữu:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-46 test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
```

Lượt đầu FAIL ở kiểm cleanup migrations/repository vì còn đúng một DB case cũ,0connection; không forceversion hoặc sửa test. Người dùng cho phép dọn đúng case, kiểm lại owner `ai_staffing_test`/0connection rồi DROP đúng tên không FORCE. Lượt chạy lại toàn bộ tuần tự PASS: migrations14.335s, repository36.359s, HTTP5.377s, server19.682s. Đây là PG/HTTP thật, không lấy unit thay transaction. Không chạy suite song song với browser harness.

| Ca | Test thực trong suite chạy lại | Phạm vi/giới hạn |
|---|---|---|
| PCA-DB01 | `TestPCAEmptyDownUp`, `TestPCAJSONStateFKAndIndexes` | Migration/constraint/index/FK trên DB case rỗng |
| PCA-DB02 | `TestPCALegacyPreservesAuthOAP`, `TestPCAPreflightRefusesBeforeDirty` | Legacy user≠employee, bảo toàn auth/OAP; notification có dữ liệu/drift dừng trước dirty |
| PCA-DB03 | `TestPCADownRefusesEachHistoryTable`, `TestPCADownRefusesUnknownDependency`, `TestPCADDLFailureAndTOCTOUGuard`, `TestPCADownDDLFailureRollsBack` | Down/up case hy sinh, rollback DDL và metadata dirty; không down dữ liệu đích |
| PCA-DB04 | `TestProfileChangeInputAndSelfFailuresDoNotWrite`, `TestProfileChangeUnicodeBoundariesThroughUseCase` | Allowlist/Unicode/BR-001/NULL/official chưa đổi |
| PCA-DB05 | `TestProfileChangeSubmitReplayAndRead`, `TestProfileChangeSameKeyConcurrentAndRollbackFollower`, `TestProfileChangeAtomicFaultsAndCommitOutcomes` | Key24h/result/rollback, hai connection/barrier; không auto retry |
| PCA-DB06 | `TestProfileChangeDecisionApproveRejectAndReplay`, `TestProfileChangeDecisionFaultsAndCommitOutcomes` | Kết luận/official/notification nguyên tử, terminal bất biến |
| PCA-DB07 | `TestProfileChangeDecisionConcurrentSingleWinner` | Approve/approve và approve/reject hai connection, chỉ một kết luận |
| PCA-DB08 | `TestProfileChangeDecisionStaleAndDisjointFields`, `TestProfileChangeDecisionConcurrentPendingFields` | Cùng trường stale, khác trường không conflict giả; phone NULL |
| PCA-DB09 | `TestProfileChangeActorRecheckAndExpiryAfterLock`, `TestProfileChangeRecipientRecheck`, `TestProfileChangeTwoHRActorsLockOrder`, `TestProfileChangeDecisionActorRecheckAfterLock`, `TestProfileChangeDecisionTargetAndSelfRules`, `TestProfileChangeDecisionChangedOwnerLinkageFailsClosed` | Role/status/flag/linkage/recipient/actor=target/target inactive; các writer tương lai còn phải theo giao thức khóa |
| PCA-DB10 | `TestNotificationOwnSnapshotFilterAndRead`, `TestNotificationListConcurrentSnapshot`, `TestNotificationConcurrentReadAndActorRecheck` | Snapshot/count/read idempotent/own, link mất quyền không cấp quyền; không PII |
| PCA-DB12 | `TestProfileChangeHTTPStrictInputAndActualBodyBoundary`, `TestProfileChangeHTTPDatabaseFaultAndUnknownCommit`, `TestProfileChangeHTTPDatabaseTimeoutIs503`, `TestNotificationCommitFaults`, hai test commit outcomes ở trên | 64KiB thực đọc/strictJSON/HTTP/error/unknowncommit; fault sau commit thật không là mất mạng vật lý |

Auth/OAP regression nằm trong cùng bốn package, gồm năm API auth và16OAP qua composition root; body auth/OAP8KiB không bị đổi bởi PCA64KiB. Các ca projection/snapshot/actor/CSRF/Origin và DTO ở source test tương ứng; danh sách bảng này không là số lượng E2E. PCA-DB11/F4 chưa thuộc phạm vi, không gắn pass.

Harness browser sau suite PASS474.04s,3requests employee/17notifications/10unread; các request HR bổ sung được ghi trong runbook browser. Sau dọn: guard PG18/system-ID7705732357505970219/owner đúng, DB gốc0bảng; truy vấn metadata kiểm0 DB `auth_case_*`. Không sửa migrations000001–000006, không thêm seed/runtimefixture hoặc áp Neon. Ma trận đã chạy không cấp quyền migration đích thật. Chưa commit/push/PR/Done trong lượt kiểm này.

Nguồn SQL/mapping/fixture và phạm vi: [proposal mục 6.1.7](../../../docs/proposals/backend-auth-session-implementation.md#617-bàn-giao-môi-trường-và-kế-hoạch-dữ-liệu--datn-6--auth-t05-08112026). Đây là công cụ local dành riêng cho test, không phải server/runner migration production.


## DATN-38 — PCA-T02 — schema đề nghị hồ sơ và thông báo

Ngày 22/11/2026. Schema head mới là `000006_pca_profile_change`; nguồn thiết kế tại [SQL plan mục9](../../../docs/proposals/backend-profile-change-approval-sql-plan.md#9-sql-cụ-thể-cho-task-triển-khai). Đợt này chỉ bàn giao schema/fixture/guard, chưa có use case hoặc API PCA và chưa publish contract PCA vào Swagger.

- `migrations/000006_pca_profile_change.up.sql`: hai bảng request/idempotency, JSON/state/FK/index và notification nhận theo `users.user_id`. Không đổi migrations000001–000005, không reset identity notification hoặc employee code sequence.
- `migrations/pca.go`: preflight dưới advisory lock của runner, trước khi ghi dirty; chỉ nhận nguồn M2 sạch, notification legacy rỗng, metadata/dependency đã biết và namespace đích chưa bị chiếm. Nối ở `cmd/migrate`, `cmd/localdev`, `internal/testutil/authdb`; không chạy CLI production để kiểm test.
- DDL kiểm lại bảng rỗng dưới `ACCESS EXCLUSIVE`; notification được ghi sau preflight khiến up từ chối, bảo toàn dòng/schema legacy. Preflight không thay việc dừng consumer trong cửa sổ migration và không chứng minh đã kiểm mọi dạng SQL động của consumer ngoài repo.
- Down khóa cả ba bảng, từ chối khi có bất kỳ request/key/notification hoặc dependency local lạ (index/check/trigger/function consumer/cột thêm). Chỉ DB case rỗng mới về M2; khôi phục cột/FK/index notification legacy mà giữ sequence. Down không phải backup và không khôi phục lịch sử đã mất.
- `NewFixture` tự nâng tới head6; fixture lịch sử và test M1/M2 tiếp tục dựng đúng version. Localdev/test seed dùng schema đích không cần notification legacy. Không có writer notification trong app/seed hiện tại; consumer PCA sẽ được bổ sung ở DATN-39/42/47.

### Tái hiện và bằng chứng

Chạy từ gốc repo, Docker Desktop mở. `up` chỉ dùng runner đã chốt; nếu state/owner không khớp thì dừng, không xóa tài nguyên để vượt guard.

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py check

go vet ./...
go test ./... -count=1
go build ./...

python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev -count=1 -timeout=5m

node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Không chạy nhiều lượt DB song song. Mỗi ca tạo/dọn đúng DB `auth_case_*` riêng theo guard; DB gốc giữ0bảng. Không reset lượt `pnpm dev` hoặc DB lạ. Nếu DDL lỗi: dữ liệu/cấu trúc rollback, metadata runner vẫn có thể dirty. Không force version; giữ DB case lỗi để đối chiếu nếu cleanup không hoàn tất. `stop`/`destroy` chỉ theo điều kiện chung ở đầu runbook, không dùng để sửa metadata.

| Bằng chứng | Test thực trong `migrations/pca_integration_test.go` |
|---|---|
| PCA-DB01 | `TestPCAEmptyDownUp`: empty→head6, up lặp, down5/up6, identity high-water; `TestPCAJSONStateFKAndIndexes`: JSON/types/keyset/schema/NULL/giới hạn Unicode, trạng thái/resolver/time/reason, FK/unique/hash/expiry và định nghĩa index |
| PCA-DB02 | `TestPCALegacyPreservesAuthOAP`: legacy user101/employee201, roles/session/audit/email padding/hash/code giữ nguyên; recipient201 bị FK từ chối, recipient101 hợp lệ. `TestPCAPreflightRefusesBeforeDirty`: notification có dữ liệu hoặc schema/dependency/namespace lệch giữ version5 sạch và dữ liệu nguyên vẹn |
| PCA-DB03 | `TestPCADownRefusesEachHistoryTable`, `TestPCADownRefusesUnknownDependency`: không mất lịch sử/dependency; `TestPCADDLFailureAndTOCTOUGuard`: fault DDL và hai connection qua advisory barrier sau preflight, không sleep; `TestPCADownDDLFailureRollsBack`: rollback down lỗi giữa DDL |
| Dirty thực | Up DDL lỗi: version6 dirty; down DDL/guard lỗi: version5 dirty. Retry up bị `ErrDirty`; không force. Preflight từ chối trước DDL: version5 sạch |
| Regression | Bộ integration migration lịch sử, PostgreSQL repository, HTTP, server năm auth API/catalog/profile/account, localdev prepare cùng chạy trên head6 |

Kết quả thực chạy 22/11/2026: Go1.26.5 darwin/arm64, Node24.15.0, Python3.9.6, PostgreSQL18 test do runner xác minh owner; DB gốc0bảng sau suite. Các lệnh Go vet/unit/build ở trên đạt; integration đủ5package đạt. Sau chỉnh guard theo review, nhóm `./migrations -run '^TestPCA'` được chạy lại bằng cùng runner và đạt (6.162s); thay đổi cuối chỉ ở guard down/assertions, không đổi repository/HTTP. Test prepare localdev theo tên head mới cũng đạt. Bộ42 Node tests đạt, harness417file đạt, diff check đạt. Hai finding P2 của sub-agent (namespace collision và down tự loại dependency lạ) đã sửa, bổ sung ca tái hiện, retest và sub-agent xác nhận khép ở mức source review; không gọi review là runtime proof. Không lấy Node contract/unit làm bằng chứng PostgreSQL. Fixture toàn dữ liệu tổng hợp; snapshot/hash chỉ ở bộ nhớ, không in hoặc ghi vào evidence.

Giới hạn: không áp Neon, không map notification legacy có dữ liệu, không kiểm browser/mail/HTTPS/deploy trong task schema. UUID/TTL24h/result-reference đầy đủ, current actor/self/HR, tính bất biến terminal và atomic request→notification→key thuộc use case các ticket sau; các CHECK hiện tại không thay các quy tắc đó. Chưa nhận PCA-DB04–12 pass từ schema.


## DATN-39 — PCA-T03 — gửi và đọc đề nghị hồ sơ

Ngày22/11/2026. Dùng schema000006 từ DATN-38; không thay migration. Nhánh `feature/DATN-39-profile-request-use-cases` tiếp nối commit schema đã bàn giao. Tại thời điểm bắt đầu, PR DATN-38 còn mở; việc merge/bàn giao tuân workflow, không tự merge từ task này.

### Đầu ra và cách nối tiếp

- `internal/service/profilechange`: ports `Repository.Submit/List/Read`, `Service`, input/command/projection typed, validation và canonical hash. `Values` giữ sự hiện diện của trường và NULL; before không normalize/giới hạn lại legacy; proposed/explanation normalize theo proposal6.3. UUIDv4 nhận cả hoa/thường rồi canonical lowercase. Hash gồm version, employee ID, before/proposed cùng tập khóa và explanation canonical; không hash JSON theo thứ tự key client.
- `internal/repository/postgres/profile_change.go`: READ COMMITTED, chụp recipient trước khóa; users tăng ID rồi employees tăng ID, loại trùng theo linkage nguồn. Recheck actor và recipient dưới khóa; actor mới có HR sau snapshot không được tự thêm vào tập nhận. Tra key trước stale, TTL24h theo thời gian sau chờ khóa; reference phải đúng owner/employee/payload. Ghi PENDING + notification chung + record kết quả đầy đủ trong cùng transaction, không placeholder commit, không sửa official/audit.
- `profile_change_read.go`: self mặc định kể cả HR; scope review cần HR, Admin/Director không bypass. Quyền kiểm trước tải patch; detail chỉ current_values theo keyset patch, không JSONB thô. List chỉ projection nhận diện/trạng thái/thời gian/tên trường; REPEATABLE READ READ ONLY giữ actor/count/items cùng snapshot, page rỗng giữ total.
- Lỗi typed: validation, unauthenticated, password-change-required, forbidden, not-found, stale, key-reused, key-expired, persistence, unavailable và commit-unknown. Lỗi driver không mang SQL/patch ra ngoài. Commit chưa rõ không trả result thành công hoặc tự retry; rollback đã xác nhận không bị gọi unknown.
- Constructor adapter nhận timeout dương từ caller theo convention hiện hữu; khi T05 wire composition root dùng timeout nghiệp vụ10s, rollback cleanup hiện có tối đa5s. Service không import pgx/HTTP. Không dependency mới.

T04 tiếp nhận types/projection và giao thức khóa để triển khai approve/reject; T05 nối handler/DTO/error mapper/middleware. ActorID của port là nguồn nội bộ đã xác thực; **session/cookie/revoke/CSRF/Origin, JSON strict (key trùng/Unicode escape) và body64KiB thực đọc vẫn phải kiểm ở T05**. Unit/service input typed không chứng minh tầng HTTP. Không nhận status/role từ client để thay DB recheck.

### Kiểm và tái hiện

Từ gốc repo, mở Docker Desktop; xác minh PG18/owner/DB gốc0bảng trước integration, một suite DB mỗi lượt:

```sh
python3 scripts/authdb/manage.py check
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Chạy riêng nhóm mới qua cùng runner khi cần điều tra:

```sh
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./internal/repository/postgres -run '^TestProfileChange' -count=1 -timeout=5m
```

| Phạm vi bằng chứng | Test thực |
|---|---|
| PCA-DB04 | `TestProfileChangeInputAndSelfFailuresDoNotWrite`, `TestProfileChangeUnicodeBoundariesThroughUseCase`: before NULL/legacy, trim/code point, allowlist, stale/no-op/address sai không ghi; official giữ nguyên; nhiều pending/no HR được phép |
| PCA-DB05 | `TestProfileChangeSubmitReplayAndRead`, `TestProfileChangeSameKeyConcurrentAndRollbackFollower`: cùng key hai connection một tác động, writer rollback thì follower thực hiện một lần; key khác payload/expired conflict; replay sau đổi official/terminal không tạo history/notification mới |
| Key integrity/commit | `TestProfileChangeReadGatesAndReplayIntegrity`, `TestProfileChangeReplayReferenceCannotPointToOtherPayload`, `TestProfileChangeAtomicFaultsAndCommitOutcomes`: lỗi notification/key/deferred commit rollback thật; mô phỏng mất xác nhận sau commit PG thật thì không success/retry, key vẫn đối soát được; missing/wrong reference/hash/TTL fail closed |
| PCA-DB09 phần submit/read | `TestProfileChangeTwoHRActorsLockOrder`, `TestProfileChangeActorRecheckAndExpiryAfterLock`, `TestProfileChangeRecipientRecheck`, `TestProfileChangeNewHRDoesNotExtendSnapshot`, `TestProfileChangeActorGainingHRIsNotNewRecipient`: nhiều role/actor cũng HR, employee ID ngược user ID, actor/recipient đổi quyền/cờ/status trong lúc chờ; không mở rộng recipient snapshot |
| Read projection/snapshot | `TestProfileChangeReadSnapshotAndCorruptJSON`, `TestProfileChangeSubmitReplayAndRead`, `TestProfileChangeReadGatesAndReplayIntegrity`: self/HR, mất HR/limited/inactive, user_id khác employee_id, list/count cùng snapshot có mutation xen giữa, page rỗng, current keyset và JSONB schema hỏng |

Các race dùng connection thật, channel/barrier và kiểm `pg_blocking_pids`; không sleep ngẫu nhiên. Role/status mutation là SQL fixture có kiểm soát theo giao thức khóa, không bằng chứng API quản trị chưa có. Terminal được dựng bằng SQL fixture để kiểm replay/read; không nhận approve/reject của T04 đã chạy. Commit reply lost là fault wrapper quanh commit thật, không tuyên bố đã gây mất mạng vật lý.

Bằng chứng dùng dữ liệu tổng hợp, snapshot/hash/patch không xuất log/evidence. Cleanup vẫn theo runner: chỉ DB case vừa tạo được dọn, không force version/prune/đụng Neon hoặc DB demo. Read actor trạng thái/quyền theo snapshot; writer role/status tương lai phải giữ giao thức user→employee để recheck có hiệu lực.

Kết quả thực chạy22/11/2026 (Go1.26.5 darwin/arm64, PostgreSQL18 test owner đã xác minh): Go vet/unit/build đạt; suite integration4package ở lệnh trên đạt (migrations13.469s, repository27.920s, HTTP3.560s, server8.824s). Sau bổ sung ca biên Unicode, chạy lại toàn nhóm `^TestProfileChange` qua runner đạt10.555s. Bộ42 Node tests đạt, harness424file và diff check đạt. Sub-agent review độc lập không thấy finding P0/P1/P2 chặn; unit validation/hash/redaction/service/error-timeout họ chạy thêm cũng đạt, không chạy DB song song. Tự review đã siết recipient snapshot khi actor mới được cấp HR và reference trỏ nhầm payload, có test PG tái hiện.

Chưa HTTP/UI/browser/Gmail/Neon/deploy, chưa notify kết quả quyết định/mark-read hoặc F4; không nhận trọn PCA-DB09/10/12 hay toàn FR từ task này. Không lấy static/unit hoặc source review thay PostgreSQL. Chưa commit/push/PR trong lượt triển khai; Git bàn giao khi người dùng yêu cầu.


## DATN-40 — PCA-T04 — HR duyệt và từ chối đề nghị hồ sơ

Ngày23/11/2026. Nhánh `feature/DATN-40-profile-request-decisions` tiếp nối nguồn DATN-39 `4b921a8`; không giả định PR phụ thuộc đã vào main chỉ từ trạng thái MERGED. Không sửa schema000006 hoặc migration lịch sử.

### Đầu ra cho DATN-41

- `internal/service/profilechange/decision.go`: `Service.Approve(DetailQuery)` và `Service.Reject(RejectInput)`, thêm hai method vào repository port. ActorID do nguồn nội bộ server cung cấp; reject reason trim Go, 1–2000 code point, không NUL/UTF-8 lỗi hoặc NFC ngầm. Service kiểm result đúng request/status/resolver/reason; approve current phải bằng proposed. Không import pgx/HTTP, không dependency mới; input reject có redaction, không serialize thẳng thành DTO/log.
- `profile_change_decision.go`: READ COMMITTED, đọc ID trước chỉ để lập bộ khóa; users tăng ID → employees tăng ID → request. Loại trùng actor=target; sau khóa kiểm lại linkage, actor ACTIVE/employee ACTIVE/cờ/HR và PENDING. Không tự mở rộng bộ khóa khi linkage thay đổi; dữ liệu liên kết sai fail closed. Target khác actor không bị áp điều kiện phiên actor: user đích locked/limited riêng vẫn cho HR xử lý; employee target inactive chỉ chặn approve bằng `ErrEmployeeInactive`, reject vẫn được.
- Approve so before/current đúng từng trường, NULL khác chuỗi rỗng; ghi đúng giá trị patch và giữ trường vắng. Reject không so before và giữ official. UPDATE kết luận chỉ `WHERE status='PENDING'`, kiểm affected rows; notification owner dùng user_id, nội dung chung không patch/reason/PII. Official + terminal + notification cùng commit, không audit trùng lịch sử request. Terminal qua ports trả `ErrAlreadyResolved`, không đổi resolver/time/reason lần hai.
- Typed errors thêm `ErrAlreadyResolved` → contract409 REQUEST_ALREADY_RESOLVED, `ErrEmployeeInactive` →409 EMPLOYEE_INACTIVE; stale →409 STALE_DATA, còn lại dùng phân loại DATN-39. Commit mất xác nhận giữ `ErrCommitUnknown`, không trả result thành công hoặc tự retry; caller phải đọc chi tiết để đối soát. Timeout do caller cấu hình và rollback cleanup hữu hạn dùng lại convention hiện hành. Không thêm Idempotency-Key cho quyết định.

### Lệnh tái hiện

Từ gốc repo, Docker Desktop mở; runner phải xác minh PG18 test sở hữu và DB gốc0bảng. Chỉ một suite DB mỗi lượt:

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py check
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Nhóm quyết định khi cần điều tra riêng, dùng cùng guard và không chạy song song suite trên:

```sh
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./internal/repository/postgres -run '^TestProfileChangeDecision' -count=1 -timeout=5m
```

| Phạm vi bằng chứng | Test thực ở `profile_change_decision*_integration_test.go` |
|---|---|
| PCA-DB06 | `TestProfileChangeDecisionApproveRejectAndReplay`, `TestProfileChangeDecisionFaultsAndCommitOutcomes`: approve/reject thật, official/kết luận/thông báo atomic, terminal bất biến qua ports, replay submit sau approve thật; notification/deferred commit/known rollback không half-write |
| PCA-DB07 | `TestProfileChangeDecisionConcurrentSingleWinner`: hai HR approve–approve hoặc approve–reject; follower chờ writer rồi nhận already-resolved; chỉ một thông báo kết quả |
| PCA-DB08 | `TestProfileChangeDecisionStaleAndDisjointFields`, `TestProfileChangeDecisionConcurrentPendingFields`: cùng trường stale giữ PENDING, khác trường không conflict giả; NULL khác chuỗi rỗng, phone NULL là xóa; reject stale giữ official |
| PCA-DB09 phần decision | `TestProfileChangeDecisionTargetAndSelfRules`, `TestProfileChangeDecisionValidationAndGates`, `TestProfileChangeDecisionActorRecheckAfterLock`, `TestProfileChangeDecisionChangedOwnerLinkageFailsClosed`, `TestProfileChangeDecisionAndSubmitShareLockOrder`: HR tự xử lý/multiple roles, target employee inactive/user locked/limited riêng, actor mất HR/status/cờ lúc chờ khóa, linkage sai, submit và approve dùng cùng giao thức |
| PCA-DB12 phần commit | `TestProfileChangeDecisionFaultsAndCommitOutcomes`: commit PG thật rồi wrapper làm mất xác nhận; typed unknown không success/retry, đọc detail đối soát được một kết luận/thông báo. Không nhận fault wrapper là mất mạng vật lý |

Các race dùng connection thật, channel/barrier và `pg_blocking_pids`, không sleep ngẫu nhiên. Thay quyền/status/linkage là SQL fixture có kiểm soát, không nhận API quản trị đã chạy; writer tương lai phải tuân giao thức user→employee. Cleanup theo runner chỉ dọn DB case vừa tạo; không force version/prune/reset DB demo hoặc Neon. Không đưa patch/reason/credential/PII vào evidence.

Kết quả thực chạy23/11/2026: Go1.27.4 darwin/arm64, Node24.15.0, Python3.9.6; runner xác minh PostgreSQL18 test đúng owner và DB gốc0bảng trước/sau suite. `up` khởi động container test hiện có, `check` đạt trước suite. Go vet/unit/build đạt; sau thêm ca timeout quyết định, unit hai package service/profilechange và repository/postgres chạy lại đạt. Suite integration4package trong lệnh trên đạt: migrations29.223s, repository64.638s, HTTP6.669s, server17.991s. Bộ42 contract/harness tests đạt, harness429file và diff check đạt. Tự review và sub-agent review code/tests/tài liệu không còn finding P0/P1/P2 chặn; sub-agent unit/diff checks đạt, không chạy DB song song. Review không thay bằng chứng PG; compile-only integration của agent viết tests không được nhận làm runtime proof.

Giới hạn: chưa HTTP/UI/browser/CSRF/Origin/session revoke/strict JSON/body/no-store/Swagger PCA, notification list/mark-read hoặc F4; DATN-41 tiếp nhận integration HTTP. Không có trigger chống writer SQL tùy ý thay terminal; bất biến được bảo đảm qua application ports và constraints hiện hành. Không email, Neon/HTTPS/deploy, không nhận trọn PCA-DB09/10/11/12 hoặc toàn FR từ ticket này. Chưa commit/push/PR hoặc Jira Done trong lượt triển khai.

## DATN-41 — PCA-T05 — năm API đề nghị hồ sơ

Ngày kiểm: **23/11/2026**. Nhánh `feature/DATN-41-profile-request-api`, nguồn đầu vào `origin/main` tại `bacfbc1` đã có DATN-39/40. Đợt này nối năm method/path request ở canonical PCA, không migration/seed/reset, dependency mới, UI, Gmail hoặc Neon. Các ghi nhận DATN-38–40 phía trên giữ phạm vi tại thời điểm bàn giao; trạng thái HTTP hiện hành xem mục này.

**Nguồn thay đổi:** `internal/transport/http/profile_change.go` và `profile_change_json.go` nhận DTO strict/allowlist, lấy actor từ phiên server và map typed errors; `auth_router.go`, `organization_profile.go`, `internal/app/auth.go` lắp service/PostgreSQL timeout10s. Không query DB trong handler. `docs/api/embed.go`, `swagger.go` và `swagger/init.js` công bố đúng năm API PCA từ canonical; giữ năm auth/16 OAP, không mở API thông báo/F4. JSON PCA65536 byte không đổi auth/OAP8192.

**Môi trường thực:** macOS arm64, Go1.27.4, Node24.15.0, Python3.9.6. Runner `check` xác nhận PostgreSQL18, DB test `ai_staffing_auth_test`, owner `ai_staffing_test`,0 bảng public, system ID `7705732357505970219`. Chỉ dùng DB case runner cấp và dọn; không fallback DATABASE_URL/.env/Neon hoặc chạy nhiều lượt DB song song.

**Lệnh đã chạy tại gốc repo, đều đạt:**

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Suite PG đầy đủ đạt: migrations14.542s, repository36.192s, HTTP5.332s, server9.425s. Unit Go không thay integration;48 tests Node chỉ là kiểm tĩnh/VM, không browser/SQL. Harness kiểm kê nguồn, không kiểm ngữ nghĩa nghiệp vụ. Kết quả kiểm cuối sau cập nhật tài liệu được bàn giao cùng diff.

| Bằng chứng mới | Tầng và kết quả |
|---|---|
| `internal/transport/http/profile_change_integration_test.go`: `TestProfileChangeHTTPFiveRoutesPersistReplayAndProject` | HTTP + auth session/PG thật: submit/list/detail/approve/reject; user_id khác employee_id, NULL, DTO allowlist, review scope, total trang rỗng, replay cả terminal; request/notification không nhân dòng |
| `TestProfileChangeHTTPCurrentServerRightsAndSessions` | Self/HR/Admin/Director; không HR không review/quyết định, ngoài quyền/missing404; limited403, locked/inactive/revoked401 từ server |
| `TestProfileChangeHTTPStrictInputAndActualBodyBoundary` | Không ghi khi JSON/header/query/media/Origin/CSRF/Unicode sai;65536 byte submit được,65537 trả413 không Content-Length; quyết định quá giới hạn không thay PENDING |
| `TestProfileChangeHTTPConflictCodesAndTargetGate` | Key reused/expired, stale submit/approve, target inactive, reject/terminal; giữ official và atomicity |
| `TestProfileChangeHTTPDatabaseFaultAndUnknownCommit` | Trigger lỗi notification rollback request/key/notification; wrapper thực sự commit PG rồi trả lỗi xác nhận cho submit/approve →503, GET đối soát; không tự retry hoặc success giả |
| `TestProfileChangeHTTPDatabaseTimeoutIs503` | Khóa bảng bằng connection thứ hai trước HTTP read, timeout DB100ms →503; không sleep ngẫu nhiên |
| `cmd/server/profile_change_integration_test.go`: `TestProfileChangeApplicationComposition` | HTTP server qua composition root thật: login →CSRF →submit →list/detail, cookie không bị cấp lại và Swagger PCA có đúng năm paths |
| `internal/transport/http/profile_change_test.go`, `scripts/check-swagger.test.mjs` | Parser/gates/error/DTO, inventory health+5auth+16OAP+5PCA; Swagger subset canonical, refs hợp lệ, không notification/F4; interceptor hỗ trợ ID giữa path và chặn route ngoài phạm vi |

**Review:** tự rà diff và sub-agent review read-only parser/quyền/DTO/wiring/Swagger/test; không còn góp ý chặn P0/P1/P2. Đã sửa assertion test đếm14 trường detail thành đúng canonical; review không thay runtime proof.

**Tái hiện và dọn:** chạy đúng lệnh runner bên trên; các fixture dùng dữ liệu tổng hợp và DB case hy sinh, tự dọn theo runner. Không reset DB demo/volume hoặc force migration version. Chạy local và `/docs/` theo [hướng dẫn API](../../../docs/api/README.md#datn-41--năm-api-đề-nghị-hồ-sơ); không cần thêm biến môi trường PCA.

**Giới hạn/consumer:** bằng chứng HTTP là httptest/server + PG local, không browser PCA, HTTPS/Neon/deploy hoặc physical network loss. Wrapper commit unknown chỉ chứng minh xử lý mất xác nhận sau commit PG thật; race/atomicity sâu PCA-DB04–09 tái sử dụng suite DATN-39/40 đã chạy lại, không nhận toàn PCA-DB01–12 hoặc toàn FR đã đạt. DATN-43/44 tiếp nhận input/DTO/lỗi canonical; DATN-42 tiếp tục API thông báo, F4 còn ngoài phạm vi. Chưa commit/push/PR/merge hoặc đổi Jira Done trong lượt này.


## DATN-42 — PCA-T06 — thông báo chính chủ

Nguồn thực thi: `internal/service/notification/notification.go`, `internal/repository/postgres/notification.go`, `internal/transport/http/notification.go` và `notification_swagger.go`; wiring tại `internal/app/auth.go`, `internal/transport/http/auth_router.go`. Canonical vẫn là `docs/api/profile-change-approval.openapi.json`; không sửa migration000001–000006 hoặc thêm dependency. Branch `feature/DATN-42-own-notifications` nằm ở worktree riêng `/private/tmp/ai-staffing-DATN-42` để không đè DATN-41 trong checkout chính.

Hai API cho phiên thường, mọi tổ hợp role, recipient từ **user_id** trong phiên:

- `GET /api/notifications?filter=all|unread&page=1&page_size=20`: mặc định all/1/20, tối đa100mục, ID/page INT32 và offset INT64. Unknown/repeated query trả400. `total` sau filter, `unread_count` toàn own; actor/count/items trong REPEATABLE READ READ ONLY. Không đánh dấu đọc khi list; sort created_at DESC rồi notification_id DESC.
- `POST /api/notifications/{id}/read`: Origin/CSRF, JSON UTF-8 body chính xác `{}`, giới hạn byte thực65536 kể cả chunked; không Content-Encoding. User→employee→notification cùng chiều writer; recheck trạng thái/cờ actor, UPDATE own với COALESCE(read_at,clock_timestamp()). Read lại204 giữ mốc đầu; ngoài own/missing cùng404. Không kiểm quyền resource để mark own, cũng không cấp quyền resource. Commit chưa rõ không trả success hoặc tự retry.

DTO không trả recipient/contact/patch/reason hoặc credential; message tổng quát do writer hồ sơ hiện có tạo. Mọi response API no-store, không Set-Cookie;204 không JSON. Nhóm Swagger thông báo ở dev chỉ có hai operation đã lắp; nhóm này không công bố năm API request hoặc ba API HR khác từ canonical10operation. Production không mở docs.

Lệnh tái hiện sau checkout nhánh (tại gốc repo):

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
node --test scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs scripts/check-swagger.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Đợt worktree thực chạy runner gốc đã có state0600, không sao chép/in credential hoặc tạo tài nguyên mới:

```sh
python3 /Users/quanjp/Projects/ai-staffing/scripts/authdb/manage.py run -- sh -c 'cd /private/tmp/ai-staffing-DATN-42 && go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m'
```

Không chạy hai suite DB đồng thời giữa các chat. Runner xác minh cluster18/owner và cấp TEST_DATABASE_URL chỉ cho subprocess; không dùng DATABASE_URL/.env/Neon. Fixture tự tạo/dọn `auth_case_*` thuộc chính lượt test; không dọn DB demo/checkout khác hoặc chạy destroy/reset để sửa test lỗi.

| Phần bằng chứng | Test thực |
|---|---|
| PCA-DB10 own/filter/page rỗng/read | `TestNotificationOwnSnapshotFilterAndRead`: user_id≠employee_id; Admin không bypass; mất HR làm resource404 nhưng own read vẫn204; read lặp giữ mốc; total/unread và page INT32max |
| PCA-DB10 snapshot | `TestNotificationListConcurrentSnapshot`: hai connection, mutation insert hoặc read giữa count/items qua hook; snapshot hiện tại không trộn dữ liệu, lượt sau thấy commit |
| PCA-DB10 cạnh tranh/recheck | `TestNotificationConcurrentReadAndActorRecheck`: `pg_blocking_pids` xác nhận chờ thật; so timestamp sau hai commit với mốc UPDATE đầu; actor limited/locked/employee inactive thay đổi trong lúc chờ bị từ chối |
| Commit outcomes | `TestNotificationCommitFaults`: rollback xác nhận và commit PG thật nhưng wrapper làm mất xác nhận; không success giả/retry, list đối soát DB. Wrapper không phải mô phỏng mất mạng vật lý |
| HTTP+PG | `TestNotificationApplicationPostgres`: submit/approve/reject writer thật→list own; role/limited/revoke/ID/DTO; chunked65536/65537, JSON/charset/encoding/Origin/CSRF/query;204 không body/no-store/không cookie; fault schema500 và khóa bảng gây timeout DB503 thật |
| Writer rollback tái sử dụng | `TestProfileChangeAtomicFaultsAndCommitOutcomes`, `TestProfileChangeDecisionFaultsAndCommitOutcomes` trong suite repo: notification không thoát transaction lỗi; xem giới hạn/bằng chứng DATN-39/40. Không gọi unit/fake là transaction thật |
| Kiểm tĩnh/unit | Notification service validation/offset/projection/error; HTTP mapper/inventory/dev-only/dependency;6 Node Swagger tests gồm suffix `/{id}/read`, không mở operation chưa có |

Kết quả đợt23/11/2026: Go1.27.4 darwin/arm64, Node24.15.0, Python3.9.6. `check` trước/sau integration xác minh PG18/owner/DBgốc0bảng/systemID7705732357505970219. Go vet/unit/build đạt; notification HTTP/service unit bổ sung đạt;48 contract/harness/Swagger tests đạt. Lượt integration đầu đạt migrations/repository/HTTP nhưng server test dùng nhầm assertion không Set-Cookie của nghiệp vụ cho logout; đã sửa dùng auth helper (logout xóa cookie đúng contract). Retest `./cmd/server -run Notification -count=1 -timeout=5m` đạt11.093s, gồm fault503 thật. Suite tổng hợp cuối đạt cả4package: migrations14.298s, repository35.163s, HTTP4.388s, server19.259s; gồm assertion timestamp concurrent đã siết. Harness437file và diff check đạt.

Tự review và sub-agent source/test review đã xử lý regression mock Swagger; đã bổ sung so timestamp concurrent trực tiếp theo góp ý. Review không thay bằng chứng DB. Chưa UI/browser/khung chuông, DATN-41 gộp chung, F4, polling/realtime/email/push, Neon/HTTPS/deploy; không nhận toàn FR-059 hoặc quyền resource từ link notification. Chưa commit/push/PR/Jira Done trong lượt triển khai này.

**Tiếp nối bàn giao24/11/2026:** đã rebase nhánh DATN-42 lên `origin/main` tại54b75ab, chứa PR54/DATN-41 đã merge. Hợp nhất composition/router/Swagger và tài liệu hai task; fallback giữ cờ ProfileChanges, hai nhóm Swagger vẫn có5operation request và2operation notification. Hai notification operation chuyển sang implemented trong canonical/checker, ba HR/F4 vẫn planned. `TestNotificationApplicationPostgres` kiểm thêm cả hai URL Swagger qua composition root thật; không chỉ render/VM.

Kiểm lại bản tích hợp: Go vet/unit/build đạt,49 contract/harness/Swagger tests đạt, integration4package tuần tự đạt: migrations15.609s, repository49.513s, HTTP5.548s, server23.947s. Runner `up` chỉ khởi động lại container test sở hữu đang dừng; `check` xác minh PG18/owner/DBgốc0bảng trước suite. Harness442file và diff/staged checks được kiểm trước commit bàn giao. Sub-agent rà lại tương thích không còn góp ý chặn; giới hạn chưa gộp DATN-41 của snapshot23/11 đã được khép, các giới hạn UI/browser/F4/Neon/HTTPS/deploy vẫn giữ. Commit/push/PR do người dùng giao trong lượt bàn giao này; không tự merge hoặc chuyển Jira Done.

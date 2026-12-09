# Bằng chứng PST — thiết lập dự án và công việc

[Bản đồ tài liệu](../../../docs/README.md) · [Runner PG hiện hành](../README.md) · [Cách chạy/demo](../../../docs/api/auth-runbook.md)

Các mục dưới giữ snapshot nguồn, lệnh thực chạy, kết quả và giới hạn tại ngày ghi nhận. Đường dẫn worktree, PID, head, số test và câu “chưa triển khai” trong từng mục là thông tin lịch sử; không dùng làm cấu hình mặc định hiện nay. Kiểm tĩnh, fixture, HTTP, PostgreSQL và browser là các tầng bằng chứng khác nhau.

## DATN-70 / PST-T08 — Bàn giao thiết lập dự án ngày 10/12

Nguồn kiểm: main `76cee74b4f0c15c510fb49d92c9b4cc4c8d0aa49`, đã ghép PR95/96 và các backend DATN-64–67; schema repo `000008`. [Kịch bản demo và tài khoản](../../../docs/api/auth-runbook.md#12-datn-70--pst-t08--demo-thiết-lập-dự-án-ngày-10122026), [phạm vi FR](../../../docs/proposals/backend-project-setup.md#8-kiểm-chứng-và-fr-coverage) và [harness UI](../../../web/HISTORY.md#datn-6869--ui-dự-án-và-cấu-trúc-server) giữ nguồn tương ứng. Kết quả thực chạy và giới hạn ở dưới; ma trận liên kết test, không dùng số lượng test thay số luồng E2E.

### Ma trận PST-DB01–12

| Ca | Test/nguồn kiểm | Phạm vi chứng minh |
| --- | --- | --- |
| PST-DB01 | `TestPSTEmptyDownUpAndHistoricalSchema`, `TestPSTUpgradePreservesExistingDomainsAndActorLinkage`, `TestPSTConstraintsDatesUnicodeAndForeignKeys` tại `migrations` | Upgrade qua migration lịch sử; constraints/type/FK/index và bảo toàn auth/OAP/PCA/MSK, user_id khác employee_id |
| PST-DB02 | `TestPSTPreflightRefusesDataDriftAndDependenciesBeforeDirty`, `TestPSTLegacyGraphRefusalPreservesEveryDataKind`, `TestPSTDDLFailureAndPostPreflightGuard` | Dừng legacy/drift/dependency trước dirty; guard DDL khi dữ liệu chen sau preflight |
| PST-DB03 | `TestPSTEmptyDownUpAndHistoricalSchema`, `TestPSTDownRefusesDataAndUnreviewedDependency`, `TestPSTDownDDLFailureRollsBack`, `TestPSTDownPostPreflightGuard` | Down/up DB case rỗng; refusal, rollback DDL và metadata dirty; không coi down là backup |
| PST-DB04 | `TestProjectCreateVisibilityCandidatesAndProgress`, `TestProjectConcurrentCodeAndAppointStale`, `TestProjectCurrentActorAndCandidateUnderLocks`, `TestProjectParticipantLinkageAndPMRecheck`, `TestProjectWriteFaultsRollbackAtomically`, `TestProjectCommitOutcomesAndNoRetry` tại repository | Tạo project/PM/history atomic, unique race và quyền/linkage dưới khóa |
| PST-DB05 | `TestProjectAppointNoopStaleStateAndResponsibility`, `TestProjectAppointNoopStillRequiresEligibleTarget`, `TestProjectWriteFaultsRollbackAtomically`, `TestProjectCommitOutcomesAndNoRetry` và concurrency/linkage tests | PM tự kiêm/thay/null-before/no-op/stale; guard task/assignment legacy và audit, chưa có adapter assignment thật |
| PST-DB06 | `TestProjectStructureCreateEditAndIdentity`, `TestProjectStructureRightsFiltersAndReferences`, `TestProjectStructureAtomicWritesAndCommit`, `TestProjectStructureUpdateRollbackAtEveryWrite` | Group/task/requirements, ID giữ nguyên, validation/reference và rollback từng write/history/audit |
| PST-DB07 | `TestProjectStructureConcurrentStale`, `TestProjectStructureRechecksLeadAndTimeout`, `TestProjectStructureFrozenAndCatalogLabels` | Hai connection/barrier; stale, mất PTCM/limited dưới khóa; closed/frozen là fixture guard |
| PST-DB08 | `TestProjectStructureRaceActualCatalogDelete`, `TestProjectStructureCategoryMoveAfterReferenceSnapshot` | MSK Delete và PST CreateTask/UpdateTask thật; create/update × task-first/delete-first, barrier/lock observer; chuyển nhóm catalog không để half-write |
| PST-DB09 | `TestProjectListStatusAndReadSnapshot`, `TestProjectResponsibilityFilteredBeforePagination`, `TestProjectStructureReadSnapshot`, `TestProjectStructureDetailRequirementsShareSnapshot` | Count/items/quyền/progress cùng snapshot, lọc trước phân trang và task header/requirements cùng phiên bản |
| PST-DB10 | `TestProjectSetupHTTPPostgresDirectorPMLeadAndCanonicalDTO`, các test strict/session/body/fault tại HTTP; `TestProjectSetupApplicationCompositionAndRealChunkedLimits` tại server | 13 route/DTO/quyền/no-store/không Set-Cookie; 65536/65537 byte qua HTTP và giữ giới hạn cũ8KiB; transaction PG thật |
| PST-DB11 | Browser DATN-68/69 tại web README và lượt xuyên một dự án mới DATN-70 bên dưới | UI → HTTP → PG; refresh/deep link/quyền/stale/unknown/focus/375px theo từng ca ghi nhận |
| PST-DB12 | `TestProjectApplicationInventoryPreservesExistingRoutes`, `TestProjectSwaggerMatchesWiredOperations`, `TestProjectSwaggerDevAndMethodGate`; cleanup và runbook | Union58 operation:13 PST +5 auth +16 OAP +10 PCA +14 MSK; hai notification nằm trong PCA. Swagger chỉ dev, không mở operation thiếu dependency |

Race dùng adapter thật và test PG chạy lại theo cùng lệnh regression. Writer/fixture đổi state/frozen/trách nhiệm chỉ chứng minh guard, không thay adapter lifecycle/phân công. Lỗi trigger/socket/wrapper là fault kiểm soát, không outage vật lý. Tests frontend HTTP giả và kiểm tĩnh không được tính thành số luồng E2E.

### Lệnh chạy và kết quả

Các lệnh tại source DATN-70; runner ở checkout đang giữ state sở hữu. Không sao chép state/credential và không dùng DATABASE_URL/.env/Neon. Chạy một suite DB tại một thời điểm; browser harness chỉ bắt đầu sau suite kết thúc.

```sh
# Gốc source DATN-70
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration,projectuidemo ./cmd/server
node --test scripts/*.test.mjs
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node scripts/check-harness.mjs
git diff --check

# Tại web/ cùng source
pnpm check

# Checkout đang giữ state runner sở hữu
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-70-project-demo/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./db/seed -count=1 -timeout=5m
```

Khi chạy từ checkout đã chứa source bàn giao, có thể bỏ `-C` nếu đó cũng là checkout giữ state runner. Không chép các đường dẫn source của ticket cũ vào lệnh mới. Browser/fault và cleanup dùng lệnh tại web README, cùng frontend source và Origin127.0.0.1:5174.


### Kết quả kiểm ngày 07/12/2026

Môi trường: macOS arm64, Go1.27.4, Python3.9.6, Node24.15.0/pnpm11.19.0, PostgreSQL18 test owner `ai_staffing_test`, system-ID `7705732357505970219`. Các kiểm sau chạy trên cùng nguồn main76cee74, không có sửa code sản phẩm/migration/dependency trong DATN-70.

| Cổng | Kết quả thực chạy |
| --- | --- |
| Go vet/unit/build; tagged vet `integration,projectuidemo` | PASS |
| Regression PG tuần tự theo lệnh ở trên | PASS: migrations144.838s, repository296.328s, HTTP38.956s, server57.796s, localdev2.536s; `db/seed` báo không có test. Có auth/OAP/PCA/MSK/notifications và PST; không coi package không có test là bằng chứng seed runtime |
| `pnpm check` tại web/ | PASS340 frontend/model tests +15 harness tests; lint/format/typecheck/build đạt, không skip. Build còn cảnh báo chunk lớn hơn500KiB |
| `node --test scripts/*.test.mjs` | 74 PASS,2 SKIP do thiếu parser Mermaid local; không nhận hai ca skip là đã kiểm. PST không có Mermaid |
| Contract PST và Swagger kiểm riêng | 15 PASS; inventory union58 và dev/method/dependency gates còn được chạy trong Go/PG |
| Feature-plan, harness và diff | PASS tính nhất quán,620 nguồn; chỉ kiểm tĩnh |
| Root/case cleanup sau regression | `TestAuthRepositoryRootRemainsEmpty` PASS0.460s; check đúng PG18/owner và public_tables=0 |

Browser dùng in-app browser ở nền, frontend127.0.0.1:5174 → harness18080 → DB case PG18 thật; không mock HTTP. Các mutation qua UI, SQL chỉ đọc đối soát đúng dữ liệu tổng hợp trong case sở hữu duy nhất. Các tín hiệu điều khiển dùng harness PID do lượt này in ra, không sửa DB khác.

| Ca browser DATN-70 | Kết quả quan sát và đối soát |
| --- | --- |
| Hủy tạo dự án | Escape mở xác nhận bỏ nháp, Bỏ nháp trả focus nút Tạo dự án; SELECT xác nhận CANCEL-70 có0row |
| Một dự án mới đi đủ ba vai | Giám đốc tạo DEMO-1012/project5 chọn PM1002; PM102 chỉ định PTCM1003; PTCM103 tạo Backend và task API-01/task4. Reload giữ thông tin, PLANNING/PENDING_ASSIGNMENT và ngày project; Giám đốc không tự thành PM/PTCM |
| Task/requirements/reload | Tạo8.5 rồi sửa10.25 giờ, thêm tiêu chí; task còn cùng ID, không assignee và chưa đặt ngày task. Hai requirement ID7/8 giữ skill1/125, INTERMEDIATE/3/true và BASIC/2/false; PG/history/audit đúng actor. Skill125 chọn được từ danh mục nhiều trang |
| No-op và hai tab stale | Không đổi hiện thông báo no-op. Sau một tab sửa, tab giữ before cũ bị khóa Lưu; GET đối soát giữ10.25 và tên thật, không ghi nháp tab cũ. PG có đúng1audit TASK_SPEC_UPDATED cho lần sửa thực |
| PM tự kiêm rồi mất quyền sửa | PM tự chỉ định mình và mở form sửa. Tab khác chuyển PTCM về1003; lần lưu từ nháp cũ bị từ chối, editor bị dọn; GET đối soát mở detail/list chỉ đọc cho PM, không còn Sửa/Tạo. Nháp không được lưu. Nhánh GET200 capability mất độc lập trước mutation có unit/resource tests; không mô tả thành ca browser riêng |
| Mất PTCM kèm me503 | Đổi fixture trách nhiệm PST-MAIN bằng SIGUSR2 rồi lưu nháp: workspace/detail/editor bị dọn ngay, không chờ me thành công. Phục hồi chu kỳ về stage0/me bình thường trước đổi vai tiếp |
| Task không tồn tại | Deep link task_id999999 hiện lỗi không tìm thấy, không hiển thị nội dung task trước đó; GET thủ công là đường kiểm lại. Phản hồi GET trễ không phục hồi cache được kiểm resource tests, chưa chèn delay riêng trong browser |
| Fault PG/mất response | PST_UI_DB không lưu; UI yêu cầu đối soát và khóa gửi lại. PST_UI_LOST đóng response sau commit, GET thấy đúng1nhóm; không tự replay. PG xác nhận fault0row, lost1row và không có nháp bị từ chối |
| Vai ngoài dự án, limited, logout/Back | Employee/HR/Admin riêng có list0 và deep link bị từ chối. Limited đi về Đổi mật khẩu lần đầu, không thay credential. Logout rồi Back vẫn login |
| Focus và375px | Escape form rỗng trả focus Tạo nhóm; form có nháp yêu cầu xác nhận. Viewport thực375, document375 và dialog343px khi tạo task; không tràn ngang toàn trang. Keyboard qua browser API, không nhận đã kiểm phím/chuột native macOS |
| Swagger dev | Trang docs trên harness thật render đủ13operation PST. Inventory58/route/DTO/security kiểm bằng tests; việc render Swagger không thay bằng chứng Execute/PG |

Harness PASS480.561s (test body479.970s); đối soát5project/4task/36audit,1response bị đóng sau commit; không marker lỗi PG đã lưu và mỗi project/task đúng1history khởi tạo. Đây là số row fixture, không là số E2E. Root-empty sau browser PASS0.615s, check PG18/owner/public_tables=0 và không còn DB case. Vite/harness/tab test đã dừng, viewport đã reset.

Smoke môi trường demo sạch: chạy đúng `pnpm dev` từ web/ của DATN-70, FE5174/backend8080 và local DB tạm. Browser login Giám đốc/PM/PTCM local được, cả ba list dự án0; picker có LOCAL-006/007. Click ngoài form tạo dự án rỗng đóng dialog và trả focus Tạo dự án bằng input browser, không dispatch DOM event. Logout/Back về login. Lượt này chỉ kiểm startup/login/quyền nền, không mô tả thành lặp lại full flow task trên localdev; full flow ở harness phía trên. Sau Ctrl+C, root-empty PASS0.864s; check xác nhận PG18/owner, public_tables=0 và không còn DB case. FE/BE đã dừng, các cổng5174/8080/18080 đã nhả.

Các ca closed/frozen, task chéo URL, nhóm ở trang sau, background GET503 giữ nháp và Escape/outside bằng DOM events dùng lại bằng chứng DATN-68/69 cùng source code; phần test PG tương ứng chạy lại trong regression này. Không nhận fixture closed/frozen là adapter lifecycle/assignment. Chưa kiểm độc lập GET200 capability loss trước mutation hoặc GET delay trên browser; unit/resource bao phủ riêng các nhánh đó. Chưa kiểm mọi thiết bị, native macOS đầy đủ, DB/mạng outage vật lý, HTTPS/Neon/deploy/pentest toàn app.

Quân xác nhận đã tự test flow demo và thấy ổn ngày07/12/2026. Đây là kết quả người dùng báo, không bổ sung PASS cho từng ca lỗi hoặc phép kiểm chưa chạy.

Review nguồn và bằng chứng đã đối chiếu nghiệp vụ/FR, convention và mức chứng minh của từng ca. Hai lượt review độc lập đã kiểm lại mapping rollback/commit và kết quả cleanup sau sửa; không còn finding mở từ các lượt này. Review không thay kiểm runtime. Diff DATN-70 chỉ cập nhật sáu tài liệu hiện có.


## DATN-67 / PST-T05 — 13 API thiết lập dự án

Nền `main 5d6d9f6` sau PR #92/#93, schema `000008`. HTTP gọi các service/repository DATN-65/66, actor lấy từ phiên; handler không query DB. [Canonical PST](../../../docs/api/project-setup.openapi.json) là nguồn DTO, query, quyền và lỗi; [proposal mục 6](../../../docs/proposals/backend-project-setup.md#6-api-lỗi-và-orchestration) giữ ranh giới nghiệp vụ. Không thêm migration, dependency, biến môi trường hoặc endpoint ngoài 13 thao tác.

### Đầu vào cho DATN-68/69

| Nhóm | API |
|---|---|
| Dự án | GET/POST `/api/projects`, GET/PATCH `/api/projects/{id}` |
| Picker | GET `/api/project-manager-candidates`, GET `/api/projects/{id}/technical-lead-candidates` |
| Nhóm công việc | GET/POST `/api/projects/{id}/task-groups`, PATCH `/api/task-groups/{id}` |
| Task | GET/POST `/api/projects/{id}/tasks`, GET/PATCH `/api/tasks/{id}` |

Create trả 201, PATCH/no-op trả 200. Mọi response nghiệp vụ có no-store và không Set-Cookie; không thêm Idempotency-Key/replay. Quyền/capability hiện hành đi cùng projection đọc. Giám đốc xem thông tin tổng hợp, cấu trúc chỉ PM/PTCM đúng dự án. Picker giữ nhãn công tác nullable, không trả dữ liệu liên hệ. List là projection nhẹ; detail mới có nội dung đầy đủ và ngày gốc.

PATCH giữ raw `expected_before_values` từ GET và tập trường theo canonical; không gửi nguyên DTO có ID/labels làm before. `is_mandatory=false` hợp lệ nhưng khóa thiếu hoặc null không hợp lệ. Estimate là chuỗi decimal, response hai chữ số lẻ; ngày chỉ gửi khi tạo task. TaskDetail.project_id phải khớp URL workspace trước hiển thị hoặc mở form.

Sau `503 COMMIT_OUTCOME_UNKNOWN`, GET list/detail theo quyền để đối soát, không tự gửi lại create/PATCH hoặc đổi mã để né conflict. No-op không sinh audit, nhưng vẫn kiểm quyền/state/frozen. Error giữ envelope hiện hữu code/message và request_id optional trong canonical. Client cancellation thuần trước commit chỉ ghi DEBUG/ngắt response; DB timeout và commit chưa rõ vẫn trả lỗi/log riêng, không thành success.

Swagger chỉ dev, thêm nhóm `/docs/project-setup.openapi.json` từ canonical đã wire; router lắp cả hai service công bố 13 operation. Hai dependency có thể được lắp riêng trong test, chỉ xuất 6 operation dự án hoặc 7 operation cấu trúc. Các nhóm tài liệu và 45 operation cũ giữ nguyên; hai notification đã nằm trong PCA, không đếm thêm.

### Lệnh thực chạy và cleanup

Lệnh Go/Node tại source DATN-67; runner tại checkout đang giữ state sở hữu. Thay `-C` bằng source có DATN-67 nếu checkout khác; không copy state/credential, không dùng DATABASE_URL/.env/Neon.

```sh
cd /Users/quanjp/.codex/worktrees/datn-67-project-setup-api/ai-staffing
go vet ./...
go test ./... -count=1
go build ./...
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node --test scripts/check-project-contract.test.mjs scripts/check-swagger.test.mjs
node --test scripts/*.test.mjs
node scripts/check-harness.mjs
git diff --check

cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-67-project-setup-api/ai-staffing test -tags=integration -p 1 ./internal/transport/http ./cmd/server -run '^TestProject' -count=1 -timeout=5m
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-67-project-setup-api/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-67-project-setup-api/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
python3 scripts/authdb/manage.py check
```

Integration chỉ sau check xác nhận PG18/owner/system-ID, một suite DB tại một thời điểm. Mỗi test nâng schema qua migrations và tự dọn DB case. Guard cuối phải xác nhận DB gốc rỗng và không còn case, không dùng down để dọn rows.

### Ma trận PST-DB10 và mức bằng chứng

| Phần kiểm | Test thực và điều được chứng minh |
|---|---|
| 13 API, DTO, dữ liệu sau GET |`TestProjectSetupHTTPPostgresDirectorPMLeadAndCanonicalDTO`: Giám đốc tạo/chọn PM, PM chỉ định PTCM, PTCM nhóm/task/full PATCH, ID requirement còn lại, no-op/history/audit đúng actor; assert tập khóa DTO kể cả nested/null/false |
| Quyền và conflict | `TestProjectStructureHTTPPostgresResourceRightsAndTypedConflicts`: Director-only/PM/PTCM/Admin+HR, item ngoài quyền, stale/unique/reference/target/state/frozen/responsibility, PM tự kiêm và PTCM cũ mất quyền |
| Strict JSON/query/Unicode | `TestProjectSetupHTTPPostgresStrictInputLeavesDataUnchanged`: duplicate/escaped duplicate/nested unknown, null/thiếu bool, UTF-8 lỗi/NUL/surrogate, decimal/date/query/ID; so toàn bộ rows trong 7 bảng setup/history/audit trước/sau lỗi trong bộ nhớ |
| Body và mutation protection | `TestProjectSetupHTTPPostgresBodyMediaAndMutationProtection`: cả 6 mutation với 65536/65537 byte không Content-Length, media/encoding/Origin/CSRF sai không ghi; no-store/không Set-Cookie |
| Phiên hiện hành | `TestProjectSetupHTTPPostgresAllThirteenRoutesRespectSessionGate`: 13 route từ chối thiếu cookie/limited, mất DIRECTOR và phiên bị thu hồi không giữ quyền |
| Lỗi lưu/đối soát | `TestProjectSetupHTTPPostgresTimeoutUnknownCommitAndRollback`: lock timeout trả 503, project/task đã commit nhưng mất xác nhận→COMMIT_OUTCOME_UNKNOWN và GET đối soát; trigger lỗi history/audit rollback, không tự retry |
| Composition/socket HTTP | `TestProjectSetupApplicationCompositionAndRealChunkedLimits` tại cmd/server: 13 route qua composition thật, actor user_id≠employee_id, PM=PTCM; HTTP chunked qua socket thật kiểm PST 65536/65537 và department 8192/8193, đối chiếu DB không ghi khi 413 |
| Inventory/Swagger | `TestProjectApplicationInventoryPreservesExistingRoutes`, `TestProjectSwaggerMatchesWiredOperations`, `TestProjectSwaggerDevAndMethodGate`: union canonical/router/Swagger 58 method/path (45 cũ + 13 PST), docs chỉ dev và chỉ operation có dependency |
| Unit/kiểm tĩnh | `TestProjectJSON*`, `TestProjectTaskJSON*`, `TestProjectQueryAllowlist`, `TestProjectTaskStandardUnicodePayloadFitsBodyLimit`, `TestProjectHTTPGatePrecedesParsingAndActorComesFromSession`, `TestProjectHTTPErrorMapping` và nhánh project setup trong `TestRequestCancellationErrorMapping`; contract/Swagger Node kiểm nguồn/bootstrap, không thay HTTP/PG/browser |

Kiểm ngày 06/12/2026: Go 1.27.4 darwin/arm64, Node 26.14.0, Python 3.9.6, PostgreSQL 18 test sở hữu. Go vet/test/build đạt. Nhóm HTTP/PG PST đạt: transport 4.564s và server 1.295s. Node toàn bộ 76 test: 74 đạt, 2 skip cần parser Mermaid local (PST không có Mermaid); 15 kiểm contract PST/Swagger đạt, không skip. Regression PG đầy đủ đạt tuần tự: migrations 38.372s, repository 98.399s, HTTP 16.728s, server 36.419s, gồm auth/OAP/PCA/MSK và các ca PST đã merge. Guard cleanup đạt 0.504s; check cuối xác nhận đúng PG18/owner/system-ID, public_tables=0 và không còn DB case bỏ lại. Bộ kiểm thiết kế, harness 600 nguồn và diff check đạt; đây là kiểm tĩnh, không thay runtime. Tự review và hai lượt review độc lập đã đối chiếu code, nghiệp vụ, convention và bằng chứng; không còn finding mở trong phạm vi này. Review nguồn không thay kiểm runtime.

### Giới hạn bàn giao

PST-DB10 là bằng chứng HTTP/PG; kiểm UI và browser Giám đốc→PM→PTCM thuộc DATN-68/69/70. Chưa có bộ fixture local PST để người dùng demo UI. Không nhận FR UI đã hoàn thành hoặc toàn D04 từ API này; FR-031/032/037/039 giữ Partial theo proposal. Guard PTCM với assignment legacy giữ giới hạn đã bàn giao ở DATN-65.

Skill fixture trong kiểm HTTP chỉ cung cấp catalog; race catalog–task dùng hai adapter thật đã có tại DATN-66 và được chạy lại trong regression repository. Frozen/assignee/state ghi trực tiếp là fixture kiểm guard, không là adapter phân công/Start. Mất xác nhận dùng wrapper sau Commit PG thật, lỗi lưu dùng trigger và timeout dùng khóa hai connection; đây là fault kiểm soát, không outage DB/mạng vật lý. Budget Unicode/escape lớn nhất của full PATCH được kiểm unit; HTTP/PG kiểm raw byte boundary riêng. Chưa kiểm browser Swagger, Neon/HTTPS/deploy/pentest hoặc tất cả tổ hợp thiết bị/quyền.


## DATN-65 / PST-T03 — Tạo, tra cứu dự án và chỉ định PTCM

Nền triển khai: main `8121789` sau PR #91, schema `000008`. Nguồn nghiệp vụ là [proposal PST](../../../docs/proposals/backend-project-setup.md) mục5–7, [SQL/test plan](../../../docs/proposals/backend-project-setup-sql-plan.md) mục3–5 và canonical PST. Đây là bàn giao service/ports/PostgreSQL, chưa nối HTTP hoặc UI; 13 operation PST vẫn planned.

### Ports và hành vi cho task tiếp nhận

`internal/service/projectsetup` cung cấp `List`, `Detail`, `Candidates`, `Create`, `Appoint`; adapter là `postgres.NewProjectRepository`. Tầng HTTP lấy ActorID từ phiên và gọi service, không query DB. `Candidates` dùng ProjectID=0 cho picker PM, ID dự án dương cho picker PTCM. `List` hỗ trợ q/status/page/page_size; count, items, capability và quyền cùng snapshot. Tìm q là literal, sort ID tăng; dự án ngoài quyền không được tính vào total.

Giám đốc đọc thông tin/progress mọi dự án, không có quyền cấu trúc từ role này. PM/PTCM chỉ đọc dự án của mình; chỉ PM hiện hành chỉ định PTCM khi PLANNING/IN_PROGRESS. Picker trả nhận diện và tên công tác tối thiểu, không email/phone/address. Project mới PLANNING, chưa có PTCM, ngày gốc bằng cặp ngày tạo; project và initial history cùng transaction, actor là user_id. Đổi PTCM và audit cùng transaction, không đổi PM/phân công. No-op vẫn kiểm quyền, trạng thái và eligibility nhưng không tạo audit.

Guard PTCM từ chối người đang giữ task mở hoặc có bất kỳ assignment legacy trong dự án. Đây là giới hạn tạm theo SQL plan, không xác nhận toàn FR-031 hoặc kiểm được đóng góp cũ đã kết thúc. Không query bảng submission chưa có.

Các lỗi dùng `errors.Is`: validation/quyền/not-found/stale/state/candidate/responsibility/unique, unavailable, persistence và `ErrCommitUnknown`. Khi kết quả có `ErrCommitUnknown`, ưu tiên nhánh đối soát GET; không trả success hoặc tự gọi lại Create/Appoint. Caller cancellation trước commit được giữ riêng, timeout nội bộ có `ErrUnavailable`; không biến cancellation thành lỗi DB chung.

### Chạy và dọn

Go và kiểm tĩnh chạy tại source DATN-65. Runner chạy tại checkout đang giữ state sở hữu; thay đường dẫn source nếu đổi worktree, không copy credential/state.

```sh
cd /Users/quanjp/.codex/worktrees/datn-65-project-use-cases/ai-staffing
go vet ./...
go test ./... -count=1
go build ./...
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check

cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-65-project-use-cases/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-65-project-use-cases/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
python3 scripts/authdb/manage.py check
```

Chỉ chạy một suite DB tại một thời điểm, sau khi check xác nhận PG18/owner/system-ID. Mỗi test tạo/dọn DB case; guard cuối xác nhận DB gốc rỗng và không còn case. Không dùng DATABASE_URL/.env/Neon hoặc down để dọn dữ liệu.

### Ma trận kiểm và kết quả

| Phạm vi | Test PostgreSQL thực |
|---|---|
| PST-DB04 | `TestProjectCreateVisibilityCandidatesAndProgress`, `TestProjectConcurrentCodeAndAppointStale`, `TestProjectCurrentActorAndCandidateUnderLocks`, `TestProjectParticipantLinkageAndPMRecheck`: create/history/progress, code phân biệt hoa, unique race, user≠employee, actor/candidate đổi role/status/cờ/linkage |
| PST-DB05 | `TestProjectAppointNoopStaleStateAndResponsibility`, `TestProjectAppointNoopStillRequiresEligibleTarget`, các ca appointment trong hai test concurrency/linkage trên: self/replacement/null-before/stale/state/no-op, candidate locked/limited/inactive, guard task/assignment và actor audit |
| PST-DB09 | `TestProjectListStatusAndReadSnapshot`, `TestProjectResponsibilityFilteredBeforePagination` và projection trong create test: status/q literal/page rỗng, quyền trước count/page, snapshot capability/items/eligibility, nhãn công tác nullable và không PII ngoài mục đích |
| Atomicity/lỗi | `TestProjectWriteFaultsRollbackAtomically`, `TestProjectCommitOutcomesAndNoRetry`, `TestProjectLockTimeoutAndCallerCancellation`: lỗi project/history/update/audit, rollback xác định, commit không được xác nhận, timeout và caller cancellation |

Kết quả thực ngày06/12/2026 trên Go1.27.4 darwin/arm64, Node24.15.0, Python3.9.6 và PG18 test sở hữu: Go vet/test/build đạt. Suite PG đầy đủ đạt tuần tự: migrations44.310s, repository88.841s, HTTP11.739s, server35.462s; gồm regression auth/OAP/PCA/MSK. Bộ kiểm thiết kế/contract đạt59, skip2 ca cần parser Mermaid local; PST không có sơ đồ Mermaid. Đây là kiểm tĩnh, không thay PG. Harness kiểm580 nguồn đạt; `git diff --check` đạt. Guard cleanup chung đạt0.596s sau khi cả hai suite và bản ghép kết thúc; check cuối xác nhận PG18/owner đúng, public_tables=0 và không còn DB case bỏ lại.

Race dùng hai connection/barrier hoặc lock observer, không random sleep. Vị trí NULL được dựng bằng nới NOT NULL chỉ trong DB case để kiểm projection legacy, không nói head8 mặc định cho phép position NULL. Task/assignment fixtures và writer đổi PM chỉ kiểm progress/guard/recheck, không là bằng chứng adapter phân công. Trigger fault và wrapper trả mất xác nhận sau commit PG thật là lỗi kiểm soát, không phải outage vật lý. Không in SQL/credential hoặc dữ liệu cá nhân thật.

Bản ghép hai nhánh được dựng từ main cùng các file mới, kiểm hai file common byte-identical và áp cả hai patch runbook không xung đột. Integration compile bản ghép đạt; nhóm `^TestProject` trên PG thật đạt15.943s. Lệnh thực bổ sung tại checkout runner:

```sh
python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-65-66-lcl5d_2k test -tags=integration -p 1 ./internal/repository/postgres -run '^TestProject' -count=1 -timeout=3m
```

Đường dẫn này là snapshot kiểm chung của lượt bàn giao; sau khi ghép source có thể thay `-C` bằng checkout chứa cả hai ticket. Không coi compile hoặc phép kiểm này là luồng HTTP/browser.

Tự review và review độc lập đã khép thiếu status filter và hai gap regression về phân trang theo quyền/no-op eligibility. Chưa có HTTP/browser PST, assignment writer, Neon/HTTPS/deploy hoặc UI đọc audit/history. FR-031 vẫn Partial; Git/Jira được bàn giao khi người dùng yêu cầu, không tự chuyển Done.


## DATN-64 / PST-T02 — Schema thiết lập dự án và task

Nguồn: [SQL/test plan PST mục 1–2/6](../../../docs/proposals/backend-project-setup-sql-plan.md), [proposal](../../../docs/proposals/backend-project-setup.md) và main `688982b` sau PR #90. Migration `000008_project_setup` chỉ nâng tự động khi toàn miền D04 rỗng; dữ liệu auth/OAP/PCA/MSK được giữ. Các migration 000001–000007 giữ nguyên.

### Cách nâng, kiểm và dọn

CLI migrate, localdev và runner integration đều dùng preflight PST. Trước khi ghi dirty, preflight đọc snapshot schema/data ở head7 sạch khi up, head8 sạch khi down; DDL kiểm lại cùng guard dưới khóa bảng. Manifest trong SQL mô tả columns/types/defaults/nullability/identity/collation, constraints/indexes/triggers, FK vào miền D04, enum và definition Unicode validator đang tái sử dụng. Dependency lạ hoặc dữ liệu dự án, lịch sử, audit/notification/key liên quan D04 đều yêu cầu review mapping. Không tự sửa/gộp/xóa dữ liệu, không force version.

Up thêm PTCM, ngày gốc và lịch sử dự án; task có nhóm cùng project, tiêu chí nghiệm thu/ngày gốc/dấu mốc khóa; trọng số `SMALLINT` 1–5 và `is_mandatory` không default. Actor lịch sử là user_id, khác employee_id. Thay enum task trong cùng transaction, giữ type `change_source` cho work_logs. Không thêm bảng submission, assignment writer, endpoint hoặc UI.

Chạy bằng runner tại checkout đang giữ state sở hữu. Các lệnh dưới dùng source DATN-64; thay đường dẫn source khi đã bàn giao sang checkout khác. Không copy state/credential, không dùng DATABASE_URL/.env/Neon, không chạy hai suite DB cùng lúc.

```sh
# Tại gốc source DATN-64
go vet ./...
go test ./... -count=1
go build ./...

# Tại checkout giữ state runner
cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
python3 scripts/authdb/manage.py check
```

Mỗi test tự tạo/dọn DB case thuộc runner; guard cuối xác nhận DB gốc rỗng và không còn case bỏ lại. Không dùng down để dọn rows. Down chỉ hợp lệ trên DB case hy sinh có toàn D04 rỗng, khôi phục schema head7 chứ không phục hồi dữ liệu. Nếu preflight từ chối, version/dirty không đổi. Ở các ca fault/guard DDL đã kiểm sau preflight, schema/data rollback nhưng driver giữ dirty8 khi up hoặc dirty7 khi down. Khi gặp lỗi thực, kiểm cả schema lẫn metadata trước khi xử lý; không force/retry tự động.

Các lệnh kiểm tĩnh đã chạy tại gốc source, theo [SQL plan mục8](../../../docs/proposals/backend-project-setup-sql-plan.md#8-lệnh-kiểm-và-bàn-giao):

```sh
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

### Bằng chứng và giới hạn

| Ca | Test thực trong `migrations/pst_integration_test.go` |
|---|---|
| PST-DB01 | `TestPSTEmptyDownUpAndHistoricalSchema`, `TestPSTUpgradePreservesExistingDomainsAndActorLinkage`, `TestPSTConstraintsDatesUnicodeAndForeignKeys`: up qua lịch sử, bảo toàn các miền trước và user≠employee, enum/Unicode/date/type/unique/FK/index |
| PST-DB02 | `TestPSTPreflightRefusesDataDriftAndDependenciesBeforeDirty`, `TestPSTLegacyGraphRefusalPreservesEveryDataKind`, `TestPSTDDLFailureAndPostPreflightGuard`: từ chối legacy/drift/dependency, giữ dữ liệu/schema, chen project sau preflight bằng hai connection/barrier |
| PST-DB03 | `TestPSTEmptyDownUpAndHistoricalSchema`, `TestPSTDownRefusesDataAndUnreviewedDependency`, `TestPSTDownDDLFailureRollsBack`, `TestPSTDownPostPreflightGuard`: down/up rỗng, từ chối dữ liệu/history/audit/key/notification, rollback schema/data và kiểm metadata dirty riêng |

Môi trường kiểm ngày 06/12/2026: Go 1.27.4 darwin/arm64, Node 24.15.0, Python 3.9.6, PostgreSQL 18 test sở hữu. Go vet/unit/build đã đạt. Bộ kiểm thiết kế PST và 61 tests tĩnh đạt 59, không lỗi; 2 test Mermaid skip do máy thiếu parser local (PST không có Mermaid). Harness 571 nguồn và diff check đạt. Regression PG chạy tuần tự đủ 6 package đạt: migrations 39.383s, repository 83.518s, HTTP 12.562s, server 35.934s, localdev 0.950s, seed 1.111s; gồm auth/OAP/PCA/MSK và PST-DB01–03. Ca down có dữ liệu chen sau preflight bổ sung sau suite đạt 0.944s. Guard root/case cleanup đạt 0.476s; check cuối xác nhận PG18 đúng owner, `public_tables=0`, không còn DB case bỏ lại.

Lệnh focused bổ sung đã chạy tại checkout giữ state runner:

```sh
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-60-skill-notifications/ai-staffing test -tags=integration -p 1 ./migrations -run '^TestPSTDownPostPreflightGuard$' -count=1 -timeout=1m
```

Tự review và sub-agent review đã đối chiếu nghiệp vụ, DDL up/down, Go/consumer, convention và bằng chứng. Đã bổ sung guard/regression cho validator Unicode bị drift và dependency enum/array/row type; sửa assertion metadata không giữ OID enum cũ sau type replacement. Lượt review nguồn cuối không còn finding chặn. Review nguồn không thay kết quả PG ở trên.

Các phép kiểm fault dùng lỗi chia0 và advisory barrier có kiểm soát trên DB case, không phải outage vật lý. Snapshot dữ liệu chỉ so trong bộ nhớ; không xuất hash/credential/PII. Invariant tối thiểu một requirement, estimate scale trước cast, ngày task nằm trong project và quyền/trách nhiệm thuộc transaction T03/T04; schema không thay các kiểm tra đó.

Seed/localdev dùng head8 nhưng giữ tài khoản/dữ liệu demo trước đó; seed không tạo D04. Fixture có trách nhiệm PM-only/PTCM-only/kiêm nhiệm cần bổ sung khi triển khai T03/T04, chưa có fixture/UI D04 để demo. Chưa chạy API/browser D04, chưa nâng DB chứa project legacy, Neon/HTTPS/deploy hoặc phục hồi dữ liệu production. Canonical 13 operation vẫn planned; không nhận FR hoặc task kế tiếp đã hoàn thành từ migration.


## DATN-66 / PST-T04 — Nhóm công việc và đặc tả task trước phân công

Nền triển khai: main `8121789` sau PR #91, schema `000008`. Nguồn là [proposal PST](../../../docs/proposals/backend-project-setup.md) mục5.2–7, [SQL/test plan](../../../docs/proposals/backend-project-setup-sql-plan.md) mục3–5 và canonical PST. Service/ports nằm tại `internal/service/projectstructure`; adapter là `postgres.NewProjectStructureRepository`. Hai file common PST giống hệt DATN-65 để các nhánh dùng cùng lỗi, quyền actor và giao thức khóa; không yêu cầu code use case DATN-65 để build riêng nhánh này.

### Hành vi và đầu vào cho tầng HTTP

Ports gồm Groups/CreateGroup/UpdateGroup và Tasks/Task/CreateTask/UpdateTask. List/create cần ProjectID; item GET/PATCH có thể để ProjectID=0 để adapter suy từ ID nhóm/task rồi kiểm quyền. Handler không cần query DB. Danh sách task hỗ trợ q/status/group/page; danh sách nhóm hỗ trợ q/page. Item DTO HTTP và query allowlist thuộc DATN-67, chưa có endpoint PST trong ticket này.

Chỉ PM/PTCM đúng dự án được đọc cấu trúc; chỉ PTCM ghi khi dự án PLANNING/IN_PROGRESS. Giám đốc không được mở cấu trúc chỉ từ role DIRECTOR. Mutation khóa users → employees → project → categories → skills → groups → tasks → requirements; catalog giữ KEY SHARE. Nhóm có thể rỗng, sửa giữ ID/project. Task tạo PENDING_ASSIGNMENT cùng requirements và initial history, không assignee hoặc audit trùng lịch sử tạo.

PATCH dùng full before/changes, giữ raw before và so requirements theo tập skill_id/level/weight/mandatory, không theo label/array order/task_req_id. Sửa giữ ID requirement còn lại, chỉ xóa/thêm dòng thực sự đổi. Chỉ sửa task PENDING_ASSIGNMENT, chưa first_assigned_at và chưa có assignment. No-op vẫn kiểm quyền/state/frozen nhưng không audit. Task update và audit nguyên tử; không sửa ngày/status/assignee qua đặc tả.

Estimate là chuỗi decimal, không float hoặc làm tròn; response chuẩn hai số lẻ. Ngày cùng NULL hoặc đủ cặp trong khoảng dự án; ngày gốc chụp lúc tạo. Weight là số nguyên1–5, mandatory tường minh, ít nhất1 và tối đa50 kỹ năng khác nhau. Không dùng weight để chốt công thức phân công. Nhãn kỹ năng/nhóm là tên hiện hành; read header/requirements/count/items cùng snapshot. Timeout/cancellation và commit chưa rõ dùng lỗi chung PST; `ErrCommitUnknown` yêu cầu GET đối soát, không tự gửi lại mutation.

### Chạy và dọn

```sh
cd /Users/quanjp/.codex/worktrees/datn-66-project-structure/ai-staffing
go vet ./...
go test ./... -count=1
go build ./...
node scripts/check-feature-plan.mjs --proposal docs/proposals/backend-project-setup.md --tickets docs/proposals/backend-project-setup-tickets.md --openapi docs/api/project-setup.openapi.json --sql-plan docs/proposals/backend-project-setup-sql-plan.md --source .claude/docs/project_task_assignment_workflow.md --source docs/product/functional-requirements.md
node --test scripts/check-feature-plan.test.mjs scripts/check-manual-skills-contract.test.mjs scripts/check-profile-contract.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check

cd /Users/quanjp/Projects/ai-staffing
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-66-project-structure/ai-staffing test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-66-project-structure/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
python3 scripts/authdb/manage.py check
```

Thay đường dẫn source khi đổi checkout; state/credential runner giữ nguyên nơi sở hữu. Chỉ chạy một suite PG tại một thời điểm sau check PG18/owner/system-ID. Mỗi test tự tạo/dọn DB case; không fallback DATABASE_URL/.env/Neon hoặc down để xóa dữ liệu.

### Ma trận kiểm

| Phạm vi | Test PostgreSQL thực |
|---|---|
| PST-DB06 | `TestProjectStructureCreateEditAndIdentity`, `TestProjectStructureRightsFiltersAndReferences`: group/task create/edit, initial actor history, requirement ID, no-op/stale, reference/date và unique. Unit kiểm Unicode, calendar, decimal, requirements và kích thước payload chuẩn; không nhận là kiểm raw body HTTP |
| PST-DB07 | `TestProjectStructureConcurrentStale`, `TestProjectStructureRechecksLeadAndTimeout`, `TestProjectStructureFrozenAndCatalogLabels`: stale hai connection, đổi PTCM/limited dưới khóa, state/frozen và nhãn danh mục không gây stale giả |
| PST-DB08 | `TestProjectStructureRaceActualCatalogDelete`: adapter MSK delete và adapter PST task create/update thật, hai thứ tự mỗi thao tác, hai connection/barrier/lock observer. `TestProjectStructureCategoryMoveAfterReferenceSnapshot`: actual catalog Update chuyển nhóm sau snapshot, create/update trả reference conflict và không ghi nửa chừng |
| PST-DB09 | `TestProjectStructureReadSnapshot`, `TestProjectStructureDetailRequirementsShareSnapshot`, nhóm rights/filter: count/items/quyền cùng snapshot, header/requirements giữ cùng phiên bản khi writer UpdateTask thật commit giữa hai query, status/group/literal/page rỗng |
| Atomicity/lỗi | `TestProjectStructureAtomicWritesAndCommit`, `TestProjectStructureUpdateRollbackAtEveryWrite`: fault create/history/requirements/group/audit; update task, xóa/sửa/thêm requirements và audit rollback toàn bộ; known rollback, commit đã lưu nhưng mất xác nhận và caller cancellation |

Project/assignment và writer thay trách nhiệm trong fixture chỉ kiểm quyền/guard hiện có, không chứng minh adapter project/assignment liên thông. Không có adapter assignment hoặc Start trong ticket này. Trigger fault và wrapper mất xác nhận commit là lỗi kiểm soát trên PostgreSQL thật, không thay outage vật lý. READ ONLY REPEATABLE READ bảo vệ toàn projection; mutation giữ project lock tới commit. Không thêm dependency, migration, HTTP route hoặc UI.

### Kết quả lượt kiểm ngày06/12/2026

Go1.27.4 darwin/arm64, Node24.15.0, Python3.9.6, PG18 test đã xác minh sở hữu. Go vet/test/build đạt. Suite PG đầy đủ đạt tuần tự: migrations37.403s, repository89.082s, HTTP12.240s, server35.502s, gồm auth/OAP/PCA/MSK regression. Bộ kiểm thiết kế/contract đạt59, skip2 ca cần parser Mermaid local; PST không có sơ đồ Mermaid. Harness kiểm580 nguồn và `git diff --check` đạt; đây là kiểm tĩnh, không thay PG.

Bản ghép DATN-65/66 từ main và các file mới đã compile integration; nhóm `^TestProject` đạt15.943s trên PG. Hai file common byte-identical, cả hai patch runbook áp được cùng source. Lệnh thực tại checkout runner:

```sh
python3 scripts/authdb/manage.py run -- go -C /private/tmp/ai-staffing-DATN-65-66-lcl5d_2k test -tags=integration -p 1 ./internal/repository/postgres -run '^TestProject' -count=1 -timeout=3m
python3 scripts/authdb/manage.py run -- go -C /Users/quanjp/.codex/worktrees/datn-65-project-use-cases/ai-staffing test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
python3 scripts/authdb/manage.py check
```

Snapshot tạm dùng cho kiểm chung; khi chạy lại đổi `-C` sang checkout chứa cả hai ticket. Guard cleanup chung sau các suite đạt0.596s; check cuối xác nhận PG18/owner đúng, public_tables=0 và không còn DB case bỏ lại. Không nhận phép kiểm bản ghép là HTTP/browser PST.

Review nguồn và review chéo độc lập đã đối chiếu status filter, doc comment, snapshot chi tiết và category move; không còn finding chặn. FR-032/037/039 giữ Partial theo phần trước phân công, không nhận FR-040, scorer, assignment/execution, HTTP/browser, Neon/HTTPS/deploy hoặc audit-read UI.

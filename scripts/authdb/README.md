# PostgreSQL test cho auth — DATN-6 / AUTH-T05

## DATN-70 / PST-T08 — Bàn giao thiết lập dự án ngày 10/12

Nguồn kiểm: main `76cee74b4f0c15c510fb49d92c9b4cc4c8d0aa49`, đã ghép PR95/96 và các backend DATN-64–67; schema repo `000008`. [Kịch bản demo và tài khoản](../../docs/api/auth-runbook.md#12-datn-70--pst-t08--demo-thiết-lập-dự-án-ngày-10122026), [phạm vi FR](../../docs/proposals/backend-project-setup.md#8-kiểm-chứng-và-fr-coverage) và [harness UI](../../web/README.md#datn-6869--ui-dự-án-và-cấu-trúc-server) giữ nguồn tương ứng. Kết quả thực chạy và giới hạn ở dưới; ma trận liên kết test, không dùng số lượng test thay số luồng E2E.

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

Nền `main 5d6d9f6` sau PR #92/#93, schema `000008`. HTTP gọi các service/repository DATN-65/66, actor lấy từ phiên; handler không query DB. [Canonical PST](../../docs/api/project-setup.openapi.json) là nguồn DTO, query, quyền và lỗi; [proposal mục 6](../../docs/proposals/backend-project-setup.md#6-api-lỗi-và-orchestration) giữ ranh giới nghiệp vụ. Không thêm migration, dependency, biến môi trường hoặc endpoint ngoài 13 thao tác.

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

Nền triển khai: main `8121789` sau PR #91, schema `000008`. Nguồn nghiệp vụ là [proposal PST](../../docs/proposals/backend-project-setup.md) mục5–7, [SQL/test plan](../../docs/proposals/backend-project-setup-sql-plan.md) mục3–5 và canonical PST. Đây là bàn giao service/ports/PostgreSQL, chưa nối HTTP hoặc UI; 13 operation PST vẫn planned.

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

Nguồn: [SQL/test plan PST mục 1–2/6](../../docs/proposals/backend-project-setup-sql-plan.md), [proposal](../../docs/proposals/backend-project-setup.md) và main `688982b` sau PR #90. Migration `000008_project_setup` chỉ nâng tự động khi toàn miền D04 rỗng; dữ liệu auth/OAP/PCA/MSK được giữ. Các migration 000001–000007 giữ nguyên.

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

Các lệnh kiểm tĩnh đã chạy tại gốc source, theo [SQL plan mục8](../../docs/proposals/backend-project-setup-sql-plan.md#8-lệnh-kiểm-và-bàn-giao):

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

Nền triển khai: main `8121789` sau PR #91, schema `000008`. Nguồn là [proposal PST](../../docs/proposals/backend-project-setup.md) mục5.2–7, [SQL/test plan](../../docs/proposals/backend-project-setup-sql-plan.md) mục3–5 và canonical PST. Service/ports nằm tại `internal/service/projectstructure`; adapter là `postgres.NewProjectStructureRepository`. Hai file common PST giống hệt DATN-65 để các nhánh dùng cùng lỗi, quyền actor và giao thức khóa; không yêu cầu code use case DATN-65 để build riêng nhánh này.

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

## DATN-61 / MSK-T12 — Ma trận bàn giao kỹ năng

Nguồn kiểm: `main 6ee263b` đã merge PR78, diff DATN-61; Go1.27.4 darwin/arm64, Node24.15.0/pnpm11.19.0, PostgreSQL18 test sở hữu. [Runbook phần11](../../docs/api/auth-runbook.md#11-datn-61--msk-t12--demo-kỹ-năng-ngày03122026) giữ tài khoản, flow báo cáo, cách chạy/dọn. Ma trận dưới ánh xạ yêu cầu sang test thực; kết quả thực chạy của lượt này ghi riêng, không suy PASS từ tên test hoặc review nguồn.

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

Nguồn: [proposal MSK mục 6.3–6.4/7](../../docs/proposals/backend-manual-skills.md#63-thông-báo), [canonical notifications PCA](../../docs/api/profile-change-approval.openapi.json) và [brief UI](../../web/README.md#brief-datn-60--msk-t11--thông-báo-kỹ-năng). UI dùng lại panel PCA và API thông báo hiện có; GET chi tiết được phép rồi mới mở/read, không suy quyền từ thông báo hoặc URL. Không gửi Gmail, không polling và không thêm endpoint sản phẩm.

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

Nguồn: [proposal MSK mục 6–7](../../docs/proposals/backend-manual-skills.md#6-contract-hành-vi), [canonical MSK](../../docs/api/manual-skills.openapi.json) và [harness opt-in](../../cmd/server/skill_request_ui_demo_test.go). Harness dùng composition root/API/service/adapter PostgreSQL thật, không gửi Gmail. Đây là cách kiểm riêng; `pnpm dev` không bật marker hoặc signal fault này.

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

Mở `http://127.0.0.1:5175/login`. Bản riêng DATN-58 chỉ có self UI, bản riêng DATN-59 chỉ có review UI; dùng bản ghép để kiểm xuyên hai vai. Dependency FE dùng pnpm/lockfile theo [web README](../../web/README.md), không thêm package để chạy harness.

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

Nguồn: [MSK mục 5–6.2](../../docs/proposals/backend-manual-skills.md), [canonical MSK](../../docs/api/manual-skills.openapi.json), [SQL/test plan mục 3/5/7](../../docs/proposals/backend-manual-skills-sql-plan.md). Tám API nhóm kỹ năng/kỹ năng cho mọi phiên thường đọc, chỉ Giám đốc ghi; mutation kiểm lại quyền dưới khóa và ghi audit cùng transaction. Không thêm migration hoặc dependency.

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

Nguồn: [proposal MSK mục 4–5/10](../../docs/proposals/backend-manual-skills.md), [SQL/test plan mục 1–4/6–8](../../docs/proposals/backend-manual-skills-sql-plan.md). Nhánh từ `main 4b4971d` sau PR #67. Migration tiến thêm `000007_manual_skills`; SQL 000001–000006 giữ nguyên.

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

## DATN-48 / PCA-T12 — tiếp nối UI HR

Suite PG18 sở hữu chạy lại tuần tự ngày25/11 trên worktree DATN-48 từ main750cae4: migrations124.346s, repository170.034s, HTTP25.425s, server63.223s PASS. Lệnh và bằng chứng đúng tầng tại [runbook F4 phần9](../../docs/api/auth-runbook.md#9-datn-48--pca-t12--ui-hr-hồ-sơ-hành-chính). `TestAdministrativeProfileRaceActualApprove` và `TestAdministrativeProfileRaceApproveBeforeDirect` dùng hai adapter direct edit/Approve thật, cả hai thứ tự và cùng/khác trường; khép phần kiểm lại PCA-DB11 ở tầng PG, không nhận writer có kiểm soát là approve.

Harness `TestProfileUIDemoServer` thêm fixture Admin-only, marker `PCA48_DB` (trigger PG57014) và `PCA48_LOST` (commit200 rồi đóng socket), chỉ opt-in `integration,profileuidemo`. Lượt browser chỉ chạy save/reload/stale, chưa dùng marker, nên không ghi fault browser PASS. Harness hết40phút/dọn PASS2402.079s,2 audit đúng actor HR,0 request/notification; guard26/11 sau cleanup PG18 owner/system-ID/public_tables0 đạt. Lượt agent ban đầu chưa đủ nghiệm thu UI vì browser mất khả dụng. Tiếp nối26/11, Quân xác nhận tự kiểm các nhóm browser còn chặn theo hướng dẫn đều PASS và cleanup PASS; evidence được ghi riêng ở runbook F4, không nhận đó là agent rerun PG hoặc tự đặt số bản ghi. Đủ phạm vi FR-012 bàn giao/merge, không tự Done, tác động schema/Neon hoặc nhận FR-013.

## DATN-47 / PCA-T11 — API HR sửa trực tiếp hồ sơ

Phạm vi F4 theo [proposal PCA](../../docs/proposals/backend-profile-change-approval.md), [OpenAPI canonical](../../docs/api/profile-change-approval.openapi.json) và SQL plan mục9.4. Ba API HR giữ projection riêng; không mở rộng GET self hoặc quyền Admin-only. DATN-48 tiếp nhận UI; không coi kết quả API là bằng chứng browser.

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

Snapshot main2278de8 đã ghép F1–F3. Kịch bản/bằng chứng browser, lệnh/môi trường/FR và giới hạn tại [runbook PCA phần8](../../docs/api/auth-runbook.md#8-datn-46--pca-t10--demo-hồ-sơ-ngày26112026). Bảng này nối ma trận [SQL plan PCA mục6](../../docs/proposals/backend-profile-change-approval-sql-plan.md#6-ma-trận-kiểm-chứng-dự-kiến) tới test hiện hữu; không thay contract hoặc nhân bản test thành task mới.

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

Nguồn SQL/mapping/fixture và phạm vi: [proposal mục 6.1.7](../../docs/proposals/backend-auth-session-implementation.md#617-bàn-giao-môi-trường-và-kế-hoạch-dữ-liệu--datn-6--auth-t05-08112026). Đây là công cụ local dành riêng cho test, không phải server/runner migration production.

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

`pnpm dev` tại web gọi [runner local](../dev.py), tái dùng guard Docker/owner/cluster ở module này để dựng DB ngẫu nhiên `auth_dev_*` riêng. `cmd/localdev` chạy HTTP auth thực liên tục đến Ctrl+C và chỉ dọn DB vừa tạo; không dùng `auth_case_*` hoặc nạp fixture test làm runtime. DB gốc vẫn0bảng; kiểm thử `auth_case_*` và localdev không dùng chung dữ liệu. Không tự quét DB còn lại sau crash. Các lệnh `stop`/`destroy` bên dưới sẽ ngắt cả localdev đang dùng cluster; cần dừng `pnpm dev` trước, không chạy destroy để sửa UI.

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

Ghi nhận DATN-6 ở trên chỉ là wrapper và kiểm môi trường; DATN-7 đã thêm integration runner dùng `TEST_DATABASE_URL` trực tiếp với pgx/migrate driver, không gọi `cmd/migrate up` vì lệnh đó đọc `DATABASE_URL` và có thể nạp dotenv dev. Không đổi/bỏ RequireDev để chạy test.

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

Bộ repository kiểm hợp đồng đọc trên PostgreSQL thật. Bằng chứng và ranh giới với service/HTTP ở [proposal mục 6.1.9](../../docs/proposals/backend-auth-session-implementation.md#619-truy-vấn-định-danh-và-quyền-hiện-hành--datn-8--auth-t07-08112026).

## Transaction auth integration — DATN-9 / AUTH-T08

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./migrations ./internal/repository/postgres -count=1 -timeout=4m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
```

Lệnh cuối chạy riêng sau toàn bộ suite để xác nhận DB gốc vẫn trống và không còn DB case, không phụ thuộc thứ tự đăng ký các test trong package. Giữ một lượt integration tại một thời điểm. `authdb.Case.Connect(t)` mở thêm connection từ bản sao config của DB case đã xác minh, kiểm lại cluster/name/owner và đăng ký cleanup. Không dùng `ConnString()` để chuyển DB đích.

Sáu nhóm transaction mới kiểm login/phiên cũ, nền thay đổi, logout, rollback, 13 ca cạnh tranh và commit mất phản hồi. Barrier xác nhận blocker/waiter thực bằng `pg_blocking_pids`; ticker chỉ thăm dò quan hệ khóa có timeout, không dùng sleep để giả định request đã chờ khóa. Clock điều khiển an toàn giữa goroutine, gồm biên hết hạn trong khi chờ user/session. Test gây lỗi bằng trigger chỉ tạo trong database case. Mô phỏng mất phản hồi gọi commit PostgreSQL thật rồi trả lỗi I/O từ wrapper để kiểm adapter không báo thành công giả; chưa thử cắt mạng thực.

Đã chạy các cổng Go cùng bộ integration ở trên trên PostgreSQL 18 test sở hữu, không đổi schema/migration. [Proposal mục 6.1.10](../../docs/proposals/backend-auth-session-implementation.md#6110-transaction-tạo-và-thu-hồi-phiên--datn-9--auth-t08-09112026) ghi bằng chứng và giới hạn cho DATN-10/DATN-18. Kiểm tĩnh harness/contract không thay bằng chứng transaction.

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

Chỉ chạy một lượt integration tại một thời điểm. Các ca cạnh tranh dùng hai connection thực thi, với connection quan sát riêng khi cả hai worker đều bận. Clock điều khiển thời điểm test. `pg_blocking_pids` xác nhận PostgreSQL đang chờ khóa trước khi nhả transaction đầu hoặc dịch clock. Trigger gây lỗi nằm trong database case. [Proposal mục 6.1.11](../../docs/proposals/backend-auth-session-implementation.md#6111-transaction-đổi-mật-khẩu-lần-đầu--datn-10--auth-t09-09112026) ghi phạm vi bàn giao và ranh giới với kiểm thử HTTP.

## Tích hợp HTTP và PostgreSQL — DATN-18 / AUTH-T17

Năm API chạy qua cùng composition root `buildHandler` của startup. HTTP integration dùng pool thật trên từng DB case. Test guard dùng router/middleware và repository thật, endpoint thăm dò chỉ tồn tại trong test. Nguồn và ma trận bằng chứng ở [proposal mục 6.2.13](../../docs/proposals/backend-auth-session-implementation.md#6213-tích-hợp-năm-api-với-postgresql--datn-18--auth-t17-12112026).

```sh
python3 scripts/authdb/manage.py up
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
# Chạy sau suite để xác nhận DB test gốc/case đã dọn:
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
```

Giữ một lượt DB integration tại một thời điểm. Hai request cạnh tranh dùng pool và barrier PostgreSQL, fake clock atomic; không sleep để đoán thứ tự. Test lỗi ghi dùng trigger riêng trong DB case. Test mất phản hồi commit thực hiện commit DB thật rồi wrapper driver trả lỗi I/O để đối chiếu HTTP 503 với trạng thái đã commit. Chưa cắt mạng thật hoặc kiểm cookie qua browser. Password/email/tài khoản fixture đều giả; không in URL, cookie, hash hoặc mật khẩu khi test thất bại.

## Kiểm tra công cụ

```sh
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/authdb -p 'test_*.py' -v
node --test scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
```

Unit tests dùng Docker giả, không là bằng chứng PostgreSQL thật. Bằng chứng local thực chạy được ghi riêng tại proposal mục 6.1.7. Không tự chạy `destroy` trong test suite. Không dùng seed ứng dụng hoặc Neon làm DB test.

## DATN-24 — Migration M1 cho danh mục, hồ sơ và audit

M1 là `000004_oap_m1`. Ca bootstrap và ca legacy đi qua driver pgx của
golang-migrate. Fixture auth dùng head hiện hành. Các ca lịch sử riêng của auth
vẫn kiểm mốc `000003`.

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./cmd/server ./cmd/localdev -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
```

Chạy từng lượt theo thứ tự. Runner xác minh PG18 và quyền sở hữu. Test đóng kết nối
rồi dọn đúng database case của từng lượt. Nếu cleanup thất bại, giữ case lại
để đối soát. Không dùng `destroy` như bước dọn thường ngày.

- OAP-DB01/02 kiểm schema M1, seed lặp lại và snapshot legacy gồm ID, liên kết,
  hash, email, trạng thái, quyền, phiên, mã và timestamp. Backfill chỉ tắt
  trigger timestamp của employee trong transaction giữ khóa rồi bật lại.
- OAP-DB03/04 kiểm runner dừng ở version 3 sạch khi thiếu mapping, tên trùng,
  tên trắng hoặc schema lệch. Mapping fixture nối giá trị seniority gốc với tên
  cấp bậc đã xác nhận, truyền qua tham số phiên của kết nối test. CLI mặc định
  nhận mapping rỗng, nên dừng nếu có giá trị legacy cần ánh xạ. Đường áp dụng
  mapping dữ liệu đích cần brief và review riêng trước khi triển khai.
- OAP-DB12 phần M1 kiểm down/up và lỗi giữa DDL. Lỗi DDL rollback schema nhưng
  driver giữ version 4 dirty. Down loại bỏ địa chỉ, cấp bậc và audit của M1.
  Dữ liệu legacy còn lại được giữ, còn dữ liệu mới cần backup nếu phải phục hồi.
- Hồi quy auth dùng repository và HTTP với PostgreSQL M1. Test localdev gọi
  bước chuẩn bị thật trên DB case riêng, kiểm schema/fixture mà không mở cổng.

Unique index dùng `lower(btrim(name))` theo SQL plan. Preflight chặn tên legacy
có padding Unicode còn lại sau `btrim`, thay vì tự sửa. CHECK nhận diện chuỗi
toàn khoảng trắng Unicode, kể cả NBSP. Kiểm case tiếng Việt chạy theo collation
của cluster test. Cần đối chiếu collation và mapping ở môi trường đích trước
khi lên kế hoạch áp dụng ngoài test.

## DATN-25 — Repository/service CRUD danh mục

Đầu ra cho OAP-T04 là `internal/service/organization.CatalogService`, port
`CatalogRepository` và adapter `postgres.NewCatalogRepository(db, timeout)`.
Composition root của ticket HTTP cấp pool và timeout dương; mỗi lời gọi dùng một
transaction với deadline hữu hạn. Service không import HTTP/pgx. `ActorID` phải
lấy từ principal đã được middleware xác thực, không nhận từ JSON/query của client.
Adapter chỉ dùng ID này để đọc lại trạng thái, cờ và quyền hiện hành trong DB;
không dùng role/status client gửi hoặc `users.system_role` legacy.

- List mặc định page 1, page_size 20, tối đa 100; page tối đa 2147483647,
  OFFSET int64. Transport phải từ chối giá trị query được truyền tường minh sai
  (kể cả `page=0`), chỉ dùng mặc định khi vắng input. `q` trim Unicode, tối đa
  100 code point; `%`, `_` và `\` tìm literal. Actor/count/items cùng transaction
  REPEATABLE READ READ ONLY, ID tăng dần, trang vượt tổng vẫn trả total.
- Mutation READ COMMITTED khóa user → employee của actor, kiểm ACTIVE/cờ/HR,
  rồi khóa catalog khi rename/delete. Missing trước stale; giá trị nền giữ nguyên
  để so chính xác. Tên mới trim Unicode và kiểm 1–100 code point; không NFC/bỏ dấu.
  Rename no-op không UPDATE timestamp hoặc ghi audit.
- Delete kiểm tham chiếu employee bằng SELECT thường sau khóa catalog, gồm cả
  inactive; FK NO ACTION bảo vệ cuối. Schema M1 hiện chỉ có employee tham chiếu
  ba danh mục này. Schema/consumer mới phải rà lại FK và thứ tự khóa trước tích hợp.
  Không thêm row lock employee sau catalog, tránh đảo khóa với Admin tạo tài khoản.
- Audit CREATE/RENAME/DELETE cùng transaction, JSON chỉ schema_version/id/name;
  create có before NULL, delete có after NULL. Không ghi credential, profile hay
  principal thô. Không tự retry mutation; sequence identity có thể mất số khi rollback.
- Port phân biệt validation, unauthenticated, password-change-required, forbidden,
  not-found, stale, duplicate-name, catalog-in-use, unavailable và persistence.
  Deadline nội bộ có `ErrUnavailable`; caller cancel/deadline được giữ để caller
  xử lý context. Lỗi COMMIT có thêm `ErrCommitUnknown`: chưa được khẳng định
  mutation chưa ghi hoặc tự gửi lại. Mapping HTTP/DTO thuộc OAP-T04.

Lệnh tái hiện trên PG18 test sở hữu, chạy từng lượt tuần tự:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./internal/repository/postgres -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
```

Bằng chứng thực chạy ngày 15/11/2026: cổng `go vet ./...`,
`go test ./... -count=1`, `go build ./...` đạt; toàn bộ repository integration
với race detector đạt (57.815s), gồm hồi quy auth trên schema M1. Kiểm môi trường
xác nhận PostgreSQL 18, owner đúng, DB gốc 0 bảng. Test cleanup sau suite đạt
(0.581s), không còn DB case và DB gốc vẫn trống. Harness tests 14/14 đạt;
kiểm kê nguồn và `git diff --check` đạt. Không có migration/dependency mới.

| Ca | Test/bằng chứng | Giới hạn |
|---|---|---|
| OAP-DB05 | `TestCatalogCRUDAndAudit`, `TestCatalogCurrentActorAndReferences`: cả ba loại, 100/101 code point, Unicode trim, no-op/timestamp, duplicate, stale, missing, quyền hiện hành và inactive reference | Collation của PG test; chưa kiểm collation đích |
| Snapshot/literal search | `TestCatalogPaginationSnapshotAndLiteral`: connection khác DELETE/INSERT giữa count/items, trang thường/rỗng; `%`, `_`, `\` không wildcard | DB thật, barrier qua wrapper transaction chỉ trong test |
| OAP-DB06 | `TestCatalogDeleteWithAdminReferenceRace`, `TestCatalogDeleteWaitsForNewReference`: cả hai chiều chờ khóa, gồm Admin actor tham chiếu mục bị xóa; không orphan | SQL tạo fixture trên M1 và KEY SHARE theo giao thức, chưa phải adapter tạo tài khoản OAP-T09 |
| OAP-DB10 | `TestCatalogActorRecheckAfterLock`: user lock chặn request, đổi role/status/cờ rồi commit; request phải đọc lại | Mutation quản trị giả lập đúng thứ tự user → employee; chưa có API quản trị |
| Duplicate/stale race | `TestCatalogConcurrentDuplicateAndStale`: hai HR/connection tạo cùng tên khác case và rename cùng nền; UNIQUE/row lock quyết định kết quả | `pg_blocking_pids` xác nhận chờ thật, không sleep ngẫu nhiên |
| Atomic/lỗi | `TestCatalogAtomicAuditAndCommit`: trigger audit lỗi rollback CREATE/RENAME/DELETE; deferred trigger gây lỗi COMMIT thật; commit DB thật rồi wrapper trả lỗi I/O | Mất phản hồi được fault injection, chưa cắt mạng thật |
| Timeout | `TestCatalogLockTimeoutRollsBack` và unit tests adapter | Context deadline có giới hạn; không giả timeout thành stale hoặc mất quyền |

Chưa có endpoint/UI danh mục, wiring composition root hoặc quyền middleware của
OAP-T04. Bộ test này không nhận mail/browser/real create adapter là đã đạt. Không
chạm Neon, `.env` thật hoặc dữ liệu production. Các DB case do runner tạo/dọn;
không dùng `destroy`, FORCE hoặc prune để làm test xanh.

## DATN-26 — HTTP danh mục và Swagger dev

Composition root `internal/app.AuthHandler`/`LocalAuthHandler` lắp cùng pool cho
năm API auth và `organization.CatalogService`. Startup/localdev gọi router ứng
dụng có dependency catalog bắt buộc. Constructor auth-only vẫn phục vụ các test
riêng của auth, không công bố catalog khi chưa được lắp.

Đầu ra OAP-T05: GET/POST `/api/departments`, `/api/positions`, `/api/job-levels`;
PATCH/DELETE item `/{id}`. HTTP tests đối chiếu đúng 12 operation với canonical
OAP và vẫn đủ năm API auth/health. GET cần HR/Admin, mutation chỉ HR; role kết hợp
được cộng từ server. Mọi route cần phiên thường, kể cả ADMIN/HR bị chặn khi cờ
buộc đổi còn true. Handler không nhận actor/role từ JSON; repository kiểm lại
trạng thái/cờ/quyền hiện hành theo bàn giao DATN-25.

Input/output cho FE:

- GET: `page` mặc định1, `page_size` mặc định20/tối đa100, `q` trim Unicode
  tối đa100 code point. Query lạ/lặp/sai encoding bị400; chỉ mặc định khi vắng
  input, `page=0` là400. Response `{items:[{id,name}],pagination:{page,page_size,total}}`.
- POST: `{name}` →201 `{id,name}` và Location item tương ứng. Không có GET item
  riêng. PATCH: `{name,expected_before_name}` →200 `{id,name}`. DELETE:
  `{expected_before_name}` →204 body rỗng, không Content-Type JSON.
- Mutation dùng cookie và X-CSRF-Token của phiên hiện hành, Origin chính xác,
  application/json; body8192byte thực tối đa, kể cả chunked. Parser dùng chung
  auth: field lạ/trùng/thiếu/sai kiểu/null/trailing JSON/UTF-8 hoặc surrogate sai
  bị từ chối. Tên mới do service trim Unicode rồi kiểm1–100 code point; tên nền
  không trim. Không áp limiter auth sang catalog.
- Mọi response catalog no-store, không Set-Cookie hoặc CORS wildcard. Lỗi có
  `code,message,request_id` server cấp; không SQL/credential/driver error thô.
  400 VALIDATION_ERROR;401 UNAUTHENTICATED;403 FORBIDDEN/PASSWORD_CHANGE_REQUIRED;
  404 NOT_FOUND;409 DUPLICATE_NAME/STALE_DATA/CATALOG_IN_USE;413 PAYLOAD_TOO_LARGE;
  415 UNSUPPORTED_MEDIA_TYPE;503 SERVICE_UNAVAILABLE hoặc500 INTERNAL_ERROR.
- Mất phản hồi mutation/COMMIT chưa rõ: không tự retry POST/PATCH/DELETE; đọc lại
  danh sách để đối soát. FE vẫn phải phân biệt lỗi DB với hết phiên.

Swagger cùng backend, dev-only: `/docs/`, nhóm Auth/Danh mục. Contract auth giữ
nguyên byte nguồn ở `/docs/openapi.json`; `/docs/catalog.openapi.json` lọc đúng
12 operation và components cần thiết từ canonical OAP, không công bố bốn API
account/profile chưa triển khai. Interceptor chỉ cho operation đã công bố cùng
origin, thêm PATCH/DELETE và item ID hợp lệ. Authorize token lại khi chuyển nhóm;
không lưu authorization vào storage. Hướng dẫn thao tác ở [API README](../../docs/api/README.md#datn-26--12-api-danh-mục-qua-httppostgresql).

Lệnh kiểm:

```sh
go vet ./...
go test ./... -count=1
go build ./...
node --test scripts/check-swagger.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
node scripts/check-harness.mjs
git diff --check
```

Không chạy hai lượt DB song song. Chỉ dùng cluster test PG18 đã guard; không đọc
`.env` thật, dùng DATABASE_URL fallback hoặc áp Neon. Không migration/dependency/
biến môi trường mới; catalog transaction có timeout10s trong timeout HTTP30s.

Bằng chứng thực chạy ngày 16/11/2026: `go vet ./...`, unit tests toàn bộ và
`go build ./...` đạt; 36 kiểm tra Node Swagger/contract/harness đạt. Guard xác
nhận PostgreSQL 18, đúng owner, DB gốc 0 bảng. Suite integration có race detector
đạt: repository 102.889s, transport 5.239s, cmd/server 94.668s, gồm hồi quy năm API
auth và 12 API danh mục qua composition root thật. Cleanup sau suite đạt (0.636s),
DB gốc vẫn trống và không còn DB case. Sub-agent đã review hai lượt,
không còn finding chặn. Một lỗi fixture ban đầu (dùng tài khoản kiểm quyền làm
inactive reference) đã tách riêng và suite cuối chạy lại đạt; không sửa quyền
để làm test xanh.

Các test mới:

| Ca | Bằng chứng | Giới hạn |
|---|---|---|
| 12 operation, quyền, lỗi/DTO/header | `TestCatalogRouteInventory`, `TestCatalogHTTPPermissionAndErrors`, `TestCatalogApplicationPostgresCRUD` | Route inventory/handler fake không thay HTTP+DB thật |
| Body/strict JSON/Origin/CSRF | `TestCatalogHTTPBodyAndProtection`, `TestCatalogApplicationChunkedBodies`, `TestCatalogApplicationSecurityAndAuditFailure` | Actual HTTP chunked8192/8193 cho cả3 loại × POST/PATCH/DELETE; không phải browser proof |
| Limited/missing session, localdev Origin | `TestCatalogAllRoutesRequireNormalSession`, `TestCatalogLocalDocsOriginIsolation`, HTTP PG role/limited cases | Origin từ request test; không giả browser đã kiểm |
| Audit/DB lỗi, rotation | HTTP PostgreSQL kiểm lỗi audit rollback catalog, lỗi query/pool không biến thành401, cookie cũ và CSRF cũ bị từ chối | DDL lỗi chỉ trên DB case; đóng pool/fault injection, không cắt mạng thật |
| Swagger | `TestSwaggerCatalogCanonicalSubset`, `scripts/check-swagger.test.mjs` | Canonical subset/ref/dev-only/selector/allowlist kiểm bằng httptest và VM; chưa kiểm rendering/cookie/CSP qua browser trong DATN-26 |

Chưa nối UI danh mục OAP-T05, chưa API tài khoản/hồ sơ hoặc cấp tài khoản/mail.
Các ca cạnh tranh repository dùng lại bộ DB thật DATN-25; create adapter thật vẫn
thuộc OAP-T09. Không tuyên bố toàn OAP/FR đã hoàn tất hoặc tự chuyển Jira Done.

## DATN-28 — API hồ sơ chính chủ

Mục tiêu: bàn giao GET `/api/employees/{id}` với projection tối thiểu cho OAP-T07.
Nguồn: proposal OAP mục6.2–6.4/F3, SQL plan mục5/OAP-DB11, SelfProfile trong
OpenAPI OAP và workflow hồ sơ/bảo mật. Không sửa schema, nối UI, cấp quyền HR/Admin
đọc người khác, trả lịch sử đề nghị/CV/audit hoặc mở rộng `/auth/me`.

### Triển khai và đầu vào cho OAP-T07

- Service/port: `internal/service/organization/profile.go`; HTTP/DTO:
  `internal/transport/http/organization_profile.go`; adapter PG:
  `internal/repository/postgres/organization_profile.go`.
- Composition root hiện có lắp profile cùng auth/catalog; application router thiếu
  dependency phải lỗi startup. Route yêu cầu phiên thường, không cần role đặc biệt.
- Actor lấy user_id từ middleware; requested ID là employee_id. Repository kiểm lại
  trạng thái user/employee và cờ trong transaction REPEATABLE READ READ ONLY, rồi
  query `WHERE user_id=$actor AND employee_id=$requested` trong cùng snapshot.
  Không đọc hồ sơ người khác hoặc JOIN roles làm nhân dòng. Inactive/mất actor401,
  cờ true403 PASSWORD_CHANGE_REQUIRED; other/missing cùng404 NOT_FOUND.
- Profile gồm đúng11 trường theo canonical schema. Position bắt buộc; phone/address/
  department/job_level NULL giữ null. Tên danh mục hiện hành theo ID. Company email
  dùng NormalizeLoginEmail khi đọc, không ghi lại email legacy. Projection dữ liệu
  hỏng trả500; lỗi DB/deadline phân loại500/503, không che thành404.
- OAP-T07 bootstrap me, lấy employee_id từ principal, gọi endpoint này rồi map DTO
  vào UI thật; không ghép principal với employee fixture. Cookie/no-store theo auth
  hiện có, không cấp/gia hạn cookie qua GET. Query lạ bị400 theo contract.
- Swagger dev cùng backend `/docs/`: nhóm Tổ chức và hồ sơ có13 operation đã nối,
  giữ URL spec `/docs/catalog.openapi.json`; canonical OAP không sao chép vào handler.
  Ba API tài khoản còn lại chưa công bố. Không mở docs ngoài dev.

### Ca kiểm chứng

| Ca | Bằng chứng | Giới hạn |
|---|---|---|
| Self/other/missing, user_id khác employee_id, nhiều role, nullable, email canonical không UPDATE, tên danh mục đổi giữ ID | `TestSelfProfileProjectionAndCurrentState`, `TestSelfProfileApplicationPostgres` | Dữ liệu tổng hợp trong DB case sở hữu; không dữ liệu Neon |
| Actor/cờ thay đổi sau principal cũ | `TestSelfProfileRejectsStaleMiddlewarePrincipal` dùng auth stub giữ principal cũ và adapter PG thật | Chứng minh recheck của profile; xác thực cookie thật kiểm riêng qua composition root |
| Snapshot khi connection khác commit giữa đọc actor/projection | `TestSelfProfileConsistentSnapshot` | Barrier sau Scan actor; không sleep. Request đọc snapshot hợp lệ đã bắt đầu, lần sau thấy trạng thái mới; không hứa hủy ngược request |
| Actor không có employee/missing, email malformed, thiếu position do drift | `TestSelfProfileMissingBasisAndMalformedData` | Fault FK chỉ trên case hy sinh, không sửa migration lịch sử |
| DB schema lỗi500, chờ khóa quá deadline503 | `TestSelfProfileDatabaseErrors`, `TestSelfProfileStorageTimeoutIs503`, HTTP composition test | Khóa DB thật trước query và deadline nội bộ100ms; không mô phỏng mất mạng thật |
| DTO11 trường, null/no-store/không Set-Cookie, query400, guard401/403, route/Swagger | `TestSelfProfileHTTP`, `TestSelfProfileRouteAndSwagger`, `TestApplicationRequiresProfileDependency`, Swagger VM | Unit/fake không thay HTTP/PG; không chứng minh browser rendering |

### Lệnh tái hiện

Tại thư mục gốc, mỗi lượt DB chạy tuần tự qua runner đã xác minh:

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./internal/transport/http -run '^TestSelfProfileStorageTimeoutIs503$' -count=1 -timeout=1m
python3 scripts/authdb/manage.py run -- go test -tags=integration ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1
node --test scripts/check-swagger.test.mjs scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

Runner/NewCase tạo-dọn DB case riêng, DB gốc giữ trống; không fallback DATABASE_URL,
không nạp `.env` thật, không truy cập Neon hoặc chạy suite DB song song. Không có
migration mới cần rollback trong ticket này. Browser/HTTPS production và UI hồ sơ
chưa kiểm trong DATN-28; tests HTTP/DB không thay bằng chứng browser của OAP-T07.
Không nhận toàn FR-009, chức năng edit/duyệt hoặc HR read-all đã hoàn tất.

Bằng chứng thực chạy 16/11/2026: guard xác nhận PG18/owner đúng, DB gốc0 bảng;
`go vet ./...`, `go test ./... -count=1`, `go build ./...` đạt trên snapshot cuối.
37 tests Node Swagger/contract/harness đạt; source inventory345 đạt, diff check đạt.
Suite integration có race detector đạt: postgres77.035s, transport5.851s,
cmd/server65.179s (gồm regression auth/catalog và HTTP profile thật). Ca timeout503
được chạy riêng sau cùng đạt2.397s; root-cleanup check đạt0.501s. Không chạy các
lượt DB song song. Lượt trước đã sửa lỗi test đếm12 thay11 trường DTO và dùng nhầm
helper catalog cấm Set-Cookie cho logout; không thay contract để làm test xanh.
Sub-agent review chỉ đọc hai lượt, các finding đã xử lý và không còn điểm chặn.
Chưa commit/push hoặc tự chuyển Jira Done; Done sau review/bàn giao/merge theo workflow.

## DATN-30 — M2 bỏ username, sequence và email unique

Nguồn: [SQL plan mục 2/4/6–7](../../docs/proposals/backend-organization-accounts-profile-sql-plan.md),
[proposal OAP-A01/A02](../../docs/proposals/backend-organization-accounts-profile.md#4-các-lựa-chọn-đã-duyệt--15112026).
Đầu ra OAP-T08 cho OAP-T09; không có API create/next-code/Gmail mới trong đợt này.

### Schema và consumer

- Head `000005_oap_m2`: DROP `users.username` không CASCADE; giữ mọi cột/dữ liệu khác.
  UNIQUE `lower(btrim(employees.email))` áp dụng mọi trạng thái, không sửa raw email.
- `WithM2Preflight` được nối ở cmd/migrate, localdev và runner test; kiểm trước khi
  driver ghi dirty. Kiểm metadata M1, PK/FK/unique, default/trigger và dependency
  username, email đơn hợp lệ/unique/parity Go–PG, mã legacy/overflow. Không in email,
  username/hash hoặc tự sửa dữ liệu sai. SQL function body được rà bổ sung vì không
  phải mọi dependency động đều có pg_depend; kiểm kê consumer ngoài repo vẫn là
  đầu vào bắt buộc của một đợt chuyển đổi DB thật.
- Cửa sổ nâng cấp yêu cầu dừng consumer ghi suốt preflight và DDL; advisory lock
  chỉ tuần tự hóa migration runner. Không tuyên bố zero downtime. File SQL up được
  chạy qua runner có preflight, không copy chạy rời bỏ bước Go kiểm email.
- `employee_code_seq`: BIGINT/min1/increment1/no cycle/cache1. Khởi tạo một lần bằng
  max phần số `EMP[0-9]+` +1; giữ `EMP001`, `EMP000001`, `E001` và mã khác nguyên vẹn.
  Dải E không tham gia max. Max BIGINT legacy bị từ chối vì không còn số tiếp theo.
- `postgres.AllocateEmployeeCode(ctx, tx)` cấp bằng nextval trong transaction của
  caller. `FormatEmployeeCode` đệm tối thiểu6 chữ số, không cắt số dài.
  `PreviewEmployeeCode` chỉ đọc last_value/is_called, không tiêu thụ hoặc giữ chỗ.
  Collision ngoài allocator vẫn bị UNIQUE(employee_code) chặn; không skip/retry ngầm.
- Seed dùng email tổng hợp tường minh; user mới ghi legacy EMPLOYEE, quyền từ
  user_roles tường minh. Seed nhận diện email/code legacy, dừng nếu hai khóa xung
  đột, giữ credential/quyền/hồ sơ hiện có. User mới lấy mã qua allocator; chạy lại
  không nextval hoặc reset sequence cho người đã có. SQL kỹ năng nối bằng email.
  Đây là seed dev, không phải chức năng cấp mật khẩu tạm/Gmail.
- Localdev/fixture head không dùng username. Fixture lịch sử v1/v2/v3/M1 vẫn giữ
  schema lịch sử; các ca auth phòng vệ email trùng được pin M1 vì M2 cấm tạo trạng
  thái đó. Ca auth thường và các API danh mục/hồ sơ chạy head mới.
- Đã rà frontend: prototype tài khoản còn model/form username riêng, chưa nối DB
  và không được mở trong mode server. Việc nối UI tài khoản thuộc OAP-T12; không
  biến demo thành consumer M2. `autocomplete="username"` ở form email là hint
  trình duyệt, không phải cột/định danh đăng nhập thứ hai.

### Down, dirty và phục hồi

Down chỉ cho DB rỗng chưa từng cấp số (`is_called=false`). DB có dữ liệu, hoặc rỗng
nhưng từng nextval kể cả rollback, phải từ chối. Không tạo username giả/backup PII
trong schema hoặc reset high-water mark. DDL từ chối rollback nguyên khối nhưng
golang-migrate vẫn giữ target4 dirty khi down lỗi; up lỗi giữ5 dirty. Không force
version/retry mù. Các ca lỗi chỉ chạy trên case hy sinh do chính lượt test tạo.

Down không phục hồi username cũ. Với dữ liệu thật phải có backup được xác minh,
consumer tương thích và kế hoạch restore/sửa tiến thêm riêng; nếu restore cần giữ
high-water mark của số đã cấp. Không gọi down/up là backup hoặc quyền áp Neon.

### Lệnh và phạm vi kiểm chứng

Tại root, DB tests chạy tuần tự, guard xác minh PG18/owner/cluster trước mỗi lượt:

```sh
go vet ./...
go test ./... -count=1
go build ./...
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/seed ./cmd/localdev -count=1 -timeout=5m
node --test scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

| Kiểm chứng | Nguồn test |
|---|---|
| Rỗng qua lịch sử tới M2, unused down/up, legacy snapshot và ID/link/hash/email/status/role/session/code giữ nguyên | `TestM2EmptyAndUnusedDownUp`, `TestM2LegacyPreservesDataAndStartsAfterEMPNumbers` |
| Email lỗi/trùng, dependency/metadata drift, overflow, dải EMP và mã dài | `TestM2PreflightRejectsBeforeDirty`, `TestM2SequenceInitialRange` |
| Parity trên collation DB test thật, giữ raw email; mismatch phải dừng trước dirty | `TestM2EmailNormalizationParityUsesActualPostgres` |
| Hai connection/barrier cấp số riêng, transaction mở và rollback mất số | `TestM2NextvalRollbackAndConcurrentConnections` |
| Preview/format/collision/rollback, mã lớn và hết BIGINT | `TestEmployeeCodeAllocatorPreviewAndRollback`, `TestEmployeeCodeExhaustionAndLargeFormat`, `TestFormatEmployeeCode` |
| Down từ chối atomic, lỗi sau DROP phục hồi cả giá trị username, dirty driver thật | `TestM2DownRefusesDataAndUsedSequenceAtomically`, `TestM2DDLFailureRollsBackAndLeavesDirty` |
| Seed head chạy lại, dữ liệu legacy và lỗi khóa nhận diện, localdev guard+prepare | Tests `cmd/seed`, `TestPrepareM2Localdev` |
| Năm auth API, danh mục và self-profile trên schema mới | Suite `cmd/server`, `internal/repository/postgres`, `internal/transport/http` |

Không nhận test allocator là bằng chứng transaction create/account concurrent đã
hoàn thành (OAP-T09). Không kiểm UI/browser mới, gửi thư, Neon/restore backup thật
hoặc mọi Unicode/collation có thể có. DB gốc phải giữ0 bảng; cleanup chỉ các case
do lượt test tạo, không dọn auth_dev đang chạy. Không đọc `.env`/fallback DB khác.

### Bằng chứng thực chạy — 17/11/2026

- Guard xác nhận PostgreSQL18, DB `ai_staffing_auth_test`, owner `ai_staffing_test`,
  system identifier `7705732357505970219`, public0 bảng. Docker Desktop/container
  test được khởi động lại vì ban đầu chưa chạy; không chuyển sang DB khác.
- `go vet ./...`, `go test ./... -count=1`, `go build ./...`: đạt. Sau sửa lỗi trả về
  seed để không wrap driver thô, chạy lại vet/build, unit seed và ba seed integration:
  đạt. Không thay mật khẩu hoặc cấp quyền tài khoản thật.
- Lượt integration cuối đủ sáu package trong lệnh trên đạt: migrations15.162s,
  postgres23.685s, transport1.464s, server14.296s, seed1.057s, localdev0.862s.
  Gồm nâng rỗng/legacy, preflight/drift, down/dirty, rollback/sequence, năm API auth,
  danh mục và hồ sơ. Tests HTTP gọi adapter PostgreSQL thật; không dùng mock để
  nhận persistence pass. Lượt này không bật race detector; race cấp số dùng hai
  connection/barrier thật, các transaction auth dùng bộ test hiện hữu.
- Chạy riêng corpus normalization bằng `run -- go test -tags=integration -p 1
  ./migrations ./cmd/seed ./internal/repository/postgres -run
  '^(TestM2EmailNormalizationParityUsesActualPostgres|TestSeed.*|TestAuthRepositoryRootRemainsEmpty)$'
  -count=1 -v -timeout=2m`: đạt. DB test UTF8, libc provider `c`, ctype/collation
  `en_US.utf8`; bốn fixture ASCII/case/padding, tiếng Việt, Sigma và dotted-I khớp.
  Đây không phải bảo đảm mọi Unicode/collation. Các ca tab/NBSP padding lệch được
  preflight từ chối trước dirty, không viết lại raw email hoặc đổi auth.
- Root-cleanup test sau cùng đạt: DB gốc0 bảng và không còn auth_case. Localdev
  `prepare` được kiểm trên DB case riêng, không restart server đang dùng cổng8080.
- Harness14 tests, kiểm kê359 nguồn và `git diff --check`: đạt. Không có thay đổi
  migration000001–000004, dependency hoặc frontend production trong đợt này.
- Sub-agent review SQL trước DB và toàn diff sau bổ sung tests; các góp ý về
  PG18 NOT NULL dependency, metadata drift, seed email canonical và snapshot
  username khi DDL lỗi đã xử lý. Không còn góp ý chặn trên snapshot bàn giao.

Chưa commit/push hoặc tự chuyển Jira Done; Done sau review/bàn giao/merge theo workflow.

## DATN-31 — Transaction tạo tài khoản và hồ sơ

Nguồn: [proposal mục 6.3/6.4 F2](../../docs/proposals/backend-organization-accounts-profile.md#63-dto-và-quy-tắc-input),
[SQL plan mục 5/7](../../docs/proposals/backend-organization-accounts-profile-sql-plan.md#5-truy-vấn-khóa-và-transaction).
OAP-T09 dùng schema M2, không thêm migration, endpoint/Swagger, Gmail hoặc UI.

### Đầu ra cho OAP-T11

- `organization.NewAccountService(repo).Create(ctx, input)` validate/chuẩn hóa theo
  contract, sinh32 byte `crypto/rand`, base64url không padding và bcrypt DefaultCost
  ngoài transaction. Role chỉ ADMIN/HR/DIRECTOR, không trùng; trả thứ tự ổn định,
  role rỗng hợp lệ. Nullable giữ đúng nghĩa; pointer/slice được copy trước chờ DB.
- `CreateAccountInput.ActorID` phải do caller lấy từ principal đã xác thực; không
  là field client được tự chỉ định. Handler tương lai phải allowlist DTO và giữ
  auth/limited/ADMIN/Origin/CSRF/body gates. Validation service không thay các gate HTTP.
- `postgres.NewAccountRepository(db, timeout)` dùng READ COMMITTED, khóa user rồi
  employee actor; recheck ACTIVE/cờ/ADMIN từ user_roles. Thay quyền/status về sau
  phải theo cùng giao thức khóa user trước; test mutation giả không chứng nhận
  đã có API quản trị đổi quyền/khóa.
- Catalog được KEY SHARE theo department → position → job_level, giữ đến commit.
  Thiếu catalog là ErrValidation. Adapter kiểm email canonical khớp lower(btrim)
  của DB hiện tại; không đổi normalization auth để vượt collation khác.
- Cấp sequence rồi INSERT user(legacy EMPLOYEE, ACTIVE, true), employee(ACTIVE),
  user_roles và một audit employee/CREATE_ACCOUNT cùng transaction. Audit schema1
  chỉ IDs/code/catalogIDs/roles, actor là Admin; không credential/email/phone/address.
  ID user và employee độc lập. Không cấp session, không gửi email trong transaction.
- Repository chỉ trả `AccountProjection` sau commit xác nhận. Service trả
  `CreateAccountResult.Account` cùng credential nội bộ qua
  `PasswordForDelivery().RevealForDelivery()` cho bước mail được giao sau này.
  Result/command/TemporaryPassword chặn JSON và redact String/GoString/slog;
  không marshal toàn result hoặc log plaintext/hash. Go GC không bảo đảm xóa mọi
  bản sao string trong RAM; credential không được persist ngoài hash DB.
- Kết quả lỗi luôn zero account/credential. Error được sanitize, không wrap raw
  driver vào service. Có ErrValidation/Unauthenticated/PasswordChangeRequired/
  Forbidden/EmailConflict/Unavailable/Persistence và marker ErrCommitUnknown.
  Duplicate chỉ map EMAIL_CONFLICT với hai constraint email đã biết; collision
  mã ngoài allocator/lỗi constraint khác không bị báo nhầm email.

### Commit, timeout và ghép mail

Chỉ ErrTxCommitRollback hoặc PgError severity ERROR thuộc lỗi xác nhận hủy
transaction (class23, 40001/40P01/25P02) được xem là thất bại đã xác định. Lỗi driver,
class08/FATAL, 40003 hoặc phản hồi không rõ giữ ErrCommitUnknown kèm loại lỗi an
toàn. Không thấy phản hồi commit không có nghĩa chắc chắn chưa ghi.

OAP-T11 chỉ được gửi mail sau kết quả Create thành công; nếu lỗi/commit chưa xác
định thì không gửi, không tự retry transaction, phải đối soát bằng account list
khi endpoint đó được nối. Không có mail.status hoặc account_created=true được
bịa từ lỗi trong ticket này. Không có Gmail/mock mail call ở implementation này;
kiểm orchestration thứ tự DB → mail thuộc OAP-T11. Rollback có thể mất số sequence.

### Kiểm thử và lệnh tái hiện

Chỉ dùng PostgreSQL18 test sở hữu, case riêng và chạy DB suite tuần tự:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go test -race ./internal/service/organization ./internal/repository/postgres -count=1
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -race -tags=integration -p 1 ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
node --test scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

| Ca | Test chính |
|---|---|
| Input Unicode/length/nullable/email/roles, copy input, random/bcrypt/cancel lỗi sớm | `TestValidateAccountInput`, `TestAccountServiceRejectsBeforeRepository` |
| Bcrypt thật, secret32byte, redaction/JSON, lỗi port không trả credential | `TestAccountServiceBcryptAndSecretBoundary`, `TestAccountServiceFailureDoesNotReturnCredential` |
| User/employee/roles/audit atomic, nullable/populated, audit đúng8 field và giá trị, không session | `TestAccountCreateAtomicProjectionAndAudit` |
| Service + PG thật, generated user_id khác employee_id, hash khớp credential nội bộ | `TestAccountServiceUsesRealBcryptAndCommittedRepository` |
| Actor/status/cờ/legacyrole và catalog thiếu | `TestAccountCreateRechecksActorAndCatalog` |
| Fault từng write user/employee/role/audit, rollback tất cả row, sequence vẫn mất số | `TestAccountCreateWriteFailuresRollbackAllRows` |
| Hai Admin tranh email canonical, N create cấp mã khác nhau | `TestAccountConcurrentCreatesAndEmailCollision`, `TestAccountManyCreatesKeepCodesUnique` |
| Mutation giả theo giao thức khóa đổi actor trong lúc create chờ | `TestAccountActorChangesWhileWaiting` |
| Create/delete thật cả3 catalog, hai thứ tự, Admin cũng đang tham chiếu mục bị xóa | `TestAccountCreateAndCatalogDeleteRealAdapters` |
| Rollback xác nhận, deferred constraint tại COMMIT, commit thật mất phản hồi, lock timeout | `TestAccountCommitOutcomeAndNoFalseSuccess`, `TestAccountCreateLockTimeoutRollsBack` |

Barrier/pg_blocking_pids chứng minh chờ khóa, không sleep ngẫu nhiên. Fault SQL
chỉ trên DB case hy sinh; lỗi commit EOF/08006/40003 được mô phỏng tại biên driver
sau commit PostgreSQL thật, không phải cắt mạng vật lý. Không mock nhận thay bằng
chứng DB; unit fake chỉ kiểm từng tầng service. Không có bằng chứng Gmail/browser,
HTTPS production, Neon hoặc tạo tài khoản qua HTTP/FE trong DATN-31.

### Bằng chứng thực chạy — 17/11/2026

- Nhánh `feature/DATN-31-create-account-transaction` tách từ main sau merge DATN-30
  (`b17ea1e`); không đổi schema/migration, router, dependency hoặc UI.
- Guard xác nhận PostgreSQL18, owner đúng, DB gốc public0 bảng và cluster system
  identifier `7705732357505970219`. Không fallback DATABASE_URL/Neon hoặc đọc `.env`.
- `go vet ./...`, `go test ./... -count=1`, `go build ./...`: đạt. Unit race cho
  organization/postgres đạt (13.124s/1.870s), gồm tám tổ hợp role, biên validation,
  random/bcrypt lỗi sớm, hash thật và redaction/zero-result khi lỗi.
- Lượt đầu atomic/recheck/write-fault trên PG thật đạt8.109s. Lượt cuối theo lệnh
  integration `-race` ở trên đạt: postgres156.246s, transport6.886s, server96.667s.
  Gồm create concurrency, canonical email collision, actor/cờ/status thay đổi khi
  chờ, ba catalog delete races, commit ambiguity và regression auth/catalog/profile.
- Service+PG tạo employee_id khác user_id được kiểm liên kết và hash thật. Audit
  được so exact payload/schema_version/IDs/catalogIDs/roles, không chỉ đếm field.
  Không fake thay bằng chứng persistence. Có rollback thật bằng deferred constraint;
  lost-reply EOF/08006/40003 là fault wrapper sau commit thật, không mất mạng vật lý.
- Sau toàn bộ suite, chạy riêng qua runner:
  `go test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m`:
  đạt0.707s, DB gốc0 bảng và không còn auth_case. Không dọn DB localdev khác.
- Harness14 tests, kiểm kê368 nguồn và `git diff --check`: đạt. Không stage/commit
  trong bước triển khai; các file mới vẫn cần được đưa vào commit khi người dùng giao.
- Sub-agent review SQL/port/secret/commit trước DB và review code/tests/runbook cuối.
  Góp ý commit classifier quá rộng đã sửa theo allowlist xác nhận rollback; bổ sung
  unequal IDs, exact audit và fault commit thật. Không còn góp ý chặn được phát hiện.

Chưa commit/push hoặc đổi Jira Done. Bàn giao lõi transaction cho OAP-T11; phần mail
adapter thuộc OAP-T10, HTTP/orchestration và account list thuộc OAP-T11, UI thuộc
OAP-T12. Done sau review/bàn giao/merge phù hợp workflow, không nhận toàn luồng F2 đã xong.

## DATN-33 — API Admin cấp và tra cứu tài khoản

Nguồn [proposal mục 6.2–6.5](../../docs/proposals/backend-organization-accounts-profile.md), [OpenAPI](../../docs/api/organization-accounts-profile.openapi.json) và [SQL plan mục 4–5/7](../../docs/proposals/backend-organization-accounts-profile-sql-plan.md).

### Cấu hình chạy

Server và localdev yêu cầu `GMAIL_OAUTH_CREDENTIALS_FILE` trong môi trường tiến trình, trỏ tới file credential riêng đã cấp quyền theo [runbook Gmail](../../cmd/gmail-setup/README.md). Khởi tạo sender kiểm cấu hình file trước khi dựng router. Test DB inject MailSender riêng trong composition root để kiểm mail fault trên DB sở hữu. Lượt kiểm refresh/gửi chẩn đoán thật đã có tại DATN-32.

Ví dụ sau dùng file local ngoài repo đã được chủ hộp thư chuẩn bị. Chạy từ thư mục gốc, dùng môi trường PostgreSQL test riêng đã được guard.

```sh
export GMAIL_OAUTH_CREDENTIALS_FILE="$HOME/.config/taskassign/gmail-oauth.json"
go run ./cmd/gmail-setup check
pnpm --dir web dev
```

Swagger dev phục vụ tại `http://127.0.0.1:8080/docs/`. Admin phiên thường có thể xem mã dự kiến và danh sách. POST tạo tài khoản cần Origin/CSRF và JSON theo canonical spec. Việc thực hiện POST với Gmail thật cần hộp thư nhận đã được chủ hộp thư cho phép.

### Hành vi bàn giao OAP-T12

- `POST /api/employees` lấy actor từ phiên, kiểm quyền ADMIN và dữ liệu allowlist, dùng transaction DATN-31. Commit được xác nhận rồi mới gọi MailSender một lần. Ba trạng thái mail accepted/failed/unknown đều kèm HTTP201, account_created=true và account đã lưu.
- Lỗi trước xác nhận commit trả lỗi HTTP theo nguồn. Marker commit chưa xác định không cấp kết quả thành công và không gọi mail. Admin đối soát qua danh sách trước thao tác tiếp theo.
- `GET /api/employees/next-code` kiểm actor trong snapshot đọc, dùng lại PreviewEmployeeCode, trả is_preview=true. Preview không tiêu số hoặc giữ chỗ, mã đã commit là mã chính thức.
- `GET /api/users` đọc count/items và quyền trong một snapshot REPEATABLE READ, tìm literal trên employee_code/fullname/company_email và sắp user_id tăng dần. Role đọc user_roles. Email chuẩn hóa ở projection. Account list chỉ chứa allowlist account, kết quả thư chỉ có ở response create hiện tại.
- Account và employee có ID độc lập. List phát hiện user thiếu employee theo SQL plan và trả lỗi dữ liệu. Trang rỗng vẫn giữ total của snapshot.
- Mutation yêu cầu phiên thường, ADMIN, Origin/CSRF rồi kiểm Content-Type, body thực tối đa8192 byte, JSON strict và validation. Response account dùng no-store và không cấp cookie đăng nhập.

### Lệnh kiểm tra

```sh
go vet ./...
go test ./... -count=1
go build ./...
go test -race ./internal/service/organization ./internal/transport/http -count=1
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
node --test scripts/check-organization-contract.test.mjs scripts/check-auth-contract.test.mjs scripts/check-harness.test.mjs
node scripts/check-harness.mjs
git diff --check
```

HTTP giả chỉ kiểm handler/service. Kiểm HTTP+PostgreSQL dùng DB case riêng và fake MailSender để quan sát commit từ connection độc lập, fault response và số lần gửi. Mailbox thật tái sử dụng bằng chứng DATN-32. Kiểm UI cấp tài khoản thuộc OAP-T12, tổng hợp xuyên luồng thuộc OAP-T13.

### Bằng chứng thực chạy — 18/11/2026

- Môi trường Go1.26.5/macOS ARM64. Guard xác nhận PostgreSQL18, DB ai_staffing_auth_test, user/owner ai_staffing_test, public0 bảng và system identifier7705732357505970219 trước integration.
- Đạt `go vet ./...`, `go test ./... -count=1`, `go build ./...`. Unit race organization/postgres đạt12.509s/1.555s; organization/HTTP đạt16.159s/6.664s.
- Lượt tập trung HTTP+PG thật cho account đạt transport8.631s và server3.156s. Fake MailSender đọc user/hash/roles/audit qua connection độc lập trước gửi. Cả accepted/failed/unknown giữ201. FK/email/quyền/cờ/active lỗi không gửi. Fault wrapper sau commit PostgreSQL thật trả EOF, HTTP503 và list đối soát được account.
- Toàn bộ integration theo lệnh ba package ở trên đạt postgres40.970s, transport6.083s, server15.225s. Gồm regression auth/catalog/profile và các ca tạo tài khoản trước đó.
- List/preview có ca cùng snapshot giữa count/items, literal search, roles tổ hợp, thiếu employee, actor mất quyền, page rỗng và preview không tiêu số. Hai connection/barrier kiểm preview trong lúc create chờ commit, thêm boundary sequence hết BIGINT.
- Kiểm bổ sung composition root với phiên đăng nhập thật, CSRF, create/list/preview, email conflict và limited gate đạt1.486s. Swagger canonical từ router ứng dụng có16 operation OAP, gồm next-code tĩnh và profile theo ID.
- Parser từ chối JSON field lạ/trùng/null sai kiểu, trailing JSON, UTF-8 sai và surrogate đơn, chấp nhận surrogate đôi hợp lệ. Body thực8192/8193 byte không Content-Length được kiểm. Response account no-store, không Set-Cookie và không chứa credential/phone/address.
- Contract/harness32 tests và Swagger bootstrap5 tests đạt. Harness kiểm kê388 nguồn, `git diff --check` đạt.
- Sub-agent review service/read/composition và transport hoàn tất. Các góp ý phân loại lỗi preview, orphan user và giữ kết quả commit khi mail lỗi đã xử lý. Góp ý surrogate đơn được sửa bằng helper hiện có và test tương ứng đạt.
- Gmail thật tái sử dụng bằng chứng DATN-32. Fault mail mô phỏng tại port, lost commit reply mô phỏng sau commit thật. Kiểm mất mạng vật lý, UI cấp tài khoản và chuỗi nhận mật khẩu tạm trên UI tiếp tục ở OAP-T12/OAP-T13.

- Sau suite, chạy qua runner `go test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m` đạt0.352s. DB test gốc còn0 bảng và không sót DB auth_case.

## DATN-35 — ma trận bàn giao PostgreSQL OAP

Mã ca từ [SQL plan mục 7](../../docs/proposals/backend-organization-accounts-profile-sql-plan.md#7-ma-trận-postgresql-test-dự-kiến); không tạo thêm contract SQL. [Runbook demo](../../docs/api/auth-runbook.md#7-datn-35--oap-t13--demo-xuyên-ui-db-và-gmail) giữ luồng UI/Gmail và giới hạn FR. Kết quả dưới là trên PG18 local sở hữu, không phải Neon hoặc dữ liệu nhân viên thật.

Ngày 18/11/2026, từ snapshot DATN-34 `7377dc6`, đã chạy:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server -count=1 -timeout=5m
python3 scripts/authdb/manage.py check
```

Guard trước/sau: PG18, đúng DB/user/owner, system ID7705732357505970219, public0 bảng. Bốn package đạt lần lượt20.494s/49.963s/4.465s/10.969s. Đây là chạy lại các ca hiện có, không cộng số unit tests vào số luồng E2E. Chạy suite khi không có suite DB/harness khác; browser localdev dùng DB auth_dev riêng, không mutation từ suite.

| Mã | File/test tái hiện chính (package migrations hoặc internal/repository/postgres) | Kết quả/phạm vi |
|---|---|---|
| OAP-DB01 | `oap_m1_integration_test.go`: `TestM1EmptyAndSeed`; `oap_m2_integration_test.go`: `TestM2EmptyAndUnusedDownUp` | Đạt đường rỗng đến head M2; seed đúng schema. |
| OAP-DB02 | `TestM1LegacyAndDownUp`, `TestM2LegacyPreservesDataAndStartsAfterEMPNumbers` | Đạt fixture legacy tổng hợp; ID/link/role/hash/email/session/code được bảo toàn theo snapshot, chỉ username bị bỏ ở M2. |
| OAP-DB03 | `TestM1PreflightRejectsBeforeMigration`, `TestM2PreflightRejectsBeforeDirty` | Đạt drift/duplicate/malformed/dependency guard; không cleanup tự động. |
| OAP-DB04 | `TestM1LegacyAndDownUp`, `TestM1PreflightRejectsBeforeMigration` | Đạt mapping tổng hợp và thiếu mapping bị chặn. Không xác nhận mapping dữ liệu Neon. |
| OAP-DB05 | `organization_catalog_integration_test.go`: `TestCatalogCRUDAndAudit`, `TestCatalogCurrentActorAndReferences`; concurrency: `TestCatalogConcurrentDuplicateAndStale` | Đạt ba danh mục, trim/code point/duplicate/no-op/stale/audit và reference. |
| OAP-DB06 | `organization_account_concurrency_integration_test.go`: `TestAccountCreateAndCatalogDeleteRealAdapters`; catalog concurrency: `TestCatalogDeleteWithAdminReferenceRace` | Đạt adapter create thật cạnh tranh delete và actor Admin có reference; khóa/FK không orphan. |
| OAP-DB07 | `TestAccountConcurrentCreatesAndEmailCollision`, `TestAccountManyCreatesKeepCodesUnique`, `TestEmployeeCodeAllocatorPreviewAndRollback`, `TestM2NextvalRollbackAndConcurrentConnections` | Đạt create nhiều connection, code unique, rollback có gap và preview không tiêu số. |
| OAP-DB08 | `TestM2SequenceInitialRange`, `TestEmployeeCodeExhaustionAndLargeFormat`, `TestAccountPreviewDoesNotConsumeAndSurvivesRepositoryRestart` | Đạt dải legacy/độ dài/overflow/restart repository. Không nhận đây là diễn tập deploy nhiều instance production. |
| OAP-DB09 | `TestAccountCreateWriteFailuresRollbackAllRows`, `TestAccountCommitOutcomeAndNoFalseSuccess`; HTTP: `TestAccountHTTPPersistsBeforeMailAndKeeps201ForMailOutcomes`, `TestAccountHTTPUnknownCommitSkipsMailAndCanReconcileByList` | Đạt write/audit/commit fault; connection độc lập thấy commit trước mail; ambiguity không gửi/retry. Mail port fake. |
| OAP-DB10 | `TestAccountActorChangesWhileWaiting`, `TestCatalogActorRecheckAfterLock`, `TestAccountReadsRecheckCurrentActor` | Đạt recheck role/status/cờ hiện hành dưới khóa/snapshot. Không có UI sửa quyền tài khoản cũ. |
| OAP-DB11 | `organization_profile_integration_test.go`: `TestSelfProfileProjectionAndCurrentState`, `TestSelfProfileConsistentSnapshot`, `TestSelfProfileMissingBasisAndMalformedData`; server: `TestSelfProfileApplicationPostgres` | Đạt self/other/missing, nullable/role không nhân row/email projection; Admin không bypass. |
| OAP-DB12 | `TestM1DDLFailureRollsBackAndLeavesDirty`, `TestM2DownRefusesDataAndUsedSequenceAtomically`, `TestM2DDLFailureRollsBackAndLeavesDirty` và down/up ở DB01/02 | Đạt trên DB case hy sinh. Down M1 mất dữ liệu bổ sung; M2 không phục hồi username, từ chối data/sequence đã dùng, không force dirty. |
| OAP-DB13 | `auth_integration_test.go`, `TestAccountApplicationRealSessionsAndComposition`, seed M1/M2; regression localdev DATN-34 | Đạt năm auth API và composition account không username. Fixture localdev đã kiểm DATN-34; không gọi suite bốn package là có chạy package localdev. |
| OAP-DB14 | `TestM2EmailNormalizationParityUsesActualPostgres`, `TestFindLoginIdentity`, `TestSelfProfileProjectionAndCurrentState` | Đạt Go–PG18 test/collation test và giữ email legacy gốc; collation/dữ liệu đích chưa kiểm. |
| Snapshot/literal | `TestCatalogPaginationSnapshotAndLiteral`, `TestAccountListSnapshotLiteralRolesAndProjection`, `TestSelfProfileConsistentSnapshot`, `TestAccountPreviewWhileCreateWaitsForCommit` | Đạt count/items cùng snapshot, q literal, projection và preview cạnh tranh. |

Fault injection lỗi DDL/write/commit không thay kiểm mất mạng vật lý. Race dùng connection/barrier và lock timeout có kiểm soát, không sleep ngẫu nhiên. Log/evidence chỉ tên ca/kết quả, không SQL parameter chứa dữ liệu cá nhân, password/hash/token hoặc raw error provider.

Migration/rollback vẫn dùng runner và bộ case hiện có, không chạy `cmd/migrate` loader production hoặc down trên DB demo đang dùng. Dừng app bằng Ctrl+C dọn đúng auth_dev vừa tạo, giữ container/volume. Giới hạn crash/kill9 và xử lý dirty xem các mục M1/M2 ở trên; không xem down là backup, không reset sequence để dùng lại mã.

## DATN-38 — PCA-T02 — schema đề nghị hồ sơ và thông báo

Ngày 22/11/2026. Schema head mới là `000006_pca_profile_change`; nguồn thiết kế tại [SQL plan mục9](../../docs/proposals/backend-profile-change-approval-sql-plan.md#9-sql-cụ-thể-cho-task-triển-khai). Đợt này chỉ bàn giao schema/fixture/guard, chưa có use case hoặc API PCA và chưa publish contract PCA vào Swagger.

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

**Tái hiện và dọn:** chạy đúng lệnh runner bên trên; các fixture dùng dữ liệu tổng hợp và DB case hy sinh, tự dọn theo runner. Không reset DB demo/volume hoặc force migration version. Chạy local và `/docs/` theo [hướng dẫn API](../../docs/api/README.md#datn-41--năm-api-đề-nghị-hồ-sơ); không cần thêm biến môi trường PCA.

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

## DATN-54 / MSK-T05 — thông báo kỹ năng

Hai API thông báo hiện có đọc được cả sự kiện hồ sơ và kỹ năng. Mỗi loại được kiểm đúng resource tương ứng; sai cặp được trả lỗi chung, không trả nội dung. Read vẫn chỉ dựa trên chủ thông báo và phiên thường, không cấp quyền mở đề nghị. Không thêm endpoint, migration, dependency hoặc polling.

Nguồn: [MSK mục 6.3](../../docs/proposals/backend-manual-skills.md#63-thông-báo), [canonical PCA](../../docs/api/profile-change-approval.openapi.json). Bản kiểm từ main `c72d3bd` sau PR #68, ngày 28/11/2026; macOS arm64, Go 1.27.4, Node 24.15.0, PostgreSQL 18.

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

## DATN-55 / MSK-T06 — đọc năng lực và gửi đề nghị kỹ năng

`internal/service/skillchange` bàn giao ports `Official`, `Submit`, `List`, `Read`; adapter `NewSkillChangeRepository` kiểm quyền/linkage hiện hành tại PostgreSQL. Đề nghị mới chỉ ghi request PENDING, key kết quả đầy đủ và thông báo Giám đốc trong cùng transaction; không sửa năng lực chính thức hoặc tạo audit lặp với request. Nguồn là [proposal mục 6.1–6.3](../../docs/proposals/backend-manual-skills.md#61-quyền-và-projection), [SQL plan mục 3–5](../../docs/proposals/backend-manual-skills-sql-plan.md#3-danh-mục-và-official) và [OpenAPI MSK](../../docs/api/manual-skills.openapi.json).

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

Service `skillchange` bổ sung `Approve`/`Reject` và `DecisionInput` cho MSK-T08. Adapter `SkillChangeRepository` ghi official khi chấp thuận, terminal request và thông báo owner trong cùng transaction. Nguồn áp dụng: [proposal mục 6.1–6.3](../../docs/proposals/backend-manual-skills.md#61-quyền-và-projection), [SQL plan mục 5/7](../../docs/proposals/backend-manual-skills-sql-plan.md#5-khóa-và-transaction-nghiệp-vụ) và [OpenAPI approve/reject](../../docs/api/manual-skills.openapi.json). Base `main d8b744c` có DATN-53/55 đã merge; không thay migration hoặc dependency.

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

Sáu API official/submit/list/detail/approve/reject nối `skillchange.Service` và adapter PostgreSQL từ DATN-55/56. Actor lấy từ phiên; handler không query DB. Nguồn HTTP: [canonical MSK](../../docs/api/manual-skills.openapi.json), quyền/semantics tại [proposal mục 6](../../docs/proposals/backend-manual-skills.md#6-contract-hành-vi). Tám API danh mục giữ nguyên; nhóm Swagger dev năng lực tại `/docs/skill-change.openapi.json` chỉ mở khi dependency có mặt.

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

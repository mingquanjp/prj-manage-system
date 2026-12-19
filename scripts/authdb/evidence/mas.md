# Bằng chứng MAS — tra cứu và phân công thủ công

[Bản đồ tài liệu](../../../docs/README.md) · [Runner PG](../README.md) · [Thiết kế và SQL/test plan](../../../docs/proposals/backend-manual-assignment-sql-plan.md)

## DATN-73 / MAS-T02 — Schema lượt giao và bảo toàn dữ liệu

Ngày kiểm: 12/12/2026. Nguồn: main `f0d5fafc94cc9d7dd748fa5fe14e16ec1c214067` cộng diff DATN-73 trên nhánh `feature/DATN-73-assignment-schema`; commit nền chưa chứa migration mới. Môi trường local: macOS 26.7.1, Go 1.27.4 darwin/arm64, Node 26.14.0, PostgreSQL 18 qua runner sở hữu. Dữ liệu tổng hợp, snapshot so sánh chỉ giữ trong bộ nhớ; không xuất credential, hash hoặc dữ liệu hồ sơ.

### Nguồn kiểm

SHA-256 của bốn nguồn migration/test tại lượt kiểm này, để phân biệt diff chưa commit với commit nền:

| Nguồn | SHA-256 |
| --- | --- |
| `migrations/000009_manual_assignment.up.sql` | `9a71407619ccca0cc290e79cacd525d453798567f348693f85fd809f54b8914c` |
| `migrations/000009_manual_assignment.down.sql` | `3b2d94c325ea6e0639cded2d81c295c32d3b54c2c26f3ea295c3182583d9f67d` |
| `migrations/mas.go` | `f68194247b2642fac82cf1ee72970e2a4629b73701f167ce7e95e702f75ef9af` |
| `migrations/mas_integration_test.go` | `63cb0d54526d493fa3fa028ba96904aec0bc1f05d3d0ea0d8bb85864dcecd048` |

### Phạm vi bàn giao

[Migration 000009](../../../migrations/000009_manual_assignment.up.sql) nâng cấu trúc lượt giao, thêm FK ghép, bộ trường kết thúc, unique một lượt mở/task và index phục vụ tải; bỏ bảng membership khi rỗng. [Guard Go](../../../migrations/mas.go) kiểm cùng nguồn SQL trước dirty; DDL kiểm lại dưới khóa. CLI migrate, localdev và integration runner đều nối guard này.

Đường nâng giữ dự án/nhóm/task/requirements/lịch sử PST hợp lệ cùng auth/OAP/PCA/MSK, không yêu cầu toàn miền dự án rỗng. Assignment/member/recommendation/worklog legacy hoặc dấu trạng thái, dependency ngoài inventory phải dừng để review mapping. Không chuyển dữ liệu chưa có mapping, không tự sửa/xóa hoặc ép version. Migration 000001–000008 giữ nguyên.

`end_reason` chỉ cần có nội dung Unicode; chưa áp giới hạn của endpoint kết thúc chưa triển khai. `adjust_reason` theo chuẩn MAS: có thì 1–2000 code point, không trắng/padding. FK `ended_by` dùng user ID; `assigned_by_employee_id` tiếp tục dùng employee ID.

### Ma trận MAS-DB01–03

Các test ở [mas_integration_test.go](../../../migrations/mas_integration_test.go), thực thi file migration qua driver hiện hành trên DB case PG thật.

| Ca | Test | Bằng chứng |
| --- | --- | --- |
| MAS-DB01 | `TestMASEmptyUpgradeAndHistoricalDownUp`, `TestMASUpgradePreservesPSTAndExistingDomains` | Nâng rỗng và nguồn head 8 có PST/auth/OAP/PCA/MSK; so dữ liệu trước/sau, giữ ID/liên kết user khác employee/hash/phiên/audit/notification/key; down/up với PST pending vẫn còn dữ liệu và khôi phục metadata head 8. |
| MAS-DB01 | `TestMASAssignmentConstraintsAndForeignKeys` | Enum, FK run–task/item–run–employee, actor user/employee, partial unique lượt mở, bộ kết thúc thiếu từng trường/Unicode trắng/thứ tự thời gian; lý do điều chỉnh và nội dung kết thúc. Ca xóa task chỉ có assignment kiểm riêng `NO ACTION`, tránh FK lịch sử/requirements che kết quả. |
| MAS-DB02 | `TestMASPreflightRefusesLegacyDriftAndDependenciesBeforeDirty` | 36 ca legacy, projection mâu thuẫn, drift, dependency và tên đích bị chiếm; từ chối trước dirty, giữ version 8 sạch và dữ liệu/schema. |
| MAS-DB03 | `TestMASDownRefusesDataStartAndDependencies` | 18 ca assignment/key/notification/Start/worklog/recommendation/dependency hoặc tên đích bị chiếm; từ chối trước dirty, giữ head 9 sạch và dữ liệu. |
| MAS-DB02/03 | `TestMASPostPreflightGuardUnderDDL` | Up/down × dữ liệu/dependency xuất hiện sau preflight: hai connection, advisory barrier và observer PG xác định; DDL từ chối, giữ dòng/view chen vào. Không sleep ngẫu nhiên. |
| MAS-DB03 | `TestMASDDLFailureRollsBackAndKeepsDirtyMetadata` | Fault sau DDL nhưng trước COMMIT, cả up/down: schema/dữ liệu rollback; metadata dirty đo riêng theo driver, chặn retry. |

Focused PostgreSQL: 7 nhóm `TestMAS` PASS, 21.818s, không skip. Fixture ghi trực tiếp chỉ kiểm migration/constraints, không là adapter phân công hoặc PM Start đã triển khai.

### Chạy lại và dọn

Tại source DATN-73, kiểm Go:

```sh
go vet ./...
go test ./... -count=1
go build ./...
```

Tại checkout giữ state runner sở hữu, đặt `MAS_SOURCE` tới checkout DATN-73. Nếu chính checkout đó giữ state, có thể dùng `MAS_SOURCE="$PWD"`. Không sao chép credential hoặc nạp `.env`.

```sh
MAS_SOURCE=/Users/quanjp/.codex/worktrees/datn-73-assignment-schema/ai-staffing
python3 scripts/authdb/manage.py check
# Focused trước khi cần chẩn đoán migration:
python3 scripts/authdb/manage.py run -- go -C "$MAS_SOURCE" test -tags=integration -p 1 ./migrations -run '^TestMAS' -count=1 -timeout=5m -v
# Regression tuần tự, gồm localdev và seed dùng head mới:
python3 scripts/authdb/manage.py run -- go -C "$MAS_SOURCE" test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
# Sau suite, kiểm DB gốc rỗng và không còn case bỏ lại:
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$MAS_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Mỗi test tạo/dọn đúng DB case qua runner. Không dùng down để xóa dữ liệu nhằm vượt guard; không destroy cluster để sửa một ca fail. Preflight từ chối giữ version sạch. Với fault hoặc guard từ chối sau preflight, các ca đã chạy ghi dirty 9 khi up, dirty 8 khi down dù cấu trúc/dữ liệu đã rollback. Đây là kết quả driver thực tế, không phải quyền force version hoặc tự retry.

Down chỉ dùng DB case có thể bỏ sau kiểm thử, không thay backup. Nguồn có phân công/Start hoặc dữ liệu chưa xác định phải giữ để review; không hạ trạng thái dự án hay xóa lịch sử cho đủ điều kiện down.

### Kết quả kiểm và review

| Cổng | Kết quả thực chạy ngày 12/12/2026 |
| --- | --- |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` PASS. |
| PostgreSQL tuần tự | Cả sáu package PASS: migrations 66.227s, repository 116.431s, HTTP 18.939s, server 38.312s, localdev 1.108s, seed 1.158s. Regression auth/OAP/PCA/MSK/PST chạy với head 9; test migration lịch sử giữ mốc tương ứng. |
| Cleanup | `manage.py check` xác nhận PG18/owner/cluster và DB gốc 0 bảng; `TestAuthRepositoryRootRemainsEmpty` PASS 0.255s, không còn DB case bỏ lại. |
| Thiết kế/contract/Swagger/harness | Cổng static ở [tickets mục 4](../../../docs/proposals/backend-manual-assignment-tickets.md#4-cổng-kiểm-theo-phạm-vi) PASS: 76/76 tests, không skip; checker 10 API planned, 10 WBS/task, 13 phụ thuộc, 10 sơ đồ parse được, `incomplete=false`. Parser Mermaid dùng bundle VS Code hiện có qua `MERMAID_PREVIEW_DIR`. |
| Nguồn/diff | Harness 635 nguồn PASS; `git diff --check`, whitespace file mới và gofmt PASS. Đối chiếu liên kết file ở các điểm vào/evidence không thiếu đích; đây không phải kiểm mọi anchor hoặc ngữ nghĩa tài liệu. |

Các kiểm tra trên chạy tại worktree DATN-73. Runner PG giữ state tại `/Users/quanjp/Projects/ai-staffing`, truyền `go -C` tới worktree trong lệnh tái hiện. Không mở CLI production hoặc đọc cấu hình `.env` để chạy test.

Tự review và hai sub-agent review độc lập đã đối chiếu SQL, nghiệp vụ, consumer, convention và ma trận/log kiểm. Các góp ý đã xử lý và kiểm lại; lượt cuối không còn finding P1/P2/P3 trong phạm vi đã đọc. Nhận xét runtime của reviewer dựa trên log root chạy, không là một lượt DB độc lập thứ hai.

CI bổ sung `cmd/seed` vào integration tuần tự. Chưa chạy GitHub Actions cho diff này vì chưa commit/push; kết quả local không được gọi là CI remote đã đạt. Không chạy browser hoặc FE vì ticket này không đổi UI/API; regression HTTP cũ không chứng minh các API MAS planned đã triển khai.

### Giới hạn và đầu ra tiếp nhận

DATN-74/75 nhận schema 9, fixture bảo toàn dữ liệu và guard; DATN-76 dùng cùng cấu trúc. API/UI MAS, writer phân công/thông báo TASK và PM Start còn planned. Bằng chứng schema không xác nhận các luồng đó hoặc công thức gợi ý đã chạy.

Lượt này không áp Neon hoặc DB ứng dụng thật, không chuyển legacy có dữ liệu. Fault DDL/barrier được gây có kiểm soát, không chứng minh mọi lỗi hạ tầng vật lý. Test PST lịch sử được giữ tại mốc 8; regression consumer hiện hành dùng head 9. Seed/localdev tiếp tục dùng dữ liệu tổng hợp hiện có, chưa dựng demo MAS toàn luồng.

## DATN-74 / MAS-T03 — Tra cứu nghề nghiệp và preview tải

Ngày kiểm: 12/12/2026. Nguồn: main `c2b5cf54159ea1d53a335d738a79824acf2dabcf` cộng diff trên nhánh `feature/DATN-74-assignment-reads`. Phần đọc được giữ giống hệt trong bản ghép DATN-75 để kiểm các consumer cùng nhau. Dữ liệu tổng hợp trên PG18 test sở hữu; không dùng `.env`, DB ứng dụng hoặc Neon.

### Ports cho phần API và UI tiếp nhận

[Read service](../../../internal/service/manualassignment/read.go) cung cấp `Directory`, `Personnel`, `Context`, `Candidates` và `Preview`; [PostgreSQL adapter](../../../internal/repository/postgres/manual_assignment_read.go) kiểm quyền, dữ liệu, count và tải trong một transaction REPEATABLE READ chỉ đọc. Directory dựa vào trách nhiệm PM/PTCM hiện hành, không dựa vào role hệ thống. Context/candidates/preview yêu cầu PTCM đúng dự án.

Projection chỉ chứa nhận diện, công tác, kỹ năng chính thức và tải tổng hợp. Chi tiết phân trang kỹ năng riêng; lookup `employee_id` ở page 1 lấy người ngoài trang đang xem. NULL không được đổi thành 0; số năm lịch sử giữ nguyên. Hai cờ CV/kết quả thực hiện trả false vì chưa hỗ trợ dữ liệu đó.

[Kiểu dùng chung](../../../internal/service/manualassignment/common.go) giữ cấu trúc fingerprint và chuẩn hóa nháp cho cả đọc lẫn xác nhận. Fingerprint kỹ năng giữ absence, không gồm note/năm; fingerprint đặc tả không gồm nhãn hoặc thứ tự requirement. Preview cộng tải hiện hành một lần/người, dùng decimal chính xác, không giữ chỗ và không ghi assignment/key/thông báo. Thiếu lý do mandatory được cảnh báo ở preview; confirm kiểm điều kiện bắt buộc.

### Ca kiểm và giới hạn bằng chứng

Các test nằm tại [read integration](../../../internal/repository/postgres/manual_assignment_read_integration_test.go), [preview snapshot](../../../internal/repository/postgres/manual_assignment_preview_snapshot_integration_test.go), cùng unit trong package service.

| Phần | Ca kiểm |
| --- | --- |
| MAS-DB04 | Quyền PM/PTCM, không bypass theo role; literal `%`/`_`/`\`, lọc kết hợp, trang rỗng, lookup ngoài trang và 22 kỹ năng phân trang riêng. Fixture nới riêng constraint vị trí để kiểm đọc legacy NULL; years `999.9` được giữ, không nhận đã chuyển dữ liệu legacy. |
| Snapshot đọc | Connection thứ hai thay quyền/eligibility sau count và đổi official sau count kỹ năng; kết quả vẫn cùng snapshot, phép đọc kế tiếp thấy thay đổi. Preview cũng kiểm official và tải đổi giữa các lần đọc qua connection khác. |
| MAS-DB05 | Nhiều task cùng/người khác, nhiều dự án mở và dự án đóng, task kết thúc bị loại. Tổng `200000003.98` và tải dự kiến `200000006.98` vẫn chính xác, không ép về giới hạn estimate của một task. Preview không ghi nghiệp vụ; fingerprint cũ trả stale. |
| Unit | Vector fingerprint cố định, absence khác BASIC, đổi nhãn/thứ tự không stale giả; Unicode/NUL, min_years 0–60, phân biệt NULL/0, lý do 2000 sau trim và không đổi nháp caller. |

`go vet ./...`, `go test ./... -count=1` và `go build ./...` PASS trên cả nhánh đọc độc lập lẫn bản ghép xác nhận. Bản ghép chạy toàn bộ integration tuần tự sau sửa mapper actor/project và các góp ý review:

| Package | Kết quả PG thật |
| --- | --- |
| migrations | PASS — 69.074s |
| internal/repository/postgres | PASS — 143.950s; toàn bộ repository, gồm đọc/preview và consumer phân công trong bản ghép |
| internal/transport/http | PASS — 21.203s, regression API hiện có |
| cmd/server | PASS — 38.555s |
| cmd/localdev | PASS — 1.421s |
| cmd/seed | PASS — 1.426s |

Môi trường: Go 1.27.4 darwin/arm64, Node 26.14.0 và PostgreSQL 18 đã được runner xác minh owner/cluster. Kiểm tĩnh PASS 76/76, không skip; feature-plan giữ 10 operation planned, 10 WBS/ticket, 13 cạnh phụ thuộc và 10/10 sơ đồ được parse. Cleanup PASS (`TestAuthRepositoryRootRemainsEmpty`, 0.586s): không còn DB case bỏ lại; probe cuối xác nhận DB gốc vẫn 0 bảng public.

### Chạy lại

Tại root source cần kiểm: `go vet ./...`, `go test ./... -count=1`, `go build ./...`. Từ checkout giữ state runner sở hữu, kiểm môi trường rồi truyền đường dẫn source:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./internal/repository/postgres -run '^TestManualAssignment' -count=1 -timeout=5m
```

Regression đầy đủ và kiểm cleanup theo [runbook runner](../README.md#regression-và-head-hiện-hành). Không chạy suite DB song song. Các fixture tổng tải là writer kiểm soát chỉ dùng kiểm đọc; chúng không thay bằng chứng transaction confirm.

Ticket này chưa nối HTTP/UI MAS. Canonical và Swagger tiếp tục giữ trạng thái planned; không nhận FR-042 toàn bộ, CV, lịch sử thực hiện hoặc điểm gợi ý. Migration/head 9 giữ nguyên. Bản chung của DATN-74 là đầu vào của DATN-75; khi bàn giao Git, PR xác nhận cần dùng đúng bản đọc này.

## DATN-75 / MAS-T04 — Xác nhận nguyên tử và tra kết quả

Ngày kiểm: 12/12/2026. Nguồn: main `c2b5cf54159ea1d53a335d738a79824acf2dabcf` cộng diff DATN-74 và `feature/DATN-75-assignment-confirm`. Các nguồn dùng chung của DATN-74 trong bản ghép giống từng byte với nhánh đọc; DATN-75 bổ sung phần xác nhận và thông báo bên dưới. Không đổi migration, HTTP router, composition root hoặc UI.

### Contract cho consumer

[Confirm service](../../../internal/service/manualassignment/confirm.go) nhận 1–20 dòng, key UUIDv4 lowercase và dựng hash từ đúng payload chuẩn hóa; kết quả chỉ được trả sau commit đã xác nhận hoặc ledger hợp lệ. [Adapter](../../../internal/repository/postgres/manual_assignment_confirm.go) hợp nhất khóa users/employees theo ID rồi project, catalog, group/task và dữ liệu phụ thuộc. Actor/PTCM được kiểm trước ledger; replay hợp lệ được tra trước stale và eligibility của lượt giao mới.

Assignment MANUAL, task ASSIGNED/current/first_assigned_at, lịch sử actor user, thông báo recipient user và kết quả key đầy đủ lưu cùng transaction. Không tạo audit trùng. `Result` dùng READ COMMITTED, đợi khóa actor rồi đọc ledger bằng statement mới; `ErrResultNotFound` vẫn có nghĩa chưa xác định. `ErrCommitUnknown` không cho phép báo thành công, suy rollback hoặc tự gửi lại. Các lỗi DB/timeout giữ riêng với cancellation của caller.

Validator thông báo mở đúng `TASK_ASSIGNED/TASK`; [test mixed types](../../../internal/repository/postgres/manual_assignment_notification_integration_test.go) giữ đọc/count/filter/own-read cùng hồ sơ và kỹ năng. Đây là fixture kiểm bên đọc; tác động writer được kiểm riêng bằng Confirm thật. Canonical PCA/Swagger chưa kích hoạt sự kiện mới; phần HTTP thuộc MAS-T06.

### Ma trận PG

| Phần | Test và kết quả cần đối chiếu |
| --- | --- |
| MAS-DB06 | `TestMASConfirmBatchAndImmutableReplay`, `TestMASConfirmValidationRightsAndStale`, `TestMASConfirmMandatoryReasonBoundaries`: batch 1/20, từ chối 21/trùng/ngoài phạm vi, quyền, absence/stale và lý do sau trim. Đọc Context sau Confirm thật đối chiếu assignment/người/thời điểm, không còn cho giao đầu. |
| Nguyên tử | `TestMASConfirmWriteFaultsRollbackWholeBatch`: fault ở assignment/task/history/notification của dòng thứ hai và ledger cuối; rollback cả dòng đầu. |
| MAS-DB07 | `TestMASConfirmCommitOutcomesAndResultNotFound`, `TestMASResultWaitsConfirmOrRemainsUnknown`: rollback đã xác định, mất xác nhận commit, lookup trước/sau actor lock; replay trả ID/thời điểm cũ, hash khác conflict và key hết 24 giờ không được dùng lại. |
| MAS-DB08 | `TestMASConfirmRacesActualAdapters`: cùng/khác key, cùng người xuyên dự án và race với PST appoint/edit, MSK Submit/Approve thật; hai thứ tự bằng hai connection/barrier, có quan sát lock PG, không sleep ngẫu nhiên. |
| Recheck | `TestMASConfirmRechecksActorTargetAndTimeout`: actor/target đổi cờ, trạng thái hoặc linkage sau khi chờ khóa; writer kiểm soát. Timeout khóa và hủy caller giữ đúng loại lỗi, không ghi một phần. |
| MAS-DB09 phần thông báo | `TestMASNotificationMixedReadAndSnapshot`, `TestMASNotificationTaskReadFaults`: mixed types, count/snapshot, own-read và đọc lặp; mất xác nhận read được đối soát DB. |

Các ca trong ma trận đều nằm trong lượt PG đầy đủ của bản ghép đã ghi tại [DATN-74](#datn-74--mas-t03--tra-cứu-nghề-nghiệp-và-preview-tải), sau bản sửa cuối; không lấy kết quả unit thay transaction PG. Unit kiểm phân loại lỗi DB, deadline và commit chưa rõ; 12 ca tại biên actor/project kiểm riêng lỗi driver đi cùng cancellation. Kiểm tĩnh và Go trên hai nhánh đều đạt; chưa chạy CI remote vì chưa commit/push.

### Kiểm replay ở múi giờ UTC

Lượt CI Linux/UTC đầu phát hiện assertion `reflect.DeepEqual` phân biệt `time.Location` của giá trị PostgreSQL với JSON dù cùng thời điểm. Bản sửa chỉ đổi test: so đủ project/cờ replay, số lượng/thứ tự và mọi ID; `CommittedAt` cùng từng `AssignedAt` được so bằng `Time.Equal`, không làm tròn hoặc cho sai số. Code nghiệp vụ giữ nguyên.

Trên source `efb678805c429faca74c72c00ed518cdab177378` cộng diff assertion này, PG thật chạy lại `TestMASConfirmBatchAndImmutableReplay` PASS với `TZ=UTC` (1.909s) và `TZ=Asia/Ho_Chi_Minh` (1.302s). Lệnh tái hiện: đặt `TZ` tương ứng trước runner rồi chạy package repository với `-run '^TestMASConfirmBatchAndImmutableReplay$' -count=1`. Các kết quả local trước đó giữ nguyên phạm vi nguồn đã ghi; lượt CI sau bản sửa được đối chiếu tại PR.

### Chạy lại và tiếp nhận

Từ checkout giữ state runner, sau `check` đã xác nhận PG18/owner, chạy tuần tự:

```sh
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Fixture dùng ID user khác employee. Trigger và wrapper commit gây lỗi có kiểm soát; không phải bằng chứng outage vật lý hoặc mọi lỗi mạng. Hai nhánh đã tự review và được review chéo/độc lập về nghiệp vụ, transaction, convention và bằng chứng; nguồn review không thay PG runtime. Mapper actor/project giữ lỗi driver tại biên MAS thay vì chuyển qua mapper PST; 12 ca unit dùng DB giả kiểm riêng Context/Confirm với lỗi kết nối và cancellation. Predicate giao đầu dùng chung, doc comment và ca đối chiếu Context đã được kiểm lại.

Đầu ra cho MAS-T05/T06 là ports/result/error, thứ tự khóa, fingerprint và fixture. PM Start/my-tasks, HTTP/body/CSRF, browser và công bố sự kiện TASK thuộc các ticket tiếp nhận; chưa ghi nhận đạt từ các test này. Không thay/thu hồi phân công, công thức gợi ý hoặc cấp quyền mới; chưa kiểm Neon/HTTPS/deploy. Không tự chuyển Jira Done hoặc thao tác Git.

## DATN-76 / MAS-T05 — PM bắt đầu dự án và đọc việc chính chủ

Ngày kiểm: 12/12/2026. Nguồn: `main 89628b8a17ce521cf9e722a7108c047e8d07450f` cộng diff `feature/DATN-76-project-start-own-tasks`. Schema giữ head 9. Không đổi migration, HTTP/router, Swagger hoặc frontend.

### Đầu ra cho consumer

- [Start service](../../../internal/service/manualassignment/start.go) nhận `StartInput` với actor server, project và `expected_status=PLANNING`. [Adapter](../../../internal/repository/postgres/manual_assignment_start.go) khóa user/employee actor → project → task chứng minh: task ASSIGNED phải có assignment mở khớp current assignee. Kiểm PM hiện hành trước lỗi trạng thái; project/history cùng giao dịch và thời điểm. Task vẫn ASSIGNED, không thêm worklog/thông báo. Lỗi mới `ErrProjectAlreadyStarted`, `ErrNoAssignedTasks`; commit chưa rõ dùng `ErrCommitUnknown`, không tự retry. Consumer đối soát bằng GET project, không suy actor Start từ trạng thái đơn.
- [MyTasks service](../../../internal/service/manualassignment/my_tasks.go) cung cấp `ListMyTasks` và `MyTask`. [Adapter](../../../internal/repository/postgres/manual_assignment_my_tasks.go) suy employee từ actor, chỉ đọc assignment mở/current khớp; quyền/count/items/spec cùng snapshot REPEATABLE READ. DTO riêng theo canonical, không mở workspace, note project hoặc liên hệ riêng tư; `execution_available=false`. Người giao được tra theo employee lịch sử, không áp điều kiện phiên của người giao lên quyền chính chủ.
- DATN-77 tiếp nhận ports/kết quả/lỗi để nối HTTP; DATN-80 nối Start/my-tasks UI. FR-033 chưa được nhận đủ luồng API/UI chỉ từ backend này; FR-049 còn Partial, chưa có lịch sử đóng góp hoặc thao tác execution.

### Ma trận MAS-DB09 phần Start/my-tasks

| Nhóm | Test / bằng chứng |
| --- | --- |
| Luồng thật | `TestMASProjectStartAfterActualConfirm`, `TestMASMyTasksActualConfirmAndProjection`: Confirm thật → own-read PLANNING → Start thật → own-read IN_PROGRESS; task/assignment giữ nguyên, history đúng actor/time, không thêm worklog/thông báo Start. |
| Quyền và điều kiện Start | `TestMASProjectStartRightsAndState`: PM/PTCM, Director/Admin riêng, PM=PTCM, limited/locked/inactive; từ chối ASSIGNED không có lượt giao, lượt đã kết thúc hoặc lệch current assignee. Target locked không bị dùng như điều kiện phiên PM. |
| Nguyên tử và commit | `TestMASProjectStartFaultsAndCommitOutcome`: fault update/history, rollback/deferred và mất xác nhận commit; kiểm project/history sau lỗi, không success giả hoặc retry. Fault gây có kiểm soát, không đại diện mọi outage vật lý. |
| Cạnh tranh | `TestMASProjectStartConcurrent`, `TestMASProjectStartRacesActualConfirm`: hai connection/barrier và observer lock PG, Start/Start và hai thứ tự Start/Confirm dùng adapter thật. |
| Kiểm lại quyền | `TestMASProjectStartRechecksRightsAndTimeout`: writer kiểm soát thay cờ, trạng thái, liên kết và PM khi Start chờ khóa; timeout/caller cancel giữ đúng lỗi. Đây không phải bằng chứng adapter thay PM. |
| Đọc chính chủ | `TestMASMyTasksCurrentOwnershipAndSession`: assignment kết thúc/lệch người, task không có, role tổ hợp không bypass, limited/locked/inactive và thay linkage hợp lệ. List rỗng/trang/filter/literal, dữ liệu công tác NULL và enum đọc được kiểm trong luồng projection. |
| Snapshot và lịch sử người giao | `TestMASMyTasksReadSnapshot`, `TestMASMyTaskDetailSnapshot`: connection thứ hai thay quyền/lượt giao sau count hoặc thay requirements/người giao sau summary; lần đọc giữ snapshot, lần sau thấy thay đổi. `TestMASMyTaskKeepsHistoricalAssignerAfterUserRelink` giữ employee/assignment/time sau relink hợp lệ, actor owner cũ bị từ chối sau relink. |

Fixture ban đầu gán `employees.user_id=NULL` bị PostgreSQL từ chối bởi NOT NULL (SQLSTATE 23502). Đã thay bằng relink sang user tổng hợp hợp lệ, giữ FK/constraint. Không nhận tình huống NULL đó là lỗi sản phẩm đã tái hiện. Bỏ join users thừa ở projection người giao là đơn giản hóa truy vấn; vị trí công tác NULL chỉ được dựng bằng fixture legacy có giới hạn đã chú thích, không sửa schema sản phẩm.

### Kết quả và cách chạy lại

Môi trường: Go 1.27.4 darwin/arm64, Node 26.14.0, PostgreSQL 18 do runner xác minh owner/cluster. Không dùng DB localdev/Neon hoặc credential ngoài runner.

- Go vet, unit tests, build toàn repo và vet test integration repository: PASS trên bản sửa cuối.
- Kiểm tĩnh: 76/76 PASS, không skip; parser Mermaid dùng bundle VS Code hiện có. Feature-plan giữ 10 operation planned, 10 WBS/ticket, 13 cạnh phụ thuộc và 10 sơ đồ parse được. Kiểm này không thay runtime/visual.
- PG Start focused: PASS (12.705s). PG own-task focused sau sửa fixture/relink: PASS (1.957s).
- Lượt integration đầy đủ: migrations PASS 66.575s; repository FAIL do fixture NULL nêu trên; HTTP PASS 15.619s, server PASS 37.454s, localdev PASS 1.244s, seed PASS 1.206s. Sau sửa, chạy lại toàn bộ repository và cleanup riêng như dưới; không sửa kết quả lượt thất bại thành PASS.
- Repository sau sửa: PASS 144.319s, chạy lại toàn bộ package trên bản query/fixture cuối, gồm toàn bộ ca MAS mới và regression repository các miền hiện có.
- Cleanup sau suite: PASS `TestAuthRepositoryRootRemainsEmpty` (0.319s); runner check xác nhận PG18, owner đúng, root 0 bảng public và không còn DB case bỏ lại.

Tại root source: `go vet ./...`, `go test ./... -count=1`, `go build ./...`, `go vet -tags=integration ./internal/repository/postgres`; cổng static theo [tickets mục 4](../../../docs/proposals/backend-manual-assignment-tickets.md#4-cổng-kiểm-theo-phạm-vi). Từ checkout đang giữ state runner sở hữu:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./internal/repository/postgres -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Nhóm focused dùng `-run '^TestMASProjectStart'` hoặc `-run '^TestMASMyTask'` tại package repository. Không chạy suite DB song song. Giữ tài nguyên runner local; cleanup ở đây kiểm root/case DB, không nhận đã destroy container.

Review nguồn độc lập và review chéo đã rà nghiệp vụ, khóa, transaction, projection, comment và giới hạn test. Kết quả runtime do agent chính chạy qua runner; source review/unit không thay HTTP/browser. Review evidence cuối được đối chiếu riêng với kết quả repository/cleanup. Chưa commit/push hoặc cập nhật Jira.

## DATN-77 / MAS-T06 — Mười API MAS

Nguồn: `main` sau PR #105 (`2c0602f3f301cf800e9a862122b57d206269cc25`), diff DATN-77 chưa commit. Kiểm ngày 12/12/2026. Canonical MAS giữ 10 method/path; quyền và transaction dùng đầu ra DATN-74/75/76. HTTP, DTO, composition và Swagger được nối trong task này; không có migration hoặc dependency mới.

### Phạm vi và đầu ra

- Production/localdev dùng composition chung. Router giữ 58 operation cũ, thêm 10 MAS; Swagger dev chọn đúng dependency được lắp, production không mở docs.
- Actor từ phiên thường; PM/PTCM theo trách nhiệm hiện hành. Directory chỉ trả dữ liệu nghề nghiệp; my-tasks chỉ mở lượt giao chính chủ, không cấp quyền workspace.
- Confirm trả 201 cho lần đầu/replay hợp lệ. Lookup trả 200 cho record còn hạn; 404 `RESULT_NOT_FOUND` không chứng minh rollback. Key chỉ ở header Confirm/body lookup, không URL/log. Start đối soát bằng GET project.
- PCA canonical hỗ trợ tường minh ba cặp hồ sơ/kỹ năng/task. Writer Confirm thật tạo TASK_ASSIGNED/TASK; read không thay quyền tài nguyên. UI tiếp nhận thuộc DATN-78–80.

### Ma trận HTTP và PostgreSQL

| Ca | Test và mức bằng chứng |
| --- | --- |
| 10 operation, quyền dữ liệu và luồng ghi | `TestMASApplicationPostgresTenOperationsAndNotifications`: fixture dự án/task dựng qua HTTP PST; GET context/candidates, preview không ghi, Confirm thật, replay/lookup/conflict/expired, own list/detail, PM Start và history actor. |
| Thông báo trộn | Cùng test trên: hai TASK event từ Confirm thật cùng profile/skill event dựng bằng fixture chỉ để kiểm đọc hỗn hợp và own-read. Không nhận hai fixture đó là bằng chứng writer hồ sơ/kỹ năng mới. Regression writer cũ thuộc suite hiện có. |
| Request/security | `TestMASApplicationPostgresGuardsAndStrictRequests`: PM/PTCM/Admin/nhân viên/limited, query/key/media/Origin/CSRF sai, JSON thừa/trùng/UTF-8/NUL; socket chunked không Content-Length, 65536/65537 byte cho preview và Confirm. |
| Batch và rollback | `TestMASApplicationPostgresBatchFailureAndDatabaseRollback`: stale theo index request gốc, task ngoài phạm vi trả 404 chung không items, trigger lỗi notification rollback assignment/task/history/ledger/thông báo. |
| Commit chưa rõ | `TestMASApplicationPostgresCommitUnknownAndReconciliation`: Confirm và Start commit trên PG thật rồi wrapper driver trả EOF; HTTP503 COMMIT_OUTCOME_UNKNOWN, không retry, đối soát qua router production. Đây là fault kiểm soát, không phải cắt mạng vật lý. |
| Timeout DB | `TestMASApplicationPostgresDatabaseTimeout`: connection khác khóa bảng task; request chờ đến thời hạn repository và trả503, không ghi. Không nhận là DB vật lý outage. |
| HTTP/unit/Swagger | `TestManualAssignmentHTTP*`, cancellation matrix có MAS, `TestManualAssignmentSwagger*` và inventory: DTO/mã lỗi, null/field/key/query, lỗi hủy thuần so với DB/commit chưa rõ, 16 tổ hợp dependency, route/Swagger68. Fake service chỉ kiểm HTTP, không thay PG. |

Các race hai connection/barrier của Confirm/Start/read tiếp tục dùng lại nguồn DATN-74–76 và được chạy regression repository. Task này không thay giao thức khóa hoặc nhận tests HTTP là race mới.

### Kết quả và cách chạy

Runner xác minh PostgreSQL18, owner `ai_staffing_test`, cluster `7705732357505970219`, root0 bảng public trước suite. Không đọc `.env`, không dùng DB localdev/Neon hoặc DATABASE_URL thay runner. Go1.27.4/Node26.14.0 trên darwin/arm64.

- Go vet, unit toàn repo, build: PASS; kiểm lại package HTTP sau sửa tên helper: PASS0.566s.
- Kiểm tĩnh: 78/78 PASS, không skip. Feature-plan10 operation implemented, 10 WBS/ticket, 13 cạnh và 10 Mermaid parse được; không thay kiểm ngữ nghĩa/visual/runtime. Harness668 nguồn PASS; diff check PASS.
- PG regression tuần tự: PASS migrations65.000s, repository141.541s, HTTP17.675s, server52.329s, localdev1.147s, seed1.275s. Đây là regression các miền auth/OAP/PCA/MSK/PST/MAS, không phải chỉ compile hoặc route inventory.
- Focused HTTP+PG trên bản test cuối: PASS15.121s, gồm assertion history rollback và own404 trên task đã giao. Cleanup/root và runner check: PASS; root0 bảng public, không còn DB case bỏ lại. Giữ cluster test local, không destroy container.
- Vet integration cmd/server: PASS.

Hai lượt focused trước bản cuối thất bại: fixture key hết hạn không giữ chính xác cửa sổ24h (18.497s), sau đó test Start giải mã JSON vào model không có JSON tags (16.188s). Fixture đã dịch created/expires cùng25giờ; test Start dùng DTO kiểm có tags. Transport Start dùng DTO tường minh theo canonical. Không sửa kết quả các lượt thất bại thành PASS hoặc coi lỗi fixture/decoder là lỗi transaction.

Từ root source chạy Go và cổng static theo [tickets mục4](../../../docs/proposals/backend-manual-assignment-tickets.md#4-cổng-kiểm-theo-phạm-vi). Từ checkout giữ state runner sở hữu, chạy tuần tự:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./cmd/server -run '^TestMASApplicationPostgres' -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C <source> test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

### Review và giới hạn

Tự review, review chéo implementer và một sub-agent độc lập đã đối chiếu quyền, DTO, parsing, lỗi, transaction boundary, convention và test. Đã bỏ tham số variadic không cần thiết ở đăng ký route, nhóm lại import và đặt tên helper theo mục đích. Review evidence đối chiếu riêng với log thực chạy; finding P3 về assertion history rollback đã bổ sung truy vấn và kiểm lại focused. Kết quả cuối đã có PG/cleanup như trên.

Không kiểm browser hoặc nối UI ở task này. Không kiểm HTTPS/Neon/deploy/pentest, mọi dạng lỗi mạng hoặc outage vật lý. Các trạng thái execution đọc được trong canonical không đồng nghĩa đã có API thực hiện. Không commit/push/merge hoặc thay đổi Jira.

## DATN-78 / MAS-T07 — Tra cứu nghề nghiệp cho PM/PTCM

Nguồn: main `067aa19625e14e9c768cda20b04f824f6788fd77` cộng diff chưa commit của `feature/DATN-78-professional-personnel-ui`. Lượt kiểm phiên 12/12/2026, browser hiển thị giờ địa phương sau 00:00 ngày13/12. Dữ liệu tổng hợp trên PostgreSQL18 do runner sở hữu; không dùng localdev/Neon. Chrome được kiểm qua API DOM và viewport; adapter tests không thay browser.

### Phạm vi và bằng chứng

- `/personnel` chỉ mở sau GET kiểm quyền server thành công, kể cả kết quả rỗng. Không suy trách nhiệm dự án từ role hoặc trang đầu danh sách project. URL trực tiếp ngoài quyền dừng tại thông báo, không lặp GET403/kiểm phiên.
- GET phòng ban/vị trí nhận thêm PM/PTCM hiện hành theo chốt của Quân; giữ ID/tên/phân trang, không mở mutation, cấp bậc hoặc menu quản trị. Kiểm quyền và dữ liệu cùng snapshot đọc.
- List/detail nghề nghiệp riêng, bộ lọc và trang kỹ năng độc lập; không có note kỹ năng, liên hệ hành chính hoặc dữ liệu CV giả. FR-042 vẫn Partial.

| Ca | Kết quả và tầng kiểm |
| --- | --- |
| D78-B01 — tra cứu/chi tiết | Browser + API/PG: PTCM tìm nhân viên, chọn phòng125 ở picker nhiều trang và nhận kết quả rỗng; danh sách có trang2. Chi tiết nhân viên có25 kỹ năng, trang2 có5 mục. Mở/đóng giữ query; Escape trả focus về trigger hoặc heading khi trigger đã rời DOM. |
| D78-B02 — giá trị hiển thị | Browser: phòng/cấp bậc NULL hiển thị Chưa cung cấp; số năm NULL, `0.0`, `88.8` được phân biệt, không cắt dữ liệu lịch sử. Vị trí bắt buộc vẫn lấy giá trị thật; không nới constraint để dựng fixture. Sau phân công, tải đổi từ0 thành1 việc/2.50giờ, rồi4 việc/10.00giờ và1 dự án. |
| D78-B03 — quyền | Browser: PM thuần đọc được picker126 lựa chọn và directory; Admin-only/HR-only mở URL trực tiếp bị chặn, menu tra cứu không hiện. Thu hồi PTCM + me503 dọn chi tiết/danh sách, không khôi phục người cũ. HTTP+PG kiểm thêm outsider, limited, dự án đóng và chuyển trách nhiệm. |
| D78-B04 — màn nhỏ | Chrome viewport thực `innerWidth=375`, document width375 và dialog width375; không tràn ngang trang. Detail đọc được, Escape/Đóng có đích focus. Không suy mọi thiết bị từ một viewport. |
| Adapter/resource | 10 tests personnel và4 tests capability: query/DTO/Unicode/năm, picker đủ trang, detail404, abort/phản hồi muộn và dọn trước me503. HTTP giả chỉ chứng minh logic frontend. |

### Kiểm thực chạy

- `pnpm check`: PASS354 FE tests,15 harness tests; lint/format/typecheck/build đạt, không skip. Vite vẫn cảnh báo chunk trên500KiB; không đổi ngưỡng để làm xanh.
- `go vet ./...`, `go test ./... -count=1`, `go build ./...`: PASS.
- `TestCatalogApplicationProjectResponsibilityRead` qua runner: PASS3.639s. Test dùng API dự án tạo trách nhiệm thật; GET/deny không sinh audit. Không dùng global role giả cho PM/PTCM.
- Regression PG tuần tự sáu package: migrations81.902s, repository151.099s, HTTP17.606s, server53.827s, localdev1.185s, seed1.909s. Source tại lượt này gồm quyền catalog; bản sửa log hủy tiếp nối được kiểm riêng bên dưới.
- Cổng static MAS:78 tests PASS,10 operations implemented/10 WBS/13 phụ thuộc,10 sơ đồ parse được; harness676 nguồn tại lượt kiểm đầu. Không coi đây là bằng chứng runtime.
- Browser dùng checkout kiểm ghép DATN-78/79 từ cùng main. Lượt harness đầu PASS971.42s:4 assignment/4 thông báo,1 lần mất phản hồi sau commit, không có dòng fault đã bị từ chối. Runner check giữ PG18/owner/root0bảng; root-empty PASS0.529s, không còn case bỏ lại.

### Review và phần tiếp nối

Review độc lập kiểm quyền/canonical, adapter/resource, convention và phân tầng bằng chứng. Hai vấn đề UI được sửa trước kiểm: mở detail không tải lại list và refresh nền giữ trang kỹ năng. Guard URL trực tiếp chỉ mount directory sau probe có quyền để tránh vòng403→me200→mount lại.

Cách chạy lại dùng [runbook](../../../docs/api/auth-runbook.md), mục13 bổ sung tại DATN-79, khi có cả DATN-79; source78 riêng vẫn chạy `pnpm dev` với dự án tự tạo. Giới hạn: CV/kết quả thực hiện chưa nối; không phải hồ sơ HR hoặc toàn FR-042.

### Kiểm tiếp nối — phân loại request catalog bị hủy

GET bị hủy khi rời màn từng ghi INTERNAL_ERROR. Transport dùng helper hủy hiện có; repository chỉ coi chuỗi bọc thuần `context.Canceled` là hủy, kể cả lớp bọc network. SQLSTATE, EOF/network thật, lỗi ghép và deadline giữ phân loại riêng; mất xác nhận commit vẫn có kiểu unknown, không bị hạ thành log DEBUG.

Sau bản sửa cuối: `go vet ./...`, `go test ./... -count=1`, `go build ./...` PASS. Regression unit kiểm wrapper thường/network, lỗi DB ghép hủy, timeout và commit unknown. Qua runner, chạy tuần tự `go test -tags=integration -p 1 ./internal/repository/postgres ./internal/transport/http ./cmd/server -run 'Catalog|CanceledRequest' -count=1 -timeout=5m`: PASS16.961s/0.518s/15.649s. Đây là delta sau regression sáu package phía trên; không nhận là lượt chạy lại toàn suite đó.

Review độc lập cuối ngày13/12 không phát hiện thêm finding. Kiểm tập trung14 FE tests PASS; Go unit nhóm Catalog/CanceledRequest/RequestCancellation PASS ở repository0.235s và HTTP0.650s. Đây là kiểm nguồn/unit, không thay lượt PG phía trên. Bản ghép cuối với DATN-79 chạy `pnpm check` PASS376 FE tests và15 harness tests, không skip; sau browser bổ sung, root-empty PASS0.521s xác nhận root0 bảng và không còn DB case.


## DATN-79 / MAS-T08 — UI phân công thủ công trong dự án

Nguồn: main `067aa19625e14e9c768cda20b04f824f6788fd77` cộng diff chưa commit của `feature/DATN-79-manual-assignment-ui`; browser ghép thêm DATN-78 để dùng quyền GET phòng ban/vị trí vừa chốt. Phiên kiểm 12/12/2026 kéo qua giờ địa phương13/12. Không lấy source một nhánh độc lập chưa có prerequisite làm bằng chứng hai nhánh đã tích hợp.

### Ca đã kiểm

| Ca | Kết quả và tầng kiểm |
| --- | --- |
| D79-B01 — chọn batch | Browser + API/PG: ban đầu0, chọn tất cả20 việc đủ điều kiện trang1, sang trang2 vẫn20. Chọn việc thứ21 bị chặn và không cắt nháp. Công việc đã giao sau reload bị khóa chọn dù vẫn nằm trong danh sách. |
| D79-B02 — đối chiếu | Browser: giữ nhân viên đã chọn khi chuyển sang trang2 ứng viên. Adapter/resource tests xác nhận lookup đúng `employee_id`, page1 và không thay fingerprint nền. Thiếu mandatory cho xem preview nhưng không xác nhận khi chưa có lý do; sửa lý do làm preview cũ mất hiệu lực. |
| D79-B03 — ghi và tải | Browser với writer Confirm thật: task MAS-01 trả assignment#1; reload hiển thị Đã phân công/đã có người nhận. Directory đối chiếu1 việc/2.50giờ/1 dự án. Preview hiển thị tải hiện hành và sau toàn bộ nháp; tính không ghi của preview được kiểm HTTP/PG tại DATN-77, không suy từ chữ trên màn hình. |
| D79-B04 — mất phản hồi | Harness đóng socket sau commit thật ở MAS-02: UI khóa nháp; tra kết quả tìm đúng assignment#2. Ngắt trước handler ở MAS-03: lookup404 vẫn unknown, không sửa nháp; chỉ thao tác gửi lại thủ công mới lưu assignment#3. Tests riêng so đúng payload/key của lần gửi lại. Không suy fault socket này bao phủ mọi lỗi mạng. |
| D79-B05 — hai tab | Hai tab cùng đọc/chọn/preview MAS-04. Một tab lưu assignment#4; tab kia nhận công việc đã phân công cùng thông tin dòng cần kiểm tra. Không có lượt giao thứ hai; snapshot không bị tự thay bằng dữ liệu mới. |
| D79-B06 — lỗi PG | Chọn người thiếu mandatory, giải thích `MAS_UI_DB`, preview rồi confirm. Trigger PG gây lỗi ghi có kiểm soát; UI không success, giữ unknown và lookup chưa thấy. Cleanup xác nhận không có assignment của marker lỗi; tổng4 assignment khớp4 notification. |
| D79-B07 — thu hồi quyền | Browser phát hiện PST GET tasks trả404 che quyền còn giữ PII/nháp. Đã sửa và kiểm lại: protected GET404 dọn cả nháp/key/candidate và thông tin dự án cha trước kiểm phiên; me503 chỉ còn màn Chưa thể xác nhận phiên. Resource tests kiểm phản hồi GET muộn không khôi phục dữ liệu. Lookup404 RESULT_NOT_FOUND giữ quy tắc riêng. |
| D79-B08 — màn nhỏ/focus | Viewport thực375, document width375, dialog xác nhận width343. Bảng cuộn trong vùng; summary hiển thị được người/task/tải và nút thao tác. Sau confirm thành công, focus về heading khi trigger đã unmount. Không suy mọi thiết bị từ375px. |
| Quyền PM | Browser: PM hiện hành tra cứu được ở DATN-78 nhưng URL phân công không có thao tác khi không kiêm PTCM. Quyền client không thay kiểm server. |
| D79-B09 — giữ/bỏ nháp | Agent-desktop trên Chrome + backend/PG thật: Back có nháp mở xác nhận; hủy giữ lựa chọn, chấp nhận về workspace và mở lại không còn nháp. Đổi bộ lọc: hủy giữ lựa chọn/bộ lọc đã áp dụng; chấp nhận chỉ còn MAS-27 và bỏ nháp cũ. Hộp Bỏ nháp: hủy giữ checkbox và focus trigger; chấp nhận xóa nháp, focus heading. Escape đóng hộp và giữ nháp/focus trigger. |
| D79-B10 — limited và logout | Agent-desktop: đã có MAS-27 trong nháp, bật limited kèm me503 rồi GET tải lại; chỉ còn màn Chưa thể xác nhận phiên, không còn task/nháp. Khôi phục rồi reload không phục hồi lựa chọn. Logout và Back vẫn ở login, không hiện dữ liệu phiên cũ. |

### Lệnh và kết quả

- `pnpm check`: PASS362 FE tests,15 harness tests, lint/format/typecheck/build, không skip. Có21 tests tập trung của assignment:20/21, exact lookup, preview, Unicode/byte, lỗi/thời hạn/unknown và dọn phiên/quyền. Vite cảnh báo chunk trên500KiB; không tăng ngưỡng hoặc bỏ check.
- Payload adapter kiểm đúng65536/65537 byte UTF-8 và lý do2000 code point; giới hạn người dùng nhập không đếm nhầm UTF-16. Browser không được nhận là đã nhập hết mọi tổ hợp biên này.
- Cổng static cuối:78/78 tests PASS, không skip; feature-plan đối chiếu10 operation implemented,10 WBS,13 cạnh và10 sơ đồ parse được. Harness674 nguồn và `git diff --check` PASS. Kiểm này không thay bằng chứng browser/HTTP/PG.
- `go vet ./...`, `go test ./... -count=1`, `go build ./...` PASS cho source79; harness có build tag được vet riêng trước lượt browser. Không đổi nghiệp vụ service/transaction hoặc migration.
- Backend regression PG dùng source78 có quyền catalog mới: sáu package PASS trên nhánh `feature/DATN-78-professional-personnel-ui`:81.902/151.099/17.606/53.827/1.185/1.909s, theo thứ tự migrations/repository/HTTP/server/localdev/seed. API MAS và transaction Confirm giữ nguyên source đã kiểm ở DATN-77; đọc [phần đó](#datn-77--mas-t06--mười-api-mas) để tra mapping MAS-DB04–12, concurrency và lỗi commit.
- Harness browser `TestManualAssignmentUIDemoServer`, build tags `integration,assignmentuidemo`, dùng DB case thực qua runner. Lượt đầu PASS971.42s, đối soát4 assignment/4 notification,1 lost response sau commit. Root-empty sau dọn PASS0.529s.
- Bản ghép cuối sau sửa Back/dialog: `pnpm check` PASS376 FE tests và15 harness tests, lint/format/typecheck/build, không skip. Hai nhánh giữ cổng FE riêng nêu trên; số376 là kết quả bản ghép, không gán cho một nhánh.
- Lượt agent-desktop bổ sung ngày13/12 dùng CLI1.4.0, Accessibility/Screen Recording đã cấp, Chrome test riêng được phép foreground. Harness source cuối PASS737.84s (package738.394s); không gửi Confirm trong lượt này, đối soát0 assignment/0 notification/0 assigned task. Root-empty PASS0.521s, kiểm cả root0 bảng và không còn `auth_case_*`; runner check xác nhận lại PG18/owner/cluster. Backend và Vite test đã dừng.

### Findings và giới hạn

Tự review và review độc lập đã sửa: giới hạn query HTML đếm UTF-16 thay code point, fallback focus sau confirm, và P2 protected GET404 không dọn nháp. Regression phân biệt lookup404 chưa rõ kết quả với404 che quyền workspace. Không thêm dependency/framework, role toàn cục hoặc nhánh nghiệp vụ gợi ý.

Back dùng blocker của React Router trong server mode; demo giữ router hiện hành. Các hộp giữ/bỏ nháp dùng Dialog sẵn có, không thêm dependency. Lượt agent-desktop bổ sung khép các ca Back/filter/discard/limited/logout nêu trong bảng; review độc lập cuối không phát hiện thêm finding,25 tests tập trung PASS (21 assignment và4 location). Không nhận việc công cụ gửi click thành công là kết quả lưu. Màn375px và summary xác nhận đã được kiểm ở D79-B08; không gán kích thước375px cho các hộp bổ sung chỉ được kiểm trên cửa sổ desktop. Lỗi DB/timeout/commit chưa rõ giữ bằng chứng HTTP/PG và test phân loại; không suy từ việc terminal không có log lỗi.

Cách chạy/dữ liệu/fault/dọn nằm tại [runbook mục13](../../../docs/api/auth-runbook.md#13-datn-7879--tra-cứu-nghề-nghiệp-và-phân-công-thủ-công). Nháp và key chỉ ở bộ nhớ; reload không phục hồi ý định gửi cũ. PM Start, việc cá nhân và mở thông báo task thuộc DATN-80; engine/rank, thay/thu hồi phân công, CV và execution không nằm trong DATN-79. Không nhận toàn FR-045/046 hoặc D04 từ luồng giao đầu.

## DATN-80 / MAS-T09 — PM Start, việc cá nhân và thông báo giao việc

Kiểm ngày13/12/2026, nguồn main `e7dddc62ce288e0dd277c7d3aef34c0ca95281a2` cộng diff chưa commit của `feature/DATN-80-project-start-my-tasks`. Không đổi migration, dependency hoặc API production. Node24.15.0, PostgreSQL18 test do runner xác minh owner/cluster `7705732357505970219`; không dùng localdev/Neon hoặc `.env`. Browser dùng Chrome profile test riêng, thao tác Accessibility qua agent-desktop1.4.0; foreground được người dùng cho phép. Console DevTools chỉ đọc geometry để kiểm viewport, không giả dữ liệu hoặc thay quyền.

### Phạm vi đã kiểm

| Ca | Kết quả và tầng bằng chứng |
| --- | --- |
| D80-B01 — PM Start | Browser: hủy xác nhận giữ PLANNING; xác nhận khi chưa phân công báo cần ít nhất một việc đã giao. Sau Confirm thật, PM Start thành công và dự án IN_PROGRESS. Task vẫn ASSIGNED, không mở thao tác execution. |
| D80-B02 — hai tab | Hai tab PM cùng đọc dự án; tab thứ hai đã mở xác nhận trước khi tab thứ nhất Start. Sau Start, tab thứ hai cập nhật IN_PROGRESS và đóng xác nhận cũ; không gửi POST thứ hai. Đây là kiểm cập nhật UI, không nhận đã tái hiện HTTP409 từ tab cũ. Race Start/Start và mã lỗi được regression PG/HTTP bằng tests hiện có. |
| D80-B03 — nhận việc | PTCM Confirm thật MAS-01 cho nhân viên FIX-4. Nhân viên mở thông báo tới `/my-tasks?task_id=1`: thấy PLANNING/Dự án chưa bắt đầu, đặc tả và người giao FIX-3. Mở lại sau PM Start thấy IN_PROGRESS/ASSIGNED; vẫn chỉ đọc. |
| D80-B04 — read503 | Browser: own GET thành công vẫn mở chi tiết khi POST read bị503 kiểm soát. Sau Escape, thông báo kết quả read chưa rõ hiển thị; mở lại panel vẫn3 chưa đọc. Tắt fault và chủ động read đúng dòng TASK thì count còn2. Không tự replay submit/Start hoặc read. |
| D80-B05 — panel trộn | Browser: mở panel không read, unread filter loại TASK vừa đọc đúng; thông báo hồ sơ và kỹ năng vẫn mở đúng self detail đã từ chối. Sau đọc ba loại, unread count0. Hồ sơ/kỹ năng fixture được chuẩn bị bằng Submit/Reject thật; không thay Confirm qua browser. |
| D80-B06 — list/detail | Browser: tìm MAS-01, query/status/project/page có trang rỗng đúng dữ liệu; deep link9999 báo own404 và không giữ nội dung detail cũ. Đóng detail giữ query, Escape trả focus heading khi mở từ thông báo. Case mất quyền của chính row đang nằm trong list được kiểm resource tests riêng, không nhận ID9999 là phép kiểm thu hồi assignment thật. |
| D80-B07 — quyền/phiên/lỗi đọc | Browser: thay PM khi xác nhận đang mở dọn thông tin dự án và thao tác cũ; GET own503 báo lỗi, không demo fallback. Limited người nhận kèm me503 chỉ còn màn Chưa thể xác nhận phiên, không giữ list/detail. Khôi phục rồi kiểm lại phiên được; logout/Back vẫn login. |
| D80-B08 — mobile | Browser + đo DOM readonly: viewport375, document375, detail375; danh sách có table680 trong vùng341, document không tràn ngang. Panel343. Xem screenshot local của cửa sổ test để kiểm bố cục; không suy mọi thiết bị từ viewport này. |
| D80-B09 — đóng khung | Browser lượt bổ sung trên PG thật, viewport375: click nút Tải lại danh sách ngoài panel làm khung đóng; nút Đóng và Escape trả focus về chuông. Count2 không đổi sau mở/đóng; chỉ thao tác khung và GET danh sách, không gửi Confirm/Start trong lượt này. |
| D80-B10 — Start mất phản hồi | Browser: Confirm thật chuẩn bị một task, rồi socket bị đóng sau Start đã commit. UI giữ chưa rõ và khóa gửi lại; GET thủ công thấy IN_PROGRESS, không suy actor từ trạng thái. Cleanup có đúng1 history Start và1 lostStartResponses. |

### Kiểm tự động và review

- `pnpm check` trên Node24: PASS400 FE tests và15 harness tests; lint/format/typecheck/build PASS, không skip. Vite vẫn cảnh báo chunk trên500KiB; không đổi ngưỡng hoặc bỏ check.
- Cổng static MAS tại tickets mục4: PASS78 tests, không skip; feature-plan10 operation implemented,10 WBS,13 cạnh và10 Mermaid parse được bằng bundle VS Code hiện có. Harness687 nguồn và diff check PASS. Đây là kiểm cấu trúc/nguồn, không thay browser hoặc transaction.
- `go vet ./...`, `go test ./... -count=1`, `go build ./...`, `go vet -tags=integration,assignmentuidemo ./cmd/server`: PASS.
- PG regression tuần tự qua runner: migrations68.613s, repository162.311s, HTTP16.950s, server53.311s, localdev1.152s, seed1.262s — PASS. Gồm các test Start/MyTasks từ DATN-76 và HTTP MAS từ DATN-77; không nhận là tests backend mới của DATN-80. Root-empty sau regression PASS0.478s và runner check xác nhận root0 bảng.
- Browser lượt chính: `TestManualAssignmentUIDemoServer` PASS1191.17s (package1191.653s). Đối soát1 assignment/1 TASK notification/1 assigned task/1 history Start đúng PM, không execution hoặc ghi từ marker lỗi. Root-empty trước lượt bổ sung PASS0.557s.
- Review độc lập phát hiện own detail404 còn giữ row cũ trong page. Đã bỏ snapshot page liên quan, abort/vô hiệu list đang chờ; hai regression mới chặn đóng panel hoặc GET muộn khôi phục row ngoài quyền. Review lại và12 focused MyTasks tests PASS. PM Start và thông báo được agent khác đối chiếu business/contract/convention;51 focused tests PASS. Review/unit không thay browser/PG.

### Cách chạy lại và giới hạn

Dùng [runbook mục14](../../../docs/api/auth-runbook.md#14-datn-80--pm-bắt-đầu-dự-án-và-việc-cá-nhân), cổng `fe` tại [tickets mục4](../../../docs/proposals/backend-manual-assignment-tickets.md#4-cổng-kiểm-theo-phạm-vi). Khi sửa Go/harness, chạy thêm cổng Go; suite PG dùng các package và runner trong runbook, tuần tự với browser.

FR-033 được kiểm phần PM Start và việc giao trước/sau Start trong MAS. FR-049 giữ Partial: mới đọc việc hiện giao, chưa có lịch sử đóng góp sau ended. FR-059/060 chỉ nhận phần thông báo hồ sơ/kỹ năng/TASK đã nối, không toàn miền. Không mở task Start/Pause/Resume/log/nộp, assignment thay/thu hồi, engine hoặc sự kiện project Start.

Browser lượt bổ sung Start mất phản hồi sau commit: PASS222.82s (package223.301s),1 assignment/1 TASK notification/1 assigned task/1 history Start và lostStartResponses=1. UI giữ chưa rõ, chỉ GET thủ công để đối soát IN_PROGRESS; không tự POST lại hoặc suy actor từ trạng thái. Lượt đóng khung bổ sung PASS87.20s (package87.439s),0 assignment/0 TASK notification/0 Start; chỉ kiểm UI/reader. Root-empty cuối PASS0.529s, xác nhận root0 bảng và không còn DB case bỏ lại; runner check giữ PG18/owner/cluster. Backend và Vite test đã dừng. Lỗi socket hang up của proxy trong ca lost-response là fault sau commit có kiểm soát, không phải kết quả checker frontend thất bại. Fault503/socket kiểm soát không đại diện DB vật lý outage hoặc mọi lỗi mạng. HTTPS/Neon/deploy/pentest chưa kiểm trong task này. Chưa commit/push hoặc thay đổi Jira.

## Bổ sung DATN-80 — mã công việc và phản hồi UI, 17/12/2026

Nguồn: main `e7dddc62ce288e0dd277c7d3aef34c0ca95281a2` cộng diff chưa commit trên `feature/DATN-80-project-start-my-tasks`. Đây là lượt bổ sung có migration10 và thay contract input PST; kết quả13/12 ở trên chỉ áp dụng snapshot cũ. Không thêm dependency hoặc thay quyền/phân công.

### Thay đổi và bằng chứng

| Phần | Kiểm đã chạy |
| --- | --- |
| Cấp mã theo dự án | Migration10 giữ ID/mã/timestamp cũ, giữ chỗ hậu tố hợp lệ; counter/task/requirements/history cùng transaction. `TestTaskCodeMigrationEmptyDownUp`, `TestTaskCodeMigrationPreservesLegacyAndReservesSuffix` và `TestTaskCodesConcurrentCreateAndPreservation` chạy PG thật: nâng legacy, down/up, từ chối down mất trạng thái, create hai connection/barrier, không dùng lại mã sau xóa trên DB case, mã cũ bất biến, prefix30/số cuối và hết miền. |
| API | `TestProjectStructureHTTPAutomaticTaskCode`: create không gửi mã nhận STRUCTURE-1; client gửi mã trong create/before/changes bị400; GET không đổi; create cùng tên lần tiếp nhận STRUCTURE-2. Các ca fault ghi task/requirements/history kiểm counter rollback cùng dữ liệu. |
| Browser tạo/sửa | agent-desktop1.4.0 trên Chrome test riêng, FE5175 → backend18080 → PG18 test owned. PTCM tạo task bằng form không có ô nhập mã: nhận MAS-UI-28, sửa tên và reload vẫn mã đó. Thiếu kỹ năng hiện validation tại form; GET danh sách trước create hợp lệ xác nhận chưa có task trùng tên. Không dùng request HTTP giả hoặc ghi SQL thay các bước này. |
| Phản hồi và bố cục | Browser: login sai mật khẩu hiện lỗi tại form, logout có toast; Start thiếu assignment giữ cảnh báo và focus về nút. Confirm thật cho FIX-4 và PM Start sau đó có toast thành công, dự án IN_PROGRESS. Bỏ link Thông tin dự án lặp dưới tab; giữ tên/mã dự án ở workspace cha. |
| Màn nhỏ và hồi quy đọc | Đọc geometry qua Console DevTools chỉ đọc: login viewport375/document375/card343; nhân viên đọc task MAS-UI-1 với project IN_PROGRESS/task ASSIGNED, detail375/document375. Source/adapter tiếp tục giữ unknown như cảnh báo cần GET đối soát; lượt này không chạy lại browser fault mất phản hồi hoặc mọi panel/profile/skill ở viewport375. |
| Review | Review độc lập backend/migration và frontend/convention. Đã xử lý backfill làm đổi updated_at, no-op dùng thông tin trung tính, toast cũ khi bắt đầu thao tác, vòng đời pause/timer, cảnh báo khi refresh nền và fallback focus. Không còn finding P1/P2 từ review nguồn; review không thay kiểm PG/browser. |

### Kết quả kiểm và dọn

- Frontend: `pnpm check` PASS404 tests và15 harness tests; lint/format/typecheck/build PASS. Toast không tự chuyển lỗi hoặc kết quả chưa rõ thành success; hai regression auth mới kiểm success chỉ hiện một lần. Test resource kiểm no-op trung tính và cảnh báo Start giữ qua refresh nền.
- Static: bộ78 tests tại cổng MAS, có parser Mermaid hiện hữu, PASS78/0skip; feature-plan10 operation/10WBS/13cạnh/10sơ đồ. Contract PST vẫn13 operation; TaskSpec không nhận mã, TaskSummary trả mã chỉ đọc tối đa41 ký tự.
- Go: `go vet ./...`, `go test ./... -count=1`, `go build ./...` và vet harness với tag `integration,assignmentuidemo` PASS.
- PG tuần tự qua runner sở hữu: migrations69.334s, repository146.571s, server53.770s, localdev1.165s, seed1.329s PASS. HTTP lượt đầu phát hiện ca cũ còn giả định mã nhập tay; sửa thành ca từ chối client truyền mã, giữ assertion không ghi ngoài dự kiến. Chạy lại toàn package HTTP PASS17.355s. Không nhận lượt đầu toàn suite là PASS.
- Browser harness `TestManualAssignmentUIDemoServer` PASS756.20s (package756.695s); cleanup1 assignment/1 TASK notification/1 assigned task/1 Start, không lost-response fault trong lượt này. Root-empty PASS0.534s; runner xác minh PG18/owner/root0 bảng/cluster7705732357505970219.
- Harness18080 và Vite test5175 đã dừng. Lượt `pnpm dev` của Quân ở5174/8080 được giữ nguyên; backend cũ cần dừng/chạy lại để dùng schema10. Không áp DB dev đang chạy hoặc Neon.

Cách chạy lại tại [runbook mục15](../../../docs/api/auth-runbook.md#15-mã-công-việc-tự-động-và-ui-tiếp-nối-17122026). Không nhận đã kiểm mọi thiết bị, browser fault mới, HTTPS/deploy hoặc custom trigger/schema drift ngoài nguồn migration chuẩn. Mã lịch sử không được đổi; down không thay backup. Chưa commit/push hoặc thay Jira.

<a id="datn-81"></a>
## DATN-81 / MAS-T10 — Bàn giao tra cứu và phân công thủ công

Nguồn kiểm: main sau PR #111, `ba7c1fc0e96e356f2d25fbbf7438b49126ca22ff`; nhánh `feature/DATN-81-assignment-handoff`. Ngày kiểm 20/12/2026 (+07); 17/12 là mốc kế hoạch ban đầu. Source nghiệp vụ/migration không đổi trong lượt bàn giao; diff tập trung hướng dẫn và ma trận bằng chứng. Head hiện hành10 gồm migration9 của MAS và migration10 cấp mã task. Không thay kết quả lịch sử hoặc nhận schema9 là head hiện tại.

### Ma trận MAS-DB01–12

Các test tự động dưới đây được chạy lại trên nguồn đã merge trong lượt regression DATN-81. Ca browser dùng lại phải đọc cùng phiên bản và giới hạn tại DATN-78/79/80; lượt mới được ghi riêng bên dưới. Tên test là bằng chứng cụ thể, số MAS-DB là nhóm tiêu chí, không phải số lượng test.

| Nhóm | Nguồn kiểm và ý nghĩa |
| --- | --- |
| DB01–03 | `migrations/mas_integration_test.go`: nâng8→9, bảo toàn PST/auth/OAP/PCA/MSK, constraints/FK/index, từ chối legacy/drift/dependency trước dirty và dưới khóa, down/up/fault/dirty. Các test này cố định mốc9 để giữ lịch sử. `migrations/task_codes_integration_test.go` kiểm tiếp9→10, giữ mã/ID/timestamp, backfill/giữ chỗ số và guard down. `TestTaskCodesConcurrentCreateAndPreservation` tại repository kiểm cấp mã đồng thời/không dùng lại số; không coi down là backup. |
| DB04 | `TestManualAssignmentDirectoryRightsFiltersAndLegacy`, `TestManualAssignmentContextCandidatesAndSnapshot`, `TestManualAssignmentDirectoryAndPersonnelSnapshot`: mục đích projection, quyền, nullable/năm cũ, tìm literal, lookup ngoài trang, count/items cùng snapshot. |
| DB05 | `TestManualAssignmentPreviewExactLoadsAndStale`, `TestManualAssignmentPreviewSnapshotSkillsAndLoad`: nhiều task/người/dự án, decimal chính xác, official absence, preview chỉ đọc và stale fingerprint. Tải không phải capacity, giờ rảnh hoặc điểm hiệu suất. |
| DB06 | `TestMASConfirmBatchAndImmutableReplay`, `TestMASConfirmValidationRightsAndStale`, `TestMASConfirmMandatoryReasonBoundaries`, `TestMASConfirmWriteFaultsRollbackWholeBatch`:1/20/21, trùng/ngoài dự án, mandatory, một dòng/lỗi mỗi bước ghi rollback assignment/task/history/notification/key. |
| DB07 | `TestMASConfirmCommitOutcomesAndResultNotFound`, `TestMASResultWaitsConfirmOrRemainsUnknown`: replay/conflict/expired, tra kết quả chờ actor lock, lookup chưa thấy không chứng minh rollback; kết quả commit chưa rõ riêng. |
| DB08 | `TestMASConfirmRacesActualAdapters`: Confirm cùng/khác key, cùng người xuyên dự án, PST appoint/edit và MSK Submit/Approve thật; hai thứ tự, hai connection/barrier, quan sát `pg_blocking_pids`, không sleep đoán. |
| DB09 | `manual_assignment_start_integration_test.go`, `manual_assignment_my_tasks_integration_test.go`, `manual_assignment_notification_integration_test.go`: Confirm thật trước Start/own-read, Start/Start và Start/Confirm, kiểm quyền dưới khóa, snapshot đọc, mixed notification/count/read lặp và fault. |
| DB10 | `TestMASApplicationPostgresTenOperationsAndNotifications`, `TestMASApplicationPostgresGuardsAndStrictRequests`, `TestMASApplicationPostgresBatchFailureAndDatabaseRollback`, hai test fault companion:10 method/path qua HTTP+PG, DTO/no-store/không Set-Cookie, auth/CSRF/Origin, JSON/query,65536/65537 byte thực đọc, rollback/timeout/unknown và lookup. |
| DB11 | Lượt browser mới DATN-81 ghi bên dưới. Dùng lại có giới hạn D79-B01–B10 và D80-B01–B10 cho chọn20 qua trang/chặn21, override, stale/hai tab, unknown/lookup, quyền/limited/me503, mixed reader, focus và375px. Từ migration10, task mới có mã `MAS-UI-1`; các tên mã cũ trong snapshot13/12 không phải hướng dẫn nhập mã hiện hành. Không nhận đã chạy lại mọi ca browser cũ. |
| DB12 | `TestManualAssignmentInventoryPreserves68Operations` đối chiếu68 method/path =58 trước MAS +10 MAS với router/canonical/Swagger; `TestManualAssignmentSwaggerDependencyAndCanonical` kiểm chỉ publish operation đã nối trong dev. Go/PG/FE/static và cleanup lượt này ghi riêng. |

### Kết quả kiểm trên main đã merge

Môi trường: macOS 26.7.1, Go 1.27.4, Node 24.15.0/pnpm 11; PostgreSQL18 test do runner xác minh owner và cluster `7705732357505970219`, DB gốc 0 bảng. Runner giữ state tại `/Users/quanjp/Projects/ai-staffing`; source test ở worktree DATN-81.

| Cổng | Kết quả thực chạy20/12 |
| --- | --- |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` PASS. |
| FE | `pnpm check` PASS 404 frontend tests và 15 harness tests, không skip; lint/format/typecheck/build PASS. Cảnh báo chunk trên 500 KiB còn hiện, không đổi ngưỡng để che cảnh báo. |
| Static | Bộ 78 test contract/Swagger/feature-plan/harness PASS 78, 0 skip.10 operation MAS implemented, 10 WBS, 13 phụ thuộc, 10 sơ đồ Mermaid parse bằng bundle VS Code hiện có. |
| PG tuần tự | migrations 68.584s, repository 143.789s, HTTP 19.562s, server 53.914s, localdev 1.098s, seed 1.184s: cả 6 package PASS. Gồm regression auth/OAP/PCA/MSK/PST/MAS và inventory 68 operation; không lấy route inventory làm bằng chứng mọi AC runtime đều đạt. |
| Browser/PG | `TestManualAssignmentUIDemoServer` PASS 541.65s, package 542.177s. Cleanup đúng 1 assignment/1 TASK notification/1 task ASSIGNED/1 history Start đúng PM; không có assignment marker fault và không có task chuyển execution. |
| Dọn môi trường | Root-empty trước browser PASS 0.320s, sau browser PASS 0.535s; `manage.py check` xác nhận PG18/owner/DB gốc 0 bảng, không còn DB case bỏ lại. Backend 18080/Vite 5175 của lượt này đã dừng; Vite 5174 của Quân được giữ nguyên. |

Lệnh regression tại checkout kiểm, runner sở hữu ở checkout gốc:

```sh
go vet ./...
go test ./... -count=1
go build ./...
# Tại web/:
pnpm check
# Tại checkout giữ state runner:
MAS_SOURCE=/Users/quanjp/.codex/worktrees/datn-81-assignment-handoff/ai-staffing
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$MAS_SOURCE" test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py run -- go -C "$MAS_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Cổng static theo tickets mục4, parser Mermaid từ bundle VS Code hiện hữu. Không dùng `DATABASE_URL`, `.env`, Neon hoặc DB localdev thay runner. DB suite và browser harness chạy tuần tự.

### Browser xuyên luồng mới trên nguồn đã merge

Công cụ agent-desktop 1.4.0, Chrome profile test riêng, Accessibility và Screen Recording đã cấp; foreground nằm trong phạm vi được Quân cho phép. UI 5175 → backend 18080 → DB case PG18 dùng một lần. Các thao tác ghi dưới đây đi qua form và router/service/repository thật; không dùng HTTP giả hoặc SQL ghi thay thao tác trên UI.

| Ca | Quan sát và đối soát |
| --- | --- |
| D81-B01 — nguồn năng lực | Nhân viên FIX-4 gửi ADD kỹ năng026, BASIC/1.0năm, request #2; before/current chưa có official, trạng thái PENDING. Đăng xuất/chuyển Giám đốc FIX-1, đọc detail/version rồi chấp thuận có lý do qua bước xác nhận. Terminal APPROVED, không còn form quyết định. PTCM mở directory/FIX-4, trang 2 kỹ năng đọc được026 BASIC/1.0 và tổng 26 kỹ năng.25 official ban đầu vẫn là fixture SQL cho paging/legacy, không được gọi là25 writer MSK đã chạy. |
| D81-B02 — task PST | PTCM tạo task “Đối chiếu năng lực được duyệt DATN-81”, estimate2.50, requirement026 BASIC/weight3/mandatory. Server cấp MAS-UI-28; reload và tìm lại thấy đúng task/requirement, không có ô nhập mã. Project/PM/PTCM/group và27 task nền được chuẩn bị qua adapter PST thật trong harness; lượt này không tạo lại toàn bộ dự án bằng browser. |
| D81-B03 — phân công | Directory tải ban đầu0. Chọn task28, lọc đúng FIX-4; UI đối chiếu026 đạt mức bắt buộc, không cần override. Preview hiện0→2.50giờ/1việc/1dự án. Đọc summary, Confirm một lần nhận assignment#1. Reload task Đã phân công/khóa chọn; GET directory thấy1việc/2.50giờ/1dự án.20/21 và batch nhiều dòng dùng lại D79-B01 cùng PG regression, không nhận lượt một dòng này là browser batch20. |
| D81-B04 — thông báo và own-read | Đăng nhập nhân viên:4 chưa đọc gồm profile/skill/TASK. Mở panel giữ4; TASK dẫn đúng `/my-tasks?task_id=28` sau GET có quyền, hiện PLANNING/ASSIGNED/Dự án chưa bắt đầu. Escape đóng detail về heading Việc của tôi, unread3. Chưa mở thao tác thực hiện hoặc workspace toàn dự án. |
| D81-B05 — GET503 | Signal bật503 cho GET của harness; Tải lại danh sách báo chưa tải được công việc và không dùng demo thay thế. Tắt signal rồi tải lại hồi phục. Đây là fault HTTP kiểm soát; timeout/rollback PG do integration chứng minh, không gọi signal này là DB vật lý outage. |
| D81-B06 — PM Start | Chuyển phiên PM FIX-2, xác nhận Start sau Confirm thật. Project IN_PROGRESS, focus về heading tổng quan. Đăng nhập lại nhân viên, GET own detail28 vẫn ASSIGNED, đúng người giao FIX-3/thời điểm/estimate/requirement026; không sinh execution/log. |
| D81-B07 — màn nhỏ và phiên | DevTools chỉ đọc geometry: viewport 375/document 375/dialog 375; screenshot đúng cửa sổ test kiểm bố cục detail. Đóng detail, logout rồi Back vẫn login, không hiện task/đặc tả cũ. Không suy mọi thiết bị hoặc tất cả form từ375px. |

Các ca D79/D80 dùng lại có source nghiệp vụ/UI được giữ nguyên trên `ba7c1fc`; migration10 và code/form đã được lượt17/12 kiểm riêng rồi lượt này nối lại task mới. Không chạy lại browser hai tab/stale/override/limited/me503/read503/lost-response trong lượt D81; chúng giữ bằng chứng có ngày/giới hạn tại bảngD79/D80, còn các test PG tương ứng được chạy lại. `pnpm dev` không được khởi động lại trong lượt này để tránh đụng môi trường Quân đang mở; localdev/seed có regression PG, flow mới dùng harness sạch với tài khoản tổng hợp mục 13. Runbook mục16 là đường diễn tập local, không được mô tả thành một lượt browser localdev mới.

### Review và giới hạn bàn giao

Tự review và hai lượt review độc lập bằng sub-agent đã đối chiếu transaction/quyền, code/convention, nguồn/ma trận và hướng dẫn tái hiện. Đã làm rõ snapshot planned/head9, bổ sung flow MSK thật, sửa mapping test cấp mã và ghi FR-046 Partial. Không phát hiện lỗi code nghiệp vụ cần thay đổi trong phạm vi đã đọc; review không thay các kết quả PG/browser. Cổng nguồn/diff được chạy trên bản tài liệu cuối trước bàn giao.

Chưa kiểm Neon/HTTPS/deploy, outage vật lý hoặc mọi thiết bị. Không mở engine, execution, CV, assignment thay/thu hồi hoặc quyền đọc lượt đã ended. Không thêm dependency, schema hoặc endpoint trong DATN-81; nguồn migration10 là đầu vào đã merge ở DATN-80. Chưa commit/push hoặc cập nhật Jira.

### FR và đầu vào tiếp nối

| FR | Phần đã có và giới hạn cần giữ |
| --- | --- |
| FR-033 | PM Start có điều kiện và lịch sử, task vẫn ASSIGNED; không thực hiện task hay tự sinh effort. Chỉ nhận phạm vi MAS đã kiểm, không nhận toàn vòng đời dự án. |
| FR-042 | Partial: tra cứu nghề nghiệp/kỹ năng/kinh nghiệm/tải và redaction đã nối; kết quả thực hiện/CV chưa có. |
| FR-043 | Đã nối tra cứu/chọn thủ công trong phạm vi giao đầu; mandatory cần lý do, không override quyền hoặc tư cách người nhận; không có score/rank/run. |
| FR-045/046 | Nháp/preview và batch MANUAL nguyên tử/chống gửi trùng đã nối. FR-045 và FR-046 Partial; nhánh sau run, lựa chọn RECOMMENDED và kiểm liên kết run/item của FR-046 chưa triển khai. |
| FR-049 | Partial: xem việc hiện giao theo chính chủ. Chưa có đọc đóng góp sau ended, task đóng/hủy hoặc nội dung execution. |
| FR-065 | Tải hiện hành và sau toàn bộ nháp dùng tổng estimate xuyên dự án, không dùng remaining/actual/capacity hoặc trách nhiệm PM/PTCM như task. Chuẩn hóa điểm/run thuộc phương pháp gợi ý chưa chốt. |
| FR-059/060 | Chỉ nhận sự kiện hồ sơ/kỹ năng/TASK_ASSIGNED đã nối và own-read/kiểm quyền khi mở. Sự kiện thay/thu hồi, nộp/nghiệm thu/effort chưa có; không nhận toàn miền notifications. |

Không sửa AC để khớp phần đã làm hoặc tự đổi Jira Done. [Runbook mục16](../../../docs/api/auth-runbook.md#demo-mas) là đường trình bày thống nhất; [đầu vào tiếp nối](../../../docs/api/auth-runbook.md#đầu-vào-cho-hai-đợt-tiếp-nối) giữ ports/lock/fingerprint/tải/outcomes và ranh giới cho execution/gợi ý. Mã task chỉ đọc trong response và spec fingerprint, không còn là input create/update PST. Lượt giao hiện mở chưa có thao tác kết thúc; dữ liệu recommendation legacy không chứng minh engine sẵn sàng.

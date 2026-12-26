# Bằng chứng TEX — thực hiện và nghiệm thu

[Bản đồ tài liệu](../../../docs/README.md) · [Runner PG18](../README.md) · [SQL/test plan](../../../docs/proposals/backend-task-execution-sql-plan.md)

## DATN-84 / TEX-T02 — Schema lần nộp và snapshot

Ngày kiểm: 20/12/2026. Nguồn: main `0bc7a6b929dcad64bc2975a3423824fa1deb5db2` sau PR #114 cộng diff chưa commit trên `feature/DATN-84-execution-schema`. Môi trường: macOS 26.7.1, Go 1.27.4 darwin/arm64, Node 26.14.0, PostgreSQL 18 qua runner sở hữu. Chỉ dùng dữ liệu tổng hợp; snapshot so sánh dữ liệu, hash và phiên nằm trong bộ nhớ, không xuất ra log.

SHA-256 nhận diện nguồn mới của lượt kiểm; commit nền chưa chứa các file này:

| File | SHA-256 |
| --- | --- |
| `migrations/000011_task_execution.up.sql` | `53d20e5cf35c96548fdcd17aa8474a1e53ebd0d054824501be36602244936bc5` |
| `migrations/000011_task_execution.down.sql` | `be3f903bff6124af36356c1f316d933c8f90dd3e939edd08943feb52cbbd46ee` |
| `migrations/execution.go` | `b0014f632c7b3023202bc9fd9b6f82b0e386093758db53338bd1a27dc3acbf9d` |
| `migrations/execution_integration_test.go` | `4332bbb113fe4e9093d6d48911a588ec41aecc1bfd634fd64687d2f26972096e` |
| `internal/repository/postgres/execution_migration_integration_test.go` | `2787154001ea4e03b51a8a751ad139db11fe9f37d53812ef18817cb0c1fddc10` |

### Phạm vi và cách dùng

[Migration 11](../../../migrations/000011_task_execution.up.sql) nâng `work_logs` rỗng sang liên kết lượt giao, phút nguyên và xóa mềm; tạo `task_submissions` với snapshot v2, FK ghép, bộ kết luận và unique một ACCEPTED/task. Giữ migration 1–10, phân công MAS, dự án đã PM Start, mã task/counter và dữ liệu các miền cũ.

[Preflight](../../../migrations/execution.go) đọc cùng guard SQL trước dirty; up/down kiểm lại dưới khóa DDL. CLI migrate, localdev và test runner đều lắp guard. Nguồn phải đúng head10 sạch, inventory và liên kết MAS hợp lệ. Có log legacy thì dừng, giữ nguyên dữ liệu để lập mapping riêng; không tự đổi giờ sang phút hoặc đoán assignment.

Down chỉ dùng DB case có thể bỏ sau kiểm: không có submission/log, key/thông báo/lịch sử/trạng thái hoặc lượt kết thúc TEX và không có dependency ngoài nguồn. Assignment MAS còn mở và project đã PM Start vẫn được giữ nếu hợp lệ ở head10. Down không thay backup; không xóa dữ liệu hoặc force version để vượt guard.

### Ma trận TEX-DB01–03

Các test migration thực thi file SQL qua driver hiện có trong [execution_integration_test.go](../../../migrations/execution_integration_test.go).

| Mã | Test | Phần được kiểm |
| --- | --- | --- |
| DB01 | `TestExecutionEmptyUpgradeAndDownUp`, `TestExecutionSubmissionAndLogConstraints` | Up từ DB rỗng, head sạch, down/up; cột/FK/index; SQL NULL/JSON null; kiểu và trường snapshot v2, ngày, assignment, phút; links; bộ review và unique ACCEPTED. |
| DB02 | `TestExecutionPreservesHistoricalDomainsMASAndIdentity` | Nguồn head10 có dữ liệu cũ và MAS dựng bằng writer kiểm soát; so dữ liệu/counter/identity trước/sau/down/up, kiểm cấp tiếp ID. Đây là kiểm migration, không chứng minh adapter confirm/Start. |
| DB02 | `TestExecutionMigrationPreservesActualPSTMASAndOldDomains` tại [repository](../../../internal/repository/postgres/execution_migration_integration_test.go) | Tạo project/chỉ định PTCM/nhóm/task, MAS confirm và PM Start bằng adapter thật ở head10; nâng 10→11→10→11. So mọi bảng cũ, sequence và cấp tiếp task bằng adapter, giữ mã/counter. Session, official skill và request PCA/MSK bổ sung bằng writer fixture để kiểm bảo toàn. |
| DB02 | `TestExecutionPreflightRefusesLegacyDriftAndDependenciesBeforeDirty`, `TestExecutionPreflightRefusesWrongHeadAndMetadata` | Log legacy, nguồn không nhất quán, drift/dependency/tên đích bị chiếm, thân hàm timestamp, head/dirty/metadata sai; từ chối trước dirty, không chữa dữ liệu. |
| DB03 | `TestExecutionDownRefusesDataExecutionAndDependencies` | Từ chối hạ khi có dữ liệu TEX, dependency hoặc tên index cần khôi phục bị chiếm; giữ head11 sạch và dữ liệu. |
| DB02/03 | `TestExecutionPostPreflightGuardUnderDDL` | Up/down × dữ liệu/dependency/thân hàm thay sau preflight; hai connection và advisory barrier, observer xác định đúng điểm chờ, không sleep ngẫu nhiên. |
| DB03 | `TestExecutionDDLFailureRollsBackAndKeepsDirtyMetadata` | Fault sau DDL trước COMMIT ở cả hai chiều; so schema/dữ liệu rollback, kiểm dirty và driver chặn retry. |

Không dùng DDL dựng tay thay đường nâng cấp. Writer kiểm soát chỉ chuẩn bị dữ liệu hoặc fault; các lần nâng/hạ đều dùng migration thật.

### Fixture cho DATN-85/86

`executionAssignedFixture(t, version)` và `executionInProgressFixture(t)` ở file test repository nêu trên trả account PM/PTCM/worker cùng ID project/task/assignment/history. Fixture IN_PROGRESS đi qua adapter PST/MAS/PM Start thật, rồi writer kiểm soát ghi Task Start và history trong một transaction; `TestExecutionInProgressFixtureContract` đọc lại độc lập liên kết và trạng thái. Fixture này cho DATN-86 kiểm submit khi DATN-85 chưa xong, không thay bằng chứng adapter Task Start. Chuỗi Start→submit→review phải kiểm lại ở các task tiếp nhận.

### Chạy lại và dọn

Tại checkout nguồn, chạy Go và cổng static trong [tickets mục 4](../../../docs/proposals/backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi). Parser Mermaid dùng bundle VS Code hiện có qua `MERMAID_PREVIEW_DIR`, không thêm dependency.

```sh
go vet ./...
go test ./... -count=1
go build ./...
```

Tại checkout giữ state runner, đặt `TEX_SOURCE` tới checkout cần kiểm. Lượt này runner ở `/Users/quanjp/Projects/ai-staffing`, source ở worktree `execution-acceptance-design/ai-staffing`; nếu cùng checkout thì dùng `TEX_SOURCE="$PWD"`. Không sao chép credential, nạp `.env` hoặc đổi đích sang DB localdev/Neon.

```sh
TEX_SOURCE=/Users/quanjp/.codex/worktrees/execution-acceptance-design/ai-staffing
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./migrations -run '^TestExecution' -count=1 -timeout=5m -v
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestExecution' -count=1 -timeout=5m -v
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Chạy DB tuần tự, không song song suite/browser. Mỗi test chỉ dọn DB case mình tạo; DB gốc giữ 0 bảng. Fault và guard dưới DDL có thể giữ metadata dirty dù schema đã rollback; không tự retry hay force version.

### Kết quả kiểm và giới hạn

| Cổng | Kết quả thực chạy ngày 20/12/2026 |
| --- | --- |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` PASS trên diff cuối; gofmt không còn file lệch. |
| PostgreSQL tuần tự | Sáu package PASS: migrations 86.595s, repository 164.241s, HTTP 20.137s, server 55.259s, localdev 1.202s, seed 1.389s. Regression auth/OAP/PCA/MSK/PST/MAS chạy với head11; ca migration lịch sử giữ mốc riêng. |
| TEX-DB01–03 cuối | Sau bổ sung guard cuối, chạy lại `-run '^TestExecution'` cho migrations và repository: 8 nhóm migration PASS 22.097s, 2 nhóm adapter/fixture PASS 1.323s, không skip. Bao gồm type/array/enum chiếm tên, thân hàm timestamp, metadata sai và tên index khôi phục bị chiếm. |
| Cleanup | `manage.py check` xác nhận PG18, owner và DB gốc 0 bảng; `TestAuthRepositoryRootRemainsEmpty` PASS 0.259s, không còn DB case bỏ lại. |
| Static | 78/78 tests PASS, không skip; checker đủ 13 API planned, 9 WBS/ticket, 12 phụ thuộc, 5 sơ đồ parse, `incomplete=false`. Không sửa canonical/SQL plan/brief/tickets hoặc snapshot nhập Jira. |
| Nguồn/tài liệu | Harness 709 nguồn, `git diff --check`, whitespace file mới và liên kết file trong các tài liệu thay đổi PASS. Migration 1–10 byte-exact với main nguồn. Không coi kiểm file là kiểm mọi anchor hoặc ngữ nghĩa. |

Trong các ca fault/guard sau preflight, schema và dữ liệu rollback; driver giữ dirty11 khi up, dirty10 khi down và từ chối chạy lại. Từ chối ở preflight giữ mốc nguồn sạch. Đây là kết quả được assert trên PG thật, không phải quyền tự sửa metadata.

Tự review và hai lượt review độc lập về migration/code, nghiệp vụ/convention và evidence đã khép các góp ý. Regression bổ sung chặn type trùng tên, drift thân hàm và tên index cần khôi phục; lượt đọc cuối không còn finding mở trong phạm vi review. Reviewer chỉ đọc nguồn/log do agent chính chạy, không nhận đó là một lượt PostgreSQL độc lập khác.

TEX-DB01–03 đạt trong phạm vi schema và bảo toàn trên PG18 test. Không chạy FE/browser vì ticket không đổi UI hoặc nối API TEX; chưa chạy GitHub Actions cho diff chưa commit/push.

Chưa có service/ports/HTTP/UI TEX hoặc API nhập nhật ký. Constraint và fixture không chứng minh nộp/duyệt, bất biến qua ports, browser hoặc FR thực hiện/nghiệm thu đã hoàn tất. Contract 13 operation và extension thông báo TEX vẫn planned; schema recommendation không phải engine. Không chạy Neon, deploy hoặc hạ schema môi trường sản phẩm.

## DATN-85 / TEX-T03 — Thực hiện và đọc đóng góp chính chủ

Nguồn kiểm ngày 20/12/2026: main `ac5d77f626b7f1a61822298f3ce5c4609fa8e5ce` sau PR #115 cộng diff chưa commit trên `feature/DATN-85-task-execution`, tại `/private/tmp/ai-staffing-DATN-85`. Môi trường vẫn là macOS 26.7.1, Go 1.27.4, Node 26.14.0 và PG18 test sở hữu qua runner tại `/Users/quanjp/Projects/ai-staffing`. Không dùng `.env`, DB localdev hoặc Neon.

### Ports và đầu vào tiếp nhận

[Service taskexecution](../../../internal/service/taskexecution/transition.go) bàn giao `TransitionService.Start/Pause/Resume`, `ReadService.Execution/ListContributions/Contribution` và projection riêng theo canonical. Caller truyền actor từ phiên server; mutation giữ `expected_assignment_id` và `expected_status_history_id` từ cùng bản GET. Pause có lý do; Start/Resume không nhận lý do. Không suy trạng thái từ danh sách MAS để thay bản GET execution.

Repository dùng khóa user → employee → project → task → assignment; kiểm lại actor và liên kết. Sau quyền, thứ tự kiểm là project → hai ID đã đọc → trạng thái nguồn. Trạng thái/history cùng commit, không thêm log, thông báo hoặc audit. Các phép đọc dùng read-only REPEATABLE READ; người giao lấy từ assignment đã lưu. Đóng góp đã kết thúc không mở lại quyền thực hiện hay trả người nhận ở lượt sau.

Lỗi tách quyền/limited/not-found, stale, trạng thái project/task, reference conflict, unavailable, persistence và commit unknown. Hủy trước commit giữ lỗi caller; lỗi SQL/timeout và mất xác nhận commit không được coi thành hủy bình thường. Không tự retry mutation.

### Ma trận kiểm

Các test PG ở [task_execution_integration_test.go](../../../internal/repository/postgres/task_execution_integration_test.go); unit và lỗi biên ở [transition_test.go](../../../internal/service/taskexecution/transition_test.go), [task_execution_error_test.go](../../../internal/repository/postgres/task_execution_error_test.go).

| Phần | Test và ý nghĩa |
| --- | --- |
| DB04 | `TestExecutionTransitionsActualAndABA`: Start/Pause/Resume thật, reason/actor/time, stale hai lần gọi và ABA; không sinh giờ/thông báo. `TestExecutionSeveralTasksInProgress`: PST/MAS/PM Start và hai task Start thật cùng người. |
| DB08 | `TestExecutionTransitionConcurrentTabs`: hai connection, barrier trước commit, observer xác nhận chờ khóa; chỉ một Start thắng. `TestExecutionTransitionRechecksActorUnderLock`: cờ limited, user locked và employee inactive thay trước lúc lấy khóa đều được kiểm lại. |
| DB09 | `TestExecutionTransitionRightsAndOrder`, `TestExecutionReadPlanningAndEndedOwnProjection`: vai trò không cấp quyền làm thay; project trước stale trước trạng thái; PLANNING đọc nhưng không có action, ended own chỉ đọc. |
| DB09 | `TestExecutionContributionSnapshot`: thay dữ liệu sau count không làm lệch quyền/tổng/trang trong snapshot. `TestExecutionEndedProjectionDoesNotExposeLaterAssignee`: lượt A đã kết thúc, B đang nhận; A không execution, B không đọc contribution A; người giao vẫn từ lượt A. |
| DB10 | `TestExecutionTransitionWriteRollback`, `TestExecutionTransitionCommitOutcome`: lỗi task/history, deferred rejection, rollback đã rõ và mất phản hồi sau commit có kết quả riêng; không lưu dở hay chạy lại. `TestExecutionTransitionTimeoutAndCallerCancelBeforeCommit`: timeout adapter và caller hủy khi đang chờ khóa có phân loại riêng, không ghi. |
| Unit/biên | Unicode lý do, ID/page/offset và không retry; raw/wrapped FK23503 vẫn reference conflict, SQL timeout/connection giữ unavailable dù đi kèm caller cancel; lỗi ở biên actor/task không thành not-found. |

Fixture ended/DONE và lượt người sau được dựng bằng writer kiểm soát chỉ để kiểm quyền đọc/projection; chưa chứng minh adapter nghiệm thu hay giao lại. Thay flag/status trong test kiểm thời điểm recheck dưới khóa, không nhận là một lượt browser quản trị. DATN-87/91 phải kiểm lại lượt kết thúc qua adapter nghiệm thu thật.

### Chạy lại

Tại source chạy Go và cổng static ở [tickets mục 4](../../../docs/proposals/backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi). Tại checkout giữ runner state, dùng `TEX_SOURCE=/private/tmp/ai-staffing-DATN-85` rồi chạy:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestExecution(Transitions|Transition|ReadPlanning|Contribution|Ended|Several)' -count=1 -timeout=3m -v
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

### Kết quả ngày 20/12/2026

| Cổng | Kết quả |
| --- | --- |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` PASS; thêm vet với tag integration cho repository PASS. |
| PG đầy đủ | Sáu package PASS tuần tự: migrations 105.321s, repository 201.815s, HTTP 26.457s, server 60.353s, localdev 2.104s, seed 1.980s. Regression auth/OAP/PCA/MSK/PST/MAS trên head11. |
| PG cuối | Sau bổ sung test timeout và tăng test snapshot, chạy lại đủ 11 nhóm DATN-85: PASS 17.636s, không skip. Không đổi logic sau lượt đầy đủ. |
| Static | 78/78 tests PASS, không skip; feature checker đủ 13 operation planned, 9 WBS/ticket, 12 phụ thuộc và 5 sơ đồ được parse. Harness 718 nguồn, diff và whitespace file Go mới PASS. |
| Cleanup | Sau cả hai đợt DATN-85/86, runner check PASS PG18/owner/DB gốc 0 bảng; `TestAuthRepositoryRootRemainsEmpty` PASS 0.457s, không còn DB case bỏ lại. |

Tự review và hai lượt agent review nguồn độc lập đã xử lý mapper FK23503/unavailable, convention và test snapshot. Test snapshot cuối thay đổi tập đóng góp giữa count/items, không chỉ đổi cờ phiên. Review không thay kiểm PG; lỗi commit mất phản hồi là fault có kiểm soát, không phải outage vật lý.

HTTP/Swagger/UI TEX và API nhật ký chưa nối trong ticket này. Guard chỉ định PTCM đối với đóng góp lịch sử thuộc DATN-87; không nhận đã hoàn thành cả FR-049/050 chỉ từ service/PG. Không thay schema hoặc dependency.

## DATN-86 / TEX-T04 — Nộp kết quả và đối soát biên nhận

Nguồn kiểm ngày 20/12/2026: main `ac5d77f626b7f1a61822298f3ce5c4609fa8e5ce`, phần nền DATN-85 nêu trên và diff chưa commit trên `feature/DATN-86-task-submissions`, tại `/private/tmp/ai-staffing-DATN-86`. Phần dùng chung của DATN-85 được chép sang để kiểm ghép hai đầu ra; không nhận đây là thay đổi riêng DATN-86. Cùng môi trường và runner sở hữu của lượt DATN-85, chỉ dữ liệu tổng hợp.

### Ports và đầu vào tiếp nhận

[SubmissionService](../../../internal/service/taskexecution/submission.go) bàn giao `Submit/Lookup`; [SubmissionReadService](../../../internal/service/taskexecution/submission_read.go) bàn giao `ListSubmissions/Submission`. Client tương lai chỉ gửi token assignment/history đã đọc, tóm tắt, URL và key; actor lấy từ phiên server. Service chuẩn hóa Unicode/URL bằng thư viện chuẩn, giữ thứ tự URL và tạo hash từ payload có kiểu theo proposal.

Submit khóa users/employees tăng dần rồi project/task/assignment/log; kiểm lại quyền và liên kết. Quyền trên expected assignment được kiểm trước ledger. Replay xử lý trước trạng thái project/task và điều kiện người nhận mới, kể cả own-ended sau DONE. Lần nộp mới chụp log hiệu lực đúng lượt; submission, snapshot, PENDING_REVIEW, history, thông báo và ledger/biên nhận cùng commit. Receipt giữ nguyên ID và thời điểm lần nộp, không thay bằng kết luận hiện hành.

Lookup khóa actor trước ledger và kiểm quyền task/lượt trước tra key. `RESULT_NOT_FOUND` vẫn là kết quả chưa rõ; không tự tạo key hoặc nộp lại. List/detail dùng read-only RR; chính chủ chỉ đọc các lượt mình, PTCM hiện hành đọc trong dự án phụ trách, kể cả DONE. Filter assignment ngoài task/quyền trả not-found. List gộp thông tin kết luận/người duyệt trong query trang, không thêm truy vấn cho từng dòng.

### Ma trận kiểm

Các test PG riêng nằm ở `internal/repository/postgres/task_execution_submission_*integration_test.go`; chuỗi adapter và snapshot list tại [task_execution_flow_integration_test.go](../../../internal/repository/postgres/task_execution_flow_integration_test.go). Unit ở [submission_test.go](../../../internal/service/taskexecution/submission_test.go).

| Phần | Test và ý nghĩa |
| --- | --- |
| DB05 | `TestTaskSubmissionPersistenceReplayAndRead`: nộp/replay/lookup, key khác nội dung hoặc hết hạn, pending dùng token cũ/mới, receipt cũ sau DONE và gỡ PTCM. |
| DB05/08 | `TestTaskSubmissionConcurrentKeysAndLookup`: hai submit cùng hoặc khác key, lookup chờ submit đang giữ khóa; hai connection/barrier và adapter submit thật. |
| DB06/10 | `TestTaskSubmissionSnapshotAndRollback`: log rỗng/có dữ liệu, khác lượt/đã xóa không lọt snapshot, raw log cũ giữ nguyên sau sửa; fault ở từng bước submission/task/history/notification/ledger không để ghi dở. |
| DB08/09 | `TestTaskSubmissionCurrentPermissionAndRecipient`, `TestTaskSubmissionProjectionOwnAndReview`: actor/recipient có điều kiện khác nhau, không tự nộp thay; role không bypass; đổi PTCM không giữ quyền cũ. |
| DB10 | `TestTaskSubmissionCommitOutcomes`: known rollback/deferred khác mất phản hồi/fatal/statement-unknown sau commit; unknown không trả success, lookup xác định receipt và chỉ một tác động. |
| DB08/10 | `TestTaskSubmissionTimeoutCancellationAndParticipantChange`: khóa thật để kiểm timeout/caller cancel, actor limited và recipient pointer thay trong lúc chờ; không tự retry hoặc ghi dở. |
| Ghép T03/T04 | `TestTaskExecutionStartThenSubmitActualAdapters`, `TestTaskExecutionPauseRacesActualSubmit`: Start và submit thật, Pause–submit cả hai thứ tự chỉ một lệnh thắng; lệnh còn lại stale. `TestTaskSubmissionRechecksActualAppoint`: hai transaction chồng nhau, adapter PST đổi PTCM sau snapshot ID; submit kiểm lại và reference-conflict, không ghi. |
| DB09 | `TestTaskSubmissionListSnapshotAcrossActualResubmit`: sau count, fixture trả sửa, replay key cũ giữ receipt rồi adapter submit thật tạo lần tiếp theo; total/items/review cũ cùng snapshot, lượt đọc mới thấy dữ liệu đã commit. |
| Unit | Unicode 2000/2001, URL 10/11 và 2048/2049, scheme/host/userinfo/control/whitespace, hash theo payload chuẩn hóa và thứ tự URL, không tự retry khi outcome chưa rõ. Giới hạn byte HTTP thuộc DATN-88. |

Fixture IN_PROGRESS cũ đi qua PST/MAS/PM Start thật rồi writer Task Start của DATN-84; test ghép có tên riêng dùng Task Start DATN-85 thật. Log và quyết định trả sửa/DONE trong các ca replay/snapshot được dựng bằng writer kiểm soát, không thay adapter effort/review. DATN-87/91 cần chạy lại chuỗi Start → nộp → trả sửa/nghiệm thu → replay bằng tất cả adapter thật.

### Chạy lại

Tại source chạy Go và cổng static trong tickets mục 4. Tại checkout giữ runner state, dùng `TEX_SOURCE=/private/tmp/ai-staffing-DATN-86` rồi chạy:

```sh
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^(TestTaskSubmission|TestTaskExecution)' -count=1 -timeout=3m -v
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
python3 scripts/authdb/manage.py check
python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

### Kết quả ngày 20/12/2026

| Cổng | Kết quả |
| --- | --- |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` PASS trên code ghép; vet repository với tag integration PASS trên test cuối. |
| PG cuối | 11 nhóm DATN-86/kiểm ghép PASS 19.321s, không skip: 7 nhóm riêng và 4 nhóm Start–submit, Pause–submit, snapshot list/replay sau trả sửa, Appoint thật. |
| PG đầy đủ | Sáu package PASS tuần tự: migrations 98.495s, repository 215.769s, HTTP 24.912s, server 70.663s, localdev 1.442s, seed 1.859s. Gồm các test DATN-85 và regression các miền đang hoạt động. |
| Static/nguồn | 78/78 tests PASS, không skip; feature checker giữ 13 API planned, 9 WBS/ticket, 12 phụ thuộc, 5 sơ đồ parse. Harness 728 nguồn, diff, gofmt/whitespace và liên kết file trong tài liệu thay đổi PASS; không nhận là kiểm mọi anchor. Chín file Go phụ thuộc DATN-85 khớp hai checkout. |
| Cleanup | Runner check PASS PG18/owner/DB gốc 0 bảng; guard root/case PASS 0.457s sau cả hai đợt, không còn DB case bỏ lại. |

Tự review và hai agent review nguồn độc lập đã khép các góp ý mapper lỗi, projection, query list, comment và bằng chứng snapshot. Người review đọc nguồn/log; kết quả PG do agent chính chạy, không mô tả thành một lượt DB hoặc phê duyệt GitHub khác.

Writer thông báo TASK_SUBMITTED chỉ được kiểm trong transaction PostgreSQL của submit. Validator/phép đọc mixed notifications, HTTP, Swagger và UI TEX vẫn planned tới các ticket tiếp nhận; không nhận chúng hoạt động từ ca ghi này. Fault sau commit là thay phản hồi có kiểm soát sau commit PG thật, không phải bằng chứng mọi lỗi mạng hoặc outage vật lý. Không thêm schema, dependency hoặc API nhật ký.

### Kiểm lại UTC khi cập nhật PR #117 về main

Nguồn ngày 20/12/2026: backend đã review tại `b0feeea`, đồng bộ main `a46d1fe` sau PR #116, cộng sửa assertion trong `task_execution_submission_integration_test.go`. Cây file sau đồng bộ main giữ nguyên so với `b0feeea`; bản sửa tiếp theo chỉ đổi test và evidence, không đổi service/repository chạy thật.

[CI #73 trên Ubuntu](https://github.com/mingquanjp/prj-manage-system/actions/runs/50643539612) thất bại ở test replay do so toàn bộ `time.Time` bằng `==`: thời điểm từ PG và từ JSON có thể bằng nhau nhưng khác `Location`. Đã tái hiện cùng lỗi với `TZ=UTC` trên PG18 test sở hữu. Assertion mới so ba ID như cũ và dùng `Time.Equal` cho thời điểm; vẫn kiểm replay flag, không bỏ kiểm dữ liệu hoặc làm tròn thời gian.

Tại checkout runner sở hữu, đặt `TEX_SOURCE=/private/tmp/ai-staffing-DATN-86-delivery`:

```sh
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^(TestTaskSubmission|TestTaskExecution)' -count=1 -timeout=3m -v
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Kết quả local sau sửa: 11 nhóm PG PASS 14.476s trên UTC, cleanup PASS 0.476s; Go vet/unit/build và vet integration PASS. Không chạy lại toàn suite PG local vì chỉ sửa assertion; lượt CI mới của PR #117 kiểm toàn bộ trên Ubuntu, kết quả hosted xem tại Checks của PR.

## DATN-87 / TEX-T05 — Hàng chờ, nghiệm thu và trả sửa

### Nguồn và đầu ra tiếp nhận

Kiểm ngày 20/12/2026 tại `/private/tmp/ai-staffing-DATN-87`, nhánh `feature/DATN-87-task-review`, từ main `cfdad2a` sau PR #116/#117. Nguồn lần kiểm là working tree DATN-87 chưa commit. Schema giữ head 11; không sửa migration, dependency hoặc canonical. Phạm vi theo [ticket TEX-T05](../../../docs/proposals/backend-task-execution-tickets.md), proposal TEX-A01/A02/A05 và SQL mục 3/4.4. Không chuyển kết quả lịch sử T03/T04 thành lượt kiểm mới.

- `NewDecisionService` nhận port `DecisionRepository`; `Accept` nhận `AcceptInput`, `RequestChanges` nhận `RequestChangesInput`. Actor lấy từ phiên server của tầng nối tiếp; repository kiểm lại phiên thường, PTCM hiện hành và mọi đóng góp trên task dưới khóa. Không có port sửa/xóa kết luận.
- `DecisionResult` trả định danh lần nộp/task/lượt giao, trạng thái và kết luận đã xác nhận. `ErrAlreadyReviewed`, `ErrStaleSubmission` giữ riêng cho T06 map `SUBMISSION_ALREADY_REVIEWED`, `STALE_SUBMISSION`; quyền, trạng thái dự án, liên kết, unavailable/persistence/caller cancellation/commit unknown dùng kiểu TEX hiện có. Service không import HTTP/pgx và không retry.
- `NewReviewQueueService(...).ListReviews` nhận `ReviewQueueQuery`: project bắt buộc, task tùy chọn, tìm literal theo mã/tên, trang mặc định 1/20 và tối đa 100. Projection chỉ chứa nhận diện task/lần nộp/người nộp/thời điểm; quyền, total và items cùng REPEATABLE READ, thứ tự submitted_at/ID tăng dần.
- Adapter mới: `NewTaskDecisionRepository`, `NewTaskReviewQueueRepository`. Quyết định dùng READ COMMITTED và thứ tự khóa users↑, employees↑, project, task, assignment, submission. Liên kết đổi ngoài tập đã khóa làm reference conflict, không lấy khóa ngược. Điều kiện phiên chỉ áp cho actor, không áp cho người nhận thông báo.
- Guard dùng chung picker/Appoint của PST cho phép lịch sử task DONE/CLOSED/CANCELLED; vẫn chặn task mở và đóng góp vào đầu ra chưa kết thúc. Giữ kiểm mọi assignment của người duyệt trên task khi quyết định. Assertion PST cũ với task CLOSED được cập nhật theo điều kiện này.

### Ma trận kiểm PostgreSQL

| Mã | Test và bằng chứng |
| --- | --- |
| DB07 | `TestTaskDecisionReturnResubmitAcceptActualAdapters`: PST/MAS confirm/PM Start/Task Start/submit/trả sửa/nộp lại/nghiệm thu đều dùng adapter thật. So độc lập kết luận, reviewer, thời điểm chung với accepted_at/ended_at/history; giữ current_assignee và trạng thái project; không sinh nhật ký hoặc audit trùng. `manualassignment.ReadService.Personnel` chứng minh tải từ 1 task về 0 sau DONE. Đọc đóng góp chính chủ sau kết thúc bằng adapter T03. Replay key sau trả sửa và DONE giữ receipt bằng so ID và `Time.Equal`. |
| DB08 | `TestTaskDecisionConcurrentCommands`: accept–accept, accept–trả sửa ở cả hai thứ tự thắng, hai connection/barrier và xác minh chờ khóa; chỉ một kết luận/lịch sử/thông báo. `TestTaskDecisionRechecksActualAppoint` đổi PTCM bằng PST thật sau snapshot participant khi transaction quyết định đang mở. Chạy lại `TestMASConfirmRacesActualAdapters`, gồm `PST_appoint/other_first` và `confirm_first`, dùng hai adapter thật để kiểm guard cạnh tranh Confirm. |
| DB09 | `TestTaskDecisionPermissionAndStale`: PM/Admin/HR/Director/role tổ hợp, limited/locked/inactive, tự duyệt lượt hiện hành/lượt cũ, project/state/assignment cũ, ID mất. `TestTaskDecisionRecipientStatusDoesNotBlock`: cả accept/trả sửa khi người nhận locked/limited/inactive. `TestTaskReviewQueueFiltersAndPermissions`, `TestTaskReviewQueueOrderingAndCurrentAssignment`, `TestTaskReviewQueueSnapshot`: quyền, literal, task filter, trang rỗng, thứ tự ID khi timestamp bằng, điều kiện lượt mở/current assignee và RR quyền/count/items. |
| DB10 | `TestTaskDecisionWriteRollback`: chín đường ghi có trigger fault tại submission/task/assignment/history/notification cho accept/trả sửa. `TestTaskDecisionCommitOutcomes`: rollback xác định, deferred rejection, phản hồi commit mất/fatal/SQL unknown. Lỗi trả result rỗng; kết quả chưa rõ đối chiếu DB độc lập, không tự retry. `TestTaskDecisionRechecksParticipants`: quyền/cờ/liên kết đổi khi chờ khóa, timeout và caller hủy trước commit giữ phân loại riêng, không ghi dở. |
| PST regression | `TestTaskReviewAppointGuardOpenAndPastContribution` giữ chặn task mở/đóng góp cũ chưa kết thúc; `TestTaskReviewAppointGuardAfterActualAccept` cho chọn người từng thực hiện task đã DONE bằng Start/submit/accept/Appoint thật, không mất lịch sử. |

Dữ liệu lượt đóng góp cũ và điều kiện hàng chờ lệch người/lượt là writer fixture có kiểm soát, không chứng minh có chức năng giao lại. Test RR hàng chờ dùng writer đổi dữ liệu/quyền giữa count và items để cô lập snapshot, không gọi đó là adapter trả sửa. Timestamp bằng nhau là fixture kiểm thứ tự. Fault đổi liên kết/cờ không phải thao tác browser quản trị. Các wrapper commit dùng PostgreSQL thật rồi thay phản hồi có kiểm soát, không phải outage vật lý hoặc bằng chứng mọi lỗi mạng đều đã lưu.

### Lệnh và kết quả

Môi trường: macOS 26.7.1 arm64, Go 1.27.4, Node 26.14.0; integration đặt `TZ=UTC`. Runner ở checkout sở hữu `/Users/quanjp/Projects/ai-staffing`. `manage.py check` xác nhận PostgreSQL 18, DB `ai_staffing_auth_test`, owner `ai_staffing_test`, public_tables 0, cluster system ID `7705732357505970219`. Không dùng `.env`, `DATABASE_URL`, DB localdev hoặc Neon.

Tại source DATN-87:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration ./internal/repository/postgres
```

Tại checkout runner, đặt `TEX_SOURCE=/private/tmp/ai-staffing-DATN-87`:

```sh
python3 scripts/authdb/manage.py check
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^(TestTaskDecision|TestTaskReview|TestMASConfirmRacesActualAdapters)' -count=1 -timeout=5m -v
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Kiểm tĩnh tại [cổng TEX](../../../docs/proposals/backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi), dùng parser Mermaid có sẵn trong bundle VS Code qua `MERMAID_PREVIEW_DIR`. Không thêm dependency. `git diff --check` và harness chạy trên source đầy đủ, chưa staged khi chưa được giao commit.

| Cổng | Kết quả |
| --- | --- |
| Go | Vet/unit/build và tagged vet PASS. |
| PG tập trung UTC | 13 nhóm mới DATN-87 cùng nhóm MAS race dùng lại PASS 27.486s. |
| PG regression UTC | Sáu package PASS tuần tự: migrations 87.451s, repository 216.682s, HTTP 19.191s, server 55.906s, localdev 1.400s, seed 1.856s. Bao gồm regression auth/OAP/PCA/MSK/PST/MAS và T03/T04 trên head 11. |
| Static | 78/78 tests PASS, không skip; feature checker giữ 13 operation planned, 9 WBS/ticket, 12 phụ thuộc, 5 sơ đồ parse; incomplete=false. |
| Cleanup | `TestAuthRepositoryRootRemainsEmpty` PASS 0.622s sau regression, guard xác nhận root rỗng và không còn DB case bỏ lại. |

### Review và giới hạn

Tự review và hai lượt sub-agent review độc lập đã đối chiếu nghiệp vụ, transaction, canonical, queue/guard, convention và evidence với log. Fixture người từng đóng góp dùng sai tên cột được sửa và PG focused kiểm lại đạt; câu mô tả kiểm đặc tả được thu hẹp theo assertion thực tế. Lượt cuối không còn finding P1/P2/P3 trong phạm vi review. Agent review đọc nguồn/log, không thực hiện một lượt PostgreSQL độc lập.

Backend/ports nghiệm thu có bằng chứng PG trong phạm vi trên; 13 operation TEX và phần đọc thông báo TEX vẫn planned tới DATN-88. Chưa kiểm HTTP/Swagger/UI/browser TEX, CRUD nhật ký, giao lại, mở lại DONE hoặc tự hoàn thành dự án. Không nhận toàn FR-049/052 hoặc tính năng gợi ý đã hoàn tất. Chuỗi browser và notification GET/read tiếp nhận ở DATN-88–91.


## DATN-88 / TEX-T06 — 13 API và thông báo backend

### Nguồn và đầu ra tiếp nhận

Nguồn kiểm ngày 22/12/2026 là working tree `/private/tmp/ai-staffing-DATN-88`, nhánh `feature/DATN-88-task-execution-api`, từ main `8f2d244` sau PR #118. Schema giữ head 11; không thêm migration hoặc dependency. Phạm vi theo [TEX-T06](../../../docs/proposals/backend-task-execution-tickets.md), [canonical TEX](../../../docs/api/task-execution.openapi.json), canonical thông báo PCA và SQL mục 4.5/5, TEX-DB10/11.

- Lắp sáu service đã bàn giao: transition, execution/contribution reads, submit/lookup, submission reads, decision và review queue trong `internal/app/auth.go`. Server và localdev dùng cùng composition; handler không query DB hoặc tự viết transaction nghiệp vụ.
- 13 method/path TEX được nối; các route chung `/api/my-tasks`, `/api/tasks`, `/api/projects` ghép vào MAS/PST hiện có. Response dùng projection service đúng mục đích; không thêm bản sao entity DB. Actor lấy từ phiên server.
- POST TEX đọc tối đa 65536 byte, không phụ thuộc Content-Length. JSON kiểm allowlist, khóa trùng kể cả escaped key, kiểu/null, Unicode và nội dung nối đuôi bằng primitives có sẵn. ID/query TEX kiểm decimal canonical riêng để không đổi hành vi parser route cũ. Query theo từng route, page 1/20, max 100; q trim Unicode trước giới hạn 150 code point và tìm literal.
- Submit mới trả 201, replay trả 200 với receipt cũ. Header key chỉ nhận một UUIDv4 chữ thường; lookup nhận key trong body. `RESULT_NOT_FOUND` trả 409 và vẫn yêu cầu đối soát, không xác nhận rollback. Giữ lỗi stale, terminal, phiên/quyền, timeout/DB và `COMMIT_OUTCOME_UNKNOWN` riêng; hủy thuần trước commit không bị ghi ERROR như DB. Không retry mutation, không log key/payload/lỗi driver thô.
- Hai API thông báo PCA nhận thêm TASK_SUBMITTED/TASK_CHANGES_REQUESTED/TASK_ACCEPTED với TASK_SUBMISSION. Validator được mở cùng các route ghi; message từ writer là mẫu cố định. Own-read độc lập quyền tài nguyên, không thực hiện quyết định. Canonical TEX chuyển đủ 13 operation sang implemented; extension planned TEX ở PCA được thay bằng enum/cặp đã triển khai.
- Swagger dev nhúng canonical TEX, lọc operation theo sáu dependency và mở Try it out cùng origin. Inventory đầy đủ là 81 operation gồm 68 operation hiện có và 13 TEX; không mở docs production. Bảy POST TEX có no-store và không Set-Cookie, giữ trần body route cũ.

### Ma trận kiểm và giới hạn phép kiểm

| Phần | Test và bằng chứng |
| --- | --- |
| 13 API / DB11 | `TestTEXApplicationPostgresThirteenOperations`: HTTP socket qua composition thật, PST/MAS confirm/PM Start/Task Start/Pause/Resume/submit/lookup/trả sửa/nộp lại/accept; đọc execution, hàng chờ, submissions, detail và đóng góp sau DONE. Kiểm receipt/replay sau trả sửa và DONE, chỉ một kết luận tương ứng và không tạo nhật ký. Hai Start dùng cùng bản đọc gọi tuần tự qua HTTP, lần sau STALE_TASK; ca cạnh tranh hai connection/barrier của T03 được chạy lại trong regression. |
| DTO / router / Swagger | `TestTaskExecutionHTTPRoutesAndProjection`, `TestTaskExecutionProjectionKeysMatchCanonical`: tập khóa projection, gồm dữ liệu lồng nhau, so canonical; đây là unit HTTP với use case giả. `TestTaskExecutionSwaggerDependencyAndCanonical`: 64 tổ hợp dependency; `TestTaskExecutionInventoryPreserves81Operations`: so từng method/path router và toàn bộ Swagger với bảy canonical, giữ route cũ. Node Swagger kiểm interceptor cùng origin; không phải browser render. |
| Phiên / quyền / body | `TestTEXApplicationPostgresAllRoutesSessionAndResourceGates`: 401/limited cho đủ 13 route, vai trò ngoài phạm vi và không Admin bypass; đóng góp list của người ngoài rỗng, tài nguyên ngoài quyền 404. `TestTEXApplicationPostgresSecurityAndBodyBoundaries` và `EveryPostBodyBoundary`: JSON/query/Unicode/media/CSRF, q 150 sau trim có padding; đủ 7 POST tại 65536/65537 byte qua socket không Content-Length. HTTP helper kiểm no-store và không cookie cho từng response. |
| Key / dữ liệu cũ | `TestTEXApplicationPostgresSubmitKeyAndDuplicateHeaders`: header key/Origin/CSRF trùng không ghi; key mới và bản đọc cũ STALE_TASK, bản đọc pending hiện hành INVALID_TASK_STATE; ngoài quyền submit/lookup 404 trước ledger; submit và lookup key hết hạn trả 409, không thêm request/key/thông báo. Hết hạn dùng fixture dịch cửa sổ ledger, không chờ 24 giờ thực. |
| DB10 / lỗi | `TestTEXApplicationPostgresCommitUnknownReconciliation`: Start/submit/accept/trả sửa commit PG thật rồi wrapper thay phản hồi driver; trả 503 COMMIT_OUTCOME_UNKNOWN, một commit, GET hoặc receipt đối soát. `NotificationFailureRollsBack`: trigger thông báo lỗi làm rollback submission/receipt hoặc kết luận/history/đóng lượt, sau bỏ fault gọi thủ công đạt. `DatabaseTimeout`: chờ khóa bảng PG thực, 503 SERVICE_UNAVAILABLE. `TestTaskExecutionHTTPErrorAndCancellation`: unit mapper phân biệt hủy thuần, lỗi ghép DB/timeout và commit chưa rõ. |
| GET/read thông báo | Chuỗi HTTP thật trong `ThirteenOperations` đọc và read cả ba sự kiện do submit/decision ghi, kiểm mẫu cố định/resource ID, ngoài quyền và read lặp. `TestTEXApplicationPostgresMixedNotificationTypes`: PCA/MSK fixture đọc cùng MAS/TEX writer thật, filter/count/trang rỗng; mất PTCM không mở submission nhưng vẫn own-read. `TestTaskExecutionNotificationMixedOwnRead`, `MixedSnapshot`, `InvalidPersistedPairs`: PG cho dữ liệu trộn, read lặp, cặp sai và RR count/items khi connection khác ghi/read giữa hai query. |

Tests dùng dữ liệu tổng hợp và PostgreSQL từ migration thật. Fixture thông báo PCA/MSK không chứng minh writer PCA/MSK của lượt này; regression kiểm các miền riêng. Thay PTCM trong phép kiểm own-read là writer fixture, không phải thao tác UI. Fault commit chỉ thay phản hồi sau commit thật; không phải outage vật lý hoặc chứng minh mọi mất mạng đều đã lưu. Hủy request được kiểm ở unit transport và PG repository T03–T05 chạy lại; không nhận đã ngắt một kết nối browser TEX trong lượt này.

### Lệnh chạy lại

Môi trường local: macOS 26.7.1 arm64, Go 1.27.4, Node 26.14.0; PG đặt `TZ=UTC`. Runner ở checkout sở hữu `/Users/quanjp/Projects/ai-staffing`. `manage.py check` xác nhận PostgreSQL 18, DB `ai_staffing_auth_test`, owner `ai_staffing_test`, public_tables 0, system ID `7705732357505970219`. Không đọc `.env`, không dùng DATABASE_URL/localdev/Neon thay DB test.

Tại source DATN-88:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration ./internal/transport/http ./cmd/server ./internal/repository/postgres
```

Tại checkout runner, đặt `TEX_SOURCE=/private/tmp/ai-staffing-DATN-88`:

```sh
python3 scripts/authdb/manage.py check
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres ./cmd/server -run '^(TestTaskExecutionNotification|TestTEXApplication)' -count=1 -timeout=5m -v
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./migrations ./internal/repository/postgres ./internal/transport/http ./cmd/server ./cmd/localdev ./cmd/seed -count=1 -timeout=5m
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Cổng static dùng đầy đủ lệnh ở [tickets mục 4](../../../docs/proposals/backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi); parser Mermaid từ bundle VS Code qua MERMAID_PREVIEW_DIR, không thêm dependency. Chưa stage khi chưa được giao commit.

### Kết quả ngày 22/12/2026

| Cổng | Kết quả thực chạy |
| --- | --- |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` và tagged vet ba package HTTP/server/repository PASS. |
| PG tập trung | Ba nhóm notification repository PASS 7.752s. Tám nhóm HTTP+PG `TestTEXApplication*` ban đầu PASS 31.371s. Ca `SubmitKeyAndDuplicateHeaders` bổ sung sau đó được chạy trong regression package server dưới đây. |
| PG regression, budget 5 phút/package | Migrations PASS 173.118s; HTTP PASS 36.714s; server PASS 105.594s; localdev PASS 2.029s; seed PASS 2.323s. Repository chạm timeout tổng 300.726s khi đang CREATE fixture tại test MSK `TestSkillChangeDecisionStaleVersionAndOfficial/years`; log không có assertion nghiệp vụ thất bại trước timeout. Lệnh gộp sáu package trả FAIL, không ghi là PASS. |
| PG repository kiểm lại | Giữ nguyên source, chạy riêng `./internal/repository/postgres -count=1 -timeout=10m -v`: PASS 381.532s, gồm regression các miền và tests TEX. Cần budget lớn hơn 5 phút cho toàn package trên môi trường local lượt này. |
| Cleanup cuối | `TestAuthRepositoryRootRemainsEmpty` PASS 0.787s sau repository rerun: DB gốc 0 bảng và không còn DB case. |
| Static | 79/79 tests PASS, không skip. Feature checker: 13 implemented, 9 WBS/ticket, 12 phụ thuộc, 5 Mermaid parse, incomplete=false. Harness 748 nguồn, diff check, gofmt và đường dẫn file Markdown mới/sửa PASS; không nhận đã kiểm mọi anchor hoặc visual render. |

Timeout tổng của package không làm thay đổi source. Một DB case của lượt này (`auth_case_6202b0dfbd7f2d54`) còn lại do tiến trình bị ngắt lúc tạo case; đã xác minh lại PG18/cluster, owner `ai_staffing_test`, root 0 bảng, chỉ còn đúng một case và 0 kết nối trước khi DROP đúng tên, không FORCE hoặc quét xóa DB khác. Sau đó repository được kiểm lại như trên.

Lệnh bổ sung tại checkout runner sau khi lượt sáu package đã kết thúc:

```sh
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -count=1 -timeout=10m -v
```

Tự review cùng sub-agent review độc lập đã đối chiếu nghiệp vụ, ranh giới HTTP/transaction, code/convention, tests và nguồn bằng chứng. Review nguồn/tests và lượt đối chiếu evidence cuối với log không phát hiện finding cần sửa trong phạm vi đã đọc. Review không thay một lượt PG hoặc browser độc lập.

### Đầu vào UI và phạm vi tiếp nối

DATN-89/90 dùng execution làm bản đọc cho thao tác, giữ expected assignment/history và key submit trong bộ nhớ. Sau DONE, execution không cấp lại lượt mở; đọc đóng góp chính chủ và submissions đúng lượt. Review dùng can_review, snapshot và kết luận server, không dùng vai trò client làm nguồn quyền. DATN-91 GET submission có quyền trước khi điều hướng/đánh dấu thông báo đọc; mở panel không tự read.

Chưa triển khai hoặc kiểm browser UI TEX trong ticket backend này. Không nhận endpoint nhập giờ/upload, giao lại, mở lại DONE, tự hoàn thành dự án hoặc công thức gợi ý. Các giới hạn FR-049/052 và phạm vi nhật ký vẫn theo proposal; không nhận toàn miền đã Done từ HTTP/PG.

### CI PR #122 ngày 23/12/2026

[Lượt CI đầu của PR #122](https://github.com/mingquanjp/prj-manage-system/actions/runs/51380169335) FAIL tại package repository do chạm giới hạn tổng 300.010s. Khi bị ngắt, `TestSkillChangeDecisionTargetAndSelfRules/inactive/reject` mới chạy dưới một giây và đang dựng fixture migration; không có assertion nghiệp vụ thất bại trước đó. Các package khác PASS: migrations 173.687s, HTTP 36.622s, server 96.968s, localdev 1.454s, seed 3.591s. Cleanup guard FAIL vì tiến trình bị ngắt để lại DB case; bước destroy container/volume test sở hữu vẫn success.

Đối chiếu [PR #121](https://github.com/mingquanjp/prj-manage-system/actions/runs/51380135967), cùng source backend, repository PASS 248.194s; lượt local ngày 22/12 ở trên PASS 381.532s với budget 10 phút. Workflow cấp riêng 10 phút cho repository, giữ 5 phút cho mỗi package khác, chạy tuần tự và giữ guard cleanup/destroy. Kết quả CI của commit sửa được ghi sau khi chạy thực tế; không coi cấu hình mới là bằng chứng PASS.

## DATN-89/90 / TEX-T07–08 — UI thực hiện và nghiệm thu

### Nguồn, môi trường và đầu ra

Kiểm ngày 23/12/2026, từ main `8ca51a4` sau PR #120. DATN-89 ở `/private/tmp/ai-staffing-DATN-89`, DATN-90 ở `/private/tmp/ai-staffing-DATN-90`; checkout ghép `/private/tmp/ai-staffing-TEX-89-90-check` dùng đúng các file của hai nhánh, không thay service/transaction production. Nguồn áp dụng là TEX-T07/T08, [brief TEX](../../../docs/design/task-execution-ui.md), canonical TEX implemented và web instructions. Cách chạy/tài khoản/fault tại [runbook mục 17](../../../docs/api/auth-runbook.md#17-datn-8990--nhân-viên-thực-hiện-và-ptcm-nghiệm-thu).

- Nhân viên giữ danh sách MAS, dùng execution TEX cho chi tiết/thao tác; nộp, lookup, lịch sử và đóng góp đúng lượt sau DONE. Nháp, expected assignment/history, payload và key chỉ nằm trong bộ nhớ. Chọn lượt cũ không bị lượt đang mở cùng task thay thế khi refresh.
- PTCM có hàng chờ phân trang riêng trong workspace, đối chiếu snapshot và quyết định đúng submission đã đọc. PM-only chỉ giữ PST; không dựng dữ liệu demo thay GET lỗi. Nhận kết luận qua GET đối soát cập nhật cùng dòng lịch sử và bỏ history GET cũ.
- Dùng adapter/parser và presentation submissions chung, tách resource riêng cho self/review. Dialog/feedback/CSRF/session dùng primitives hiện có. Guard Back chỉ mount ở my-tasks/structure, không chồng blocker MAS. Không thêm dependency, migration hoặc endpoint production. Harness mới chỉ có trong build tag `integration,executionuidemo`.

Môi trường: macOS 26.7.1 arm64, Go 1.27.4, Node 24.15.0, pnpm 11.19.0; Chrome và agent-desktop CLI 1.4.0 qua Accessibility. Permission check ngoài sandbox xác nhận Accessibility/Screen Recording granted; phiên test không trace. Người dùng cho phép mở Chrome test riêng/foreground; dùng profile `/private/tmp/datn89-chrome-test`, không thao tác tab cá nhân. FE `127.0.0.1:5175` → backend `127.0.0.1:18080`; giữ Vite khác ở 5174.

Runner tại checkout sở hữu xác nhận PostgreSQL 18, DB `ai_staffing_auth_test`, owner/user `ai_staffing_test`, public_tables 0, system ID `7705732357505970219` trước khi chạy. Chỉ tạo DB case bằng runner và migration thật; không đọc `.env`/DATABASE_URL hoặc dùng Neon/localdev thay DB test. Docker/container test được khởi động lại, không destroy volume hoặc quét xóa DB khác.

### Kết quả kiểm tự động

| Cổng | Kết quả và phạm vi |
| --- | --- |
| FE DATN-89 | `pnpm check` PASS: 435 tests FE/model, 15 harness tests, lint, formatter, typecheck, build. Gồm 10 nhóm adapter và 21 tests resource self (trong đó có subtests). |
| FE DATN-90 | `pnpm check` PASS: 427 tests FE/model, 15 harness tests và các cổng lint/format/typecheck/build; 13 tests resource review. |
| FE bản ghép | `pnpm check` PASS: 448 tests FE/model, 15 harness tests và các cổng còn lại. Build có cảnh báo chunk lớn hơn 500 kB; không nâng ngưỡng hoặc tắt cảnh báo. |
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` và `go vet -tags=integration,executionuidemo ./cmd/server` PASS sau thay đổi harness. Không có sửa nghiệp vụ Go. |
| HTTP + PG TEX | `TestTEXApplication*`: 9 nhóm PASS 24.888s, gồm 13 operation, quyền, JSON/body/security, replay/key/terminal, rollback notification, timeout và commit unknown. Đây là regression backend thật, không phải adapter FE giả. |
| Browser harness | `TestTaskExecutionUIDemoServer` PASS 1604.727s; server dừng bằng SIGUSR1, đối soát dưới đây rồi tự dọn case. Lượt chuẩn bị trước đó PASS 127.695s, chưa thao tác sản phẩm; không tính làm browser coverage. |
| Cleanup | Sau browser và HTTP regression, `TestAuthRepositoryRootRemainsEmpty` PASS 0.491s: root rỗng, không còn DB case. Container/volume test vẫn giữ. |
| Static và nguồn | 79/79 tests PASS, không skip; feature checker giữ 13 implemented/9 WBS/ticket/12 cạnh/5 Mermaid parsed, incomplete=false. Harness mỗi nhánh 757 nguồn PASS; diff check và file đích của các link mới PASS, không nhận đã kiểm mọi anchor. SHA-256 của 23 file nguồn/test Go/TS/TSX xác nhận bản ghép khớp hai nhánh ở lượt kiểm cuối. |

Adapter/resource tests dùng fetch/use case giả để kiểm payload, parse, state và phản hồi cũ; không thay bằng chứng browser/PG. Các regression mới kiểm CSRF lỗi trước POST không báo unknown; explicit ended assignment cạnh lượt mở; refresh foreground/background; đổi task khi POST pending/unknown; receipt giữ qua GET503; history cũ không được coi là rỗng hiện hành; history/detail quyết định đồng nhất sau đối soát; 401/403/limited và late response không khôi phục PII. Backend HTTP đã giữ contract/error mapping; không nhận các unit FE là kiểm transaction.

### Browser với PostgreSQL thật

Mọi thao tác dưới qua agent-desktop, ref từ lần đọc mới; kiểm kết quả bằng snapshot độc lập. Không ghi PASS từ riêng AXPress hoặc giá trị field. Viewport nhỏ đọc control Width=375 và bounds webarea width=375, height=705; đã xem screenshot form/detail nhân viên và dialog PTCM, không suy mọi thiết bị từ lần này.

| Ca | Thao tác và kết quả quan sát |
| --- | --- |
| F1 Start/Pause/Resume | Nhân viên task 1 Start → Pause có lý do → Resume; lý do trắng bị validation chặn. GET/reload khớp trạng thái, không có ô nhập giờ; cleanup xác nhận work_logs=0. |
| F1 nộp và mất phản hồi | Task 1 nộp lần 22; harness đóng socket sau commit. UI khóa gửi lại, không toast thành công; lookup key cũ nhận receipt22, mở đúng summary/link và PENDING_REVIEW. Reload khôi phục lịch sử. |
| F2 trả sửa và F1 nộp lại | PTCM mở deep link task 1; lý do trống bị chặn. Trả sửa lần22 với lý do; nhân viên đăng nhập lại nộp lần23, lịch sử giữ lần22 cùng kết luận cũ. |
| F2 nghiệm thu/unknown | PTCM accept23 khi phản hồi sau commit bị ngắt; UI yêu cầu GET đối soát, không POST lại hoặc nhận mình thắng. GET mở ACCEPTED/DONE. Đã sửa và kiểm lại lỗi dòng lịch sử còn PENDING sau khi detail đã ACCEPTED. |
| Hai tab quyết định | Hai tab mở dialog accept cho cùng lần nộp task6. Tab thứ hai accept; quay tab cũ thấy form bị khóa khi GET hiện hành báo không còn quyền quyết định, yêu cầu đối soát. GET sau đó cho detail và dòng lịch sử ACCEPTED, không quyết định thứ hai. Đây là browser hai tab, không tuyên bố hai POST chạy đồng thời; race PG hai connection/barrier ở T05/T06 giữ nguồn cũ. |
| Hàng chờ riêng | 21 lần nộp chuẩn bị bằng HTTP thật; hàng chờ trang2 có task26 dù ngoài trang task PST đầu. Mở/đóng detail giữ trang2 và focus trả về đúng dòng. |
| Không tự nghiệm thu | Task26 có lượt đóng góp cũ của PTCM bằng fixture SQL có kiểm soát. can_review=false, không có nút accept/trả sửa; không gọi đây là bằng chứng UI giao lại. |
| Đóng góp sau DONE | Nhân viên mở task1 sau DONE bằng deep link/reload, đọc contributions đúng lượt và lần23 ACCEPTED/lần22 trả sửa, không có Start/Submit. Chọn lượt cũ task5 trong khi cùng task có lượt mở khác, tải lại thủ công vẫn đúng lượt cũ và không gán nhãn DONE. |
| ABA/bản cũ | Hai tab task2: tab cũ giữ nháp Pause; tab kia Pause → Resume. Gửi nháp cũ nhận STALE_TASK và khóa xác nhận; đối soát GET giữ trạng thái hiện hành, không đổi expected để replay. |
| PG fault | Trigger trong case gây SQLSTATE57014 khi Start task2. UI hiện lỗi dịch vụ, không success; gỡ fault rồi xác nhận thủ công đạt. Đây là lỗi PostgreSQL có kiểm soát, không phải outage vật lý. |
| Receipt rồi GET503 | Task3 nộp25 thành công, GET execution/history lỗi. UI giữ receipt25, báo lịch sử chưa tải thay vì “chưa có lần nộp”; GET detail thủ công thành công, sau tải lại chi tiết trạng thái và lịch sử khớp PENDING_REVIEW. Không POST lại. Ca tương tự task2/lần24 dùng để phát hiện lỗi trước bản sửa, không tính bản cũ đạt. |
| GET503 hàng chờ | Lỗi tải giữ thông báo lỗi rõ và dữ liệu trước đó, không giả thành danh sách rỗng hoặc demo; có nút đọc lại. |
| Mất PTCM/limited | Đổi PTCM kèm me503: queue404 dọn nội dung hàng chờ. Limited PTCM khi có nháp, limited nhân viên khi có receipt/detail: sau API403, màn/nháp/receipt bị dọn dù me tiếp theo503. |
| PM-only/người nộp khóa | PM mở task1 chỉ thấy đặc tả/trạng thái PST, không minh chứng/snapshot/review. PTCM có phiên đã xác nhận vẫn accept task7 khi user người nộp bị khóa; kết luận/lịch sử ACCEPTED đúng. |
| Nháp/focus/375 px | Back với form nộp có nháp mở xác nhận; Cancel giữ nguyên text. Tab từ summary tới links, Escape hỏi bỏ nháp, Cancel giữ nội dung; nút Hủy/đóng dùng được. Dialog PTCM 375 px: bấm ngoài hỏi bỏ nháp, Cancel giữ text; Escape/OK đóng. Queue đóng detail trả focus về dòng. Nội dung và nút dùng được trong vùng cuộn ở màn nhỏ. |
| Phiên/reload/Back | Đổi nhân viên/PTCM/PM qua logout/login thật; không mang nháp/receipt người trước. Logout rồi Browser Back không khôi phục nội dung task. |

Đối soát cuối harness: **25 submissions** (21 chuẩn bị HTTP + 4 lần nộp browser), **3 ACCEPTED**, **1 REJECTED**, **0 work_logs**, **2 phản hồi bị ngắt sau commit**, **0 trước handler**. Kiểm mỗi submission có đúng một TASK_SUBMITTED resource TASK_SUBMISSION; mỗi kết luận có đúng một thông báo loại tương ứng tới user người nộp; ACCEPTED gắn đúng assignment đã kết thúc DONE. Query cuối không chụp người PTCM tại thời điểm nộp để đối chiếu mọi recipient submitted; phần recipient transaction đã có test HTTP/PG T06. Không suy toàn bộ notification UI từ các số này.

### Lệnh kiểm và cách dùng lại

Tại mỗi thư mục `web/` dùng Node24 theo engines, chạy `pnpm check`. Tại source có harness:

```sh
go vet ./...
go test ./... -count=1
go build ./...
go vet -tags=integration,executionuidemo ./cmd/server
```

Tại checkout runner, đặt `TEX_SOURCE` tới checkout cần kiểm (lượt này `/private/tmp/ai-staffing-DATN-89`):

```sh
python3 scripts/authdb/manage.py check
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./cmd/server -run '^TestTEXApplication' -count=1 -timeout=5m -v
TZ=UTC python3 scripts/authdb/manage.py run -- go -C "$TEX_SOURCE" test -tags=integration -p 1 ./internal/repository/postgres -run '^TestAuthRepositoryRootRemainsEmpty$' -count=1 -timeout=1m
```

Cổng static đầy đủ theo [tickets mục4](../../../docs/proposals/backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi). Full regression sáu package PG dùng lại nguồn T06 ở mục trên vì không đổi schema/repository/service/transport production. Lượt này chạy lại HTTP TEX cùng browser thật; không nhận đã chạy lại toàn suite migrations/repository. Giữ nguyên ghi nhận timeout5m/rerun10m của T06, không đổi thành kết quả mới.

Tự review và hai sub-agent độc lập đã đọc nghiệp vụ, parser/resource/UI, quyền, nháp, unknown, convention và chất lượng tests. Đã sửa các finding về CSRF trước POST, chọn lượt cũ/refresh, đổi task khi POST pending/unknown, chồng blocker và nhãn DONE; hai lỗi history/receipt phát hiện trên browser có regression và retest. Reviewer không tự chạy browser/PG; không mô tả thành GitHub approval.

### Giới hạn tiếp nối

- Ba loại thông báo TEX chưa mở trong adapter/panel FE: PTCM thấy cảnh báo chưa tải được thông báo nếu trang đầu chứa loại mới. Đây là đầu vào DATN-91, không fallback, không nhận chuỗi thông báo UI đã đạt. Chưa nhận F3/TEX-DB12 hoặc FR-059/060 hoàn tất từ hai UI này.
- SIGWINCH có trong harness nhưng chưa chạy trên browser lượt này; RESULT_NOT_FOUND và expiry được kiểm adapter/backend, không nhận đã chờ 24 giờ hoặc ngắt trước handler qua browser. Unicode/65536–65537 kiểm adapter/HTTP+PG; chưa nhập mọi biên trên browser.
- Browser chưa kiểm lịch sử trên20 lần nộp hoặc nhiều trang lượt đóng góp. Adapter kiểm query/DTO/phạm vi, resource kiểm chọn lượt; chưa nhận đã kiểm tập dữ liệu lịch sử nhiều trang. Browser dùng hai lần nộp cùng task, ba đóng góp và hàng chờ21 dòng. Không gọi fixture SQL lượt cũ là chức năng giao lại.
- Chưa kiểm mọi phối hợp HR/Admin/Director trên browser, mọi thiết bị, HTTPS/Neon/deploy/pentest, outage DB vật lý hoặc mọi lỗi mạng. Backend T06 giữ kiểm quyền/route/transaction tương ứng.
- Không thêm UI nhật ký/hiệu chỉnh/upload, giao lại, mở DONE, tự hoàn thành dự án, scorer hoặc cấp nghiệm thu mới. Không đổi trạng thái Jira hoặc nhận FR toàn miền Done.

## Dữ liệu local An Nhiên — 26/12/2026

Nguồn: main sau PR #122 (`2a97b49`) và diff `cmd/localdev/`. Chỉ đổi dữ liệu DB local mới do `pnpm dev` tạo và dọn; không migration, production seed hoặc thay nghiệp vụ. [Tài khoản/bộ dữ liệu](../../../docs/api/demo-accounts.md#7-demo-thực-hiện-và-nghiệm-thu-có-sẵn) và [flow demo ngắn](../../../docs/api/auth-runbook.md#demo-anhien) giữ cách dùng hiện hành.

- `go vet ./...`, `go test ./... -count=1`, `go build ./...` và `go vet -tags=integration ./cmd/localdev`: PASS.
- Sau runner check xác minh PG18 sở hữu, root 0 bảng: `python3 scripts/authdb/manage.py run -- go -C "$DEMO_SOURCE" test -tags=integration -p 1 ./cmd/localdev -count=1 -timeout=3m -v`: PASS 1.435s. `$DEMO_SOURCE` là checkout chứa diff này; runner dùng checkout gốc giữ state. Test kiểm migration head/guard, bảy tài khoản, picker, kỹ năng cũ, dự án/trách nhiệm, bốn trạng thái, quyền START/SUBMIT, hàng chờ PTCM, PM không mở minh chứng, lịch sử hai vòng sau DONE và thông báo đúng người đúng một lần; không sinh work_logs.
- Kết thúc integration, `TestAuthRepositoryRootRemainsEmpty` qua runner PASS 0.464s: không còn DB case. Không dọn hoặc reset DB dev hiện hành.
- `python3 -m unittest discover -s scripts -p 'test_dev.py' -v`: PASS 7; `node --test scripts/check-harness.test.mjs`: PASS 15; harness 761 nguồn, `git diff --check` và `pnpm format:check`: PASS.
- Chạy `pnpm dev` thật từ worktree chứa diff: backend8080/FE5174 sẵn sàng. Smoke HTTP đăng nhập fixture nhân viên, GET my-tasks/execution/contributions thấy ANHIEN-1 ASSIGNED và START, ANHIEN-2 IN_PROGRESS, ANHIEN-3 PENDING_REVIEW, ANHIEN-4 trong đóng góp đã kết thúc; phiên kiểm đã logout. Các trạng thái được tạo qua use case/adapter thật, không gán SQL trực tiếp.

Không chạy lại toàn regression sáu package hoặc FE suite vì không đổi API/UI nghiệp vụ; đây là kiểm seed/local startup, không thay bằng chứng các ticket TEX. Agent-desktop có quyền nhưng Chrome báo control ngoài vùng hiển thị nên chưa xác nhận browser trong lượt này; không nhận smoke HTTP là browser. Bộ demo hiện đang chạy để người dùng tự thử. Review nguồn độc lập kiểm ID/guard/trạng thái/cleanup; không là một lượt DB/browser độc lập.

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

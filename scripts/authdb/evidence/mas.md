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

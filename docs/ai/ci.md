# CI và cập nhật dependency

[CI](../../.github/workflows/ci.yml) chạy trên PR, push vào `main` và khi gọi thủ công. Không lọc theo đường dẫn: PR của Dependabot và PR chỉ sửa tài liệu vẫn có đủ check để dùng chung quy tắc bảo vệ nhánh.

## Các cổng kiểm

| Job | Phạm vi |
|---|---|
| Go | `go vet ./...`, `go test ./... -count=1`, `go build ./...` |
| Frontend | `pnpm install --frozen-lockfile`, `pnpm check` tại `web/` |
| Contracts and scripts | `node --test scripts/*.test.mjs`, harness; unittest Python tại `scripts/jira`, `scripts/authdb` và `scripts`; kiểm test không sửa file đã track |
| PostgreSQL 18 | Runner sở hữu tạo/check PG18, chạy tuần tự integration tại `migrations`, repository, HTTP, server và `cmd/localdev`; kiểm DB case đã dọn rồi hủy tài nguyên sở hữu |
| Security | Gọi [workflow bảo mật](../../.github/workflows/security.yml): `govulncheck` và `pnpm audit --audit-level=high` |
| CI passed | Chỉ thành công khi toàn bộ năm job trên thành công; failed/cancelled/skipped không được coi là đạt |

Go dùng bản stable từ `setup-go`, đáp ứng phiên bản tối thiểu trong `go.mod`; chưa phải ma trận kiểm mọi phiên bản Go. Node lấy dải `engines.node` và pnpm lấy phiên bản `packageManager` từ `web/package.json`. Python dùng 3.13. Cache chỉ giữ dependency, không giữ DB hoặc state sở hữu.

Integration dùng đúng [runner PostgreSQL](../../scripts/authdb/README.md), không service container thứ hai hoặc `DATABASE_URL` từ bên ngoài. Sau suite, `TestAuthRepositoryRootRemainsEmpty` kiểm thêm DB case bỏ lại; `manage.py check` một mình không thay phép kiểm này. Các bước kiểm/destroy dùng `always()` và guard sở hữu; nếu runner chưa có state, không đoán container để xóa. Timeout hoặc việc hủy VM đột ngột có thể ngắt cleanup; tài nguyên chỉ nằm trên runner GitHub dùng một lần.

Bộ integration chạy tuần tự với giới hạn 10 phút cho toàn package repository và 5 phút cho mỗi package còn lại; job vẫn giới hạn tổng 20 phút. Repository tạo fixture qua đầy đủ migration cho nhiều miền nên đã có lượt vượt 5 phút dù từng test vẫn tiến triển. Không tăng timeout câu SQL, bỏ test hoặc tự chạy lại khi lỗi. Bằng chứng lần timeout và lần kiểm lại nằm ở [evidence TEX](../../scripts/authdb/evidence/tex.md#ci-pr-122-ngày-23122026).

Hai test feature-plan cần bundle Mermaid của VS Code sẽ skip trên Ubuntu khi không có parser. Các kiểm cấu trúc còn lại vẫn chạy; không nhận sơ đồ đã được parse từ kết quả đó. CI không tự chạy browser, gửi Gmail, gọi Jira, mở Neon hoặc deploy. Tests importer dùng API giả; tests PG có build tag mới là kiểm persistence.

## Quét bảo mật và Dependabot

Workflow bảo mật cũng chạy hằng ngày lúc 08:25 giờ Việt Nam trên nhánh mặc định, hoặc gọi thủ công trong Actions. Lịch GitHub có thể trễ; không phải cam kết thời gian phát hiện. `govulncheck` dùng phiên bản cố định ghi trong workflow và quét các package Go mặc định; khi nâng Go phải kiểm công cụ còn tương thích. Công cụ này chưa được Dependabot gomod cập nhật vì không thuộc `go.mod`; review phiên bản công cụ cùng các thay đổi CI.

Frontend audit cả production và dev dependencies: High/Critical làm job thất bại. Lệnh CI lọc chi tiết ở ngưỡng High; theo dõi mức thấp hơn qua Dependabot alerts hoặc chạy `pnpm audit` để xem đầy đủ. Registry/vulnerability database lỗi cũng làm job thất bại; không dùng `continue-on-error`, `--ignore-registry-errors`, `--ignore-unfixable` hoặc `audit --fix` để bỏ qua. Không nhận một lần quét sạch là bảo đảm không có CVE mới hoặc lỗ hổng chưa công bố.

[Dependabot](../../.github/dependabot.yml) theo dõi Go tại `/`, npm/pnpm tại `/web` và Actions tại `/`. Kiểm phiên bản hằng tuần thứ Hai 07:30 giờ Việt Nam, tối đa năm PR version update đang mở mỗi hệ sinh thái. Minor/patch được gom theo hệ sinh thái; major để riêng, kể cả bản vá cần nâng major. Security updates có nhóm riêng, không phải chờ lịch version updates; giới hạn năm PR không áp cho security updates. Không bật auto-merge hoặc ignore major/security.

Khi có PR cập nhật:

1. Đọc advisory/changelog và chuỗi dependency bị ảnh hưởng; phân biệt ảnh hưởng runtime, công cụ phát triển và nền tảng.
2. Ưu tiên bản vá nhỏ nhất phù hợp. Nếu chưa có bản vá, ghi advisory, ảnh hưởng, cách giảm thiểu, người theo dõi và thời điểm xem lại trước khi đề xuất ngoại lệ; không tắt cổng quét toàn bộ.
3. Chạy CI đầy đủ, review diff manifest/lockfile và kiểm bổ sung luồng bị ảnh hưởng. Quân quyết định merge; CI không tự phê duyệt PR.

Phạm vi chưa được hai bộ quét dependency này quản lý: Swagger UI JavaScript được vendor trong `internal/transport/http/swagger`, bản thân toolchain Node/pnpm/Python, Docker image PG18 và các công cụ desktop local. Cần theo dõi nguồn phát hành/advisory tương ứng; cấu hình này không nhận đã kiểm toàn bộ supply chain hoặc pentest ứng dụng. PG18 được pull mới mỗi lượt CI; chưa có Dockerfile để Dependabot cập nhật image pin. Action được pin commit SHA, Dependabot theo dõi thay đổi action.

## Kích hoạt trên GitHub và bảo vệ main

Cấu hình YAML chỉ có hiệu lực sau khi được push; lịch bảo mật và Dependabot đọc cấu hình từ nhánh mặc định. Không có secret mới cần tạo. Token workflow chỉ có `contents: read`; checkout không lưu credential, dùng `pull_request` thay vì chạy code PR bằng `pull_request_target` có quyền cao. Không upload `.local`, `.env`, DB dump hoặc credential vào artifact.

Trong Settings bật Dependency graph, Dependabot alerts và Dependabot security updates; giữ secret scanning/push protection hiện có. Xác minh lại trạng thái thực sau khi bật, không suy đã bật chỉ từ file YAML.

Chỉ bật bảo vệ `main` sau khi một lượt CI thật trên GitHub chạy đủ các job và `CI passed` đạt. Dùng đúng tên/context/app của check từ lượt đã chạy: yêu cầu PR, required check `CI passed`, chặn force push/xóa nhánh; không bắt reviewer thứ hai trong workflow solo. Không cho bypass các cổng kiểm theo mặc định. Không đổi tên hoặc bỏ check tổng mà chưa cập nhật rule.

Trình tự bàn giao: review local → người dùng cho phép commit/push/mở PR → quan sát CI thật và sửa/retest lỗi → xác minh check rồi bật rule main. Không gọi kết quả local/actionlint là lượt GitHub Actions đã đạt. Khi người dùng yêu cầu chưa commit/push, việc chạy CI thật và bật bảo vệ nhánh giữ chờ tại bước tương ứng.

## Tái hiện local

Tại gốc repo:

```sh
go vet ./...
go test ./... -count=1
go build ./...
node --test scripts/*.test.mjs
node scripts/check-harness.mjs
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/jira -p 'test_*.py' -v
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts/authdb -p 'test_*.py' -v
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scripts -p 'test_*.py' -v
go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12 -shellcheck='' .github/workflows/ci.yml .github/workflows/security.yml
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
git diff --check
```

Tại `web/`: `pnpm install --frozen-lockfile`, `pnpm check`, `pnpm audit --audit-level=high`. Audit cần registry và govulncheck cần vulnerability database; lệnh không tự sửa dependency. Actionlint kiểm workflow, không chạy job hoặc chứng minh cleanup trên Ubuntu. Lệnh integration đầy đủ nằm trong workflow; local phải dùng runner test đã được cấp, không tạo lại hoặc hủy DB đang dùng để bắt chước CI.

Nguồn tham khảo: [GitHub Actions security](https://docs.github.com/en/actions/reference/security/secure-use), [Dependabot options](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference), [govulncheck](https://go.dev/doc/tutorial/govulncheck), [pnpm audit](https://pnpm.io/cli/audit).

## Kết quả kiểm ngày 05/12/2026

Nguồn local: `main 20da2c1` sau PR #81 và diff CI/dependency. Môi trường macOS arm64, Go1.27.4, Node24.15.0/pnpm11.19.0, Python3.9.6 và PG18 test sở hữu. Kết quả trên Ubuntu/Python3.13 được ghi riêng ở lượt Actions bên dưới.

| Phạm vi | Kết quả |
|---|---|
| Workflow/config | Actionlint1.7.12 đạt cho hai workflow; Ruby Psych đọc được ba file YAML. Chưa xác minh cấu hình Dependabot bằng lượt update job trên GitHub. |
| Go | Vet, unit tests, build và `go mod verify` đạt. |
| PostgreSQL thật | Lệnh integration năm package trong workflow đạt tuần tự; sau suite `manage.py check` xác nhận root rỗng, `TestAuthRepositoryRootRemainsEmpty` đạt. Giữ container test local; phép kiểm này không bao gồm destroy container. |
| Frontend | Cài frozen lockfile và `pnpm check` đạt: 288 tests frontend/model, 15 harness tests, lint/format/typecheck/build. Cảnh báo chunk build trên500kB còn tồn tại. |
| Contract/scripts | 69 Node tests đạt, hai test Mermaid skip vì thiếu parser; Python Jira96, authdb8, dev7 đạt; harness567 nguồn và `git diff --check` đạt. |
| Security | Vá x/text0.40.0→0.41.0, React Router7.18.4→7.18.5 và cross-spawn7.0.6→7.1.2; set-cookie-parser được cập nhật patch cùng React Router. Govulncheck không còn đường gọi bị ảnh hưởng, vẫn ghi nhận bốn advisory cấp module không được gọi. Audit hết High/Critical, còn hai Moderate; không thêm ignore/override. |
| Settings GitHub | Dependabot alerts đã bật; security updates đọc lại `enabled=true`, `paused=false`. Secret scanning/push protection giữ bật. |

Hai lượt review độc lập đã rà workflow, dependency, quyền, cleanup và cách ghi bằng chứng. Góp ý về ngưỡng hiển thị audit đã sửa trong mục quét bảo mật. Các phép kiểm này không thay browser regression sau khi nâng router.

### GitHub Actions và bảo vệ main

[PR #84](https://github.com/mingquanjp/prj-manage-system/pull/84), commit `dcd189827db7198958a2d32240815d9c35ee579e`: [lượt CI đầu tiên](https://github.com/mingquanjp/prj-manage-system/actions/runs/47519771633) đạt toàn bộ bảy check trên Ubuntu24.04, gồm Go, Frontend, Contracts and scripts, PostgreSQL18, hai job Security và `CI passed`. Ba bước integration, verify cleanup và destroy DB sở hữu đều success; đây là bằng chứng hosted, riêng với kết quả local ở trên.

Sau lượt đạt này, đã bật và đọc lại bảo vệ `main`: bắt buộc PR, required check `CI passed` từ GitHub Actions (app15368), nhánh phải cập nhật theo main, áp dụng cả admin, không cho force push hoặc xóa nhánh. Không bắt reviewer thứ hai (`required_approving_review_count=0`). Không auto-merge PR.

Dependabot version-update job và lịch quét hằng ngày chỉ hoạt động theo YAML sau khi cấu hình vào nhánh mặc định; chưa nhận đã kiểm một lượt cập nhật/lịch chạy từ cấu hình chưa merge. Các commit tiếp theo vẫn phải qua CI của chính commit đó; lần chạy đầu không thay kết quả head mới.

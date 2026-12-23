# Bản đồ tài liệu — nguồn nào dùng khi nào

Đây là điểm vào chung để sử dụng, triển khai và tra lịch sử. Mỗi loại thông tin có một nơi duy trì; các bảng dưới dẫn nguồn, không chép lại nghiệp vụ hoặc bằng chứng.

## Bắt đầu theo nhu cầu

| Bạn cần làm gì? | Đọc ở đâu? |
| --- | --- |
| Chạy ứng dụng, chuyển vai và demo | [Runbook](api/auth-runbook.md), [tài khoản tổng hợp](api/demo-accounts.md) |
| Sửa frontend | [Web README](../web/README.md), [web instructions](../web/AGENTS.md) |
| Chạy integration/PostgreSQL test | [Runner PG18](../scripts/authdb/README.md); chỉ chạy trong phạm vi được giao |
| Chọn việc tuần tiếp theo | [Delivery-plan](ai/delivery-plan.md), [FR/AC](product/functional-requirements.md), [bản đồ miền](product/business-domains.md) |
| Tra một quyết định, thiết kế hoặc bằng chứng cũ | [Mục lục lịch sử](archive/README.md) |
| Branch, review, PR hoặc convention | [Workflow](ai/workflow.md), [comment](ai/code-comments.md), [CI/Dependabot](ai/ci.md) |

<a id="1-thứ-tự-ưu-tiên"></a>
## Thứ tự ưu tiên

1. Quyết định được xác nhận còn áp dụng tại [baseline20/10 và chốt tiếp nối](business-baseline-2026-10-20.md), [sổ quyết định DB](design/database-review-decisions-2026-10-14.md), cùng cơ sở [12/10](business-baseline-2026-10-12.md)/[13/10](business-baseline-2026-10-13.md). Nhãn hiện hành/Bàn giao và nguồn thay thế quyết định hiệu lực; ngày mới hơn không tự biến đề xuất thành quyết định.
2. Workflow `.claude/docs/` diễn giải nghiệp vụ/thiết kế đích. Proposal ghi lựa chọn của từng feature; canonical OpenAPI giữ contract HTTP, SQL/test plan giữ thiết kế chuyển đổi và ma trận cần kiểm. Nếu mâu thuẫn chưa rõ, hỏi trước khi sửa nghiệp vụ/schema/URL/dependency.
3. Brief/screen contract chuyển nghiệp vụ thành UI; không cấp thêm quyền. Visual hiện hành ở [web README](../web/README.md#chuẩn-thiết-kế-đã-duyệt), thay phong cách cũ trong phạm vi đã duyệt.
4. Code, migration và bằng chứng có nguồn/môi trường cho biết phần đã triển khai hoặc được kiểm. Thiết kế, checklist, mock, review nguồn và Swagger render không tự chứng minh runtime. Jira giữ trạng thái task; không suy Done từ một đoạn bàn giao lịch sử.

<a id="2-nguồn-chuẩn-theo-miền--chỉ-đọc-phần-liên-quan"></a>
## Nghiệp vụ và đặc tả theo miền

| Miền | Nguồn cần tra |
| --- | --- |
| Phạm vi, quyền, trạng thái | [Product scope](../.claude/docs/product_scope.md), [roles/permissions](../.claude/docs/roles_permissions.md), [domain rules](../.claude/docs/domain_rules.md) |
| Hồ sơ, địa chỉ, HR | [Employee profile workflow](../.claude/docs/employee_profile_workflow.md) |
| CV và công nhận kỹ năng | [CV extraction](../.claude/docs/cv_extraction_approval_workflow.md), [skill approval](../.claude/docs/skill_approval_workflow.md) |
| Dự án, task, phân công | [Project/task/assignment](../.claude/docs/project_task_assignment_workflow.md) |
| Thực hiện, nhật ký, hiệu chỉnh | [Work/effort](../.claude/docs/work_effort_workflow.md) |
| Tra cứu và gợi ý | [Recommendation](../.claude/docs/ai_recommendation_workflow.md); công thức còn điểm mở, không lấy số demo làm quy tắc |
| Kiến trúc, API, bảo mật, kiểm thử | [Architecture](../.claude/docs/architecture.md), [API design](../.claude/docs/api_design.md), [security](../.claude/docs/security.md), [verification](../.claude/docs/testing_verification.md) |
| Màn hình và tương tác | [Screen contracts](design/figma-make/screen-contracts.md), [UI brief](design/figma-make/ui-brief.md); lệnh Make cũ thuộc lịch sử |

## Nguồn theo feature

Mỗi bộ giữ một proposal, một canonical HTTP, một SQL/test plan khi có và một bộ tickets. Snapshot đầu proposal là hiện trạng lúc thiết kế; kết quả triển khai tiếp nối đọc tại cột bàn giao. Không chỉnh nội dung ticket đã import để thay đổi tiến độ Jira.

| Feature | Thiết kế, contract và công việc | Bàn giao/bằng chứng |
| --- | --- | --- |
| Auth | [Proposal](proposals/backend-auth-session.md), [OpenAPI](api/auth.openapi.json), [triển khai/SQL lịch sử](proposals/backend-auth-session-implementation.md), [tickets](proposals/backend-auth-session-tickets.md) | [Auth](../scripts/authdb/evidence/auth.md), [runbook](api/auth-runbook.md) |
| OAP — tổ chức, tài khoản, hồ sơ | [Proposal](proposals/backend-organization-accounts-profile.md), [OpenAPI](api/organization-accounts-profile.openapi.json), [SQL](proposals/backend-organization-accounts-profile-sql-plan.md), [tickets](proposals/backend-organization-accounts-profile-tickets.md) | [OAP](../scripts/authdb/evidence/oap.md), [Gmail](../cmd/gmail-setup/README.md) |
| PCA — đề nghị hồ sơ và HR sửa trực tiếp | [Proposal](proposals/backend-profile-change-approval.md), [OpenAPI](api/profile-change-approval.openapi.json), [SQL](proposals/backend-profile-change-approval-sql-plan.md), [tickets](proposals/backend-profile-change-approval-tickets.md) | [PCA](../scripts/authdb/evidence/pca.md), [demo hồ sơ](api/auth-runbook.md#9-datn-48--pca-t12--ui-hr-hồ-sơ-hành-chính) |
| MSK — kỹ năng thủ công | [Proposal](proposals/backend-manual-skills.md), [OpenAPI](api/manual-skills.openapi.json), [SQL](proposals/backend-manual-skills-sql-plan.md), [tickets](proposals/backend-manual-skills-tickets.md) | [MSK](../scripts/authdb/evidence/msk.md), [demo kỹ năng](api/auth-runbook.md#11-datn-61--msk-t12--demo-kỹ-năng-ngày03122026) |
| PST — thiết lập dự án/task | [Proposal](proposals/backend-project-setup.md), [OpenAPI](api/project-setup.openapi.json), [SQL](proposals/backend-project-setup-sql-plan.md), [tickets](proposals/backend-project-setup-tickets.md) | [PST](../scripts/authdb/evidence/pst.md), [demo dự án](api/auth-runbook.md#12-datn-70--pst-t08--demo-thiết-lập-dự-án-ngày-10122026) |
| MAS — tra cứu/phân công17/12 | [Proposal](proposals/backend-manual-assignment.md), [OpenAPI](api/manual-assignment.openapi.json), [SQL](proposals/backend-manual-assignment-sql-plan.md), [brief UI](design/manual-assignment-ui.md), [tickets](proposals/backend-manual-assignment-tickets.md) | [Bằng chứng MAS](../scripts/authdb/evidence/mas.md), [demo trọn luồng và đầu vào tiếp nối](api/auth-runbook.md#demo-mas), [Epic DATN-71](https://datn-mingquanjp.atlassian.net/browse/DATN-71), task DATN-72–81; [snapshot nhập Jira](../scripts/jira/README-mas.md#3-snapshot-đã-nhập-và-cách-đối-soát). API tại DATN-77, UI tại DATN-78–80; DATN-81 tổng hợp kiểm và bàn giao; review thiết kế tại proposal mục10 |
| TEX — thực hiện và nghiệm thu | [Proposal](proposals/backend-task-execution.md), [OpenAPI](api/task-execution.openapi.json), [SQL/test plan](proposals/backend-task-execution-sql-plan.md), [brief UI](design/task-execution-ui.md), [9 ticket](proposals/backend-task-execution-tickets.md) | Schema/guard, ports và 13 API thực hiện/nghiệm thu cùng backend thông báo tại [evidence TEX](../scripts/authdb/evidence/tex.md); UI nhân viên/PTCM tại DATN-89/90 được kiểm browser với PostgreSQL test; thông báo UI và bàn giao toàn đợt tiếp nhận ở DATN-91. [Epic DATN-82](https://datn-mingquanjp.atlassian.net/browse/DATN-82), task DATN-83 tới DATN-91; [snapshot nhập Jira và cách đối soát](../scripts/jira/README-tex.md#5-snapshot-đã-nhập). Điểm vào và giới hạn tại [delivery-plan](ai/delivery-plan.md). |
| UI đã duyệt10/12 | [Chuẩn và cách chạy](../web/README.md), [lịch sử frontend](../web/HISTORY.md) | [Review/browser/PG giao diện mới](../scripts/authdb/evidence/ui-2026-12-10.md) |

Thông báo dùng canonical PCA, mở rộng sự kiện hồ sơ/kỹ năng theo feature tương ứng; không có contract thông báo thứ hai. [Swagger dev](api/README.md) chỉ xuất operation đã lắp, không thay contract hoặc kiểm HTTP/PG.

<a id="3-database--không-đọc-lại-toàn-bộ-bước-15"></a>
## Database

- Thiết kế đích: [tổng quan](design/database-proposal-2026-10-14.md), [dictionary5A](design/database-step5a-core-dictionary-2026-10-14.md), [dictionary5B](design/database-step5b-supporting-dictionary-2026-10-14.md), [DBML](design/database-proposal-2026-10-14.dbml). Không đồng nhất số bảng thiết kế với schema đang chạy.
- Chuyển đổi: [mapping5C](design/database-step5c-migration-map-2026-10-14.md) giữ kiểm kê Neon theo mốc ghi. SQL/test plan của từng feature mới giữ điều kiện migration cụ thể; không lấy kiểm kê cũ làm xác nhận DB hiện tại.
- Môi trường test và cleanup: [runner PG](../scripts/authdb/README.md). DB localdev, DB case test và Neon là các môi trường khác nhau; không sao chép credential/URL giữa chúng.

<a id="4-tài-liệu-tham-khảo-không-nạp-mặc-định"></a>
## Lịch sử và nguồn tham khảo

[Mục lục lịch sử](archive/README.md) liên kết baseline, các bước thiết kế DB, review, Make/pilot và snapshot nhập Jira. Nguồn còn quyết định áp dụng được đánh dấu riêng; không chuyển toàn bộ baseline/workflow sang trạng thái hết hiệu lực.

Lệnh, môi trường, kết quả thực chạy và ca chưa kiểm chỉ ghi chi tiết trong evidence của miền. Web giữ [lịch sử frontend](../web/HISTORY.md); các heading cũ ở README vẫn dẫn tới nội dung tương ứng. Đường dẫn worktree, PID, head và câu “chưa triển khai” trong snapshot không phải cấu hình dùng lại mặc định. Không dựng lại tài liệu vắng Git hoặc nhận link remote là đã bàn giao khi chưa có nguồn.

`docs/thesis-context/` và export ngoài repo là báo cáo gốc chỉ đọc; không thuộc phần chuẩn hóa hoặc được tự đồng bộ với hiện trạng triển khai.

<a id="5-vận-hành-tài-liệu"></a>
## Duy trì tài liệu sau mỗi đợt

- Hướng dẫn chạy mới cập nhật tại README/runbook hiện hành; thiết kế thay đổi cập nhật nguồn đúng miền và chốt với người dùng khi cần. Không tạo bản “final-vN” hoặc sao chép toàn bộ thiết kế vào task/PR.
- Evidence ghi một lần theo feature: nguồn/phiên bản, ngày, môi trường, lệnh thực chạy, kết quả từng tầng, nguồn xác nhận thủ công và giới hạn. Không sửa số test/PASS cũ thành kết quả mới; lần kiểm mới có mốc riêng.
- [Workflow Jira–GitHub](ai/workflow.md) giữ cách bàn giao; [importer Jira](../scripts/jira/README.md) giữ cách đối soát snapshot ban đầu. Đổi tài liệu có thể đổi fingerprint, không tự chạy import lại để đồng bộ.
- Tiếp nối feature theo [skill planning](../.agents/skills/datn-feature-planning/SKILL.md) và [cổng kiểm](../.agents/skills/datn-feature-planning/references/checks.md). Một ticket code đã có brief không phải chạy lại toàn quy trình thiết kế.
- Kiểm nguồn/liên kết khi sửa tài liệu; giữ liên kết cũ bằng chuyển tiếp nếu tách nội dung. Harness chỉ kiểm đường dẫn/nguồn theo phạm vi của nó, không kiểm mọi anchor hoặc ngữ nghĩa lịch sử. Rà lại nguồn thay thế và link/anchor của phần thay đổi trước bàn giao.

# Tra cứu lịch sử và nguồn quyết định

Bắt đầu công việc mới tại [bản đồ tài liệu hiện hành](../README.md). Mục lục này giúp tra quyết định, thiết kế và bằng chứng cũ khi cần giải thích hoặc đối chiếu; không yêu cầu đọc lại toàn bộ lịch sử.

Ngày trong tên file là mốc hình thành tài liệu. Một số file có quyết định tiếp nối còn áp dụng: đọc nhãn **hiện hành/Bàn giao** và nguồn thay thế trong file, không chọn quyết định chỉ vì tên file mới hơn. Kết quả kiểm thử cũ chỉ có giá trị cho nguồn, môi trường và phạm vi được ghi; không tự trở thành kết quả kiểm bản hiện tại.

## Baseline và quyết định nghiệp vụ

| Nguồn | Cách dùng |
| --- | --- |
| [Baseline 30/09](../business-baseline-2026-09-30.md), [05/10](../business-baseline-2026-10-05.md), [07/10](../business-baseline-2026-10-07.md) | Tra phương án và quyết định trước các lần bổ sung; nội dung bị thay thế không dùng để triển khai lại. |
| [Baseline 12/10](../business-baseline-2026-10-12.md), [nguồn nhân lực chung 13/10](../business-baseline-2026-10-13.md) | Giữ cơ sở nghiệp vụ còn áp dụng, đọc cùng phần thay thế và chốt tiếp nối. |
| [Bổ sung 20/10 và các chốt tiếp nối](../business-baseline-2026-10-20.md) | Nguồn quyết định về hồ sơ, tài khoản và định danh; trạng thái DB tại một mốc không xác nhận DB hiện tại. |
| [Sổ quyết định DB](../design/database-review-decisions-2026-10-14.md) | Phân biệt phương án cũ với quyết định hiện hành/Bàn giao. Không phải toàn bộ sổ là nội dung đã triển khai. |

Các workflow được duy trì dưới [`.claude/docs/`](../../.claude/docs/product_scope.md) là nguồn đọc theo miền tại [mục lục hiện hành](../README.md), không chuyển thành tài liệu lưu trữ chỉ vì được viết từ đợt trước.

## Thiết kế và chuyển đổi database

| Nguồn | Cách dùng |
| --- | --- |
| [Thiết kế hợp nhất](../design/database-proposal-2026-10-14.md), [DBML](../design/database-proposal-2026-10-14.dbml) | Thiết kế đích có bổ sung theo quyết định; không thay migration hoặc chứng minh schema đã chạy. |
| [Dictionary lõi 5A](../design/database-step5a-core-dictionary-2026-10-14.md), [hỗ trợ 5B](../design/database-step5b-supporting-dictionary-2026-10-14.md) | Tra trường, quan hệ và ràng buộc thiết kế, đối chiếu proposal/SQL của đợt triển khai liên quan. |
| [Mapping chuyển đổi 5C](../design/database-step5c-migration-map-2026-10-14.md) | Giữ kiểm kê và điều kiện chuyển đổi tại thời điểm ghi; không xác nhận môi trường Neon hoặc DB mới đã được kiểm lại. |
| [Bản trình bày DB](../design/database-pitch-2026-10-14.md) | Tài liệu giải thích thiết kế, không phải báo cáo nghiệm thu DB. |

Các bản `database-step1*`–`database-step4*` hoặc `database-design-v2.md` được nhắc trong lịch sử nhưng không có trong bộ nguồn Git hiện tại không được dựng lại từ suy đoán. Khi cần, xác định commit hoặc bản lưu gốc trước khi sử dụng; nguồn thiết kế đang có được dẫn trong bảng trên.

## Nghiên cứu, review và thiết kế giao diện ban đầu

| Nhóm | Nguồn và giới hạn |
| --- | --- |
| Nghiên cứu công cụ | [Agent harness 20/10](../design/agent-harness-research-2026-10-20.md): lý do chọn cách làm ở thời điểm nghiên cứu. Hướng dẫn đang dùng xem [quy trình phát triển](../ai/workflow.md) và [kiểm UI](../ai/ui-testing.md). |
| Chuẩn bị frontend | [Frontend readiness 20/10](../design/frontend-readiness-2026-10-20.md): đánh giá trước pilot, không phải hiện trạng frontend. |
| Review hệ thống | [Review v1](../reviews/system-design-review-v1.md), [tiếp nối](../reviews/system-design-review-v1-followup.md), [đồng bộ nghiệp vụ 12/10](../reviews/business-sync-2026-10-12.md): kết luận theo nguồn đã đọc; phân biệt góp ý với quyết định được xác nhận và kết quả sửa/kiểm tiếp nối. |
| Make và screen contract | [Mục lục Make](../design/figma-make/README.md), [screen contracts](../design/figma-make/screen-contracts.md), [UI brief](../design/figma-make/ui-brief.md), [Guidelines](../design/figma-make/Guidelines.md), [checklist](../design/figma-make/review-checklist.md): contract nghiệp vụ vẫn cần khi được nguồn hiện hành dẫn; visual local đã duyệt ưu tiên visual Make cũ. Checklist không là kết quả kiểm thực tế. |
| Prompt và pilot | [Launch prompts](../design/figma-make/launch-prompts.md), [pilot frontend](../../web/DESIGN-PILOT.md): giữ cách dựng/đánh giá bản thử ban đầu, không chạy lại lệnh hoặc áp màu/cổng cũ thay hướng dẫn hiện hành. |
| Chỉ dẫn agent cũ | [Agent context trước harness](agent-context-before-harness-2026-10-20.md): bản bảo toàn để truy vết, không là chỉ dẫn đang áp dụng. |

Các nghiên cứu recommendation/assignment/KPI được nhắc trong tài liệu nhưng không có trong Git hiện tại không được coi là công thức đã chốt hoặc nguồn bàn giao đã có. Phần phương pháp còn mở theo quyết định và proposal hiện hành.

## Snapshot thiết kế, ticket và nhập Jira

Proposal và contract vẫn là nguồn thiết kế của từng miền; các mục bàn giao trong proposal giữ mốc nguồn để tra cứu. Bộ ticket là snapshot phạm vi/phụ thuộc đã nhập, không phải trạng thái Jira hiện tại. Không chạy lại importer để cập nhật tiến độ.

| Đợt | Thiết kế | Ticket và nhập Jira |
| --- | --- | --- |
| Auth | [Proposal](../proposals/backend-auth-session.md), [chi tiết triển khai theo ticket](../proposals/backend-auth-session-implementation.md) | [Tickets](../proposals/backend-auth-session-tickets.md), [hướng dẫn importer](../../scripts/jira/README.md) |
| Tổ chức, tài khoản, hồ sơ (OAP) | [Proposal](../proposals/backend-organization-accounts-profile.md), [SQL plan](../proposals/backend-organization-accounts-profile-sql-plan.md) | [Tickets](../proposals/backend-organization-accounts-profile-tickets.md), [importer OAP](../../scripts/jira/README-oap.md) |
| Đề nghị hồ sơ (PCA) | [Proposal](../proposals/backend-profile-change-approval.md), [SQL plan](../proposals/backend-profile-change-approval-sql-plan.md) | [Tickets](../proposals/backend-profile-change-approval-tickets.md), [importer PCA](../../scripts/jira/README-pca.md) |
| Kỹ năng thủ công (MSK) | [Proposal](../proposals/backend-manual-skills.md), [SQL plan](../proposals/backend-manual-skills-sql-plan.md) | [Tickets](../proposals/backend-manual-skills-tickets.md), [importer MSK](../../scripts/jira/README-msk.md) |
| Thiết lập dự án (PST) | [Proposal](../proposals/backend-project-setup.md), [SQL plan](../proposals/backend-project-setup-sql-plan.md) | [Tickets](../proposals/backend-project-setup-tickets.md), [importer PST](../../scripts/jira/README-pst.md) |

[Chi tiết triển khai auth](../proposals/backend-auth-session-implementation.md) giữ chữ ký minh họa, kế hoạch và bằng chứng từng ticket ở thời điểm ghi. Interface thực tế xem code, HTTP xem canonical tại [mục lục API](../api/README.md); không lấy chữ ký ban đầu làm contract Go hiện tại.

## Bằng chứng triển khai và demo

- [Lịch sử frontend](../../web/HISTORY.md): brief, phạm vi và kết quả theo đợt; cách chạy/check hiện hành ở [web README](../../web/README.md).
- Evidence PostgreSQL và tích hợp theo miền: [auth](../../scripts/authdb/evidence/auth.md), [OAP](../../scripts/authdb/evidence/oap.md), [PCA](../../scripts/authdb/evidence/pca.md), [MSK](../../scripts/authdb/evidence/msk.md), [PST](../../scripts/authdb/evidence/pst.md), [giao diện 10/12](../../scripts/authdb/evidence/ui-2026-12-10.md). Điều kiện dùng runner ở [runbook PG](../../scripts/authdb/README.md).
- [Runbook demo](../api/auth-runbook.md): các flow và bằng chứng có mốc ngày; [tài khoản demo local](../api/demo-accounts.md) là nguồn dùng khi chạy lại. Không lấy tài khoản từng tạo trong một lượt kiểm để khẳng định dữ liệu còn trong DB hiện tại.
- [Delivery-plan](../ai/delivery-plan.md): kế hoạch cùng các lần đối chiếu và phần tiếp nối, không là kết quả test hoặc cam kết hoàn thành toàn miền.

Giữ nguồn, môi trường, lệnh, kết quả và giới hạn khi rút gọn evidence. Phần kiểm thủ công do người dùng báo phải giữ rõ nguồn xác nhận; không đổi thành agent trực tiếp quan sát hoặc nhận đã chạy lại.

## Báo cáo gốc và nguồn ngoài Git

`docs/thesis-context/` và bản export ngoài repo là nguồn báo cáo gốc chỉ đọc, không thuộc đợt chuẩn hóa này và không tự đồng bộ khi code/tài liệu triển khai thay đổi. File ZIP giao diện, journal Jira, đường dẫn máy local hoặc ảnh được nhắc trong lịch sử chỉ có thể tra lại nếu bản gốc còn được cung cấp; không tạo link giả hoặc chép dữ liệu bí mật vào Git để lấp chỗ thiếu.

Khi tìm thấy mâu thuẫn: xác định đúng mốc và phần bị thay thế, sửa nguồn đang được duy trì rồi dẫn lại. Không xóa bằng chứng riêng, đổi quyết định đã duyệt hoặc tạo thêm bản “final” chỉ để hợp nhất tên file.

[Ghi nhận chuẩn bị backend05–06/11](backend-preparation-2026-11.md) giữ phần checkpoint và kết quả chuẩn bị nguồn từng nằm trong README gốc; không dùng làm hiện trạng triển khai.

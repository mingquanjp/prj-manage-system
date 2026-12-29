# Frontend — cách làm việc và thiết kế đã duyệt

## Tích hợp giao diện đã duyệt ngày 10/12/2026

Bố cục nền trung tính, điểm nhấn xanh áp dụng cho khung server, hồ sơ cá nhân/HR, kỹ năng cá nhân/xét duyệt và dự án/công việc. Phong cách này thay bảng màu cũ ở các màn trên. Nguồn thiết kế: `TaskAssign-UI-Handoff-2026-12-10.zip`, nền main `edbc0af`, preview `51158d6`.

Phạm vi gồm 21 file UI production; API, quyền, validation và luồng lưu giữ nguyên. Trong lượt tích hợp ngày10/12, tiến độ lấy từ server và công việc dừng ở Chờ phân công; các phần tiếp nối nằm ở mục MAS bên dưới. Adapter và dữ liệu preview chỉ phục vụ bản thiết kế.

Chạy `pnpm dev` tại `web/`, mở <http://127.0.0.1:5174/login>. Tài khoản và cách dọn xem [runbook local](../docs/api/demo-accounts.md). Kết quả kiểm frontend, browser/PG, review và các ca chưa kiểm được ghi tại [evidence giao diện mới](../scripts/authdb/README.md#review-giao-diện-mới--10122026).

## Đợt tiếp nối17/12 — MAS

Xem [brief UI MAS](../docs/design/manual-assignment-ui.md) để tra URL và phạm vi giao diện, [proposal](../docs/proposals/backend-manual-assignment.md) để tra nghiệp vụ và [bằng chứng MAS](../scripts/authdb/evidence/mas.md) để đối chiếu kết quả từng tầng.

## Thiết kế tiếp nối — thực hiện/nghiệm thu

[Proposal TEX](../docs/proposals/backend-task-execution.md) và [brief UI](../docs/design/task-execution-ui.md) mô tả bắt đầu, tạm dừng, nộp kết quả, trả sửa và nghiệm thu. Xem [kịch bản server](../docs/api/auth-runbook.md#17-datn-8990--nhân-viên-thực-hiện-và-ptcm-nghiệm-thu) để chạy lại luồng nhân viên và PTCM.

## Hoàn thiện thao tác dự án — 17/12/2026

Công việc mới được backend cấp mã theo dự án; mã cũ giữ nguyên và mã không sửa trên form. Canonical PST và SQL plan giữ quy tắc cấp mã, dữ liệu lịch sử và giới hạn. Đăng nhập dùng phong cách xanh/trung tính hiện hành; thao tác thành công dùng toast, lỗi trường nằm cạnh trường và lỗi cần đối soát giữ tại vùng thao tác. Thu gọn tiêu đề phân công và đặt Start cạnh trạng thái dự án. Không thay quyền/luồng phân công hoặc thêm thực hiện công việc. Cổng kiểm: FE, contract, Go/PG và browser trên dữ liệu tổng hợp; kết quả tiếp nối tại [evidence MAS](../scripts/authdb/evidence/mas.md).

## Hiện trạng

Xem [nguồn theo feature](../docs/README.md#nguồn-theo-feature) để đối chiếu contract, bằng chứng server và giới hạn từng luồng. Không suy ra quyền hoặc dữ liệu server từ prototype.

## Chạy local

Cài Node và pnpm theo [package.json](package.json), giữ lockfile. Trước khi chạy server, chuẩn bị Docker Desktop, Go, Python 3 và [cấu hình Gmail cho localdev](../docs/api/auth-runbook.md#1-chạy-hằng-ngày). Chế độ demo chỉ cần môi trường frontend.

```bash
# Từ thư mục web/
pnpm install --frozen-lockfile
pnpm dev                 # FE + Go auth local; Docker Desktop cần chạy
pnpm dev:demo            # chỉ prototype, không cần Go/Docker/DB
pnpm typecheck
pnpm lint                # ESLint, không --fix; cảnh báo cũng làm cổng thất bại
pnpm format:check        # Prettier chỉ kiểm tra, không ghi file
pnpm format              # chủ động ghi lại định dạng; review diff riêng
pnpm test                # tìm mọi src/**/*.test.ts, gồm model, adapter và trạng thái
pnpm build
pnpm check:harness       # test harness → kiểm kê nguồn
pnpm check:app           # lint → format:check → typecheck → test frontend → build
pnpm check               # check:harness → check:app
node ../scripts/check-harness.mjs
node ../scripts/check-harness.mjs --staged # chỉ lúc chuẩn bị bàn giao Git
```

Có thể chạy riêng test: `node --experimental-strip-types --test src/demo/workspace.test.ts`; test harness từ root: `node --test scripts/check-harness.test.mjs`. Pattern test được quote để Node 24 tìm đệ quy, không phụ thuộc shell mở rộng glob một cấp; thêm test `.test.ts` dưới `src/` không phải sửa danh sách lệnh. Test Git dùng repo tạm riêng, tự dọn sau chạy, không đụng index/config/commit repo thật. Không truyền một file TS riêng cho tsc thay tsconfig project. Chưa có React/E2E tự động; không ghi đã chạy các cổng chưa tồn tại. Các check không gọi DB/API; build ghi `dist/` bị ignore, không tự sửa mã nguồn. Lệnh cài đặt cần registry/cache và quyền phù hợp; lỗi môi trường không phải test pass.

### Chạy FE auth thật — DATN-19 / AUTH-T18

Cổng local mặc định của DATN là **5174** cho cả demo và server; host `127.0.0.1`, giữ `strictPort`. `pnpm dev`, `pnpm dev:demo` và chạy Vite trực tiếp đều dùng cấu hình này. Cổng 5173 dành cho dự án khác; không tự nhảy cổng hoặc dừng tiến trình khác. `.env.example` dùng cùng `APP_ORIGIN=http://127.0.0.1:5174`; nếu đang chạy backend bằng cấu hình riêng, cập nhật biến môi trường rồi khởi động lại, không sao chép URL DB test sang DB thật.

- `VITE_AUTH_MODE=demo` hoặc không khai báo: giữ prototype hiện có. `VITE_AUTH_MODE=server`: dùng principal máy chủ; giá trị khác báo lỗi cấu hình. Đây là cấu hình lúc Vite chạy/build, không nút hay query đổi quyền. Không tự fallback demo khi API lỗi.
- `TASKASSIGN_API_TARGET` là địa chỉ backend **chỉ cho Vite dev proxy**, mặc định `http://127.0.0.1:8080`. Không chứa credential. `/api` giữ nguyên path/Origin; backend phải cấu hình `APP_ORIGIN` đúng scheme/host/port FE. Không mở CORS hoặc giả Origin. Production chưa triển khai proxy/Go embed; phải phục vụ API cùng origin trước vận hành.
- Chế độ server không khởi tạo `useDemoWorkspace`, không tra principal vào employee fixture và không có bộ chọn danh tính. HR thường tới `/organization/departments`; phiên thường khác tới `/profile`. Menu mở theo quyền server và tài nguyên: Admin quản lý tài khoản, HR quản lý hồ sơ/tổ chức, Giám đốc quản lý kỹ năng; PM/PTCM là trách nhiệm của từng dự án. Admin-only đọc danh mục tổ chức nhưng không sửa. URL chưa nối báo rõ giới hạn, không mở dữ liệu mẫu. Phiên buộc đổi tới `/change-password` với form current/new/xác nhận; đổi thành công về login, không tự đăng nhập.

Sau khi [chuẩn bị môi trường](#chạy-local), chạy từ `web/`:

```sh
pnpm dev
```

Mở FE `http://127.0.0.1:5174/`; Swagger nằm ngay backend `http://127.0.0.1:8080/docs/` (đường `/docs` tự chuyển về `/docs/`). Không cần khởi động server Swagger riêng. [Runner local](../scripts/dev.py) kiểm hai cổng, khởi động/xác minh PostgreSQL local bằng guard có sẵn, build [Go localdev](../cmd/localdev/main.go), chờ health backend rồi mở Vite ở mode server. Cấu hình được runner đặt cố định: backend8080, hai Origin cố định `http://127.0.0.1:5174` (FE) và `http://127.0.0.1:8080` (Swagger). Không cần chạy terminal backend riêng, không `go test`, không tự dừng sau20phút. Một tiến trình lỗi thì tiến trình còn lại cũng được dừng; cổng bị chiếm thì báo lỗi, không tự kill hoặc nhảy cổng.

Ctrl+C dừng cả FE/BE và dọn **DB ngẫu nhiên `auth_dev_*` vừa tạo của đúng lượt chạy**, không DROP/FORCE DB có sẵn, không reset DB gốc. Đây là dữ liệu local giả theo lượt chạy, **chưa persistence cho môi trường dev lâu dài**: khởi động lại tạo dữ liệu ban đầu; mất điện/kill9 có thể để lại DB cần đối soát, không tự quét/xóa. Container/volume local được giữ. Không đọc `.env` thật hoặc `DATABASE_URL`, không dùng Neon; guard xác minh Docker/PG18/owner/system-ID trước DDL. Nâng đến schema head hiện hành trên DB mới và tạo bảy tài khoản tổng hợp cùng danh mục kỹ năng mẫu. Nghiệp vụ tạo tài khoản trên UI dùng API và cấu hình Gmail backend.

Xem [tài khoản, quyền và dự án mẫu](../docs/api/demo-accounts.md). Mật khẩu đã đổi chỉ tồn tại trong DB của lượt chạy. Thao tác cấp tài khoản trên server local có thể gửi email thật.

Chỉ xem prototype, không cần backend/Docker:

```sh
pnpm dev:demo
```

Hai lệnh dùng cùng5174 nên chạy từng chế độ một. Không cần `VITE_AUTH_MODE=server` trước `pnpm dev` nữa. Chạy Vite trực tiếp vẫn dùng `VITE_AUTH_MODE` khi cần kiểm adapter riêng. `TASKASSIGN_API_TARGET` chỉ dành cấu hình Vite riêng; runner một lệnh không nhận target khác để tránh chuyển credential tới backend khác.

**Harness kiểm thử vẫn riêng:** `TestFrontendDemoServer`/`TestSwaggerDemoServer` giữ giới hạn20phút và cleanup, không phải backend của `pnpm dev`. Harness cũ vẫn dùng backend18080, không phải ứng dụng local; nếu kiểm FE với harness thì dừng localdev và trỏ `TASKASSIGN_API_TARGET=http://127.0.0.1:18080` khi chạy Vite riêng. Xem [runbook Swagger](../docs/api/README.md#demo-trên-db-test-riêng) cho các ca kiểm tạm.

Luồng tự kiểm:

1. Mở FE khi chưa đăng nhập → login. Sai mật khẩu → lỗi chung, đúng → đích theo quyền với danh tính server.
2. Reload → khôi phục bằng `me`; mở màn được phép và kiểm dữ liệu server. Luồng dự án theo [kịch bản PST](../docs/api/auth-runbook.md#12-datn-70--pst-t08--demo-thiết-lập-dự-án-ngày-10122026).
3. Logout → lấy CSRF rồi POST body rỗng → về login; Back/reload không khôi phục phiên cũ.
4. Đăng nhập tài khoản limited → form đổi mật khẩu; reload/URL dự án vẫn giữ cổng này. Nhập current/new/xác nhận, đổi thành công → login lại bằng mật khẩu mới; không tự login. Logout vẫn hoạt động.
5. Lỗi dịch vụ/kết nối vẫn hiện rõ, không tự fallback demo hoặc báo logout thành công. Kiểm riêng lỗi backend bằng harness; Ctrl+C của lệnh dev sẽ dừng cả FE và BE theo thiết kế.

Adapter chỉ giữ credential trong thời gian request, CSRF trong bộ nhớ phiên, cookie do browser quản lý. Không localStorage/sessionStorage/URL chứa token hoặc mật khẩu; không log response thô. Timeout HTTP 15 giây không khẳng định mutation chưa commit: kiểm lại bằng GET, không tự gửi lại POST. `Retry-After` dạng giây được giữ qua kiểm tra phiên 401; đọc `me` khi focus/pageshow/Back để cập nhật hiện hành, không có refresh/gia hạn phiên.

### Convention và cấu hình công cụ

- Quy ước ngắn nằm tại [AGENTS.md](AGENTS.md); không tạo thêm bản sao nghiệp vụ hoặc một bộ convention khác theo từng màn.
- [ESLint flat config](eslint.config.mjs): ESLint recommended + typescript-eslint recommended cho TS/TSX, hai quy tắc Hooks `rules-of-hooks`/`exhaustive-deps` cho nguồn React. Không bật toàn bộ chẩn đoán React Compiler trong đợt nền công cụ; chưa có typed lint nên typecheck vẫn là cổng riêng. Không đồng nghĩa lint kiểm chứng quyền/nghiệp vụ hoặc kiến trúc feature.
- [Prettier config](.prettierrc.json): hai dấu cách mặc định, nháy kép, không chấm phẩy, trailing comma và độ rộng mục tiêu 100. Không thêm plugin sắp xếp class/import. [Phạm vi bỏ qua](.prettierignore): Markdown giữ định dạng tài liệu hiện hành, lockfile do pnpm quản lý, dependency/build bị loại; source/test TS/TSX, CSS, HTML và config được kiểm tra. ESLint-config-prettier tách trách nhiệm lint khỏi định dạng.
- `pnpm check` chỉ đọc source; không thay bằng `lint --fix` hoặc `format`. Định dạng lần đầu có thể tạo diff nhiều file nhưng phải review riêng với sửa logic. Không tự stage hoặc chạy formatter cả repo/backend/export.

### Kiểm UI trên Chrome và desktop

Kiểm web dùng [Playwright CLI và smoke E2E](#playwright-cli-và-smoke-e2e); native/Accessibility dùng [agent-desktop](../docs/ai/ui-testing.md). Dựng backend/DB và chạy cổng kiểm theo phạm vi feature hiện hành.

### Ranh giới module hiện hành

- `src/models/workspace.ts` giữ type frontend dùng chung, `workspace-labels.ts` giữ nhãn hiển thị; không phải DTO/schema và không import fixture/UI.
- `src/demo/fixtures.ts` giữ dữ liệu khởi tạo; `identity.ts` tra danh tính/quyền demo; `projects.ts`, `task-structure.ts`, `execution.ts`, `assignment.ts` giữ logic theo trách nhiệm. Các module effort/corrections/personnel tiếp tục giữ miền của mình. Không có barrel model.ts; bên dùng import đúng chủ sở hữu.
- Điểm, thứ tự gợi ý, background load và danh mục mẫu vẫn chỉ là demo; việc tách file không công nhận công thức mới hoặc biến fixture thành nguồn server.
- `App.tsx` chọn mode và lazy-load `app/DemoApp.tsx`; `features/session/ServerSession.tsx` điều phối phiên server qua `auth-api.ts`/`auth-session.ts`, không import dữ liệu demo. `app/DemoApp.tsx` chặn workspace trước phiên demo hợp lệ, điều phối danh tính, điều hướng và dialog; `demo/session.ts` kiểm tra trạng thái tài khoản/hồ sơ/quyền và đích nội bộ, không xử lý mật khẩu/token. `NavigationGuard` nhận trạng thái nháp từ workspace và trì hoãn mở thông báo/logout/đổi danh tính/hết phiên demo khi có nháp; chưa chặn toàn bộ router/back/reload.  `src/app/AppShell.tsx` trình bày shell, `WorkspaceRoutes.tsx` nối route với feature, `navigation.ts` suy dữ liệu điều hướng/nhãn demo từ nguồn hiện hành. Đổi danh tính giữ state nhưng remount feature theo key như trước, không tự cấp quyền hoặc reset dữ liệu.
- `useDemoWorkspace` nối React với `demo/workspace-state.ts` và `demo/workspace-actions.ts`: reducer thuần giữ projects/tasks/groups/events/work/profileState/organization/skillCatalog/employeeSkills/employeeCvs/accounts/comments/notifications/notice; biên thao tác chạy validation/hàm demo trước dispatch, thời điểm/ID phát sinh ngoài reducer. Kết quả nộp/nghiệm thu ghi tasks + work trong cùng action; hồ sơ + quyết định và official skill + quyết định ghi cùng action; đổi nhóm rồi task vẫn hợp nhất trên state mới nhất. Không Redux/API/persistence; callback vẫn dùng snapshot render, chưa là cơ chế chống cạnh tranh backend.
- `demo/profiles.ts` giữ tạo/gửi/xử lý hồ sơ và projection `professionalPeople`, nhận danh mục tổ chức hiện hành để không hiển thị tên vị trí cũ từ fixture. `components/people-directory.tsx` chia sẻ tên/vị trí nghề nghiệp, không giữ bản sao state hoặc cấp quyền. Phone/address/email và ID hành chính không nằm trong Person/tra cứu/ứng viên. Cấp bậc suy tên từ jobLevelId nullable, không suy mức kỹ năng. Projection duyệt toàn bộ hồ sơ hiện hành để có người mới; hoạt động kết hợp trạng thái hồ sơ và tài khoản, fixture chỉ giữ nền ban đầu và background load mẫu. Vai trò/trạng thái lấy từ accounts; IdentityProvider chia sẻ snapshot quyền riêng, không ghép role vào Person. HR vô hiệu hóa hồ sơ khác Admin khóa tài khoản; mở khóa không khôi phục hồ sơ inactive. Chưa có tái kích hoạt hồ sơ.
- `models/organization.ts` và `demo/organization.ts` giữ danh mục phòng ban/vị trí/cấp bậc cùng kiểm tra CRUD/HR/tham chiếu. EmployeeProfile dùng departmentId/jobLevelId nullable, positionId bắt buộc; danh mục không tự cấp role/trách nhiệm hoặc thay kỹ năng/cấp bậc. State danh mục dùng chung, reset khôi phục cùng hồ sơ; HR gán tổ chức/cập nhật hồ sơ trực tiếp tại đợt hồ sơ nhân sự riêng.
- `models/skill-catalog.ts` và `demo/skill-catalog.ts` giữ nhóm/kỹ năng trong state workspace; context `components/skill-catalog.tsx` chỉ chia sẻ nguồn hiện hành/tên hiển thị. Requirement.skill và khóa Person.skills là ID ổn định; bốn ID mẫu giữ chuỗi cũ để bảo toàn tham chiếu, mục mới dùng ID sinh tại biên thao tác. UI task/tra cứu/đối chiếu phân công lấy tên từ catalog hiện hành; logic đối chiếu mức và thứ tự gợi ý mẫu vẫn dùng ID. Tham chiếu danh mục kiểm tra official hiện hành, task và yêu cầu kỹ năng mọi trạng thái/căn cứ; CV/run snapshot chưa dựng, cần mở rộng khi triển khai. Không coi sửa tên là công nhận năng lực.
- `models/employee-skills.ts` / `demo/employee-skills.ts` giữ official và đề nghị MANUAL trong employeeSkills; fixture chỉ khởi tạo mức ban đầu, không bịa người/ngày phê duyệt cũ hoặc số năm chưa biết. App/adapter/giao lại truyền state này vào professionalPeople; Person chỉ nhận ID→mức chính thức, không giải trình/pending/căn cứ. Default fixture của helper chỉ giữ tương thích test cũ; luồng app dùng state hiện hành. Feature skills gồm form/căn cứ/chi tiết/chính chủ/hàng chờ/decision dialog; không Context hoặc tầng API mới. Căn cứ dùng projection riêng của lượt giao và lần nộp mới nhất đúng người, chụp nội dung cho UI trong phiên, không thêm snapshot vào schema. Không kéo theo logSnapshot/nhật ký hoặc kết quả người nhận sau; xem căn cứ không cấp quyền project. Request.version và before đối chiếu ở helper; vẫn chưa là khóa/transaction server. CV/NO_CHANGE từ CV, upload và audit bền vững chưa triển khai.
- `models/employee-cvs.ts` / `demo/employee-cvs.ts` giữ metadata phiên bản CV, tác giả bổ sung, lựa chọn hiện tại và trạng thái trích xuất demo trong employeeCvs. Feature `cvs/` dùng chung giữa tab CV cá nhân và tab CV nhân sự của HR; không đưa CV vào Person/tra cứu/ứng viên. Chỉ chính chủ xác nhận bản hiện tại; HR bổ sung không thay lựa chọn. Chọn tệp chỉ lấy name/type/size, không giữ File/binary/storage key; kiểm tra đuôi/MIME/dung lượng là sơ bộ. Chưa upload/download/cloud hoặc xác minh nội dung PDF/DOCX; trạng thái có điều khiển prototype riêng, không parser/AI hoặc kỹ năng CV. Reset khôi phục metadata mẫu; CV không làm đổi employeeSkills.
- `personal-work` dùng `work-logs/WorkLogPanel`; lịch sử/hiệu chỉnh cùng nằm trong work-logs, không import ngược personal-work. Các component dùng chung không import màn hình feature.
- `ProjectWorkspace` điều phối bộ lọc/lựa chọn/tab/nháp/focus; `ProjectTaskToolbar`, `ProjectTaskTable`, `ProjectTaskSidebar` trình bày vùng tương ứng qua props/callback, không giữ bản sao dữ liệu dự án. `AssignmentWorkspace` điều phối lựa chọn, nhánh và xác nhận; `AssignmentTaskList`, `AssignmentCandidateTable`, `AssignmentDraftPanel` tách việc đã chọn/so sánh/nháp. Chỉ trạng thái đóng/mở vùng nháp nằm cục bộ tại panel; draft thật vẫn thuộc workspace dự án. Giữ các vùng trong feature hiện hành, không thêm Context/barrel hoặc tầng dữ liệu mới.
- ESLint chặn ba cạnh import bằng đường dẫn trực tiếp/alias đang dùng: models → demo/UI, demo → feature/component, work-logs → personal-work. Đây là guard hẹp, không phải trình phân tích vòng phụ thuộc toàn bộ hoặc lệnh cấm mọi import giữa feature; dự án vẫn điều phối workspace phân công.

`--staged` phát hiện nguồn chưa được theo dõi và nội dung làm việc mới hơn staging. Chế độ thường không ép stage mỗi lần sửa; cả hai chế độ đều không tự git add/commit. Staging chỉ chuẩn bị snapshot, chưa có nghĩa clone nhận được thay đổi. Tạo commit cần người dùng yêu cầu riêng; không đưa `node_modules`, `dist`, bí mật hoặc tài liệu ngoài phạm vi vào snapshot.

- `models/notification.ts` và `demo/notifications.ts` gom sự kiện thành công trong reducer, tạo ID/thời điểm từ bản ghi miền hiện có. Thông báo chung giữ trạng thái đọc riêng mỗi bản ghi; thông báo effort dùng adapter từ nguồn work.notifications, không sao chép readAt. Mở mục tiêu kiểm tra lại identity và quyền tài nguyên; query chỉ chọn mục ban đầu, không cấp quyền. Không API, outbox, polling hoặc email.

## Chuẩn thiết kế đã duyệt

- Notion-inspired ở cách tổ chức workspace/bảng/side peek; không sao chép branding, thêm tính năng hay biến thành dashboard nhiều KPI.
- Token màu/typography nguồn duy nhất là [src/index.css](src/index.css): nền trung tính, điểm nhấn xanh trên các màn server đã duyệt 10/12; prototype cũ giữ bảng màu của nó; không nhân bản hex sang từng màn hình. Inter có fallback hệ thống, chưa tải font ngoài.
- Thang chữ đã duyệt 24/10: nhãn/tiêu đề bảng/tab đang chọn 14px/600, tiêu đề khu vực 16–18px/600; tên dữ liệu medium, ô nhập 14px/400, mô tả phụ giữ nhẹ. Tái dùng field-label/section-title/table-heading/tab thay vì làm đậm toàn trang; reset font thuộc base để không ghi đè style control.
- Shell ổn định, breadcrumb/title/tabs rõ; bảng đủ mật độ để làm việc, tìm/lọc gần dữ liệu. Chi tiết task mở bên cạnh, không che toàn bộ workspace.
- Phân công: việc đã chọn → ứng viên so sánh → bản nháp/tải dự kiến. Không tự chọn Top-1; thao tác nháp khác xác nhận. Thủ công không giả điểm/hạng.
- Tái dùng Button/Dialog trong `src/components/ui/`, pattern tại `shared.tsx`; đây là primitives tùy biến theo shadcn/Radix, không phải mọi màn hình đã dùng bộ shadcn đầy đủ.
- Hành động nhỏ dùng icon có tên truy cập/tooltip; thao tác phá hủy có xác nhận phù hợp. UI tiếng Việt tự nhiên, focus bàn phím rõ, không chỉ phân biệt bằng màu.
- Desktop là ưu tiên; bảng cuộn trong vùng riêng, không tràn ngang cả trang. Kiểm tra màn hình bị đổi ở desktop và một viewport nhỏ phù hợp; không coi một lượt xem là nghiệm thu mọi thiết bị.
- Sidebar mở rộng theo quyền và màn hình thực dựng. Cấu trúc/phân công/nghiệm thu nằm trong dự án; không tự thêm báo cáo/cài đặt/KPI/roster từ ảnh tham khảo.

## Vòng làm việc — harness tối thiểu

1. Đọc [mục lục nguồn](../docs/README.md), chọn workflow/contract đúng miền; không đọc lại mọi baseline/research mỗi lượt.
2. Dùng ticket hoặc brief sẵn có để xác định mục tiêu, nguồn, giới hạn và tiêu chí đạt. Với sửa nhỏ, ghi trong trao đổi là đủ. Hỏi trước nếu còn quyết định ảnh hưởng phạm vi hoặc nghiệp vụ.
3. Implement trong phạm vi, giữ demo adapter tách khỏi UI. Quyền demo chỉ phục vụ trải nghiệm, không chứng minh quyền server.
4. Chạy check theo bảng; review diff và kiểm tra không lan sang backend/DB/export. Không sửa test/tiêu chí chỉ để có màu xanh.
5. Bàn giao kết quả, giới hạn và điểm bị chặn theo [workflow chung](../docs/ai/workflow.md). Cập nhật hướng dẫn khi cách dùng hoặc quy ước thay đổi. Không cần thêm nhật ký cho từng lần sửa.

Từ root, `make verify-web` chạy `verify-repo` (có `git diff --check`) rồi gọi `pnpm check:app` trong `web/`. Chạy trực tiếp trong `web/` theo bảng dưới đây.

| Loại thay đổi | Cổng cần thực hiện |
|---|---|
| Chỉ tài liệu | `make verify-repo` từ root, rà nội dung và liên kết |
| Copy/icon/layout | Lint + format:check + typecheck + build; xem vùng bị đổi và luồng chính nếu ảnh hưởng tương tác |
| Công cụ/convention FE | `pnpm check`, kiểm tra config có hiệu lực bằng ca lỗi có chủ đích không ghi source; review thay đổi cơ học riêng với sửa logic |
| Form/validation | `pnpm check` + thử nhập đúng/lỗi quan trọng/hủy; test logic nếu có hàm độc lập |
| Quyền/trạng thái/draft | `pnpm check` + test bất biến bị đổi + một hành trình UI chính/ca bị từ chối có liên quan |
| API/auth/upload/backend | Đóng contract còn mở, đọc security/API; lập phạm vi riêng và check tích hợp/bảo mật, không dùng demo làm chứng cứ |

<a id="mẫu-đợt--dùng-tại-brief-của-feature"></a>
### Mẫu tùy chọn khi cần viết brief

```text
Đợt / trạng thái:
Mục tiêu và phần không làm:
Nguồn: file + mục/ID contract liên quan; quyết định còn mở:
Phạm vi file dự kiến:
Tiêu chí đạt: người dùng nhìn thấy/làm được gì:
Kết quả: đã code; check thực chạy/kết quả; chưa kiểm tra/bị chặn:
Bàn giao: rủi ro còn lại; bước kế tiếp được giao/chờ duyệt:
```

Không tạo file kế hoạch mới khi một mục ngắn đủ dùng. Hướng dẫn sử dụng ở README, thiết kế tại proposal/brief; kết quả kiểm chi tiết ghi một lần ở evidence. [Lịch sử frontend](HISTORY.md) giữ các đợt đã bàn giao, không tiếp tục chép toàn nhật ký vào README.


## Sổ công việc

<a id="datn-8990--tex-t0708--thực-hiện-và-nghiệm-thu"></a>
- [DATN-89/90 — thực hiện và nghiệm thu](HISTORY.md#datn-8990--tex-t0708--thực-hiện-và-nghiệm-thu)
- [DATN-81 — tra cứu và phân công thủ công](HISTORY.md#datn-81--tra-cứu-và-phân-công-thủ-công)

Brief và kết quả các đợt đã bàn giao nằm tại [lịch sử frontend](HISTORY.md). Tra theo ticket hoặc ngày; hướng dẫn sử dụng hiện hành nằm ở các mục phía trên.

<details>
<summary>Liên kết tương thích tới các mục cũ</summary>

<a id="brief-datn-70--pst-t08--kiểm-xuyên-luồng-và-demo-1012"></a>
- [Brief DATN-70 / PST-T08 — Kiểm xuyên luồng và demo 10/12](HISTORY.md#brief-datn-70--pst-t08--kiểm-xuyên-luồng-và-demo-1012)
<a id="brief-pst--thiết-lập-dự-án-và-đặc-tả-công-việc-1012"></a>
- [Brief PST — thiết lập dự án và đặc tả công việc 10/12](HISTORY.md#brief-pst--thiết-lập-dự-án-và-đặc-tả-công-việc-1012)
<a id="datn-6869--ui-dự-án-và-cấu-trúc-server"></a>
- [DATN-68/69 — UI dự án và cấu trúc server](HISTORY.md#datn-6869--ui-dự-án-và-cấu-trúc-server)
<a id="brief-datn-61--msk-t12--bàn-giao-demo-kỹ-năng-0312"></a>
- [Brief DATN-61 / MSK-T12 — Bàn giao demo kỹ năng 03/12](HISTORY.md#brief-datn-61--msk-t12--bàn-giao-demo-kỹ-năng-0312)
<a id="brief-datn-60--msk-t11--thông-báo-kỹ-năng"></a>
- [Brief DATN-60 / MSK-T11 — Thông báo kỹ năng](HISTORY.md#brief-datn-60--msk-t11--thông-báo-kỹ-năng)
<a id="brief-datn-58--msk-t09--năng-lực-và-đề-nghị-kỹ-năng-cá-nhân"></a>
- [Brief DATN-58 / MSK-T09 — Năng lực và đề nghị kỹ năng cá nhân](HISTORY.md#brief-datn-58--msk-t09--năng-lực-và-đề-nghị-kỹ-năng-cá-nhân)
<a id="brief-datn-59--msk-t10--giám-đốc-xét-duyệt-kỹ-năng"></a>
- [Brief DATN-59 / MSK-T10 — Giám đốc xét duyệt kỹ năng](HISTORY.md#brief-datn-59--msk-t10--giám-đốc-xét-duyệt-kỹ-năng)
<a id="phần-dùng-chung-và-cách-kiểm-hai-ticket"></a>
- [Phần dùng chung và cách kiểm hai ticket](HISTORY.md#phần-dùng-chung-và-cách-kiểm-hai-ticket)
<a id="brief-datn-53--msk-t04--ui-danh-mục-kỹ-năng-server"></a>
- [Brief DATN-53 / MSK-T04 — UI danh mục kỹ năng server](HISTORY.md#brief-datn-53--msk-t04--ui-danh-mục-kỹ-năng-server)
<a id="chạy-hằng-ngày-bằng-một-lệnh"></a>
- [Chạy hằng ngày bằng một lệnh](HISTORY.md#chạy-hằng-ngày-bằng-một-lệnh)
<a id="chạy-lại-browser-với-postgresql-test-và-fault-có-kiểm-soát"></a>
- [Chạy lại browser với PostgreSQL test và fault có kiểm soát](HISTORY.md#chạy-lại-browser-với-postgresql-test-và-fault-có-kiểm-soát)
<a id="kết-quả-browser-thực-chạy--28112026"></a>
- [Kết quả browser thực chạy — 28/11/2026](HISTORY.md#kết-quả-browser-thực-chạy--28112026)
<a id="request-bị-hủy-khi-chuyển-màn-hoặc-tải-lại--29112026"></a>
- [Request bị hủy khi chuyển màn hoặc tải lại — 29/11/2026](HISTORY.md#request-bị-hủy-khi-chuyển-màn-hoặc-tải-lại--29112026)
<a id="brief-msk--kỹ-năng-thủ-công-cho-0312"></a>
- [Brief MSK — kỹ năng thủ công cho 03/12](HISTORY.md#brief-msk--kỹ-năng-thủ-công-cho-0312)
<a id="brief-sửa-lỗi-sau-review--27112026"></a>
- [Brief sửa lỗi sau review — 27/11/2026](HISTORY.md#brief-sửa-lỗi-sau-review--27112026)
<a id="đơn-giản-hóa-frontend-hồ-sơ--27112026"></a>
- [Đơn giản hóa frontend hồ sơ — 27/11/2026](HISTORY.md#đơn-giản-hóa-frontend-hồ-sơ--27112026)
<a id="kiểm-trước-bàn-giao-github--27112026"></a>
- [Kiểm trước bàn giao GitHub — 27/11/2026](HISTORY.md#kiểm-trước-bàn-giao-github--27112026)
<a id="brief-datn-48--pca-t12--ui-hr-hồ-sơ-hành-chính"></a>
- [Brief DATN-48 / PCA-T12 — UI HR hồ sơ hành chính](HISTORY.md#brief-datn-48--pca-t12--ui-hr-hồ-sơ-hành-chính)
<a id="nguồn-triển-khai-và-kiểm-thực"></a>
- [Nguồn triển khai và kiểm thực](HISTORY.md#nguồn-triển-khai-và-kiểm-thực)
<a id="datn-46--pca-t10--kiểm-xuyên-f1f3"></a>
- [DATN-46 / PCA-T10 — kiểm xuyên F1–F3](HISTORY.md#datn-46--pca-t10--kiểm-xuyên-f1f3)
<a id="datn-45--pca-t09--khung-thông-báo-server"></a>
- [DATN-45 / PCA-T09 — khung thông báo server](HISTORY.md#datn-45--pca-t09--khung-thông-báo-server)
<a id="nguồn-và-cách-chạy-lại-datn-45"></a>
- [Nguồn và cách chạy lại DATN-45](HISTORY.md#nguồn-và-cách-chạy-lại-datn-45)
<a id="bằng-chứng-thực-chạy-ngày25112026"></a>
- [Bằng chứng thực chạy ngày25/11/2026](HISTORY.md#bằng-chứng-thực-chạy-ngày25112026)
<a id="brief-datn-43--pca-t07--đang-triển-khai"></a>
- [Brief DATN-43 / PCA-T07 — đang triển khai](HISTORY.md#brief-datn-43--pca-t07--đang-triển-khai)
<a id="chạy-lại-browser-datn-43"></a>
- [Chạy lại browser DATN-43](HISTORY.md#chạy-lại-browser-datn-43)
<a id="bằng-chứng-và-giới-hạn-datn-43--24112026"></a>
- [Bằng chứng và giới hạn DATN-43 — 24/11/2026](HISTORY.md#bằng-chứng-và-giới-hạn-datn-43--24112026)
<a id="datn-35--oap-t13--kiểm-xuyên-luồng-và-bàn-giao-demo-đã-kiểm-chờ-bàn-giao-git"></a>
- [DATN-35 / OAP-T13 — kiểm xuyên luồng và bàn giao demo (đã kiểm, chờ bàn giao Git)](HISTORY.md#datn-35--oap-t13--kiểm-xuyên-luồng-và-bàn-giao-demo-đã-kiểm-chờ-bàn-giao-git)
<a id="datn-29--oap-t07--hồ-sơ-chính-chủ-và-đích-sau-login"></a>
- [DATN-29 / OAP-T07 — Hồ sơ chính chủ và đích sau login](HISTORY.md#datn-29--oap-t07--hồ-sơ-chính-chủ-và-đích-sau-login)
<a id="datn-27--oap-t05--ui-danh-mục-server"></a>
- [DATN-27 / OAP-T05 — UI danh mục server](HISTORY.md#datn-27--oap-t05--ui-danh-mục-server)
<a id="kịch-bản-f1--danh-mục-tổ-chức-server"></a>
- [Kịch bản F1 — danh mục tổ chức server](HISTORY.md#kịch-bản-f1--danh-mục-tổ-chức-server)
<a id="datn-21--auth-t20--kiểm-xuyên-luồng-và-runbook-đang-thực-hiện"></a>
- [DATN-21 / AUTH-T20 — kiểm xuyên luồng và runbook (đang thực hiện)](HISTORY.md#datn-21--auth-t20--kiểm-xuyên-luồng-và-runbook-đang-thực-hiện)
<a id="datn-20--auth-t19--đổi-mật-khẩu-lần-đầu-đã-triển-khai-chờ-bàn-giao-git"></a>
- [DATN-20 / AUTH-T19 — đổi mật khẩu lần đầu (đã triển khai, chờ bàn giao Git)](HISTORY.md#datn-20--auth-t19--đổi-mật-khẩu-lần-đầu-đã-triển-khai-chờ-bàn-giao-git)
<a id="swagger-cùng-backend-local--14112026"></a>
- [Swagger cùng backend local — 14/11/2026](HISTORY.md#swagger-cùng-backend-local--14112026)
<a id="datn-19--auth-t18--nối-fe-auth-server--hoàn-tất-phạm-vi-chờ-người-dùng-duyệt"></a>
- [DATN-19 / AUTH-T18 — Nối FE auth server — hoàn tất phạm vi, chờ người dùng duyệt](HISTORY.md#datn-19--auth-t18--nối-fe-auth-server--hoàn-tất-phạm-vi-chờ-người-dùng-duyệt)
<a id="sửa-các-điểm-sau-review-fe--29102026--hoàn-tất-phạm-vi"></a>
- [Sửa các điểm sau review FE — 29/10/2026 — hoàn tất phạm vi](HISTORY.md#sửa-các-điểm-sau-review-fe--29102026--hoàn-tất-phạm-vi)
<a id="đăng-nhập-và-phiên-mô-phỏng--29102026--đã-duyệt-lưu-commit-ecb7e6f"></a>
- [Đăng nhập và phiên mô phỏng — 29/10/2026 — đã duyệt, lưu commit ecb7e6f](HISTORY.md#đăng-nhập-và-phiên-mô-phỏng--29102026--đã-duyệt-lưu-commit-ecb7e6f)
<a id="review-và-bàn-giao-git-thông-báo--29102026"></a>
- [Review và bàn giao Git thông báo — 29/10/2026](HISTORY.md#review-và-bàn-giao-git-thông-báo--29102026)
<a id="thu-gọn-khung-thông-báo--29102026--đã-triển-khai-chờ-duyệt"></a>
- [Thu gọn khung thông báo — 29/10/2026 — đã triển khai, chờ duyệt](HISTORY.md#thu-gọn-khung-thông-báo--29102026--đã-triển-khai-chờ-duyệt)
<a id="thông-báo-dùng-chung--29102026--đã-triển-khai-chờ-người-dùng-duyệt"></a>
- [Thông báo dùng chung — 29/10/2026 — đã triển khai, chờ người dùng duyệt](HISTORY.md#thông-báo-dùng-chung--29102026--đã-triển-khai-chờ-người-dùng-duyệt)
<a id="bàn-giao-git-đợt-cộng-tác-task--29102026"></a>
- [Bàn giao Git đợt cộng tác task — 29/10/2026](HISTORY.md#bàn-giao-git-đợt-cộng-tác-task--29102026)
<a id="ghi-nhận-ux-chi-tiết-task--29102026--hoãn-tới-đợt-hoàn-thiện-fe"></a>
- [Ghi nhận UX chi tiết task — 29/10/2026 — hoãn tới đợt hoàn thiện FE](HISTORY.md#ghi-nhận-ux-chi-tiết-task--29102026--hoãn-tới-đợt-hoàn-thiện-fe)
<a id="thay-pm-hạn-task-và-trao-đổi--28102026--đã-triển-khai-chờ-kiểm-tra-ui"></a>
- [Thay PM, hạn task và trao đổi — 28/10/2026 — đã triển khai, chờ kiểm tra UI](HISTORY.md#thay-pm-hạn-task-và-trao-đổi--28102026--đã-triển-khai-chờ-kiểm-tra-ui)
<a id="bàn-giao-git-quản-trị-tài-khoản--28102026"></a>
- [Bàn giao Git quản trị tài khoản — 28/10/2026](HISTORY.md#bàn-giao-git-quản-trị-tài-khoản--28102026)
<a id="review-quản-trị-tài-khoản-và-chốt-tên-đăng-nhập--28102026--hoàn-tất-trong-phạm-vi-demo"></a>
- [Review quản trị tài khoản và chốt tên đăng nhập — 28/10/2026 — hoàn tất trong phạm vi demo](HISTORY.md#review-quản-trị-tài-khoản-và-chốt-tên-đăng-nhập--28102026--hoàn-tất-trong-phạm-vi-demo)
<a id="tự-cấp-mã-và-làm-rõ-quyền-tài-khoản--28102026--đã-triển-khai-chờ-duyệt-ui"></a>
- [Tự cấp mã và làm rõ quyền tài khoản — 28/10/2026 — đã triển khai, chờ duyệt UI](HISTORY.md#tự-cấp-mã-và-làm-rõ-quyền-tài-khoản--28102026--đã-triển-khai-chờ-duyệt-ui)
<a id="quản-trị-tài-khoản--28102026--đã-triển-khai-chờ-duyệt-ui"></a>
- [Quản trị tài khoản — 28/10/2026 — đã triển khai, chờ duyệt UI](HISTORY.md#quản-trị-tài-khoản--28102026--đã-triển-khai-chờ-duyệt-ui)
<a id="bàn-giao-git-đợt-cv--28102026"></a>
- [Bàn giao Git đợt CV — 28/10/2026](HISTORY.md#bàn-giao-git-đợt-cv--28102026)
<a id="review-cv-cá-nhânhr--28102026--hoàn-tất-trong-phạm-vi-mvp"></a>
- [Review CV cá nhân/HR — 28/10/2026 — hoàn tất trong phạm vi MVP](HISTORY.md#review-cv-cá-nhânhr--28102026--hoàn-tất-trong-phạm-vi-mvp)
<a id="cv-cá-nhân-và-cv-nhân-sự--28102026--đã-triển-khai-chờ-duyệt-ui"></a>
- [CV cá nhân và CV nhân sự — 28/10/2026 — đã triển khai, chờ duyệt UI](HISTORY.md#cv-cá-nhân-và-cv-nhân-sự--28102026--đã-triển-khai-chờ-duyệt-ui)
<a id="bàn-giao-git-luồng-kỹ-năng--28102026"></a>
- [Bàn giao Git luồng kỹ năng — 28/10/2026](HISTORY.md#bàn-giao-git-luồng-kỹ-năng--28102026)
<a id="review-đồng-bộ-luồng-kỹ-năng--27102026--hoàn-tất-rà-soát-phạm-vi"></a>
- [Review đồng bộ luồng kỹ năng — 27/10/2026 — hoàn tất rà soát phạm vi](HISTORY.md#review-đồng-bộ-luồng-kỹ-năng--27102026--hoàn-tất-rà-soát-phạm-vi)
<a id="hoàn-thiện-căn-cứ-xét-duyệt-kỹ-năng--27102026--đã-kiểm-tra-chờ-duyệt-ui"></a>
- [Hoàn thiện căn cứ xét duyệt kỹ năng — 27/10/2026 — đã kiểm tra, chờ duyệt UI](HISTORY.md#hoàn-thiện-căn-cứ-xét-duyệt-kỹ-năng--27102026--đã-kiểm-tra-chờ-duyệt-ui)
<a id="kỹ-năng-cá-nhân-và-xét-duyệt-thủ-công--27102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Kỹ năng cá nhân và xét duyệt thủ công — 27/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#kỹ-năng-cá-nhân-và-xét-duyệt-thủ-công--27102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="cân-bố-cục-danh-mục-kỹ-năng--27102026--đã-duyệt-ui"></a>
- [Cân bố cục danh mục kỹ năng — 27/10/2026 — đã duyệt UI](HISTORY.md#cân-bố-cục-danh-mục-kỹ-năng--27102026--đã-duyệt-ui)
<a id="danh-mục-kỹ-năng--27102026--đã-duyệt-ui-bàn-giao-git"></a>
- [Danh mục kỹ năng — 27/10/2026 — đã duyệt UI, bàn giao Git](HISTORY.md#danh-mục-kỹ-năng--27102026--đã-duyệt-ui-bàn-giao-git)
<a id="vô-hiệu-hóa-hồ-sơ-hr--27102026--đã-duyệt-ui-bàn-giao-git"></a>
- [Vô hiệu hóa hồ sơ HR — 27/10/2026 — đã duyệt UI, bàn giao Git](HISTORY.md#vô-hiệu-hóa-hồ-sơ-hr--27102026--đã-duyệt-ui-bàn-giao-git)
<a id="rà-đồng-bộ-nghiệp-vụ-và-harness-sau-chốt-cấp-bậc--26102026--hoàn-tất"></a>
- [Rà đồng bộ nghiệp vụ và harness sau chốt cấp bậc — 26/10/2026 — hoàn tất](HISTORY.md#rà-đồng-bộ-nghiệp-vụ-và-harness-sau-chốt-cấp-bậc--26102026--hoàn-tất)
<a id="cấp-bậc-theo-danh-mục-công-ty--26102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Cấp bậc theo danh mục công ty — 26/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#cấp-bậc-theo-danh-mục-công-ty--26102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="hồ-sơ-nhân-sự-hr--26102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Hồ sơ nhân sự HR — 26/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#hồ-sơ-nhân-sự-hr--26102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="phòng-ban-và-vị-trí-công-việc--26102026--hoàn-tất-phạm-vi-ui-được-người-dùng-duyệt"></a>
- [Phòng ban và vị trí công việc — 26/10/2026 — hoàn tất phạm vi, UI được người dùng duyệt](HISTORY.md#phòng-ban-và-vị-trí-công-việc--26102026--hoàn-tất-phạm-vi-ui-được-người-dùng-duyệt)
<a id="đóng-gói-hồ-sơ-cá-nhân-và-hr-duyệt-cập-nhật--26102026"></a>
- [Đóng gói hồ sơ cá nhân và HR duyệt cập nhật — 26/10/2026](HISTORY.md#đóng-gói-hồ-sơ-cá-nhân-và-hr-duyệt-cập-nhật--26102026)
<a id="làm-gọn-hồ-sơ-cá-nhân--26102026--hoàn-tất-chờ-duyệt-ui"></a>
- [Làm gọn hồ sơ cá nhân — 26/10/2026 — hoàn tất, chờ duyệt UI](HISTORY.md#làm-gọn-hồ-sơ-cá-nhân--26102026--hoàn-tất-chờ-duyệt-ui)
<a id="hồ-sơ-cá-nhân-và-hr-duyệt-cập-nhật--26102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Hồ sơ cá nhân và HR duyệt cập nhật — 26/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#hồ-sơ-cá-nhân-và-hr-duyệt-cập-nhật--26102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="đổi-người-trước-khi-bắt-đầu--25102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Đổi người trước khi bắt đầu — 25/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#đổi-người-trước-khi-bắt-đầu--25102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="đóng-gói-vòng-đời-dự-án--25102026"></a>
- [Đóng gói vòng đời dự án — 25/10/2026](HISTORY.md#đóng-gói-vòng-đời-dự-án--25102026)
<a id="bố-cục-quản-lý-dự-án--25102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Bố cục quản lý dự án — 25/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#bố-cục-quản-lý-dự-án--25102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="vòng-đời-dự-án--25102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Vòng đời dự án — 25/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#vòng-đời-dự-án--25102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="đóng-gói-frontend-sau-bốn-đợt-refactor--25102026--hoàn-tất-kiểm-tra-snapshot"></a>
- [Đóng gói frontend sau bốn đợt refactor — 25/10/2026 — hoàn tất kiểm tra snapshot](HISTORY.md#đóng-gói-frontend-sau-bốn-đợt-refactor--25102026--hoàn-tất-kiểm-tra-snapshot)
<a id="đợt-4--component-workspace-theo-trách-nhiệm--25102026--hoàn-tất-phạm-vi"></a>
- [Đợt 4 — component workspace theo trách nhiệm — 25/10/2026 — hoàn tất phạm vi](HISTORY.md#đợt-4--component-workspace-theo-trách-nhiệm--25102026--hoàn-tất-phạm-vi)
<a id="đợt-3--app-shell-và-state-demo--2425102026--hoàn-tất-phạm-vi"></a>
- [Đợt 3 — App, shell và state demo — 24–25/10/2026 — hoàn tất phạm vi](HISTORY.md#đợt-3--app-shell-và-state-demo--2425102026--hoàn-tất-phạm-vi)
<a id="đợt-2--ranh-giới-module-fe--24102026--hoàn-tất-phạm-vi"></a>
- [Đợt 2 — ranh giới module FE — 24/10/2026 — hoàn tất phạm vi](HISTORY.md#đợt-2--ranh-giới-module-fe--24102026--hoàn-tất-phạm-vi)
<a id="đợt-1--convention-và-cổng-chất-lượng-fe--24102026--hoàn-tất-phạm-vi"></a>
- [Đợt 1 — convention và cổng chất lượng FE — 24/10/2026 — hoàn tất phạm vi](HISTORY.md#đợt-1--convention-và-cổng-chất-lượng-fe--24102026--hoàn-tất-phạm-vi)
<a id="sửa-truy-cập-đóng-góp-lịch-sử-sau-review--24102026--hoàn-tất-phạm-vi-chờ-duyệt"></a>
- [Sửa truy cập đóng góp lịch sử sau review — 24/10/2026 — hoàn tất phạm vi, chờ duyệt](HISTORY.md#sửa-truy-cập-đóng-góp-lịch-sử-sau-review--24102026--hoàn-tất-phạm-vi-chờ-duyệt)
<a id="hiệu-chỉnh-nhật-ký-bị-khóa--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Hiệu chỉnh nhật ký bị khóa — 24/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#hiệu-chỉnh-nhật-ký-bị-khóa--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="tra-cứu-nhân-sự-độc-lập--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Tra cứu nhân sự độc lập — 24/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#tra-cứu-nhân-sự-độc-lập--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="đồng-bộ-typography-các-phần-còn-lại--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Đồng bộ typography các phần còn lại — 24/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#đồng-bộ-typography-các-phần-còn-lại--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="đóng-gói-typography--24102026"></a>
- [Đóng gói typography — 24/10/2026](HISTORY.md#đóng-gói-typography--24102026)
<a id="phân-cấp-chữ-màn-phân-công--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Phân cấp chữ màn phân công — 24/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#phân-cấp-chữ-màn-phân-công--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="phân-cấp-chữ-hai-workspace--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Phân cấp chữ hai workspace — 24/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#phân-cấp-chữ-hai-workspace--24102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="đóng-gói-git-cho-bản-demo--22102026"></a>
- [Đóng gói Git cho bản demo — 22/10/2026](HISTORY.md#đóng-gói-git-cho-bản-demo--22102026)
<a id="danh-tính-trình-diễn--22102026--hoàn-tất"></a>
- [Danh tính trình diễn — 22/10/2026 — hoàn tất](HISTORY.md#danh-tính-trình-diễn--22102026--hoàn-tất)
<a id="hoàn-thiện-ux-phân-công--22102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Hoàn thiện UX phân công — 22/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#hoàn-thiện-ux-phân-công--22102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="nghiệm-thu-và-kanban-dự-án--2122102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Nghiệm thu và Kanban dự án — 21–22/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#nghiệm-thu-và-kanban-dự-án--2122102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="bắt-đầu-trước-khi-ghi-nhật-ký--21102026--hoàn-tất-phạm-vi-chờ-duyệt"></a>
- [Bắt đầu trước khi ghi nhật ký — 21/10/2026 — hoàn tất phạm vi, chờ duyệt](HISTORY.md#bắt-đầu-trước-khi-ghi-nhật-ký--21102026--hoàn-tất-phạm-vi-chờ-duyệt)
<a id="nhật-ký-và-nộp-kết-quả-cá-nhân--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Nhật ký và nộp kết quả cá nhân — 21/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#nhật-ký-và-nộp-kết-quả-cá-nhân--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="bố-cục-nền-workspace-và-chi-tiết-task--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Bố cục nền workspace và chi tiết task — 21/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#bố-cục-nền-workspace-và-chi-tiết-task--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="gộp-cột-đang-xử-lý-trên-kanban--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Gộp cột Đang xử lý trên Kanban — 21/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#gộp-cột-đang-xử-lý-trên-kanban--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="kanban-công-việc-cá-nhân--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Kanban công việc cá nhân — 21/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#kanban-công-việc-cá-nhân--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="công-việc-của-tôi-và-thực-hiện-công-việc--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Công việc của tôi và thực hiện công việc — 21/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#công-việc-của-tôi-và-thực-hiện-công-việc--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="sửa-điều-hướng-bản-nháp-và-tạo-nhóm-trước-task--21102026--hoàn-tất"></a>
- [Sửa điều hướng bản nháp và tạo nhóm trước task — 21/10/2026 — hoàn tất](HISTORY.md#sửa-điều-hướng-bản-nháp-và-tạo-nhóm-trước-task--21102026--hoàn-tất)
<a id="khởi-tạo-dự-án-và-thiết-lập-trách-nhiệm--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui"></a>
- [Khởi tạo dự án và thiết lập trách nhiệm — 21/10/2026 — hoàn tất phạm vi, chờ duyệt UI](HISTORY.md#khởi-tạo-dự-án-và-thiết-lập-trách-nhiệm--21102026--hoàn-tất-phạm-vi-chờ-duyệt-ui)
<a id="cấu-trúc-nhóm-và-công-việc--21102026--hoàn-tất-phạm-vi-ui-được-người-dùng-duyệt"></a>
- [Cấu trúc nhóm và công việc — 21/10/2026 — hoàn tất phạm vi, UI được người dùng duyệt](HISTORY.md#cấu-trúc-nhóm-và-công-việc--21102026--hoàn-tất-phạm-vi-ui-được-người-dùng-duyệt)
<a id="pilot-thiết-kế--hoàn-tất-phạm-vi-visual-được-duyệt"></a>
- [Pilot thiết kế — hoàn tất phạm vi, visual được duyệt](HISTORY.md#pilot-thiết-kế--hoàn-tất-phạm-vi-visual-được-duyệt)
<a id="harness-tối-thiểu--20102026"></a>
- [Harness tối thiểu — 20/10/2026](HISTORY.md#harness-tối-thiểu--20102026)
<a id="khép-review-harness--20102026"></a>
- [Khép review harness — 20/10/2026](HISTORY.md#khép-review-harness--20102026)
<a id="luồng-đổi-mật-khẩu-fe--datn-20--auth-t19"></a>
- [Luồng đổi mật khẩu FE — DATN-20 / AUTH-T19](HISTORY.md#luồng-đổi-mật-khẩu-fe--datn-20--auth-t19)
<a id="datn-34--oap-t12--ui-admin-cấp-và-tra-cứu-tài-khoản"></a>
- [DATN-34 / OAP-T12 — UI Admin cấp và tra cứu tài khoản](HISTORY.md#datn-34--oap-t12--ui-admin-cấp-và-tra-cứu-tài-khoản)
<a id="cách-chạy-và-demo-f2"></a>
- [Cách chạy và demo F2](HISTORY.md#cách-chạy-và-demo-f2)
<a id="bằng-chứng-thực-chạy--18112026"></a>
- [Bằng chứng thực chạy — 18/11/2026](HISTORY.md#bằng-chứng-thực-chạy--18112026)
<a id="datn-44--pca-t08--hàng-chờ-và-quyết-định-hồ-sơ-hr"></a>
- [DATN-44 — PCA-T08 — hàng chờ và quyết định hồ sơ HR](HISTORY.md#datn-44--pca-t08--hàng-chờ-và-quyết-định-hồ-sơ-hr)

</details>

## Playwright: CLI và smoke E2E

Công cụ nằm trong devDependencies/lockfile: `@playwright/cli` và `@playwright/test`; không cần cài global. Skill chính thức Microsoft tại [playwright-cli](../.agents/skills/playwright-cli/SKILL.md), được cài bằng `web/node_modules/.bin/playwright-cli install --skills=agents` từ root. Bản CLI hiện cài mặc định layout Claude nếu không chỉ rõ `agents`. CLI dùng bản Playwright riêng do upstream đóng gói; không override để ép chung phiên bản với Test.

Tại `web/`, sau `pnpm install --frozen-lockfile`:

```sh
pnpm exec playwright install chromium
pnpm test:e2e                       # smoke headless, Vite riêng cổng5180 tự mở/dừng
pnpm test:e2e e2e/session.smoke.spec.ts
pnpm test:e2e --grep '375 px'
pnpm test:e2e:report                # mở báo cáo local
```

`e2e/` lưu test tái sử dụng. Smoke hiện kiểm login, required/focus, chuyển hướng phiên401 và375px bằng HTTP giả lập; không đăng nhập thật, không xác nhận Go/PG hoặc luồng lưu nghiệp vụ. E2E chạy riêng với `pnpm check`/CI hiện hành; chọn file hoặc `--grep` theo phần thay đổi. Không tự retry test mutation.

Khám phá bằng CLI trên môi trường local đã chạy theo runbook feature:

```sh
pnpm pw -s=task-check open http://127.0.0.1:5174/login
pnpm pw -s=task-check snapshot
# Dùng ref mới từ snapshot để click/fill, rồi quan sát lại.
pnpm pw -s=task-check close
```

Ưu tiên snapshot có phạm vi, không đổ toàn DOM hoặc ảnh vào context. Mặc định headless/session trong bộ nhớ, không attach Chrome cá nhân. Lưu regression ổn định bằng role/label trong Playwright Test; không lưu ref CLI vào tests. Backend/PG thật phải dùng runner và fixture tổng hợp hiện có; smoke mặc định không khởi tạo DB. Không ghi credentials vào mã/lệnh; test cần auth dùng fixture test được cấp qua môi trường local, không lấy tài khoản production.

Artifacts `test-results/`, `playwright-report/`, `.playwright-cli/` và auth state được Git ignore. Test mặc định giữ trace/screenshot khi fail, không video; artifacts có thể chứa DOM/network/PII nên chỉ dùng dữ liệu tổng hợp, kiểm trước khi chia sẻ và không commit. Tắt trace/screenshot nếu kiểm có bí mật. Không lưu storage state ngoài thư mục auth đã ignore.

Nguồn: [Microsoft CLI](https://github.com/microsoft/playwright-cli), [Playwright Test configuration](https://playwright.dev/docs/test-configuration), [webServer](https://playwright.dev/docs/test-webserver). Không coi cài tool/smoke PASS là toàn bộ E2E sản phẩm đã đạt.

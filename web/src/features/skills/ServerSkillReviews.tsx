import { useEffect, useMemo, useRef, useSyncExternalStore } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import { ReloadIcon, PersonIcon, MixerHorizontalIcon } from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import type { AuthSession } from "../session/auth-session"
import { createSkillRequestsApi, skillStatuses, type SkillRequestQuery } from "./skill-requests-api"
import { createSkillReviewResource } from "./skill-review-resource"
import { parseSkillReviewsLocation, skillReviewId, skillReviewsUrl } from "./skill-reviews-location"
import { ServerSkillReviewDialog } from "./ServerSkillReviewDialog"
import "./server-skills.css"

export function ServerSkillReviews({
  session,
  busy,
  onMutation,
}: {
  session: AuthSession
  busy: boolean
  onMutation?: () => void
}) {
  const location = useLocation()
  const navigate = useNavigate()
  let parsed = parseSkillReviewsLocation(location.search)
  if (location.hash) parsed = null
  const resource = useMemo(
    () => createSkillReviewResource(createSkillRequestsApi(), session),
    [session],
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const returnFocus = useRef<HTMLElement | null>(null)
  const detailLocation = useRef<string | undefined>(undefined)
  let queryKey = ""
  if (parsed) queryKey = skillReviewsUrl(parsed.query).slice("/skill-reviews".length)
  const requestId = parsed?.requestId
  useEffect(() => resource.connect(), [resource])
  useEffect(() => {
    const input = parseSkillReviewsLocation(queryKey)
    if (input && queryKey && !state.deciding) void resource.loadList(input.query)
  }, [resource, queryKey, state.deciding])
  useEffect(() => {
    if (state.deciding) return
    if (requestId !== undefined) {
      // Mở lại từ thông báo phải đọc mới, kể cả URL/request_id không đổi.
      if (
        detailLocation.current !== location.key ||
        resource.getSnapshot().detail?.request_id !== requestId
      )
        void resource.loadDetail(requestId)
    } else resource.closeDetail()
    detailLocation.current = location.key
  }, [resource, requestId, state.deciding, location.key])
  function go(query: SkillRequestQuery, id?: number) {
    void navigate(skillReviewsUrl(query, id))
  }
  function close() {
    if (parsed && !state.deciding) {
      resource.closeDetail()
      go(parsed.query)
    }
  }
  if (!parsed)
    return (
      <section className="space-y-4 rounded-xl border border-border bg-white p-6">
        <h1 className="text-2xl font-semibold">Đường dẫn xét duyệt chưa hợp lệ</h1>
        <Button asChild variant="outline">
          <Link to="/skill-reviews">Về hàng chờ kỹ năng</Link>
        </Button>
      </section>
    )
  const query = parsed.query
  const page = state.page
  const locked = busy || state.deciding || state.denied
  let actorId = 0
  const principal = session.getSnapshot().principal
  if (principal) actorId = principal.user_id
  return (
    <section
      className="server-skill-reviews space-y-6"
      aria-busy={busy || state.phase === "loading"}
    >
      <p className="text-sm text-muted-foreground">
        Quản lý kỹ năng{" "}
        <span aria-hidden="true" className="mx-2">
          /
        </span>{" "}
        Xét duyệt kỹ năng
      </p>
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1
            id="skill-reviews-heading"
            tabIndex={-1}
            className="text-2xl font-semibold outline-none"
          >
            Xét duyệt kỹ năng
          </h1>
          <p className="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">
            Đối chiếu mức kỹ năng, giải trình và căn cứ. Chỉ quyết định trên đề nghị và phiên bản đã
            đọc.
          </p>
        </div>
        {!state.denied && (
          <Button
            variant="outline"
            disabled={locked}
            onClick={() => {
              void resource.loadList(query)
              document.getElementById("skill-reviews-heading")?.focus()
            }}
          >
            <ReloadIcon aria-hidden="true" /> Tải lại hàng chờ
          </Button>
        )}
      </header>
      {!state.denied && (
        <form
          key={queryKey}
          className="skills-review-filters"
          onSubmit={(event) => {
            event.preventDefault()
            if (locked) return
            const data = new FormData(event.currentTarget)
            const employee = String(data.get("employee") ?? ""),
              skill = String(data.get("skill") ?? "")
            if ((employee && !skillReviewId(employee)) || (skill && !skillReviewId(skill))) {
              let fieldName = "employee"
              if (!employee || skillReviewId(employee)) fieldName = "skill"
              const field = event.currentTarget.elements.namedItem(fieldName) as HTMLInputElement
              field.setCustomValidity("ID phải là số nguyên từ 1 đến 2147483647.")
              field.reportValidity()
              return
            }
            const next: SkillRequestQuery = {
              scope: "review",
              status: String(data.get("status")) as SkillRequestQuery["status"],
              page: 1,
              pageSize: Number(data.get("size")),
            }
            if (employee) next.employeeId = Number(employee)
            if (skill) next.skillId = Number(skill)
            go(next)
          }}
        >
          <label className="skills-review-filter">
            <span className="field-label mb-2 block">Trạng thái</span>
            <select
              className="field w-full"
              name="status"
              defaultValue={query.status}
              disabled={locked}
            >
              <option value="PENDING">Chờ xét duyệt</option>
              <option value="all">Mọi trạng thái</option>
              <option value="APPROVED">Đã chấp thuận</option>
              <option value="REJECTED">Đã từ chối</option>
            </select>
          </label>
          <label className="skills-review-filter">
            <span className="field-label mb-2 block">ID nhân viên</span>
            <input
              className="field w-full"
              name="employee"
              placeholder="Nhập ID nhân viên"
              onInput={(event) => event.currentTarget.setCustomValidity("")}
              inputMode="numeric"
              pattern="[1-9][0-9]*"
              title="ID nguyên dương từ 1 đến 2147483647"
              defaultValue={query.employeeId}
              disabled={locked}
            />
          </label>
          <label className="skills-review-filter">
            <span className="field-label mb-2 block">ID kỹ năng</span>
            <input
              className="field w-full"
              name="skill"
              placeholder="Nhập ID kỹ năng"
              onInput={(event) => event.currentTarget.setCustomValidity("")}
              inputMode="numeric"
              pattern="[1-9][0-9]*"
              title="ID nguyên dương từ 1 đến 2147483647"
              defaultValue={query.skillId}
              disabled={locked}
            />
          </label>
          <label>
            <span className="field-label mb-2 block">Số dòng</span>
            <select className="field" name="size" defaultValue={query.pageSize} disabled={locked}>
              {[10, 20, 50, 100].map((size) => (
                <option key={size} value={size}>
                  {size}
                </option>
              ))}
            </select>
          </label>
          <Button type="submit" variant="outline" disabled={locked}>
            <MixerHorizontalIcon aria-hidden="true" /> Lọc đề nghị
          </Button>
        </form>
      )}
      {state.message && (
        <p role="status" className="rounded-lg bg-accent p-3 text-sm leading-6">
          {state.message}
        </p>
      )}
      {state.phase === "loading" && !state.denied && (
        <p role="status" className="py-6 text-sm text-muted-foreground">
          Đang tải đề nghị kỹ năng…
        </p>
      )}
      {page && !state.denied && (
        <div className="skills-results">
          <div className="skills-results-heading">
            <h2 className="text-sm font-semibold">
              Danh sách đề nghị <span className="count ml-2">{page.total}</span>
            </h2>
            <span className="text-xs text-muted-foreground">
              {page.items.length} đề nghị trên trang này
            </span>
          </div>
          <div
            className="skills-table-scroll"
            role="region"
            aria-label="Bảng xét duyệt kỹ năng, cuộn ngang để xem đầy đủ"
            tabIndex={0}
          >
            <table className="skills-table skill-review-table w-full min-w-[940px] text-left text-sm">
              <caption className="sr-only">Danh sách đề nghị xét duyệt kỹ năng</caption>
              <thead className="table-heading">
                <tr>
                  {["Nhân viên", "Kỹ năng", "Nội dung", "Trạng thái", "Ngày gửi", "Chi tiết"].map(
                    (label) => (
                      <th key={label} scope="col" className="px-4 py-3">
                        {label}
                      </th>
                    ),
                  )}
                </tr>
              </thead>
              <tbody>
                {page.items.map((item) => {
                  let operation = "Bổ sung"
                  if (item.operation === "UPDATE") operation = "Điều chỉnh"
                  return (
                    <tr key={item.request_id} className="border-t border-border align-top">
                      <td className="px-4 py-3">
                        <div className="flex items-start gap-3">
                          <span className="skills-person-mark" aria-hidden="true">
                            <PersonIcon />
                          </span>
                          <div className="min-w-0">
                            <p className="font-medium">{item.employee.fullname}</p>
                            <p className="mt-1 font-mono text-xs text-muted-foreground">
                              {item.employee.employee_code} · ID {item.employee.employee_id}
                            </p>
                            <p className="mt-1 text-xs text-muted-foreground">
                              {item.employee.position.name}
                            </p>
                          </div>
                        </div>
                      </td>
                      <td className="px-4 py-3">
                        <p>{item.skill.name}</p>
                        <p className="mt-1 text-xs text-muted-foreground">
                          {item.skill.category.name} · ID {item.skill.id}
                        </p>
                      </td>
                      <td className="px-4 py-3">{operation} · Thủ công</td>
                      <td className="px-4 py-3">
                        <span className="server-skill-status" data-status={item.status}>
                          {skillStatuses[item.status]}
                        </span>
                      </td>
                      <td className="px-4 py-3 tabular-nums">
                        {new Date(item.requested_at).toLocaleString("vi-VN")}
                      </td>
                      <td className="px-4 py-3">
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={locked}
                          onClick={() => {
                            returnFocus.current = document.activeElement as HTMLElement
                            go(query, item.request_id)
                          }}
                        >
                          Xem #{item.request_id}
                        </Button>
                      </td>
                    </tr>
                  )
                })}
                {!page.items.length && (
                  <tr>
                    <td colSpan={6} className="px-4 py-8 text-center text-muted-foreground">
                      Không có đề nghị phù hợp trong trang này.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
          <div className="skills-pagination">
            <span>
              Trang {page.page} · {page.total} đề nghị
            </span>
            <div className="flex gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={locked || page.page <= 1}
                onClick={() => go({ ...query, page: page.page - 1 })}
              >
                Trang trước
              </Button>
              <Button
                size="sm"
                variant="outline"
                disabled={locked || page.page * page.page_size >= page.total}
                onClick={() => go({ ...query, page: page.page + 1 })}
              >
                Trang sau
              </Button>
            </div>
          </div>
        </div>
      )}
      {requestId !== undefined && !state.denied && (
        <ServerSkillReviewDialog
          key={requestId}
          resource={resource}
          requestedId={requestId}
          busy={busy}
          actorId={actorId}
          returnFocus={returnFocus}
          onClose={close}
          onReload={() => {
            void resource.loadDetail(requestId)
          }}
          onDecided={() => {
            onMutation?.()
          }}
        />
      )}
    </section>
  )
}

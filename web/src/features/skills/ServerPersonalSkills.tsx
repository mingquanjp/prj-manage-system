import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import { PlusIcon } from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import type { AuthSession } from "../session/auth-session"
import { createSkillCatalogApi } from "../skill-catalog/skill-catalog-api"
import {
  createSkillRequestsApi,
  skillLevels,
  skillStatuses,
  type SkillRequestQuery,
} from "./skill-requests-api"
import { createPersonalSkillsResource } from "./personal-skills-resource"
import { parsePersonalSkillsLocation } from "./personal-skills-location"
import { ServerSkillRequestDetails } from "./ServerSkillRequestDetails"
import { ServerSkillRequestForm } from "./ServerSkillRequestForm"

export function ServerPersonalSkills({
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
  const parsed = useMemo(
    () => parsePersonalSkillsLocation(location.search, location.hash),
    [location.search, location.hash],
  )
  const resource = useMemo(
    () => createPersonalSkillsResource(createSkillRequestsApi(), createSkillCatalogApi(), session),
    [session],
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [officialPage, setOfficialPage] = useState(1)
  const [selectedSkill, setSelectedSkill] = useState("")
  const returnFocus = useRef<HTMLElement | null>(null)
  const detailReturnFocus = useRef<HTMLElement | null>(null)
  useEffect(() => resource.connect(), [resource])
  useEffect(() => {
    // Picker phải tháo scope focus trước khi biểu mẫu mở để scope cũ không kéo focus ra nền.
    if (state.preparedEditor) resource.activateEditor()
  }, [resource, state.preparedEditor])
  useEffect(() => {
    if (parsed) void resource.loadList(parsed.query)
  }, [resource, parsed, location.key])
  useEffect(() => {
    if (parsed) void resource.loadOfficial(officialPage)
  }, [resource, officialPage, parsed, location.key])
  useEffect(() => {
    if (parsed?.requestId)
      void resource.loadDetail(parsed.requestId).then((detail) => {
        if (detail) {
          void resource.loadOfficial(officialPage)
          void resource.loadList(parsed.query)
        }
      })
    else resource.closeDetail()
  }, [resource, parsed, officialPage, location.key])
  function url(query: SkillRequestQuery, requestId?: number) {
    const params = new URLSearchParams({
      status: query.status,
      page: String(query.page),
      page_size: String(query.pageSize),
    })
    if (requestId !== undefined) params.set("request_id", String(requestId))
    return `/skills?${params}`
  }
  function reload() {
    if (!parsed) return
    void resource.loadOfficial(officialPage)
    void resource.loadList(parsed.query)
    if (parsed.requestId) void resource.loadDetail(parsed.requestId)
  }
  function closeDetail() {
    if (!parsed) return
    void navigate(url(parsed.query))
  }
  if (!parsed)
    return (
      <section className="rounded-xl border border-border bg-white p-6">
        <h1 className="text-2xl font-semibold">Đường dẫn kỹ năng chưa hợp lệ</h1>
        <Button asChild variant="outline" className="mt-4">
          <Link to="/skills">Về kỹ năng của tôi</Link>
        </Button>
      </section>
    )
  const official = state.official.data
  const history = state.list.data
  let detail = state.detail.data
  if (detail?.request_id !== parsed.requestId) detail = undefined
  const disabled = busy || state.denied || state.saving
  return (
    <section className="min-w-0 space-y-7">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="eyebrow">CÁ NHÂN</p>
          <h1
            id="personal-skills-heading"
            tabIndex={-1}
            className="mt-2 text-2xl font-semibold outline-none"
          >
            Kỹ năng của tôi
          </h1>
          <p className="mt-2 text-sm leading-6 text-muted-foreground">
            Chỉ năng lực đã được Giám đốc công nhận mới dùng để đối chiếu phân công.
          </p>
        </div>
        {!state.denied && (
          <div className="flex flex-wrap gap-2">
            <Button variant="outline" disabled={disabled} onClick={reload}>
              Tải lại
            </Button>
            <Button
              disabled={disabled || state.uncertain}
              onClick={() => {
                returnFocus.current = document.activeElement as HTMLElement
                setSelectedSkill("")
                void resource.openPicker()
              }}
            >
              <PlusIcon />
              Đề nghị kỹ năng
            </Button>
          </div>
        )}
      </div>
      <p role="status" className="text-sm leading-6 text-warning">
        {state.message}
      </p>
      {!state.denied && (
        <>
          <section aria-labelledby="official-skills-title">
            <h2 id="official-skills-title" className="section-title mb-4">
              Kỹ năng chính thức
            </h2>
            {state.official.phase === "loading" && (
              <p className="text-sm text-muted-foreground">Đang tải năng lực chính thức…</p>
            )}
            {state.official.phase === "error" && (
              <p role="alert" className="text-sm text-warning">
                {state.official.message}
              </p>
            )}
            {official && state.official.phase === "ready" && (
              <>
                <div className="overflow-x-auto rounded-xl border border-border bg-white">
                  <table className="w-full min-w-[640px] text-left text-sm">
                    <thead className="table-heading">
                      <tr>
                        <th scope="col" className="px-4 py-3">
                          Kỹ năng
                        </th>
                        <th scope="col" className="px-4 py-3">
                          Mức được công nhận
                        </th>
                        <th scope="col" className="px-4 py-3">
                          Số năm
                        </th>
                        <th scope="col" className="px-4 py-3">
                          Công nhận gần nhất
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {official.items.map((entry) => {
                        let years = "Chưa cung cấp"
                        if (entry.values.years_experience !== null)
                          years = entry.values.years_experience
                        return (
                          <tr key={entry.employee_skill_id} className="border-t border-border">
                            <th scope="row" className="max-w-xs px-4 py-3 font-medium">
                              <span className="break-words">{entry.skill.name}</span>
                              <p className="mt-1 text-xs font-normal text-muted-foreground">
                                {entry.skill.category.name}
                              </p>
                              {entry.values.note !== null && (
                                <p className="mt-2 whitespace-pre-wrap break-words text-xs font-normal text-muted-foreground">
                                  {entry.values.note}
                                </p>
                              )}
                            </th>
                            <td className="px-4 py-3">
                              {skillLevels[entry.values.proficiency_level]}
                            </td>
                            <td className="px-4 py-3 tabular-nums">{years}</td>
                            <td className="px-4 py-3 text-xs leading-6 text-muted-foreground">
                              Mã người công nhận: {entry.approved_by}
                              <br />
                              {new Date(entry.approved_at).toLocaleString("vi-VN")}
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                  {official.total === 0 && (
                    <p className="p-5 text-sm text-muted-foreground">
                      Chưa có kỹ năng chính thức. Gửi đề nghị để được xét duyệt.
                    </p>
                  )}
                </div>
                <div className="mt-3 flex flex-wrap items-center justify-between gap-3 text-sm">
                  <span>
                    {official.total} kỹ năng · Trang {officialPage}
                  </span>
                  <div className="flex gap-2">
                    <Button
                      variant="outline"
                      disabled={disabled || officialPage <= 1}
                      onClick={() => setOfficialPage(officialPage - 1)}
                    >
                      Trước
                    </Button>
                    <Button
                      variant="outline"
                      disabled={disabled || officialPage * 20 >= official.total}
                      onClick={() => setOfficialPage(officialPage + 1)}
                    >
                      Sau
                    </Button>
                  </div>
                </div>
              </>
            )}
          </section>
          <section aria-labelledby="skill-history-title">
            <div className="mb-4 flex flex-wrap items-end justify-between gap-3">
              <h2 id="skill-history-title" className="section-title">
                Đề nghị và lịch sử
              </h2>
              <div>
                <label htmlFor="self-skill-status" className="field-label mb-2 block">
                  Trạng thái đề nghị
                </label>
                <select
                  id="self-skill-status"
                  className="field"
                  disabled={disabled}
                  value={parsed.query.status}
                  onChange={(event) => {
                    void navigate(
                      url({
                        ...parsed.query,
                        status: event.target.value as SkillRequestQuery["status"],
                        page: 1,
                      }),
                    )
                  }}
                >
                  <option value="all">Tất cả</option>
                  {Object.entries(skillStatuses).map(([value, label]) => (
                    <option key={value} value={value}>
                      {label}
                    </option>
                  ))}
                </select>
              </div>
            </div>
            {state.list.phase === "loading" && (
              <p className="text-sm text-muted-foreground">Đang tải lịch sử…</p>
            )}
            {state.list.phase === "error" && (
              <p role="alert" className="text-sm text-warning">
                {state.list.message}
              </p>
            )}
            {history && state.list.phase === "ready" && (
              <>
                <div className="space-y-3">
                  {history.items.map((request) => {
                    let operation = "Thêm kỹ năng"
                    if (request.operation === "UPDATE") operation = "Điều chỉnh"
                    return (
                      <article
                        key={request.request_id}
                        className="rounded-lg border border-border bg-white p-4"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-3">
                          <div className="min-w-0 text-sm leading-6">
                            <h3 className="break-words font-medium">
                              {request.skill.name} · {operation}
                            </h3>
                            <p>
                              {skillStatuses[request.status]} ·{" "}
                              {new Date(request.requested_at).toLocaleString("vi-VN")}
                            </p>
                          </div>
                          <Button
                            variant="outline"
                            disabled={disabled}
                            onClick={() => {
                              detailReturnFocus.current = document.activeElement as HTMLElement
                              void navigate(url(parsed.query, request.request_id))
                            }}
                          >
                            Xem đề nghị #{request.request_id}
                          </Button>
                        </div>
                      </article>
                    )
                  })}
                  {history.total === 0 && (
                    <p className="rounded-lg border border-border bg-white p-5 text-sm text-muted-foreground">
                      Chưa có đề nghị theo bộ lọc này.
                    </p>
                  )}
                </div>
                <div className="mt-3 flex flex-wrap items-center justify-between gap-3 text-sm">
                  <span>
                    {history.total} đề nghị · Trang {parsed.query.page}
                  </span>
                  <div className="flex gap-2">
                    <Button
                      variant="outline"
                      disabled={disabled || parsed.query.page <= 1}
                      onClick={() => {
                        void navigate(url({ ...parsed.query, page: parsed.query.page - 1 }))
                      }}
                    >
                      Trước
                    </Button>
                    <Button
                      variant="outline"
                      disabled={
                        disabled || parsed.query.page * parsed.query.pageSize >= history.total
                      }
                      onClick={() => {
                        void navigate(url({ ...parsed.query, page: parsed.query.page + 1 }))
                      }}
                    >
                      Sau
                    </Button>
                  </div>
                </div>
              </>
            )}
          </section>
        </>
      )}
      {!state.denied && state.selecting && (
        <Dialog
          open
          title="Chọn kỹ năng đề nghị"
          description="Danh sách lấy từ danh mục công ty. Năng lực chính thức của kỹ năng được đọc riêng trước khi mở biểu mẫu."
          onOpenChange={(open) => {
            if (!open) resource.closeEditor()
          }}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            const current = resource.getSnapshot()
            if (current.preparedEditor || current.editor) return
            if (returnFocus.current?.isConnected) returnFocus.current.focus()
          }}
        >
          <form
            className="space-y-4"
            onSubmit={(event) => {
              event.preventDefault()
              if (!selectedSkill || state.loadingPicker || busy) return
              void resource.chooseSkill(Number(selectedSkill), crypto.randomUUID())
            }}
          >
            <label className="field-label block" htmlFor="self-skill-picker">
              Kỹ năng
            </label>
            <select
              id="self-skill-picker"
              className="field w-full"
              autoFocus
              disabled={state.loadingPicker || busy}
              value={selectedSkill}
              onChange={(event) => setSelectedSkill(event.target.value)}
            >
              <option value="">Chọn kỹ năng</option>
              {state.skills.map((skill) => (
                <option key={skill.id} value={skill.id}>
                  {skill.name} · {skill.category.name}
                </option>
              ))}
            </select>
            {state.loadingPicker && (
              <p role="status" className="text-sm text-muted-foreground">
                Đang đọc danh mục và năng lực nền…
              </p>
            )}
            {!state.loadingPicker && state.skills.length === 0 && (
              <p className="text-sm text-muted-foreground">Chưa có kỹ năng để chọn.</p>
            )}
            <p role="alert" className="text-sm text-warning">
              {state.message}
            </p>
            <div className="flex flex-wrap justify-end gap-2">
              <Button
                variant="outline"
                disabled={state.loadingPicker}
                onClick={() => resource.closeEditor()}
              >
                Đóng
              </Button>
              <Button type="submit" disabled={!selectedSkill || state.loadingPicker || busy}>
                Tiếp tục
              </Button>
            </div>
          </form>
        </Dialog>
      )}
      {!state.denied && state.editor && (
        <ServerSkillRequestForm
          key={state.editor.key}
          editor={state.editor}
          busy={busy || state.saving}
          blocked={state.blocked}
          message={state.message}
          returnFocus={returnFocus}
          onClose={() => resource.closeEditor()}
          onReconcile={reload}
          onSubmit={async (input) => {
            const detail = await resource.submit(input)
            if (detail) {
              onMutation?.()
              void resource.loadOfficial(officialPage)
              void resource.loadList(parsed.query)
              void navigate(url(parsed.query, detail.request_id))
            }
          }}
        />
      )}
      {!state.denied && parsed.requestId !== undefined && (
        <Dialog
          wide
          open
          title={`Đề nghị kỹ năng #${parsed.requestId}`}
          description="Dữ liệu được đọc theo quyền chính chủ hiện hành. Nội dung đang chờ không thay đổi năng lực chính thức."
          onOpenChange={(open) => {
            if (!open) closeDetail()
          }}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            if (detailReturnFocus.current?.isConnected) detailReturnFocus.current.focus()
            else document.getElementById("personal-skills-heading")?.focus()
          }}
        >
          {(state.detail.phase === "loading" || (state.detail.data && !detail)) && (
            <p role="status">Đang tải chi tiết…</p>
          )}
          {state.detail.phase === "error" && (
            <p role="alert" className="text-sm text-warning">
              {state.detail.message}
            </p>
          )}
          {detail && state.detail.phase === "ready" && (
            <ServerSkillRequestDetails detail={detail} />
          )}
          <div className="mt-5 flex flex-wrap justify-end gap-2">
            <Button variant="outline" disabled={disabled} onClick={reload}>
              Tải lại
            </Button>
            <Button onClick={closeDetail}>Đóng chi tiết</Button>
          </div>
        </Dialog>
      )}
    </section>
  )
}

import { useEffect, useMemo, useRef, useState, useSyncExternalStore, type FormEvent } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import type { AuthSession } from "../session/auth-session"
import { projectPriorityLabels, projectStatusLabels } from "../projects/project-api"
import { skillLevels } from "../skills/skill-requests-api"
import {
  createMyTasksApi,
  myTasksHref,
  parseMyTasksLocation,
  myTasksQueryValid,
  myTaskStatuses,
  myTaskStatusLabels,
  type MyTasksApi,
  type MyTasksQuery,
  type MyTaskStatus,
} from "./my-tasks-api"
import { createMyTasksResource } from "./my-tasks-resource"

export function ServerMyTasks({ session, api }: { session: AuthSession; api?: MyTasksApi }) {
  const location = useLocation(),
    navigate = useNavigate()
  const parsed = useMemo(
    () => parseMyTasksLocation(location.search, location.hash),
    [location.search, location.hash],
  )
  const resource = useMemo(
    () => createMyTasksResource(api ?? createMyTasksApi(), session),
    [api, session],
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [filter, setFilter] = useState<MyTasksQuery>(
    parsed?.query ?? { q: "", page: 1, pageSize: 20 },
  )
  const [filterError, setFilterError] = useState("")
  const heading = useRef<HTMLHeadingElement>(null),
    focusReturn = useRef<HTMLElement | null>(null)
  const listParams = new URLSearchParams(location.search)
  listParams.delete("task_id")
  const listSearch = listParams.toString()
  const query = useMemo(() => parseMyTasksLocation(listSearch)?.query, [listSearch])
  const validLocation = parsed !== undefined,
    taskId = parsed?.taskId
  useEffect(() => resource.connect(), [resource])
  useEffect(() => {
    if (validLocation && query) {
      setFilter(query)
      setFilterError("")
      void resource.load(query)
    } else resource.clear()
  }, [resource, query, validLocation])
  useEffect(() => {
    if (validLocation && taskId !== undefined) void resource.loadDetail(taskId)
    else resource.closeDetail()
  }, [resource, taskId, validLocation])
  useEffect(() => {
    if (!query || !validLocation) return
    const reload = () => {
      void resource.load(query)
      if (taskId !== undefined) void resource.loadDetail(taskId)
    }
    window.addEventListener("focus", reload)
    window.addEventListener("pageshow", reload)
    return () => {
      window.removeEventListener("focus", reload)
      window.removeEventListener("pageshow", reload)
    }
  }, [resource, query, taskId, validLocation])
  if (!parsed)
    return (
      <section>
        <h1 className="text-2xl font-semibold">Đường dẫn công việc chưa hợp lệ</h1>
        <Link className="mt-4 inline-block underline" to="/my-tasks">
          Về việc của tôi
        </Link>
      </section>
    )
  function submit(event: FormEvent) {
    event.preventDefault()
    const next = { ...filter, page: 1 }
    if (!myTasksQueryValid(next)) {
      setFilterError("Từ khóa tối đa 100 ký tự. Hãy kiểm tra lại bộ lọc.")
      return
    }
    void navigate(myTasksHref(next))
  }
  function close() {
    resource.closeDetail()
    void navigate(myTasksHref(parsed!.query))
  }
  const page = state.page,
    detail = state.detail
  let content
  if (state.phase === "loading") content = <p role="status">Đang tải công việc…</p>
  else if (state.phase === "error") content = <p role="alert">{state.message}</p>
  else if (page?.items.length === 0)
    content = <p role="status">Không có công việc được giao phù hợp với bộ lọc.</p>
  else if (page)
    content = (
      <div className="overflow-x-auto rounded-xl border border-border bg-white">
        <table className="w-full min-w-[680px] text-left text-sm">
          <thead className="table-heading">
            <tr>
              <th scope="col" className="px-5 py-3">
                Công việc
              </th>
              <th scope="col" className="px-5 py-3">
                Dự án
              </th>
              <th scope="col" className="px-5 py-3">
                Trạng thái
              </th>
              <th scope="col" className="px-5 py-3">
                Ngày giao
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {page.items.map((item) => (
              <tr key={item.task_id}>
                <td className="px-5 py-4">
                  <button
                    className="text-left font-medium text-primary hover:underline"
                    onClick={(event) => {
                      focusReturn.current = event.currentTarget
                      void navigate(myTasksHref(parsed.query, item.task_id))
                    }}
                  >
                    {item.task_name}
                  </button>
                  <p className="mt-1 font-mono text-xs text-muted-foreground">{item.task_code}</p>
                </td>
                <td className="px-5 py-4">
                  <p>{item.project_name}</p>
                  <p className="mt-1 font-mono text-xs text-muted-foreground">
                    {item.project_code}
                  </p>
                  <button
                    className="mt-2 text-xs text-primary underline"
                    onClick={() =>
                      void navigate(
                        myTasksHref({ ...parsed.query, projectId: item.project_id, page: 1 }),
                      )
                    }
                  >
                    Cùng dự án
                  </button>
                </td>
                <td className="px-5 py-4">
                  <p>{myTaskStatusLabels[item.task_status]}</p>
                  {item.project_status === "PLANNING" && (
                    <p className="mt-1 text-xs text-muted-foreground">Dự án chưa bắt đầu</p>
                  )}
                </td>
                <td className="px-5 py-4 tabular-nums">
                  {new Date(item.assigned_at).toLocaleDateString("vi-VN")}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    )
  let detailContent
  if (state.detailPhase === "loading")
    detailContent = <p role="status">Đang tải chi tiết công việc…</p>
  else if (state.detailPhase === "error")
    detailContent = (
      <div className="space-y-4">
        <p role="alert">{state.detailMessage}</p>
        <Button
          variant="outline"
          onClick={() => {
            if (taskId !== undefined) void resource.loadDetail(taskId)
          }}
        >
          Tải lại chi tiết
        </Button>
      </div>
    )
  else if (detail) {
    const row = detail.summary,
      spec = detail.spec
    let description = "Chưa có mô tả",
      plannedDates = "Chưa cung cấp"
    if (spec.description !== null) description = spec.description
    if (spec.planned_start_date !== null || spec.planned_end_date !== null)
      plannedDates = `${spec.planned_start_date ?? "Chưa cung cấp"} – ${spec.planned_end_date ?? "Chưa cung cấp"}`
    detailContent = (
      <div className="min-w-0 space-y-6 break-words text-sm">
        <section className="rounded-lg border border-border bg-muted/40 p-4">
          <h2 className="font-medium">{row.task_name}</h2>
          <p className="mt-1 font-mono text-xs text-muted-foreground">{row.task_code}</p>
          <p className="mt-3">
            {row.project_name} · {row.project_code}
          </p>
          <p className="mt-1">
            {projectStatusLabels[row.project_status]} · {myTaskStatusLabels[row.task_status]}
          </p>
          {row.project_status === "PLANNING" && (
            <p className="mt-3 font-medium">Dự án chưa bắt đầu</p>
          )}
          <p className="mt-2 text-muted-foreground">
            Bạn có thể xem nội dung công việc được giao. Thao tác thực hiện, nhật ký và nộp kết quả
            chưa được hỗ trợ.
          </p>
        </section>
        <section>
          <h2 className="section-title">Thông tin phân công</h2>
          <dl className="mt-3 grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <dt className="text-muted-foreground">Người giao</dt>
              <dd className="mt-1">
                {detail.assigned_by.fullname} · {detail.assigned_by.employee_code}
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Thời điểm giao</dt>
              <dd className="mt-1">{new Date(row.assigned_at).toLocaleString("vi-VN")}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Ước lượng</dt>
              <dd className="mt-1">{spec.estimate_hours} giờ</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Ưu tiên</dt>
              <dd className="mt-1">
                {projectPriorityLabels[spec.priority as keyof typeof projectPriorityLabels]}
              </dd>
            </div>
            <div className="sm:col-span-2">
              <dt className="text-muted-foreground">Thời gian dự kiến</dt>
              <dd className="mt-1">{plannedDates}</dd>
            </div>
          </dl>
        </section>
        <section>
          <h2 className="section-title">Mô tả công việc</h2>
          <p className="mt-3 whitespace-pre-wrap break-words leading-6">{description}</p>
        </section>
        <section>
          <h2 className="section-title">Tiêu chí nghiệm thu</h2>
          <p className="mt-3 whitespace-pre-wrap break-words leading-6">
            {spec.acceptance_criteria}
          </p>
        </section>
        <section>
          <h2 className="section-title">Yêu cầu kỹ năng</h2>
          <ul className="mt-3 divide-y divide-border rounded-lg border border-border">
            {spec.requirements.map((item) => (
              <li key={item.skill_id} className="space-y-1 p-3">
                <p className="font-medium">{item.skill_name}</p>
                <p>
                  {skillLevels[item.required_level]} · Trọng số {item.weight}
                  {item.is_mandatory && " · Bắt buộc"}
                </p>
              </li>
            ))}
          </ul>
        </section>
        <div className="flex flex-wrap justify-end gap-3">
          <Button variant="outline" onClick={() => void resource.loadDetail(row.task_id)}>
            Tải lại chi tiết
          </Button>
          <Button variant="outline" onClick={close}>
            Đóng
          </Button>
        </div>
      </div>
    )
  }
  return (
    <section className="space-y-6">
      <header>
        <p className="eyebrow">KHÔNG GIAN LÀM VIỆC</p>
        <h1 ref={heading} tabIndex={-1} className="mt-2 text-2xl font-semibold outline-none">
          Việc của tôi
        </h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Xem công việc hiện được giao và các yêu cầu cần đáp ứng.
        </p>
      </header>
      {!state.denied && (
        <form
          onSubmit={submit}
          className="flex flex-wrap items-end gap-4 rounded-xl border border-border bg-white p-5"
        >
          <label className="w-full space-y-2 text-sm font-medium sm:min-w-[220px] sm:flex-1">
            Tìm công việc
            <input
              className="field w-full"
              value={filter.q}
              placeholder="Mã hoặc tên công việc"
              onChange={(event) => setFilter({ ...filter, q: event.target.value })}
            />
          </label>
          <label className="space-y-2 text-sm font-medium">
            Trạng thái
            <select
              className="field w-full"
              value={filter.status ?? ""}
              onChange={(event) => {
                let status: MyTaskStatus | undefined
                if (event.target.value) status = event.target.value as MyTaskStatus
                setFilter({ ...filter, status })
              }}
            >
              <option value="">Tất cả</option>
              {myTaskStatuses.map((status) => (
                <option key={status} value={status}>
                  {myTaskStatusLabels[status]}
                </option>
              ))}
            </select>
          </label>
          <Button type="submit">Tìm kiếm</Button>
          {parsed.query.projectId !== undefined && (
            <Button
              type="button"
              variant="outline"
              onClick={() =>
                void navigate(myTasksHref({ ...parsed.query, projectId: undefined, page: 1 }))
              }
            >
              Bỏ lọc dự án
            </Button>
          )}
          {filterError && (
            <p role="alert" className="w-full text-sm">
              {filterError}
            </p>
          )}
        </form>
      )}
      {content}
      {!state.denied && (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Button
            variant="outline"
            disabled={state.phase === "loading"}
            onClick={() => void resource.load(parsed.query)}
          >
            Tải lại danh sách
          </Button>
          {page && (
            <div className="flex flex-wrap items-center gap-3 text-sm">
              <p>
                Trang {page.page} · {page.total} công việc
              </p>
              <Button
                variant="outline"
                disabled={page.page <= 1}
                onClick={() => void navigate(myTasksHref({ ...parsed.query, page: page.page - 1 }))}
              >
                Trang trước
              </Button>
              <Button
                variant="outline"
                disabled={page.page * page.page_size >= page.total}
                onClick={() => void navigate(myTasksHref({ ...parsed.query, page: page.page + 1 }))}
              >
                Trang sau
              </Button>
            </div>
          )}
        </div>
      )}
      <Dialog
        side
        open={taskId !== undefined && !state.denied}
        onOpenChange={(open) => {
          if (!open) close()
        }}
        title="Chi tiết công việc"
        description="Nội dung công việc hiện được giao cho bạn."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          let target: HTMLElement | null = heading.current
          if (focusReturn.current?.isConnected) target = focusReturn.current
          target?.focus()
        }}
      >
        {detailContent}
      </Dialog>
    </section>
  )
}

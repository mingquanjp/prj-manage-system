import { useEffect, useMemo, useRef, useState, useSyncExternalStore, type FormEvent } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import type { AuthSession } from "../session/auth-session"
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
import { createTaskExecutionApi } from "../task-execution/task-execution-api"
import { createTaskExecutionResource } from "./task-execution-resource"
import { TaskDraftNavigationGuard } from "../task-execution/TaskDraftNavigationGuard"
import { ServerTaskExecution } from "./ServerTaskExecution"
import { FeedbackMessage } from "@/components/feedback/FeedbackMessage"

export function ServerMyTasks({
  session,
  api,
  busy = false,
  onDirtyChange,
}: {
  session: AuthSession
  api?: MyTasksApi
  busy?: boolean
  onDirtyChange?: (dirty: boolean) => void
}) {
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
  const executionResource = useMemo(
    () => createTaskExecutionResource(createTaskExecutionApi(), session),
    [session],
  )
  const executionState = useSyncExternalStore(
    executionResource.subscribe,
    executionResource.getSnapshot,
  )
  const chosenContribution = useRef<{ taskId: number; assignmentId: number } | undefined>(undefined)
  const [mode, setMode] = useState<"assigned" | "contributions">("assigned")
  const dirty = !!executionState.draft || executionState.unknown || executionState.saving
  useEffect(() => {
    onDirtyChange?.(dirty)
    return () => onDirtyChange?.(false)
  }, [dirty, onDirtyChange])
  useEffect(() => executionResource.connect(), [executionResource])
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
    if (validLocation && taskId !== undefined) {
      let assignmentId: number | undefined
      if (chosenContribution.current?.taskId === taskId)
        assignmentId = chosenContribution.current.assignmentId
      chosenContribution.current = undefined
      void executionResource.loadTask(taskId, false, assignmentId)
    } else executionResource.close()
  }, [executionResource, taskId, validLocation])
  useEffect(() => {
    if (mode === "contributions") void executionResource.loadContributions(1, query?.projectId)
  }, [executionResource, mode, query?.projectId])
  useEffect(() => {
    if (!query || !validLocation) return
    const reload = () => {
      void resource.load(query)
      if (taskId !== undefined) void executionResource.loadTask(taskId, true)
    }
    window.addEventListener("focus", reload)
    window.addEventListener("pageshow", reload)
    return () => {
      window.removeEventListener("focus", reload)
      window.removeEventListener("pageshow", reload)
    }
  }, [resource, executionResource, query, taskId, validLocation])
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
    go(myTasksHref(next))
  }
  function go(url: string) {
    if (executionState.saving) return false
    if (
      dirty &&
      !window.confirm("Bỏ nội dung chưa gửi hoặc kết quả chưa đối soát để chuyển nội dung?")
    )
      return false
    void navigate(url)
    return true
  }
  function close() {
    if (executionState.saving) return
    if (dirty && !window.confirm("Bỏ nội dung chưa gửi hoặc kết quả chưa đối soát để đóng?")) return
    executionResource.close()
    void navigate(myTasksHref(parsed!.query))
  }
  const page = state.page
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
                      go(myTasksHref(parsed.query, item.task_id))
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
                      go(myTasksHref({ ...parsed.query, projectId: item.project_id, page: 1 }))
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
  return (
    <section className="space-y-6">
      <TaskDraftNavigationGuard dirty={dirty} />
      <header>
        <p className="eyebrow">KHÔNG GIAN LÀM VIỆC</p>
        <h1 ref={heading} tabIndex={-1} className="mt-2 text-2xl font-semibold outline-none">
          Việc của tôi
        </h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Xem công việc hiện được giao và các yêu cầu cần đáp ứng.
        </p>
      </header>
      <div className="flex flex-wrap gap-3" aria-label="Loại công việc">
        <Button
          variant="outline"
          aria-pressed={mode === "assigned"}
          onClick={() => {
            if (dirty && !window.confirm("Bỏ nội dung chưa gửi để đổi danh sách?")) return
            setMode("assigned")
          }}
        >
          Đang được giao
        </Button>
        <Button
          variant="outline"
          aria-pressed={mode === "contributions"}
          onClick={() => {
            if (dirty && !window.confirm("Bỏ nội dung chưa gửi để đổi danh sách?")) return
            setMode("contributions")
          }}
        >
          Đóng góp đã kết thúc
        </Button>
      </div>
      {!state.denied && mode === "assigned" && (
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
              onClick={() => go(myTasksHref({ ...parsed.query, projectId: undefined, page: 1 }))}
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
      {mode === "assigned" && content}
      {mode === "contributions" && (
        <section className="space-y-4">
          <FeedbackMessage message={executionState.contributionsMessage} />
          {executionState.contributionsPhase === "loading" && (
            <p role="status">Đang tải đóng góp…</p>
          )}
          {executionState.contributions && (
            <>
              {executionState.contributions.items.length === 0 && (
                <p role="status">Chưa có đóng góp đã kết thúc.</p>
              )}
              <ul className="divide-y divide-border rounded-xl border border-border bg-white">
                {executionState.contributions.items.map((item) => (
                  <li key={item.assignment_id} className="space-y-2 p-4">
                    <button
                      className="text-left font-medium text-primary hover:underline"
                      onClick={(event) => {
                        focusReturn.current = event.currentTarget
                        if (go(myTasksHref(parsed.query, item.task_id)))
                          chosenContribution.current = {
                            taskId: item.task_id,
                            assignmentId: item.assignment_id,
                          }
                      }}
                    >
                      {item.task_code} · {item.task_name}
                    </button>
                    <p className="text-sm text-muted-foreground">
                      {item.project_name} · Kết thúc{" "}
                      {new Date(item.ended_at).toLocaleDateString("vi-VN")}
                    </p>
                  </li>
                ))}
              </ul>
              <div className="flex flex-wrap items-center gap-3 text-sm">
                <p>
                  Trang {executionState.contributions.page} · {executionState.contributions.total}{" "}
                  lượt
                </p>
                <Button
                  variant="outline"
                  disabled={executionState.contributions.page <= 1}
                  onClick={() =>
                    void executionResource.loadContributions(
                      executionState.contributions!.page - 1,
                      parsed.query.projectId,
                    )
                  }
                >
                  Trang trước
                </Button>
                <Button
                  variant="outline"
                  disabled={
                    executionState.contributions.page * executionState.contributions.page_size >=
                    executionState.contributions.total
                  }
                  onClick={() =>
                    void executionResource.loadContributions(
                      executionState.contributions!.page + 1,
                      parsed.query.projectId,
                    )
                  }
                >
                  Trang sau
                </Button>
              </div>
            </>
          )}
          <Button
            variant="outline"
            disabled={executionState.contributionsPhase === "loading"}
            onClick={() =>
              void executionResource.loadContributions(
                executionState.contributions?.page ?? 1,
                parsed.query.projectId,
              )
            }
          >
            Tải lại đóng góp
          </Button>
        </section>
      )}
      {!state.denied && mode === "assigned" && (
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
                onClick={() => go(myTasksHref({ ...parsed.query, page: page.page - 1 }))}
              >
                Trang trước
              </Button>
              <Button
                variant="outline"
                disabled={page.page * page.page_size >= page.total}
                onClick={() => go(myTasksHref({ ...parsed.query, page: page.page + 1 }))}
              >
                Trang sau
              </Button>
            </div>
          )}
        </div>
      )}
      <Dialog
        side
        open={taskId !== undefined && !executionState.denied}
        onOpenChange={(open) => {
          if (!open) close()
        }}
        title="Chi tiết công việc"
        description="Thực hiện công việc và đọc các lần nộp thuộc lượt của bạn."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          let target: HTMLElement | null = heading.current
          if (focusReturn.current?.isConnected) target = focusReturn.current
          target?.focus()
        }}
      >
        <ServerTaskExecution resource={executionResource} busy={busy} />
      </Dialog>
    </section>
  )
}

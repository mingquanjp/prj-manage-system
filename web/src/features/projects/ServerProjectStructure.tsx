import { FeedbackMessage, SuccessToast } from "@/components/feedback/FeedbackMessage"
import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react"
import { useLocation, useNavigate } from "react-router"
import { PlusIcon, ReloadIcon, MagnifyingGlassIcon, ListBulletIcon } from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import type { AuthSession } from "../session/auth-session"
import {
  createStructureApi,
  taskStatuses,
  type StructureProject,
  type StructureQuery,
} from "./structure-api"
import { createStructureResource } from "./structure-resource"
import { parseStructureLocation, structureUrl } from "./structure-location"
import { ServerStructureEditor, structureDraftDirty } from "./ServerStructureEditor"
import { ServerTaskDetail } from "./ServerTaskDetail"

export function ServerProjectStructure({
  project,
  session,
  busy,
  onProjectRefresh,
  onDirtyChange,
}: {
  project: StructureProject
  session: AuthSession
  busy: boolean
  onProjectRefresh: () => void
  onDirtyChange?: (dirty: boolean) => void
}) {
  const location = useLocation(),
    navigate = useNavigate()
  const refresh = useRef(onProjectRefresh)
  const dirtyChange = useRef(onDirtyChange)
  useEffect(() => {
    refresh.current = onProjectRefresh
    dirtyChange.current = onDirtyChange
  }, [onProjectRefresh, onDirtyChange])
  const [resource] = useState(() =>
    createStructureResource(createStructureApi(), session, project, () => refresh.current()),
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const parsed = useMemo(() => parseStructureLocation(location.search), [location.search])
  const [search, setSearch] = useState(parsed?.query.q ?? "")
  const detailTrigger = useRef<HTMLElement | null>(null)
  const editorTrigger = useRef<HTMLElement | null>(null)
  const detailEditTrigger = useRef<HTMLButtonElement | null>(null)
  const structureHeading = useRef<HTMLHeadingElement | null>(null)
  const dirty = structureDraftDirty(state)
  const hasEditor = Boolean(state.editor)
  const q = parsed?.query.q ?? "",
    page = parsed?.query.page ?? 1,
    pageSize = parsed?.query.pageSize ?? 20,
    groupId = parsed?.query.groupId
  useEffect(() => setSearch(q), [q])
  useEffect(() => resource.connect(), [resource])
  useEffect(() => {
    resource.setProject(project)
    if (project.permissions.read_structure) void resource.load({ q, page, pageSize, groupId })
  }, [resource, project, q, page, pageSize, groupId])
  useEffect(() => {
    if (hasEditor) return
    if (parsed?.taskId !== undefined) void resource.loadDetail(parsed.taskId)
    else resource.closeDetail()
  }, [resource, parsed?.taskId, location.key, hasEditor, project])
  useEffect(() => {
    dirtyChange.current?.(dirty)
    return () => dirtyChange.current?.(false)
  }, [dirty])
  if (!parsed || location.hash) return <p role="alert">Đường dẫn cấu trúc dự án chưa hợp lệ.</p>
  if (!project.permissions.read_structure || state.denied)
    return (
      <p role="status" className="rounded-lg bg-accent p-4 text-sm">
        {state.message || "Bạn không còn quyền đọc cấu trúc dự án."}
      </p>
    )
  const query = parsed.query
  const locked = busy || state.saving || state.editorLoading
  function go(next: StructureQuery, taskId?: number) {
    if (state.saving) return
    if (dirty && !window.confirm("Bỏ thay đổi chưa lưu để chuyển nội dung?")) return
    resource.closeEditor()
    void navigate(structureUrl(project.project_id, next, taskId))
  }
  function restoreEditorFocus(event: Event) {
    event.preventDefault()
    requestAnimationFrame(() => {
      if (
        resource.getSnapshot().denied ||
        !project.permissions.read_structure ||
        !project.permissions.edit_structure
      )
        return
      let target = editorTrigger.current
      if (!target?.isConnected) target = detailEditTrigger.current
      if (!target?.isConnected) target = structureHeading.current
      if (target?.isConnected && !target.matches(":disabled")) target.focus()
    })
  }
  function restoreDetailFocus(event: Event) {
    event.preventDefault()
    requestAnimationFrame(() => {
      const current = resource.getSnapshot()
      if (current.editor || current.denied || !project.permissions.read_structure) return
      let target = detailTrigger.current
      if (!target?.isConnected) target = structureHeading.current
      if (target?.isConnected && !target.matches(":disabled")) target.focus()
    })
  }
  function closeDetail() {
    resource.closeDetail()
    go(query)
  }
  return (
    <section
      className="server-project-structure space-y-5"
      aria-label="Cấu trúc dự án"
      aria-busy={state.phase === "loading"}
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 ref={structureHeading} tabIndex={-1} className="section-title">
            Nhóm và công việc
          </h2>
          <p className="mt-2 text-sm text-muted-foreground">
            Thiết lập đặc tả và yêu cầu kỹ năng trước phân công.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            disabled={locked}
            onClick={() => {
              void resource.load(query, true)
              refresh.current()
            }}
          >
            <ReloadIcon aria-hidden="true" /> Tải lại cấu trúc
          </Button>
          {project.permissions.edit_structure && (
            <>
              <Button
                size="sm"
                variant="outline"
                disabled={locked || state.mustReload}
                onClick={(event) => {
                  editorTrigger.current = event.currentTarget
                  resource.openGroup()
                }}
              >
                <PlusIcon aria-hidden="true" /> Tạo nhóm
              </Button>
              <Button
                disabled={locked || state.mustReload}
                onClick={(event) => {
                  editorTrigger.current = event.currentTarget
                  void resource.openTask(undefined, query.groupId)
                }}
              >
                <PlusIcon aria-hidden="true" /> Tạo công việc
              </Button>
            </>
          )}
        </div>
      </div>
      {state.noticeKind === "success" && (
        <SuccessToast message={state.notice} onDismiss={resource.dismissNotice} />
      )}
      {state.noticeKind === "info" && <FeedbackMessage message={state.notice} tone="info" />}
      <FeedbackMessage message={state.message} tone="warning" />
      {state.mustReload && !state.editor && (
        <Button
          disabled={locked}
          onClick={() => {
            void resource.reconcile(query)
          }}
        >
          Tải lại để đối soát kết quả lưu
        </Button>
      )}
      {state.editorLoading && (
        <p role="status" className="text-sm">
          Đang tải biểu mẫu và danh mục…
        </p>
      )}
      {!state.editor && state.editorMessage && (
        <p role="status" className="rounded-lg bg-accent p-3 text-sm">
          {state.editorMessage}
        </p>
      )}
      <form
        className="project-filter-bar"
        onSubmit={(event) => {
          event.preventDefault()
          go({ ...query, q: search, page: 1 })
        }}
      >
        <label className="project-filter-search">
          <span className="field-label">Tìm công việc</span>
          <span className="relative mt-2 block">
            <MagnifyingGlassIcon className="project-search-icon" aria-hidden="true" />
            <input
              name="task_search"
              className="field w-full pl-10"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Mã hoặc tên công việc"
            />
          </span>
        </label>
        <label className="project-filter-group">
          <span className="field-label">Nhóm công việc</span>
          <select
            className="field mt-2 w-full"
            value={query.groupId ?? ""}
            disabled={locked}
            onChange={(event) => {
              let nextId: number | undefined
              if (event.target.value) nextId = Number(event.target.value)
              go({ ...query, groupId: nextId, page: 1 })
            }}
          >
            <option value="">Tất cả nhóm</option>
            {state.groups?.map((group) => (
              <option key={group.task_group_id} value={group.task_group_id}>
                {group.group_name}
              </option>
            ))}
          </select>
        </label>
        <Button type="submit" variant="outline" disabled={locked}>
          Tìm kiếm
        </Button>
      </form>
      {project.permissions.edit_structure && state.groups && state.groups.length > 0 && (
        <details className="project-group-manager">
          <summary className="cursor-pointer text-sm font-medium">
            Quản lý nhóm công việc ({state.groups.length})
          </summary>
          <ul className="mt-3 max-h-72 space-y-2 overflow-y-auto">
            {state.groups.map((group) => (
              <li
                key={group.task_group_id}
                className="flex items-start justify-between gap-3 border-t border-border pt-3"
              >
                <div className="min-w-0">
                  <strong className="break-words text-sm font-medium">{group.group_name}</strong>
                  {group.description && (
                    <p className="mt-1 whitespace-pre-wrap break-words text-xs text-muted-foreground">
                      {group.description}
                    </p>
                  )}
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={locked}
                  onClick={(event) => {
                    editorTrigger.current = event.currentTarget
                    resource.openGroup(group)
                  }}
                  aria-label={`Sửa nhóm ${group.group_name}`}
                >
                  Sửa
                </Button>
              </li>
            ))}
          </ul>
        </details>
      )}
      {state.phase === "loading" && (
        <p role="status" className="text-sm">
          Đang tải công việc…
        </p>
      )}
      {state.tasks && (
        <div className="project-results">
          <div className="project-results-heading">
            <h3 className="text-sm font-semibold">Danh sách công việc</h3>
            <span className="text-xs text-muted-foreground">
              {state.tasks.total} công việc theo bộ lọc hiện hành
            </span>
          </div>
          <div
            className="project-table-scroll"
            role="region"
            aria-label="Bảng công việc, cuộn ngang để xem đầy đủ"
            tabIndex={0}
          >
            <table className="project-table task-table w-full min-w-[700px] text-left text-sm">
              <caption className="sr-only">Danh sách công việc trong dự án</caption>
              <thead>
                <tr className="table-heading">
                  <th scope="col" className="p-4">
                    Công việc
                  </th>
                  <th scope="col" className="p-4">
                    Nhóm
                  </th>
                  <th scope="col" className="p-4">
                    Trạng thái
                  </th>
                  <th scope="col" className="p-4">
                    Ước lượng
                  </th>
                </tr>
              </thead>
              <tbody>
                {state.tasks.items.map((task) => (
                  <tr key={task.task_id} className="border-t border-border">
                    <td className="p-4">
                      <button
                        type="button"
                        className="task-name-button"
                        aria-label={`${task.task_code} · ${task.task_name}`}
                        onClick={(event) => {
                          detailTrigger.current = event.currentTarget
                          go(query, task.task_id)
                        }}
                      >
                        <span className="project-task-mark" aria-hidden="true">
                          <ListBulletIcon />
                        </span>
                        <span>
                          {task.task_name}
                          <span className="mt-1 block font-mono text-xs font-normal text-muted-foreground">
                            {task.task_code}
                          </span>
                        </span>
                      </button>
                    </td>
                    <td className="p-4">
                      <span className="project-group-label">{task.group_name}</span>
                    </td>
                    <td className="p-4">
                      <span className="project-status" data-status={task.status}>
                        {taskStatuses[task.status as keyof typeof taskStatuses]}
                      </span>
                    </td>
                    <td className="p-4 tabular-nums">{task.estimate_hours} giờ</td>
                  </tr>
                ))}
              </tbody>
            </table>
            {!state.tasks.items.length && (
              <p className="project-empty text-sm text-muted-foreground">
                Không có công việc phù hợp. Thử thay đổi bộ lọc hoặc tạo công việc khi được phép.
              </p>
            )}
          </div>
          <div className="project-pagination">
            <p>
              Trang {query.page} · {state.tasks.total} công việc
            </p>
            <div className="flex gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={locked || query.page <= 1}
                onClick={() => go({ ...query, page: query.page - 1 })}
              >
                Trang trước
              </Button>
              <Button
                size="sm"
                variant="outline"
                disabled={locked || query.page * query.pageSize >= state.tasks!.total}
                onClick={() => go({ ...query, page: query.page + 1 })}
              >
                Trang sau
              </Button>
            </div>
          </div>
        </div>
      )}
      {parsed.taskId !== undefined && !state.editor && (
        <ServerTaskDetail
          detail={state.detail}
          loading={state.detailLoading}
          message={state.detailMessage}
          canEdit={project.permissions.edit_structure && !locked}
          onEdit={() => {
            editorTrigger.current = detailEditTrigger.current
            void resource.openTask(parsed.taskId)
          }}
          onClose={closeDetail}
          onReload={() => {
            if (parsed.taskId !== undefined) void resource.loadDetail(parsed.taskId, true)
          }}
          editButtonRef={detailEditTrigger}
          onCloseAutoFocus={restoreDetailFocus}
        />
      )}
      {state.editor && project.permissions.edit_structure && (
        <ServerStructureEditor
          project={project}
          resource={resource}
          state={state}
          busy={busy}
          query={query}
          onCloseAutoFocus={restoreEditorFocus}
          onReconcile={() => {
            void resource.reconcile(query)
          }}
        />
      )}
    </section>
  )
}

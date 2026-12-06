import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import { PlusIcon } from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import type { AuthSession } from "../session/auth-session"
import {
  createProjectApi,
  projectStatusLabels,
  projectStatuses,
  trimProjectText,
  validProjectText,
  type ProjectQuery,
} from "./project-api"
import { createProjectListResource } from "./project-resource"
import { parseProjectLocation, projectListUrl } from "./project-location"
import { ServerProjectCreateDialog } from "./ServerProjectCreateDialog"

export function ServerProjects({
  session,
  busy,
  onDirtyChange,
}: {
  session: AuthSession
  busy: boolean
  onDirtyChange?: (dirty: boolean) => void
}) {
  const location = useLocation(),
    navigate = useNavigate()
  const parsed = useMemo(
    () => parseProjectLocation(location.pathname, location.search, location.hash),
    [location.pathname, location.search, location.hash],
  )
  const resource = useMemo(() => createProjectListResource(createProjectApi(), session), [session])
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  let initialSearch = ""
  if (parsed?.kind === "list") initialSearch = parsed.query.q
  const [search, setSearch] = useState(initialSearch),
    [searchError, setSearchError] = useState("")
  useEffect(() => {
    setSearch(initialSearch)
    setSearchError("")
  }, [initialSearch])
  const returnFocus = useRef<HTMLElement | null>(null)
  useEffect(() => resource.connect(), [resource])
  let query: ProjectQuery | undefined
  if (parsed?.kind === "list") query = parsed.query
  useEffect(() => {
    if (query) void resource.load(query, { reconcile: false })
  }, [resource, query])
  const draft = state.editor
  let dirty = false
  if (draft)
    dirty = Boolean(
      draft.project_code ||
      draft.project_name ||
      draft.pm_employee_id ||
      draft.start_date ||
      draft.planned_end_date ||
      draft.description ||
      draft.note ||
      draft.priority !== "MEDIUM",
    )
  useEffect(() => {
    onDirtyChange?.(dirty)
    return () => onDirtyChange?.(false)
  }, [dirty, onDirtyChange])
  useEffect(() => {
    if (!dirty) return
    const leaving = (event: BeforeUnloadEvent) => {
      event.preventDefault()
      event.returnValue = ""
    }
    window.addEventListener("beforeunload", leaving)
    return () => window.removeEventListener("beforeunload", leaving)
  }, [dirty])
  if (!query)
    return (
      <section>
        <h1 className="text-2xl font-semibold">Đường dẫn dự án chưa hợp lệ</h1>
        <Link to="/projects" className="mt-4 inline-block underline">
          Về danh sách dự án
        </Link>
      </section>
    )
  function go(next: ProjectQuery) {
    void navigate(projectListUrl(next))
  }
  const page = state.page
  const locked = busy || state.saving || state.denied
  return (
    <section className="space-y-5">
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="eyebrow">DỰ ÁN</p>
          <h1
            id="projects-heading"
            tabIndex={-1}
            className="mt-2 text-2xl font-semibold outline-none"
          >
            Dự án
          </h1>
          <p className="mt-2 text-sm text-muted-foreground">
            Thông tin và trách nhiệm theo từng dự án.
          </p>
        </div>
        {page?.can_create_project && (
          <Button
            disabled={locked || state.mustReload || state.phase !== "ready"}
            onClick={() => {
              returnFocus.current = document.activeElement as HTMLElement
              void resource.openCreate()
            }}
          >
            <PlusIcon />
            Tạo dự án
          </Button>
        )}
      </header>
      <form
        className="flex flex-wrap items-end gap-3"
        onSubmit={(event) => {
          event.preventDefault()
          const q = trimProjectText(search)
          if (!validProjectText(q) || [...q].length > 150) {
            setSearchError("Từ khóa tối đa 150 ký tự hợp lệ.")
            return
          }
          setSearchError("")
          go({ ...query, q, page: 1 })
        }}
      >
        <div className="w-full sm:w-72">
          <label htmlFor="projects-search" className="field-label">
            Tìm tên hoặc mã dự án
          </label>
          <input
            id="projects-search"
            className="mt-2 w-full rounded-md border border-border bg-white px-3 py-2 text-sm"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
          {searchError && (
            <p role="alert" className="mt-1 text-xs text-destructive">
              {searchError}
            </p>
          )}
        </div>
        <div>
          <label htmlFor="projects-status" className="field-label">
            Trạng thái
          </label>
          <select
            id="projects-status"
            className="mt-2 w-full rounded-md border border-border bg-white px-3 py-2 text-sm"
            value={query.status ?? ""}
            onChange={(event) => {
              const next: ProjectQuery = { ...query, page: 1 }
              delete next.status
              if (event.target.value) next.status = event.target.value as ProjectQuery["status"]
              go(next)
            }}
          >
            <option value="">Tất cả</option>
            {projectStatuses.map((status) => (
              <option key={status} value={status}>
                {projectStatusLabels[status]}
              </option>
            ))}
          </select>
        </div>
        <Button type="submit" variant="outline" disabled={locked}>
          Tìm kiếm
        </Button>
      </form>
      {state.message && (
        <p role="status" className="text-sm">
          {state.message}
        </p>
      )}
      {state.mustReload && (
        <p role="alert" className="text-sm">
          Cần tải lại danh sách và đối soát mã dự án trước khi tạo thêm.
        </p>
      )}
      {state.phase === "loading" && (
        <p role="status" className="text-sm text-muted-foreground">
          Đang tải dự án…
        </p>
      )}
      {page && (
        <>
          <div className="overflow-x-auto rounded-lg border border-border bg-white">
            <table className="w-full min-w-[760px] text-left text-sm">
              <thead>
                <tr className="table-heading">
                  <th className="p-4">Dự án</th>
                  <th className="p-4">Trạng thái</th>
                  <th className="p-4">PM / PTCM</th>
                  <th className="p-4">Tiến độ nghiệm thu</th>
                  <th className="p-4">Kết thúc dự kiến</th>
                </tr>
              </thead>
              <tbody>
                {page.items.map((project) => {
                  let progress = "Chưa có dữ liệu",
                    lead = "Chưa chỉ định PTCM"
                  if (project.progress.percent !== null)
                    progress = `${project.progress.percent}% (${project.progress.done_or_closed}/${project.progress.total_effective})`
                  if (project.technical_lead) lead = project.technical_lead.fullname
                  return (
                    <tr key={project.project_id} className="border-t border-border">
                      <td className="p-4">
                        <Link
                          to={`/projects/${project.project_id}`}
                          className="font-medium underline-offset-4 hover:underline"
                        >
                          {project.project_name}
                        </Link>
                        <p className="mt-1 text-xs text-muted-foreground">{project.project_code}</p>
                      </td>
                      <td className="p-4">{projectStatusLabels[project.status]}</td>
                      <td className="p-4">
                        <p>{project.pm.fullname}</p>
                        <p className="mt-1 text-xs text-muted-foreground">{lead}</p>
                      </td>
                      <td className="p-4">{progress}</td>
                      <td className="p-4 tabular-nums">{project.planned_end_date}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
            {page.items.length === 0 && (
              <p className="p-6 text-sm text-muted-foreground">
                Không có dự án phù hợp với bộ lọc và quyền hiện hành.
              </p>
            )}
          </div>
          <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
            <p>
              Trang {page.page} · {page.total} dự án
            </p>
            <div className="flex gap-2">
              <Button
                variant="outline"
                disabled={locked || page.page <= 1}
                onClick={() => go({ ...query, page: query.page - 1 })}
              >
                Trang trước
              </Button>
              <Button
                variant="outline"
                disabled={locked || page.page * page.page_size >= page.total}
                onClick={() => go({ ...query, page: query.page + 1 })}
              >
                Trang sau
              </Button>
            </div>
          </div>
        </>
      )}
      <Button
        variant="outline"
        disabled={busy || state.saving}
        onClick={() => {
          void resource.load(query)
          document.getElementById("projects-heading")?.focus()
        }}
      >
        Tải lại danh sách
      </Button>
      {state.editor && (
        <ServerProjectCreateDialog
          resource={resource}
          busy={busy}
          onCreated={(id) => {
            void navigate(`/projects/${id}`)
          }}
          onReconcile={() => {
            void resource.load(query)
          }}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            returnFocus.current?.focus()
          }}
        />
      )}
    </section>
  )
}

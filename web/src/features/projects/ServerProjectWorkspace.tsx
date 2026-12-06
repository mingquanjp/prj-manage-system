import { useEffect, useMemo, useSyncExternalStore, type ReactNode } from "react"
import { Link, useLocation } from "react-router"
import { Button } from "@/components/ui/button"
import type { AuthSession } from "../session/auth-session"
import { createProjectApi } from "./project-api"
import { createProjectDetailResource } from "./project-resource"
import { parseProjectLocation } from "./project-location"
import { ServerProjectStructure } from "./ServerProjectStructure"
import { ServerProjectOverview } from "./ServerProjectOverview"

export function ServerProjectWorkspace({
  session,
  busy,
  onDirtyChange,
}: {
  session: AuthSession
  busy: boolean
  onDirtyChange?: (dirty: boolean) => void
}) {
  const location = useLocation()
  const parsed = parseProjectLocation(location.pathname, location.search, location.hash)
  if (!parsed || parsed.kind !== "detail")
    return (
      <section className="space-y-4 rounded-xl border border-border bg-white p-6">
        <h1 className="text-2xl font-semibold">Đường dẫn dự án chưa hợp lệ</h1>
        <Button asChild variant="outline">
          <Link to="/projects">Về danh sách dự án</Link>
        </Button>
      </section>
    )
  return (
    <ProjectWorkspaceContent
      key={parsed.projectId}
      projectId={parsed.projectId}
      view={parsed.view}
      session={session}
      busy={busy}
      onDirtyChange={onDirtyChange}
    />
  )
}

function ProjectWorkspaceContent({
  projectId,
  view,
  session,
  busy,
  onDirtyChange,
}: {
  projectId: number
  view: "overview" | "structure"
  session: AuthSession
  busy: boolean
  onDirtyChange?: (dirty: boolean) => void
}) {
  const location = useLocation()
  const resource = useMemo(
    () => createProjectDetailResource(createProjectApi(), session, projectId),
    [session, projectId],
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  useEffect(() => {
    const disconnect = resource.connect()
    void resource.load()
    function refresh() {
      const current = resource.getSnapshot()
      if (!current.saving && !current.mustReload) void resource.load({ reconcile: false })
    }
    window.addEventListener("focus", refresh)
    window.addEventListener("pageshow", refresh)
    return () => {
      window.removeEventListener("focus", refresh)
      window.removeEventListener("pageshow", refresh)
      disconnect()
    }
  }, [resource])
  useEffect(() => {
    if (view !== "overview") resource.closeAppointment()
  }, [resource, view])
  const project = state.project
  let content: ReactNode
  if (!project) {
    let message = "Đang tải thông tin dự án…"
    if (state.message) message = state.message
    content = (
      <section
        className="space-y-4 rounded-xl border border-border bg-white p-6"
        aria-busy={state.phase === "loading"}
      >
        <h1 className="text-2xl font-semibold">Thông tin dự án</h1>
        <p role="status">{message}</p>
        {state.phase !== "loading" && !state.denied && (
          <Button
            variant="outline"
            onClick={() => {
              void resource.load()
            }}
          >
            Tải lại thông tin
          </Button>
        )}
      </section>
    )
  } else if (view === "structure" && !project.permissions.read_structure) {
    content = (
      <section className="rounded-xl border border-border bg-white p-6">
        <h2 className="section-title">Bạn không có quyền xem cấu trúc dự án</h2>
        <p className="mt-3 text-sm text-muted-foreground">
          Chỉ quản lý dự án hoặc người phụ trách chuyên môn hiện hành được xem nhóm và công việc.
        </p>
      </section>
    )
  } else if (view === "structure") {
    content = (
      <ServerProjectStructure
        project={project}
        session={session}
        busy={busy || state.phase !== "ready"}
        onProjectRefresh={() => {
          void resource.load({ reconcile: false })
        }}
        onDirtyChange={onDirtyChange}
      />
    )
  } else
    content = (
      <ServerProjectOverview
        resource={resource}
        busy={busy || state.phase !== "ready"}
        onDirtyChange={onDirtyChange}
      />
    )
  let overviewCurrent: "page" | undefined
  let structureCurrent: "page" | undefined
  if (view === "overview") overviewCurrent = "page"
  else structureCurrent = "page"
  const params = new URLSearchParams(location.search)
  params.set("view", "overview")
  const overview = `/projects/${projectId}?${params}`
  params.set("view", "structure")
  const structure = `/projects/${projectId}?${params}`
  return (
    <section className="min-w-0 space-y-5">
      <Link
        to="/projects"
        className="text-sm text-muted-foreground underline-offset-4 hover:underline"
      >
        ← Danh sách dự án
      </Link>
      {project && (
        <>
          <header>
            <p className="eyebrow">DỰ ÁN · {project.project_code}</p>
            <h1 className="mt-2 break-words text-2xl font-semibold">{project.project_name}</h1>
          </header>
          <nav aria-label="Nội dung dự án" className="flex flex-wrap gap-2">
            <Link to={overview} className="filter-chip" aria-current={overviewCurrent}>
              Thông tin dự án
            </Link>
            {project.permissions.read_structure && (
              <Link to={structure} className="filter-chip" aria-current={structureCurrent}>
                Nhóm và công việc
              </Link>
            )}
          </nav>
        </>
      )}
      {project && view === "structure" && state.phase === "error" && (
        <div role="alert" className="space-y-3 rounded-lg border border-border bg-white p-4">
          <p className="text-sm">{state.message} Hãy tải lại thông tin trước khi lưu thay đổi.</p>
          <Button
            variant="outline"
            onClick={() => {
              void resource.load()
            }}
          >
            Tải lại thông tin
          </Button>
        </div>
      )}
      {content}
    </section>
  )
}

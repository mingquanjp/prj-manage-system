import { Link, Navigate, useLocation } from "react-router"
import {
  ArchiveIcon,
  ExitIcon,
  PersonIcon,
  BackpackIcon,
  ReaderIcon,
  FileTextIcon,
  LayersIcon,
  CheckCircledIcon,
  GearIcon,
  IdCardIcon,
  HamburgerMenuIcon,
} from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import type { Principal } from "./auth-api"
import type { AuthSession } from "./auth-session"
import {
  canManageAccounts,
  canReviewServerProfiles,
  canManageCatalogs,
  canManageSkillCatalogs,
  canReviewServerSkills,
  canReadCatalogs,
  catalogKindAt,
  serverHome,
} from "./server-navigation"
import { ServerAdministrativeProfiles } from "../profiles/ServerAdministrativeProfiles"
import { ServerProfileReviews } from "../profiles/ServerProfileReviews"
import { ServerPersonalProfile } from "../profiles/ServerPersonalProfile"
import { ServerAccounts } from "../accounts/ServerAccounts"
import { ServerCatalogs } from "../organization/ServerCatalogs"
import { ServerPersonalSkills } from "../skills/ServerPersonalSkills"
import { ServerSkillReviews } from "../skills/ServerSkillReviews"
import { ServerSkillCatalogs } from "../skill-catalog/ServerSkillCatalogs"
import { skillCatalogKindAt } from "../skill-catalog/skill-catalog-location"
import { useEffect, useMemo, useState, useSyncExternalStore, type ReactNode } from "react"
import { ServerProjects } from "../projects/ServerProjects"
import { ServerProjectWorkspace } from "../projects/ServerProjectWorkspace"
import { createPersonnelAccess } from "./personnel-access"
import { createPersonnelApi } from "../personnel/personnel-api"
import { ServerPersonnelDirectory } from "../personnel/ServerPersonnelDirectory"
import { ServerMyTasks } from "../personal-work/ServerMyTasks"
import { ServerNotificationMenu } from "../notifications/ServerNotificationMenu"

export function ServerWorkspace({
  principal,
  session,
  busy,
  message,
}: {
  principal: Principal
  session: AuthSession
  busy: boolean
  message: string
}) {
  const location = useLocation()
  const [navigationOpen, setNavigationOpen] = useState(false)
  const [projectDirty, setProjectDirty] = useState(false)
  const [notificationVersion, setNotificationVersion] = useState(0)
  const refreshNotifications = () => setNotificationVersion((version) => version + 1)
  const personnelAccess = useMemo(() => {
    const api = createPersonnelApi()
    return createPersonnelAccess(session, (signal) =>
      api.list({ q: "", page: 1, pageSize: 1 }, signal),
    )
  }, [session])
  const access = useSyncExternalStore(personnelAccess.subscribe, personnelAccess.getSnapshot)
  useEffect(() => {
    const disconnect = personnelAccess.connect()
    void personnelAccess.load()
    return disconnect
  }, [personnelAccess])
  const directoryPage = location.pathname === "/personnel"
  let directoryClass = "filter-chip"
  let directoryCurrent: "page" | undefined
  if (directoryPage) {
    directoryClass += " filter-active"
    directoryCurrent = "page"
  }
  const home = serverHome(principal)
  const kind = catalogKindAt(location.pathname)
  const skillKind = skillCatalogKindAt(location.pathname)
  let skillMenuClass = "filter-chip"
  let skillMenuCurrent: "page" | undefined
  if (skillKind) {
    skillMenuClass += " filter-active"
    skillMenuCurrent = "page"
  }
  let skillReviewsMenuClass = "filter-chip"
  let skillReviewsMenuCurrent: "page" | undefined
  if (location.pathname === "/skill-reviews") {
    skillReviewsMenuClass += " filter-active"
    skillReviewsMenuCurrent = "page"
  }
  if (
    location.pathname === "/profile" &&
    (location.hash ||
      [...new URLSearchParams(location.search).keys()].some((key) => key !== "request_id") ||
      new URLSearchParams(location.search).getAll("request_id").length > 1)
  )
    return <Navigate to="/profile" replace />
  if (location.pathname === "/organization")
    return <Navigate to="/organization/departments" replace />
  if (
    location.pathname === "/login" ||
    location.pathname === "/change-password" ||
    location.pathname === "/"
  )
    return <Navigate to={home} replace />
  const reviewsPage =
    location.pathname === "/personnel/profile-requests" ||
    location.pathname.startsWith("/personnel/profile-requests/")
  const personnelPage =
    location.pathname === "/personnel/employees" ||
    location.pathname.startsWith("/personnel/employees/")
  const skillReviewsPage = location.pathname === "/skill-reviews"
  const accountsPage = location.pathname === "/accounts"
  const denied =
    ((reviewsPage || personnelPage) && !canReviewServerProfiles(principal)) ||
    (!!kind && !canReadCatalogs(principal)) ||
    (!!skillKind && !canManageSkillCatalogs(principal)) ||
    (skillReviewsPage && !canReviewServerSkills(principal)) ||
    (accountsPage && !canManageAccounts(principal))
  const projectsPage =
    location.pathname === "/projects" || location.pathname.startsWith("/projects/")
  let projectsClass = "filter-chip"
  let projectsCurrent: "page" | undefined
  if (projectsPage) {
    projectsClass += " filter-active"
    projectsCurrent = "page"
  }
  const personalSkillsPage = location.pathname === "/skills"
  let personalSkillsClass = "filter-chip"
  let personalSkillsCurrent: "page" | undefined
  if (personalSkillsPage) {
    personalSkillsClass += " filter-active"
    personalSkillsCurrent = "page"
  }
  const myTasksPage = location.pathname === "/my-tasks"
  let myTasksClass = "filter-chip"
  let myTasksCurrent: "page" | undefined
  if (myTasksPage) {
    myTasksClass += " filter-active"
    myTasksCurrent = "page"
  }
  const profilePage = location.pathname === "/profile"
  let content: ReactNode
  if (projectsPage) {
    if (location.pathname === "/projects")
      content = (
        <ServerProjects
          key={principal.user_id}
          session={session}
          busy={busy}
          onDirtyChange={setProjectDirty}
        />
      )
    else
      content = (
        <ServerProjectWorkspace
          key={principal.user_id}
          session={session}
          busy={busy}
          onDirtyChange={setProjectDirty}
        />
      )
  } else if (myTasksPage) {
    content = (
      <ServerMyTasks
        key={`${principal.user_id}:${principal.employee_id}`}
        session={session}
        busy={busy}
        onDirtyChange={setProjectDirty}
      />
    )
  } else if (directoryPage) {
    if (access.phase === "allowed") {
      content = <ServerPersonnelDirectory session={session} onAccessDenied={personnelAccess.deny} />
    } else {
      let description = "Đang kiểm tra quyền tra cứu nhân sự…"
      if (access.phase === "denied")
        description = "Chỉ người đang quản lý dự án hoặc phụ trách chuyên môn được tra cứu nhân sự."
      else if (access.phase === "error") description = access.message
      content = (
        <section className="space-y-4 rounded-xl border border-border bg-white p-6">
          <h1 className="text-2xl font-semibold">Tra cứu nhân sự</h1>
          <p role="status">{description}</p>
          {access.phase !== "loading" && (
            <Button
              variant="outline"
              onClick={() => {
                void personnelAccess.load()
              }}
            >
              Kiểm tra lại quyền tra cứu
            </Button>
          )}
        </section>
      )
    }
  } else if (personalSkillsPage) {
    content = (
      <ServerPersonalSkills
        key={principal.user_id}
        session={session}
        busy={busy}
        onMutation={refreshNotifications}
      />
    )
  } else if (skillReviewsPage && !denied) {
    content = (
      <ServerSkillReviews
        key={principal.user_id}
        session={session}
        busy={busy}
        onMutation={refreshNotifications}
      />
    )
  } else if (skillKind && !denied) {
    content = (
      <ServerSkillCatalogs
        key={`${principal.user_id}:${skillKind}:${location.search}`}
        kind={skillKind}
        session={session}
        busy={busy}
      />
    )
  } else if (personnelPage && !denied) {
    content = (
      <ServerAdministrativeProfiles
        key={`${principal.user_id}:${location.pathname}:${location.search}`}
        session={session}
        busy={busy}
      />
    )
  } else if (reviewsPage && !denied) {
    content = (
      <ServerProfileReviews
        key={`${principal.user_id}:${location.pathname}:${location.search}`}
        session={session}
        busy={busy}
        onMutation={refreshNotifications}
      />
    )
  } else if (profilePage) {
    content = (
      <ServerPersonalProfile
        principal={principal}
        session={session}
        busy={busy}
        onMutation={refreshNotifications}
      />
    )
  } else if (accountsPage && !denied) {
    content = <ServerAccounts key={principal.user_id} session={session} busy={busy} />
  } else if (kind && !denied) {
    content = (
      <ServerCatalogs
        key={`${kind}:${location.search}`}
        kind={kind}
        canWrite={canManageCatalogs(principal)}
        session={session}
        busy={busy}
      />
    )
  } else {
    let title = "Chức năng chưa được kết nối"
    let description = "Dữ liệu của chức năng này chưa được kết nối với hệ thống."
    if (denied) {
      title = "Bạn không có quyền truy cập"
      if (skillReviewsPage)
        description = "Xét duyệt kỹ năng chỉ dành cho Giám đốc. Quyền được xác nhận từ máy chủ."
      else if (skillKind)
        description =
          "Quản lý danh mục kỹ năng chỉ dành cho Giám đốc. Quyền được xác nhận từ máy chủ."
      else if (reviewsPage || personnelPage)
        description = "Quản lý hồ sơ nhân sự chỉ dành cho HR. Quyền được xác nhận từ máy chủ."
      else if (accountsPage)
        description =
          "Quản lý tài khoản chỉ dành cho Quản trị viên. Quyền được xác nhận từ máy chủ."
      else
        description =
          "Danh mục tổ chức chỉ dành cho HR hoặc Quản trị viên. Quyền được xác nhận từ máy chủ."
    }
    content = (
      <section className="rounded-xl border border-border bg-white p-6">
        <h1 className="text-2xl font-semibold">{title}</h1>
        <p className="mt-3 text-sm leading-6 text-muted-foreground">{description}</p>
        <p className="mt-5 text-sm">
          Vai trò hệ thống:{" "}
          {principal.system_roles
            .map((role) => ({ ADMIN: "Quản trị viên", HR: "HR", DIRECTOR: "Giám đốc" })[role])
            .join(", ") || "Nhân viên"}
        </p>
        <Button asChild variant="outline" className="mt-5">
          <Link to={home}>Về màn chính</Link>
        </Button>
      </section>
    )
  }
  return (
    <div
      className="server-workspace min-h-dvh bg-background text-foreground"
      onClickCapture={(event) => {
        if (!projectDirty || !(event.target instanceof Element)) return
        const link = event.target.closest("a[href]")
        // Liên kết bỏ qua điều hướng chỉ chuyển focus, không rời bản nháp.
        if (link?.getAttribute("href") === "#server-main") return
        if (!(link instanceof HTMLAnchorElement) || link.href === window.location.href) return
        if (!window.confirm("Bỏ các thay đổi chưa lưu để chuyển màn?")) {
          event.preventDefault()
          event.stopPropagation()
        }
      }}
    >
      <a
        className="server-skip-link"
        href="#server-main"
        onClick={(event) => {
          event.preventDefault()
          document.getElementById("server-main")?.focus()
        }}
      >
        Đến nội dung chính
      </a>
      <header className="server-topbar">
        <div className="flex items-center gap-3">
          <button
            type="button"
            className="server-menu-toggle"
            aria-label="Mở hoặc thu gọn điều hướng"
            aria-expanded={navigationOpen}
            aria-controls="server-navigation"
            onClick={() => setNavigationOpen(!navigationOpen)}
          >
            <HamburgerMenuIcon className="size-5" />
          </button>
          <Link to={home} className="server-brand">
            <span className="server-brand-mark">
              <ArchiveIcon className="size-5" />
            </span>
            TaskAssign
          </Link>
        </div>
        <div className="server-session-controls">
          <ServerNotificationMenu
            principal={principal}
            session={session}
            busy={busy}
            refreshVersion={notificationVersion}
          />
          <div className="server-session-person">
            <span className="font-medium">{principal.fullname}</span>
            <span className="text-xs text-muted-foreground">{principal.employee_code}</span>
          </div>
          <Button
            variant="ghost"
            size="sm"
            disabled={busy}
            onClick={() => {
              if (projectDirty && !window.confirm("Bỏ các thay đổi chưa lưu và đăng xuất?")) return
              void session.logout()
            }}
          >
            <ExitIcon />
            <span className="sr-only sm:not-sr-only">{busy ? "Đang kiểm tra…" : "Đăng xuất"}</span>
          </Button>
        </div>
      </header>
      <div className="server-layout">
        <aside className="server-sidebar" data-open={navigationOpen}>
          <nav
            id="server-navigation"
            aria-label="Điều hướng máy chủ"
            onClick={(event) => {
              if (event.target instanceof Element && event.target.closest("a")) {
                setNavigationOpen(false)
                document.getElementById("server-main")?.focus()
              }
            }}
          >
            <p className="server-nav-label">Không gian làm việc</p>
            <Link
              className={`filter-chip ${profilePage ? "filter-active" : ""}`}
              aria-current={profilePage ? "page" : undefined}
              to="/profile"
            >
              <PersonIcon aria-hidden="true" />
              Hồ sơ của tôi
            </Link>
            <Link to="/projects" className={projectsClass} aria-current={projectsCurrent}>
              <BackpackIcon aria-hidden="true" />
              Dự án
            </Link>
            <Link to="/my-tasks" className={myTasksClass} aria-current={myTasksCurrent}>
              <CheckCircledIcon aria-hidden="true" />
              Việc của tôi
            </Link>
            <Link to="/skills" className={personalSkillsClass} aria-current={personalSkillsCurrent}>
              <ReaderIcon aria-hidden="true" />
              Kỹ năng của tôi
            </Link>
            {access.phase === "allowed" && (
              <Link to="/personnel" className={directoryClass} aria-current={directoryCurrent}>
                <IdCardIcon aria-hidden="true" /> Tra cứu nhân sự
              </Link>
            )}
            {access.phase === "error" && (
              <div className="space-y-2 px-3 text-xs text-muted-foreground">
                <p role="status">{access.message}</p>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    void personnelAccess.load()
                  }}
                >
                  Kiểm tra lại quyền tra cứu
                </Button>
              </div>
            )}
            {(canReviewServerProfiles(principal) ||
              canManageCatalogs(principal) ||
              canReviewServerSkills(principal) ||
              canManageSkillCatalogs(principal) ||
              canManageAccounts(principal)) && <p className="server-nav-label mt-6">Quản lý</p>}
            {canReviewServerProfiles(principal) && (
              <Link
                to="/personnel/employees"
                aria-current={personnelPage ? "page" : undefined}
                className={`filter-chip ${personnelPage ? "filter-active" : ""}`}
              >
                <IdCardIcon aria-hidden="true" />
                Hồ sơ nhân sự
              </Link>
            )}
            {canReviewServerProfiles(principal) && (
              <Link
                to="/personnel/profile-requests"
                aria-current={reviewsPage ? "page" : undefined}
                className={`filter-chip ${reviewsPage ? "filter-active" : ""}`}
              >
                <FileTextIcon aria-hidden="true" />
                Đề nghị hồ sơ
              </Link>
            )}
            {canManageCatalogs(principal) && (
              <Link
                className={`filter-chip ${kind ? "filter-active" : ""}`}
                aria-current={kind ? "page" : undefined}
                to="/organization/departments"
              >
                <LayersIcon aria-hidden="true" />
                Danh mục tổ chức
              </Link>
            )}
            {canReviewServerSkills(principal) && (
              <Link
                to="/skill-reviews"
                className={skillReviewsMenuClass}
                aria-current={skillReviewsMenuCurrent}
              >
                <CheckCircledIcon aria-hidden="true" />
                Xét duyệt kỹ năng
              </Link>
            )}
            {canManageSkillCatalogs(principal) && (
              <Link
                className={skillMenuClass}
                aria-current={skillMenuCurrent}
                to="/skill-catalogs/skills"
              >
                <LayersIcon aria-hidden="true" />
                Danh mục kỹ năng
              </Link>
            )}
            {canManageAccounts(principal) && (
              <Link
                className={`filter-chip ${accountsPage ? "filter-active" : ""}`}
                aria-current={accountsPage ? "page" : undefined}
                to="/accounts"
              >
                <GearIcon aria-hidden="true" />
                Tài khoản
              </Link>
            )}
          </nav>
        </aside>
        <main id="server-main" tabIndex={-1} className="server-main min-w-0">
          {message && (
            <p role="alert" className="mb-4 rounded-lg bg-accent p-3 text-sm">
              {message}
            </p>
          )}
          {busy && (
            <p role="status" className="mb-3 text-xs text-muted-foreground">
              Đang kiểm tra với máy chủ…
            </p>
          )}
          {content}
        </main>
      </div>
    </div>
  )
}

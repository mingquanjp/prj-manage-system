import { useEffect, useState, useSyncExternalStore, type ReactNode } from "react"
import { Navigate, useLocation } from "react-router"
import { ArchiveIcon, ExitIcon } from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import { createAuthApi } from "./auth-api"
import { createAuthSession } from "./auth-session"
import { ServerWorkspace } from "./ServerWorkspace"
import { PasswordChangeForm } from "./PasswordChangeForm"
import { FeedbackMessage, SuccessToast } from "@/components/feedback/FeedbackMessage"
import "./server-session.css"

function Frame({ children }: { children: ReactNode }) {
  return (
    <main className="server-session">
      <div className="session-container">
        <div className="session-brand">
          <span className="session-brand-mark">
            <ArchiveIcon aria-hidden="true" />
          </span>
          <span>TaskAssign</span>
        </div>
        <section className="session-card">{children}</section>
        <p className="session-footer">Quản lý dự án và công việc nội bộ</p>
      </div>
    </main>
  )
}

export function ServerSession() {
  const [session] = useState(() => createAuthSession(createAuthApi()))
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot)
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [validation, setValidation] = useState("")
  const [clock, setClock] = useState(Date.now)
  const location = useLocation()
  const waitSeconds = Math.max(0, Math.ceil((state.retryAt - clock) / 1000))

  useEffect(() => {
    void session.check()
    const check = () => {
      void session.refresh()
    }
    const visible = () => {
      if (document.visibilityState === "visible") check()
    }
    window.addEventListener("focus", check)
    window.addEventListener("pageshow", check)
    window.addEventListener("popstate", check)
    document.addEventListener("visibilitychange", visible)
    return () => {
      window.removeEventListener("focus", check)
      window.removeEventListener("pageshow", check)
      window.removeEventListener("popstate", check)
      document.removeEventListener("visibilitychange", visible)
    }
  }, [session])

  useEffect(() => {
    if (!state.retryAt) return
    const timer = window.setInterval(() => setClock(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [state.retryAt])

  // Không giữ input mật khẩu sau khi rời form, kể cả khi phiên được khôi phục ở tab khác.
  useEffect(() => {
    if (state.phase !== "signed-out") setPassword("")
  }, [state.phase])

  let message = state.message
  if (state.messageKind === "success") message = ""
  if (validation) message = validation
  let feedback: ReactNode = null
  if (message) feedback = <FeedbackMessage message={message} />
  let loginLabel = "Đăng nhập"
  if (state.busy) loginLabel = "Đang đăng nhập…"
  else if (waitSeconds > 0) loginLabel = `Thử lại sau ${waitSeconds}s`
  let logoutLabel = "Đăng xuất"
  if (state.busy) logoutLabel = "Đang xử lý…"
  else if (waitSeconds > 0) logoutLabel = `Thử lại sau ${waitSeconds}s`
  if (state.phase === "checking")
    return (
      <Frame>
        <h1 className="text-xl font-semibold">Đang kiểm tra phiên</h1>
        <p role="status" className="mt-3 text-sm text-muted-foreground">
          Vui lòng chờ trong giây lát…
        </p>
      </Frame>
    )
  if (state.phase === "password-uncertain")
    return (
      <Frame>
        <h1 className="text-xl font-semibold">Chưa xác nhận được kết quả</h1>
        {feedback}
        <p className="mt-3 text-sm leading-6 text-muted-foreground">
          Yêu cầu không được tự gửi lại. Việc đăng nhập giúp bạn kiểm tra mật khẩu nào đang có hiệu
          lực.
        </p>
        <Button className="mt-5" onClick={() => session.loginAfterUncertainChange()}>
          Về đăng nhập để kiểm tra
        </Button>
      </Frame>
    )
  if (state.phase === "unavailable")
    return (
      <Frame>
        <h1 className="text-xl font-semibold">Chưa thể xác nhận phiên</h1>
        {feedback}
        <p className="mt-3 text-sm leading-6 text-muted-foreground">
          Hãy kiểm tra kết nối rồi thử lại. Không có thao tác đăng nhập hoặc đăng xuất nào được tự
          gửi lại.
        </p>
        <Button
          className="mt-5"
          disabled={waitSeconds > 0}
          onClick={() => {
            setValidation("")
            void session.check()
          }}
        >
          Kiểm tra lại phiên{waitSeconds > 0 ? ` (${waitSeconds}s)` : ""}
        </Button>
      </Frame>
    )
  if (state.phase === "signed-out") {
    if (location.pathname !== "/login" || location.search || location.hash)
      return <Navigate to="/login" replace />
    return (
      <Frame>
        {state.messageKind === "success" && (
          <SuccessToast message={state.message} onDismiss={session.dismissSuccessMessage} />
        )}
        <p className="session-eyebrow">Chào mừng trở lại</p>
        <h1 className="text-2xl font-semibold">Đăng nhập</h1>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">
          Đăng nhập bằng tài khoản công ty để tiếp tục công việc.
        </p>
        {feedback}
        {waitSeconds > 0 && (
          <p role="status" className="mt-3 text-sm leading-6 text-muted-foreground">
            Đăng nhập đang được giới hạn tạm thời. Vui lòng chờ {waitSeconds} giây rồi thử lại.
            Không cần gửi lại liên tục hoặc đổi mật khẩu thêm.
          </p>
        )}
        <form
          className="mt-6 space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            if (!email.trim() || !password) {
              setValidation("Vui lòng nhập email và mật khẩu.")
              return
            }
            setValidation("")
            const input = password
            setPassword("")
            void session.login(email, input)
          }}
        >
          <div>
            <label htmlFor="auth-email" className="field-label">
              Email công ty
            </label>
            <input
              id="auth-email"
              name="email"
              className="session-input mt-2 w-full"
              type="email"
              autoComplete="username"
              required
              value={email}
              disabled={state.busy}
              onChange={(event) => {
                setEmail(event.target.value)
                setValidation("")
              }}
            />
          </div>
          <div>
            <label htmlFor="auth-password" className="field-label">
              Mật khẩu
            </label>
            <input
              id="auth-password"
              name="password"
              className="session-input mt-2 w-full"
              type="password"
              autoComplete="current-password"
              required
              value={password}
              disabled={state.busy}
              onChange={(event) => {
                setPassword(event.target.value)
                setValidation("")
              }}
            />
          </div>
          <Button
            type="submit"
            className="session-submit w-full"
            disabled={state.busy || waitSeconds > 0}
          >
            {loginLabel}
          </Button>
        </form>
        <p className="mt-5 text-xs leading-5 text-muted-foreground">
          Quên mật khẩu hoặc cần cấp tài khoản? Vui lòng liên hệ quản trị viên.
        </p>
      </Frame>
    )
  }
  const principal = state.principal!
  const limited = principal.must_change_password
  if (!limited)
    return (
      <ServerWorkspace
        key={`${principal.user_id}:${principal.employee_id}`}
        principal={principal}
        session={session}
        busy={state.busy}
        message={state.message}
      />
    )
  if (location.pathname !== "/change-password" || location.search || location.hash)
    return <Navigate to="/change-password" replace />
  return (
    <Frame>
      <h1 className="text-2xl font-semibold">Đổi mật khẩu lần đầu</h1>
      <p className="mt-2 text-sm leading-6 text-muted-foreground">
        Bạn cần đặt mật khẩu mới trước khi sử dụng các chức năng nghiệp vụ.
      </p>
      <dl className="mt-6 space-y-3 border-y border-border py-5 text-sm">
        <div>
          <dt className="field-label">Họ và tên</dt>
          <dd className="mt-1 break-words">{principal.fullname}</dd>
        </div>
        <div>
          <dt className="field-label">Mã nhân viên</dt>
          <dd className="mt-1">{principal.employee_code}</dd>
        </div>
      </dl>
      {feedback}
      <PasswordChangeForm
        busy={state.busy}
        waitSeconds={waitSeconds}
        issueCode={state.issueCode}
        onSubmit={(currentPassword, newPassword) => {
          setValidation("")
          void session.changePassword(currentPassword, newPassword)
        }}
      />
      <Button
        className="mt-5"
        disabled={state.busy || waitSeconds > 0}
        onClick={() => {
          setValidation("")
          void session.logout()
        }}
      >
        <ExitIcon />
        {logoutLabel}
      </Button>
    </Frame>
  )
}

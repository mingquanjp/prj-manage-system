import { AuthError } from "./auth-api.ts"
import type { AuthSession } from "./auth-session.ts"

type AccessState = { phase: "loading" | "allowed" | "denied" | "error"; message: string }

export function createPersonnelAccess(
  session: AuthSession,
  probe: (signal: AbortSignal) => Promise<unknown>,
) {
  const actor = session.getSnapshot().principal
  let state: AccessState = { phase: "loading", message: "" }
  let generation = 0
  let controller: AbortController | undefined
  const listeners = new Set<() => void>()
  function set(next: AccessState) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function sameSession() {
    const current = session.getSnapshot()
    return (
      current.phase === "authenticated" &&
      current.principal?.user_id === actor?.user_id &&
      current.principal?.employee_id === actor?.employee_id &&
      !current.principal?.must_change_password
    )
  }
  function deny() {
    generation++
    controller?.abort()
    set({ phase: "denied", message: "" })
  }
  return {
    getSnapshot: () => state,
    subscribe(listener: () => void) {
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
      }
    },
    deny,
    connect() {
      const unsubscribe = session.subscribe(() => {
        if (!sameSession()) deny()
      })
      return () => {
        unsubscribe()
        generation++
        controller?.abort()
      }
    },
    async load() {
      if (!sameSession()) {
        deny()
        return
      }
      controller?.abort()
      controller = new AbortController()
      const signal = controller.signal
      const epoch = ++generation
      set({ phase: "loading", message: "" })
      try {
        // Chỉ giữ quyền đã kiểm; danh sách người trong probe không trở thành cache UI.
        await probe(signal)
        if (epoch === generation && !signal.aborted && sameSession())
          set({ phase: "allowed", message: "" })
      } catch (error) {
        if (epoch !== generation || signal.aborted || !sameSession()) return
        if (error instanceof AuthError && (error.status === 401 || error.status === 403)) {
          deny()
          if (error.status === 401) void session.check()
        } else {
          set({ phase: "error", message: "Chưa kiểm tra được quyền tra cứu nhân sự." })
        }
      }
    },
  }
}

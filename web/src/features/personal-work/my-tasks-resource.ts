import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import {
  myTasksErrorMessage,
  type MyTasksApi,
  type MyTaskDetail,
  type MyTasksPage,
  type MyTasksQuery,
} from "./my-tasks-api.ts"

type Phase = "loading" | "ready" | "error"
export function createMyTasksResource(api: MyTasksApi, session: AuthSession) {
  type State = {
    phase: Phase
    page?: MyTasksPage
    message: string
    denied: boolean
    detailPhase: Phase
    detail?: MyTaskDetail
    taskId?: number
    detailMessage: string
  }
  function empty(): State {
    return {
      phase: "loading",
      message: "",
      denied: false,
      detailPhase: "loading",
      detailMessage: "",
    }
  }
  let state = empty(),
    generation = 0,
    listVersion = 0,
    detailVersion = 0
  let listController: AbortController | undefined, detailController: AbortController | undefined
  const actor = session.getSnapshot().principal,
    listeners = new Set<() => void>()
  function set(next: State) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function normal() {
    const current = session.getSnapshot()
    return (
      current.phase === "authenticated" &&
      current.principal !== null &&
      current.principal.user_id === actor?.user_id &&
      current.principal.employee_id === actor?.employee_id &&
      !current.principal.must_change_password
    )
  }
  function clear(message = "", denied = false) {
    generation++
    listVersion++
    detailVersion++
    listController?.abort()
    detailController?.abort()
    set({ ...empty(), phase: "error", detailPhase: "error", message, denied })
  }
  function current(version: number) {
    return version === generation && normal() && !state.denied
  }
  function accessError(error: unknown) {
    if (!(error instanceof AuthError) || ![401, 403].includes(error.status)) return false
    clear(myTasksErrorMessage(error), true)
    void session.check()
    return true
  }
  function closeDetail() {
    detailVersion++
    detailController?.abort()
    set({
      ...state,
      taskId: undefined,
      detail: undefined,
      detailPhase: "loading",
      detailMessage: "",
    })
  }
  return {
    getSnapshot: () => state,
    subscribe(listener: () => void) {
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
      }
    },
    connect() {
      const unsubscribe = session.subscribe(() => {
        if (!normal()) clear("Phiên không còn hiệu lực.", true)
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    clear,
    closeDetail,
    async load(query: MyTasksQuery) {
      if (!normal() || state.denied) return
      listController?.abort()
      listController = new AbortController()
      const version = generation,
        reading = ++listVersion
      set({ ...state, phase: "loading", page: undefined, message: "" })
      try {
        const result = await api.list(query, listController.signal)
        if (current(version) && reading === listVersion)
          set({ ...state, phase: "ready", page: result })
      } catch (error) {
        if (!current(version) || reading !== listVersion || accessError(error)) return
        if (error instanceof AuthError && error.status === 404) {
          clear(myTasksErrorMessage(error))
          return
        }
        set({ ...state, phase: "error", message: myTasksErrorMessage(error) })
      }
    },
    async loadDetail(taskId: number) {
      if (!normal() || state.denied) return
      detailController?.abort()
      detailController = new AbortController()
      const version = generation,
        reading = ++detailVersion
      set({ ...state, taskId, detail: undefined, detailPhase: "loading", detailMessage: "" })
      try {
        const result = await api.detail(taskId, detailController.signal)
        if (current(version) && reading === detailVersion)
          set({ ...state, detailPhase: "ready", detail: result })
      } catch (error) {
        if (!current(version) || reading !== detailVersion || accessError(error)) return
        if (
          error instanceof AuthError &&
          error.status === 404 &&
          (state.phase === "loading" || state.page?.items.some((item) => item.task_id === taskId))
        ) {
          // GET danh sách cũ không được khôi phục task sau khi quyền chính chủ không còn.
          listVersion++
          listController?.abort()
          set({
            ...state,
            phase: "error",
            page: undefined,
            message: "Thông tin phân công đã thay đổi. Hãy tải lại danh sách công việc.",
            detail: undefined,
            detailPhase: "error",
            detailMessage: myTasksErrorMessage(error),
          })
          return
        }
        set({
          ...state,
          detail: undefined,
          detailPhase: "error",
          detailMessage: myTasksErrorMessage(error),
        })
      }
    },
  }
}

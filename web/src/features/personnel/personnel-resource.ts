import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import {
  personnelErrorMessage,
  type PersonnelApi,
  type PersonnelDetail,
  type PersonnelPage,
  type PersonnelPickers,
  type PersonnelQuery,
} from "./personnel-api.ts"

type Phase = "loading" | "ready" | "error"
export function createPersonnelResource(
  api: PersonnelApi,
  session: AuthSession,
  onAccessDenied?: () => void,
) {
  type State = {
    phase: Phase
    page?: PersonnelPage
    message: string
    denied: boolean
    detailPhase: Phase
    detail?: PersonnelDetail
    detailMessage: string
    employeeId?: number
    pickerPhase: Phase
    pickers?: PersonnelPickers
    pickerMessage: string
  }
  function empty(): State {
    return {
      phase: "loading",
      message: "",
      denied: false,
      detailPhase: "loading",
      detailMessage: "",
      pickerPhase: "loading",
      pickerMessage: "",
    }
  }
  let state = empty(),
    generation = 0,
    listVersion = 0,
    detailVersion = 0,
    pickerVersion = 0
  let listController: AbortController | undefined,
    detailController: AbortController | undefined,
    pickerController: AbortController | undefined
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
    pickerVersion++
    listController?.abort()
    detailController?.abort()
    pickerController?.abort()
    set({ ...empty(), phase: "error", detailPhase: "error", pickerPhase: "error", message, denied })
  }
  function current(version: number) {
    return version === generation && normal() && !state.denied
  }
  function accessError(error: unknown) {
    if (!(error instanceof AuthError) || ![401, 403].includes(error.status)) return false
    clear(personnelErrorMessage(error), true)
    if (error.status === 403) onAccessDenied?.()
    void session.check()
    return true
  }
  function closeDetail() {
    detailVersion++
    detailController?.abort()
    set({
      ...state,
      detail: undefined,
      employeeId: undefined,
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
    async load(query: PersonnelQuery) {
      if (!normal()) return
      listController?.abort()
      const version = generation,
        reading = ++listVersion
      listController = new AbortController()
      set({ ...state, phase: "loading", page: undefined, message: "", denied: false })
      try {
        const result = await api.list(query, listController.signal)
        if (current(version) && reading === listVersion)
          set({ ...state, phase: "ready", page: result })
      } catch (error) {
        if (!current(version) || reading !== listVersion || accessError(error)) return
        set({ ...state, phase: "error", message: personnelErrorMessage(error) })
      }
    },
    async loadDetail(employeeId: number, skillPage = 1) {
      if (!normal() || state.denied) return
      detailController?.abort()
      const version = generation,
        reading = ++detailVersion
      detailController = new AbortController()
      set({ ...state, employeeId, detail: undefined, detailPhase: "loading", detailMessage: "" })
      try {
        const result = await api.detail(employeeId, skillPage, 20, detailController.signal)
        if (current(version) && reading === detailVersion)
          set({ ...state, detail: result, detailPhase: "ready" })
      } catch (error) {
        if (!current(version) || reading !== detailVersion || accessError(error)) return
        set({
          ...state,
          detail: undefined,
          detailPhase: "error",
          detailMessage: personnelErrorMessage(error),
        })
      }
    },
    async loadPickers() {
      if (!normal() || state.denied) return
      pickerController?.abort()
      const version = generation,
        reading = ++pickerVersion
      pickerController = new AbortController()
      set({ ...state, pickers: undefined, pickerPhase: "loading", pickerMessage: "" })
      try {
        const result = await api.pickers(pickerController.signal)
        if (current(version) && reading === pickerVersion)
          set({ ...state, pickers: result, pickerPhase: "ready" })
      } catch (error) {
        if (!current(version) || reading !== pickerVersion || accessError(error)) return
        set({ ...state, pickerPhase: "error", pickerMessage: personnelErrorMessage(error) })
      }
    },
  }
}

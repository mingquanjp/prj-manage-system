import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import {
  projectCreateErrors,
  projectCreatePayload,
  projectErrorMessage,
  projectId,
  type ProjectApi,
  type ProjectCandidate,
  type ProjectDraft,
  type ProjectInfo,
  type ProjectPage,
  type ProjectQuery,
} from "./project-api.ts"

type Phase = "loading" | "ready" | "error"
function emptyDraft(): ProjectDraft {
  return {
    project_code: "",
    project_name: "",
    pm_employee_id: "",
    start_date: "",
    planned_end_date: "",
    priority: "MEDIUM",
    description: "",
    note: "",
  }
}
function normalSession(session: AuthSession, actor: number | undefined) {
  const current = session.getSnapshot()
  return (
    current.phase === "authenticated" &&
    current.principal !== null &&
    current.principal.user_id === actor &&
    !current.principal.must_change_password
  )
}
function uncertain(error: unknown, posted: boolean) {
  return posted && (!(error instanceof AuthError) || error.status === 0 || error.status >= 500)
}
export function createProjectListResource(api: ProjectApi, session: AuthSession) {
  type State = {
    phase: Phase
    page?: ProjectPage
    message: string
    denied: boolean
    editor?: ProjectDraft
    candidates: ProjectCandidate[]
    candidatePhase: Phase
    editorMessage: string
    errors: Record<string, string>
    saving: boolean
    mustReload: boolean
  }
  function empty(): State {
    return {
      phase: "loading",
      message: "",
      denied: false,
      candidates: [],
      candidatePhase: "loading",
      editorMessage: "",
      errors: {},
      saving: false,
      mustReload: false,
    }
  }
  let state = empty(),
    generation = 0,
    listVersion = 0,
    editorVersion = 0
  let wasDirector = session.getSnapshot().principal?.system_roles.includes("DIRECTOR") === true
  const actor = session.getSnapshot().principal?.user_id
  let listController: AbortController | undefined, editorController: AbortController | undefined
  const listeners = new Set<() => void>()
  function set(next: State) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function clear(message = "", denied = false) {
    generation++
    listVersion++
    editorVersion++
    listController?.abort()
    editorController?.abort()
    set({ ...empty(), phase: "error", message, denied })
  }
  function current(version: number) {
    return generation === version && normalSession(session, actor) && !state.denied
  }
  function canCreate() {
    return (
      normalSession(session, actor) &&
      !state.denied &&
      state.page?.can_create_project === true &&
      session.getSnapshot().principal?.system_roles.includes("DIRECTOR")
    )
  }
  function accessError(error: unknown) {
    if (!(error instanceof AuthError) || ![401, 403].includes(error.status)) return false
    clear(projectErrorMessage(error), true)
    void session.check()
    return true
  }
  function close() {
    if (state.saving) return
    editorVersion++
    editorController?.abort()
    set({ ...state, editor: undefined, candidates: [], errors: {}, editorMessage: "" })
  }
  async function reloadCandidates() {
    if (
      !canCreate() ||
      !state.editor ||
      state.saving ||
      state.mustReload ||
      session.getSnapshot().busy
    )
      return
    editorController?.abort()
    const version = generation,
      opening = ++editorVersion
    editorController = new AbortController()
    set({ ...state, candidates: [], candidatePhase: "loading", editorMessage: "" })
    try {
      const candidates = await api.candidates(undefined, editorController.signal)
      if (current(version) && opening === editorVersion && state.editor && canCreate())
        set({ ...state, candidates, candidatePhase: "ready" })
    } catch (error) {
      if (!current(version) || opening !== editorVersion || !state.editor || accessError(error))
        return
      set({ ...state, candidatePhase: "error", editorMessage: projectErrorMessage(error) })
    }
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
        if (!normalSession(session, actor)) {
          clear("Phiên không còn hiệu lực.", true)
          return
        }
        const isDirector =
          session.getSnapshot().principal?.system_roles.includes("DIRECTOR") === true
        if (wasDirector && !isDirector)
          clear(
            "Quyền Giám đốc đã thay đổi. Hãy tải lại danh sách dự án theo quyền hiện hành.",
            true,
          )
        wasDirector = isDirector
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    async load(query: ProjectQuery, options = { reconcile: true }) {
      if (!normalSession(session, actor) || state.saving) return
      listController?.abort()
      const version = generation,
        reading = ++listVersion
      listController = new AbortController()
      set({ ...state, phase: "loading", page: undefined, message: "", denied: false })
      try {
        const page = await api.list(query, listController.signal)
        if (!current(version) || reading !== listVersion) return
        const reconciled = state.mustReload && options.reconcile
        if (!page.can_create_project || reconciled) close()
        set({ ...state, page, phase: "ready", mustReload: state.mustReload && !options.reconcile })
      } catch (error) {
        if (!current(version) || reading !== listVersion || accessError(error)) return
        set({ ...state, phase: "error", page: undefined, message: projectErrorMessage(error) })
      }
    },
    async openCreate() {
      if (
        !canCreate() ||
        state.phase !== "ready" ||
        state.saving ||
        state.mustReload ||
        session.getSnapshot().busy
      )
        return
      set({
        ...state,
        editor: emptyDraft(),
        candidates: [],
        candidatePhase: "loading",
        errors: {},
        editorMessage: "",
      })
      await reloadCandidates()
    },
    reloadCandidates,
    editDraft(patch: Partial<ProjectDraft>) {
      if (!canCreate() || !state.editor || state.saving || state.mustReload) return
      set({ ...state, editor: { ...state.editor, ...patch }, errors: {}, editorMessage: "" })
    },
    closeCreate: close,
    async save(): Promise<ProjectInfo | undefined> {
      if (
        !canCreate() ||
        state.phase !== "ready" ||
        !state.editor ||
        state.saving ||
        state.mustReload ||
        state.candidatePhase !== "ready" ||
        session.getSnapshot().busy
      )
        return
      const errors = projectCreateErrors(state.editor)
      if (
        !state.candidates.some(
          (candidate) => String(candidate.employee_id) === state.editor?.pm_employee_id,
        )
      )
        errors.pm_employee_id = "Chọn PM trong danh sách ứng viên hiện hành."
      if (Object.keys(errors).length) {
        set({ ...state, errors })
        return
      }
      const input = projectCreatePayload(state.editor),
        version = generation
      let posted = false
      listVersion++
      listController?.abort()
      set({ ...state, saving: true, editorMessage: "" })
      try {
        const result = await session.catalogMutation((csrf) => {
          posted = true
          return api.create(input, csrf, editorController?.signal)
        })
        if (!current(version)) return
        set({
          ...state,
          saving: false,
          editor: undefined,
          candidates: [],
          message: "Đã tạo dự án và lưu quản lý dự án.",
        })
        return result
      } catch (error) {
        if (!current(version) || accessError(error)) return
        const mustReload = uncertain(error, posted)
        let editorMessage = projectErrorMessage(error)
        if (mustReload)
          editorMessage =
            "Chưa xác định kết quả tạo dự án. Hãy tải lại danh sách để đối soát mã dự án; không gửi lại."
        set({ ...state, saving: false, mustReload, editorMessage })
      }
    },
  }
}
export type ProjectListResource = ReturnType<typeof createProjectListResource>

export function createProjectDetailResource(
  api: ProjectApi,
  session: AuthSession,
  projectIdValue: number,
) {
  type State = {
    phase: Phase
    project?: ProjectInfo
    message: string
    notice: string
    noticeKind: "success" | "info"
    denied: boolean
    editor?: { before: number | null; candidate: string }
    candidates: ProjectCandidate[]
    candidatePhase: Phase
    saving: boolean
    mustReload: boolean
    editorMessage: string
    startConfirmation: boolean
    startUncertain: boolean
  }
  function empty(): State {
    return {
      phase: "loading",
      message: "",
      notice: "",
      noticeKind: "success",
      denied: false,
      candidates: [],
      candidatePhase: "loading",
      saving: false,
      mustReload: false,
      editorMessage: "",
      startConfirmation: false,
      startUncertain: false,
    }
  }
  let state = empty(),
    generation = 0,
    reading = 0,
    editorVersion = 0
  const actor = session.getSnapshot().principal?.user_id
  const actorEmployee = session.getSnapshot().principal?.employee_id
  let controller: AbortController | undefined, editorController: AbortController | undefined
  let startController: AbortController | undefined
  const listeners = new Set<() => void>()
  function set(next: State) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function clear(message = "", denied = false) {
    generation++
    reading++
    editorVersion++
    controller?.abort()
    editorController?.abort()
    startController?.abort()
    set({ ...empty(), phase: "error", message, denied })
  }
  function sameSession() {
    return (
      normalSession(session, actor) &&
      session.getSnapshot().principal?.employee_id === actorEmployee
    )
  }
  function current(version: number) {
    return version === generation && sameSession() && !state.denied
  }
  function canAppoint() {
    return (
      sameSession() && !state.denied && state.project?.permissions.appoint_technical_lead === true
    )
  }
  function canStart() {
    const principal = session.getSnapshot().principal
    return (
      sameSession() &&
      !state.denied &&
      state.project?.status === "PLANNING" &&
      state.project.pm.employee_id === principal?.employee_id
    )
  }
  function closeStart() {
    if (state.saving) return
    set({ ...state, startConfirmation: false })
  }
  function accessError(error: unknown) {
    if (!(error instanceof AuthError) || ![401, 403, 404].includes(error.status)) return false
    clear(projectErrorMessage(error), true)
    if (error.status !== 404) void session.check()
    return true
  }
  function close() {
    if (state.saving) return
    editorVersion++
    editorController?.abort()
    set({ ...state, editor: undefined, candidates: [], editorMessage: "" })
  }
  async function reloadCandidates() {
    if (
      !canAppoint() ||
      !state.editor ||
      state.saving ||
      state.mustReload ||
      session.getSnapshot().busy
    )
      return
    editorController?.abort()
    const version = generation,
      opening = ++editorVersion
    editorController = new AbortController()
    set({ ...state, candidates: [], candidatePhase: "loading", editorMessage: "" })
    try {
      const candidates = await api.candidates(projectIdValue, editorController.signal)
      if (current(version) && opening === editorVersion && state.editor && canAppoint())
        set({ ...state, candidates, candidatePhase: "ready" })
    } catch (error) {
      if (!current(version) || opening !== editorVersion || !state.editor || accessError(error))
        return
      set({ ...state, candidatePhase: "error", editorMessage: projectErrorMessage(error) })
    }
  }
  return {
    dismissNotice() {
      set({ ...state, notice: "" })
    },
    getSnapshot: () => state,
    subscribe(listener: () => void) {
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
      }
    },
    connect() {
      const unsubscribe = session.subscribe(() => {
        if (!sameSession()) clear("Phiên không còn hiệu lực.", true)
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    clear,
    canStart,
    closeStart,
    openStart() {
      if (
        !canStart() ||
        state.phase !== "ready" ||
        state.saving ||
        state.editor ||
        state.mustReload ||
        state.startUncertain ||
        session.getSnapshot().busy
      )
        return
      set({ ...state, startConfirmation: true, message: "", notice: "" })
    },
    async start() {
      if (
        !canStart() ||
        !state.startConfirmation ||
        state.phase !== "ready" ||
        state.saving ||
        state.editor ||
        state.mustReload ||
        state.startUncertain ||
        session.getSnapshot().busy
      )
        return false
      const version = generation
      let posted = false
      reading++
      controller?.abort()
      startController = new AbortController()
      set({ ...state, saving: true, message: "" })
      try {
        const result = await session.catalogMutation((csrf) => {
          if (!current(version) || startController?.signal.aborted)
            throw new AuthError(0, "REQUEST_CANCELED")
          posted = true
          return api.start(projectIdValue, csrf, startController?.signal)
        })
        if (!current(version) || !state.project) return false
        set({
          ...state,
          project: { ...state.project, status: result.status },
          saving: false,
          startConfirmation: false,
          message: "",
          notice: "Đã bắt đầu dự án.",
          noticeKind: "success",
        })
        return true
      } catch (error) {
        if (!current(version) || accessError(error)) return false
        const unknown = uncertain(error, posted)
        let message = projectErrorMessage(error)
        let mustReload = false
        if (unknown) {
          message =
            "Chưa xác định kết quả bắt đầu dự án. Hãy tải lại thông tin để đối soát; không gửi lại."
          mustReload = true
        } else if (error instanceof AuthError) {
          if (error.code === "NO_ASSIGNED_TASKS") {
            message = "Cần phân công ít nhất một công việc trước khi bắt đầu dự án."
          } else if (error.code === "PROJECT_ALREADY_STARTED") {
            message = "Dự án đã được bắt đầu. Hãy tải lại thông tin hiện hành."
            mustReload = true
          } else if (error.code === "PROJECT_NOT_EDITABLE") {
            message = "Trạng thái dự án hiện tại không cho phép bắt đầu. Hãy tải lại thông tin."
            mustReload = true
          }
        }
        set({
          ...state,
          saving: false,
          startConfirmation: false,
          startUncertain: unknown,
          mustReload,
          message,
        })
        return false
      }
    },
    async load(options = { reconcile: true }) {
      if (!sameSession() || state.saving) return
      let retainedMessage = ""
      if (!options.reconcile && state.phase === "ready") retainedMessage = state.message
      controller?.abort()
      const version = generation,
        request = ++reading
      controller = new AbortController()
      set({ ...state, phase: "loading", message: "", denied: false })
      try {
        const project = await api.detail(projectIdValue, controller.signal)
        if (!current(version) || request !== reading) return
        if (!project.permissions.appoint_technical_lead || (state.mustReload && options.reconcile))
          close()
        let message = retainedMessage
        if (project.status !== state.project?.status) message = ""
        if (state.startUncertain) {
          if (project.status === "PLANNING") {
            message =
              "Dự án hiện vẫn lập kế hoạch; lần gửi trước chưa xác định kết quả, nên chưa thể gửi lại."
          } else {
            message =
              "Đã tải lại trạng thái dự án hiện hành. Kết quả này không xác định ai đã bắt đầu dự án."
          }
        }
        set({
          ...state,
          phase: "ready",
          project,
          startConfirmation:
            state.startConfirmation &&
            project.status === "PLANNING" &&
            project.pm.employee_id === session.getSnapshot().principal?.employee_id,
          startUncertain: state.startUncertain && project.status === "PLANNING",
          message,
          mustReload: state.mustReload && !options.reconcile,
        })
      } catch (error) {
        if (!current(version) || request !== reading) return
        if (error instanceof AuthError && [401, 403, 404].includes(error.status)) {
          accessError(error)
          return
        }
        if (error instanceof AuthError && (error.status === 0 || error.status >= 500)) {
          // Lỗi tải tạm thời không thay snapshot của bản nháp trong cùng phiên.
          set({ ...state, phase: "error", message: projectErrorMessage(error) })
          return
        }
        clear(projectErrorMessage(error))
      }
    },
    async openAppointment() {
      if (
        !canAppoint() ||
        state.startConfirmation ||
        state.startUncertain ||
        state.phase !== "ready" ||
        state.saving ||
        state.mustReload ||
        session.getSnapshot().busy ||
        !state.project
      )
        return
      let before: number | null = null,
        candidate = ""
      if (state.project.technical_lead) {
        before = state.project.technical_lead.employee_id
        candidate = String(before)
      }
      set({
        ...state,
        editor: { before, candidate },
        candidates: [],
        candidatePhase: "loading",
        editorMessage: "",
      })
      await reloadCandidates()
    },
    reloadCandidates,
    editAppointment(candidate: string) {
      if (!canAppoint() || !state.editor || state.saving || state.mustReload) return
      set({ ...state, editor: { ...state.editor, candidate }, editorMessage: "" })
    },
    closeAppointment: close,
    async saveAppointment() {
      const editor = state.editor
      if (
        !canAppoint() ||
        state.phase !== "ready" ||
        !editor ||
        state.saving ||
        state.mustReload ||
        session.getSnapshot().busy ||
        state.candidatePhase !== "ready"
      )
        return false
      const candidateId = Number(editor.candidate)
      if (
        !projectId(candidateId) ||
        !state.candidates.some((candidate) => candidate.employee_id === candidateId)
      ) {
        set({ ...state, editorMessage: "Chọn PTCM trong danh sách ứng viên hiện hành." })
        return false
      }
      const version = generation
      let posted = false
      reading++
      controller?.abort()
      set({ ...state, saving: true, editorMessage: "", notice: "" })
      try {
        const project = await session.catalogMutation((csrf) => {
          posted = true
          return api.appoint(
            projectIdValue,
            editor.before,
            candidateId,
            csrf,
            editorController?.signal,
          )
        })
        if (!current(version)) return false
        let message = "Đã lưu người phụ trách chuyên môn."
        let noticeKind: "success" | "info" = "success"
        if (editor.before === candidateId) {
          message = "Người phụ trách chuyên môn không thay đổi."
          noticeKind = "info"
        }
        set({
          ...state,
          project,
          phase: "ready",
          editor: undefined,
          candidates: [],
          saving: false,
          message: "",
          notice: message,
          noticeKind,
        })
        return true
      } catch (error) {
        if (!current(version) || accessError(error)) return false
        const unknown = uncertain(error, posted)
        const changed =
          error instanceof AuthError && ["STALE_DATA", "PROJECT_NOT_EDITABLE"].includes(error.code)
        let editorMessage = projectErrorMessage(error)
        if (unknown)
          editorMessage =
            "Chưa xác định kết quả chỉ định. Hãy tải lại dự án để đối soát; không gửi lại."
        set({ ...state, saving: false, mustReload: unknown || changed, editorMessage })
        return false
      }
    },
  }
}
export type ProjectDetailResource = ReturnType<typeof createProjectDetailResource>

import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import { createProjectApi, type ProjectApi, type ProjectInfo } from "../projects/project-api.ts"
import {
  createStructureApi,
  type StructureApi,
  type ServerTaskGroup,
  type ServerTaskSummary,
  type StructureQuery,
} from "../projects/structure-api.ts"
import { createCatalogApi, type CatalogApi, type CatalogItem } from "../organization/catalog-api.ts"
import type { ServerSkill } from "../skill-catalog/skill-catalog-api.ts"
import { trimSkillText, validSkillText } from "../skills/skill-requests-api.ts"
import {
  AssignmentError,
  assignmentErrorMessage,
  assignmentPayload,
  type AssignmentApi,
  type AssignmentCandidate,
  type AssignmentContext,
  type AssignmentDraftItem,
  type AssignmentPreview,
  type AssignmentResult,
  type CandidatePage,
  type CandidateQuery,
} from "./assignment-api.ts"

export type AssignmentSelection = {
  context: AssignmentContext
  candidate?: AssignmentCandidate
  reason: string
}
type State = {
  phase: "loading" | "ready" | "error"
  project?: ProjectInfo
  tasks: ServerTaskSummary[]
  contexts: Record<number, AssignmentContext>
  total: number
  taskQuery: StructureQuery
  groups: ServerTaskGroup[]
  departments: CatalogItem[]
  positions: CatalogItem[]
  skills: ServerSkill[]
  optionsLoading: boolean
  optionsMessage: string
  selections: AssignmentSelection[]
  activeTaskId?: number
  candidates?: CandidatePage
  candidateQuery: CandidateQuery
  candidatesLoading: boolean
  candidateMessage: string
  selectedCandidateMessage: string
  busy: boolean
  denied: boolean
  blocked: boolean
  unknown: boolean
  expired: boolean
  preview?: AssignmentPreview
  result?: AssignmentResult
  errors: AssignmentError["items"]
  message: string
  notice: string
}
function initial(): State {
  return {
    phase: "loading",
    tasks: [],
    contexts: {},
    total: 0,
    taskQuery: { q: "", page: 1, pageSize: 20 },
    groups: [],
    departments: [],
    positions: [],
    skills: [],
    optionsLoading: false,
    optionsMessage: "",
    selections: [],
    candidateQuery: { q: "", page: 1, pageSize: 20 },
    candidatesLoading: false,
    candidateMessage: "",
    selectedCandidateMessage: "",
    busy: false,
    denied: false,
    blocked: false,
    unknown: false,
    expired: false,
    errors: [],
    message: "",
    notice: "",
  }
}
export function createAssignmentResource(
  api: AssignmentApi,
  session: AuthSession,
  projectId: number,
  dependencies: {
    projects?: ProjectApi
    structure?: StructureApi
    catalog?: CatalogApi
    newKey?: () => string
    onAccessDenied?: () => void
  } = {},
) {
  const projects = dependencies.projects ?? createProjectApi()
  const structure = dependencies.structure ?? createStructureApi()
  const catalog = dependencies.catalog ?? createCatalogApi()
  const newKey = dependencies.newKey ?? (() => crypto.randomUUID())
  const actor = session.getSnapshot().principal?.user_id
  const employeeId = session.getSnapshot().principal?.employee_id
  let state = initial()
  let generation = 0
  let preparedBody: string | undefined
  let submitted: { body: string; key: string; items: AssignmentDraftItem[] } | undefined
  const controllers = new Map<string, AbortController>()
  const listeners = new Set<() => void>()
  function set(next: State) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function allowed() {
    const current = session.getSnapshot()
    return (
      current.phase === "authenticated" &&
      current.principal?.user_id === actor &&
      current.principal?.employee_id === employeeId &&
      !current.principal?.must_change_password
    )
  }
  function clear(denied = false, message = "") {
    generation++
    controllers.forEach((controller) => controller.abort())
    controllers.clear()
    preparedBody = undefined
    submitted = undefined
    set({ ...initial(), phase: "error", denied, message })
    if (denied) dependencies.onAccessDenied?.()
  }
  function start(name: string) {
    controllers.get(name)?.abort()
    const controller = new AbortController()
    controllers.set(name, controller)
    const epoch = generation
    return {
      signal: controller.signal,
      current: () =>
        epoch === generation &&
        controllers.get(name) === controller &&
        !controller.signal.aborted &&
        allowed() &&
        !state.denied,
    }
  }
  function failure(error: unknown, protectedRead = false) {
    if (
      error instanceof AuthError &&
      (error.status === 401 || error.status === 403 || (protectedRead && error.status === 404))
    ) {
      clear(true, assignmentErrorMessage(error))
      void session.check()
      return true
    }
    return false
  }
  function editable() {
    return (
      allowed() &&
      !state.denied &&
      !state.busy &&
      !state.unknown &&
      !state.blocked &&
      !session.getSnapshot().busy
    )
  }
  function changed(selections: AssignmentSelection[], activeTaskId = state.activeTaskId) {
    preparedBody = undefined
    submitted = undefined
    set({
      ...state,
      selections,
      activeTaskId,
      preview: undefined,
      result: undefined,
      errors: [],
      message: "",
    })
  }
  function draftItems(requireReasons: boolean) {
    if (state.selections.some((row) => !row.candidate))
      throw new AssignmentError(400, "VALIDATION_ERROR")
    return state.selections.map((row): AssignmentDraftItem => {
      const candidate = row.candidate!
      let reason: string | null = null
      if (row.reason !== "") reason = trimSkillText(row.reason)
      if (requireReasons && candidate.requires_override && !reason)
        throw new AssignmentError(409, "OVERRIDE_REASON_REQUIRED")
      return {
        task_id: row.context.spec.task_id,
        employee_id: candidate.person.employee_id,
        spec_fingerprint: row.context.spec_fingerprint,
        skill_fingerprint: candidate.skill_fingerprint,
        adjust_reason: reason,
      }
    })
  }
  async function loadTasks(query = state.taskQuery) {
    if (!allowed() || state.denied || !state.project) return
    const read = start("tasks")
    set({ ...state, phase: "loading", tasks: [], contexts: {}, taskQuery: query })
    try {
      const data = await structure.tasks(projectId, query, read.signal)
      const values = await Promise.all(
        data.items.map((row) => api.context(projectId, row.task_id, read.signal)),
      )
      if (read.current()) {
        const contexts: Record<number, AssignmentContext> = {}
        for (const value of values) contexts[value.spec.task_id] = value
        set({ ...state, phase: "ready", tasks: data.items, contexts, total: data.total })
      }
    } catch (error) {
      if (read.current() && !failure(error, true))
        set({
          ...state,
          phase: "error",
          tasks: [],
          contexts: {},
          message: assignmentErrorMessage(error),
        })
    }
  }
  async function loadCandidates(taskId: number, query = state.candidateQuery) {
    if (
      !allowed() ||
      state.denied ||
      !state.selections.some((row) => row.context.spec.task_id === taskId)
    )
      return
    const read = start("candidates")
    set({
      ...state,
      activeTaskId: taskId,
      candidateQuery: query,
      candidates: undefined,
      candidatesLoading: true,
      candidateMessage: "",
      selectedCandidateMessage: "",
    })
    try {
      const data = await api.candidates(projectId, taskId, query, read.signal)
      const selected = state.selections.find(
        (row) => row.context.spec.task_id === taskId,
      )?.candidate
      let selectedCandidateMessage = ""
      if (
        selected &&
        !data.items.some((row) => row.person.employee_id === selected.person.employee_id)
      ) {
        // Tra đúng người, không để bộ lọc đang xem biến lựa chọn ngoài trang thành người không hợp lệ.
        const lookup = await api.candidates(
          projectId,
          taskId,
          { q: "", page: 1, pageSize: 20, employeeId: selected.person.employee_id },
          read.signal,
        )
        if (lookup.total === 0)
          selectedCandidateMessage =
            "Người đang chọn không còn đủ điều kiện. Hãy bỏ nháp và kiểm tra lại; lựa chọn chưa được tự thay thế."
        else if (lookup.items[0].skill_fingerprint !== selected.skill_fingerprint)
          selectedCandidateMessage =
            "Kỹ năng của người đang chọn đã đổi. Nháp vẫn giữ dữ liệu nền cũ; cần bỏ nháp và tải lại trước khi giao."
      }
      if (read.current() && state.activeTaskId === taskId)
        set({ ...state, candidates: data, candidatesLoading: false, selectedCandidateMessage })
    } catch (error) {
      if (read.current() && !failure(error, true))
        set({ ...state, candidatesLoading: false, candidateMessage: assignmentErrorMessage(error) })
    }
  }
  async function loadOptions() {
    if (!allowed() || state.denied) return
    const read = start("options")
    set({ ...state, optionsLoading: true, optionsMessage: "" })
    try {
      async function all(kind: "departments" | "positions") {
        const items: CatalogItem[] = []
        let total: number | undefined
        for (let page = 1; ; page++) {
          const result = await catalog.list(kind, "", page, 100, read.signal)
          if (total === undefined) total = result.pagination.total
          if (
            result.pagination.total !== total ||
            result.items.length !== Math.min(100, Math.max(0, total - items.length))
          )
            throw new AssignmentError(0, "INVALID_RESPONSE")
          items.push(...result.items)
          if (items.length >= total) break
        }
        if (new Set(items.map((row) => row.id)).size !== items.length)
          throw new AssignmentError(0, "INVALID_RESPONSE")
        return items
      }
      const [groups, departments, positions, skills] = await Promise.all([
        structure.allGroups(projectId, read.signal),
        all("departments"),
        all("positions"),
        structure.allSkills(read.signal),
      ])
      if (read.current())
        set({ ...state, groups, departments, positions, skills, optionsLoading: false })
    } catch (error) {
      if (read.current() && !failure(error, true))
        set({ ...state, optionsLoading: false, optionsMessage: assignmentErrorMessage(error) })
    }
  }
  async function load() {
    if (!allowed() || state.denied) return
    const read = start("project")
    try {
      const project = await projects.detail(projectId, read.signal)
      if (!read.current()) return
      if (
        project.technical_lead?.employee_id !== employeeId ||
        !["PLANNING", "IN_PROGRESS"].includes(project.status)
      ) {
        clear(
          true,
          "Chỉ người phụ trách chuyên môn hiện hành được phân công trong dự án đang lập kế hoạch hoặc thực hiện.",
        )
        return
      }
      set({ ...state, project })
      await Promise.all([loadTasks(), loadOptions()])
    } catch (error) {
      if (read.current() && !failure(error, true))
        set({ ...state, phase: "error", message: assignmentErrorMessage(error) })
    }
  }
  async function send(confirmAgain: boolean) {
    if (!allowed() || state.denied || state.busy || session.getSnapshot().busy || state.expired)
      return
    if (confirmAgain) {
      if (!state.unknown || !submitted) return
    } else {
      if (!editable() || !preparedBody || !state.preview) return
      try {
        const items = draftItems(true)
        if (assignmentPayload(items) !== preparedBody) return
        submitted = { body: preparedBody, key: newKey(), items }
      } catch (error) {
        set({ ...state, message: assignmentErrorMessage(error) })
        return
      }
    }
    const request = submitted!
    const read = start("mutation")
    set({ ...state, busy: true, message: "", notice: "", errors: [] })
    let posted = false
    try {
      const result = await session.catalogMutation((token) => {
        if (!read.current()) throw new AssignmentError(409, "REQUEST_BUSY")
        posted = true
        return api.confirm(projectId, request.body, request.key, token, read.signal)
      })
      if (read.current()) {
        preparedBody = undefined
        submitted = undefined
        set({
          ...state,
          selections: [],
          activeTaskId: undefined,
          candidates: undefined,
          preview: undefined,
          busy: false,
          unknown: false,
          blocked: false,
          expired: false,
          result,
          message: "",
          notice: "Đã xác nhận phân công công việc.",
        })
        await loadTasks()
      }
    } catch (error) {
      if (!read.current() || failure(error)) return
      let unknown = state.unknown
      if (posted && (!(error instanceof AuthError) || error.status === 0 || error.status >= 500))
        unknown = true
      let blocked = state.blocked
      if (
        error instanceof AuthError &&
        [
          "STALE_DATA",
          "TARGET_INELIGIBLE",
          "TASK_ALREADY_ASSIGNED",
          "TASK_NOT_ASSIGNABLE",
          "SPEC_FROZEN",
          "PROJECT_NOT_EDITABLE",
          "IDEMPOTENCY_CONFLICT",
          "IDEMPOTENCY_KEY_EXPIRED",
        ].includes(error.code)
      )
        blocked = true
      let expired: boolean = state.expired
      if (error instanceof AuthError && error.code === "IDEMPOTENCY_KEY_EXPIRED") expired = true
      let message = assignmentErrorMessage(error)
      if (unknown)
        message =
          "Chưa xác định kết quả phân công. Nháp đã khóa. Hãy kiểm tra kết quả trước; không lập hoặc gửi một đợt mới."
      let errors: AssignmentError["items"] = []
      if (error instanceof AssignmentError)
        errors = error.items.filter((item) => request.items[item.index]?.task_id === item.task_id)
      set({ ...state, busy: false, unknown, blocked, expired, message, errors })
      if (!unknown && !expired) submitted = undefined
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
        if (!allowed() && !state.denied)
          clear(true, "Phiên đã thay đổi. Dữ liệu và nháp phân công đã được đóng.")
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    clear,
    load,
    loadTasks,
    loadCandidates,
    loadOptions,
    setTaskPage(page: number) {
      void loadTasks({ ...state.taskQuery, page })
    },
    applyTaskFilter(query: StructureQuery, discard = false) {
      if (!editable() || (state.selections.length > 0 && !discard)) return false
      changed([], undefined)
      set({ ...state, activeTaskId: undefined, candidates: undefined })
      void loadTasks({ ...query, page: 1 })
      return true
    },
    selectTasks(ids: number[]) {
      if (!editable()) return
      const additions = [...new Set(ids)].filter(
        (id) => !state.selections.some((row) => row.context.spec.task_id === id),
      )
      if (additions.some((id) => !state.contexts[id]?.can_assign)) {
        set({ ...state, message: "Chỉ chọn công việc có thể giao theo trạng thái hiện hành." })
        return
      }
      if (state.selections.length + additions.length > 20) {
        set({
          ...state,
          message: "Mỗi đợt tối đa 20 công việc. Hãy chọn bớt; nháp hiện tại được giữ nguyên.",
        })
        return
      }
      const selections = [
        ...state.selections,
        ...additions.map((id) => ({ context: state.contexts[id], reason: "" })),
      ]
      changed(selections)
    },
    removeTask(id: number) {
      if (!editable()) return
      const selections = state.selections.filter((row) => row.context.spec.task_id !== id)
      let active = state.activeTaskId
      if (active === id) {
        active = undefined
        controllers.get("candidates")?.abort()
      }
      changed(selections, active)
      if (!active) set({ ...state, activeTaskId: undefined, candidates: undefined })
    },
    activateTask(id: number) {
      if (
        !allowed() ||
        state.denied ||
        !state.selections.some((row) => row.context.spec.task_id === id)
      )
        return
      void loadCandidates(id, { q: "", page: 1, pageSize: 20 })
    },
    chooseCandidate(candidate: AssignmentCandidate) {
      if (!editable() || !state.candidates?.items.includes(candidate)) return
      const active = state.selections.find((row) => row.context.spec.task_id === state.activeTaskId)
      if (!active || active.candidate?.person.employee_id === candidate.person.employee_id) return
      changed(
        state.selections.map((row) => {
          if (row !== active) return row
          return { ...row, candidate, reason: "" }
        }),
      )
    },
    setReason(taskId: number, reason: string) {
      if (!editable() || !validSkillText(reason)) return
      changed(
        state.selections.map((row) => {
          if (row.context.spec.task_id !== taskId) return row
          return { ...row, reason }
        }),
      )
    },
    discard() {
      if (!allowed() || state.denied || state.busy || state.unknown || state.expired) return
      preparedBody = undefined
      submitted = undefined
      controllers.get("candidates")?.abort()
      set({
        ...state,
        selections: [],
        activeTaskId: undefined,
        candidates: undefined,
        preview: undefined,
        blocked: false,
        errors: [],
        message: "",
      })
      void loadTasks()
    },
    async preview() {
      if (!editable()) return
      let body: string
      try {
        body = assignmentPayload(draftItems(false))
      } catch (error) {
        set({ ...state, message: assignmentErrorMessage(error) })
        return
      }
      const read = start("mutation")
      set({ ...state, busy: true, preview: undefined, message: "", errors: [] })
      try {
        const result = await session.catalogMutation((token) => {
          if (!read.current()) throw new AssignmentError(409, "REQUEST_BUSY")
          return api.preview(projectId, body, token, read.signal)
        })
        if (read.current()) {
          preparedBody = body
          set({ ...state, preview: result, busy: false })
        }
      } catch (error) {
        if (read.current() && !failure(error)) {
          let blocked = false
          if (
            error instanceof AuthError &&
            [
              "STALE_DATA",
              "TARGET_INELIGIBLE",
              "TASK_ALREADY_ASSIGNED",
              "TASK_NOT_ASSIGNABLE",
              "SPEC_FROZEN",
              "PROJECT_NOT_EDITABLE",
            ].includes(error.code)
          )
            blocked = true
          set({ ...state, busy: false, blocked, message: assignmentErrorMessage(error) })
        }
      }
    },
    confirm: () => send(false),
    retrySame: () => send(true),
    async lookup() {
      if (
        !allowed() ||
        state.denied ||
        state.busy ||
        !state.unknown ||
        !submitted ||
        session.getSnapshot().busy
      )
        return
      const sent = submitted
      const read = start("mutation")
      set({ ...state, busy: true, message: "" })
      try {
        const result = await session.catalogMutation((token) => {
          if (!read.current()) throw new AssignmentError(409, "REQUEST_BUSY")
          return api.lookup(projectId, sent.key, sent.items, token, read.signal)
        })
        if (read.current()) {
          preparedBody = undefined
          submitted = undefined
          set({
            ...state,
            selections: [],
            activeTaskId: undefined,
            candidates: undefined,
            preview: undefined,
            busy: false,
            unknown: false,
            blocked: false,
            expired: false,
            result,
            message:
              "Đã tìm thấy kết quả phân công đã lưu. Kiểm tra các mã phân công và trạng thái công việc hiện hành bên dưới.",
          })
          await loadTasks()
        }
      } catch (error) {
        if (read.current() && !failure(error))
          set({
            ...state,
            busy: false,
            expired:
              state.expired ||
              (error instanceof AuthError && error.code === "IDEMPOTENCY_KEY_EXPIRED"),
            message: assignmentErrorMessage(error),
          })
      }
    },
  }
}
export type AssignmentResource = ReturnType<typeof createAssignmentResource>

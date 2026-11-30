import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import type { ServerSkill, SkillCatalogApi } from "../skill-catalog/skill-catalog-api.ts"
import {
  skillRequestErrorMessage,
  type OfficialSkillPage,
  type SkillRequestDetail,
  type SkillRequestPage,
  type SkillRequestQuery,
  type SkillRequestsApi,
  type SkillValues,
  type SubmitSkillInput,
} from "./skill-requests-api.ts"

type ReadState<T> = { phase: "loading" | "ready" | "error"; data?: T; message: string }
export type PersonalSkillEditor = { skill: ServerSkill; before: SkillValues | null; key: string }
type State = {
  official: ReadState<OfficialSkillPage>
  list: ReadState<SkillRequestPage>
  detail: ReadState<SkillRequestDetail>
  skills: ServerSkill[]
  selecting: boolean
  loadingPicker: boolean
  editor?: PersonalSkillEditor
  preparedEditor?: PersonalSkillEditor
  saving: boolean
  blocked: boolean
  denied: boolean
  uncertain: boolean
  message: string
}
function initial(): State {
  return {
    official: { phase: "loading", message: "" },
    list: { phase: "loading", message: "" },
    detail: { phase: "loading", message: "" },
    skills: [],
    selecting: false,
    loadingPicker: false,
    saving: false,
    blocked: false,
    denied: false,
    uncertain: false,
    message: "",
  }
}
export function createPersonalSkillsResource(
  api: SkillRequestsApi,
  catalog: SkillCatalogApi,
  session: AuthSession,
) {
  const principal = session.getSnapshot().principal
  const actor = principal?.user_id
  const employeeId = principal?.employee_id
  let state = initial()
  let generation = 0
  const controllers = new Map<string, AbortController>()
  const versions = new Map<string, number>()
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
    set({ ...initial(), denied, message })
  }
  function start(name: string) {
    controllers.get(name)?.abort()
    const controller = new AbortController()
    controllers.set(name, controller)
    const version = (versions.get(name) ?? 0) + 1
    versions.set(name, version)
    const epoch = generation
    return {
      signal: controller.signal,
      current: () =>
        epoch === generation &&
        versions.get(name) === version &&
        !controller.signal.aborted &&
        allowed() &&
        !state.denied,
    }
  }
  function failure(error: unknown, posted = false) {
    if (error instanceof AuthError && (error.status === 401 || error.status === 403)) {
      clear(true, skillRequestErrorMessage(error))
      void session.check()
      return
    }
    const uncertain =
      posted && (!(error instanceof AuthError) || error.status === 0 || error.status >= 500)
    let blocked = state.blocked
    if (
      uncertain ||
      (error instanceof AuthError &&
        [
          "STALE_DATA",
          "IDEMPOTENCY_CONFLICT",
          "IDEMPOTENCY_KEY_EXPIRED",
          "PENDING_REQUEST_EXISTS",
        ].includes(error.code))
    )
      blocked = true
    let message = skillRequestErrorMessage(error)
    if (uncertain || state.uncertain)
      message =
        "Chưa xác định kết quả gửi. Biểu mẫu đã khóa gửi lại. Hãy tải lịch sử và chi tiết để đối soát; danh sách chưa thấy đề nghị không chứng minh lần gửi thất bại."
    set({
      ...state,
      blocked,
      uncertain: state.uncertain || uncertain,
      message,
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
        if (!allowed() && !state.denied)
          clear(true, "Phiên không còn hiệu lực. Dữ liệu kỹ năng đã được đóng.")
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    clear,
    async loadOfficial(page: number) {
      if (!allowed() || state.denied || !employeeId) return
      const read = start("official")
      set({ ...state, official: { phase: "loading", message: "" } })
      try {
        const data = await api.official(employeeId, { page, pageSize: 20 }, read.signal)
        if (read.current()) set({ ...state, official: { phase: "ready", data, message: "" } })
      } catch (error) {
        if (read.current()) {
          failure(error)
          if (!state.denied)
            set({
              ...state,
              official: { phase: "error", message: skillRequestErrorMessage(error) },
            })
        }
      }
    },
    async loadList(query: SkillRequestQuery) {
      if (!allowed() || state.denied || !employeeId) return
      const read = start("list")
      set({ ...state, list: { phase: "loading", message: "" } })
      try {
        const data = await api.list({ ...query, scope: "self", employeeId }, read.signal)
        if (read.current()) set({ ...state, list: { phase: "ready", data, message: "" } })
      } catch (error) {
        if (read.current()) {
          failure(error)
          if (!state.denied)
            set({ ...state, list: { phase: "error", message: skillRequestErrorMessage(error) } })
        }
      }
    },
    async loadDetail(id: number) {
      if (!allowed() || state.denied || !employeeId) return
      const read = start("detail")
      set({ ...state, detail: { phase: "loading", message: "" } })
      try {
        const data = await api.detail("self", id, read.signal)
        if (data.employee.employee_id !== employeeId) throw new AuthError(0, "INVALID_RESPONSE")
        if (read.current()) {
          set({ ...state, detail: { phase: "ready", data, message: "" } })
          return data
        }
      } catch (error) {
        if (read.current()) {
          failure(error)
          if (!state.denied)
            set({ ...state, detail: { phase: "error", message: skillRequestErrorMessage(error) } })
        }
      }
    },
    closeDetail() {
      controllers.get("detail")?.abort()
      versions.set("detail", (versions.get("detail") ?? 0) + 1)
      set({ ...state, detail: { phase: "loading", message: "" } })
    },
    async openPicker() {
      if (
        !allowed() ||
        state.denied ||
        state.saving ||
        state.uncertain ||
        session.getSnapshot().busy
      )
        return
      const read = start("picker")
      set({ ...state, selecting: true, loadingPicker: true, skills: [], message: "" })
      try {
        const skills: ServerSkill[] = [],
          ids = new Set<number>()
        let page = 1,
          total: number | undefined
        while (!read.signal.aborted) {
          const result = await catalog.list("skills", { q: "", page, pageSize: 100 }, read.signal)
          if (total === undefined) total = result.total
          if (
            result.total !== total ||
            result.items.length !== Math.min(100, total - skills.length)
          )
            throw new AuthError(0, "INVALID_RESPONSE")
          for (const entry of result.items) {
            if (!("category" in entry) || ids.has(entry.id))
              throw new AuthError(0, "INVALID_RESPONSE")
            skills.push(entry)
            ids.add(entry.id)
          }
          if (skills.length >= total) break
          page++
        }
        if (read.current()) set({ ...state, skills, loadingPicker: false })
      } catch (error) {
        if (read.current()) {
          set({ ...state, loadingPicker: false })
          failure(error)
        }
      }
    },
    async chooseSkill(id: number, key: string) {
      if (
        !allowed() ||
        state.denied ||
        !employeeId ||
        state.loadingPicker ||
        state.saving ||
        state.uncertain ||
        session.getSnapshot().busy
      )
        return
      const skill = state.skills.find((entry) => entry.id === id)
      if (!skill) return
      const read = start("lookup")
      set({ ...state, loadingPicker: true, message: "" })
      try {
        const result = await api.official(
          employeeId,
          { page: 1, pageSize: 20, skillId: id },
          read.signal,
        )
        let before: SkillValues | null = null
        if (result.total === 1) before = result.items[0].values
        if (read.current())
          set({
            ...state,
            preparedEditor: { skill, before, key },
            selecting: false,
            loadingPicker: false,
            blocked: false,
            message: "",
          })
      } catch (error) {
        if (read.current()) {
          set({ ...state, loadingPicker: false })
          failure(error)
        }
      }
    },
    activateEditor() {
      if (!allowed() || state.denied || state.selecting || !state.preparedEditor) return
      set({ ...state, editor: state.preparedEditor, preparedEditor: undefined })
    },
    closeEditor() {
      if (state.saving) return
      controllers.get("picker")?.abort()
      controllers.get("lookup")?.abort()
      set({
        ...state,
        editor: undefined,
        preparedEditor: undefined,
        selecting: false,
        loadingPicker: false,
        skills: [],
      })
    },
    async submit(input: SubmitSkillInput) {
      if (
        !allowed() ||
        state.denied ||
        !employeeId ||
        !state.editor ||
        state.saving ||
        state.blocked ||
        session.getSnapshot().busy
      )
        return
      const editor = state.editor
      if (
        JSON.stringify(input.expected_before_values) !== JSON.stringify(editor.before) ||
        input.skill_id !== editor.skill.id
      )
        return
      const read = start("submit")
      set({ ...state, saving: true, message: "" })
      let posted = false
      try {
        const result = await session.catalogMutation((token) => {
          if (!read.current()) throw new AuthError(409, "REQUEST_BUSY")
          posted = true
          return api.submit(employeeId, input, editor.key, token, read.signal)
        })
        if (read.current()) {
          set({
            ...state,
            editor: undefined,
            skills: [],
            saving: false,
            message:
              "Đã gửi đề nghị. Năng lực chính thức giữ nguyên trong thời gian chờ Giám đốc xử lý.",
          })
          return result
        }
      } catch (error) {
        if (read.current()) {
          set({ ...state, saving: false })
          failure(error, posted)
        }
      }
    },
  }
}

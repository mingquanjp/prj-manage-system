import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import {
  skillRequestErrorMessage,
  trimSkillText,
  validSkillText,
  type SkillRequestDetail,
  type SkillRequestPage,
  type SkillRequestQuery,
  type SkillRequestsApi,
  type SkillValues,
} from "./skill-requests-api.ts"

type Phase = "loading" | "ready" | "error"
type Draft = { decision?: "approve" | "reject"; reason: string; opinion: string }
type State = {
  phase: Phase
  page?: SkillRequestPage
  detailPhase: Phase
  detail?: SkillRequestDetail
  historyPhase: Phase
  history?: SkillRequestPage
  historyDetail?: SkillRequestDetail
  historyReading: boolean
  draft: Draft
  deciding: boolean
  mustReload: boolean
  approveBlocked: boolean
  denied: boolean
  message: string
  detailMessage: string
  historyMessage: string
}
function emptyState(): State {
  return {
    phase: "loading",
    detailPhase: "loading",
    historyPhase: "loading",
    historyReading: false,
    draft: { reason: "", opinion: "" },
    deciding: false,
    mustReload: false,
    approveBlocked: false,
    denied: false,
    message: "",
    detailMessage: "",
    historyMessage: "",
  }
}
export function sameReviewSkillValues(left: SkillValues | null, right: SkillValues | null) {
  if (left === null || right === null) return left === right
  return (
    left.proficiency_level === right.proficiency_level &&
    left.years_experience === right.years_experience &&
    left.note === right.note
  )
}
export function validSkillDecisionText(value: string, required: boolean) {
  const text = trimSkillText(value)
  return validSkillText(text) && [...text].length <= 2000 && (!required || text.length > 0)
}

export function createSkillReviewResource(api: SkillRequestsApi, session: AuthSession) {
  let state = emptyState()
  let loadingDetailId: number | undefined
  let generation = 0,
    listVersion = 0,
    detailVersion = 0,
    historyVersion = 0,
    historyDetailVersion = 0
  let listController: AbortController | undefined, detailController: AbortController | undefined
  let historyController: AbortController | undefined,
    historyDetailController: AbortController | undefined
  const actor = session.getSnapshot().principal?.user_id
  const listeners = new Set<() => void>()
  function set(next: State) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function allowed() {
    const current = session.getSnapshot()
    return (
      current.phase === "authenticated" &&
      current.principal !== null &&
      current.principal.user_id === actor &&
      !current.principal.must_change_password &&
      current.principal.system_roles.includes("DIRECTOR")
    )
  }
  function clear(message = "", denied = false) {
    loadingDetailId = undefined
    generation++
    listController?.abort()
    detailController?.abort()
    historyController?.abort()
    historyDetailController?.abort()
    const next = emptyState()
    if (message) next.phase = "error"
    set({ ...next, message, denied })
  }
  function current(version: number) {
    return generation === version && allowed() && !state.denied
  }
  function denied(error: unknown) {
    if (!(error instanceof AuthError) || (error.status !== 401 && error.status !== 403))
      return false
    // Xóa dữ liệu trước khi kiểm me; phản hồi me lỗi không được giữ quyền từ lần đọc cũ.
    clear(skillRequestErrorMessage(error), true)
    void session.check()
    return true
  }
  async function loadHistory(page = 1) {
    const detail = state.detail
    if (!allowed() || state.denied || !detail) return
    historyController?.abort()
    historyDetailController?.abort()
    const version = generation,
      reading = ++historyVersion
    historyDetailVersion++
    historyController = new AbortController()
    set({
      ...state,
      historyPhase: "loading",
      history: undefined,
      historyDetail: undefined,
      historyReading: false,
      historyMessage: "",
    })
    try {
      const history = await api.list(
        {
          scope: "review",
          status: "all",
          page,
          pageSize: 10,
          employeeId: detail.employee.employee_id,
          skillId: detail.skill.id,
        },
        historyController.signal,
      )
      if (current(version) && reading === historyVersion)
        set({ ...state, historyPhase: "ready", history })
    } catch (error) {
      if (!current(version) || reading !== historyVersion || denied(error)) return
      set({ ...state, historyPhase: "error", historyMessage: skillRequestErrorMessage(error) })
    }
  }
  async function loadDetail(id: number, message = "") {
    if (loadingDetailId === id && state.detailPhase === "loading" && !message) return
    if (state.deciding || !allowed() || state.denied) return
    detailController?.abort()
    historyController?.abort()
    historyDetailController?.abort()
    const version = generation,
      reading = ++detailVersion
    historyVersion++
    historyDetailVersion++
    detailController = new AbortController()
    loadingDetailId = id
    set({
      ...state,
      detail: undefined,
      detailPhase: "loading",
      history: undefined,
      historyDetail: undefined,
      historyReading: false,
      historyPhase: "loading",
      draft: { reason: "", opinion: "" },
      mustReload: false,
      approveBlocked: false,
      detailMessage: message,
      historyMessage: "",
    })
    try {
      const detail = await api.detail("review", id, detailController.signal)
      if (!current(version) || reading !== detailVersion) return
      set({
        ...state,
        detailPhase: "ready",
        detail,
        approveBlocked:
          detail.status === "PENDING" &&
          !sameReviewSkillValues(detail.before_values, detail.current_values),
      })
      await loadHistory()
    } catch (error) {
      if (!current(version) || reading !== detailVersion || denied(error)) return
      set({ ...state, detailPhase: "error", detailMessage: skillRequestErrorMessage(error) })
    } finally {
      if (reading === detailVersion) loadingDetailId = undefined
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
        if (!allowed() && !state.denied)
          clear("Phiên hoặc quyền Giám đốc không còn hiệu lực.", true)
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    clear,
    async loadList(query: SkillRequestQuery, message = "") {
      if (state.deciding || state.denied) return
      if (!allowed()) {
        clear("Bạn không có quyền xét duyệt kỹ năng.", true)
        return
      }
      listController?.abort()
      const version = generation,
        reading = ++listVersion
      listController = new AbortController()
      set({ ...state, phase: "loading", page: undefined, message })
      try {
        const page = await api.list({ ...query, scope: "review" }, listController.signal)
        if (current(version) && reading === listVersion) set({ ...state, phase: "ready", page })
      } catch (error) {
        if (!current(version) || reading !== listVersion || denied(error)) return
        set({ ...state, phase: "error", message: skillRequestErrorMessage(error) })
      }
    },
    loadDetail,
    closeDetail() {
      loadingDetailId = undefined
      if (state.deciding) return
      detailVersion++
      historyVersion++
      historyDetailVersion++
      detailController?.abort()
      historyController?.abort()
      historyDetailController?.abort()
      set({
        ...state,
        detail: undefined,
        history: undefined,
        historyDetail: undefined,
        draft: { reason: "", opinion: "" },
        detailMessage: "",
        historyMessage: "",
        mustReload: false,
        approveBlocked: false,
      })
    },
    loadHistory,
    async openHistory(id: number) {
      const detail = state.detail
      if (
        !allowed() ||
        state.denied ||
        !detail ||
        state.historyReading ||
        !state.history?.items.some((item) => item.request_id === id)
      )
        return
      historyDetailController?.abort()
      const version = generation,
        reading = ++historyDetailVersion
      historyDetailController = new AbortController()
      set({ ...state, historyReading: true, historyDetail: undefined, historyMessage: "" })
      try {
        const historyDetail = await api.detail("review", id, historyDetailController.signal)
        if (!current(version) || reading !== historyDetailVersion) return
        if (
          historyDetail.employee.employee_id !== detail.employee.employee_id ||
          historyDetail.skill.id !== detail.skill.id
        )
          throw new AuthError(0, "INVALID_RESPONSE")
        set({ ...state, historyReading: false, historyDetail })
      } catch (error) {
        if (!current(version) || reading !== historyDetailVersion || denied(error)) return
        set({ ...state, historyReading: false, historyMessage: skillRequestErrorMessage(error) })
      }
    },
    editDraft(patch: Partial<Draft>) {
      if (
        !allowed() ||
        state.denied ||
        state.deciding ||
        state.mustReload ||
        state.detail?.status !== "PENDING"
      )
        return
      set({ ...state, draft: { ...state.draft, ...patch } })
    },
    async decide(decision: "approve" | "reject") {
      const detail = state.detail
      if (
        !allowed() ||
        state.denied ||
        state.deciding ||
        state.mustReload ||
        session.getSnapshot().busy ||
        !detail ||
        detail.status !== "PENDING" ||
        detail.requested_by === actor ||
        (decision === "approve" && state.approveBlocked) ||
        !validSkillDecisionText(state.draft.reason, true) ||
        !validSkillDecisionText(state.draft.opinion, false)
      )
        return false
      const version = generation
      const opinion = trimSkillText(state.draft.opinion)
      let expertOpinion: string | null = null
      if (opinion) expertOpinion = opinion
      const input = {
        expected_request_version: detail.version,
        reason: trimSkillText(state.draft.reason),
        expert_opinion: expertOpinion,
      }
      set({ ...state, deciding: true, detailMessage: "" })
      let posted = false
      try {
        const result = await session.catalogMutation((csrf) => {
          posted = true
          return api.decide(detail.request_id, decision, input, csrf, detailController?.signal)
        })
        if (!current(version)) return false
        let message = "Đã chấp thuận và cập nhật năng lực chính thức."
        if (decision === "reject") message = "Đã từ chối đề nghị. Năng lực chính thức giữ nguyên."
        set({
          ...state,
          detail: result,
          deciding: false,
          draft: { reason: "", opinion: "" },
          detailMessage: message,
        })
        await loadHistory()
        return true
      } catch (error) {
        if (!current(version) || denied(error)) return false
        const unknown =
          posted && (!(error instanceof AuthError) || error.status === 0 || error.status >= 500)
        const changed =
          error instanceof AuthError &&
          (error.code === "STALE_REQUEST" || error.code === "REQUEST_ALREADY_RESOLVED")
        const approveBlocked =
          state.approveBlocked ||
          (error instanceof AuthError &&
            (error.code === "TARGET_INACTIVE" || error.code === "STALE_DATA"))
        let message = skillRequestErrorMessage(error)
        if (unknown)
          message =
            "Chưa xác định kết quả quyết định. Hãy tải lại chi tiết để đối soát; không gửi lại quyết định."
        if (error instanceof AuthError && error.code === "STALE_DATA")
          message =
            "Năng lực chính thức đã thay đổi. Không thể chấp thuận; vẫn có thể từ chối với phiên bản đề nghị hiện tại."
        set({
          ...state,
          deciding: false,
          mustReload: unknown || changed,
          approveBlocked,
          detailMessage: message,
        })
        if (changed)
          await loadDetail(
            detail.request_id,
            "Đề nghị đã thay đổi; chi tiết được tải lại trước khi xử lý tiếp.",
          )
        return false
      }
    },
  }
}
export type SkillReviewResource = ReturnType<typeof createSkillReviewResource>

import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import {
  taskExecutionErrorMessage,
  taskExecutionOutcomeUnknown,
  validateTaskText,
  type TaskExecutionApi,
  type ReviewQuery,
  type ReviewQueuePage,
  type SubmissionPage,
  type SubmissionDetail,
} from "../task-execution/task-execution-api.ts"

export type TaskReviewApi = Pick<
  TaskExecutionApi,
  "reviews" | "submissions" | "submission" | "decide"
>
type Decision = { submissionId: number; action: "accept" | "request-changes"; comment: string }
export type TaskReviewState = {
  queue?: ReviewQueuePage
  queueLoading: boolean
  queueMessage: string
  query: ReviewQuery
  taskId?: number
  history?: SubmissionPage
  historyLoading: boolean
  historyMessage: string
  detail?: SubmissionDetail
  selectedId?: number
  detailLoading: boolean
  detailMessage: string
  decision?: Decision
  decisionMessage: string
  saving: boolean
  uncertain: boolean
  mustReload: boolean
  denied: boolean
  notice: string
}
function emptyState(): TaskReviewState {
  return {
    queueLoading: false,
    queueMessage: "",
    query: { q: "", page: 1, pageSize: 20 },
    historyLoading: false,
    historyMessage: "",
    detailLoading: false,
    detailMessage: "",
    decisionMessage: "",
    saving: false,
    uncertain: false,
    mustReload: false,
    denied: false,
    notice: "",
  }
}

export function createTaskReviewResource(
  api: TaskReviewApi,
  session: AuthSession,
  projectId: number,
  initialAccess: boolean,
  onChanged: () => void = () => {},
) {
  let state = emptyState(),
    access = initialAccess,
    generation = 0,
    queueVersion = 0,
    historyVersion = 0,
    detailVersion = 0
  let queueController: AbortController | undefined,
    historyController: AbortController | undefined,
    detailController: AbortController | undefined,
    mutationController: AbortController | undefined
  const actor = session.getSnapshot().principal
  const listeners = new Set<() => void>()
  function set(next: TaskReviewState) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function normal() {
    const current = session.getSnapshot()
    return (
      current.phase === "authenticated" &&
      current.principal !== null &&
      current.principal?.user_id === actor?.user_id &&
      current.principal?.employee_id === actor?.employee_id &&
      !current.principal?.must_change_password
    )
  }
  function current(version: number) {
    return version === generation && access && normal() && !state.denied
  }
  function clear(message = "", denied = false) {
    generation++
    queueVersion++
    historyVersion++
    detailVersion++
    queueController?.abort()
    historyController?.abort()
    detailController?.abort()
    mutationController?.abort()
    set({ ...emptyState(), denied, queueMessage: message })
  }
  function accessError(error: unknown, queue = false) {
    if (!(error instanceof AuthError)) return false
    if (error.status === 401 || error.status === 403 || (queue && error.status === 404)) {
      clear(taskExecutionErrorMessage(error), true)
      if (error.status !== 404) void session.check()
      return true
    }
    return false
  }
  function closeTask() {
    historyVersion++
    detailVersion++
    historyController?.abort()
    detailController?.abort()
    set({
      ...state,
      taskId: undefined,
      history: undefined,
      historyLoading: false,
      historyMessage: "",
      selectedId: undefined,
      detail: undefined,
      detailLoading: false,
      detailMessage: "",
      decision: undefined,
      decisionMessage: "",
      mustReload: false,
      uncertain: false,
      notice: "",
    })
  }
  async function loadQueue(query = state.query) {
    if (!current(generation)) return
    queueController?.abort()
    const controller = new AbortController()
    queueController = controller
    const version = generation,
      reading = ++queueVersion
    set({ ...state, query, queueLoading: true, queueMessage: "" })
    try {
      const queue = await api.reviews(projectId, query, controller.signal)
      if (!current(version) || reading !== queueVersion) return
      set({ ...state, queue, queueLoading: false })
    } catch (error) {
      if (!current(version) || reading !== queueVersion || controller.signal.aborted) return
      if (accessError(error, true)) return
      set({ ...state, queueLoading: false, queueMessage: taskExecutionErrorMessage(error) })
    }
  }
  async function loadSubmission(submissionId: number, reconcile = false) {
    if (!current(generation) || state.saving) return
    detailController?.abort()
    const controller = new AbortController()
    detailController = controller
    const version = generation,
      taskId = state.taskId,
      reading = ++detailVersion
    let detail = state.detail
    if (state.selectedId !== submissionId) detail = undefined
    set({ ...state, detail, selectedId: submissionId, detailLoading: true, detailMessage: "" })
    try {
      const result = await api.submission(submissionId, controller.signal)
      if (!current(version) || reading !== detailVersion || state.taskId !== taskId) return
      if (result.task.project_id !== projectId || result.task.task_id !== taskId)
        throw new AuthError(0, "INVALID_RESPONSE")
      let decision = state.decision,
        uncertain = state.uncertain,
        mustReload = state.mustReload,
        decisionMessage = state.decisionMessage
      if (!reconcile && decision?.submissionId === result.submission_id && !result.can_review) {
        mustReload = true
        decisionMessage =
          "Lần nộp không còn cho phép quyết định. Tải kết luận hiện hành để đối soát."
      }
      if (reconcile) {
        decision = undefined
        uncertain = false
        mustReload = false
        decisionMessage = "Đã tải kết luận hiện hành. Hãy đối chiếu trước khi thao tác tiếp."
        // Lịch sử đang tải từ snapshot cũ không được ghi đè kết luận vừa đối soát.
        historyVersion++
        historyController?.abort()
      }
      let history = state.history
      if (reconcile && history) {
        history = {
          ...history,
          items: history.items.map((row) => {
            if (row.submission_id === result.submission_id) return { ...row, review: result.review }
            return row
          }),
        }
      }
      set({
        ...state,
        history,
        historyLoading: state.historyLoading && !reconcile,
        detail: result,
        detailLoading: false,
        decision,
        decisionMessage,
        uncertain,
        mustReload,
      })
      if (reconcile) {
        void loadQueue()
        onChanged()
      }
    } catch (error) {
      if (!current(version) || reading !== detailVersion || controller.signal.aborted) return
      if (accessError(error)) return
      if (error instanceof AuthError && error.status === 404) {
        set({
          ...state,
          detail: undefined,
          selectedId: undefined,
          detailLoading: false,
          detailMessage: taskExecutionErrorMessage(error),
          decision: undefined,
          decisionMessage: "",
          uncertain: false,
          mustReload: false,
        })
        return
      }
      set({ ...state, detailLoading: false, detailMessage: taskExecutionErrorMessage(error) })
    }
  }
  async function loadTask(taskId: number, page = 1) {
    if (!current(generation) || state.saving) return
    if (state.taskId !== taskId) closeTask()
    historyController?.abort()
    const controller = new AbortController()
    historyController = controller
    const version = generation,
      reading = ++historyVersion
    set({ ...state, taskId, historyLoading: true, historyMessage: "" })
    try {
      const history = await api.submissions(taskId, { page, pageSize: 20 }, controller.signal)
      if (!current(version) || reading !== historyVersion || state.taskId !== taskId) return
      set({ ...state, history, historyLoading: false })
      let selectedId = state.selectedId
      if (selectedId === undefined) selectedId = history.items[0]?.submission_id
      if (selectedId !== undefined) await loadSubmission(selectedId)
    } catch (error) {
      if (!current(version) || reading !== historyVersion || controller.signal.aborted) return
      if (accessError(error)) return
      if (error instanceof AuthError && error.status === 404) {
        closeTask()
        set({ ...state, taskId, historyMessage: taskExecutionErrorMessage(error) })
        return
      }
      set({ ...state, historyLoading: false, historyMessage: taskExecutionErrorMessage(error) })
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
        if (!normal()) clear("Phiên không còn hiệu lực.", true)
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    setAccess(next: boolean) {
      if (access === next) return
      access = next
      clear("Bạn không còn phụ trách nghiệm thu dự án này.", !next)
    },
    clear,
    closeTask,
    loadQueue,
    loadTask,
    loadSubmission,
    openDecision(action: Decision["action"]) {
      if (!current(generation) || state.saving || state.mustReload || !state.detail?.can_review)
        return
      set({
        ...state,
        decision: { submissionId: state.detail.submission_id, action, comment: "" },
        decisionMessage: "",
        notice: "",
      })
    },
    editComment(comment: string) {
      if (!state.decision || state.saving || state.mustReload) return
      set({ ...state, decision: { ...state.decision, comment }, decisionMessage: "" })
    },
    closeDecision() {
      if (state.saving) return
      let decisionMessage = ""
      if (state.mustReload) decisionMessage = state.decisionMessage
      set({ ...state, decision: undefined, decisionMessage })
    },
    dismissNotice() {
      set({ ...state, notice: "" })
    },
    reconcile() {
      if (state.selectedId !== undefined) return loadSubmission(state.selectedId, true)
      return Promise.resolve()
    },
    async decide() {
      const draft = state.decision
      if (
        !current(generation) ||
        state.saving ||
        state.mustReload ||
        !draft ||
        !state.detail?.can_review ||
        state.detail.submission_id !== draft.submissionId
      )
        return
      let comment: string | null
      try {
        comment = validateTaskText(draft.comment, draft.action === "request-changes")
      } catch (error) {
        set({ ...state, decisionMessage: taskExecutionErrorMessage(error) })
        return
      }
      const version = generation
      const controller = new AbortController()
      let posted = false
      mutationController = controller
      set({ ...state, saving: true, decisionMessage: "", notice: "" })
      try {
        const result = await session.catalogMutation((token) => {
          posted = true
          return api.decide(draft.submissionId, draft.action, comment, token, controller.signal)
        })
        if (!current(version)) return
        let notice = "Đã nghiệm thu kết quả công việc."
        if (result.review.result === "REJECTED") notice = "Đã yêu cầu chỉnh sửa kết quả."
        set({ ...state, saving: false, decision: undefined, notice })
        await loadSubmission(draft.submissionId)
        void loadQueue()
        if (state.taskId !== undefined) void loadTask(state.taskId, state.history?.page ?? 1)
        onChanged()
      } catch (error) {
        if (!current(version)) return
        if (accessError(error)) return
        if (error instanceof AuthError && error.status === 404) {
          set({
            ...state,
            saving: false,
            decision: undefined,
            detail: undefined,
            selectedId: undefined,
            detailMessage: taskExecutionErrorMessage(error),
          })
          return
        }
        const uncertain = posted && taskExecutionOutcomeUnknown(error)
        let mustReload = uncertain
        if (
          error instanceof AuthError &&
          ["STALE_SUBMISSION", "STALE_TASK", "SUBMISSION_ALREADY_REVIEWED"].includes(error.code)
        )
          mustReload = true
        let message = taskExecutionErrorMessage(error)
        if (uncertain)
          message =
            "Chưa xác định kết quả lưu. Tải kết luận hiện hành để đối soát; không gửi lại quyết định."
        set({ ...state, saving: false, uncertain, mustReload, decisionMessage: message })
      }
    },
  }
}

export type TaskReviewResource = ReturnType<typeof createTaskReviewResource>
export function taskReviewDirty(state: TaskReviewState) {
  return state.saving || state.mustReload || Boolean(state.decision?.comment)
}

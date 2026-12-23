import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import {
  buildSubmitInput,
  taskExecutionErrorMessage,
  taskExecutionOutcomeUnknown,
  validateTaskText,
  type TaskExecutionApi,
  type Execution,
  type ExpectedState,
  type SubmitInput,
  type Receipt,
  type ContributionPage,
  type ContributionDetail,
  type SubmissionPage,
  type SubmissionDetail,
} from "../task-execution/task-execution-api.ts"

type Phase = "loading" | "ready" | "error"
type Action = "start" | "pause" | "resume" | "submit"
type Draft = {
  action: Action
  expected: ExpectedState
  summary: string
  links: string
  reason: string
  payload?: SubmitInput
  key?: string
  confirming: boolean
}
export function createTaskExecutionResource(
  api: TaskExecutionApi,
  session: AuthSession,
  makeKey: () => string = () => crypto.randomUUID(),
) {
  type State = {
    phase: Phase
    taskId?: number
    execution?: Execution
    contribution?: ContributionDetail
    turns?: ContributionPage
    contributions?: ContributionPage
    contributionsPhase: Phase
    contributionsMessage: string
    history?: SubmissionPage
    historyPhase: Phase
    historyMessage: string
    submission?: SubmissionDetail
    submissionLoading: boolean
    submissionMessage: string
    draft?: Draft
    fields: Record<string, string>
    message: string
    messageTone: "error" | "info"
    success: string
    saving: boolean
    unknown: boolean
    mustReload: boolean
    receipt?: Receipt
    denied: boolean
  }
  function empty(): State {
    return {
      phase: "loading",
      contributionsPhase: "loading",
      contributionsMessage: "",
      historyPhase: "loading",
      historyMessage: "",
      submissionLoading: false,
      submissionMessage: "",
      fields: {},
      message: "",
      messageTone: "error",
      success: "",
      saving: false,
      unknown: false,
      mustReload: false,
      denied: false,
    }
  }
  let state = empty(),
    generation = 0,
    reading = 0,
    historyReading = 0,
    submissionReading = 0,
    listReading = 0
  let taskController: AbortController | undefined,
    historyController: AbortController | undefined,
    submissionController: AbortController | undefined,
    listController: AbortController | undefined,
    mutationController: AbortController | undefined
  const actor = session.getSnapshot().principal
  const listeners = new Set<() => void>()
  function set(next: State) {
    state = next
    listeners.forEach((listener) => listener())
  }
  function normal() {
    const current = session.getSnapshot()
    return (
      current.phase === "authenticated" &&
      !current.principal?.must_change_password &&
      current.principal?.user_id === actor?.user_id &&
      current.principal?.employee_id === actor?.employee_id
    )
  }
  function valid(version: number) {
    return version === generation && normal() && !state.denied
  }
  function clear(message = "", denied = false) {
    generation++
    taskController?.abort()
    historyController?.abort()
    submissionController?.abort()
    listController?.abort()
    mutationController?.abort()
    set({
      ...empty(),
      phase: "error",
      contributionsPhase: "error",
      historyPhase: "error",
      message,
      denied,
    })
  }
  function accessError(error: unknown) {
    if (!(error instanceof AuthError) || ![401, 403].includes(error.status)) return false
    clear(taskExecutionErrorMessage(error), true)
    void session.check()
    return true
  }
  function assignmentId() {
    return state.execution?.assignment_id ?? state.contribution?.contribution.assignment_id
  }
  function close() {
    reading++
    historyReading++
    submissionReading++
    taskController?.abort()
    historyController?.abort()
    submissionController?.abort()
    mutationController?.abort()
    set({
      ...empty(),
      contributions: state.contributions,
      contributionsPhase: state.contributionsPhase,
      contributionsMessage: state.contributionsMessage,
      denied: state.denied,
    })
  }
  function invalidateHistory() {
    historyReading++
    submissionReading++
    historyController?.abort()
    submissionController?.abort()
    set({
      ...state,
      history: undefined,
      historyPhase: "error",
      historyMessage: "Chưa tải lại được lịch sử sau lần nộp mới. Hãy tải lại chi tiết.",
      submission: undefined,
      submissionLoading: false,
      submissionMessage: "",
    })
  }
  async function loadHistory(page = 1) {
    const taskId = state.taskId,
      assignment = assignmentId()
    if (!normal() || state.denied || !taskId || !assignment) return
    historyController?.abort()
    historyController = new AbortController()
    const version = generation,
      request = ++historyReading
    set({ ...state, historyPhase: "loading", historyMessage: "" })
    try {
      const result = await api.submissions(
        taskId,
        { page, pageSize: 20, assignmentId: assignment },
        historyController.signal,
      )
      if (valid(version) && request === historyReading && assignment === assignmentId())
        set({ ...state, history: result, historyPhase: "ready" })
    } catch (error) {
      if (!valid(version) || request !== historyReading || accessError(error)) return
      set({
        ...state,
        history: undefined,
        historyPhase: "error",
        historyMessage: taskExecutionErrorMessage(error),
      })
    }
  }
  async function loadSubmission(id: number) {
    if (!normal() || state.denied) return
    submissionController?.abort()
    submissionController = new AbortController()
    const version = generation,
      request = ++submissionReading,
      assignment = assignmentId()
    set({ ...state, submission: undefined, submissionLoading: true, submissionMessage: "" })
    try {
      const detail = await api.submission(id, submissionController.signal)
      if (!valid(version) || request !== submissionReading || assignment !== assignmentId()) return
      if (detail.assignment_id !== assignment || detail.task.task_id !== state.taskId)
        throw new AuthError(404, "NOT_FOUND")
      set({ ...state, submission: detail, submissionLoading: false })
    } catch (error) {
      if (!valid(version) || request !== submissionReading || accessError(error)) return
      set({
        ...state,
        submission: undefined,
        submissionLoading: false,
        submissionMessage: taskExecutionErrorMessage(error),
      })
    }
  }
  async function loadTask(taskId: number, background = false, preferredAssignmentId?: number) {
    if (!normal() || state.denied) return
    if (state.taskId !== taskId) close()
    if (
      state.saving ||
      (background && state.unknown) ||
      (state.unknown && state.draft?.action === "submit")
    )
      return
    taskController?.abort()
    taskController = new AbortController()
    const previousExecution = state.execution,
      previousContribution = state.contribution
    let executionMissing = false
    let selectedAssignment = preferredAssignmentId
    if (!selectedAssignment) selectedAssignment = previousContribution?.contribution.assignment_id
    const controller = taskController,
      version = generation,
      request = ++reading
    if (!background)
      set({
        ...state,
        phase: "loading",
        taskId,
        execution: undefined,
        contribution: undefined,
        message: "",
      })
    try {
      let execution: Execution | undefined
      try {
        execution = await api.execution(taskId, controller.signal)
      } catch (error) {
        if (!(error instanceof AuthError) || error.status !== 404) throw error
        executionMissing = true
      }
      if (!valid(version) || request !== reading) return
      if (execution && selectedAssignment === undefined) {
        if (previousExecution && previousExecution.assignment_id !== execution.assignment_id) {
          historyReading++
          submissionReading++
          historyController?.abort()
          submissionController?.abort()
          set({
            ...state,
            draft: undefined,
            fields: {},
            history: undefined,
            submission: undefined,
            message: "Lượt giao đã thay đổi. Nội dung chưa gửi của lượt trước đã được bỏ.",
          })
        }
        set({
          ...state,
          phase: "ready",
          execution,
          contribution: undefined,
          turns: undefined,
          taskId,
        })
      } else {
        // Đóng góp đã kết thúc chỉ dùng projection đúng lượt của chính chủ.
        const turns = await api.contributions({ taskId, page: 1, pageSize: 20 }, controller.signal)
        if (!valid(version) || request !== reading) return
        const latest = turns.items[0]
        if (!selectedAssignment) selectedAssignment = latest?.assignment_id
        if (!selectedAssignment) throw new AuthError(404, "NOT_FOUND")
        const contribution = await api.contribution(selectedAssignment, controller.signal)
        if (!valid(version) || request !== reading) return
        if (contribution.contribution.task_id !== taskId) throw new AuthError(404, "NOT_FOUND")
        set({
          ...state,
          phase: "ready",
          execution: undefined,
          contribution,
          turns,
          taskId,
          draft: undefined,
          fields: {},
          unknown: false,
          mustReload: false,
        })
      }
      if (!background) set({ ...state, mustReload: false })
      await loadHistory(state.history?.page ?? 1)
    } catch (error) {
      if (!valid(version) || request !== reading || accessError(error)) return
      const missing = executionMissing || (error instanceof AuthError && error.status === 404)
      set({
        ...state,
        phase: "error",
        execution: previousExecution,
        contribution: previousContribution,
        messageTone: "error",
        message: taskExecutionErrorMessage(error),
        mustReload: true,
      })
      if (missing)
        set({
          ...state,
          execution: undefined,
          contribution: undefined,
          history: undefined,
          submission: undefined,
          draft: undefined,
          fields: {},
        })
    }
  }
  async function loadContribution(id: number) {
    if (!normal() || state.denied || state.saving) return
    taskController?.abort()
    taskController = new AbortController()
    historyReading++
    submissionReading++
    historyController?.abort()
    submissionController?.abort()
    const version = generation,
      request = ++reading
    set({
      ...state,
      phase: "loading",
      execution: undefined,
      contribution: undefined,
      history: undefined,
      submission: undefined,
      draft: undefined,
      fields: {},
      message: "",
      receipt: undefined,
      unknown: false,
    })
    try {
      const contribution = await api.contribution(id, taskController.signal)
      if (!valid(version) || request !== reading) return
      set({ ...state, phase: "ready", contribution, taskId: contribution.contribution.task_id })
      await loadHistory()
    } catch (error) {
      if (!valid(version) || request !== reading || accessError(error)) return
      set({
        ...state,
        phase: "error",
        messageTone: "error",
        message: taskExecutionErrorMessage(error),
      })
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
    clear,
    close,
    loadTask,
    loadHistory,
    loadSubmission,
    loadContribution,
    async loadContributions(page = 1, projectId?: number) {
      if (!normal() || state.denied) return
      listController?.abort()
      listController = new AbortController()
      const version = generation,
        request = ++listReading
      set({
        ...state,
        contributionsPhase: "loading",
        contributions: undefined,
        contributionsMessage: "",
      })
      try {
        const contributions = await api.contributions(
          { page, pageSize: 20, projectId },
          listController.signal,
        )
        if (valid(version) && request === listReading)
          set({ ...state, contributions, contributionsPhase: "ready" })
      } catch (error) {
        if (!valid(version) || request !== listReading || accessError(error)) return
        set({
          ...state,
          contributionsPhase: "error",
          contributionsMessage: taskExecutionErrorMessage(error),
        })
      }
    },
    async loadTurns(page: number) {
      if (!state.taskId || !normal() || state.denied) return
      taskController?.abort()
      taskController = new AbortController()
      const version = generation,
        taskId = state.taskId,
        request = ++reading
      try {
        const turns = await api.contributions({ taskId, page, pageSize: 20 }, taskController.signal)
        if (valid(version) && request === reading && taskId === state.taskId)
          set({ ...state, turns })
      } catch (error) {
        if (valid(version) && request === reading && !accessError(error))
          set({ ...state, messageTone: "error", message: taskExecutionErrorMessage(error) })
      }
    },
    abandonDraft() {
      if (state.saving) return
      set({
        ...state,
        draft: undefined,
        fields: {},
        unknown: false,
        mustReload: true,
        message:
          "Nội dung trong bộ nhớ đã được bỏ. Hãy tải lại trạng thái và lịch sử trước khi thực hiện thao tác mới.",
      })
    },
    openDraft(action: Action) {
      const execution = state.execution
      if (
        !normal() ||
        session.getSnapshot().busy ||
        state.denied ||
        state.saving ||
        state.unknown ||
        state.mustReload ||
        !execution?.allowed_actions.includes(
          action.toUpperCase() as "START" | "PAUSE" | "RESUME" | "SUBMIT",
        )
      )
        return
      set({
        ...state,
        draft: {
          action,
          expected: {
            expected_assignment_id: execution.assignment_id,
            expected_status_history_id: execution.last_status_history_id,
          },
          summary: "",
          links: "",
          reason: "",
          confirming: false,
        },
        fields: {},
        message: "",
        success: "",
        receipt: undefined,
      })
    },
    updateDraft(patch: Partial<Pick<Draft, "summary" | "links" | "reason">>) {
      if (!state.draft || state.saving || state.unknown) return
      set({
        ...state,
        draft: { ...state.draft, ...patch, confirming: false, payload: undefined },
        fields: {},
        message: "",
      })
    },
    cancelDraft() {
      if (state.saving || state.unknown) return
      set({ ...state, draft: undefined, fields: {}, message: "" })
    },
    backToDraft() {
      if (state.draft && !state.saving && !state.unknown)
        set({
          ...state,
          draft: { ...state.draft, confirming: false, payload: undefined },
          fields: {},
        })
    },
    confirmDraft() {
      if (!state.draft || state.saving || state.unknown || state.mustReload) return
      const draft = state.draft
      try {
        if (draft.action === "submit") {
          const payload = buildSubmitInput(draft.expected, draft.summary, draft.links)
          set({ ...state, draft: { ...draft, payload, confirming: true }, fields: {}, message: "" })
        } else {
          let reason = draft.reason
          if (draft.action === "pause") reason = validateTaskText(reason, true) ?? ""
          set({ ...state, draft: { ...draft, reason, confirming: true }, fields: {}, message: "" })
        }
      } catch (error) {
        let fields: Record<string, string> = {}
        if (error instanceof AuthError && "fields" in error)
          fields = error.fields as Record<string, string>
        if (draft.action === "pause" && fields.text) fields = { reason: fields.text }
        set({ ...state, fields, messageTone: "error", message: taskExecutionErrorMessage(error) })
      }
    },
    async save() {
      const draft = state.draft,
        taskId = state.taskId
      if (
        !normal() ||
        !draft?.confirming ||
        !taskId ||
        state.saving ||
        state.unknown ||
        state.mustReload
      )
        return
      mutationController = new AbortController()
      const version = generation,
        request = reading
      let key = draft.key
      if (draft.action === "submit" && !key) key = makeKey()
      const pending = { ...draft, key }
      let posted = false
      set({ ...state, draft: pending, saving: true, message: "", success: "" })
      try {
        let receipt: Receipt | undefined
        await session.catalogMutation(async (token) => {
          if (pending.action === "submit" && pending.payload && pending.key) {
            posted = true
            const result = await api.submit(
              taskId,
              pending.payload,
              pending.key,
              token,
              mutationController?.signal,
            )
            receipt = result.receipt
          } else if (pending.action !== "submit") {
            posted = true
            await api.transition(
              taskId,
              pending.action,
              pending.expected,
              token,
              pending.reason,
              mutationController?.signal,
            )
          }
        })
        if (!valid(version) || request !== reading) return
        let success = "Trạng thái công việc đã được cập nhật."
        if (receipt) {
          success = "Đã nộp kết quả công việc."
          invalidateHistory()
        }
        set({
          ...state,
          saving: false,
          draft: undefined,
          unknown: false,
          fields: {},
          receipt,
          success,
        })
        await loadTask(taskId, true)
        if (receipt && valid(version)) await loadSubmission(receipt.submission_id)
      } catch (error) {
        if (!valid(version) || request !== reading || accessError(error)) return
        const unknown = posted && taskExecutionOutcomeUnknown(error)
        let message = taskExecutionErrorMessage(error)
        if (unknown)
          message =
            "Chưa xác nhận được kết quả lưu. Hãy đối soát trước khi thao tác tiếp; không gửi lại. Mã đối soát được giữ trong phiên màn hình này."
        if (!posted && taskExecutionOutcomeUnknown(error))
          message = "Chưa gửi thao tác vì không lấy được xác nhận phiên. Bạn có thể thử lại."
        let fields: Record<string, string> = {}
        if (error instanceof AuthError && "fields" in error)
          fields = error.fields as Record<string, string>
        set({
          ...state,
          saving: false,
          unknown,
          fields,
          mustReload: unknown || (error instanceof AuthError && error.status === 409),
          messageTone: "error",
          message,
        })
      }
    },
    async reconcile() {
      const taskId = state.taskId,
        draft = state.draft
      if (!normal() || !taskId || state.saving || state.denied) return
      if (!state.unknown || draft?.action !== "submit" || !draft.key) {
        await loadTask(taskId)
        if (normal() && !state.denied && state.phase === "ready")
          set({
            ...state,
            draft: undefined,
            unknown: false,
            mustReload: false,
            messageTone: "info",
            message:
              "Đã tải trạng thái hiện hành. Kết quả này không xác nhận thao tác trước đó của bạn đã thành công.",
          })
        return
      }
      mutationController = new AbortController()
      const version = generation,
        request = reading
      set({ ...state, saving: true })
      try {
        const receipt = await session.catalogMutation((token) =>
          api.lookup(taskId, draft.key!, token, mutationController?.signal),
        )
        if (!valid(version) || request !== reading) return
        invalidateHistory()
        set({
          ...state,
          saving: false,
          draft: undefined,
          receipt,
          unknown: false,
          mustReload: false,
          messageTone: "info",
          message: "Đã nhận mã lần nộp. Đang tải chi tiết kết quả.",
          success: "",
        })
        await loadTask(taskId, true)
        if (valid(version)) await loadSubmission(receipt.submission_id)
      } catch (error) {
        if (!valid(version) || request !== reading || accessError(error)) return
        set({
          ...state,
          saving: false,
          unknown: true,
          mustReload: true,
          message:
            "Chưa xác định được kết quả nộp. Hãy đối soát lại hoặc rời màn; không gửi lại đề nghị.",
        })
      }
    },
    dismissSuccess() {
      set({ ...state, success: "" })
    },
  }
}
export type TaskExecutionResource = ReturnType<typeof createTaskExecutionResource>

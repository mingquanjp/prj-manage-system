import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import { trimSkillText } from "../skills/skill-requests-api.ts"
import type { ServerSkill } from "../skill-catalog/skill-catalog-api.ts"
import {
  structureErrorMessage,
  taskDraft,
  taskBefore,
  type ServerTaskDetail,
  type ServerTaskGroup,
  type ServerTaskSummary,
  type StructureApi,
  type StructurePage,
  type StructureProject,
  type StructureQuery,
  type TaskDraft,
} from "./structure-api.ts"

type GroupEditor = { kind: "group"; before?: ServerTaskGroup; name: string; description: string }
type TaskEditor = {
  kind: "task"
  before?: ServerTaskDetail
  draft: TaskDraft
  initialDraft: TaskDraft
}
export type StructureEditor = GroupEditor | TaskEditor
export type StructureState = {
  phase: "loading" | "ready" | "error"
  tasks?: StructurePage<ServerTaskSummary>
  groups?: ServerTaskGroup[]
  detail?: ServerTaskDetail
  detailLoading: boolean
  detailMessage: string
  skills?: ServerSkill[]
  editor?: StructureEditor
  editorLoading: boolean
  saving: boolean
  mustReload: boolean
  denied: boolean
  message: string
  notice: string
  noticeKind: "success" | "info"
  editorMessage: string
}
function emptyState(): StructureState {
  return {
    phase: "loading",
    detailLoading: false,
    detailMessage: "",
    editorLoading: false,
    saving: false,
    mustReload: false,
    denied: false,
    message: "",
    notice: "",
    noticeKind: "success",
    editorMessage: "",
  }
}
export function createStructureResource(
  api: StructureApi,
  session: AuthSession,
  initial: StructureProject,
  onProjectRefresh: () => void,
) {
  let project = initial,
    state = emptyState(),
    generation = 0,
    listReading = 0,
    detailReading = 0,
    editorReading = 0
  let blockedTaskId: number | undefined, blockedListQuery: string | undefined
  let listController: AbortController | undefined,
    detailController: AbortController | undefined,
    editorController: AbortController | undefined,
    mutationController: AbortController | undefined
  const actor = session.getSnapshot().principal?.user_id
  const listeners = new Set<() => void>()
  function set(next: StructureState) {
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
      project.permissions.read_structure
    )
  }
  function current(version: number) {
    return version === generation && allowed() && !state.denied
  }
  function clear(message = "", denied = false) {
    generation++
    listReading++
    detailReading++
    editorReading++
    listController?.abort()
    detailController?.abort()
    editorController?.abort()
    mutationController?.abort()
    set({ ...emptyState(), phase: "error", message, denied })
  }
  function accessError(error: unknown, taskId?: number) {
    if (!(error instanceof AuthError)) return false
    if (error.status === 401 || error.status === 403 || error.status === 404) {
      if (error.status === 404 && taskId !== undefined) blockedTaskId = taskId
      // 404 cũng có thể là mất trách nhiệm; không giữ cấu trúc cũ trong lúc xác minh lại quyền.
      clear(structureErrorMessage(error), true)
      if (error.status === 401 || error.status === 403) void session.check()
      onProjectRefresh()
      return true
    }
    return false
  }
  function closeEditor() {
    if (state.saving) return
    editorReading++
    editorController?.abort()
    set({
      ...state,
      editor: undefined,
      skills: undefined,
      editorLoading: false,
      editorMessage: "",
      mustReload: state.mustReload,
    })
  }
  async function load(query: StructureQuery, manual = false) {
    if (!allowed() || state.denied || state.saving) return
    const queryKey = JSON.stringify(query)
    if (manual) blockedListQuery = undefined
    if (blockedListQuery === queryKey) {
      set({
        ...state,
        phase: "error",
        tasks: undefined,
        groups: undefined,
        message:
          "Chưa đọc được cấu trúc theo bộ lọc này. Hãy bỏ bộ lọc hoặc tải lại để kiểm tra quyền hiện hành.",
      })
      return
    }
    listController?.abort()
    listController = new AbortController()
    const version = generation,
      reading = ++listReading
    set({ ...state, phase: "loading", tasks: undefined, message: "" })
    try {
      const groups = await api.allGroups(project.project_id, listController.signal)
      if (!current(version) || reading !== listReading) return
      if (
        query.groupId !== undefined &&
        !groups.some((group) => group.task_group_id === query.groupId)
      ) {
        set({
          ...state,
          phase: "error",
          tasks: undefined,
          groups,
          message: "Nhóm đang lọc không thuộc dự án hoặc không còn tồn tại.",
        })
        return
      }
      const tasks = await api.tasks(project.project_id, query, listController.signal)
      if (!current(version) || reading !== listReading) return
      set({ ...state, phase: "ready", groups, tasks })
    } catch (error) {
      if (!current(version) || reading !== listReading) return
      if (error instanceof AuthError && error.status === 404) blockedListQuery = queryKey
      if (accessError(error)) return
      set({ ...state, phase: "error", tasks: undefined, message: structureErrorMessage(error) })
    }
  }
  async function loadDetail(id: number, manual = false) {
    if (!allowed() || state.denied || state.saving) return
    if (manual) blockedTaskId = undefined
    if (blockedTaskId === id) {
      set({
        ...state,
        detail: undefined,
        detailLoading: false,
        detailMessage:
          "Không tìm thấy công việc hoặc bạn không còn quyền đọc. Hãy tải lại thủ công để kiểm tra.",
      })
      return
    }
    detailController?.abort()
    detailController = new AbortController()
    const version = generation,
      reading = ++detailReading
    set({ ...state, detail: undefined, detailLoading: true, detailMessage: "" })
    try {
      const detail = await api.detail(project.project_id, id, detailController.signal)
      if (current(version) && reading === detailReading)
        set({ ...state, detail, detailLoading: false })
    } catch (error) {
      if (!current(version) || reading !== detailReading || accessError(error, id)) return
      const next = {
        ...state,
        detail: undefined,
        detailLoading: false,
        detailMessage: structureErrorMessage(error),
      }
      set(next)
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
        if (!allowed() && !state.denied) clear("Phiên không còn quyền đọc cấu trúc dự án.", true)
      })
      return () => {
        unsubscribe()
        clear()
      }
    },
    setProject(next: StructureProject) {
      const previous = project
      project = next
      if (!next.permissions.read_structure) {
        clear("Bạn không còn quyền đọc cấu trúc dự án.", true)
        return
      }
      if (previous.permissions.edit_structure && !next.permissions.edit_structure) {
        generation++
        editorReading++
        editorController?.abort()
        mutationController?.abort()
        set({
          ...state,
          editor: undefined,
          skills: undefined,
          editorLoading: false,
          saving: false,
          mustReload: false,
          editorMessage: "",
          detail: undefined,
          detailLoading: false,
          groups: undefined,
          tasks: undefined,
          phase: "loading",
          message: "Quyền chỉnh sửa đã thay đổi; cấu trúc cần được tải lại.",
        })
        listReading++
        detailReading++
        listController?.abort()
        detailController?.abort()
      }
      // Chỉ GET thông tin dự án mới được mở lại resource sau khi một thao tác bị từ chối quyền.
      if (next !== previous && state.denied && allowed()) {
        const nextState = emptyState()
        if (blockedTaskId !== undefined)
          nextState.detailMessage =
            "Không tìm thấy công việc hoặc quyền đọc đã thay đổi. Hãy tải lại thủ công để kiểm tra."
        set(nextState)
      }
    },
    clear,
    load,
    loadDetail,
    closeDetail() {
      if (state.saving) return
      blockedTaskId = undefined
      detailReading++
      detailController?.abort()
      set({ ...state, detail: undefined, detailLoading: false, detailMessage: "" })
    },
    closeEditor,
    openGroup(group?: ServerTaskGroup) {
      if (
        !allowed() ||
        state.denied ||
        !project.permissions.edit_structure ||
        state.saving ||
        state.mustReload
      )
        return
      if (
        group &&
        (group.project_id !== project.project_id ||
          !state.groups?.some((item) => item.task_group_id === group.task_group_id))
      )
        return
      closeEditor()
      set({
        ...state,
        editor: {
          kind: "group",
          before: group,
          name: group?.group_name ?? "",
          description: group?.description ?? "",
        },
      })
    },
    async openTask(id?: number, groupId = 0) {
      if (
        !allowed() ||
        state.denied ||
        !project.permissions.edit_structure ||
        state.saving ||
        state.mustReload
      )
        return
      if (id !== undefined && blockedTaskId === id) return
      closeEditor()
      editorController = new AbortController()
      const version = generation,
        reading = ++editorReading
      set({ ...state, editorLoading: true, editorMessage: "" })
      try {
        let detail: ServerTaskDetail | undefined
        if (id !== undefined)
          detail = await api.detail(project.project_id, id, editorController.signal)
        if (detail && (detail.spec_frozen || detail.status !== "PENDING_ASSIGNMENT")) {
          if (current(version) && reading === editorReading)
            set({
              ...state,
              editorLoading: false,
              editorMessage: "Đặc tả công việc đã khóa hoặc không còn ở trạng thái Chờ phân công.",
            })
          return
        }
        const [groups, skills] = await Promise.all([
          api.allGroups(project.project_id, editorController.signal),
          api.allSkills(editorController.signal),
        ])
        if (!current(version) || reading !== editorReading || !project.permissions.edit_structure)
          return
        if (detail && !groups.some((group) => group.task_group_id === detail.task_group_id))
          throw new AuthError(409, "REFERENCE_CONFLICT")
        const draft = taskDraft(detail, groupId)
        set({
          ...state,
          groups,
          skills,
          editorLoading: false,
          editor: { kind: "task", before: detail, draft, initialDraft: draft },
        })
      } catch (error) {
        if (!current(version) || reading !== editorReading || accessError(error, id)) return
        set({
          ...state,
          editor: undefined,
          editorLoading: false,
          editorMessage: structureErrorMessage(error),
        })
      }
    },
    editGroup(name: string, description: string) {
      if (
        state.editor?.kind === "group" &&
        !state.saving &&
        !state.mustReload &&
        project.permissions.edit_structure
      )
        set({ ...state, editor: { ...state.editor, name, description }, editorMessage: "" })
    },
    editTask(patch: Partial<TaskDraft>) {
      if (
        state.editor?.kind === "task" &&
        !state.saving &&
        !state.mustReload &&
        project.permissions.edit_structure
      )
        set({
          ...state,
          editor: { ...state.editor, draft: { ...state.editor.draft, ...patch } },
          editorMessage: "",
        })
    },
    async save(query: StructureQuery) {
      const editor = state.editor
      if (
        !editor ||
        !allowed() ||
        state.denied ||
        !project.permissions.edit_structure ||
        state.saving ||
        state.mustReload ||
        session.getSnapshot().busy
      )
        return false
      const version = generation
      listReading++
      detailReading++
      editorReading++
      listController?.abort()
      detailController?.abort()
      editorController?.abort()
      mutationController = new AbortController()
      set({ ...state, saving: true, notice: "", editorMessage: "" })
      let posted = false,
        noChanges = false
      try {
        if (editor.kind === "group") {
          let description: string | null = trimSkillText(editor.description)
          if (!description) description = null
          const values = { group_name: trimSkillText(editor.name), description }
          if (
            editor.before &&
            values.group_name === editor.before.group_name &&
            values.description === editor.before.description
          ) {
            set({ ...state, saving: false, editorMessage: "Không có thay đổi để lưu." })
            return false
          }
          await session.catalogMutation((token) => {
            posted = true
            return api.saveGroup(
              project.project_id,
              values,
              editor.before,
              token,
              mutationController?.signal,
            )
          })
        } else {
          if (
            editor.before &&
            JSON.stringify(editor.draft) === JSON.stringify(taskDraft(editor.before))
          ) {
            set({ ...state, saving: false, editorMessage: "Không có thay đổi để lưu." })
            return false
          }
          const result = await session.catalogMutation((token) => {
            posted = true
            return api.saveTask(
              project,
              editor.draft,
              editor.before,
              token,
              mutationController?.signal,
            )
          })
          if (editor.before) {
            const before = taskBefore(editor.before),
              after = taskBefore(result)
            before.requirements.sort((left, right) => left.skill_id - right.skill_id)
            after.requirements.sort((left, right) => left.skill_id - right.skill_id)
            noChanges = JSON.stringify(before) === JSON.stringify(after)
          }
        }
        if (!current(version)) return false
        let message = "Đã lưu thay đổi."
        if (noChanges) message = "Không có thay đổi để lưu."
        let noticeKind: "info" | "success" = "success"
        if (noChanges) noticeKind = "info"
        set({
          ...state,
          saving: false,
          editor: undefined,
          skills: undefined,
          editorMessage: "",
          detail: undefined,
          detailMessage: "",
          message: "",
          notice: message,
          noticeKind,
        })
        await load(query)
        if (current(version)) onProjectRefresh()
        return true
      } catch (error) {
        if (!current(version)) return false
        let missingTaskId: number | undefined
        if (editor.kind === "task") missingTaskId = editor.before?.task_id
        if (accessError(error, missingTaskId)) return false
        const unknown =
          posted && (!(error instanceof AuthError) || error.status === 0 || error.status >= 500)
        let message = structureErrorMessage(error)
        if (unknown)
          message =
            "Chưa xác định kết quả lưu. Hãy tải lại dữ liệu để đối soát; không gửi lại thao tác này."
        const mustReload =
          unknown ||
          (error instanceof AuthError &&
            ["STALE_DATA", "SPEC_FROZEN", "PROJECT_NOT_EDITABLE", "REFERENCE_CONFLICT"].includes(
              error.code,
            ))
        set({ ...state, saving: false, mustReload, editorMessage: message })
        return false
      }
    },
    async reconcile(query: StructureQuery) {
      if (state.saving) return
      const editor = state.editor
      closeEditor()
      await load(query, true)
      if (state.phase === "ready" && !state.denied) set({ ...state, mustReload: false })
      if (editor?.kind === "task" && editor.before) await loadDetail(editor.before.task_id, true)
    },
  }
}
export type StructureResource = ReturnType<typeof createStructureResource>

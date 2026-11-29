import { AuthError } from "../session/auth-api.ts"
import type { AuthSession } from "../session/auth-session.ts"
import {
  skillCatalogErrorMessage,
  type SkillCatalogApi,
  type SkillCatalogEditor,
  type SkillCatalogKind,
  type SkillCatalogPage,
  type SkillCatalogQuery,
  type SkillCategory,
} from "./skill-catalog-api.ts"

type State = {
  phase: "loading" | "ready" | "error"
  page?: SkillCatalogPage
  categories: SkillCategory[]
  editor?: SkillCatalogEditor
  saving: boolean
  mustReload: boolean
  denied: boolean
  message: string
}
export function createSkillCatalogResource(
  api: SkillCatalogApi,
  session: AuthSession,
  kind: SkillCatalogKind,
) {
  let state: State = {
    phase: "loading",
    categories: [],
    saving: false,
    mustReload: false,
    denied: false,
    message: "",
  }
  let generation = 0
  let controller: AbortController | undefined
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
      current.principal?.user_id === actor &&
      !current.principal.must_change_password &&
      current.principal.system_roles.includes("DIRECTOR")
    )
  }
  function clear(message = "", denied = false) {
    generation++
    controller?.abort()
    let phase: State["phase"] = "loading"
    if (message) phase = "error"
    set({ phase, categories: [], saving: false, mustReload: false, denied, message })
  }
  function current(version: number) {
    return version === generation && allowed()
  }
  function failure(error: unknown, posted: boolean) {
    const denied = error instanceof AuthError && (error.status === 401 || error.status === 403)
    if (denied) {
      // Quyền từ lần đọc trước không được giữ màn/nháp trong lúc me lỗi hoặc còn đang chờ.
      clear(skillCatalogErrorMessage(error), true)
      void session.check()
      return
    }
    const uncertain =
      posted && (!(error instanceof AuthError) || error.status === 0 || error.status >= 500)
    const stale =
      error instanceof AuthError && (error.status === 404 || error.code === "STALE_DATA")
    let phase: State["phase"] = "error"
    if (state.page) phase = "ready"
    set({
      ...state,
      phase,
      saving: false,
      mustReload: uncertain || stale,
      message: skillCatalogErrorMessage(error, uncertain),
    })
  }
  async function allCategories(signal: AbortSignal) {
    const result: SkillCategory[] = []
    const ids = new Set<number>()
    let total: number | undefined
    let page = 1
    while (!signal.aborted) {
      const value = await api.list("categories", { q: "", page, pageSize: 100 }, signal)
      if (signal.aborted) return []
      if (total === undefined) total = value.total
      const expected = Math.min(100, total - result.length)
      // Các trang không chung snapshot; danh sách đổi giữa lượt tải phải được tải lại thay vì thiếu lựa chọn.
      if (
        value.total !== total ||
        value.items.length !== expected ||
        value.items.some((entry) => ids.has(entry.id))
      )
        throw new AuthError(0, "INVALID_RESPONSE")
      value.items.forEach((entry) => ids.add(entry.id))
      result.push(...value.items)
      if (result.length >= total) return result
      page++
    }
    return []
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
    open(editor: SkillCatalogEditor) {
      if (
        allowed() &&
        state.phase === "ready" &&
        !state.saving &&
        !state.mustReload &&
        !state.denied &&
        !session.getSnapshot().busy
      )
        set({ ...state, editor, message: "" })
    },
    close() {
      if (!state.saving) set({ ...state, editor: undefined, message: "" })
    },
    async load(query: SkillCatalogQuery, message = "") {
      if (state.saving) return
      clear()
      if (!allowed()) {
        clear("Bạn không có quyền quản lý danh mục kỹ năng.", true)
        return
      }
      const version = generation
      controller = new AbortController()
      const signal = controller.signal
      try {
        let categories: SkillCategory[] = []
        if (kind === "skills") categories = await allCategories(signal)
        if (!current(version) || signal.aborted) return
        const page = await api.list(kind, query, signal)
        if (current(version))
          set({
            phase: "ready",
            page,
            categories,
            saving: false,
            mustReload: false,
            denied: false,
            message,
          })
      } catch (error) {
        if (current(version)) failure(error, false)
      }
    },
    async save(name: string, categoryId?: number) {
      if (
        !allowed() ||
        state.denied ||
        state.saving ||
        state.mustReload ||
        !state.editor ||
        session.getSnapshot().busy
      )
        return false
      const version = generation
      const editor = state.editor
      set({ ...state, saving: true, message: "" })
      let posted = false
      try {
        const item = await session.catalogMutation((token) => {
          posted = true
          return api.save(kind, editor, name, categoryId, token, controller?.signal)
        })
        if (!current(version)) return false
        let message = "Đã lưu danh mục."
        if (editor.action === "delete") message = "Đã xóa mục khỏi danh mục."
        if (editor.action === "update" && item && item.name === editor.entry.name) {
          let sameCategory = true
          if ("category" in item && "category" in editor.entry)
            sameCategory = item.category.id === editor.entry.category.id
          if (sameCategory) message = "Không có thay đổi; danh mục được giữ nguyên."
        }
        set({ ...state, editor: undefined, saving: false, message })
        return true
      } catch (error) {
        if (current(version)) failure(error, posted)
        return false
      }
    },
  }
}

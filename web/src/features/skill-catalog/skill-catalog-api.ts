import { AuthError } from "../session/auth-api.ts"
import { trimCatalogName, validCatalogName } from "../organization/catalog-api.ts"

export type SkillCatalogKind = "categories" | "skills"
export type SkillCategory = { id: number; name: string }
export type ServerSkill = SkillCategory & { category: SkillCategory }
export type SkillCatalogItem = SkillCategory | ServerSkill
export type SkillCatalogQuery = { q: string; page: number; pageSize: number; categoryId?: number }
export type SkillCatalogPage = {
  items: SkillCatalogItem[]
  page: number
  page_size: number
  total: number
}
export type SkillCatalogEditor =
  { action: "create" } | { action: "update" | "delete"; entry: SkillCatalogItem }
export const skillCatalogLabels = { categories: "Nhóm kỹ năng", skills: "Kỹ năng" }
export { trimCatalogName, validCatalogName }

function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: Record<string, unknown>, keys: string[]) {
  return Object.keys(value).length === keys.length && keys.every((key) => key in value)
}
export function skillCatalogId(value: unknown): value is number {
  return Number.isSafeInteger(value) && (value as number) > 0 && (value as number) <= 2147483647
}
function category(value: unknown): SkillCategory {
  if (
    !object(value) ||
    !exact(value, ["id", "name"]) ||
    !skillCatalogId(value.id) ||
    typeof value.name !== "string" ||
    !validCatalogName(value.name)
  )
    throw new AuthError(0, "INVALID_RESPONSE")
  return { id: value.id, name: value.name }
}
function item(value: unknown, kind: SkillCatalogKind): SkillCatalogItem {
  if (kind === "categories") return category(value)
  if (
    !object(value) ||
    !exact(value, ["id", "name", "category"]) ||
    !skillCatalogId(value.id) ||
    typeof value.name !== "string" ||
    !validCatalogName(value.name)
  )
    throw new AuthError(0, "INVALID_RESPONSE")
  return { id: value.id, name: value.name, category: category(value.category) }
}
export function createSkillCatalogApi(fetcher: typeof fetch = fetch) {
  async function request(
    kind: SkillCatalogKind,
    suffix: string,
    init: RequestInit,
    status: number,
  ) {
    let path = "/api/skill-categories"
    if (kind === "skills") path = "/api/skills"
    let signal = AbortSignal.timeout(15000)
    if (init.signal) signal = AbortSignal.any([signal, init.signal])
    let response: Response
    try {
      response = await fetcher(path + suffix, {
        ...init,
        signal,
        credentials: "same-origin",
        cache: "no-store",
        redirect: "error",
        headers: { Accept: "application/json", ...init.headers },
      })
    } catch {
      throw new AuthError(0, "NETWORK_ERROR")
    }
    if (!response.ok) {
      let code = "HTTP_ERROR"
      try {
        const body: unknown = await response.json()
        if (object(body) && typeof body.code === "string") code = body.code
      } catch {
        /* Lỗi proxy có thể không có body JSON. */
      }
      throw new AuthError(response.status, code)
    }
    if (response.status !== status) throw new AuthError(0, "INVALID_RESPONSE")
    return response
  }
  async function json(response: Response): Promise<unknown> {
    try {
      if (!response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json"))
        throw new Error()
      return await response.json()
    } catch {
      throw new AuthError(0, "INVALID_RESPONSE")
    }
  }
  return {
    async list(
      kind: SkillCatalogKind,
      query: SkillCatalogQuery,
      signal?: AbortSignal,
    ): Promise<SkillCatalogPage> {
      const q = trimCatalogName(query.q)
      if (
        !skillCatalogId(query.page) ||
        !skillCatalogId(query.pageSize) ||
        query.pageSize > 100 ||
        [...q].length > 100 ||
        q.includes("\0") ||
        /[\uD800-\uDFFF]/u.test(q) ||
        (query.categoryId !== undefined && (kind !== "skills" || !skillCatalogId(query.categoryId)))
      )
        throw new AuthError(400, "VALIDATION_ERROR")
      const params = new URLSearchParams({
        q,
        page: String(query.page),
        page_size: String(query.pageSize),
      })
      if (query.categoryId !== undefined) params.set("category_id", String(query.categoryId))
      const value = await json(await request(kind, `?${params}`, { signal }, 200))
      if (
        !object(value) ||
        !exact(value, ["items", "page", "page_size", "total"]) ||
        !Array.isArray(value.items) ||
        value.page !== query.page ||
        value.page_size !== query.pageSize ||
        !Number.isSafeInteger(value.total) ||
        (value.total as number) < 0 ||
        value.items.length > query.pageSize ||
        value.items.length > (value.total as number)
      )
        throw new AuthError(0, "INVALID_RESPONSE")
      const items = value.items.map((value) => item(value, kind))
      const remaining = Math.max(0, (value.total as number) - (query.page - 1) * query.pageSize)
      if (items.length !== Math.min(query.pageSize, remaining))
        throw new AuthError(0, "INVALID_RESPONSE")
      if (new Set(items.map((entry) => entry.id)).size !== items.length)
        throw new AuthError(0, "INVALID_RESPONSE")
      return { items, page: query.page, page_size: query.pageSize, total: value.total as number }
    },
    async save(
      kind: SkillCatalogKind,
      editor: SkillCatalogEditor,
      name: string,
      categoryId: number | undefined,
      token: string,
      signal?: AbortSignal,
    ): Promise<SkillCatalogItem | undefined> {
      let method = "POST",
        suffix = "",
        status = 201
      const body: Record<string, unknown> = {}
      if (editor.action !== "delete") {
        if (!validCatalogName(name) || (kind === "skills" && !skillCatalogId(categoryId)))
          throw new AuthError(400, "VALIDATION_ERROR")
        body.name = trimCatalogName(name)
        if (kind === "skills") body.category_id = categoryId
      }
      if (editor.action !== "create") {
        if (!skillCatalogId(editor.entry.id)) throw new AuthError(400, "VALIDATION_ERROR")
        suffix = `/${editor.entry.id}`
        method = "PATCH"
        status = 200
        const before: Record<string, unknown> = { name: editor.entry.name }
        if (kind === "skills") {
          if (!("category" in editor.entry)) throw new AuthError(400, "VALIDATION_ERROR")
          before.category_id = editor.entry.category.id
        }
        body.expected_before = before
        if (editor.action === "delete") {
          method = "DELETE"
          status = 204
        }
      }
      const response = await request(
        kind,
        suffix,
        {
          method,
          signal,
          headers: { "Content-Type": "application/json", "X-CSRF-Token": token },
          body: JSON.stringify(body),
        },
        status,
      )
      if (editor.action === "delete") {
        if ((await response.text()) !== "") throw new AuthError(0, "INVALID_RESPONSE")
        return
      }
      const result = item(await json(response), kind)
      if (editor.action === "update" && result.id !== editor.entry.id)
        throw new AuthError(0, "INVALID_RESPONSE")
      return result
    },
  }
}
export type SkillCatalogApi = ReturnType<typeof createSkillCatalogApi>
export function skillCatalogErrorMessage(error: unknown, uncertain = false) {
  if (uncertain)
    return "Chưa xác định kết quả lưu. Hãy tải lại danh sách để đối soát trước khi thao tác tiếp; yêu cầu không được tự gửi lại."
  if (!(error instanceof AuthError)) return "Chưa kết nối được với hệ thống. Hãy tải lại dữ liệu."
  if (error.code === "DUPLICATE_NAME") return "Tên đã tồn tại trong danh mục. Hãy chọn tên khác."
  if (error.code === "STALE_DATA")
    return "Mục này đã thay đổi. Hãy tải lại danh sách để lấy dữ liệu hiện hành."
  if (error.code === "CATALOG_IN_USE")
    return "Mục còn được nhóm, kỹ năng, năng lực hoặc đề nghị tham chiếu nên không thể xóa."
  if (error.status === 401) return "Phiên đã hết hiệu lực. Vui lòng đăng nhập lại."
  if (error.status === 403)
    return "Quyền hoặc phiên đã thay đổi. Dữ liệu quản trị đã được đóng; hãy kiểm tra lại phiên."
  if (error.status === 404) return "Mục không còn tồn tại. Hãy tải lại danh sách."
  if (error.status === 400) return "Kiểm tra tên từ 1 đến 100 ký tự và nhóm kỹ năng bắt buộc."
  if (error.status >= 500 || error.status === 0)
    return "Dịch vụ tạm thời chưa sẵn sàng. Hãy thử tải lại sau."
  return "Chưa tải được dữ liệu hợp lệ. Hãy tải lại để kiểm tra."
}

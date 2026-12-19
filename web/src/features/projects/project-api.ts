import { AuthError } from "../session/auth-api.ts"
import { trimCatalogName } from "../organization/catalog-api.ts"
export { trimCatalogName as trimProjectText } from "../organization/catalog-api.ts"

export const projectStatuses = [
  "PLANNING",
  "IN_PROGRESS",
  "COMPLETED",
  "CLOSED",
  "CANCELLED",
] as const
export const projectPriorities = ["LOW", "MEDIUM", "HIGH", "URGENT"] as const
export type ProjectStatus = (typeof projectStatuses)[number]
export type ProjectPriority = (typeof projectPriorities)[number]
export type ProjectQuery = { q: string; status?: ProjectStatus; page: number; pageSize: number }
export type ProjectEmployee = { employee_id: number; employee_code: string; fullname: string }
export type ProjectCandidate = ProjectEmployee & {
  position_name: string | null
  department_name: string | null
  job_level_name: string | null
}
export type ProjectPermissions = {
  appoint_technical_lead: boolean
  read_structure: boolean
  edit_structure: boolean
}
export type ProjectSummary = {
  project_id: number
  project_code: string
  project_name: string
  start_date: string
  planned_end_date: string
  priority: ProjectPriority
  status: ProjectStatus
  pm: ProjectEmployee
  technical_lead: ProjectEmployee | null
  progress: { done_or_closed: number; total_effective: number; percent: number | null }
  permissions: ProjectPermissions
}
export type ProjectInfo = ProjectSummary & {
  description: string | null
  note: string | null
  original_start_date: string
  original_end_date: string
}
export type ProjectPage = {
  items: ProjectSummary[]
  total: number
  page: number
  page_size: number
  can_create_project: boolean
}
export type ProjectCreate = {
  project_code: string
  project_name: string
  pm_employee_id: number
  start_date: string
  planned_end_date: string
  priority: ProjectPriority
  description: string | null
  note: string | null
}
export type ProjectStartResult = {
  project_id: number
  status: "IN_PROGRESS"
  started_at: string
}
export type ProjectDraft = Omit<ProjectCreate, "pm_employee_id" | "description" | "note"> & {
  pm_employee_id: string
  description: string
  note: string
}
export const projectStatusLabels: Record<ProjectStatus, string> = {
  PLANNING: "Lập kế hoạch",
  IN_PROGRESS: "Đang thực hiện",
  COMPLETED: "Đã hoàn thành",
  CLOSED: "Đã đóng",
  CANCELLED: "Đã hủy",
}
export const projectPriorityLabels: Record<ProjectPriority, string> = {
  LOW: "Thấp",
  MEDIUM: "Trung bình",
  HIGH: "Cao",
  URGENT: "Khẩn cấp",
}
export function projectId(value: unknown): value is number {
  return Number.isSafeInteger(value) && (value as number) > 0 && (value as number) <= 2147483647
}
export function validProjectText(value: unknown): value is string {
  return typeof value === "string" && !value.includes("\0") && !/[\uD800-\uDFFF]/u.test(value)
}
export function validProjectDate(value: unknown): value is string {
  if (typeof value !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(value) || value.startsWith("0000"))
    return false
  const date = new Date(`${value}T00:00:00Z`)
  return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === value
}
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: Record<string, unknown>, keys: string[]) {
  return Object.keys(value).length === keys.length && keys.every((key) => key in value)
}
function employee(value: unknown): ProjectEmployee {
  if (
    !object(value) ||
    !exact(value, ["employee_id", "employee_code", "fullname"]) ||
    !projectId(value.employee_id) ||
    !validProjectText(value.employee_code) ||
    !value.employee_code ||
    !validProjectText(value.fullname) ||
    !value.fullname
  )
    throw new AuthError(0, "INVALID_RESPONSE")
  return {
    employee_id: value.employee_id,
    employee_code: value.employee_code,
    fullname: value.fullname,
  }
}
function nullableText(value: unknown): value is string | null {
  return value === null || validProjectText(value)
}
const summaryKeys = [
  "project_id",
  "project_code",
  "project_name",
  "start_date",
  "planned_end_date",
  "priority",
  "status",
  "pm",
  "technical_lead",
  "progress",
  "permissions",
]
function project(value: unknown, detail: boolean): ProjectSummary | ProjectInfo {
  const keys = [...summaryKeys]
  if (detail) keys.push("description", "note", "original_start_date", "original_end_date")
  if (
    !object(value) ||
    !exact(value, keys) ||
    !projectId(value.project_id) ||
    !validProjectText(value.project_code) ||
    !value.project_code ||
    !validProjectText(value.project_name) ||
    !value.project_name ||
    !validProjectDate(value.start_date) ||
    !validProjectDate(value.planned_end_date) ||
    value.start_date > value.planned_end_date ||
    !projectPriorities.includes(value.priority as ProjectPriority) ||
    !projectStatuses.includes(value.status as ProjectStatus)
  )
    throw new AuthError(0, "INVALID_RESPONSE")
  const progress = value.progress,
    permissions = value.permissions
  if (
    !object(progress) ||
    !exact(progress, ["done_or_closed", "total_effective", "percent"]) ||
    !Number.isSafeInteger(progress.done_or_closed) ||
    (progress.done_or_closed as number) < 0 ||
    !Number.isSafeInteger(progress.total_effective) ||
    (progress.total_effective as number) < (progress.done_or_closed as number) ||
    !object(permissions) ||
    !exact(permissions, ["appoint_technical_lead", "read_structure", "edit_structure"]) ||
    Object.values(permissions).some((entry) => typeof entry !== "boolean")
  )
    throw new AuthError(0, "INVALID_RESPONSE")
  let percent: number | null = null
  if ((progress.total_effective as number) > 0)
    percent = Math.floor(
      (100 * (progress.done_or_closed as number)) / (progress.total_effective as number),
    )
  if (progress.percent !== percent) throw new AuthError(0, "INVALID_RESPONSE")
  const result: ProjectSummary = {
    project_id: value.project_id,
    project_code: value.project_code,
    project_name: value.project_name,
    start_date: value.start_date,
    planned_end_date: value.planned_end_date,
    priority: value.priority as ProjectPriority,
    status: value.status as ProjectStatus,
    pm: employee(value.pm),
    technical_lead: null,
    progress: {
      done_or_closed: progress.done_or_closed as number,
      total_effective: progress.total_effective as number,
      percent,
    },
    permissions: permissions as ProjectPermissions,
  }
  if (value.technical_lead !== null) result.technical_lead = employee(value.technical_lead)
  if (!detail) return result
  if (
    !nullableText(value.description) ||
    !nullableText(value.note) ||
    !validProjectDate(value.original_start_date) ||
    !validProjectDate(value.original_end_date)
  )
    throw new AuthError(0, "INVALID_RESPONSE")
  return {
    ...result,
    description: value.description,
    note: value.note,
    original_start_date: value.original_start_date,
    original_end_date: value.original_end_date,
  }
}
export function projectCreateErrors(draft: ProjectDraft) {
  const errors: Record<string, string> = {}
  const code = trimCatalogName(draft.project_code),
    name = trimCatalogName(draft.project_name)
  if (!validProjectText(code) || !code || [...code].length > 30)
    errors.project_code = "Mã dự án cần 1–30 ký tự hợp lệ."
  if (!validProjectText(name) || !name || [...name].length > 150)
    errors.project_name = "Tên dự án cần 1–150 ký tự hợp lệ."
  if (!/^[1-9]\d*$/.test(draft.pm_employee_id) || !projectId(Number(draft.pm_employee_id)))
    errors.pm_employee_id = "Chọn quản lý dự án."
  if (!validProjectDate(draft.start_date)) errors.start_date = "Nhập ngày bắt đầu hợp lệ."
  if (
    !validProjectDate(draft.planned_end_date) ||
    (validProjectDate(draft.start_date) && draft.start_date > draft.planned_end_date)
  )
    errors.planned_end_date = "Ngày kết thúc phải hợp lệ và không trước ngày bắt đầu."
  if (!projectPriorities.includes(draft.priority)) errors.priority = "Chọn mức ưu tiên."
  for (const key of ["description", "note"] as const) {
    const text = trimCatalogName(draft[key])
    if (!validProjectText(text) || [...text].length > 5000)
      errors[key] = "Nội dung tối đa 5000 ký tự hợp lệ."
  }
  return errors
}
export function projectCreatePayload(draft: ProjectDraft): ProjectCreate {
  if (Object.keys(projectCreateErrors(draft)).length) throw new AuthError(400, "VALIDATION_ERROR")
  let description: string | null = trimCatalogName(draft.description),
    note: string | null = trimCatalogName(draft.note)
  if (!description) description = null
  if (!note) note = null
  return {
    project_code: trimCatalogName(draft.project_code),
    project_name: trimCatalogName(draft.project_name),
    pm_employee_id: Number(draft.pm_employee_id),
    start_date: draft.start_date,
    planned_end_date: draft.planned_end_date,
    priority: draft.priority,
    description,
    note,
  }
}
export function createProjectApi(fetcher: typeof fetch = fetch) {
  async function request(path: string, init: RequestInit, status: number): Promise<unknown> {
    let signal = AbortSignal.timeout(15000)
    if (init.signal) signal = AbortSignal.any([signal, init.signal])
    let response: Response
    try {
      response = await fetcher(path, {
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
        /* Lỗi proxy có thể không có JSON. */
      }
      throw new AuthError(response.status, code)
    }
    if (
      response.status !== status ||
      !response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json")
    )
      throw new AuthError(0, "INVALID_RESPONSE")
    try {
      return await response.json()
    } catch {
      throw new AuthError(0, "INVALID_RESPONSE")
    }
  }
  function params(query: ProjectQuery) {
    const q = trimCatalogName(query.q)
    if (
      !projectId(query.page) ||
      !projectId(query.pageSize) ||
      query.pageSize > 100 ||
      !validProjectText(q) ||
      [...q].length > 150 ||
      (query.status !== undefined && !projectStatuses.includes(query.status))
    )
      throw new AuthError(400, "VALIDATION_ERROR")
    const result = new URLSearchParams({
      q,
      page: String(query.page),
      page_size: String(query.pageSize),
    })
    if (query.status !== undefined) result.set("status", query.status)
    return result
  }
  return {
    async list(query: ProjectQuery, signal?: AbortSignal): Promise<ProjectPage> {
      const value = await request(`/api/projects?${params(query)}`, { signal }, 200)
      if (
        !object(value) ||
        !exact(value, ["items", "total", "page", "page_size", "can_create_project"]) ||
        !Array.isArray(value.items) ||
        !Number.isSafeInteger(value.total) ||
        (value.total as number) < 0 ||
        value.page !== query.page ||
        value.page_size !== query.pageSize ||
        typeof value.can_create_project !== "boolean" ||
        value.items.length !==
          Math.min(
            query.pageSize,
            Math.max(0, (value.total as number) - (query.page - 1) * query.pageSize),
          )
      )
        throw new AuthError(0, "INVALID_RESPONSE")
      const items = value.items.map((entry) => project(entry, false) as ProjectSummary)
      if (new Set(items.map((entry) => entry.project_id)).size !== items.length)
        throw new AuthError(0, "INVALID_RESPONSE")
      return {
        items,
        total: value.total as number,
        page: query.page,
        page_size: query.pageSize,
        can_create_project: value.can_create_project,
      }
    },
    async detail(id: number, signal?: AbortSignal): Promise<ProjectInfo> {
      if (!projectId(id)) throw new AuthError(400, "VALIDATION_ERROR")
      const result = project(
        await request(`/api/projects/${id}`, { signal }, 200),
        true,
      ) as ProjectInfo
      if (result.project_id !== id) throw new AuthError(0, "INVALID_RESPONSE")
      return result
    },
    async start(id: number, csrf: string, signal?: AbortSignal): Promise<ProjectStartResult> {
      if (!projectId(id)) throw new AuthError(400, "VALIDATION_ERROR")
      const value = await request(
        `/api/projects/${id}/start`,
        {
          method: "POST",
          signal,
          headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
          body: JSON.stringify({ expected_status: "PLANNING" }),
        },
        200,
      )
      if (
        !object(value) ||
        !exact(value, ["project_id", "status", "started_at"]) ||
        value.project_id !== id ||
        value.status !== "IN_PROGRESS" ||
        typeof value.started_at !== "string" ||
        !validProjectDate(value.started_at.slice(0, 10)) ||
        !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$/.test(
          value.started_at,
        ) ||
        !Number.isFinite(Date.parse(value.started_at))
      )
        throw new AuthError(0, "INVALID_RESPONSE")
      return { project_id: id, status: "IN_PROGRESS", started_at: value.started_at }
    },
    async candidates(projectIdValue?: number, signal?: AbortSignal): Promise<ProjectCandidate[]> {
      let path = "/api/project-manager-candidates"
      if (projectIdValue !== undefined) {
        if (!projectId(projectIdValue)) throw new AuthError(400, "VALIDATION_ERROR")
        path = `/api/projects/${projectIdValue}/technical-lead-candidates`
      }
      const items: ProjectCandidate[] = []
      let page = 1
      let total: number
      do {
        const value = await request(
          `${path}?${params({ q: "", page, pageSize: 100 })}`,
          { signal },
          200,
        )
        if (
          !object(value) ||
          !exact(value, ["items", "total", "page", "page_size"]) ||
          !Array.isArray(value.items) ||
          !Number.isSafeInteger(value.total) ||
          (value.total as number) < 0 ||
          value.page !== page ||
          value.page_size !== 100 ||
          value.items.length !==
            Math.min(100, Math.max(0, (value.total as number) - (page - 1) * 100))
        )
          throw new AuthError(0, "INVALID_RESPONSE")
        total = value.total as number
        for (const row of value.items) {
          if (
            !object(row) ||
            !exact(row, [
              "employee_id",
              "employee_code",
              "fullname",
              "position_name",
              "department_name",
              "job_level_name",
            ]) ||
            !nullableText(row.position_name) ||
            !nullableText(row.department_name) ||
            !nullableText(row.job_level_name)
          )
            throw new AuthError(0, "INVALID_RESPONSE")
          const label = employee({
            employee_id: row.employee_id,
            employee_code: row.employee_code,
            fullname: row.fullname,
          })
          items.push({
            ...label,
            position_name: row.position_name,
            department_name: row.department_name,
            job_level_name: row.job_level_name,
          })
        }
        page++
      } while ((page - 1) * 100 < total)
      if (new Set(items.map((entry) => entry.employee_id)).size !== items.length)
        throw new AuthError(0, "INVALID_RESPONSE")
      return items
    },
    async create(input: ProjectCreate, csrf: string, signal?: AbortSignal): Promise<ProjectInfo> {
      const body = JSON.stringify(input)
      if (new TextEncoder().encode(body).byteLength > 65536)
        throw new AuthError(413, "PAYLOAD_TOO_LARGE")
      return project(
        await request(
          "/api/projects",
          {
            method: "POST",
            signal,
            headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
            body,
          },
          201,
        ),
        true,
      ) as ProjectInfo
    },
    async appoint(
      id: number,
      before: number | null,
      candidateId: number,
      csrf: string,
      signal?: AbortSignal,
    ): Promise<ProjectInfo> {
      if (!projectId(id) || !projectId(candidateId) || (before !== null && !projectId(before)))
        throw new AuthError(400, "VALIDATION_ERROR")
      const body = JSON.stringify({
        expected_before_values: { technical_lead_employee_id: before },
        changes: { technical_lead_employee_id: candidateId },
      })
      const result = project(
        await request(
          `/api/projects/${id}`,
          {
            method: "PATCH",
            signal,
            headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
            body,
          },
          200,
        ),
        true,
      ) as ProjectInfo
      if (result.project_id !== id) throw new AuthError(0, "INVALID_RESPONSE")
      return result
    },
  }
}
export type ProjectApi = ReturnType<typeof createProjectApi>
export function projectErrorMessage(error: unknown) {
  if (!(error instanceof AuthError)) return "Không thể kết nối hệ thống. Hãy tải lại để kiểm tra."
  if (error.code === "STALE_DATA")
    return "Dữ liệu đã thay đổi. Hãy tải lại để đối soát trước khi chỉnh sửa."
  if (error.code === "PROJECT_CODE_CONFLICT") return "Mã dự án đã tồn tại. Hãy chọn mã khác."
  if (error.code === "TARGET_INELIGIBLE")
    return "Người được chọn không còn đủ điều kiện. Hãy tải lại danh sách ứng viên."
  if (error.code === "RESPONSIBILITY_CONFLICT")
    return "Người được chọn còn công việc hoặc lịch sử phân công trong dự án, chưa thể chỉ định PTCM."
  if (error.code === "PROJECT_NOT_EDITABLE")
    return "Trạng thái dự án không cho phép thay đổi người phụ trách."
  if (error.code === "REQUEST_BUSY")
    return "Phiên đang được kiểm tra. Vui lòng chờ rồi thực hiện lại."
  if (error.status === 401) return "Phiên không còn hiệu lực. Vui lòng đăng nhập lại."
  if (error.code === "PASSWORD_CHANGE_REQUIRED") return "Bạn cần đổi mật khẩu trước khi tiếp tục."
  if (error.status === 403) return "Bạn không còn quyền thực hiện thao tác này."
  if (error.status === 404) return "Không tìm thấy dự án hoặc bạn không còn quyền xem."
  if (error.status === 400) return "Thông tin chưa hợp lệ. Hãy kiểm tra các trường đã nhập."
  if (error.status === 413) return "Nội dung vượt giới hạn 64 KiB. Hãy rút gọn trước khi gửi."
  return "Hệ thống tạm thời không thể xử lý. Hãy tải lại để kiểm tra."
}

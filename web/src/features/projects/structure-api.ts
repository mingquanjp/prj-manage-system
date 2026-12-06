import { AuthError } from "../session/auth-api.ts"
import {
  skillId,
  skillLevels,
  trimSkillText,
  validSkillText,
  type SkillLevel,
} from "../skills/skill-requests-api.ts"
import { createSkillCatalogApi, type ServerSkill } from "../skill-catalog/skill-catalog-api.ts"

export type StructureProject = {
  project_id: number
  start_date: string
  planned_end_date: string
  status: string
  permissions: { read_structure: boolean; edit_structure: boolean; appoint_technical_lead: boolean }
}
export type ServerTaskGroup = {
  task_group_id: number
  project_id: number
  group_name: string
  description: string | null
}
export type RequirementInput = {
  skill_id: number
  required_level: SkillLevel
  weight: number
  is_mandatory: boolean
}
export type ServerRequirement = RequirementInput & {
  task_req_id: number
  skill_name: string
  category_id: number
  category_name: string
}
export type TaskSpec = {
  task_group_id: number
  task_code: string
  task_name: string
  description: string
  acceptance_criteria: string
  estimate_hours: string
  priority: string
  requirements: RequirementInput[]
}
export type TaskDraft = TaskSpec & { planned_start_date: string; planned_end_date: string }
export type ServerTaskSummary = {
  task_id: number
  project_id: number
  task_group_id: number
  group_name: string
  task_code: string
  task_name: string
  estimate_hours: string
  priority: string
  status: string
  planned_start_date: string | null
  planned_end_date: string | null
  spec_frozen: boolean
}
export type ServerTaskDetail = ServerTaskSummary & {
  description: string
  acceptance_criteria: string
  original_start_date: string | null
  original_end_date: string | null
  first_assigned_at: string | null
  requirements: ServerRequirement[]
}
export type StructureQuery = { q: string; page: number; pageSize: number; groupId?: number }
export type StructurePage<T> = { items: T[]; total: number; page: number; page_size: number }
export const taskPriorities = { LOW: "Thấp", MEDIUM: "Trung bình", HIGH: "Cao", URGENT: "Khẩn cấp" }
export const taskStatuses = {
  PENDING_ASSIGNMENT: "Chờ phân công",
  ASSIGNED: "Đã phân công",
  IN_PROGRESS: "Đang thực hiện",
  PAUSED: "Tạm dừng",
  PENDING_REVIEW: "Chờ nghiệm thu",
  DONE: "Đã hoàn thành",
  CLOSED: "Đã đóng",
  CANCELLED: "Đã hủy",
}
const estimateInput = /^(?!0(?:\.0{1,2})?$)(?:0|[1-9][0-9]{0,7})(?:\.[0-9]{1,2})?$/
const estimateValue = /^(?!0\.00$)(?:0|[1-9][0-9]{0,7})\.[0-9]{2}$/
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: Record<string, unknown>, keys: string[]) {
  return Object.keys(value).length === keys.length && keys.every((key) => key in value)
}
function invalid(): never {
  throw new AuthError(0, "INVALID_RESPONSE")
}
function text(value: unknown): value is string {
  return validSkillText(value)
}
function nullableText(value: unknown): value is string | null {
  return value === null || text(value)
}
export function validTaskDate(value: string) {
  if (!/^[0-9]{4}-[0-9]{2}-[0-9]{2}$/.test(value) || value.startsWith("0000")) return false
  const date = new Date(`${value}T00:00:00.000Z`)
  return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === value
}
function nullableDate(value: unknown): value is string | null {
  return value === null || (typeof value === "string" && validTaskDate(value))
}
function parseGroup(value: unknown, projectId: number): ServerTaskGroup {
  if (
    !object(value) ||
    !exact(value, ["task_group_id", "project_id", "group_name", "description"]) ||
    !skillId(value.task_group_id) ||
    value.project_id !== projectId ||
    !text(value.group_name) ||
    !nullableText(value.description)
  )
    invalid()
  return {
    task_group_id: value.task_group_id,
    project_id: projectId,
    group_name: value.group_name,
    description: value.description,
  }
}
function parseRequirement(value: unknown): ServerRequirement {
  if (
    !object(value) ||
    !exact(value, [
      "task_req_id",
      "skill_id",
      "skill_name",
      "category_id",
      "category_name",
      "required_level",
      "weight",
      "is_mandatory",
    ]) ||
    !skillId(value.task_req_id) ||
    !skillId(value.skill_id) ||
    !skillId(value.category_id) ||
    !text(value.skill_name) ||
    !text(value.category_name) ||
    typeof value.required_level !== "string" ||
    !Object.hasOwn(skillLevels, value.required_level) ||
    !Number.isInteger(value.weight) ||
    (value.weight as number) < 1 ||
    (value.weight as number) > 5 ||
    typeof value.is_mandatory !== "boolean"
  )
    invalid()
  return {
    task_req_id: value.task_req_id,
    skill_id: value.skill_id,
    skill_name: value.skill_name,
    category_id: value.category_id,
    category_name: value.category_name,
    required_level: value.required_level as SkillLevel,
    weight: value.weight as number,
    is_mandatory: value.is_mandatory,
  }
}
const summaryKeys = [
  "task_id",
  "project_id",
  "task_group_id",
  "group_name",
  "task_code",
  "task_name",
  "estimate_hours",
  "priority",
  "status",
  "planned_start_date",
  "planned_end_date",
  "spec_frozen",
]
function parseTask(value: unknown, projectId: number, detail: false): ServerTaskSummary
function parseTask(value: unknown, projectId: number, detail: true): ServerTaskDetail
function parseTask(
  value: unknown,
  projectId: number,
  detail: boolean,
): ServerTaskSummary | ServerTaskDetail {
  let keys = summaryKeys
  if (detail)
    keys = [
      ...summaryKeys,
      "description",
      "acceptance_criteria",
      "original_start_date",
      "original_end_date",
      "first_assigned_at",
      "requirements",
    ]
  if (
    !object(value) ||
    !exact(value, keys) ||
    !skillId(value.task_id) ||
    value.project_id !== projectId ||
    !skillId(value.task_group_id) ||
    !text(value.group_name) ||
    !text(value.task_code) ||
    !text(value.task_name) ||
    typeof value.estimate_hours !== "string" ||
    !estimateValue.test(value.estimate_hours) ||
    typeof value.priority !== "string" ||
    !Object.hasOwn(taskPriorities, value.priority) ||
    typeof value.status !== "string" ||
    !Object.hasOwn(taskStatuses, value.status) ||
    !nullableDate(value.planned_start_date) ||
    !nullableDate(value.planned_end_date) ||
    typeof value.spec_frozen !== "boolean"
  )
    invalid()
  const result: ServerTaskSummary = {
    task_id: value.task_id,
    project_id: projectId,
    task_group_id: value.task_group_id,
    group_name: value.group_name,
    task_code: value.task_code,
    task_name: value.task_name,
    estimate_hours: value.estimate_hours,
    priority: value.priority,
    status: value.status,
    planned_start_date: value.planned_start_date,
    planned_end_date: value.planned_end_date,
    spec_frozen: value.spec_frozen,
  }
  if (!detail) return result
  if (
    !text(value.description) ||
    !text(value.acceptance_criteria) ||
    !nullableDate(value.original_start_date) ||
    !nullableDate(value.original_end_date) ||
    !nullableText(value.first_assigned_at) ||
    !Array.isArray(value.requirements) ||
    value.requirements.length < 1
  )
    invalid()
  const requirements = value.requirements.map(parseRequirement)
  if (new Set(requirements.map((row) => row.skill_id)).size !== requirements.length) invalid()
  return {
    ...result,
    description: value.description,
    acceptance_criteria: value.acceptance_criteria,
    original_start_date: value.original_start_date,
    original_end_date: value.original_end_date,
    first_assigned_at: value.first_assigned_at,
    requirements,
  }
}
function page<T>(
  value: unknown,
  query: StructureQuery,
  parse: (value: unknown) => T,
): StructurePage<T> {
  if (
    !object(value) ||
    !exact(value, ["items", "total", "page", "page_size"]) ||
    !Array.isArray(value.items) ||
    !Number.isSafeInteger(value.total) ||
    (value.total as number) < 0 ||
    value.page !== query.page ||
    value.page_size !== query.pageSize
  )
    invalid()
  const total = value.total as number
  const expected = Math.min(query.pageSize, Math.max(0, total - (query.page - 1) * query.pageSize))
  if (value.items.length !== expected) invalid()
  return { items: value.items.map(parse), total, page: query.page, page_size: query.pageSize }
}
function queryString(query: StructureQuery) {
  const q = trimSkillText(query.q)
  if (
    !skillId(query.page) ||
    !skillId(query.pageSize) ||
    query.pageSize > 100 ||
    !validSkillText(q) ||
    [...q].length > 150 ||
    (query.groupId !== undefined && !skillId(query.groupId))
  )
    throw new AuthError(400, "VALIDATION_ERROR")
  const params = new URLSearchParams({
    q,
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  if (query.groupId !== undefined) params.set("group_id", String(query.groupId))
  return params
}
export function taskBefore(detail: ServerTaskDetail): TaskSpec {
  return {
    task_group_id: detail.task_group_id,
    task_code: detail.task_code,
    task_name: detail.task_name,
    description: detail.description,
    acceptance_criteria: detail.acceptance_criteria,
    estimate_hours: detail.estimate_hours,
    priority: detail.priority,
    requirements: detail.requirements.map(({ skill_id, required_level, weight, is_mandatory }) => ({
      skill_id,
      required_level,
      weight,
      is_mandatory,
    })),
  }
}
export function taskDraft(detail?: ServerTaskDetail, groupId = 0): TaskDraft {
  if (detail)
    return {
      ...taskBefore(detail),
      planned_start_date: detail.planned_start_date ?? "",
      planned_end_date: detail.planned_end_date ?? "",
    }
  return {
    task_group_id: groupId,
    task_code: "",
    task_name: "",
    description: "",
    acceptance_criteria: "",
    estimate_hours: "",
    priority: "MEDIUM",
    requirements: [],
    planned_start_date: "",
    planned_end_date: "",
  }
}
export function taskFormErrors(draft: TaskDraft, project: StructureProject, editing: boolean) {
  const errors: Record<string, string> = {}
  for (const [key, max, label] of [
    ["task_code", 30, "Mã công việc"],
    ["task_name", 150, "Tên công việc"],
    ["description", 2000, "Nội dung và đầu ra"],
    ["acceptance_criteria", 2000, "Tiêu chí nghiệm thu"],
  ] as const) {
    const value = trimSkillText(draft[key])
    if (!validSkillText(value) || !value || [...value].length > max)
      errors[key] = `${label} cần từ 1 đến ${max} ký tự.`
  }
  if (!skillId(draft.task_group_id)) errors.task_group_id = "Chọn nhóm công việc trong dự án."
  if (!estimateInput.test(draft.estimate_hours))
    errors.estimate_hours = "Nhập số giờ dương, tối đa hai chữ số thập phân; không làm tròn."
  if (!Object.hasOwn(taskPriorities, draft.priority)) errors.priority = "Chọn mức ưu tiên."
  if (
    draft.requirements.length < 1 ||
    draft.requirements.length > 50 ||
    new Set(draft.requirements.map((row) => row.skill_id)).size !== draft.requirements.length ||
    draft.requirements.some(
      (row) =>
        !skillId(row.skill_id) ||
        !Object.hasOwn(skillLevels, row.required_level) ||
        !Number.isInteger(row.weight) ||
        row.weight < 1 ||
        row.weight > 5 ||
        typeof row.is_mandatory !== "boolean",
    )
  )
    errors.requirements = "Chọn 1–50 kỹ năng khác nhau, đủ mức, trọng số nguyên 1–5 và cờ bắt buộc."
  if (!editing) {
    const start = draft.planned_start_date,
      end = draft.planned_end_date
    if (
      Boolean(start) !== Boolean(end) ||
      (start &&
        (!validTaskDate(start) ||
          !validTaskDate(end) ||
          start > end ||
          start < project.start_date ||
          end > project.planned_end_date))
    )
      errors.dates = "Để trống cả hai ngày hoặc chọn đủ cặp hợp lệ trong kế hoạch dự án."
  }
  return errors
}
export function taskPayload(
  draft: TaskDraft,
  project: StructureProject,
  before?: ServerTaskDetail,
) {
  if (Object.keys(taskFormErrors(draft, project, !!before)).length)
    throw new AuthError(400, "VALIDATION_ERROR")
  const changes: TaskSpec = {
    task_group_id: draft.task_group_id,
    task_code: trimSkillText(draft.task_code),
    task_name: trimSkillText(draft.task_name),
    description: trimSkillText(draft.description),
    acceptance_criteria: trimSkillText(draft.acceptance_criteria),
    estimate_hours: draft.estimate_hours,
    priority: draft.priority,
    requirements: draft.requirements.map(({ skill_id, required_level, weight, is_mandatory }) => ({
      skill_id,
      required_level,
      weight,
      is_mandatory,
    })),
  }
  if (before) return { expected_before_values: taskBefore(before), changes }
  let start: string | null = null,
    end: string | null = null
  if (draft.planned_start_date) {
    start = draft.planned_start_date
    end = draft.planned_end_date
  }
  return { ...changes, planned_start_date: start, planned_end_date: end }
}
export function structureErrorMessage(error: unknown) {
  if (!(error instanceof AuthError)) return "Chưa kết nối được với hệ thống. Hãy tải lại dữ liệu."
  if (error.code === "INVALID_RESPONSE")
    return "Phản hồi không phù hợp với tài nguyên đang mở. Hãy kiểm tra dự án và tải lại dữ liệu."
  if (error.code === "STALE_DATA")
    return "Dữ liệu đã thay đổi. Hãy tải lại để đối chiếu trước khi sửa tiếp."
  if (error.code === "SPEC_FROZEN")
    return "Đặc tả đã khóa sau lần phân công đầu tiên; không thể sửa."
  if (error.code === "PROJECT_NOT_EDITABLE")
    return "Trạng thái dự án hiện tại không cho phép thay đổi cấu trúc."
  if (error.code === "REFERENCE_CONFLICT")
    return "Nhóm hoặc kỹ năng không còn hợp lệ. Hãy tải lại các lựa chọn."
  if (error.code === "TASK_CODE_CONFLICT") return "Mã công việc đã tồn tại trong dự án."
  if (error.code === "GROUP_NAME_CONFLICT") return "Tên nhóm công việc đã tồn tại trong dự án."
  if (error.status === 401) return "Phiên không còn hiệu lực. Vui lòng đăng nhập lại."
  if (error.status === 403) return "Quyền hoặc phiên đã thay đổi. Dữ liệu chỉnh sửa đã được đóng."
  if (error.status === 404) return "Không tìm thấy tài nguyên hoặc bạn không còn quyền đọc."
  if (error.status === 413) return "Nội dung vượt giới hạn 64 KiB; hãy rút gọn trước khi lưu."
  if (error.status === 400) return "Kiểm tra các trường nhập theo hướng dẫn trên biểu mẫu."
  if (error.status === 0 || error.status >= 500)
    return "Dịch vụ tạm thời chưa sẵn sàng. Hãy tải lại để kiểm tra."
  return "Chưa tải được dữ liệu hợp lệ. Hãy tải lại để kiểm tra."
}
export function createStructureApi(fetcher: typeof fetch = fetch) {
  const catalog = createSkillCatalogApi(fetcher)
  async function request(
    path: string,
    signal?: AbortSignal,
    body?: unknown,
    token?: string,
    method = "POST",
    expected = 200,
  ) {
    const init: RequestInit = {
      credentials: "same-origin",
      cache: "no-store",
      redirect: "error",
      signal: AbortSignal.timeout(15000),
      headers: { Accept: "application/json" },
    }
    if (signal) init.signal = AbortSignal.any([signal, init.signal!])
    if (body !== undefined) {
      const serialized = JSON.stringify(body)
      if (new TextEncoder().encode(serialized).length > 65536)
        throw new AuthError(413, "PAYLOAD_TOO_LARGE")
      init.method = method
      init.body = serialized
      init.headers = {
        ...init.headers,
        "Content-Type": "application/json",
        "X-CSRF-Token": token ?? "",
      }
    }
    let response: Response
    try {
      response = await fetcher(path, init)
    } catch {
      throw new AuthError(0, "NETWORK_ERROR")
    }
    if (!response.ok) {
      let code = "HTTP_ERROR"
      try {
        const value: unknown = await response.json()
        if (object(value) && typeof value.code === "string") code = value.code
      } catch {
        /* Proxy lỗi có thể không trả JSON. */
      }
      throw new AuthError(response.status, code)
    }
    if (
      response.status !== expected ||
      !response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json")
    )
      invalid()
    try {
      return (await response.json()) as unknown
    } catch {
      invalid()
    }
  }
  return {
    async groups(projectId: number, query: StructureQuery, signal?: AbortSignal) {
      return page(
        await request(`/api/projects/${projectId}/task-groups?${queryString(query)}`, signal),
        query,
        (value) => parseGroup(value, projectId),
      )
    },
    async tasks(projectId: number, query: StructureQuery, signal?: AbortSignal) {
      return page(
        await request(`/api/projects/${projectId}/tasks?${queryString(query)}`, signal),
        query,
        (value) => parseTask(value, projectId, false),
      )
    },
    async detail(projectId: number, id: number, signal?: AbortSignal) {
      const value = parseTask(await request(`/api/tasks/${id}`, signal), projectId, true)
      if (value.task_id !== id) invalid()
      return value
    },
    async allGroups(projectId: number, signal?: AbortSignal) {
      const result: ServerTaskGroup[] = []
      for (let n = 1; ; n++) {
        const query = { q: "", page: n, pageSize: 100 }
        const batch = page(
          await request(`/api/projects/${projectId}/task-groups?${queryString(query)}`, signal),
          query,
          (value) => parseGroup(value, projectId),
        )
        result.push(...batch.items)
        if (result.length >= batch.total) break
      }
      if (new Set(result.map((row) => row.task_group_id)).size !== result.length) invalid()
      return result
    },
    async allSkills(signal?: AbortSignal) {
      const result: ServerSkill[] = []
      for (let n = 1; ; n++) {
        const batch = await catalog.list("skills", { q: "", page: n, pageSize: 100 }, signal)
        for (const row of batch.items) {
          if (!("category" in row)) invalid()
          result.push(row)
        }
        if (result.length >= batch.total) break
      }
      if (new Set(result.map((row) => row.id)).size !== result.length) invalid()
      return result
    },
    async saveGroup(
      projectId: number,
      values: { group_name: string; description: string | null },
      before: ServerTaskGroup | undefined,
      token: string,
      signal?: AbortSignal,
    ) {
      const changes = {
        group_name: trimSkillText(values.group_name),
        description: values.description,
      }
      if (changes.description !== null) {
        changes.description = trimSkillText(changes.description)
        if (!changes.description) changes.description = null
      }
      if (
        !validSkillText(changes.group_name) ||
        !changes.group_name ||
        [...changes.group_name].length > 150 ||
        (changes.description !== null &&
          (!validSkillText(changes.description) || [...changes.description].length > 5000))
      )
        throw new AuthError(400, "VALIDATION_ERROR")
      let path = `/api/projects/${projectId}/task-groups`,
        method = "POST",
        expected = 201,
        body: unknown = changes
      if (before) {
        path = `/api/task-groups/${before.task_group_id}`
        method = "PATCH"
        expected = 200
        body = {
          expected_before_values: {
            group_name: before.group_name,
            description: before.description,
          },
          changes,
        }
      }
      const result = parseGroup(
        await request(path, signal, body, token, method, expected),
        projectId,
      )
      if (before && result.task_group_id !== before.task_group_id) invalid()
      return result
    },
    async saveTask(
      project: StructureProject,
      draft: TaskDraft,
      before: ServerTaskDetail | undefined,
      token: string,
      signal?: AbortSignal,
    ) {
      const body = taskPayload(draft, project, before)
      let path = `/api/projects/${project.project_id}/tasks`,
        method = "POST",
        expected = 201
      if (before) {
        path = `/api/tasks/${before.task_id}`
        method = "PATCH"
        expected = 200
      }
      const result = parseTask(
        await request(path, signal, body, token, method, expected),
        project.project_id,
        true,
      )
      if (before && result.task_id !== before.task_id) invalid()
      return result
    },
  }
}
export type StructureApi = ReturnType<typeof createStructureApi>

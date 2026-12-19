import { AuthError } from "../session/auth-api.ts"
import { projectId, projectStatusLabels, validProjectDate } from "../projects/project-api.ts"
import { skillLevels, trimSkillText, validSkillText } from "../skills/skill-requests-api.ts"
import type { AssignmentPerson, AssignmentSpec } from "../assignment/assignment-api.ts"

export const myTaskStatuses = ["ASSIGNED", "IN_PROGRESS", "PAUSED", "PENDING_REVIEW"] as const
export type MyTaskStatus = (typeof myTaskStatuses)[number]
export type MyTasksQuery = {
  q: string
  page: number
  pageSize: number
  projectId?: number
  status?: MyTaskStatus
}
export type MyTaskSummary = {
  task_id: number
  task_code: string
  task_name: string
  project_id: number
  project_code: string
  project_name: string
  project_status: keyof typeof projectStatusLabels
  task_status: string
  assignment_id: number
  assigned_at: string
}
export type MyTasksPage = {
  items: MyTaskSummary[]
  total: number
  page: number
  page_size: number
}
export type MyTaskDetail = {
  summary: MyTaskSummary
  spec: AssignmentSpec
  assigned_by: AssignmentPerson
  execution_available: false
}
export const myTaskStatusLabels: Record<string, string> = {
  PENDING_ASSIGNMENT: "Chờ phân công",
  ASSIGNED: "Đã phân công",
  IN_PROGRESS: "Đang thực hiện",
  PAUSED: "Tạm dừng",
  PENDING_REVIEW: "Chờ nghiệm thu",
  DONE: "Hoàn thành",
  CLOSED: "Đã đóng",
  CANCELLED: "Đã hủy",
}
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: Record<string, unknown>, keys: string[]) {
  return Object.keys(value).length === keys.length && keys.every((key) => key in value)
}
function invalid(): never {
  throw new AuthError(0, "INVALID_RESPONSE")
}
function timestamp(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$/.test(value) &&
    Number.isFinite(Date.parse(value))
  )
}
function nullableText(value: unknown): value is string | null {
  return value === null || validSkillText(value)
}
function summary(value: unknown): MyTaskSummary {
  if (
    !object(value) ||
    !exact(value, [
      "task_id",
      "task_code",
      "task_name",
      "project_id",
      "project_code",
      "project_name",
      "project_status",
      "task_status",
      "assignment_id",
      "assigned_at",
    ]) ||
    !projectId(value.task_id) ||
    !projectId(value.project_id) ||
    !projectId(value.assignment_id) ||
    !validSkillText(value.task_code) ||
    !value.task_code ||
    !validSkillText(value.task_name) ||
    !value.task_name ||
    !validSkillText(value.project_code) ||
    !value.project_code ||
    !validSkillText(value.project_name) ||
    !value.project_name ||
    typeof value.project_status !== "string" ||
    !Object.hasOwn(projectStatusLabels, value.project_status) ||
    typeof value.task_status !== "string" ||
    !Object.hasOwn(myTaskStatusLabels, value.task_status) ||
    !timestamp(value.assigned_at)
  )
    invalid()
  return value as MyTaskSummary
}
function detail(value: unknown, taskId: number): MyTaskDetail {
  if (
    !object(value) ||
    !exact(value, ["summary", "spec", "assigned_by", "execution_available"]) ||
    value.execution_available !== false
  )
    invalid()
  const row = summary(value.summary)
  if (row.task_id !== taskId) invalid()
  const spec = value.spec,
    person = value.assigned_by
  if (
    !object(spec) ||
    !exact(spec, [
      "task_id",
      "project_id",
      "task_group_id",
      "task_code",
      "task_name",
      "description",
      "acceptance_criteria",
      "estimate_hours",
      "priority",
      "planned_start_date",
      "planned_end_date",
      "requirements",
    ]) ||
    spec.task_id !== taskId ||
    spec.project_id !== row.project_id ||
    !projectId(spec.task_group_id) ||
    spec.task_code !== row.task_code ||
    spec.task_name !== row.task_name ||
    !nullableText(spec.description) ||
    !validSkillText(spec.acceptance_criteria) ||
    typeof spec.estimate_hours !== "string" ||
    !/^(0|[1-9]\d*)\.\d{2}$/.test(spec.estimate_hours) ||
    typeof spec.priority !== "string" ||
    !["LOW", "MEDIUM", "HIGH", "URGENT"].includes(spec.priority) ||
    (spec.planned_start_date !== null && !validProjectDate(spec.planned_start_date)) ||
    (spec.planned_end_date !== null && !validProjectDate(spec.planned_end_date)) ||
    !Array.isArray(spec.requirements) ||
    spec.requirements.length < 1 ||
    spec.requirements.length > 50 ||
    !object(person) ||
    !exact(person, [
      "employee_id",
      "employee_code",
      "fullname",
      "department",
      "position",
      "job_level",
    ]) ||
    !projectId(person.employee_id) ||
    !validSkillText(person.employee_code) ||
    !validSkillText(person.fullname) ||
    !nullableText(person.department) ||
    !nullableText(person.position) ||
    !nullableText(person.job_level)
  )
    invalid()
  const seen = new Set<number>()
  for (const requirement of spec.requirements) {
    if (
      !object(requirement) ||
      !exact(requirement, ["skill_id", "skill_name", "required_level", "weight", "is_mandatory"]) ||
      !projectId(requirement.skill_id) ||
      seen.has(requirement.skill_id) ||
      !validSkillText(requirement.skill_name) ||
      typeof requirement.required_level !== "string" ||
      !Object.hasOwn(skillLevels, requirement.required_level) ||
      !Number.isInteger(requirement.weight) ||
      (requirement.weight as number) < 1 ||
      (requirement.weight as number) > 5 ||
      typeof requirement.is_mandatory !== "boolean"
    )
      invalid()
    seen.add(requirement.skill_id)
  }
  return value as MyTaskDetail
}
export function myTasksQueryValid(query: MyTasksQuery) {
  return (
    projectId(query.page) &&
    projectId(query.pageSize) &&
    query.pageSize <= 100 &&
    validSkillText(query.q) &&
    [...trimSkillText(query.q)].length <= 100 &&
    (query.projectId === undefined || projectId(query.projectId)) &&
    (query.status === undefined || myTaskStatuses.includes(query.status))
  )
}
export function myTasksHref(query: MyTasksQuery, taskId?: number) {
  const params = new URLSearchParams({
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  if (query.q) params.set("q", trimSkillText(query.q))
  if (query.status !== undefined) params.set("status", query.status)
  if (query.projectId !== undefined) params.set("project_id", String(query.projectId))
  if (taskId !== undefined) params.set("task_id", String(taskId))
  return `/my-tasks?${params}`
}
export function parseMyTasksLocation(
  search: string,
  hash = "",
): { query: MyTasksQuery; taskId?: number } | undefined {
  if (hash) return
  const params = new URLSearchParams(search)
  for (const key of params.keys()) {
    if (
      !["q", "page", "page_size", "project_id", "status", "task_id"].includes(key) ||
      params.getAll(key).length !== 1
    )
      return
  }
  function id(key: string, fallback?: number) {
    const value = params.get(key)
    if (value === null) return fallback
    if (!/^[1-9]\d*$/.test(value) || !projectId(Number(value))) return NaN
    return Number(value)
  }
  const query: MyTasksQuery = {
    q: trimSkillText(params.get("q") ?? ""),
    page: id("page", 1)!,
    pageSize: id("page_size", 20)!,
    projectId: id("project_id"),
  }
  if (params.has("status")) query.status = params.get("status") as MyTaskStatus
  const taskId = id("task_id")
  if (!myTasksQueryValid(query) || (taskId !== undefined && !projectId(taskId))) return
  return { query, taskId }
}
export function createMyTasksApi(fetcher: typeof fetch = fetch) {
  async function get(path: string, signal?: AbortSignal): Promise<unknown> {
    let combined = AbortSignal.timeout(15000)
    if (signal) combined = AbortSignal.any([combined, signal])
    let response: Response
    try {
      response = await fetcher(path, {
        signal: combined,
        credentials: "same-origin",
        cache: "no-store",
        redirect: "error",
        headers: { Accept: "application/json" },
      })
    } catch {
      throw new AuthError(0, "NETWORK_ERROR")
    }
    if (!response.ok) {
      let code = "HTTP_ERROR"
      try {
        const body: unknown = await response.json()
        if (
          object(body) &&
          typeof body.code === "string" &&
          [
            "VALIDATION_ERROR",
            "UNAUTHENTICATED",
            "FORBIDDEN",
            "PASSWORD_CHANGE_REQUIRED",
            "NOT_FOUND",
            "INTERNAL_ERROR",
            "SERVICE_UNAVAILABLE",
          ].includes(body.code)
        )
          code = body.code
      } catch {
        // Lỗi proxy có thể không có body JSON.
      }
      throw new AuthError(response.status, code)
    }
    if (
      response.status !== 200 ||
      !response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json")
    )
      return invalid()
    try {
      return await response.json()
    } catch {
      return invalid()
    }
  }
  return {
    async list(query: MyTasksQuery, signal?: AbortSignal): Promise<MyTasksPage> {
      if (!myTasksQueryValid(query)) throw new AuthError(400, "VALIDATION_ERROR")
      const value = await get(myTasksHref(query).replace("/my-tasks?", "/api/my-tasks?"), signal)
      if (
        !object(value) ||
        !exact(value, ["items", "total", "page", "page_size"]) ||
        !Array.isArray(value.items) ||
        !Number.isSafeInteger(value.total) ||
        (value.total as number) < 0 ||
        value.page !== query.page ||
        value.page_size !== query.pageSize ||
        value.items.length !==
          Math.min(
            query.pageSize,
            Math.max(0, (value.total as number) - (query.page - 1) * query.pageSize),
          )
      )
        invalid()
      const items = value.items.map(summary)
      if (
        new Set(items.map((item) => item.task_id)).size !== items.length ||
        items.some(
          (item) =>
            (query.projectId !== undefined && item.project_id !== query.projectId) ||
            (query.status !== undefined && item.task_status !== query.status),
        )
      )
        invalid()
      return { items, total: value.total as number, page: query.page, page_size: query.pageSize }
    },
    async detail(taskId: number, signal?: AbortSignal): Promise<MyTaskDetail> {
      if (!projectId(taskId)) throw new AuthError(400, "VALIDATION_ERROR")
      return detail(await get(`/api/my-tasks/${taskId}`, signal), taskId)
    },
  }
}
export type MyTasksApi = ReturnType<typeof createMyTasksApi>
export function myTasksErrorMessage(error: unknown) {
  if (error instanceof AuthError) {
    if (error.status === 401) return "Phiên không còn hiệu lực. Vui lòng đăng nhập lại."
    if (error.status === 403) return "Phiên hiện tại không được phép xem công việc này."
    if (error.status === 404) return "Công việc không còn được giao cho bạn hoặc không tồn tại."
    if (error.code === "VALIDATION_ERROR") return "Bộ lọc chưa hợp lệ. Hãy kiểm tra lại."
  }
  return "Chưa tải được công việc. Hãy thử tải lại khi kết nối hoặc dịch vụ sẵn sàng."
}

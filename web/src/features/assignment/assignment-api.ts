import { AuthError } from "../session/auth-api.ts"
import {
  skillId,
  skillLevels,
  trimSkillText,
  validSkillText,
  type SkillLevel,
} from "../skills/skill-requests-api.ts"

export type AssignmentPerson = {
  employee_id: number
  employee_code: string
  fullname: string
  department: string | null
  position: string | null
  job_level: string | null
}
export type AssignmentLoad = {
  open_task_count: number
  estimate_hours: string
  open_project_count: number
}
export type AssignmentSkill = {
  skill_id: number
  skill_name: string
  required_level: SkillLevel
  is_mandatory: boolean
  official_level: SkillLevel | null
  years_experience: string | null
  meets_level: boolean
}
export type AssignmentRequirement = {
  skill_id: number
  skill_name: string
  required_level: SkillLevel
  weight: number
  is_mandatory: boolean
}
export type AssignmentSpec = {
  task_id: number
  project_id: number
  task_group_id: number
  task_code: string
  task_name: string
  description: string | null
  acceptance_criteria: string
  estimate_hours: string
  priority: string
  planned_start_date: string | null
  planned_end_date: string | null
  requirements: AssignmentRequirement[]
}
export type AssignmentContext = {
  spec: AssignmentSpec
  spec_fingerprint: string
  can_assign: boolean
  blocked_reason: string | null
  current_assignment: {
    assignment_id: number
    task_id: number
    employee: AssignmentPerson
    assigned_by: AssignmentPerson
    assigned_at: string
    assignment_type: "MANUAL"
  } | null
}
export type AssignmentCandidate = {
  person: AssignmentPerson
  skills: AssignmentSkill[]
  skill_fingerprint: string
  requires_override: boolean
  load: AssignmentLoad
}
export type CandidateQuery = {
  q: string
  page: number
  pageSize: number
  employeeId?: number
  departmentId?: number
  positionId?: number
  skillId?: number
  minLevel?: SkillLevel
  minYears?: string
}
export type CandidatePage = {
  items: AssignmentCandidate[]
  total: number
  page: number
  page_size: number
}
export type AssignmentDraftItem = {
  task_id: number
  employee_id: number
  spec_fingerprint: string
  skill_fingerprint: string
  adjust_reason: string | null
}
export type AssignmentPreview = {
  project_id: number
  people: {
    employee_id: number
    current_load: AssignmentLoad
    added_task_count: number
    added_estimate_hours: string
    projected_load: AssignmentLoad
  }[]
  items: {
    task_id: number
    employee_id: number
    requires_override: boolean
    override_reason_provided: boolean
    skills: AssignmentSkill[]
  }[]
  observed_at: string
}
export type AssignmentResult = {
  project_id: number
  items: { assignment_id: number; task_id: number; employee_id: number; assigned_at: string }[]
  committed_at: string
  replayed: boolean
}
export class AssignmentError extends AuthError {
  readonly items: { index: number; task_id: number; code: string }[]
  constructor(
    status: number,
    code: string,
    items: { index: number; task_id: number; code: string }[] = [],
  ) {
    super(status, code)
    this.items = items
  }
}
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: Record<string, unknown>, keys: string[]) {
  return Object.keys(value).length === keys.length && keys.every((key) => key in value)
}
function invalid(): never {
  throw new AssignmentError(0, "INVALID_RESPONSE")
}
function text(value: unknown): value is string {
  return validSkillText(value)
}
function nullableText(value: unknown): value is string | null {
  return value === null || text(value)
}
function integer(value: unknown): value is number {
  return Number.isSafeInteger(value) && (value as number) >= 0
}
function decimal(value: unknown): value is string {
  return typeof value === "string" && /^(0|[1-9][0-9]*)\.[0-9]{2}$/.test(value)
}
function years(value: unknown): value is string | null {
  return value === null || (typeof value === "string" && /^(0|[1-9][0-9]*)\.[0-9]$/.test(value))
}
function level(value: unknown): value is SkillLevel {
  return typeof value === "string" && Object.hasOwn(skillLevels, value)
}
function fingerprint(value: unknown): value is string {
  return typeof value === "string" && /^[0-9a-f]{64}$/.test(value)
}
function timestamp(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^\d{4}-\d\d-\d\dT/.test(value) &&
    Number.isFinite(Date.parse(value))
  )
}
function person(value: unknown): AssignmentPerson {
  if (
    !object(value) ||
    !exact(value, [
      "employee_id",
      "employee_code",
      "fullname",
      "department",
      "position",
      "job_level",
    ]) ||
    !skillId(value.employee_id) ||
    !text(value.employee_code) ||
    !text(value.fullname) ||
    !nullableText(value.department) ||
    !nullableText(value.position) ||
    !nullableText(value.job_level)
  )
    invalid()
  return value as AssignmentPerson
}
function load(value: unknown): AssignmentLoad {
  if (
    !object(value) ||
    !exact(value, ["open_task_count", "estimate_hours", "open_project_count"]) ||
    !integer(value.open_task_count) ||
    !decimal(value.estimate_hours) ||
    !integer(value.open_project_count)
  )
    invalid()
  return value as AssignmentLoad
}
function skill(value: unknown): AssignmentSkill {
  if (
    !object(value) ||
    !exact(value, [
      "skill_id",
      "skill_name",
      "required_level",
      "is_mandatory",
      "official_level",
      "years_experience",
      "meets_level",
    ]) ||
    !skillId(value.skill_id) ||
    !text(value.skill_name) ||
    !level(value.required_level) ||
    typeof value.is_mandatory !== "boolean" ||
    (value.official_level !== null && !level(value.official_level)) ||
    !years(value.years_experience) ||
    typeof value.meets_level !== "boolean"
  )
    invalid()
  return value as AssignmentSkill
}
function skills(value: unknown, minimum = 0): AssignmentSkill[] {
  if (!Array.isArray(value) || value.length < minimum || value.length > 50) invalid()
  const result = value.map(skill)
  if (new Set(result.map((row) => row.skill_id)).size !== result.length) invalid()
  return result
}
function spec(value: unknown, projectId: number, taskId: number): AssignmentSpec {
  if (
    !object(value) ||
    !exact(value, [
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
    value.task_id !== taskId ||
    value.project_id !== projectId ||
    !skillId(value.task_group_id) ||
    !text(value.task_code) ||
    !text(value.task_name) ||
    !nullableText(value.description) ||
    !text(value.acceptance_criteria) ||
    !decimal(value.estimate_hours) ||
    typeof value.priority !== "string" ||
    !["LOW", "MEDIUM", "HIGH", "URGENT"].includes(value.priority) ||
    !nullableText(value.planned_start_date) ||
    !nullableText(value.planned_end_date) ||
    !Array.isArray(value.requirements) ||
    value.requirements.length < 1 ||
    value.requirements.length > 50
  )
    invalid()
  const requirements = value.requirements.map((row): AssignmentRequirement => {
    if (
      !object(row) ||
      !exact(row, ["skill_id", "skill_name", "required_level", "weight", "is_mandatory"]) ||
      !skillId(row.skill_id) ||
      !text(row.skill_name) ||
      !level(row.required_level) ||
      !integer(row.weight) ||
      row.weight < 1 ||
      row.weight > 5 ||
      typeof row.is_mandatory !== "boolean"
    )
      invalid()
    return row as AssignmentRequirement
  })
  if (new Set(requirements.map((row) => row.skill_id)).size !== requirements.length) invalid()
  return { ...(value as AssignmentSpec), requirements }
}
function context(value: unknown, projectId: number, taskId: number): AssignmentContext {
  if (
    !object(value) ||
    !exact(value, [
      "spec",
      "spec_fingerprint",
      "can_assign",
      "blocked_reason",
      "current_assignment",
    ]) ||
    !fingerprint(value.spec_fingerprint) ||
    typeof value.can_assign !== "boolean" ||
    (value.blocked_reason !== null &&
      !["TASK_ALREADY_ASSIGNED", "SPEC_FROZEN", "TASK_NOT_ASSIGNABLE"].includes(
        String(value.blocked_reason),
      ))
  )
    invalid()
  let current: AssignmentContext["current_assignment"] = null
  if (value.current_assignment !== null) {
    const row = value.current_assignment
    if (
      !object(row) ||
      !exact(row, [
        "assignment_id",
        "task_id",
        "employee",
        "assigned_by",
        "assigned_at",
        "assignment_type",
      ]) ||
      !skillId(row.assignment_id) ||
      row.task_id !== taskId ||
      !timestamp(row.assigned_at) ||
      row.assignment_type !== "MANUAL"
    )
      invalid()
    current = {
      assignment_id: row.assignment_id,
      task_id: taskId,
      employee: person(row.employee),
      assigned_by: person(row.assigned_by),
      assigned_at: row.assigned_at,
      assignment_type: "MANUAL",
    }
  }
  if (value.can_assign && (current !== null || value.blocked_reason !== null)) invalid()
  return {
    spec: spec(value.spec, projectId, taskId),
    spec_fingerprint: value.spec_fingerprint,
    can_assign: value.can_assign,
    blocked_reason: value.blocked_reason as string | null,
    current_assignment: current,
  }
}
function candidate(value: unknown): AssignmentCandidate {
  if (
    !object(value) ||
    !exact(value, ["person", "skills", "skill_fingerprint", "requires_override", "load"]) ||
    !fingerprint(value.skill_fingerprint) ||
    typeof value.requires_override !== "boolean"
  )
    invalid()
  return {
    person: person(value.person),
    skills: skills(value.skills, 1),
    skill_fingerprint: value.skill_fingerprint,
    requires_override: value.requires_override,
    load: load(value.load),
  }
}
export function assignmentCandidateQuery(query: CandidateQuery) {
  const q = trimSkillText(query.q)
  if (
    !skillId(query.page) ||
    !skillId(query.pageSize) ||
    query.pageSize > 100 ||
    !text(q) ||
    [...q].length > 100
  )
    throw new AssignmentError(400, "VALIDATION_ERROR")
  const params = new URLSearchParams({
    q,
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  for (const [key, value] of [
    ["employee_id", query.employeeId],
    ["department_id", query.departmentId],
    ["position_id", query.positionId],
    ["skill_id", query.skillId],
  ] as const) {
    if (value !== undefined) {
      if (!skillId(value)) throw new AssignmentError(400, "VALIDATION_ERROR")
      params.set(key, String(value))
    }
  }
  if (query.employeeId !== undefined && query.page !== 1)
    throw new AssignmentError(400, "VALIDATION_ERROR")
  if (query.minLevel !== undefined) {
    if (!query.skillId || !level(query.minLevel)) throw new AssignmentError(400, "VALIDATION_ERROR")
    params.set("min_level", query.minLevel)
  }
  if (query.minYears !== undefined && query.minYears !== "") {
    if (
      !query.skillId ||
      !/^(?:[0-9]|[1-5][0-9]|60)(?:\.[0-9])?$/.test(query.minYears) ||
      (query.minYears.startsWith("60.") && query.minYears !== "60.0")
    )
      throw new AssignmentError(400, "VALIDATION_ERROR")
    let value = query.minYears
    if (!value.includes(".")) value += ".0"
    params.set("min_years", value)
  }
  return params
}
/** Serialize một lần để giới hạn byte và giữ chính xác nội dung gửi lại khi kết quả chưa rõ. */
export function assignmentPayload(items: AssignmentDraftItem[]) {
  if (
    items.length < 1 ||
    items.length > 20 ||
    new Set(items.map((row) => row.task_id)).size !== items.length
  )
    throw new AssignmentError(400, "VALIDATION_ERROR")
  const body = {
    items: items.map((row) => {
      if (
        !skillId(row.task_id) ||
        !skillId(row.employee_id) ||
        !fingerprint(row.spec_fingerprint) ||
        !fingerprint(row.skill_fingerprint)
      )
        throw new AssignmentError(400, "VALIDATION_ERROR")
      let reason: string | null = null
      if (row.adjust_reason !== null) {
        reason = trimSkillText(row.adjust_reason)
        if (!text(reason) || !reason || [...reason].length > 2000)
          throw new AssignmentError(400, "VALIDATION_ERROR")
      }
      return {
        task_id: row.task_id,
        employee_id: row.employee_id,
        spec_fingerprint: row.spec_fingerprint,
        skill_fingerprint: row.skill_fingerprint,
        adjust_reason: reason,
      }
    }),
  }
  const serialized = JSON.stringify(body)
  if (new TextEncoder().encode(serialized).length > 65536)
    throw new AssignmentError(413, "PAYLOAD_TOO_LARGE")
  return serialized
}
function preview(
  value: unknown,
  projectId: number,
  items: AssignmentDraftItem[],
): AssignmentPreview {
  if (
    !object(value) ||
    !exact(value, ["project_id", "people", "items", "observed_at"]) ||
    value.project_id !== projectId ||
    !Array.isArray(value.people) ||
    !Array.isArray(value.items) ||
    value.items.length !== items.length ||
    !timestamp(value.observed_at)
  )
    invalid()
  const parsedItems = value.items.map((row) => {
    if (
      !object(row) ||
      !exact(row, [
        "task_id",
        "employee_id",
        "requires_override",
        "override_reason_provided",
        "skills",
      ]) ||
      typeof row.requires_override !== "boolean" ||
      typeof row.override_reason_provided !== "boolean" ||
      !items.some((sent) => sent.task_id === row.task_id && sent.employee_id === row.employee_id)
    )
      invalid()
    return {
      task_id: row.task_id as number,
      employee_id: row.employee_id as number,
      requires_override: row.requires_override,
      override_reason_provided: row.override_reason_provided,
      skills: skills(row.skills),
    }
  })
  if (new Set(parsedItems.map((row) => row.task_id)).size !== items.length) invalid()
  const people = value.people.map((row) => {
    if (
      !object(row) ||
      !exact(row, [
        "employee_id",
        "current_load",
        "added_task_count",
        "added_estimate_hours",
        "projected_load",
      ]) ||
      !skillId(row.employee_id) ||
      !integer(row.added_task_count) ||
      row.added_task_count < 1 ||
      !decimal(row.added_estimate_hours) ||
      row.added_task_count !== items.filter((sent) => sent.employee_id === row.employee_id).length
    )
      invalid()
    return {
      employee_id: row.employee_id,
      current_load: load(row.current_load),
      added_task_count: row.added_task_count,
      added_estimate_hours: row.added_estimate_hours,
      projected_load: load(row.projected_load),
    }
  })
  if (
    new Set(people.map((row) => row.employee_id)).size !==
      new Set(items.map((row) => row.employee_id)).size ||
    people.length !== new Set(items.map((row) => row.employee_id)).size
  )
    invalid()
  return { project_id: projectId, people, items: parsedItems, observed_at: value.observed_at }
}
function result(value: unknown, projectId: number, sent?: AssignmentDraftItem[]): AssignmentResult {
  if (
    !object(value) ||
    !exact(value, ["project_id", "items", "committed_at", "replayed"]) ||
    value.project_id !== projectId ||
    !Array.isArray(value.items) ||
    value.items.length < 1 ||
    value.items.length > 20 ||
    !timestamp(value.committed_at) ||
    typeof value.replayed !== "boolean"
  )
    invalid()
  const items = value.items.map((row) => {
    if (
      !object(row) ||
      !exact(row, ["assignment_id", "task_id", "employee_id", "assigned_at"]) ||
      !skillId(row.assignment_id) ||
      !skillId(row.task_id) ||
      !skillId(row.employee_id) ||
      !timestamp(row.assigned_at) ||
      (sent &&
        !sent.some((item) => item.task_id === row.task_id && item.employee_id === row.employee_id))
    )
      invalid()
    return row as AssignmentResult["items"][number]
  })
  if (
    new Set(items.map((row) => row.task_id)).size !== items.length ||
    new Set(items.map((row) => row.assignment_id)).size !== items.length ||
    (sent && sent.length !== items.length)
  )
    invalid()
  return {
    project_id: projectId,
    items,
    committed_at: value.committed_at,
    replayed: value.replayed,
  }
}
export function assignmentErrorMessage(error: unknown) {
  if (!(error instanceof AuthError))
    return "Không thể kết nối với hệ thống. Hãy tải lại để kiểm tra."
  const messages: Record<string, string> = {
    STALE_DATA: "Đặc tả hoặc kỹ năng đã thay đổi. Hãy bỏ nháp và tải lại trước khi chọn tiếp.",
    TARGET_INELIGIBLE:
      "Người được chọn không còn đủ điều kiện nhận việc. Hãy bỏ nháp và kiểm tra lại.",
    OVERRIDE_REASON_REQUIRED:
      "Cần giải thích cho từng công việc thiếu kỹ năng bắt buộc hoặc chưa đủ mức.",
    TASK_ALREADY_ASSIGNED: "Công việc đã được phân công. Hãy tải lại trạng thái hiện hành.",
    TASK_NOT_ASSIGNABLE: "Công việc hiện không thể phân công.",
    PROJECT_NOT_EDITABLE: "Trạng thái dự án hiện không cho phép phân công.",
    SPEC_FROZEN: "Đặc tả đã khóa sau lần phân công đầu tiên.",
    IDEMPOTENCY_CONFLICT:
      "Yêu cầu gửi lại không khớp lần đầu. Cần đối soát trước khi thao tác tiếp.",
    IDEMPOTENCY_KEY_EXPIRED:
      "Yêu cầu đã hết thời hạn gửi lại. Hãy đối soát công việc đã giao trước khi lập nháp mới.",
    RESULT_NOT_FOUND:
      "Chưa xác định được kết quả. Chưa tìm thấy bản ghi không có nghĩa lần phân công đã thất bại.",
    INVALID_RESPONSE:
      "Phản hồi chưa xác nhận được kết quả hợp lệ. Hãy đối soát trước khi thao tác tiếp.",
  }
  if (messages[error.code]) return messages[error.code]
  if (error.status === 401) return "Phiên không còn hiệu lực. Vui lòng đăng nhập lại."
  if (error.status === 403) return "Quyền hoặc phiên đã thay đổi. Dữ liệu phân công đã được đóng."
  if (error.status === 404) return "Không tìm thấy tài nguyên hoặc bạn không còn quyền truy cập."
  if (error.status === 413)
    return "Nội dung vượt 64 KiB. Hãy rút ngắn lý do hoặc giảm số công việc; nội dung chưa bị cắt."
  if (error.status === 400) return "Kiểm tra lựa chọn, bộ lọc và lý do theo hướng dẫn."
  return "Dịch vụ tạm thời chưa sẵn sàng. Hãy tải lại để kiểm tra."
}
export function createAssignmentApi(fetcher: typeof fetch = fetch) {
  async function request(
    path: string,
    signal?: AbortSignal,
    body?: string,
    token?: string,
    key?: string,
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
      if (new TextEncoder().encode(body).length > 65536)
        throw new AssignmentError(413, "PAYLOAD_TOO_LARGE")
      init.method = "POST"
      init.body = body
      init.headers = {
        ...init.headers,
        "Content-Type": "application/json",
        "X-CSRF-Token": token ?? "",
      }
      if (key) init.headers = { ...init.headers, "Idempotency-Key": key }
    }
    let response: Response
    try {
      response = await fetcher(path, init)
    } catch {
      throw new AssignmentError(0, "NETWORK_ERROR")
    }
    if (!response.ok) {
      let code = "HTTP_ERROR"
      const items: AssignmentError["items"] = []
      try {
        const value: unknown = await response.json()
        if (object(value) && typeof value.code === "string") {
          code = value.code
          if (response.status === 409 && Array.isArray(value.items) && value.items.length <= 20) {
            for (const row of value.items) {
              if (
                object(row) &&
                exact(row, ["index", "task_id", "code"]) &&
                integer(row.index) &&
                row.index < 20 &&
                skillId(row.task_id) &&
                typeof row.code === "string"
              )
                items.push({ index: row.index, task_id: row.task_id, code: row.code })
            }
          }
        }
      } catch {
        /* Lỗi proxy có thể không có JSON; không hiển thị body thô. */
      }
      throw new AssignmentError(response.status, code, items)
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
    async context(projectId: number, taskId: number, signal?: AbortSignal) {
      return context(
        await request(`/api/projects/${projectId}/tasks/${taskId}/assignment-context`, signal),
        projectId,
        taskId,
      )
    },
    async candidates(
      projectId: number,
      taskId: number,
      query: CandidateQuery,
      signal?: AbortSignal,
    ): Promise<CandidatePage> {
      const value = await request(
        `/api/projects/${projectId}/tasks/${taskId}/candidates?${assignmentCandidateQuery(query)}`,
        signal,
      )
      if (
        !object(value) ||
        !exact(value, ["items", "total", "page", "page_size"]) ||
        !Array.isArray(value.items) ||
        !integer(value.total) ||
        value.page !== query.page ||
        value.page_size !== query.pageSize ||
        value.items.length !==
          Math.min(query.pageSize, Math.max(0, value.total - (query.page - 1) * query.pageSize))
      )
        invalid()
      const items = value.items.map(candidate)
      if (
        new Set(items.map((row) => row.person.employee_id)).size !== items.length ||
        (query.employeeId !== undefined &&
          (value.total > 1 || items.some((row) => row.person.employee_id !== query.employeeId)))
      )
        invalid()
      return { items, total: value.total, page: query.page, page_size: query.pageSize }
    },
    async preview(projectId: number, body: string, token: string, signal?: AbortSignal) {
      const sent = JSON.parse(body) as { items: AssignmentDraftItem[] }
      return preview(
        await request(`/api/projects/${projectId}/assignment-previews`, signal, body, token),
        projectId,
        sent.items,
      )
    },
    async confirm(
      projectId: number,
      body: string,
      key: string,
      token: string,
      signal?: AbortSignal,
    ) {
      if (!/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(key))
        throw new AssignmentError(400, "VALIDATION_ERROR")
      const sent = JSON.parse(body) as { items: AssignmentDraftItem[] }
      return result(
        await request(`/api/projects/${projectId}/assignments`, signal, body, token, key, 201),
        projectId,
        sent.items,
      )
    },
    async lookup(
      projectId: number,
      key: string,
      sent: AssignmentDraftItem[],
      token: string,
      signal?: AbortSignal,
    ) {
      return result(
        await request(
          `/api/projects/${projectId}/assignment-results`,
          signal,
          JSON.stringify({ idempotency_key: key }),
          token,
        ),
        projectId,
        sent,
      )
    },
  }
}
export type AssignmentApi = ReturnType<typeof createAssignmentApi>

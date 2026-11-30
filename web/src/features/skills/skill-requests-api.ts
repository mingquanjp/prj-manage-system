import { AuthError } from "../session/auth-api.ts"
import type { ServerSkill } from "../skill-catalog/skill-catalog-api.ts"

export const skillLevels = {
  BASIC: "Cơ bản",
  INTERMEDIATE: "Trung cấp",
  ADVANCED: "Nâng cao",
  EXPERT: "Chuyên gia",
}
export const skillStatuses = {
  PENDING: "Chờ xét duyệt",
  APPROVED: "Đã chấp thuận",
  REJECTED: "Đã từ chối",
}
export type SkillLevel = keyof typeof skillLevels
export type SkillStatus = keyof typeof skillStatuses
export type SkillScope = "self" | "review"
export type SkillValues = {
  proficiency_level: SkillLevel
  years_experience: string | null
  note: string | null
}
export type SkillRequestSummary = {
  request_id: number
  employee: {
    employee_id: number
    employee_code: string
    fullname: string
    position: { id: number; name: string }
  }
  skill: ServerSkill
  operation: "ADD" | "UPDATE"
  source: "MANUAL"
  status: SkillStatus
  version: number
  requested_at: string
}
export type SkillRequestDetail = SkillRequestSummary & {
  before_values: SkillValues | null
  proposed_values: SkillValues
  current_values: SkillValues | null
  explanation: string
  external_evidence: string | null
  expert_opinion: string | null
  requested_by: number
  resolved_by: number | null
  resolved_at: string | null
  decision_reason: string | null
}
export type SkillRequestPage = {
  items: SkillRequestSummary[]
  page: number
  page_size: number
  total: number
}
export type OfficialSkill = {
  employee_skill_id: number
  employee_id: number
  skill: ServerSkill
  values: SkillValues
  approved_by: number
  approved_at: string
}
export type OfficialSkillPage = {
  items: OfficialSkill[]
  page: number
  page_size: number
  total: number
  employee_id: number
}
export type SkillRequestQuery = {
  scope: SkillScope
  status: SkillStatus | "all"
  page: number
  pageSize: number
  employeeId?: number
  skillId?: number
}
export type SubmitSkillInput = {
  skill_id: number
  expected_before_values: SkillValues | null
  proposed_values: SkillValues
  explanation: string
  external_evidence: string | null
}
export type SkillDecisionInput = {
  expected_request_version: number
  reason: string
  expert_opinion: string | null
}

export function skillId(value: unknown): value is number {
  return Number.isSafeInteger(value) && (value as number) > 0 && (value as number) <= 2147483647
}
export function trimSkillText(value: string) {
  return value.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, "")
}
export function validSkillText(value: unknown): value is string {
  return typeof value === "string" && !value.includes("\0") && !/[\uD800-\uDFFF]/u.test(value)
}
/** Chuẩn hóa năm đề nghị mới trong khoảng 0–60; không làm tròn hoặc sửa giá trị lịch sử. */
export function normalizeYears(value: string): string | null | undefined {
  if (value === "") return null
  if (!/^(([0-9]|[1-5][0-9])(\.[0-9])?|60(\.0)?)$/.test(value)) return undefined
  if (!value.includes(".")) return `${value}.0`
  return value
}
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: Record<string, unknown>, keys: string[]) {
  return Object.keys(value).length === keys.length && keys.every((key) => Object.hasOwn(value, key))
}
function text(value: unknown, min = 0, max = Infinity): value is string {
  return validSkillText(value) && [...value].length >= min && [...value].length <= max
}
function date(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$/.test(value) &&
    Number.isFinite(Date.parse(value))
  )
}
function category(value: unknown) {
  return (
    object(value) && exact(value, ["id", "name"]) && skillId(value.id) && text(value.name, 1, 100)
  )
}
function skill(value: unknown) {
  return (
    object(value) &&
    exact(value, ["id", "name", "category"]) &&
    skillId(value.id) &&
    text(value.name, 1, 100) &&
    category(value.category)
  )
}
export function validSkillValues(value: unknown): value is SkillValues {
  return (
    object(value) &&
    exact(value, ["proficiency_level", "years_experience", "note"]) &&
    typeof value.proficiency_level === "string" &&
    Object.hasOwn(skillLevels, value.proficiency_level) &&
    (value.years_experience === null ||
      (typeof value.years_experience === "string" &&
        /^(0|[1-9][0-9]{0,2})\.[0-9]$/.test(value.years_experience))) &&
    (value.note === null || text(value.note))
  )
}
const summaryKeys = [
  "request_id",
  "employee",
  "skill",
  "operation",
  "source",
  "status",
  "version",
  "requested_at",
]
const detailKeys = [
  ...summaryKeys,
  "before_values",
  "proposed_values",
  "current_values",
  "explanation",
  "external_evidence",
  "expert_opinion",
  "requested_by",
  "resolved_by",
  "resolved_at",
  "decision_reason",
]
function summary(value: unknown): value is Record<string, unknown> & SkillRequestSummary {
  if (
    !object(value) ||
    !skillId(value.request_id) ||
    !object(value.employee) ||
    !exact(value.employee, ["employee_id", "employee_code", "fullname", "position"])
  )
    return false
  return (
    skillId(value.employee.employee_id) &&
    text(value.employee.employee_code, 1) &&
    text(value.employee.fullname, 1) &&
    category(value.employee.position) &&
    skill(value.skill) &&
    typeof value.operation === "string" &&
    ["ADD", "UPDATE"].includes(value.operation) &&
    value.source === "MANUAL" &&
    typeof value.status === "string" &&
    Object.hasOwn(skillStatuses, value.status) &&
    skillId(value.version) &&
    date(value.requested_at)
  )
}
function invalid(): never {
  throw new AuthError(0, "INVALID_RESPONSE")
}
export function parseSkillRequestDetail(value: unknown, requestId?: number): SkillRequestDetail {
  if (
    !object(value) ||
    !exact(value, detailKeys) ||
    !summary(value) ||
    (requestId !== undefined && value.request_id !== requestId) ||
    !skillId(value.requested_by) ||
    !(value.before_values === null || validSkillValues(value.before_values)) ||
    !validSkillValues(value.proposed_values) ||
    !(value.current_values === null || validSkillValues(value.current_values)) ||
    !text(value.explanation, 1, 2000) ||
    !(value.external_evidence === null || text(value.external_evidence, 0, 2000)) ||
    !(value.expert_opinion === null || text(value.expert_opinion, 0, 2000))
  )
    invalid()
  if ((value.operation === "ADD") !== (value.before_values === null)) invalid()
  if (value.status === "PENDING") {
    if (
      value.resolved_by !== null ||
      value.resolved_at !== null ||
      value.decision_reason !== null ||
      value.expert_opinion !== null
    )
      invalid()
  } else {
    if (
      !skillId(value.resolved_by) ||
      !date(value.resolved_at) ||
      Date.parse(value.resolved_at) < Date.parse(value.requested_at) ||
      !text(value.decision_reason, 1, 2000)
    )
      invalid()
  }
  return value as unknown as SkillRequestDetail
}
function pageShape(
  value: unknown,
  page: number,
  pageSize: number,
  keys: string[],
): value is Record<string, unknown> & { items: unknown[]; total: number } {
  if (
    !object(value) ||
    !exact(value, keys) ||
    value.page !== page ||
    value.page_size !== pageSize ||
    !Number.isSafeInteger(value.total) ||
    (value.total as number) < 0 ||
    !Array.isArray(value.items)
  )
    return false
  const remaining = Math.max(0, (value.total as number) - (page - 1) * pageSize)
  return value.items.length === Math.min(pageSize, remaining)
}
export function parseSkillRequestPage(value: unknown, query: SkillRequestQuery): SkillRequestPage {
  if (!pageShape(value, query.page, query.pageSize, ["items", "page", "page_size", "total"]))
    invalid()
  const ids = new Set<number>()
  for (const item of value.items) {
    if (
      !object(item) ||
      !exact(item, summaryKeys) ||
      !summary(item) ||
      ids.has(item.request_id) ||
      (query.employeeId !== undefined && item.employee.employee_id !== query.employeeId) ||
      (query.skillId !== undefined && item.skill.id !== query.skillId) ||
      (query.status !== "all" && item.status !== query.status)
    )
      invalid()
    ids.add(item.request_id)
  }
  return value as unknown as SkillRequestPage
}
function pagination(page: number, size: number) {
  return skillId(page) && skillId(size) && size <= 100
}
function normalizedText(value: string, required: boolean) {
  const trimmed = trimSkillText(value)
  return validSkillText(value) && [...trimmed].length <= 2000 && (!required || trimmed.length > 0)
}
export function validateSkillSubmit(input: SubmitSkillInput) {
  if (
    !object(input) ||
    !exact(input, [
      "skill_id",
      "expected_before_values",
      "proposed_values",
      "explanation",
      "external_evidence",
    ])
  )
    return false
  const before = input.expected_before_values
  const proposed = input.proposed_values
  if (
    !skillId(input.skill_id) ||
    !(before === null || validSkillValues(before)) ||
    !validSkillValues(proposed) ||
    (proposed.years_experience !== null &&
      normalizeYears(proposed.years_experience) === undefined) ||
    !normalizedText(input.explanation, true) ||
    !(input.external_evidence === null || normalizedText(input.external_evidence, false))
  )
    return false
  if (
    !(before !== null && proposed.note === before.note) &&
    proposed.note !== null &&
    (!normalizedText(proposed.note, false) || proposed.note !== trimSkillText(proposed.note))
  )
    return false
  if (
    before &&
    before.proficiency_level === proposed.proficiency_level &&
    before.years_experience === proposed.years_experience &&
    before.note === proposed.note
  )
    return false
  return new TextEncoder().encode(JSON.stringify(input)).length <= 65536
}
export function createSkillRequestsApi(fetcher: typeof fetch = fetch) {
  async function request(
    path: string,
    status: number,
    signal?: AbortSignal,
    mutation?: { body: unknown; csrf: string; key?: string },
  ) {
    let requestSignal = AbortSignal.timeout(15000)
    if (signal) requestSignal = AbortSignal.any([signal, requestSignal])
    const headers: Record<string, string> = { Accept: "application/json" }
    const init: RequestInit = {
      method: "GET",
      credentials: "same-origin",
      cache: "no-store",
      redirect: "error",
      signal: requestSignal,
      headers,
    }
    if (mutation) {
      init.method = "POST"
      headers["Content-Type"] = "application/json"
      headers["X-CSRF-Token"] = mutation.csrf
      if (mutation.key) headers["Idempotency-Key"] = mutation.key
      init.body = JSON.stringify(mutation.body)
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
        const body: unknown = await response.json()
        if (object(body) && typeof body.code === "string") code = body.code
      } catch {
        /* Proxy có thể trả body ngoài JSON. */
      }
      throw new AuthError(response.status, code)
    }
    try {
      if (
        response.status !== status ||
        !response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json")
      )
        invalid()
      return (await response.json()) as unknown
    } catch {
      return invalid()
    }
  }
  return {
    async list(query: SkillRequestQuery, signal?: AbortSignal) {
      if (
        !["self", "review"].includes(query.scope) ||
        !["all", ...Object.keys(skillStatuses)].includes(query.status) ||
        !pagination(query.page, query.pageSize) ||
        (query.employeeId !== undefined && !skillId(query.employeeId)) ||
        (query.skillId !== undefined && !skillId(query.skillId))
      )
        throw new AuthError(400, "VALIDATION_ERROR")
      const params = new URLSearchParams({
        scope: query.scope,
        status: query.status,
        page: String(query.page),
        page_size: String(query.pageSize),
      })
      if (query.employeeId !== undefined) params.set("employee_id", String(query.employeeId))
      if (query.skillId !== undefined) params.set("skill_id", String(query.skillId))
      return parseSkillRequestPage(
        await request(`/api/skill-change-requests?${params}`, 200, signal),
        query,
      )
    },
    async detail(scope: SkillScope, id: number, signal?: AbortSignal) {
      if (!["self", "review"].includes(scope) || !skillId(id))
        throw new AuthError(400, "VALIDATION_ERROR")
      return parseSkillRequestDetail(
        await request(`/api/skill-change-requests/${id}?scope=${scope}`, 200, signal),
        id,
      )
    },
    async official(
      employeeId: number,
      query: { page: number; pageSize: number; skillId?: number },
      signal?: AbortSignal,
    ): Promise<OfficialSkillPage> {
      if (
        !skillId(employeeId) ||
        !pagination(query.page, query.pageSize) ||
        (query.skillId !== undefined && !skillId(query.skillId))
      )
        throw new AuthError(400, "VALIDATION_ERROR")
      const params = new URLSearchParams({
        page: String(query.page),
        page_size: String(query.pageSize),
      })
      if (query.skillId !== undefined) params.set("skill_id", String(query.skillId))
      const value = await request(`/api/employees/${employeeId}/skills?${params}`, 200, signal)
      if (
        !pageShape(value, query.page, query.pageSize, [
          "items",
          "page",
          "page_size",
          "total",
          "employee_id",
        ]) ||
        value.employee_id !== employeeId ||
        (query.skillId !== undefined && (query.page !== 1 || value.total > 1))
      )
        invalid()
      const ids = new Set<number>()
      for (const item of value.items) {
        if (
          !object(item) ||
          !exact(item, [
            "employee_skill_id",
            "employee_id",
            "skill",
            "values",
            "approved_by",
            "approved_at",
          ]) ||
          !skillId(item.employee_skill_id) ||
          item.employee_id !== employeeId ||
          !skill(item.skill) ||
          !validSkillValues(item.values) ||
          !skillId(item.approved_by) ||
          !date(item.approved_at)
        )
          invalid()
        const entry = item as unknown as OfficialSkill
        if (
          ids.has(entry.skill.id) ||
          (query.skillId !== undefined && entry.skill.id !== query.skillId)
        )
          invalid()
        ids.add(entry.skill.id)
      }
      return value as unknown as OfficialSkillPage
    },
    async submit(
      employeeId: number,
      input: SubmitSkillInput,
      key: string,
      csrf: string,
      signal?: AbortSignal,
    ) {
      if (
        !skillId(employeeId) ||
        !validateSkillSubmit(input) ||
        !/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(key)
      )
        throw new AuthError(400, "VALIDATION_ERROR")
      const result = parseSkillRequestDetail(
        await request(`/api/employees/${employeeId}/skill-change-requests`, 201, signal, {
          body: input,
          csrf,
          key,
        }),
      )
      if (result.employee.employee_id !== employeeId || result.skill.id !== input.skill_id)
        invalid()
      return result
    },
    async decide(
      id: number,
      decision: "approve" | "reject",
      input: SkillDecisionInput,
      csrf: string,
      signal?: AbortSignal,
    ) {
      if (
        !skillId(id) ||
        !["approve", "reject"].includes(decision) ||
        !skillId(input.expected_request_version) ||
        !normalizedText(input.reason, true) ||
        !(input.expert_opinion === null || normalizedText(input.expert_opinion, false)) ||
        new TextEncoder().encode(JSON.stringify(input)).length > 65536
      )
        throw new AuthError(400, "VALIDATION_ERROR")
      const result = parseSkillRequestDetail(
        await request(`/api/skill-change-requests/${id}/${decision}`, 200, signal, {
          body: input,
          csrf,
        }),
        id,
      )
      let expectedStatus = "APPROVED"
      if (decision === "reject") expectedStatus = "REJECTED"
      if (result.status !== expectedStatus) invalid()
      return result
    },
  }
}
export type SkillRequestsApi = ReturnType<typeof createSkillRequestsApi>
export function skillRequestErrorMessage(error: unknown) {
  if (!(error instanceof AuthError)) return "Chưa kết nối được với hệ thống. Hãy tải lại dữ liệu."
  if (error.status === 401) return "Phiên đã hết hiệu lực. Vui lòng đăng nhập lại."
  if (error.status === 403) return "Quyền hoặc phiên đã thay đổi. Dữ liệu và biểu mẫu đã được đóng."
  if (error.code === "STALE_DATA")
    return "Năng lực chính thức đã thay đổi. Hãy đóng biểu mẫu và đọc lại dữ liệu nền."
  if (error.code === "PENDING_REQUEST_EXISTS")
    return "Kỹ năng này đang có đề nghị chờ xét duyệt. Hãy xem lịch sử."
  if (error.code === "NO_CHANGES") return "Nội dung đề nghị không thay đổi năng lực chính thức."
  if (error.code === "IDEMPOTENCY_CONFLICT" || error.code === "IDEMPOTENCY_KEY_EXPIRED")
    return "Mã lần gửi không còn dùng được. Hãy đối soát lịch sử trước khi tạo đề nghị khác."
  if (error.code === "TARGET_INACTIVE")
    return "Nhân viên đã ngừng hoạt động; chỉ có thể từ chối đề nghị."
  if (error.code === "SELF_REVIEW_FORBIDDEN")
    return "Bạn không thể xét duyệt đề nghị của chính mình."
  if (error.code === "REQUEST_ALREADY_RESOLVED" || error.code === "STALE_REQUEST")
    return "Đề nghị đã thay đổi. Hãy tải lại chi tiết trước khi xử lý."
  if (error.status === 404) return "Không tìm thấy đề nghị hoặc bạn không còn quyền đọc."
  if (error.status === 413)
    return "Dữ liệu vượt 64 KiB. Không cắt dữ liệu nền; cần kiểm tra lại dữ liệu."
  if (error.status === 400) return "Nội dung chưa hợp lệ. Hãy kiểm tra các trường của biểu mẫu."
  return "Dịch vụ tạm thời chưa sẵn sàng. Hãy tải lại dữ liệu để kiểm tra."
}

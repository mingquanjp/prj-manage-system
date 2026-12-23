import { AuthError } from "../session/auth-api.ts"
import {
  skillId,
  skillLevels,
  trimSkillText,
  validSkillText,
} from "../skills/skill-requests-api.ts"
import { validProjectDate, projectStatusLabels } from "../projects/project-api.ts"

export type Person = { employee_id: number; employee_code: string; fullname: string }
export type Requirement = {
  skill_id: number
  skill_name: string
  category_name: string
  required_level: keyof typeof skillLevels
  weight: number
  is_mandatory: boolean
}
export type Spec = {
  description: string
  acceptance_criteria: string
  estimate_hours: string
  priority: "LOW" | "MEDIUM" | "HIGH" | "URGENT"
  planned_start_date: string | null
  planned_end_date: string | null
  requirements: Requirement[]
}
export type Task = {
  task_id: number
  task_code: string
  task_name: string
  project_id: number
  project_code: string
  project_name: string
  project_status: keyof typeof projectStatusLabels
  task_status: string
}
export type ExpectedState = {
  expected_assignment_id: number
  expected_status_history_id: number
}
export type Execution = {
  task: Task
  spec: Spec
  assignment_id: number
  assigned_at: string
  assigned_by: Person
  last_status_history_id: number
  allowed_actions: ("START" | "PAUSE" | "RESUME" | "SUBMIT")[]
}
export type TransitionResult = {
  task_id: number
  assignment_id: number
  task_status: "IN_PROGRESS" | "PAUSED"
  status_history_id: number
  occurred_at: string
}
export type SubmitInput = ExpectedState & { result_summary: string; evidence_links: string[] }
export type Receipt = {
  submission_id: number
  task_id: number
  assignment_id: number
  submitted_at: string
}
export type SubmitOutcome = { receipt: Receipt; idempotent_replay: boolean }
export type Review = {
  result: "ACCEPTED" | "REJECTED"
  reviewed_by: Person
  reviewed_at: string
  comment: string | null
}
export type SubmissionRow = {
  submission_id: number
  task_id: number
  assignment_id: number
  submitted_at: string
  review: Review | null
}
export type LogEntry = {
  timelog_id: number
  assignment_id: number
  work_date: string
  duration_minutes: number
  description: string
  over_daily_limit_reason: string | null
}
export type SubmissionDetail = {
  submission_id: number
  task: Task
  spec: Spec
  assignment_id: number
  submitted_by: Person
  submitted_at: string
  result_summary: string
  evidence_links: string[]
  log_snapshot: { schema_version: 2; logs: LogEntry[] }
  review: Review | null
  can_review: boolean
}
export type ContributionRow = {
  assignment_id: number
  task_id: number
  task_code: string
  task_name: string
  project_id: number
  project_code: string
  project_name: string
  assigned_at: string
  ended_at: string
  end_reason: string
}
export type ContributionDetail = {
  contribution: ContributionRow
  spec: Spec
  assigned_by: Person
  ended_by: Person
}
export type ReviewQueueRow = {
  submission_id: number
  assignment_id: number
  task_id: number
  task_code: string
  task_name: string
  submitted_by: Person
  submitted_at: string
}
export type PageQuery = { page: number; pageSize: number }
export type ContributionQuery = PageQuery & { taskId?: number; projectId?: number }
export type SubmissionQuery = PageQuery & { assignmentId?: number }
export type ReviewQuery = PageQuery & { q?: string; taskId?: number }
export type SubmissionPage = {
  items: SubmissionRow[]
  total: number
  page: number
  page_size: number
}
export type ContributionPage = {
  items: ContributionRow[]
  total: number
  page: number
  page_size: number
}
export type ReviewQueuePage = {
  items: ReviewQueueRow[]
  total: number
  page: number
  page_size: number
}
export type DecisionResult = {
  submission_id: number
  assignment_id: number
  task_id: number
  task_status: "IN_PROGRESS" | "DONE"
  review: Review
}
export class TaskExecutionError extends AuthError {
  readonly fields: Record<string, string>
  constructor(status: number, code: string, fields: Record<string, string> = {}) {
    super(status, code)
    this.fields = fields
  }
}
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: unknown, keys: string[]): value is Record<string, unknown> {
  return (
    object(value) &&
    Object.keys(value).length === keys.length &&
    keys.every((key) => Object.hasOwn(value, key))
  )
}
function invalid(): never {
  throw new TaskExecutionError(0, "INVALID_RESPONSE")
}
function timestamp(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?(?:Z|[+-]\d\d:\d\d)$/.test(value) &&
    Number.isFinite(Date.parse(value))
  )
}
function nullableText(value: unknown): value is string | null {
  return value === null || validSkillText(value)
}
function person(value: unknown): Person {
  if (
    !exact(value, ["employee_id", "employee_code", "fullname"]) ||
    !skillId(value.employee_id) ||
    !validSkillText(value.employee_code) ||
    !validSkillText(value.fullname)
  )
    invalid()
  return value as Person
}
function task(value: unknown): Task {
  if (
    !exact(value, [
      "task_id",
      "task_code",
      "task_name",
      "project_id",
      "project_code",
      "project_name",
      "project_status",
      "task_status",
    ]) ||
    !skillId(value.task_id) ||
    !skillId(value.project_id) ||
    !validSkillText(value.task_code) ||
    !validSkillText(value.task_name) ||
    !validSkillText(value.project_code) ||
    !validSkillText(value.project_name) ||
    typeof value.project_status !== "string" ||
    !Object.hasOwn(projectStatusLabels, value.project_status) ||
    typeof value.task_status !== "string" ||
    ![
      "PENDING_ASSIGNMENT",
      "ASSIGNED",
      "IN_PROGRESS",
      "PAUSED",
      "PENDING_REVIEW",
      "DONE",
      "CLOSED",
      "CANCELLED",
    ].includes(value.task_status)
  )
    invalid()
  return value as Task
}
function spec(value: unknown): Spec {
  if (
    !exact(value, [
      "description",
      "acceptance_criteria",
      "estimate_hours",
      "priority",
      "planned_start_date",
      "planned_end_date",
      "requirements",
    ]) ||
    !validSkillText(value.description) ||
    !validSkillText(value.acceptance_criteria) ||
    typeof value.estimate_hours !== "string" ||
    !/^[0-9]+\.[0-9]{2}$/.test(value.estimate_hours) ||
    typeof value.priority !== "string" ||
    !["LOW", "MEDIUM", "HIGH", "URGENT"].includes(value.priority) ||
    (value.planned_start_date !== null && !validProjectDate(value.planned_start_date)) ||
    (value.planned_end_date !== null && !validProjectDate(value.planned_end_date)) ||
    !Array.isArray(value.requirements) ||
    value.requirements.length === 0
  )
    invalid()
  for (const row of value.requirements) {
    if (
      !exact(row, [
        "skill_id",
        "skill_name",
        "category_name",
        "required_level",
        "weight",
        "is_mandatory",
      ]) ||
      !skillId(row.skill_id) ||
      !validSkillText(row.skill_name) ||
      !validSkillText(row.category_name) ||
      typeof row.required_level !== "string" ||
      !Object.hasOwn(skillLevels, row.required_level) ||
      !Number.isInteger(row.weight) ||
      (row.weight as number) < 1 ||
      (row.weight as number) > 5 ||
      typeof row.is_mandatory !== "boolean"
    )
      invalid()
  }
  if (new Set(value.requirements.map((row) => row.skill_id)).size !== value.requirements.length)
    invalid()
  return value as Spec
}
function review(value: unknown): Review | null {
  if (value === null) return null
  if (
    !exact(value, ["result", "reviewed_by", "reviewed_at", "comment"]) ||
    !["ACCEPTED", "REJECTED"].includes(value.result as string) ||
    !timestamp(value.reviewed_at) ||
    !nullableText(value.comment) ||
    (value.comment !== null && ([...value.comment].length > 2000 || !value.comment)) ||
    (value.result === "REJECTED" && value.comment === null)
  )
    invalid()
  person(value.reviewed_by)
  return value as Review
}
function contribution(value: unknown): ContributionRow {
  if (
    !exact(value, [
      "assignment_id",
      "task_id",
      "task_code",
      "task_name",
      "project_id",
      "project_code",
      "project_name",
      "assigned_at",
      "ended_at",
      "end_reason",
    ]) ||
    !skillId(value.assignment_id) ||
    !skillId(value.task_id) ||
    !skillId(value.project_id) ||
    !validSkillText(value.task_code) ||
    !validSkillText(value.task_name) ||
    !validSkillText(value.project_code) ||
    !validSkillText(value.project_name) ||
    !timestamp(value.assigned_at) ||
    !timestamp(value.ended_at) ||
    !validSkillText(value.end_reason)
  )
    invalid()
  return value as ContributionRow
}
function submissionRow(value: unknown): SubmissionRow {
  if (
    !exact(value, ["submission_id", "task_id", "assignment_id", "submitted_at", "review"]) ||
    !skillId(value.submission_id) ||
    !skillId(value.task_id) ||
    !skillId(value.assignment_id) ||
    !timestamp(value.submitted_at)
  )
    invalid()
  review(value.review)
  return value as SubmissionRow
}
function submission(value: unknown, id: number): SubmissionDetail {
  if (
    !exact(value, [
      "submission_id",
      "task",
      "spec",
      "assignment_id",
      "submitted_by",
      "submitted_at",
      "result_summary",
      "evidence_links",
      "log_snapshot",
      "review",
      "can_review",
    ]) ||
    value.submission_id !== id ||
    !skillId(value.assignment_id) ||
    !timestamp(value.submitted_at) ||
    !validSkillText(value.result_summary) ||
    !Array.isArray(value.evidence_links) ||
    value.evidence_links.length > 10 ||
    !value.evidence_links.every(validEvidenceLink) ||
    typeof value.can_review !== "boolean"
  )
    invalid()
  task(value.task)
  spec(value.spec)
  person(value.submitted_by)
  review(value.review)
  const snapshot = value.log_snapshot
  if (
    !exact(snapshot, ["schema_version", "logs"]) ||
    snapshot.schema_version !== 2 ||
    !Array.isArray(snapshot.logs)
  )
    invalid()
  for (const log of snapshot.logs) {
    if (
      !exact(log, [
        "timelog_id",
        "assignment_id",
        "work_date",
        "duration_minutes",
        "description",
        "over_daily_limit_reason",
      ]) ||
      !skillId(log.timelog_id) ||
      log.assignment_id !== value.assignment_id ||
      !validProjectDate(log.work_date) ||
      !Number.isInteger(log.duration_minutes) ||
      (log.duration_minutes as number) < 1 ||
      (log.duration_minutes as number) > 1440 ||
      !validSkillText(log.description) ||
      !log.description ||
      !nullableText(log.over_daily_limit_reason)
    )
      invalid()
  }
  if (new Set(snapshot.logs.map((row) => row.timelog_id)).size !== snapshot.logs.length) invalid()
  if (value.review !== null && value.can_review) invalid()
  return value as SubmissionDetail
}
function parseReceipt(value: unknown, taskId: number): Receipt {
  if (
    !exact(value, ["submission_id", "task_id", "assignment_id", "submitted_at"]) ||
    !skillId(value.submission_id) ||
    value.task_id !== taskId ||
    !skillId(value.assignment_id) ||
    !timestamp(value.submitted_at)
  )
    invalid()
  return value as Receipt
}
function page(
  value: unknown,
  query: PageQuery,
): { items: unknown[]; total: number; page: number; page_size: number } {
  if (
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
  return value as { items: unknown[]; total: number; page: number; page_size: number }
}
function requireId(id: number) {
  if (!skillId(id)) throw new TaskExecutionError(400, "VALIDATION_ERROR")
}
function pageParams(query: PageQuery) {
  if (!skillId(query.page) || !skillId(query.pageSize) || query.pageSize > 100)
    throw new TaskExecutionError(400, "VALIDATION_ERROR")
  return new URLSearchParams({ page: String(query.page), page_size: String(query.pageSize) })
}
function validateExpected(value: ExpectedState) {
  requireId(value.expected_assignment_id)
  requireId(value.expected_status_history_id)
  return {
    expected_assignment_id: value.expected_assignment_id,
    expected_status_history_id: value.expected_status_history_id,
  }
}
export function validateTaskText(value: string, required = true): string | null {
  const normalized = trimSkillText(value)
  if (!validSkillText(value) || [...normalized].length > 2000 || (required && !normalized))
    throw new TaskExecutionError(400, "VALIDATION_ERROR", { text: "Nhập từ 1 đến 2000 ký tự." })
  if (!normalized) return null
  return normalized
}
export function validEvidenceLink(value: unknown): value is string {
  if (
    !validSkillText(value) ||
    !value ||
    [...value].length > 2048 ||
    /[\p{White_Space}\p{Cc}]/u.test(value) ||
    !/^https?:\/\/[^/?#]+/i.test(value) ||
    /^https?:\/\/[^/?#]*@/i.test(value) ||
    /^https?:\/\/[^/?#]*\\/i.test(value)
  )
    return false
  try {
    const url = new URL(value)
    return (
      ["http:", "https:"].includes(url.protocol) &&
      Boolean(url.hostname) &&
      !url.username &&
      !url.password
    )
  } catch {
    return false
  }
}
export function buildSubmitInput(
  expected: ExpectedState,
  summary: string,
  linksText: string,
): SubmitInput {
  const fields: Record<string, string> = {}
  let resultSummary = ""
  try {
    resultSummary = validateTaskText(summary) ?? ""
  } catch {
    fields.result_summary = "Nhập tóm tắt kết quả từ 1 đến 2000 ký tự."
  }
  const links = linksText.split(/\r?\n/).map(trimSkillText).filter(Boolean)
  if (links.length > 10 || !links.every(validEvidenceLink))
    fields.evidence_links =
      "Nhập tối đa 10 link http/https, mỗi link một dòng và tối đa 2048 ký tự; không kèm tài khoản hoặc khoảng trắng."
  if (Object.keys(fields).length) throw new TaskExecutionError(400, "VALIDATION_ERROR", fields)
  const payload = {
    ...validateExpected(expected),
    result_summary: resultSummary,
    evidence_links: links,
  }
  serializeTaskBody(payload)
  return payload
}
export function serializeTaskBody(value: unknown): string {
  const body = JSON.stringify(value)
  if (new TextEncoder().encode(body).length > 65536)
    throw new TaskExecutionError(413, "PAYLOAD_TOO_LARGE")
  return body
}
export function taskExecutionOutcomeUnknown(error: unknown) {
  return (
    !(error instanceof AuthError) ||
    error.status === 0 ||
    error.code === "COMMIT_OUTCOME_UNKNOWN" ||
    (error.status >= 500 && !["SERVICE_UNAVAILABLE", "INTERNAL_ERROR"].includes(error.code))
  )
}
export function taskExecutionErrorMessage(error: unknown): string {
  if (!(error instanceof AuthError))
    return "Chưa xác nhận được kết quả. Hãy đối soát trước khi thao tác tiếp."
  const messages: Record<string, string> = {
    STALE_TASK: "Công việc đã thay đổi. Hãy tải lại để đối soát trước khi thao tác tiếp.",
    STALE_SUBMISSION: "Lần nộp đang xét đã thay đổi. Hãy tải lại để đối soát.",
    SUBMISSION_ALREADY_REVIEWED: "Lần nộp đã có kết luận. Hãy tải lại để xem kết quả hiện hành.",
    INVALID_TASK_STATE: "Trạng thái hiện tại không cho phép thao tác này.",
    INVALID_PROJECT_STATE: "Dự án chưa ở trạng thái cho phép thực hiện công việc.",
    REFERENCE_CONFLICT: "Thông tin phân công hoặc người phụ trách đã thay đổi. Hãy tải lại.",
    IDEMPOTENCY_CONFLICT: "Yêu cầu không khớp lần nộp trước. Hãy đối soát, không gửi lại.",
    IDEMPOTENCY_KEY_EXPIRED: "Mã đối soát đã hết hạn. Hãy kiểm tra lịch sử, không tự gửi lại.",
    RESULT_NOT_FOUND:
      "Chưa tìm thấy biên nhận; kết quả vẫn chưa xác định. Hãy đối soát lại trước khi thao tác tiếp.",
    COMMIT_OUTCOME_UNKNOWN: "Chưa xác nhận được kết quả lưu. Hãy đối soát trước khi thao tác tiếp.",
    INVALID_RESPONSE: "Chưa đọc được phản hồi hợp lệ. Hãy đối soát trước khi thao tác tiếp.",
    NETWORK_ERROR: "Kết nối bị gián đoạn. Hãy đối soát trước khi thao tác tiếp.",
  }
  if (messages[error.code]) return messages[error.code]
  if (error.status === 401) return "Phiên không còn hiệu lực. Vui lòng đăng nhập lại."
  if (error.status === 403) return "Quyền hoặc phiên đã thay đổi. Nội dung này đã được đóng."
  if (error.status === 404) return "Không tìm thấy nội dung hoặc bạn không còn quyền truy cập."
  if (error.status === 413)
    return "Nội dung vượt giới hạn 64 KiB. Hãy rút ngắn nội dung; hệ thống không tự cắt dữ liệu."
  if (error.status === 400) return "Thông tin chưa hợp lệ. Hãy kiểm tra các trường theo hướng dẫn."
  return "Dịch vụ tạm thời chưa sẵn sàng. Hãy tải lại để kiểm tra."
}

export function createTaskExecutionApi(fetcher: typeof fetch = fetch) {
  async function request(
    path: string,
    signal?: AbortSignal,
    body?: string,
    token?: string,
    key?: string,
    created = false,
  ) {
    const timeout = AbortSignal.timeout(15000)
    const init: RequestInit = {
      credentials: "same-origin",
      cache: "no-store",
      redirect: "error",
      headers: { Accept: "application/json" },
      signal: timeout,
    }
    if (signal) init.signal = AbortSignal.any([signal, timeout])
    if (body !== undefined) {
      init.method = "POST"
      init.body = body
      init.headers = {
        ...init.headers,
        "Content-Type": "application/json",
        "X-CSRF-Token": token ?? "",
      }
      if (key !== undefined) init.headers = { ...init.headers, "Idempotency-Key": key }
    }
    let response: Response
    try {
      response = await fetcher(path, init)
    } catch {
      throw new TaskExecutionError(0, "NETWORK_ERROR")
    }
    if (!response.ok) {
      let code = "HTTP_ERROR"
      const fields: Record<string, string> = {}
      try {
        const value: unknown = await response.json()
        if (
          object(value) &&
          Object.keys(value).every((name) =>
            ["code", "message", "request_id", "fields"].includes(name),
          ) &&
          typeof value.code === "string" &&
          typeof value.message === "string" &&
          typeof value.request_id === "string" &&
          value.request_id.length > 0 &&
          response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json")
        ) {
          code = value.code
          if (object(value.fields))
            for (const name of [
              "reason",
              "comment",
              "result_summary",
              "evidence_links",
              "expected_assignment_id",
              "expected_status_history_id",
              "idempotency_key",
            ]) {
              if (validSkillText(value.fields[name])) fields[name] = value.fields[name]
            }
        }
      } catch {
        /* Lỗi proxy có thể không có JSON; không giữ body thô. */
      }
      throw new TaskExecutionError(response.status, code, fields)
    }
    if (
      (response.status !== 200 && !(created && response.status === 201)) ||
      !response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json")
    )
      invalid()
    try {
      const value: unknown = await response.json()
      if (created && (!object(value) || value.idempotent_replay !== (response.status === 200)))
        invalid()
      return value
    } catch {
      invalid()
    }
  }
  return {
    async execution(taskId: number, signal?: AbortSignal): Promise<Execution> {
      requireId(taskId)
      const value = await request(`/api/my-tasks/${taskId}/execution`, signal)
      if (
        !exact(value, [
          "task",
          "spec",
          "assignment_id",
          "assigned_at",
          "assigned_by",
          "last_status_history_id",
          "allowed_actions",
        ]) ||
        !skillId(value.assignment_id) ||
        !timestamp(value.assigned_at) ||
        !skillId(value.last_status_history_id) ||
        !Array.isArray(value.allowed_actions) ||
        !value.allowed_actions.every((action) =>
          ["START", "PAUSE", "RESUME", "SUBMIT"].includes(action),
        ) ||
        new Set(value.allowed_actions).size !== value.allowed_actions.length
      )
        invalid()
      const row = task(value.task)
      if (row.task_id !== taskId) invalid()
      spec(value.spec)
      person(value.assigned_by)
      return value as Execution
    },
    async transition(
      taskId: number,
      action: "start" | "pause" | "resume",
      expected: ExpectedState,
      token: string,
      reason?: string,
      signal?: AbortSignal,
    ): Promise<TransitionResult> {
      requireId(taskId)
      const body: ExpectedState & { reason?: string } = validateExpected(expected)
      if (action === "pause") body.reason = validateTaskText(reason ?? "") ?? ""
      const value = await request(
        `/api/my-tasks/${taskId}/${action}`,
        signal,
        serializeTaskBody(body),
        token,
      )
      if (
        !exact(value, [
          "task_id",
          "assignment_id",
          "task_status",
          "status_history_id",
          "occurred_at",
        ]) ||
        value.task_id !== taskId ||
        value.assignment_id !== expected.expected_assignment_id ||
        !["IN_PROGRESS", "PAUSED"].includes(value.task_status as string) ||
        !skillId(value.status_history_id) ||
        !timestamp(value.occurred_at)
      )
        invalid()
      return value as TransitionResult
    },
    async submit(
      taskId: number,
      payload: SubmitInput,
      key: string,
      token: string,
      signal?: AbortSignal,
    ): Promise<SubmitOutcome> {
      requireId(taskId)
      if (!validKey(key)) throw new TaskExecutionError(400, "VALIDATION_ERROR")
      const body = buildSubmitInput(
        payload,
        payload.result_summary,
        payload.evidence_links.join("\n"),
      )
      const value = await request(
        `/api/my-tasks/${taskId}/submissions`,
        signal,
        serializeTaskBody(body),
        token,
        key,
        true,
      )
      if (
        !exact(value, ["receipt", "idempotent_replay"]) ||
        typeof value.idempotent_replay !== "boolean"
      )
        invalid()
      const receipt = parseReceipt(value.receipt, taskId)
      if (receipt.assignment_id !== payload.expected_assignment_id) invalid()
      return { receipt, idempotent_replay: value.idempotent_replay }
    },
    async lookup(
      taskId: number,
      key: string,
      token: string,
      signal?: AbortSignal,
    ): Promise<Receipt> {
      requireId(taskId)
      if (!validKey(key)) throw new TaskExecutionError(400, "VALIDATION_ERROR")
      return parseReceipt(
        await request(
          `/api/my-tasks/${taskId}/submission-result`,
          signal,
          serializeTaskBody({ idempotency_key: key }),
          token,
        ),
        taskId,
      )
    },
    async contributions(query: ContributionQuery, signal?: AbortSignal): Promise<ContributionPage> {
      const params = pageParams(query)
      if (query.taskId !== undefined) {
        requireId(query.taskId)
        params.set("task_id", String(query.taskId))
      }
      if (query.projectId !== undefined) {
        requireId(query.projectId)
        params.set("project_id", String(query.projectId))
      }
      const value = page(await request(`/api/my-contributions?${params}`, signal), query)
      const items = value.items.map(contribution)
      if (
        items.some(
          (row) =>
            (query.taskId !== undefined && row.task_id !== query.taskId) ||
            (query.projectId !== undefined && row.project_id !== query.projectId),
        ) ||
        new Set(items.map((row) => row.assignment_id)).size !== items.length
      )
        invalid()
      return { ...value, items }
    },
    async contribution(assignmentId: number, signal?: AbortSignal): Promise<ContributionDetail> {
      requireId(assignmentId)
      const value = await request(`/api/my-contributions/${assignmentId}`, signal)
      if (!exact(value, ["contribution", "spec", "assigned_by", "ended_by"])) invalid()
      const row = contribution(value.contribution)
      if (row.assignment_id !== assignmentId) invalid()
      spec(value.spec)
      person(value.assigned_by)
      person(value.ended_by)
      return value as ContributionDetail
    },
    async submissions(
      taskId: number,
      query: SubmissionQuery,
      signal?: AbortSignal,
    ): Promise<SubmissionPage> {
      requireId(taskId)
      const params = pageParams(query)
      if (query.assignmentId !== undefined) {
        requireId(query.assignmentId)
        params.set("assignment_id", String(query.assignmentId))
      }
      const value = page(await request(`/api/tasks/${taskId}/submissions?${params}`, signal), query)
      const items = value.items.map(submissionRow)
      if (
        items.some(
          (row) =>
            row.task_id !== taskId ||
            (query.assignmentId !== undefined && row.assignment_id !== query.assignmentId),
        ) ||
        new Set(items.map((row) => row.submission_id)).size !== items.length
      )
        invalid()
      return { ...value, items }
    },
    async submission(id: number, signal?: AbortSignal) {
      requireId(id)
      return submission(await request(`/api/task-submissions/${id}`, signal), id)
    },
    async reviews(
      projectId: number,
      query: ReviewQuery,
      signal?: AbortSignal,
    ): Promise<ReviewQueuePage> {
      requireId(projectId)
      const params = pageParams(query)
      const q = trimSkillText(query.q ?? "")
      if (!validSkillText(q) || [...q].length > 150)
        throw new TaskExecutionError(400, "VALIDATION_ERROR")
      if (q) params.set("q", q)
      if (query.taskId !== undefined) {
        requireId(query.taskId)
        params.set("task_id", String(query.taskId))
      }
      const value = page(
        await request(`/api/projects/${projectId}/task-reviews?${params}`, signal),
        query,
      )
      const items = value.items.map((row) => {
        if (
          !exact(row, [
            "submission_id",
            "assignment_id",
            "task_id",
            "task_code",
            "task_name",
            "submitted_by",
            "submitted_at",
          ]) ||
          !skillId(row.submission_id) ||
          !skillId(row.assignment_id) ||
          !skillId(row.task_id) ||
          !validSkillText(row.task_code) ||
          !validSkillText(row.task_name) ||
          !timestamp(row.submitted_at) ||
          (query.taskId !== undefined && row.task_id !== query.taskId)
        )
          invalid()
        person(row.submitted_by)
        return row as ReviewQueueRow
      })
      if (new Set(items.map((row) => row.submission_id)).size !== items.length) invalid()
      return { ...value, items }
    },
    async decide(
      id: number,
      action: "accept" | "request-changes",
      comment: string | null,
      token: string,
      signal?: AbortSignal,
    ): Promise<DecisionResult> {
      requireId(id)
      let body: { reason: string } | { comment: string | null }
      if (action === "request-changes") body = { reason: validateTaskText(comment ?? "") ?? "" }
      else body = { comment: validateTaskText(comment ?? "", false) }
      const value = await request(
        `/api/task-submissions/${id}/${action}`,
        signal,
        serializeTaskBody(body),
        token,
      )
      if (
        !exact(value, ["submission_id", "assignment_id", "task_id", "task_status", "review"]) ||
        value.submission_id !== id ||
        !skillId(value.assignment_id) ||
        !skillId(value.task_id) ||
        !["IN_PROGRESS", "DONE"].includes(value.task_status as string)
      )
        invalid()
      const decision = review(value.review)
      if (
        !decision ||
        (action === "accept" && (decision.result !== "ACCEPTED" || value.task_status !== "DONE")) ||
        (action === "request-changes" &&
          (decision.result !== "REJECTED" || value.task_status !== "IN_PROGRESS"))
      )
        invalid()
      return value as DecisionResult
    },
  }
}
function validKey(value: string) {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(value)
}
export type TaskExecutionApi = ReturnType<typeof createTaskExecutionApi>

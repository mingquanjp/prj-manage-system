import type { SkillRequestQuery } from "./skill-requests-api.ts"

export function skillReviewId(value: string) {
  return (
    /^[1-9]\d*$/.test(value) && Number.isSafeInteger(Number(value)) && Number(value) <= 2147483647
  )
}

export function parseSkillReviewsLocation(search: string) {
  const params = new URLSearchParams(search)
  const allowed = ["status", "employee_id", "skill_id", "page", "page_size", "request_id"]
  if ([...params.keys()].some((key) => !allowed.includes(key) || params.getAll(key).length !== 1))
    return null
  const status = params.get("status") ?? "PENDING"
  if (!["all", "PENDING", "APPROVED", "REJECTED"].includes(status)) return null
  const page = params.get("page") ?? "1"
  const size = params.get("page_size") ?? "20"
  if (!skillReviewId(page) || !skillReviewId(size) || Number(size) > 100) return null
  const query: SkillRequestQuery = {
    scope: "review",
    status: status as SkillRequestQuery["status"],
    page: Number(page),
    pageSize: Number(size),
  }
  const employee = params.get("employee_id")
  const skill = params.get("skill_id")
  const request = params.get("request_id")
  if (employee !== null) {
    if (!skillReviewId(employee)) return null
    query.employeeId = Number(employee)
  }
  if (skill !== null) {
    if (!skillReviewId(skill)) return null
    query.skillId = Number(skill)
  }
  let requestId: number | undefined
  if (request !== null) {
    if (!skillReviewId(request)) return null
    requestId = Number(request)
  }
  return { query, requestId }
}

export function skillReviewsUrl(query: SkillRequestQuery, requestId?: number) {
  const params = new URLSearchParams({
    status: query.status,
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  if (query.employeeId !== undefined) params.set("employee_id", String(query.employeeId))
  if (query.skillId !== undefined) params.set("skill_id", String(query.skillId))
  if (requestId !== undefined) params.set("request_id", String(requestId))
  return `/skill-reviews?${params}`
}

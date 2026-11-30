import test from "node:test"
import assert from "node:assert/strict"
import { AuthError } from "../session/auth-api.ts"
import {
  createSkillRequestsApi,
  parseSkillRequestDetail,
  parseSkillRequestPage,
  type SkillRequestDetail,
  type SkillRequestQuery,
  type SubmitSkillInput,
} from "./skill-requests-api.ts"
const skill = { id: 6, name: "React", category: { id: 2, name: "Giao diện" } }
const values = { proficiency_level: "ADVANCED" as const, years_experience: "0.0", note: null }
const detail: SkillRequestDetail = {
  request_id: 42,
  employee: {
    employee_id: 25,
    employee_code: "EMP000025",
    fullname: "Nhân viên thử",
    position: { id: 1, name: "  Vị trí legacy  " },
  },
  skill,
  operation: "ADD",
  source: "MANUAL",
  status: "PENDING",
  version: 1,
  requested_at: "2026-11-30T09:00:00Z",
  before_values: null,
  proposed_values: values,
  current_values: null,
  explanation: "Giải trình",
  external_evidence: null,
  expert_opinion: null,
  requested_by: 12,
  resolved_by: null,
  resolved_at: null,
  decision_reason: null,
}
const {
  before_values: _before,
  proposed_values: _proposed,
  current_values: _current,
  explanation: _explanation,
  external_evidence: _external,
  expert_opinion: _expert,
  requested_by: _requester,
  resolved_by: _resolver,
  resolved_at: _time,
  decision_reason: _reason,
  ...summary
} = detail
void [
  _before,
  _proposed,
  _current,
  _explanation,
  _external,
  _expert,
  _requester,
  _resolver,
  _time,
  _reason,
]
const query: SkillRequestQuery = { scope: "review", status: "all", page: 1, pageSize: 20 }
const page = { items: [summary], page: 1, page_size: 20, total: 1 }
const input: SubmitSkillInput = {
  skill_id: 6,
  expected_before_values: null,
  proposed_values: values,
  explanation: "Giải trình",
  external_evidence: null,
}
const key = "a0000000-0000-4000-8000-000000000000"
function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}
test("sáu API dùng scope tường minh và IDs riêng, không retry POST; giữ security options", async () => {
  const calls: { url: string; init?: RequestInit }[] = []
  const terminal = {
    ...detail,
    status: "APPROVED",
    resolved_by: 15,
    resolved_at: "2026-11-30T10:00:00Z",
    decision_reason: "Đủ căn cứ",
  }
  const api = createSkillRequestsApi((async (url, init) => {
    const path = String(url)
    calls.push({ url: path, init })
    if (path.startsWith("/api/employees/25/skills"))
      return json({ items: [], page: 1, page_size: 20, total: 0, employee_id: 25 })
    if (path === "/api/employees/25/skill-change-requests") return json(detail, 201)
    if (path.endsWith("/approve")) return json(terminal)
    if (path.endsWith("/reject")) return json({ ...terminal, status: "REJECTED" })
    if (path.startsWith("/api/skill-change-requests?")) return json(page)
    return json(detail)
  }) as typeof fetch)
  await api.official(25, { page: 1, pageSize: 20, skillId: 6 })
  await api.list({ ...query, employeeId: 25, skillId: 6 })
  await api.detail("review", 42)
  await api.submit(25, input, key, "csrf")
  await api.decide(
    42,
    "approve",
    { expected_request_version: 1, reason: "Đủ căn cứ", expert_opinion: null },
    "csrf",
  )
  await api.decide(
    42,
    "reject",
    { expected_request_version: 1, reason: "Chưa đủ căn cứ", expert_opinion: null },
    "csrf",
  )
  assert.equal(calls[0].url, "/api/employees/25/skills?page=1&page_size=20&skill_id=6")
  assert.equal(
    calls[1].url,
    "/api/skill-change-requests?scope=review&status=all&page=1&page_size=20&employee_id=25&skill_id=6",
  )
  assert.equal(calls[2].url, "/api/skill-change-requests/42?scope=review")
  assert.equal(calls.length, 6)
  assert.deepEqual(JSON.parse(String(calls[3].init?.body)), input)
  assert.equal(new Headers(calls[3].init?.headers).get("Idempotency-Key"), key)
  for (const { init } of calls) {
    assert.equal(init?.credentials, "same-origin")
    assert.equal(init?.cache, "no-store")
    assert.equal(init?.redirect, "error")
    for (const header of ["Cookie", "Authorization", "Origin"])
      assert.equal(new Headers(init?.headers).has(header), false)
  }
})
test("DTO strict, legacy position/note, null và decimal giữ nguyên; review không buộc self", () => {
  assert.deepEqual(parseSkillRequestDetail(detail, 42), detail)
  const legacy = {
    ...detail,
    operation: "UPDATE",
    before_values: { ...values, note: "  " + "x".repeat(2100) + "  " },
    proposed_values: {
      ...values,
      proficiency_level: "EXPERT",
      note: "  " + "x".repeat(2100) + "  ",
    },
  }
  assert.deepEqual(parseSkillRequestDetail(legacy), legacy)
  const historicalYears = {
    ...legacy,
    before_values: { ...legacy.before_values, years_experience: "999.9" },
    proposed_values: { ...legacy.proposed_values, years_experience: "999.9" },
    current_values: { ...values, years_experience: "999.9" },
  }
  assert.deepEqual(parseSkillRequestDetail(historicalYears), historicalYears)
  assert.deepEqual(parseSkillRequestPage(page, query), page)
  for (const value of [
    { ...detail, status: ["PENDING"] },
    { ...detail, operation: ["ADD"] },
    { ...detail, proposed_values: { ...values, proficiency_level: ["ADVANCED"] } },
    { ...detail, employee: { ...detail.employee, email: "private" } },
    { ...detail, proposed_values: { ...values, years_experience: 0 } },
    { ...detail, proposed_values: { ...values, years_experience: "0" } },
    { ...detail, resolved_by: 10 },
    { ...detail, source: "CV" },
    { ...detail, proposed_values: { ...values, note: "\ud800" } },
    { ...detail, request_id: 99 },
  ])
    assert.throws(() => parseSkillRequestDetail(value, 42), AuthError)
  assert.throws(() => parseSkillRequestPage(page, { ...query, employeeId: 12 }), AuthError)
  assert.throws(() => parseSkillRequestPage({ ...page, total: 2 }, query), AuthError)
  assert.throws(
    () => parseSkillRequestPage({ ...page, items: [summary, summary], total: 2 }, query),
    AuthError,
  )
})
test("official lookup xác nhận total0/1, reject sai skill/employee và response ngoài allowlist", async () => {
  const official = {
    employee_skill_id: 5,
    employee_id: 25,
    skill,
    values,
    approved_by: 15,
    approved_at: detail.requested_at,
  }
  for (const response of [
    { items: [official], page: 1, page_size: 20, total: 1, employee_id: 25 },
    { items: [], page: 1, page_size: 20, total: 0, employee_id: 25 },
  ]) {
    const api = createSkillRequestsApi((async () => json(response)) as typeof fetch)
    assert.deepEqual(await api.official(25, { page: 1, pageSize: 20, skillId: 6 }), response)
  }
  for (const patch of [
    { total: 2, items: [official, { ...official, employee_skill_id: 6 }] },
    { employee_id: 12 },
    { items: [{ ...official, skill: { ...skill, id: 7 } }] },
    { items: [{ ...official, values: { ...values, years_experience: 0 } }] },
  ]) {
    const api = createSkillRequestsApi((async () =>
      json({
        items: [official],
        page: 1,
        page_size: 20,
        total: 1,
        employee_id: 25,
        ...patch,
      })) as typeof fetch)
    await assert.rejects(api.official(25, { page: 1, pageSize: 20, skillId: 6 }), AuthError)
  }
})
test("client invalid input không POST; 503/network/malformed response không tự replay", async () => {
  let posts = 0
  const api = createSkillRequestsApi((async () => {
    posts++
    return json({ code: "COMMIT_OUTCOME_UNKNOWN" }, 503)
  }) as typeof fetch)
  for (const badKey of [
    key.toUpperCase(),
    key.replace("a", "g"),
    "",
    "a0000000-0000-1000-8000-000000000000",
  ])
    await assert.rejects(api.submit(25, input, badKey, "csrf"), AuthError)
  await assert.rejects(
    api.submit(
      25,
      { ...input, proposed_values: { ...values, years_experience: "1.23" } },
      key,
      "csrf",
    ),
    AuthError,
  )
  assert.equal(posts, 0)
  for (const years of ["60.1", "61.0", "999.9"])
    await assert.rejects(
      api.submit(
        25,
        { ...input, proposed_values: { ...values, years_experience: years } },
        key,
        "csrf",
      ),
      AuthError,
    )
  assert.equal(posts, 0)
  await assert.rejects(
    api.submit(25, input, key, "csrf"),
    (error: unknown) => error instanceof AuthError && error.code === "COMMIT_OUTCOME_UNKNOWN",
  )
  assert.equal(posts, 1)
  const network = createSkillRequestsApi((async () => {
    throw new TypeError("lost")
  }) as typeof fetch)
  await assert.rejects(
    network.submit(25, input, key, "csrf"),
    (error: unknown) => error instanceof AuthError && error.status === 0,
  )
  const malformed = createSkillRequestsApi(
    (async () => new Response("{}", { headers: { "Content-Type": "text/html" } })) as typeof fetch,
  )
  await assert.rejects(malformed.detail("self", 42), AuthError)
})

test("decision không báo thành công khi response còn pending hoặc sai kết quả yêu cầu", async () => {
  const decision = { expected_request_version: 1, reason: "Căn cứ", expert_opinion: null }
  const terminal = {
    ...detail,
    status: "REJECTED",
    resolved_by: 15,
    resolved_at: "2026-11-30T10:00:00Z",
    decision_reason: "Chưa đủ căn cứ",
  }
  for (const body of [detail, terminal]) {
    const api = createSkillRequestsApi((async () => json(body)) as typeof fetch)
    await assert.rejects(
      api.decide(42, "approve", decision, "csrf"),
      (error: unknown) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
    )
  }
})

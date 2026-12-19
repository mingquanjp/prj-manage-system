import test from "node:test"
import assert from "node:assert/strict"
import { AuthError } from "../session/auth-api.ts"
import {
  createProjectApi,
  projectCreateErrors,
  projectCreatePayload,
  validProjectDate,
  type ProjectDraft,
  type ProjectInfo,
} from "./project-api.ts"

function info(): ProjectInfo {
  return {
    project_id: 8,
    project_code: "PST-08",
    project_name: "Dự án kiểm thử",
    start_date: "2026-12-01",
    planned_end_date: "2027-01-31",
    original_start_date: "2026-12-01",
    original_end_date: "2027-01-31",
    priority: "MEDIUM",
    status: "PLANNING",
    pm: { employee_id: 101, employee_code: "EMP000101", fullname: "Quản lý" },
    technical_lead: null,
    progress: { done_or_closed: 0, total_effective: 0, percent: null },
    permissions: { appoint_technical_lead: true, read_structure: true, edit_structure: false },
    description: null,
    note: null,
  }
}
function draft(): ProjectDraft {
  return {
    project_code: "\u0085 Dự án \u2000",
    project_name: "Một dự án",
    pm_employee_id: "101",
    start_date: "2026-12-01",
    planned_end_date: "2027-01-31",
    priority: "MEDIUM",
    description: " ",
    note: "",
  }
}
function response(value: unknown, status = 200) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}

test("project create validates Unicode, real dates and exact allowlist payload without actor/status", () => {
  assert.deepEqual(projectCreatePayload(draft()), {
    project_code: "Dự án",
    project_name: "Một dự án",
    pm_employee_id: 101,
    start_date: "2026-12-01",
    planned_end_date: "2027-01-31",
    priority: "MEDIUM",
    description: null,
    note: null,
  })
  assert.equal(validProjectDate("2026-02-29"), false)
  assert.equal(validProjectDate("2024-02-29"), true)
  assert.equal(validProjectDate("0000-01-01"), false)
  assert.equal(validProjectDate("0001-01-01"), true)
  assert.equal(
    Object.keys(projectCreateErrors({ ...draft(), project_name: "😀".repeat(150) })).length,
    0,
  )
  assert.ok(projectCreateErrors({ ...draft(), project_name: "😀".repeat(151) }).project_name)
  assert.ok(projectCreateErrors({ ...draft(), project_code: "\ud800" }).project_code)
  assert.ok(projectCreateErrors({ ...draft(), description: "a\0" }).description)
  assert.ok(projectCreateErrors({ ...draft(), start_date: "2027-02-01" }).planned_end_date)
  assert.ok(projectCreateErrors({ ...draft(), note: "x".repeat(5001) }).note)
  assert.ok(!projectCreateErrors({ ...draft(), note: "😀".repeat(5000) }).note)
})

test("project adapter sends explicit queries, same-origin no-store and CSRF mutation", async () => {
  const requests: { path: string; init?: RequestInit }[] = []
  const api = createProjectApi(async (path, init) => {
    requests.push({ path: String(path), init })
    return response(info(), 200)
  })
  await api.appoint(8, null, 202, "token")
  assert.equal(requests[0].path, "/api/projects/8")
  assert.equal(requests[0].init?.method, "PATCH")
  assert.equal(requests[0].init?.credentials, "same-origin")
  assert.equal(requests[0].init?.cache, "no-store")
  assert.equal(requests[0].init?.redirect, "error")
  assert.equal(new Headers(requests[0].init?.headers).get("X-CSRF-Token"), "token")
  assert.deepEqual(JSON.parse(String(requests[0].init?.body)), {
    expected_before_values: { technical_lead_employee_id: null },
    changes: { technical_lead_employee_id: 202 },
  })
})

test("candidate picker reads every page, keeps legacy null position, and rejects accidental private fields", async () => {
  const pages: number[] = []
  const api = createProjectApi(async (path) => {
    const url = new URL(String(path), "http://localhost"),
      page = Number(url.searchParams.get("page"))
    pages.push(page)
    const start = (page - 1) * 100,
      items = Array.from({ length: Math.min(100, 101 - start) }, (_, index) => ({
        employee_id: start + index + 1,
        employee_code: `EMP${start + index + 1}`,
        fullname: "Ứng viên",
        position_name: null,
        department_name: null,
        job_level_name: null,
      }))
    return response({ items, total: 101, page, page_size: 100 })
  })
  const candidates = await api.candidates()
  assert.equal(candidates.length, 101)
  assert.deepEqual(pages, [1, 2])
  assert.equal(candidates[100].position_name, null)
  const leaking = createProjectApi(async () =>
    response({
      items: [
        {
          employee_id: 1,
          employee_code: "EMP1",
          fullname: "Một",
          position_name: null,
          department_name: null,
          job_level_name: null,
          email: "private@example.invalid",
        },
      ],
      total: 1,
      page: 1,
      page_size: 100,
    }),
  )
  await assert.rejects(
    leaking.candidates(),
    (error) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
  )
})

test("project projection rejects wrong resource ID, private fields, invalid progress and page shape", async () => {
  for (const value of [
    { ...info(), project_id: 9 },
    { ...info(), phone: "private" },
    { ...info(), progress: { done_or_closed: 0, total_effective: 0, percent: 100 } },
  ]) {
    await assert.rejects(
      createProjectApi(async () => response(value)).detail(8),
      (error) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
    )
  }
  const value = info()
  const summary = { ...value }
  for (const key of ["description", "note", "original_start_date", "original_end_date"] as const)
    delete (summary as Partial<ProjectInfo>)[key]
  const api = createProjectApi(async (path) => {
    const url = new URL(String(path), "http://localhost")
    assert.equal(url.searchParams.get("q"), "%/_")
    assert.equal(url.searchParams.has("status"), false)
    return response({
      items: [summary],
      total: 1,
      page: 1,
      page_size: 20,
      can_create_project: false,
    })
  })
  assert.equal((await api.list({ q: "%/_", page: 1, pageSize: 20 })).items[0].project_id, 8)
})

test("project create accepts Unicode payload and enforces actual 64 KiB before network; errors preserve code", async () => {
  let posted = 0
  const api = createProjectApi(async () => {
    posted++
    return response(info(), 201)
  })
  await api.create(
    projectCreatePayload({ ...draft(), description: "😀".repeat(5000), note: "😀".repeat(5000) }),
    "token",
  )
  assert.equal(posted, 1)
  await assert.rejects(
    api.create({ ...projectCreatePayload(draft()), note: "😀".repeat(20000) }, "token"),
    (error) => error instanceof AuthError && error.status === 413,
  )
  assert.equal(posted, 1)
  const denied = createProjectApi(async () =>
    response({ code: "COMMIT_OUTCOME_UNKNOWN", message: "Không được hiển thị raw message" }, 503),
  )
  await assert.rejects(
    denied.detail(8),
    (error) =>
      error instanceof AuthError &&
      error.status === 503 &&
      error.code === "COMMIT_OUTCOME_UNKNOWN" &&
      error.message !== "Không được hiển thị raw message",
  )
})

test("PM Start sends only expected status with CSRF and rejects wrong result without retry", async () => {
  const sent: { path: string; init?: RequestInit }[] = []
  const result = { project_id: 8, status: "IN_PROGRESS", started_at: "2026-12-13T01:00:00Z" }
  const api = createProjectApi(async (path, init) => {
    sent.push({ path: String(path), init })
    return response(result)
  })
  assert.deepEqual(await api.start(8, "csrf"), result)
  assert.equal(sent[0].path, "/api/projects/8/start")
  assert.equal(sent[0].init?.method, "POST")
  assert.equal(sent[0].init?.credentials, "same-origin")
  assert.equal(sent[0].init?.cache, "no-store")
  assert.equal(new Headers(sent[0].init?.headers).get("X-CSRF-Token"), "csrf")
  assert.deepEqual(JSON.parse(String(sent[0].init?.body)), { expected_status: "PLANNING" })
  await assert.rejects(api.start(0, "csrf"))
  assert.equal(sent.length, 1)
  for (const value of [
    { ...result, project_id: 9 },
    { ...result, status: "PLANNING" },
    { ...result, started_at: "not-a-time" },
    { ...result, actor_id: 101 },
  ]) {
    let calls = 0
    const wrong = createProjectApi(async () => {
      calls++
      return response(value)
    })
    await assert.rejects(
      wrong.start(8, "csrf"),
      (error) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
    )
    assert.equal(calls, 1)
  }
  let posts = 0
  const lost = createProjectApi(async () => {
    posts++
    throw new TypeError("network")
  })
  await assert.rejects(
    lost.start(8, "csrf"),
    (error) => error instanceof AuthError && error.code === "NETWORK_ERROR",
  )
  assert.equal(posts, 1)
})

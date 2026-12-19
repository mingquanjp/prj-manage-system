import test from "node:test"
import assert from "node:assert/strict"
import { AuthError } from "../session/auth-api.ts"
import {
  createMyTasksApi,
  myTasksHref,
  parseMyTasksLocation,
  type MyTaskDetail,
} from "./my-tasks-api.ts"

const query = { q: "", page: 1, pageSize: 20 }
const summary = {
  task_id: 7,
  task_code: "T7",
  task_name: "Kiểm hồ sơ",
  project_id: 8,
  project_code: "P8",
  project_name: "Dự án",
  project_status: "PLANNING" as const,
  task_status: "ASSIGNED",
  assignment_id: 70,
  assigned_at: "2026-12-13T02:00:00Z",
}
const detail: MyTaskDetail = {
  summary,
  spec: {
    task_id: 7,
    project_id: 8,
    task_group_id: 9,
    task_code: "T7",
    task_name: "Kiểm hồ sơ",
    description: null,
    acceptance_criteria: "Đủ các mục đã thống nhất",
    estimate_hours: "2.50",
    priority: "MEDIUM",
    planned_start_date: null,
    planned_end_date: null,
    requirements: [
      { skill_id: 1, skill_name: "Go", required_level: "BASIC", weight: 5, is_mandatory: true },
    ],
  },
  assigned_by: {
    employee_id: 21,
    employee_code: "E21",
    fullname: "Người giao",
    department: null,
    position: null,
    job_level: null,
  },
  execution_available: false,
}
function json(value: unknown, status = 200) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}
function page() {
  return { items: [summary], total: 1, page: 1, page_size: 20 }
}

test("my-tasks URL allowlists owner-safe filters and preserves query when closing detail", () => {
  const parsed = parseMyTasksLocation(
    "?q=%25_&project_id=8&status=ASSIGNED&page=2&page_size=20&task_id=7",
  )!
  assert.equal(parsed.taskId, 7)
  assert.equal(parsed.query.q, "%_")
  assert.equal(parsed.query.projectId, 8)
  assert.equal(
    new URL(myTasksHref(parsed.query), "http://local").searchParams.has("task_id"),
    false,
  )
  for (const search of [
    "?employee_id=2",
    "?task_id=1&task_id=2",
    "?page=0",
    "?page=2147483648",
    "?page_size=101",
    "?status=DONE",
    "?task_id=1.5",
    "?q=%00",
    `?q=${"😀".repeat(101)}`,
  ])
    assert.equal(parseMyTasksLocation(search), undefined, search)
  assert.equal(parseMyTasksLocation("", "#bad"), undefined)
  assert.ok(parseMyTasksLocation(`?q=${"😀".repeat(100)}`))
})
test("list/detail send only GET with same-origin/no-store and retain exact allowed projection", async () => {
  const calls: { path: string; init?: RequestInit }[] = []
  const api = createMyTasksApi(async (path, init) => {
    calls.push({ path: String(path), init })
    if (String(path).startsWith("/api/my-tasks?")) return json(page())
    return json(detail)
  })
  const controller = new AbortController()
  const result = await api.list(
    { ...query, q: "%_", projectId: 8, status: "ASSIGNED" },
    controller.signal,
  )
  assert.equal(result.items[0].project_status, "PLANNING")
  const item = await api.detail(7, controller.signal)
  assert.equal(item.spec.estimate_hours, "2.50")
  assert.equal(item.spec.description, null)
  assert.equal(item.assigned_by.position, null)
  assert.equal(item.execution_available, false)
  const params = new URL(calls[0].path, "http://local").searchParams
  assert.equal(params.get("q"), "%_")
  assert.equal(params.get("project_id"), "8")
  assert.equal(params.has("employee_id"), false)
  assert.equal(calls[1].path, "/api/my-tasks/7")
  for (const call of calls) {
    assert.equal(call.init?.credentials, "same-origin")
    assert.equal(call.init?.cache, "no-store")
    assert.equal(call.init?.body, undefined)
    assert.equal(call.init?.method, undefined)
  }
  controller.abort()
  assert.equal(calls[0].init?.signal?.aborted, true)
})
test("strict DTO rejects private/foreign content and unsupported execution instead of silently rendering it", async () => {
  for (const changed of [
    { ...detail, email: "private@example.invalid" },
    { ...detail, execution_available: true },
    { ...detail, summary: { ...summary, task_id: 10 } },
    { ...detail, summary: { ...summary, task_status: "BAD" } },
    { ...detail, spec: { ...detail.spec, project_id: 11 } },
    { ...detail, spec: { ...detail.spec, task_code: "OTHER" } },
    { ...detail, spec: { ...detail.spec, estimate_hours: 2.5 } },
    { ...detail, assigned_by: { ...detail.assigned_by, phone: "private" } },
    {
      ...detail,
      spec: {
        ...detail.spec,
        requirements: [...detail.spec.requirements, ...detail.spec.requirements],
      },
    },
    {
      ...detail,
      spec: { ...detail.spec, requirements: [{ ...detail.spec.requirements[0], weight: 6 }] },
    },
  ]) {
    const api = createMyTasksApi(async () => json(changed))
    await assert.rejects(
      api.detail(7),
      (error: unknown) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
    )
  }
})
test("page validates count/items, duplicate identity, requested filters and empty page", async () => {
  for (const changed of [
    { ...page(), total: 2 },
    { ...page(), items: [summary, summary], total: 2 },
    { ...page(), items: [{ ...summary, phone: "private" }] },
    { ...page(), page: 2 },
  ])
    await assert.rejects(
      createMyTasksApi(async () => json(changed)).list(query),
      (error: unknown) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
    )
  await assert.rejects(createMyTasksApi(async () => json(page())).list({ ...query, projectId: 9 }))
  await assert.rejects(
    createMyTasksApi(async () => json(page())).list({ ...query, status: "PAUSED" }),
  )
  const empty = await createMyTasksApi(async () =>
    json({ items: [], total: 1, page: 2, page_size: 20 }),
  ).list({ ...query, page: 2 })
  assert.deepEqual(empty.items, [])
})
test("HTTP/network/media failures stay errors without retry or leaking provider messages", async () => {
  for (const status of [401, 403, 404, 503]) {
    let calls = 0
    const api = createMyTasksApi(async () => {
      calls++
      return json({ code: "NOT_FOUND", message: "raw database payload" }, status)
    })
    await assert.rejects(
      api.detail(7),
      (error: unknown) =>
        error instanceof AuthError &&
        error.status === status &&
        !error.message.includes("database"),
    )
    assert.equal(calls, 1)
  }
  await assert.rejects(
    createMyTasksApi(async () => json({ code: "private provider content" }, 503)).detail(7),
    (error: unknown) =>
      error instanceof AuthError &&
      error.code === "HTTP_ERROR" &&
      !error.message.includes("provider"),
  )
  await assert.rejects(
    createMyTasksApi(async () => new Response("html", { status: 200 })).detail(7),
  )
  await assert.rejects(
    createMyTasksApi(async () => {
      throw new Error("private network")
    }).detail(7),
    (error: unknown) => error instanceof AuthError && error.code === "NETWORK_ERROR",
  )
  let calls = 0
  const api = createMyTasksApi(async () => {
    calls++
    return json(page())
  })
  await assert.rejects(api.list({ ...query, pageSize: 101 }))
  await assert.rejects(api.detail(0))
  assert.equal(calls, 0)
})

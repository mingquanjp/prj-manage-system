import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import { createMyTasksResource } from "./my-tasks-resource.ts"
import type { MyTasksApi, MyTaskDetail, MyTasksPage } from "./my-tasks-api.ts"
const query = { q: "", page: 1, pageSize: 20 }
const summary = {
  task_id: 7,
  task_code: "T7",
  task_name: "Công việc",
  project_id: 8,
  project_code: "P8",
  project_name: "Dự án",
  project_status: "PLANNING" as const,
  task_status: "ASSIGNED",
  assignment_id: 70,
  assigned_at: "2026-12-13T02:00:00Z",
}
const page: MyTasksPage = { items: [summary], total: 1, page: 1, page_size: 20 }
const detail: MyTaskDetail = {
  summary,
  spec: {
    task_id: 7,
    project_id: 8,
    task_group_id: 9,
    task_code: "T7",
    task_name: "Công việc",
    description: null,
    acceptance_criteria: "Đủ",
    estimate_hours: "2.50",
    priority: "MEDIUM",
    planned_start_date: null,
    planned_end_date: null,
    requirements: [
      { skill_id: 1, skill_name: "Go", required_level: "BASIC", weight: 1, is_mandatory: false },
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
async function setup(overrides: Partial<MyTasksApi> = {}) {
  let principal: Principal = {
      user_id: 1,
      employee_id: 101,
      employee_code: "E101",
      fullname: "Nhân viên",
      must_change_password: false,
      system_roles: [],
    },
    meError = false
  const session = createAuthSession({
    me: async () => {
      if (meError) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return principal
    },
    csrf: async () => "token",
    login: async () => principal,
    logout: async () => {},
    changePassword: async () => {},
  })
  await session.check()
  const api: MyTasksApi = { list: async () => page, detail: async () => detail, ...overrides }
  const resource = createMyTasksResource(api, session),
    disconnect = resource.connect()
  return {
    api,
    session,
    resource,
    disconnect,
    failMe: () => {
      meError = true
    },
    change: (patch: Partial<Principal>) => {
      principal = { ...principal, ...patch }
    },
  }
}
function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => {
    resolve = done
  })
  return { promise, resolve }
}
test("list and detail are independent; close preserves page and read-only project state", async () => {
  const context = await setup()
  await context.resource.load(query)
  await context.resource.loadDetail(7)
  assert.equal(context.resource.getSnapshot().detail?.summary.project_status, "PLANNING")
  context.resource.closeDetail()
  assert.equal(context.resource.getSnapshot().detail, undefined)
  assert.equal(context.resource.getSnapshot().page?.total, 1)
  context.api.detail = async () => ({
    ...detail,
    summary: { ...summary, project_status: "IN_PROGRESS" },
  })
  await context.resource.loadDetail(7)
  assert.equal(context.resource.getSnapshot().detail?.execution_available, false)
  assert.equal(context.resource.getSnapshot().detail?.summary.task_status, "ASSIGNED")
  context.disconnect()
})
test("own404 clears detail without denying the own list, and503 never restores the prior task", async () => {
  const context = await setup()
  await context.resource.load(query)
  await context.resource.loadDetail(7)
  for (const status of [404, 503]) {
    context.api.detail = async () => {
      throw new AuthError(status, "NOT_FOUND")
    }
    await context.resource.loadDetail(9)
    assert.equal(context.resource.getSnapshot().detail, undefined)
    assert.equal(context.resource.getSnapshot().detailPhase, "error")
    assert.equal(context.resource.getSnapshot().page?.total, 1)
    assert.equal(context.resource.getSnapshot().denied, false)
  }
  context.disconnect()
})
test("403 clears all data and aborts pending detail before me503; old response cannot restore PII", async () => {
  const late = deferred<MyTaskDetail>()
  let signal: AbortSignal | undefined
  const context = await setup({
    detail: async (_id, s) => {
      signal = s
      return late.promise
    },
  })
  await context.resource.load(query)
  const pending = context.resource.loadDetail(7)
  context.failMe()
  context.api.list = async () => {
    throw new AuthError(403, "PASSWORD_CHANGE_REQUIRED")
  }
  await context.resource.load(query)
  assert.equal(signal?.aborted, true)
  assert.equal(context.resource.getSnapshot().page, undefined)
  assert.equal(context.resource.getSnapshot().detail, undefined)
  assert.equal(context.resource.getSnapshot().denied, true)
  late.resolve(detail)
  await pending
  assert.equal(context.resource.getSnapshot().detail, undefined)
  context.disconnect()
})
test("new query and detail close discard in-flight responses even if provider ignores abort", async () => {
  const late = deferred<MyTasksPage>(),
    later = deferred<MyTaskDetail>()
  let first = true,
    signal: AbortSignal | undefined
  const context = await setup({
    list: async () => {
      if (first) {
        first = false
        return late.promise
      }
      return { ...page, items: [], total: 0 }
    },
    detail: async (_id, s) => {
      signal = s
      return later.promise
    },
  })
  const old = context.resource.load(query)
  await context.resource.load({ ...query, q: "new" })
  late.resolve(page)
  await old
  assert.equal(context.resource.getSnapshot().page?.total, 0)
  const pending = context.resource.loadDetail(7)
  context.resource.closeDetail()
  assert.equal(signal?.aborted, true)
  later.resolve(detail)
  await pending
  assert.equal(context.resource.getSnapshot().detail, undefined)
  context.disconnect()
})
test("limited, new identity and signed-out session remove data and reject late detail", async () => {
  for (const patch of [{ must_change_password: true }, { user_id: 2, employee_id: 202 }]) {
    const late = deferred<MyTaskDetail>(),
      context = await setup({ detail: async () => late.promise })
    await context.resource.load(query)
    const pending = context.resource.loadDetail(7)
    context.change(patch)
    await context.session.refresh()
    assert.equal(context.resource.getSnapshot().page, undefined)
    late.resolve(detail)
    await pending
    assert.equal(context.resource.getSnapshot().detail, undefined)
    context.disconnect()
  }
  const context = await setup()
  await context.resource.load(query)
  await context.session.logout()
  assert.equal(context.resource.getSnapshot().page, undefined)
  context.disconnect()
})

test("own404 of a listed task invalidates the page; closing cannot expose the old row", async () => {
  const context = await setup()
  await context.resource.load(query)
  await context.resource.loadDetail(7)
  context.api.detail = async () => {
    throw new AuthError(404, "NOT_FOUND")
  }
  await context.resource.loadDetail(7)
  context.resource.closeDetail()
  const state = context.resource.getSnapshot()
  assert.equal(state.detail, undefined)
  assert.equal(state.page, undefined)
  assert.equal(state.phase, "error")
  assert.match(state.message, /tải lại danh sách/)
  assert.equal(state.denied, false)
  context.api.list = async () => ({ ...page, items: [], total: 0 })
  await context.resource.load(query)
  assert.equal(context.resource.getSnapshot().page?.total, 0)
  context.disconnect()
})
test("own404 invalidates an in-flight list so its stale snapshot cannot restore a removed task", async () => {
  const late = deferred<MyTasksPage>()
  let signal: AbortSignal | undefined
  const context = await setup()
  await context.resource.load(query)
  context.api.list = async (_query, s) => {
    signal = s
    return late.promise
  }
  const refreshing = context.resource.load(query)
  context.api.detail = async () => {
    throw new AuthError(404, "NOT_FOUND")
  }
  await context.resource.loadDetail(7)
  assert.equal(signal?.aborted, true)
  late.resolve(page)
  await refreshing
  context.resource.closeDetail()
  assert.equal(context.resource.getSnapshot().page, undefined)
  assert.equal(context.resource.getSnapshot().phase, "error")
  context.disconnect()
})

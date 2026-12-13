import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import { createPersonnelResource } from "./personnel-resource.ts"
import type { PersonnelApi, PersonnelDetail, PersonnelPage } from "./personnel-api.ts"
const query = { q: "", page: 1, pageSize: 20 }
const person = {
  employee_id: 7,
  employee_code: "E7",
  fullname: "Nhân sự",
  department: null,
  position: null,
  job_level: null,
}
const load = { open_task_count: 0, estimate_hours: "0.00", open_project_count: 0 }
const page: PersonnelPage = { items: [{ person, load }], total: 1, page: 1, page_size: 20 }
const detail: PersonnelDetail = {
  person,
  load,
  skills: { items: [], total: 0, page: 1, page_size: 20 },
  execution_history_available: false,
  cv_available: false,
}
async function setup(overrides: Partial<PersonnelApi> = {}) {
  let principal: Principal = {
      user_id: 1,
      employee_id: 101,
      employee_code: "E101",
      fullname: "PM",
      must_change_password: false,
      system_roles: [],
    },
    meError = false,
    denied = 0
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
  const api: PersonnelApi = {
    list: async () => page,
    detail: async () => detail,
    pickers: async () => ({ departments: [], positions: [], skills: [] }),
    ...overrides,
  }
  const resource = createPersonnelResource(api, session, () => {
    denied++
  })
  const disconnect = resource.connect()
  return {
    api,
    resource,
    session,
    disconnect,
    denied: () => denied,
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
test("read-only directory resource loads pure PM data and detail skill pagination separately", async () => {
  const reads: number[] = []
  const context = await setup({
    detail: async (_id, p) => {
      reads.push(p)
      return { ...detail, skills: { ...detail.skills, page: p } }
    },
  })
  await context.resource.load(query)
  await context.resource.loadDetail(7, 2)
  assert.equal(context.resource.getSnapshot().page?.total, 1)
  assert.equal(context.resource.getSnapshot().detail?.skills.page, 2)
  context.resource.closeDetail()
  assert.equal(context.resource.getSnapshot().detail, undefined)
  assert.equal(context.resource.getSnapshot().page?.total, 1)
  assert.deepEqual(reads, [2])
  context.disconnect()
})
test("403 clears list/detail/pickers before me503; late GET cannot restore data", async () => {
  const late = deferred<PersonnelDetail>()
  let signal: AbortSignal | undefined
  const context = await setup({
    detail: async (_id, _p, _size, s) => {
      signal = s
      return late.promise
    },
  })
  await context.resource.load(query)
  await context.resource.loadPickers()
  const reading = context.resource.loadDetail(7)
  context.failMe()
  context.api.list = async () => {
    throw new AuthError(403, "FORBIDDEN")
  }
  await context.resource.load(query)
  const state = context.resource.getSnapshot()
  assert.equal(state.page, undefined)
  assert.equal(state.detail, undefined)
  assert.equal(state.pickers, undefined)
  assert.equal(state.denied, true)
  assert.equal(context.denied(), 1)
  assert.equal(signal?.aborted, true)
  late.resolve(detail)
  await reading
  assert.equal(context.resource.getSnapshot().detail, undefined)
  await context.session.check()
  assert.equal(context.resource.getSnapshot().page, undefined)
  context.disconnect()
})
test("same-session new query discards older list response; close detail aborts old read", async () => {
  const late = deferred<PersonnelPage>(),
    later = deferred<PersonnelDetail>()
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
    detail: async (_id, _p, _s, s) => {
      signal = s
      return later.promise
    },
  })
  const old = context.resource.load(query)
  await context.resource.load({ ...query, q: "new" })
  late.resolve(page)
  await old
  assert.equal(context.resource.getSnapshot().page?.total, 0)
  const opening = context.resource.loadDetail(7)
  context.resource.closeDetail()
  assert.equal(signal?.aborted, true)
  later.resolve(detail)
  await opening
  assert.equal(context.resource.getSnapshot().detail, undefined)
  context.disconnect()
})
test("limited or account change clears projections and late reads", async () => {
  for (const patch of [{ must_change_password: true }, { user_id: 2, employee_id: 202 }]) {
    const late = deferred<PersonnelDetail>(),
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
})
test("404 clears previous person without denying directory; 503 stays a read error", async () => {
  let fail = false
  const context = await setup({
    detail: async () => {
      if (fail) throw new AuthError(404, "NOT_FOUND")
      return detail
    },
  })
  await context.resource.load(query)
  await context.resource.loadDetail(7)
  fail = true
  await context.resource.loadDetail(8)
  assert.equal(context.resource.getSnapshot().detail, undefined)
  assert.equal(context.resource.getSnapshot().denied, false)
  assert.equal(context.resource.getSnapshot().page?.total, 1)
  context.api.list = async () => {
    throw new AuthError(503, "SERVICE_UNAVAILABLE")
  }
  await context.resource.load(query)
  assert.equal(context.resource.getSnapshot().page, undefined)
  assert.equal(context.resource.getSnapshot().phase, "error")
  context.disconnect()
})

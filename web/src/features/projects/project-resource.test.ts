import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import { createProjectDetailResource, createProjectListResource } from "./project-resource.ts"
import type { ProjectApi, ProjectInfo, ProjectQuery } from "./project-api.ts"

const query: ProjectQuery = { q: "", page: 1, pageSize: 20 }
function project(patch: Partial<ProjectInfo> = {}): ProjectInfo {
  return {
    project_id: 8,
    project_code: "PST-8",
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
    ...patch,
  }
}
async function setup(overrides: Partial<ProjectApi> = {}) {
  let principal: Principal = {
    user_id: 1,
    employee_id: 101,
    employee_code: "EMP000101",
    fullname: "Người kiểm thử",
    must_change_password: false,
    system_roles: ["DIRECTOR"],
  }
  let meError = false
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
  const api: ProjectApi = {
    list: async (q) => ({
      items: [project()],
      total: 1,
      page: q.page,
      page_size: q.pageSize,
      can_create_project: principal.system_roles.includes("DIRECTOR"),
    }),
    detail: async () => project(),
    candidates: async () =>
      [101, 202].map((id) => ({
        employee_id: id,
        employee_code: `EMP${id}`,
        fullname: "Ứng viên",
        position_name: null,
        department_name: null,
        job_level_name: null,
      })),
    create: async () => project(),
    appoint: async () => project(),
    ...overrides,
  }
  return {
    api,
    session,
    change: (patch: Partial<Principal>) => {
      principal = { ...principal, ...patch }
    },
    failMe: () => {
      meError = true
    },
  }
}
function fill(resource: ReturnType<typeof createProjectListResource>) {
  resource.editDraft({
    project_code: "NEW",
    project_name: "Dự án mới",
    pm_employee_id: "101",
    start_date: "2026-12-01",
    planned_end_date: "2027-01-31",
  })
}

test("create is one deliberate mutation, cancel does not POST and refresh preserves draft", async () => {
  let posts = 0
  const ctx = await setup({
    create: async (input, csrf) => {
      posts++
      assert.equal(csrf, "token")
      assert.equal(input.project_code, "NEW")
      return project()
    },
  })
  const resource = createProjectListResource(ctx.api, ctx.session),
    disconnect = resource.connect()
  await resource.load(query)
  await resource.openCreate()
  fill(resource)
  await resource.load(query, { reconcile: false })
  assert.equal(resource.getSnapshot().editor?.project_code, "NEW")
  resource.closeCreate()
  assert.equal(posts, 0)
  await resource.openCreate()
  fill(resource)
  assert.equal((await resource.save())?.project_id, 8)
  assert.equal(posts, 1)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
})

test("lost create response locks submit even after automatic GET; manual GET reconciles without replay", async () => {
  let posts = 0
  const ctx = await setup({
    create: async () => {
      posts++
      throw new AuthError(0, "NETWORK_ERROR")
    },
  })
  const resource = createProjectListResource(ctx.api, ctx.session),
    disconnect = resource.connect()
  await resource.load(query)
  await resource.openCreate()
  fill(resource)
  await resource.save()
  await resource.save()
  assert.equal(posts, 1)
  assert.equal(resource.getSnapshot().mustReload, true)
  await resource.load(query, { reconcile: false })
  assert.equal(resource.getSnapshot().mustReload, true)
  await resource.load(query)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(posts, 1)
  disconnect()
})

test("losing Director clears full list and active create draft", async () => {
  const ctx = await setup()
  const resource = createProjectListResource(ctx.api, ctx.session),
    disconnect = resource.connect()
  await resource.load(query)
  await resource.openCreate()
  fill(resource)
  ctx.change({ system_roles: [] })
  await ctx.session.refresh()
  assert.equal(resource.getSnapshot().page, undefined)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().denied, true)
  disconnect()
})

test("appointment holds null before and user selection through background refresh, including PM self", async () => {
  let fresh = project(),
    sent: unknown
  const ctx = await setup({
    detail: async () => fresh,
    appoint: async (id, before, candidate, csrf) => {
      sent = { id, before, candidate, csrf }
      return fresh
    },
  })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  await resource.load()
  await resource.openAppointment()
  resource.editAppointment("101")
  fresh = project({
    technical_lead: { employee_id: 202, employee_code: "EMP202", fullname: "Người mới" },
  })
  await resource.load({ reconcile: false })
  assert.deepEqual(resource.getSnapshot().editor, { before: null, candidate: "101" })
  await resource.saveAppointment()
  assert.deepEqual(sent, { id: 8, before: null, candidate: 101, csrf: "token" })
  disconnect()
})

test("project access denial clears project and draft before me 503", async () => {
  let reject = false
  const ctx = await setup({
    detail: async () => {
      if (reject) throw new AuthError(403, "FORBIDDEN")
      return project()
    },
  })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  await resource.load()
  await resource.openAppointment()
  resource.editAppointment("202")
  ctx.failMe()
  reject = true
  await resource.load()
  assert.equal(resource.getSnapshot().project, undefined)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().denied, true)
  disconnect()
})

test("fresh project capability loss clears appointment while keeping allowed project info", async () => {
  let fresh = project()
  const ctx = await setup({ detail: async () => fresh })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  await resource.load()
  await resource.openAppointment()
  resource.editAppointment("202")
  fresh = project({
    permissions: { appoint_technical_lead: false, read_structure: false, edit_structure: false },
  })
  await resource.load({ reconcile: false })
  assert.equal(resource.getSnapshot().project?.permissions.read_structure, false)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
})

test("stale and unknown appointment require explicit GET and never replay PATCH", async () => {
  for (const error of [
    new AuthError(409, "STALE_DATA"),
    new AuthError(503, "COMMIT_OUTCOME_UNKNOWN"),
  ]) {
    let patches = 0
    const ctx = await setup({
      appoint: async () => {
        patches++
        throw error
      },
    })
    const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
      disconnect = resource.connect()
    await resource.load()
    await resource.openAppointment()
    resource.editAppointment("202")
    await resource.saveAppointment()
    await resource.saveAppointment()
    assert.equal(patches, 1)
    assert.equal(resource.getSnapshot().mustReload, true)
    await resource.load({ reconcile: false })
    assert.equal(resource.getSnapshot().mustReload, true)
    await resource.load()
    assert.equal(resource.getSnapshot().editor, undefined)
    assert.equal(patches, 1)
    disconnect()
  }
})

test("404 and changed session remove the resource immediately; late GET cannot restore private data", async () => {
  let resolve: (value: ProjectInfo) => void = () => {}
  const pending = new Promise<ProjectInfo>((done) => {
    resolve = done
  })
  const ctx = await setup({ detail: async () => pending })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  const reading = resource.load()
  ctx.change({ user_id: 2, employee_id: 202 })
  await ctx.session.refresh()
  resolve(project())
  await reading
  assert.equal(resource.getSnapshot().project, undefined)
  disconnect()
  const deniedCtx = await setup({
    detail: async () => {
      throw new AuthError(404, "NOT_FOUND")
    },
  })
  const deniedResource = createProjectDetailResource(deniedCtx.api, deniedCtx.session, 8)
  await deniedResource.load()
  assert.equal(deniedResource.getSnapshot().denied, true)
  assert.equal(deniedResource.getSnapshot().project, undefined)
})

test("a closed picker response cannot populate a newly opened appointment editor", async () => {
  let resolve: (value: Awaited<ReturnType<ProjectApi["candidates"]>>) => void = () => {}
  const pending = new Promise<Awaited<ReturnType<ProjectApi["candidates"]>>>((done) => {
    resolve = done
  })
  let reads = 0
  const ctx = await setup({
    candidates: async () => {
      reads++
      if (reads === 1) return pending
      return []
    },
  })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  await resource.load()
  const first = resource.openAppointment()
  resource.closeAppointment()
  await resource.openAppointment()
  resolve([
    {
      employee_id: 202,
      employee_code: "EMP202",
      fullname: "Phản hồi cũ",
      position_name: null,
      department_name: null,
      job_level_name: null,
    },
  ])
  await first
  assert.deepEqual(resource.getSnapshot().candidates, [])
  disconnect()
})

test("temporary background GET failure keeps appointment before and draft but blocks PATCH until fresh GET", async () => {
  let fail = false,
    patches = 0
  const ctx = await setup({
    detail: async () => {
      if (fail) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return project()
    },
    appoint: async () => {
      patches++
      return project()
    },
  })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  await resource.load()
  await resource.openAppointment()
  resource.editAppointment("202")
  fail = true
  await resource.load({ reconcile: false })
  assert.deepEqual(resource.getSnapshot().editor, { before: null, candidate: "202" })
  assert.equal(resource.getSnapshot().project?.project_id, 8)
  assert.equal(resource.getSnapshot().phase, "error")
  await resource.saveAppointment()
  assert.equal(patches, 0)
  fail = false
  await resource.load({ reconcile: false })
  await resource.saveAppointment()
  assert.equal(patches, 1)
  disconnect()
})

test("pending refresh blocks appointment and stale GET cannot overwrite committed PTCM", async () => {
  let resolve: (value: ProjectInfo) => void = () => {},
    reads = 0,
    patches = 0
  const pending = new Promise<ProjectInfo>((done) => {
    resolve = done
  })
  const saved = project({
    technical_lead: { employee_id: 202, employee_code: "EMP202", fullname: "PTCM mới" },
  })
  const ctx = await setup({
    detail: async () => {
      reads++
      if (reads === 2) return pending
      return project()
    },
    appoint: async () => {
      patches++
      return saved
    },
  })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  await resource.load()
  await resource.openAppointment()
  resource.editAppointment("202")
  const refresh = resource.load({ reconcile: false })
  await resource.saveAppointment()
  assert.equal(patches, 0)
  resolve(project())
  await refresh
  await resource.saveAppointment()
  assert.equal(patches, 1)
  assert.equal(resource.getSnapshot().project?.technical_lead?.employee_id, 202)
  disconnect()
})

test("candidate retry preserves edited fields and appointment before snapshot", async () => {
  let failing = true
  const ctx = await setup({
    candidates: async () => {
      if (failing) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return [
        {
          employee_id: 101,
          employee_code: "EMP101",
          fullname: "Quản lý",
          position_name: null,
          department_name: null,
          job_level_name: null,
        },
      ]
    },
  })
  const list = createProjectListResource(ctx.api, ctx.session),
    disconnectList = list.connect()
  await list.load(query)
  await list.openCreate()
  fill(list)
  assert.equal(list.getSnapshot().candidatePhase, "error")
  failing = false
  await list.reloadCandidates()
  assert.equal(list.getSnapshot().editor?.project_code, "NEW")
  assert.equal(list.getSnapshot().candidatePhase, "ready")
  const detail = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnectDetail = detail.connect()
  failing = true
  await detail.load()
  await detail.openAppointment()
  detail.editAppointment("101")
  failing = false
  await detail.reloadCandidates()
  assert.deepEqual(detail.getSnapshot().editor, { before: null, candidate: "101" })
  disconnectList()
  disconnectDetail()
})

test("no-op appointment reports unchanged; busy or limited session cannot send mutation", async () => {
  const lead = { employee_id: 101, employee_code: "EMP101", fullname: "PM kiêm PTCM" }
  let patches = 0
  const ctx = await setup({
    detail: async () => project({ technical_lead: lead }),
    appoint: async (_id, before, candidate) => {
      patches++
      assert.equal(before, 101)
      assert.equal(candidate, 101)
      return project({ technical_lead: lead })
    },
  })
  const resource = createProjectDetailResource(ctx.api, ctx.session, 8),
    disconnect = resource.connect()
  await resource.load()
  await resource.openAppointment()
  await resource.saveAppointment()
  assert.equal(patches, 1)
  assert.match(resource.getSnapshot().message, /không thay đổi/)
  await resource.openAppointment()
  ctx.change({ must_change_password: true, system_roles: [] })
  await ctx.session.refresh()
  await resource.saveAppointment()
  assert.equal(patches, 1)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
})

test("losing Director without editor drops privileged list and ignores in-flight list response", async () => {
  let resolve: (value: Awaited<ReturnType<ProjectApi["list"]>>) => void = () => {},
    reads = 0
  const pending = new Promise<Awaited<ReturnType<ProjectApi["list"]>>>((done) => {
    resolve = done
  })
  const page = { items: [project()], total: 1, page: 1, page_size: 20, can_create_project: true }
  const ctx = await setup({
    list: async () => {
      reads++
      if (reads === 2) return pending
      return page
    },
  })
  const resource = createProjectListResource(ctx.api, ctx.session),
    disconnect = resource.connect()
  await resource.load(query)
  const reading = resource.load(query, { reconcile: false })
  ctx.change({ system_roles: [] })
  await ctx.session.refresh()
  resolve(page)
  await reading
  assert.equal(resource.getSnapshot().page, undefined)
  assert.equal(resource.getSnapshot().denied, true)
  disconnect()
})

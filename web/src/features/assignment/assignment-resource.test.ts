import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type AuthApi, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import type { ProjectApi, ProjectInfo } from "../projects/project-api.ts"
import type { StructureApi, ServerTaskSummary } from "../projects/structure-api.ts"
import type { CatalogApi } from "../organization/catalog-api.ts"
import {
  AssignmentError,
  type AssignmentApi,
  type AssignmentCandidate,
  type AssignmentContext,
  type AssignmentDraftItem,
  type AssignmentPreview,
  type AssignmentResult,
} from "./assignment-api.ts"
import { createAssignmentResource } from "./assignment-resource.ts"
const principal: Principal = {
  user_id: 22,
  employee_id: 7,
  employee_code: "PTCM007",
  fullname: "Phụ trách",
  system_roles: [],
  must_change_password: false,
}
const load = { open_task_count: 1, estimate_hours: "8.00", open_project_count: 1 }
const candidate: AssignmentCandidate = {
  person: {
    employee_id: 8,
    employee_code: "NV008",
    fullname: "Người nhận",
    department: null,
    position: null,
    job_level: null,
  },
  skills: [
    {
      skill_id: 4,
      skill_name: "Go",
      required_level: "BASIC",
      is_mandatory: true,
      official_level: "BASIC",
      years_experience: "0.0",
      meets_level: true,
    },
  ],
  skill_fingerprint: "b".repeat(64),
  requires_override: false,
  load,
}
const task: ServerTaskSummary = {
  task_id: 1,
  project_id: 3,
  task_group_id: 2,
  group_name: "Nhóm",
  task_code: "CV01",
  task_name: "Công việc",
  estimate_hours: "2.00",
  priority: "MEDIUM",
  status: "PENDING_ASSIGNMENT",
  planned_start_date: null,
  planned_end_date: null,
  spec_frozen: false,
}
function context(id = 1): AssignmentContext {
  return {
    spec: {
      task_id: id,
      project_id: 3,
      task_group_id: 2,
      task_code: `CV${id}`,
      task_name: "Công việc",
      description: "Đầu ra",
      acceptance_criteria: "Đủ nội dung",
      estimate_hours: "2.00",
      priority: "MEDIUM",
      planned_start_date: null,
      planned_end_date: null,
      requirements: [
        { skill_id: 4, skill_name: "Go", required_level: "BASIC", weight: 1, is_mandatory: true },
      ],
    },
    spec_fingerprint: "a".repeat(64),
    can_assign: true,
    blocked_reason: null,
    current_assignment: null,
  }
}
const project = {
  project_id: 3,
  project_code: "PR03",
  project_name: "Dự án",
  status: "PLANNING",
  technical_lead: { employee_id: 7, employee_code: "PTCM007", fullname: "Phụ trách" },
} as ProjectInfo
const result: AssignmentResult = {
  project_id: 3,
  items: [{ assignment_id: 10, task_id: 1, employee_id: 8, assigned_at: "2026-12-13T00:00:00Z" }],
  committed_at: "2026-12-13T00:00:00Z",
  replayed: false,
}
function preview(items: AssignmentDraftItem[]): AssignmentPreview {
  return {
    project_id: 3,
    people: [
      {
        employee_id: 8,
        current_load: load,
        added_task_count: items.length,
        added_estimate_hours: "2.00",
        projected_load: { open_task_count: 2, estimate_hours: "10.00", open_project_count: 1 },
      },
    ],
    items: items.map((row) => ({
      task_id: row.task_id,
      employee_id: row.employee_id,
      requires_override: false,
      override_reason_provided: row.adjust_reason !== null,
      skills: candidate.skills,
    })),
    observed_at: "2026-12-13T00:00:00Z",
  }
}
function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => {
    resolve = done
  })
  return { promise, resolve }
}
async function setup(
  overrides: Partial<AssignmentApi> = {},
  deps: {
    projects?: Partial<ProjectApi>
    structure?: Partial<StructureApi>
    catalog?: Partial<CatalogApi>
  } = {},
) {
  let actor = principal
  let failMe = false
  let keys = 0
  let accessDenied = 0
  const confirmations: { body: string; key: string }[] = []
  const session = createAuthSession({
    me: async () => {
      if (failMe) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return actor
    },
    csrf: async () => "csrf",
  } as unknown as AuthApi)
  await session.check()
  const api: AssignmentApi = {
    context: async (_project, id) => context(id),
    candidates: async (_project, _task, query) => ({
      items: [candidate],
      total: 1,
      page: query.page,
      page_size: query.pageSize,
    }),
    preview: async (_project, body) =>
      preview((JSON.parse(body) as { items: AssignmentDraftItem[] }).items),
    confirm: async (_project, body, key) => {
      confirmations.push({ body, key })
      return result
    },
    lookup: async () => ({ ...result, replayed: true }),
    ...overrides,
  }
  const projects = { detail: async () => project, ...deps.projects } as unknown as ProjectApi
  const structure = {
    tasks: async (_id: number, query: { page: number; pageSize: number }) => ({
      items: [task],
      total: 1,
      page: query.page,
      page_size: query.pageSize,
    }),
    allGroups: async () => [],
    allSkills: async () => [],
    ...deps.structure,
  } as unknown as StructureApi
  const catalog = {
    list: async (_kind: string, _q: string, page: number, pageSize: number) => ({
      items: [],
      pagination: { page, page_size: pageSize, total: 0 },
    }),
    ...deps.catalog,
  } as unknown as CatalogApi
  const resource = createAssignmentResource(api, session, 3, {
    projects,
    structure,
    catalog,
    onAccessDenied: () => {
      accessDenied++
    },
    newKey: () => {
      keys++
      return "a0000000-0000-4000-8000-000000000001"
    },
  })
  const disconnect = resource.connect()
  await resource.load()
  return {
    resource,
    session,
    disconnect,
    confirmations,
    keys: () => keys,
    accessDenied: () => accessDenied,
    failMe: () => {
      failMe = true
    },
    actor: (value: Principal) => {
      actor = value
    },
  }
}
async function choose(resource: ReturnType<typeof createAssignmentResource>, id = 1) {
  resource.selectTasks([id])
  await resource.loadCandidates(id, { q: "", page: 1, pageSize: 20 })
  resource.chooseCandidate(resource.getSnapshot().candidates!.items[0])
}

test("selection starts empty, preserves20 across pages and rejects21 without truncation", async () => {
  const { resource } = await setup(
    {},
    {
      structure: {
        tasks: async (_id, query) => {
          let ids = Array.from({ length: 20 }, (_, n) => n + 1)
          if (query.page === 2) ids = [21]
          return {
            items: ids.map((id) => ({ ...task, task_id: id })),
            total: 21,
            page: query.page,
            page_size: query.pageSize,
          }
        },
      },
    },
  )
  assert.equal(resource.getSnapshot().selections.length, 0)
  resource.selectTasks(Array.from({ length: 20 }, (_, n) => n + 1))
  await resource.loadTasks({ q: "", page: 2, pageSize: 20 })
  resource.selectTasks([21])
  assert.deepEqual(
    resource.getSnapshot().selections.map((row) => row.context.spec.task_id),
    Array.from({ length: 20 }, (_, n) => n + 1),
  )
  assert.match(resource.getSnapshot().message, /tối đa 20/)
  assert.equal(resource.applyTaskFilter({ q: "khác", page: 1, pageSize: 20 }), false)
  assert.equal(resource.getSnapshot().taskQuery.q, "")
  assert.equal(resource.getSnapshot().selections.length, 20)
})
test("cannot select status-only task when server context says ineligible", async () => {
  const { resource } = await setup({
    context: async () => ({ ...context(), can_assign: false, blocked_reason: "SPEC_FROZEN" }),
  })
  resource.selectTasks([1])
  assert.equal(resource.getSnapshot().selections.length, 0)
})
test("preview reads entire batch without confirming and edits invalidate preview", async () => {
  const { resource, confirmations, keys } = await setup()
  await choose(resource)
  await resource.preview()
  assert.equal(resource.getSnapshot().preview?.people[0].projected_load.estimate_hours, "10.00")
  assert.equal(confirmations.length, 0)
  assert.equal(keys(), 0)
  resource.setReason(1, "Căn cứ")
  assert.equal(resource.getSnapshot().preview, undefined)
  await resource.confirm()
  assert.equal(confirmations.length, 0)
  await resource.preview()
  await resource.confirm()
  assert.equal(confirmations.length, 1)
  assert.equal(keys(), 1)
  assert.equal(resource.getSnapshot().result?.items[0].assignment_id, 10)
  assert.equal(resource.getSnapshot().selections.length, 0)
})
test("mandatory gap permits preview but requires task-specific Unicode reason at confirmation", async () => {
  const missing = { ...candidate, requires_override: true }
  const { resource, confirmations } = await setup({
    candidates: async (_p, _t, query) => ({
      items: [missing],
      total: 1,
      page: query.page,
      page_size: query.pageSize,
    }),
  })
  await choose(resource)
  await resource.preview()
  await resource.confirm()
  assert.equal(confirmations.length, 0)
  assert.match(resource.getSnapshot().message, /giải thích/)
  resource.setReason(1, `\u0085 ${"😀".repeat(2000)} \u0085`)
  await resource.preview()
  await resource.confirm()
  assert.equal([...JSON.parse(confirmations[0].body).items[0].adjust_reason].length, 2000)
})
test("refresh and exact off-page lookup never replace snapshot or existing reason", async () => {
  const queries: unknown[] = []
  let changed = false
  const { resource } = await setup({
    context: async () => {
      const value = context()
      if (changed) value.spec_fingerprint = "c".repeat(64)
      return value
    },
    candidates: async (_p, _t, query) => {
      queries.push(query)
      if (query.employeeId)
        return {
          items: [{ ...candidate, skill_fingerprint: "c".repeat(64) }],
          total: 1,
          page: 1,
          page_size: query.pageSize,
        }
      if (changed) return { items: [], total: 0, page: query.page, page_size: query.pageSize }
      return { items: [candidate], total: 1, page: 1, page_size: query.pageSize }
    },
  })
  await choose(resource)
  resource.setReason(1, "Giữ nháp")
  changed = true
  await resource.load()
  await resource.loadCandidates(1, { q: "không khớp", page: 1, pageSize: 20 })
  assert.deepEqual(queries.at(-1), { q: "", page: 1, pageSize: 20, employeeId: 8 })
  const row = resource.getSnapshot().selections[0]
  assert.equal(row.context.spec_fingerprint, "a".repeat(64))
  assert.equal(row.candidate?.skill_fingerprint, "b".repeat(64))
  assert.equal(row.reason, "Giữ nháp")
  assert.match(resource.getSnapshot().selectedCandidateMessage, /đã đổi/)
})
test("changing person clears the prior person's reason", async () => {
  const other = { ...candidate, person: { ...candidate.person, employee_id: 9 } }
  const { resource } = await setup({
    candidates: async (_p, _t, query) => ({
      items: [candidate, other],
      total: 2,
      page: query.page,
      page_size: query.pageSize,
    }),
  })
  await choose(resource)
  resource.setReason(1, "Lý do cho người đầu")
  resource.chooseCandidate(resource.getSnapshot().candidates!.items[1])
  assert.equal(resource.getSnapshot().selections[0].reason, "")
})
test("lost confirmation response freezes draft and lookup404 stays unknown; manual resend uses exact payload/key", async () => {
  const sent: { body: string; key: string }[] = []
  const { resource, keys } = await setup({
    confirm: async (_p, body, key) => {
      sent.push({ body, key })
      if (sent.length === 1) throw new AssignmentError(0, "NETWORK_ERROR")
      return result
    },
    lookup: async () => {
      throw new AssignmentError(404, "RESULT_NOT_FOUND")
    },
  })
  await choose(resource)
  await resource.preview()
  await resource.confirm()
  assert.equal(resource.getSnapshot().unknown, true)
  resource.discard()
  resource.setReason(1, "Không được thay")
  await resource.confirm()
  await resource.preview()
  assert.equal(sent.length, 1)
  assert.equal(resource.getSnapshot().selections[0].reason, "")
  await resource.lookup()
  assert.equal(resource.getSnapshot().unknown, true)
  assert.equal(resource.getSnapshot().result, undefined)
  await resource.retrySame()
  assert.equal(sent.length, 2)
  assert.deepEqual(sent[1], sent[0])
  assert.equal(keys(), 1)
  assert.equal(resource.getSnapshot().result?.items[0].assignment_id, 10)
})
test("commit unknown can resolve by lookup without another confirmation", async () => {
  let sends = 0
  const { resource } = await setup({
    confirm: async () => {
      sends++
      throw new AssignmentError(503, "COMMIT_OUTCOME_UNKNOWN")
    },
  })
  await choose(resource)
  await resource.preview()
  await resource.confirm()
  await resource.lookup()
  assert.equal(sends, 1)
  assert.equal(resource.getSnapshot().unknown, false)
  assert.equal(resource.getSnapshot().result?.replayed, true)
})
test("known stale failure keeps draft blocked and only matching error items, not false success", async () => {
  const { resource } = await setup({
    confirm: async () => {
      throw new AssignmentError(409, "STALE_DATA", [
        { index: 0, task_id: 1, code: "STALE_DATA" },
        { index: 0, task_id: 999, code: "STALE_DATA" },
      ])
    },
  })
  await choose(resource)
  await resource.preview()
  await resource.confirm()
  assert.equal(resource.getSnapshot().unknown, false)
  assert.equal(resource.getSnapshot().blocked, true)
  assert.equal(resource.getSnapshot().result, undefined)
  assert.deepEqual(resource.getSnapshot().errors, [{ index: 0, task_id: 1, code: "STALE_DATA" }])
  resource.discard()
  assert.equal(resource.getSnapshot().blocked, false)
  assert.equal(resource.getSnapshot().selections.length, 0)
})
test("403 clears privileged data before failing me, and ignores an old candidate response", async () => {
  const pending = deferred<Awaited<ReturnType<AssignmentApi["candidates"]>>>()
  let forbid = false
  const { resource, failMe } = await setup(
    { candidates: async () => pending.promise },
    {
      catalog: {
        list: async (_kind, _q, page, pageSize) => {
          if (forbid) throw new AssignmentError(403, "FORBIDDEN")
          return { items: [], pagination: { page, page_size: pageSize, total: 0 } }
        },
      },
    },
  )
  resource.selectTasks([1])
  const waiting = resource.loadCandidates(1, { q: "", page: 1, pageSize: 20 })
  failMe()
  forbid = true
  await resource.loadOptions()
  assert.equal(resource.getSnapshot().denied, true)
  assert.equal(resource.getSnapshot().project, undefined)
  assert.equal(resource.getSnapshot().selections.length, 0)
  pending.resolve({ items: [candidate], total: 1, page: 1, page_size: 20 })
  await waiting
  assert.equal(resource.getSnapshot().candidates, undefined)
  assert.equal(resource.getSnapshot().denied, true)
})
test("limited/changed user and project responsibility loss clear all selections", async () => {
  const first = await setup()
  await choose(first.resource)
  first.actor({ ...principal, must_change_password: true })
  await first.session.refresh()
  assert.equal(first.resource.getSnapshot().selections.length, 0)
  assert.equal(first.resource.getSnapshot().denied, true)
  let lead = 7
  const second = await setup(
    {},
    {
      projects: {
        detail: async () => ({
          ...project,
          technical_lead: { employee_id: lead, employee_code: "PTCM", fullname: "Phụ trách" },
        }),
      },
    },
  )
  await choose(second.resource)
  lead = 9
  await second.resource.load()
  assert.equal(second.resource.getSnapshot().project, undefined)
  assert.equal(second.resource.getSnapshot().selections.length, 0)
})
test("department/position pickers load all pages", async () => {
  const requests: string[] = []
  const { resource } = await setup(
    {},
    {
      catalog: {
        list: async (kind, _q, page, pageSize) => {
          requests.push(`${kind}:${page}`)
          let ids = Array.from({ length: 100 }, (_, n) => n + 1)
          if (page === 2) ids = [101]
          return {
            items: ids.map((id) => ({ id, name: `Mục ${id}` })),
            pagination: { page, page_size: pageSize, total: 101 },
          }
        },
      },
    },
  )
  assert.equal(resource.getSnapshot().departments.length, 101)
  assert.equal(resource.getSnapshot().positions.length, 101)
  assert.ok(requests.includes("departments:2"))
  assert.ok(requests.includes("positions:2"))
})

test("PST tasks404 conceals revoked access: clear unknown draft/key and late candidates before me503", async () => {
  let hidden = false
  let waiting = false
  let lookups = 0
  let confirmations = 0
  const pending = deferred<Awaited<ReturnType<AssignmentApi["candidates"]>>>()
  const fixture = await setup(
    {
      candidates: async (_p, _t, query) => {
        if (waiting) return pending.promise
        return { items: [candidate], total: 1, page: query.page, page_size: query.pageSize }
      },
      confirm: async () => {
        confirmations++
        throw new AssignmentError(503, "COMMIT_OUTCOME_UNKNOWN")
      },
      lookup: async () => {
        lookups++
        return result
      },
    },
    {
      structure: {
        tasks: async (_project, query) => {
          if (hidden) throw new AssignmentError(404, "NOT_FOUND")
          return { items: [task], total: 1, page: query.page, page_size: query.pageSize }
        },
      },
    },
  )
  const { resource } = fixture
  await choose(resource)
  resource.setReason(1, "Nháp ngoài quyền cần dọn")
  await resource.preview()
  await resource.confirm()
  assert.equal(resource.getSnapshot().unknown, true)
  waiting = true
  const lateRead = resource.loadCandidates(1, { q: "", page: 1, pageSize: 20 })
  fixture.failMe()
  hidden = true
  await resource.loadTasks()
  assert.equal(fixture.accessDenied(), 1)
  assert.equal(resource.getSnapshot().denied, true)
  assert.equal(resource.getSnapshot().project, undefined)
  assert.equal(resource.getSnapshot().preview, undefined)
  assert.equal(resource.getSnapshot().selections.length, 0)
  assert.equal(resource.getSnapshot().candidates, undefined)
  assert.equal(resource.getSnapshot().unknown, false)
  pending.resolve({ items: [candidate], total: 1, page: 1, page_size: 20 })
  await lateRead
  assert.equal(resource.getSnapshot().candidates, undefined)
  await resource.lookup()
  await resource.retrySame()
  assert.equal(lookups, 0)
  assert.equal(confirmations, 1)
})

test("project404 clears both professional snapshots and notifies the parent resource", async () => {
  let hidden = false
  const fixture = await setup(
    {},
    {
      projects: {
        detail: async () => {
          if (hidden) throw new AssignmentError(404, "NOT_FOUND")
          return project
        },
      },
    },
  )
  await choose(fixture.resource)
  await fixture.resource.preview()
  hidden = true
  fixture.failMe()
  await fixture.resource.load()
  assert.equal(fixture.accessDenied(), 1)
  assert.equal(fixture.resource.getSnapshot().denied, true)
  assert.equal(fixture.resource.getSnapshot().project, undefined)
  assert.deepEqual(fixture.resource.getSnapshot().tasks, [])
  assert.deepEqual(fixture.resource.getSnapshot().selections, [])
  assert.equal(fixture.resource.getSnapshot().preview, undefined)
})

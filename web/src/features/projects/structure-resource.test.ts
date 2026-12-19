import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type AuthApi, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import { createStructureResource } from "./structure-resource.ts"
import {
  taskDraft,
  type ServerTaskDetail,
  type StructureApi,
  type StructureProject,
} from "./structure-api.ts"
const project: StructureProject = {
  project_id: 3,
  start_date: "2026-12-01",
  planned_end_date: "2026-12-31",
  status: "PLANNING",
  permissions: { read_structure: true, edit_structure: true, appoint_technical_lead: false },
}
const query = { q: "", page: 1, pageSize: 20 }
const group = {
  task_group_id: 22,
  project_id: 3,
  group_name: "Nhóm ngoài trang",
  description: null,
}
function detail(): ServerTaskDetail {
  return {
    task_id: 17,
    project_id: 3,
    task_group_id: 22,
    group_name: group.group_name,
    task_code: "T-01",
    task_name: "Công việc kiểm thử",
    description: "Đầu ra gốc",
    acceptance_criteria: "Tiêu chí gốc",
    estimate_hours: "8.00",
    priority: "HIGH",
    status: "PENDING_ASSIGNMENT",
    planned_start_date: null,
    planned_end_date: null,
    spec_frozen: false,
    original_start_date: null,
    original_end_date: null,
    first_assigned_at: null,
    requirements: [
      {
        task_req_id: 9,
        skill_id: 2,
        skill_name: "Go",
        category_id: 1,
        category_name: "Backend",
        required_level: "INTERMEDIATE",
        weight: 3,
        is_mandatory: false,
      },
    ],
  }
}
async function setup(overrides: Partial<StructureApi> = {}) {
  let actor: Principal = {
    user_id: 11,
    employee_id: 111,
    employee_code: "EMP000111",
    fullname: "Người kiểm thử",
    system_roles: [],
    must_change_password: false,
  }
  let failMe = false,
    refreshCount = 0
  const session = createAuthSession({
    me: async () => {
      if (failMe) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return actor
    },
    csrf: async () => "csrf",
  } as unknown as AuthApi)
  await session.check()
  const api: StructureApi = {
    groups: async () => ({ items: [group], total: 1, page: 1, page_size: 20 }),
    tasks: async (input) => {
      assert.equal(input, 3)
      return { items: [detail()], total: 1, page: 1, page_size: 20 }
    },
    detail: async () => detail(),
    allGroups: async () => [group],
    allSkills: async () => [{ id: 2, name: "Go", category: { id: 1, name: "Backend" } }],
    saveGroup: async (_projectId, values) => ({ ...group, ...values }),
    saveTask: async () => detail(),
    ...overrides,
  }
  const resource = createStructureResource(api, session, project, () => {
    refreshCount++
  })
  const disconnect = resource.connect()
  await resource.load(query)
  return {
    resource,
    session,
    disconnect,
    failMe: () => {
      failMe = true
    },
    changeActor: () => {
      actor = { ...actor, user_id: 12, employee_id: 112 }
    },
    refreshCount: () => refreshCount,
  }
}
test("opening task fetches current detail and all pickers before before/draft are built", async () => {
  const calls: string[] = []
  const { resource, disconnect } = await setup({
    detail: async () => {
      calls.push("detail")
      return detail()
    },
    allGroups: async () => {
      calls.push("groups")
      return [group]
    },
    allSkills: async () => {
      calls.push("skills")
      return [{ id: 2, name: "Go", category: { id: 1, name: "Backend" } }]
    },
  })
  await resource.openTask(17)
  assert.equal(calls.at(-3), "detail")
  const editor = resource.getSnapshot().editor
  assert.equal(editor?.kind, "task")
  if (editor?.kind === "task") {
    assert.equal(editor.before?.task_group_id, 22)
    assert.equal(editor.draft.task_group_id, 22)
  }
  disconnect()
})
test("same-session refresh keeps existing before and draft; cancel never saves", async () => {
  let writes = 0
  const { resource, session, disconnect } = await setup({
    saveTask: async () => {
      writes++
      return detail()
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp chưa lưu" })
  await session.refresh()
  await resource.load(query)
  const editor = resource.getSnapshot().editor
  assert.equal(editor?.kind, "task")
  if (editor?.kind === "task") {
    assert.equal(editor.draft.description, "Nháp chưa lưu")
    assert.equal(editor.before?.description, "Đầu ra gốc")
  }
  resource.closeEditor()
  assert.equal(writes, 0)
  disconnect()
})
test("unknown save locks repeated submit until manual GET reconciliation", async () => {
  let writes = 0,
    reads = 0
  const { resource, disconnect } = await setup({
    saveTask: async () => {
      writes++
      throw new AuthError(503, "COMMIT_OUTCOME_UNKNOWN")
    },
    tasks: async () => {
      reads++
      return { items: [detail()], total: 1, page: 1, page_size: 20 }
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nội dung mới" })
  assert.equal(await resource.save(query), false)
  assert.equal(resource.getSnapshot().mustReload, true)
  await resource.save(query)
  assert.equal(writes, 1)
  await resource.reconcile(query)
  assert.equal(reads, 2)
  assert.equal(writes, 1)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
})
test("stale response preserves draft without rebasing before and prevents overwrite", async () => {
  let writes = 0
  const { resource, disconnect } = await setup({
    saveTask: async () => {
      writes++
      throw new AuthError(409, "STALE_DATA")
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp" })
  await resource.save(query)
  const editor = resource.getSnapshot().editor
  assert.equal(resource.getSnapshot().mustReload, true)
  if (editor?.kind === "task") {
    assert.equal(editor.before?.description, "Đầu ra gốc")
    assert.equal(editor.draft.description, "Nháp")
  }
  await resource.save(query)
  assert.equal(writes, 1)
  disconnect()
})
test("forbidden clears all structure and draft before a failing me request", async () => {
  const { resource, session, failMe, disconnect, refreshCount } = await setup({
    saveTask: async () => {
      throw new AuthError(403, "FORBIDDEN")
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp bí mật" })
  failMe()
  await resource.save(query)
  await new Promise<void>((resolve) => setImmediate(resolve))
  assert.equal(resource.getSnapshot().denied, true)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().tasks, undefined)
  assert.equal(resource.getSnapshot().groups, undefined)
  assert.equal(session.getSnapshot().phase, "unavailable")
  assert.equal(refreshCount(), 1)
  disconnect()
})
test("loss of edit capability discards draft and requires fresh reads while retaining PM read", async () => {
  let writes = 0
  const { resource, disconnect } = await setup({
    saveTask: async () => {
      writes++
      return detail()
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp" })
  resource.setProject({
    ...project,
    permissions: { ...project.permissions, edit_structure: false },
  })
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().tasks, undefined)
  await resource.openTask(17)
  await resource.save(query)
  assert.equal(writes, 0)
  await resource.load(query)
  assert.equal(resource.getSnapshot().tasks?.items.length, 1)
  disconnect()
})
test("read capability loss and changed session discard pending GET responses", async () => {
  let resolve: (value: ServerTaskDetail) => void = () => {}
  const pending = new Promise<ServerTaskDetail>((done) => {
    resolve = done
  })
  const { resource, session, changeActor, disconnect } = await setup({
    detail: async () => pending,
  })
  const loading = resource.loadDetail(17)
  changeActor()
  await session.refresh()
  resolve(detail())
  await loading
  assert.equal(resource.getSnapshot().detail, undefined)
  assert.equal(resource.getSnapshot().tasks, undefined)
  disconnect()
})
test("404 detail clears structure and editor while project permission is being verified", async () => {
  let missing = false
  const { resource, disconnect } = await setup({
    detail: async () => {
      if (missing) throw new AuthError(404, "NOT_FOUND")
      return detail()
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp" })
  missing = true
  await resource.loadDetail(17)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().detail, undefined)
  assert.equal(resource.getSnapshot().tasks, undefined)
  assert.equal(resource.getSnapshot().groups, undefined)
  assert.equal(resource.getSnapshot().denied, true)
  disconnect()
})
test("frozen detail never opens editor and unchanged draft produces no mutation", async () => {
  let frozen = true,
    writes = 0
  const { resource, disconnect } = await setup({
    detail: async () => ({ ...detail(), spec_frozen: frozen }),
    saveTask: async () => {
      writes++
      return detail()
    },
  })
  await resource.openTask(17)
  assert.equal(resource.getSnapshot().editor, undefined)
  frozen = false
  await resource.openTask(17)
  assert.deepEqual((resource.getSnapshot().editor as { draft: unknown }).draft, taskDraft(detail()))
  assert.equal(await resource.save(query), false)
  assert.equal(writes, 0)
  assert.match(resource.getSnapshot().editorMessage, /Không có thay đổi/)
  disconnect()
})
test("group filter cannot reference a group from another project", async () => {
  const { resource, disconnect } = await setup()
  await resource.load({ ...query, groupId: 99 })
  assert.equal(resource.getSnapshot().tasks, undefined)
  assert.match(resource.getSnapshot().message, /không thuộc dự án/)
  disconnect()
})
test("unknown lock survives closing the form and reopens only after successful manual GET", async () => {
  const { resource, disconnect } = await setup({
    saveTask: async () => {
      throw new AuthError(0, "NETWORK_ERROR")
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp" })
  await resource.save(query)
  resource.closeEditor()
  assert.equal(resource.getSnapshot().mustReload, true)
  await resource.openTask(17)
  resource.openGroup()
  assert.equal(resource.getSnapshot().editor, undefined)
  await resource.reconcile(query)
  assert.equal(resource.getSnapshot().mustReload, false)
  await resource.openTask(17)
  assert.equal(resource.getSnapshot().editor?.kind, "task")
  disconnect()
})
test("GET started before mutation cannot replace post-commit detail", async () => {
  let resolve: (value: ServerTaskDetail) => void = () => {}
  const pending = new Promise<ServerTaskDetail>((done) => {
    resolve = done
  })
  let reads = 0
  const { resource, disconnect } = await setup({
    detail: async () => {
      reads++
      if (reads === 1) return detail()
      return pending
    },
  })
  await resource.openTask(17)
  const staleRead = resource.loadDetail(17)
  resource.editTask({ description: "Mới" })
  await resource.save(query)
  resolve({ ...detail(), description: "Cũ" })
  await staleRead
  assert.equal(resource.getSnapshot().detail, undefined)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
})
test("list GET 503 in same session keeps draft and original before", async () => {
  let fail = false
  const { resource, disconnect } = await setup({
    tasks: async () => {
      if (fail) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return { items: [detail()], total: 1, page: 1, page_size: 20 }
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp giữ lại" })
  fail = true
  await resource.load(query)
  const editor = resource.getSnapshot().editor
  assert.equal(resource.getSnapshot().phase, "error")
  if (editor?.kind !== "task") assert.fail("Nháp phải còn")
  assert.equal(editor.draft.description, "Nháp giữ lại")
  assert.equal(editor.before?.description, "Đầu ra gốc")
  disconnect()
})
test("missing group filter is checked before tasks API and cannot recursively reload project", async () => {
  let taskCalls = 0
  const { resource, refreshCount, disconnect } = await setup({
    tasks: async () => {
      taskCalls++
      throw new AuthError(404, "NOT_FOUND")
    },
  })
  const baseline = refreshCount()
  resource.setProject({ ...project })
  for (let n = 0; n < 3; n++) {
    resource.setProject({ ...project })
    await resource.load({ ...query, groupId: 99 })
  }
  assert.equal(taskCalls, 1)
  assert.equal(refreshCount(), baseline)
  assert.match(resource.getSnapshot().message, /Nhóm đang lọc/)
  disconnect()
})
test("filtered tasks 404 after group validation clears scope once and stops automatic retry", async () => {
  let taskCalls = 0,
    fail = false
  const { resource, refreshCount, disconnect } = await setup({
    tasks: async () => {
      taskCalls++
      if (fail) throw new AuthError(404, "NOT_FOUND")
      return { items: [detail()], total: 1, page: 1, page_size: 20 }
    },
  })
  fail = true
  await resource.load({ ...query, groupId: 22 })
  assert.equal(refreshCount(), 1)
  assert.equal(resource.getSnapshot().groups, undefined)
  for (let n = 0; n < 3; n++) {
    resource.setProject({ ...project })
    await resource.load({ ...query, groupId: 22 })
  }
  assert.equal(taskCalls, 2)
  assert.equal(refreshCount(), 1)
  assert.match(resource.getSnapshot().message, /bỏ bộ lọc/)
  disconnect()
})
test("missing task 404 refreshes permission once then permits fresh list without retrying same detail", async () => {
  let detailCalls = 0,
    fail = false
  const { resource, refreshCount, disconnect } = await setup({
    detail: async () => {
      detailCalls++
      if (fail) throw new AuthError(404, "NOT_FOUND")
      return detail()
    },
  })
  await resource.loadDetail(17)
  fail = true
  await resource.loadDetail(17)
  assert.equal(resource.getSnapshot().tasks, undefined)
  assert.equal(resource.getSnapshot().groups, undefined)
  assert.equal(refreshCount(), 1)
  for (let n = 0; n < 3; n++) {
    resource.setProject({ ...project })
    await resource.load(query)
    await resource.loadDetail(17)
  }
  assert.equal(detailCalls, 2)
  assert.equal(refreshCount(), 1)
  assert.equal(resource.getSnapshot().tasks?.items.length, 1)
  assert.equal(resource.getSnapshot().detail, undefined)
  await resource.loadDetail(17, true)
  assert.equal(detailCalls, 3)
  assert.equal(refreshCount(), 2)
  disconnect()
})
test("item mutation 404 clears all cached scope immediately even when following me is 503", async () => {
  const { resource, session, failMe, refreshCount, disconnect } = await setup({
    saveTask: async () => {
      throw new AuthError(404, "NOT_FOUND")
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: "Nháp ngoài quyền" })
  failMe()
  await resource.save(query)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().groups, undefined)
  assert.equal(resource.getSnapshot().tasks, undefined)
  assert.equal(resource.getSnapshot().detail, undefined)
  assert.equal(resource.getSnapshot().denied, true)
  assert.equal(refreshCount(), 1)
  await session.refresh()
  assert.equal(session.getSnapshot().phase, "unavailable")
  assert.equal(resource.getSnapshot().tasks, undefined)
  disconnect()
})
test("confirmed canonical no-op response is reported as no changes rather than a new save", async () => {
  let writes = 0
  const before = { ...detail(), estimate_hours: "2.50" }
  const { resource, disconnect } = await setup({
    detail: async () => before,
    saveTask: async () => {
      writes++
      return before
    },
  })
  await resource.openTask(17)
  resource.editTask({ estimate_hours: "2.5", description: ` ${before.description} ` })
  assert.equal(await resource.save(query), true)
  assert.equal(writes, 1)
  assert.equal(resource.getSnapshot().notice, "Không có thay đổi để lưu.")
  assert.equal(resource.getSnapshot().noticeKind, "info")
  disconnect()
})
test("confirmed save feedback survives fresh ProjectInfo effect and subsequent read refresh", async () => {
  let fail = false
  const updated = { ...detail(), description: "Đầu ra mới" }
  const { resource, refreshCount, disconnect } = await setup({
    saveTask: async () => updated,
    tasks: async () => {
      if (fail) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return { items: [updated], total: 1, page: 1, page_size: 20 }
    },
  })
  await resource.openTask(17)
  resource.editTask({ description: updated.description })
  await resource.save(query)
  assert.equal(refreshCount(), 1)
  resource.setProject({ ...project })
  await resource.load(query)
  assert.equal(resource.getSnapshot().notice, "Đã lưu thay đổi.")
  fail = true
  await resource.load(query)
  assert.equal(resource.getSnapshot().notice, "Đã lưu thay đổi.")
  assert.match(resource.getSnapshot().message, /Dịch vụ tạm thời/)
  fail = false
  await resource.load(query)
  assert.equal(resource.getSnapshot().notice, "Đã lưu thay đổi.")
  assert.equal(resource.getSnapshot().message, "")
  disconnect()
})
test("confirmed canonical no-op feedback survives ProjectInfo-triggered automatic load", async () => {
  const before = { ...detail(), estimate_hours: "2.50" }
  const { resource, disconnect } = await setup({
    detail: async () => before,
    saveTask: async () => before,
  })
  await resource.openTask(17)
  resource.editTask({ estimate_hours: "2.5" })
  await resource.save(query)
  resource.setProject({ ...project })
  await resource.load(query)
  assert.equal(resource.getSnapshot().notice, "Không có thay đổi để lưu.")
  assert.equal(resource.getSnapshot().noticeKind, "info")
  assert.equal(resource.getSnapshot().message, "")
  disconnect()
})

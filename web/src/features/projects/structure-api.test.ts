import test from "node:test"
import assert from "node:assert/strict"
import { AuthError } from "../session/auth-api.ts"
import {
  createStructureApi,
  structureErrorMessage,
  taskBefore,
  taskDraft,
  taskFormErrors,
  taskPayload,
  validTaskDate,
  type ServerTaskDetail,
  type StructureProject,
} from "./structure-api.ts"
const project: StructureProject = {
  project_id: 3,
  start_date: "2026-12-01",
  planned_end_date: "2026-12-31",
  status: "PLANNING",
  permissions: { read_structure: true, edit_structure: true, appoint_technical_lead: false },
}
function detail(): ServerTaskDetail {
  return {
    task_id: 17,
    project_id: 3,
    task_group_id: 22,
    group_name: "Nhóm ngoài trang",
    task_code: "T-01",
    task_name: "Công việc kiểm thử",
    description: "  Đầu ra gốc  ",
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
function json(value: unknown, status = 200) {
  return Response.json(value, { status })
}
test("task patch preserves complete raw before and strips labels, dates and actor", async () => {
  let sent: Record<string, unknown> | undefined
  const api = createStructureApi(async (path, init) => {
    assert.equal(path, "/api/tasks/17")
    assert.equal(init?.method, "PATCH")
    assert.equal(init?.credentials, "same-origin")
    assert.equal(init?.cache, "no-store")
    assert.equal((init?.headers as Record<string, string>)["X-CSRF-Token"], "csrf")
    sent = JSON.parse(init!.body as string)
    return json(detail())
  })
  const before = detail(),
    draft = taskDraft(before)
  draft.estimate_hours = "12.5"
  await api.saveTask(project, draft, before, "csrf")
  assert.deepEqual(sent?.expected_before_values, taskBefore(before))
  assert.equal(
    (sent?.expected_before_values as { description: string }).description,
    "  Đầu ra gốc  ",
  )
  const changes = sent!.changes as Record<string, unknown>
  assert.equal(changes.estimate_hours, "12.5")
  assert.equal(changes.description, "Đầu ra gốc")
  assert.deepEqual(Object.keys(sent!).sort(), ["changes", "expected_before_values"])
  assert.deepEqual(Object.keys(changes).sort(), [
    "acceptance_criteria",
    "description",
    "estimate_hours",
    "priority",
    "requirements",
    "task_group_id",
    "task_name",
  ])
  assert.deepEqual(changes.requirements, [
    { skill_id: 2, required_level: "INTERMEDIATE", weight: 3, is_mandatory: false },
  ])
})
test("decimal input remains a string and never rounds invalid values", () => {
  const draft = taskDraft(detail())
  for (const value of ["0", "0.00", "-1", "1e2", "1.234", "01", "1,5", "999999999"]) {
    draft.estimate_hours = value
    assert.ok(taskFormErrors(draft, project, true).estimate_hours, value)
  }
  for (const value of ["0.01", "8", "8.5", "99999999.99"]) {
    draft.estimate_hours = value
    assert.equal(taskFormErrors(draft, project, true).estimate_hours, undefined, value)
    const payload = taskPayload(draft, project)
    assert.ok("estimate_hours" in payload)
    assert.equal(payload.estimate_hours, value)
  }
})
test("task dates validate calendar, pair and project range and are omitted on PATCH", () => {
  assert.equal(validTaskDate("2026-02-29"), false)
  assert.equal(validTaskDate("2028-02-29"), true)
  assert.equal(validTaskDate("0000-01-01"), false)
  const draft = taskDraft(detail())
  assert.equal(taskFormErrors(draft, project, false).dates, undefined)
  draft.planned_start_date = "2026-12-02"
  assert.ok(taskFormErrors(draft, project, false).dates)
  draft.planned_end_date = "2026-12-01"
  assert.ok(taskFormErrors(draft, project, false).dates)
  draft.planned_end_date = "2027-01-01"
  assert.ok(taskFormErrors(draft, project, false).dates)
  draft.planned_end_date = "2026-12-31"
  assert.equal(taskFormErrors(draft, project, false).dates, undefined)
  assert.equal("planned_start_date" in taskPayload(draft, project, detail()), false)
})
test("requirements require 1–50 unique skills, enum, explicit boolean and integer weights", () => {
  const draft = taskDraft(detail())
  assert.deepEqual(taskFormErrors(draft, project, true), {})
  draft.requirements = []
  assert.ok(taskFormErrors(draft, project, true).requirements)
  const row = { skill_id: 2, required_level: "BASIC" as const, weight: 1, is_mandatory: false }
  for (const weight of [0, 1.5, 6]) {
    draft.requirements = [{ ...row, weight }]
    assert.ok(taskFormErrors(draft, project, true).requirements)
  }
  draft.requirements = [row, row]
  assert.ok(taskFormErrors(draft, project, true).requirements)
  draft.requirements = Array.from({ length: 51 }, (_, i) => ({ ...row, skill_id: i + 1 }))
  assert.ok(taskFormErrors(draft, project, true).requirements)
})
test("full before+changes Unicode and escaped payload obeys actual UTF-8 byte budget", async () => {
  const before = detail()
  before.description = "😀".repeat(2000)
  before.acceptance_criteria = '"\\'.repeat(1000)
  before.requirements = Array.from({ length: 50 }, (_, i) => ({
    ...before.requirements[0],
    task_req_id: i + 1,
    skill_id: i + 1,
  }))
  const draft = taskDraft(before)
  draft.task_name = "Task Unicode"
  const payload = taskPayload(draft, project, before)
  assert.ok(new TextEncoder().encode(JSON.stringify(payload)).length <= 65536)
  assert.deepEqual(taskFormErrors(draft, project, true), {})
  let calls = 0
  const api = createStructureApi(async () => {
    calls++
    return json(before)
  })
  await api.saveTask(project, draft, before, "csrf")
  assert.equal(calls, 1)
  draft.description = "😀".repeat(2001)
  assert.ok(taskFormErrors(draft, project, true).description)
  const oversized = detail()
  oversized.description = "😀".repeat(20000)
  await assert.rejects(
    api.saveTask(project, taskDraft(detail()), oversized, "csrf"),
    (e) => e instanceof AuthError && e.status === 413,
  )
  assert.equal(calls, 1)
})
test("all group/skill pickers load every page including choices beyond first 100", async () => {
  const calls: string[] = []
  const api = createStructureApi(async (input) => {
    const path = String(input)
    calls.push(path)
    const url = new URL(path, "http://test"),
      page = Number(url.searchParams.get("page")),
      offset = (page - 1) * 100,
      count = Math.min(100, 121 - offset)
    if (path.includes("task-groups"))
      return json({
        items: Array.from({ length: count }, (_, i) => ({
          task_group_id: offset + i + 1,
          project_id: 3,
          group_name: `Nhóm ${offset + i + 1}`,
          description: null,
        })),
        total: 121,
        page,
        page_size: 100,
      })
    return json({
      items: Array.from({ length: count }, (_, i) => ({
        id: offset + i + 1,
        name: `Skill ${offset + i + 1}`,
        category: { id: 1, name: "Backend" },
      })),
      total: 121,
      page,
      page_size: 100,
    })
  })
  assert.equal((await api.allGroups(3))[120].task_group_id, 121)
  assert.equal((await api.allSkills())[120].id, 121)
  assert.equal(calls.length, 4)
})
test("task detail cannot cross project URL or introduce fields outside DTO", async () => {
  assert.match(
    structureErrorMessage(new AuthError(0, "INVALID_RESPONSE")),
    /Phản hồi không phù hợp/,
  )
  let result = detail()
  const api = createStructureApi(async () => json(result))
  await assert.rejects(
    api.detail(4, 17),
    (error) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
  )
  result = { ...detail(), phone: "private" } as unknown as ServerTaskDetail
  await assert.rejects(
    api.detail(3, 17),
    (error) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
  )
})
test("group patch preserves nullable raw before and normalizes only new values", async () => {
  let sent: unknown
  const before = { task_group_id: 9, project_id: 3, group_name: "  Cũ ", description: null }
  const api = createStructureApi(async (_path, init) => {
    sent = JSON.parse(init?.body as string)
    return json({ ...before, group_name: "Mới" })
  })
  await api.saveGroup(3, { group_name: "\u0085Mới\u0085", description: "   " }, before, "csrf")
  assert.deepEqual(sent, {
    expected_before_values: { group_name: "  Cũ ", description: null },
    changes: { group_name: "Mới", description: null },
  })
})

test("task codes belong only to server responses, never create or patch payloads", () => {
  const original = detail()
  original.task_code = "LEGACY-CODE"
  const draft = taskDraft(original)
  assert.equal("task_code" in draft, false)
  Object.assign(draft, { task_code: "CLIENT-CODE" })
  const create = taskPayload(draft, project)
  assert.equal("task_code" in create, false)
  const patch = taskPayload(draft, project, original)
  assert.ok(patch.changes)
  assert.ok(patch.expected_before_values)
  assert.equal("task_code" in patch.changes, false)
  assert.equal("task_code" in patch.expected_before_values, false)
  assert.equal(original.task_code, "LEGACY-CODE")
})

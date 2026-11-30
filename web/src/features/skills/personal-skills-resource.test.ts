import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type AuthApi, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import type { SkillCatalogApi } from "../skill-catalog/skill-catalog-api.ts"
import { createPersonalSkillsResource } from "./personal-skills-resource.ts"
import {
  type SkillRequestDetail,
  type SkillRequestPage,
  type SkillRequestQuery,
  type SkillRequestsApi,
} from "./skill-requests-api.ts"
import { initialSkillDraft, prepareSkillSubmit } from "./skill-request-input.ts"
const skill = { id: 6, name: "React", category: { id: 2, name: "Giao diện" } }
const principal: Principal = {
  user_id: 12,
  employee_id: 25,
  fullname: "Nhân viên",
  employee_code: "EMP000025",
  must_change_password: false,
  system_roles: [],
}
const detail: SkillRequestDetail = {
  request_id: 42,
  employee: {
    employee_id: 25,
    employee_code: "EMP000025",
    fullname: "Nhân viên",
    position: { id: 1, name: "Lập trình viên" },
  },
  skill,
  operation: "ADD",
  source: "MANUAL",
  status: "PENDING",
  version: 1,
  requested_at: "2026-11-30T09:00:00Z",
  before_values: null,
  proposed_values: { proficiency_level: "BASIC", years_experience: null, note: null },
  current_values: null,
  explanation: "Căn cứ",
  external_evidence: null,
  expert_opinion: null,
  requested_by: 12,
  resolved_by: null,
  resolved_at: null,
  decision_reason: null,
}
const query: SkillRequestQuery = { scope: "self", status: "all", page: 1, pageSize: 20 }
const key = "a0000000-0000-4000-8000-000000000000"
function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (error: unknown) => void
  const promise = new Promise<T>((done, fail) => {
    resolve = done
    reject = fail
  })
  return { promise, resolve, reject }
}
async function setup(
  override: Partial<SkillRequestsApi> = {},
  catalogOverride: Partial<SkillCatalogApi> = {},
  csrf = async () => "csrf",
) {
  let actor = principal
  let failMe = false
  const session = createAuthSession({
    me: async () => {
      if (failMe) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return actor
    },
    csrf,
  } as unknown as AuthApi)
  await session.check()
  const api: SkillRequestsApi = {
    official: async (_id, q) => ({
      items: [],
      total: 0,
      page: q.page,
      page_size: q.pageSize,
      employee_id: 25,
    }),
    list: async (q) => ({ items: [], total: 0, page: q.page, page_size: q.pageSize }),
    detail: async () => detail,
    submit: async () => detail,
    decide: async () => detail,
    ...override,
  }
  const catalog: SkillCatalogApi = {
    list: async (_kind, q) => ({ items: [skill], total: 1, page: q.page, page_size: q.pageSize }),
    save: async () => undefined,
    ...catalogOverride,
  }
  const resource = createPersonalSkillsResource(api, catalog, session)
  const disconnect = resource.connect()
  return {
    resource,
    session,
    disconnect,
    actor: (next: Principal) => {
      actor = next
    },
    failMe: () => {
      failMe = true
    },
  }
}
async function open(resource: ReturnType<typeof createPersonalSkillsResource>) {
  await resource.openPicker()
  await resource.chooseSkill(6, key)
  resource.activateEditor()
}
function input(resource: ReturnType<typeof createPersonalSkillsResource>) {
  const editor = resource.getSnapshot().editor
  assert.ok(editor)
  return prepareSkillSubmit(editor.skill.id, editor.before, {
    ...initialSkillDraft(editor.before),
    level: "ADVANCED",
    explanation: "Căn cứ",
  })
}
test("picker đọc đủ các trang, lookup skill ngoài trang trước mở form; before giữ qua refresh", async () => {
  const skills = Array.from({ length: 101 }, (_, index) => ({
    ...skill,
    id: index + 1,
    name: `Kỹ năng ${index + 1}`,
  }))
  const before = {
    proficiency_level: "BASIC" as const,
    years_experience: "0.0",
    note: "  " + "x".repeat(2100) + "  ",
  }
  const reads: unknown[] = []
  const { resource, session, disconnect } = await setup(
    {
      official: async (id, q) => {
        reads.push({ id, q })
        const items = []
        if (q.skillId)
          items.push({
            employee_skill_id: 8,
            employee_id: 25,
            skill: skills[100],
            values: before,
            approved_by: 15,
            approved_at: detail.requested_at,
          })
        return { items, total: items.length, page: q.page, page_size: q.pageSize, employee_id: 25 }
      },
    },
    {
      list: async (_kind, q) => {
        reads.push(q.page)
        let items = skills.slice(0, 100)
        if (q.page === 2) items = skills.slice(100)
        return { items, total: 101, page: q.page, page_size: q.pageSize }
      },
    },
  )
  await resource.loadOfficial(1)
  await resource.openPicker()
  assert.equal(resource.getSnapshot().skills.length, 101)
  await resource.chooseSkill(101, key)
  assert.equal(resource.getSnapshot().selecting, false)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.deepEqual(resource.getSnapshot().preparedEditor?.before, before)
  resource.activateEditor()
  assert.equal(resource.getSnapshot().preparedEditor, undefined)
  const editor = resource.getSnapshot().editor
  assert.deepEqual(editor?.before, before)
  assert.deepEqual(reads.at(-1), { id: 25, q: { page: 1, pageSize: 20, skillId: 101 } })
  await session.refresh()
  await resource.loadOfficial(1)
  await resource.loadList(query)
  assert.equal(resource.getSnapshot().editor, editor)
  assert.equal(resource.getSnapshot().editor?.key, key)
  disconnect()
})
test("catalog đổi total/trùng trang không mở form từ picker thiếu", async () => {
  const skills = Array.from({ length: 100 }, (_, index) => ({ ...skill, id: index + 1 }))
  const { resource, disconnect } = await setup(
    {},
    {
      list: async (_kind, q) => {
        let total = 101
        let items = skills
        if (q.page === 2) {
          total = 102
          items = [skill]
        }
        return { items, total, page: q.page, page_size: q.pageSize }
      },
    },
  )
  await resource.openPicker()
  assert.deepEqual(resource.getSnapshot().skills, [])
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.ok(resource.getSnapshot().message)
  disconnect()
})
test("một lần deliberate submit, khóa double click; GET sau unknown không suy absence là thất bại", async () => {
  const pending = deferred<SkillRequestDetail>()
  let posts = 0
  const { resource, disconnect } = await setup({
    submit: async () => {
      posts++
      return pending.promise
    },
  })
  await open(resource)
  const payload = input(resource)
  const first = resource.submit(payload)
  await Promise.resolve()
  await Promise.resolve()
  await resource.submit(payload)
  assert.equal(posts, 1)
  pending.reject(new AuthError(503, "COMMIT_OUTCOME_UNKNOWN"))
  await first
  assert.equal(resource.getSnapshot().uncertain, true)
  assert.equal(resource.getSnapshot().blocked, true)
  await resource.loadList(query)
  await resource.loadOfficial(1)
  await resource.submit(payload)
  resource.closeEditor()
  await resource.openPicker()
  assert.equal(posts, 1)
  assert.equal(resource.getSnapshot().selecting, false)
  assert.equal(resource.getSnapshot().uncertain, true)
  disconnect()
})
test("network/500 khóa lại, lỗi csrf trước POST không nhận thành unknown", async () => {
  for (const issue of [new AuthError(0, "NETWORK_ERROR"), new AuthError(500, "INTERNAL_ERROR")]) {
    const { resource, disconnect } = await setup({
      submit: async () => {
        throw issue
      },
    })
    await open(resource)
    await resource.submit(input(resource))
    assert.equal(resource.getSnapshot().uncertain, true)
    disconnect()
  }
  let posts = 0
  const { resource, disconnect } = await setup(
    {
      submit: async () => {
        posts++
        return detail
      },
    },
    {},
    async () => {
      throw new AuthError(503, "SERVICE_UNAVAILABLE")
    },
  )
  await open(resource)
  await resource.submit(input(resource))
  assert.equal(posts, 0)
  assert.equal(resource.getSnapshot().uncertain, false)
  assert.equal(resource.getSnapshot().saving, false)
  disconnect()
})
test("stale/pending khóa snapshot, đóng rồi lookup mới; success trả request sau commit", async () => {
  for (const code of [
    "STALE_DATA",
    "PENDING_REQUEST_EXISTS",
    "IDEMPOTENCY_CONFLICT",
    "IDEMPOTENCY_KEY_EXPIRED",
  ]) {
    const { resource, disconnect } = await setup({
      submit: async () => {
        throw new AuthError(409, code)
      },
    })
    await open(resource)
    await resource.submit(input(resource))
    assert.equal(resource.getSnapshot().blocked, true)
    assert.equal(resource.getSnapshot().uncertain, false)
    assert.ok(resource.getSnapshot().editor)
    resource.closeEditor()
    await open(resource)
    assert.equal(resource.getSnapshot().blocked, false)
    disconnect()
  }
  const { resource, disconnect } = await setup()
  await open(resource)
  assert.equal((await resource.submit(input(resource)))?.request_id, 42)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.match(resource.getSnapshot().message, /Đã gửi/)
  disconnect()
})
test("401/403 xóa official/list/detail/options/editor ngay dù me503, bỏ GET cũ", async () => {
  for (const status of [401, 403]) {
    const pending = deferred<SkillRequestPage>()
    const { resource, failMe, disconnect } = await setup({
      list: async () => pending.promise,
      submit: async () => {
        throw new AuthError(status, "FORBIDDEN")
      },
    })
    await resource.loadOfficial(1)
    await resource.loadDetail(42)
    await open(resource)
    const old = resource.loadList(query)
    failMe()
    await resource.submit(input(resource))
    const state = resource.getSnapshot()
    assert.equal(state.denied, true)
    assert.equal(state.editor, undefined)
    assert.deepEqual(state.skills, [])
    assert.equal(state.official.data, undefined)
    assert.equal(state.detail.data, undefined)
    pending.resolve({ items: [], total: 0, page: 1, page_size: 20 })
    await old
    assert.equal(resource.getSnapshot().list.data, undefined)
    assert.equal(resource.getSnapshot().denied, true)
    disconnect()
  }
})
test("actor/limited đổi trong lookup/CSRF: abort và không POST bằng nháp người trước", async () => {
  const token = deferred<string>()
  let posts = 0
  const { resource, session, actor, disconnect } = await setup(
    {
      submit: async () => {
        posts++
        return detail
      },
    },
    {},
    () => token.promise,
  )
  await open(resource)
  const submit = resource.submit(input(resource))
  await Promise.resolve()
  actor({ ...principal, user_id: 99, employee_id: 88 })
  await session.check()
  // check đang busy chưa đổi principal; clear do navigation phải hủy cả lời gọi chờ CSRF.
  resource.clear(true)
  token.resolve("csrf")
  await submit
  assert.equal(posts, 0)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
  const lookup = deferred<Awaited<ReturnType<SkillRequestsApi["official"]>>>()
  let signal: AbortSignal | undefined
  const next = await setup({
    official: async (_id, _q, readSignal) => {
      signal = readSignal
      return lookup.promise
    },
  })
  await next.resource.openPicker()
  const choosing = next.resource.chooseSkill(6, key)
  next.actor({ ...principal, must_change_password: true })
  await next.session.refresh()
  assert.equal(signal?.aborted, true)
  lookup.resolve({ items: [], total: 0, page: 1, page_size: 20, employee_id: 25 })
  await choosing
  assert.equal(next.resource.getSnapshot().editor, undefined)
  assert.equal(next.resource.getSnapshot().denied, true)
  next.disconnect()
})
test("newer GET thắng phản hồi cũ, self detail sai employee không hiển thị", async () => {
  const first = deferred<SkillRequestPage>()
  let calls = 0
  const { resource, disconnect } = await setup({
    list: async (q) => {
      calls++
      if (calls === 1) return first.promise
      return { items: [], total: 0, page: q.page, page_size: q.pageSize }
    },
    detail: async () => ({ ...detail, employee: { ...detail.employee, employee_id: 99 } }),
  })
  const old = resource.loadList(query)
  await resource.loadList({ ...query, page: 2 })
  first.resolve({ items: [], total: 0, page: 1, page_size: 20 })
  await old
  assert.equal(resource.getSnapshot().list.data?.page, 2)
  await resource.loadDetail(42)
  assert.equal(resource.getSnapshot().detail.data, undefined)
  assert.equal(resource.getSnapshot().detail.phase, "error")
  disconnect()
})

test("snapshot chuẩn bị mở form bị dọn khi mất phiên; activate không khôi phục dữ liệu cũ", async () => {
  const { resource, session, actor, disconnect } = await setup()
  await resource.openPicker()
  await resource.chooseSkill(6, key)
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.ok(resource.getSnapshot().preparedEditor)
  actor({ ...principal, must_change_password: true })
  await session.refresh()
  assert.equal(resource.getSnapshot().preparedEditor, undefined)
  resource.activateEditor()
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().denied, true)
  disconnect()
})

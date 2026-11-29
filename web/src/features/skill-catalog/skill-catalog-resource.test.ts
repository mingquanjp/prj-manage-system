import test from "node:test"
import assert from "node:assert/strict"
import { createAuthSession } from "../session/auth-session.ts"
import { AuthError, type AuthApi, type Principal } from "../session/auth-api.ts"
import { createSkillCatalogResource } from "./skill-catalog-resource.ts"
import type { SkillCatalogApi, SkillCatalogKind } from "./skill-catalog-api.ts"
const entry = { id: 1, name: "Nhóm" }
const query = { q: "", page: 1, pageSize: 20 }
function principal(roles = ["DIRECTOR"], id = 10, limited = false) {
  return {
    user_id: id,
    employee_id: id + 100,
    fullname: "Fixture",
    employee_code: "EMP1",
    system_roles: roles,
    must_change_password: limited,
  } as Principal
}
async function setup(
  override: Partial<SkillCatalogApi> = {},
  kind: SkillCatalogKind = "categories",
  csrf = async () => "token",
) {
  let actor = principal()
  let failMe = false
  const session = createAuthSession({
    me: async () => {
      if (failMe) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return actor
    },
    csrf,
  } as unknown as AuthApi)
  await session.check()
  const resource = createSkillCatalogResource(
    {
      list: async (_kind, q) => ({ items: [entry], page: q.page, page_size: q.pageSize, total: 1 }),
      save: async () => ({ ...entry, name: "Mới" }),
      ...override,
    },
    session,
    kind,
  )
  const disconnect = resource.connect()
  return {
    resource,
    session,
    disconnect,
    change: (next: Principal) => {
      actor = next
    },
    failMe: () => {
      failMe = true
    },
  }
}
test("uncertain mutation locks replay until explicit GET; no-op remains separate", async () => {
  let calls = 0
  const { resource, disconnect } = await setup({
    save: async () => {
      calls++
      throw new AuthError(503, "COMMIT_OUTCOME_UNKNOWN")
    },
  })
  await resource.load(query)
  resource.open({ action: "update", entry })
  assert.equal(await resource.save("Mới"), false)
  assert.equal(resource.getSnapshot().mustReload, true)
  assert.match(resource.getSnapshot().message, /Chưa xác định/)
  await resource.save("Mới")
  assert.equal(calls, 1)
  await resource.load(query)
  assert.equal(resource.getSnapshot().mustReload, false)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
  const unchanged = await setup({ save: async () => entry })
  await unchanged.resource.load(query)
  unchanged.resource.open({ action: "update", entry })
  assert.equal(await unchanged.resource.save("Nhóm"), true)
  assert.match(unchanged.resource.getSnapshot().message, /Không có thay đổi/)
  unchanged.disconnect()
})
test("stale locks before, duplicate/reference stay editable without replay", async () => {
  for (const code of ["STALE_DATA", "DUPLICATE_NAME", "CATALOG_IN_USE"]) {
    const { resource, disconnect } = await setup({
      save: async () => {
        throw new AuthError(409, code)
      },
    })
    await resource.load(query)
    resource.open({ action: "update", entry })
    await resource.save("Mới")
    assert.equal(resource.getSnapshot().mustReload, code === "STALE_DATA")
    assert.deepEqual(resource.getSnapshot().editor, { action: "update", entry })
    disconnect()
  }
})
test("403 clears page/options/draft immediately even while me pending then503", async () => {
  const { resource, failMe, disconnect } = await setup(
    {
      save: async () => {
        throw new AuthError(403, "FORBIDDEN")
      },
    },
    "skills",
  )
  await resource.load(query)
  resource.open({ action: "create" })
  failMe()
  await resource.save("Mới", 1)
  assert.equal(resource.getSnapshot().page, undefined)
  assert.deepEqual(resource.getSnapshot().categories, [])
  assert.equal(resource.getSnapshot().editor, undefined)
  assert.equal(resource.getSnapshot().denied, true)
  disconnect()
})
test("403 removes principal before a new catalog resource can use it while me is pending", async () => {
  let meCalls = 0
  let rejectMe!: (error: Error) => void
  let reads = 0
  const session = createAuthSession({
    me: async () => {
      meCalls++
      if (meCalls === 1) return principal()
      return new Promise<Principal>((_resolve, reject) => {
        rejectMe = reject
      })
    },
    csrf: async () => "token",
  } as unknown as AuthApi)
  await session.check()
  const api: SkillCatalogApi = {
    list: async (_kind, q) => {
      reads++
      return { items: [entry], page: q.page, page_size: q.pageSize, total: 1 }
    },
    save: async () => {
      throw new AuthError(403, "FORBIDDEN")
    },
  }
  const first = createSkillCatalogResource(api, session, "categories")
  const disconnect = first.connect()
  await first.load(query)
  first.open({ action: "create" })
  await first.save("Tên mới")
  assert.equal(session.getSnapshot().phase, "checking")
  assert.equal(session.getSnapshot().principal, null)
  assert.equal(first.getSnapshot().editor, undefined)
  const next = createSkillCatalogResource(api, session, "skills")
  await next.load(query)
  assert.equal(reads, 1)
  assert.equal(next.getSnapshot().page, undefined)
  rejectMe(new AuthError(503, "SERVICE_UNAVAILABLE"))
  await new Promise<void>((resolve) => queueMicrotask(resolve))
  assert.equal(session.getSnapshot().phase, "unavailable")
  assert.equal(first.getSnapshot().page, undefined)
  assert.equal(next.getSnapshot().page, undefined)
  disconnect()
})
test("clear aborts and late GET cannot restore data after role/actor change", async () => {
  let finish!: (value: Awaited<ReturnType<SkillCatalogApi["list"]>>) => void
  let signal: AbortSignal | undefined
  const { resource, session, change, disconnect } = await setup({
    list: (_kind, _q, observed) => {
      signal = observed
      return new Promise((done) => {
        finish = done
      })
    },
  })
  const loading = resource.load(query)
  change(principal([], 11))
  await session.refresh()
  assert.equal(signal?.aborted, true)
  finish({ items: [entry], page: 1, page_size: 20, total: 1 })
  await loading
  assert.equal(resource.getSnapshot().page, undefined)
  assert.equal(resource.getSnapshot().editor, undefined)
  disconnect()
})
test("full category picker loads page2", async () => {
  const pages: number[] = []
  const { resource, disconnect } = await setup(
    {
      list: async (kind, q) => {
        if (kind === "skills") return { items: [], page: q.page, page_size: q.pageSize, total: 0 }
        pages.push(q.page)
        let items = [{ id: 101, name: "Cuối" }]
        if (q.page === 1)
          items = Array.from({ length: 100 }, (_, index) => ({ id: index + 1, name: "Nhóm" }))
        return { items, page: q.page, page_size: q.pageSize, total: 101 }
      },
    },
    "skills",
  )
  await resource.load(query)
  assert.deepEqual(pages, [1, 2])
  assert.equal(resource.getSnapshot().categories.length, 101)
  disconnect()
})
test("picker rejects changed totals or duplicated pages; clear aborts next-page load", async () => {
  for (const duplicate of [true, false]) {
    const fixture = await setup(
      {
        list: async (_kind, q) => {
          if (q.page === 1)
            return {
              items: Array.from({ length: 100 }, (_, index) => ({ id: index + 1, name: "Nhóm" })),
              page: 1,
              page_size: 100,
              total: 101,
            }
          let total = 102,
            id = 101
          if (duplicate) {
            total = 101
            id = 1
          }
          return { items: [{ id, name: "Cuối" }], page: 2, page_size: 100, total }
        },
      },
      "skills",
    )
    await fixture.resource.load(query)
    assert.equal(fixture.resource.getSnapshot().phase, "error")
    assert.deepEqual(fixture.resource.getSnapshot().categories, [])
    fixture.disconnect()
  }
  let finish!: (value: Awaited<ReturnType<SkillCatalogApi["list"]>>) => void
  let calls = 0
  let signal: AbortSignal | undefined
  const fixture = await setup(
    {
      list: (_kind, _q, observed) => {
        calls++
        signal = observed
        return new Promise((done) => {
          finish = done
        })
      },
    },
    "skills",
  )
  const loading = fixture.resource.load(query)
  fixture.resource.clear()
  assert.equal(signal?.aborted, true)
  finish({
    items: Array.from({ length: 100 }, (_, index) => ({ id: index + 1, name: "Nhóm" })),
    page: 1,
    page_size: 100,
    total: 101,
  })
  await loading
  assert.equal(calls, 1)
  assert.deepEqual(fixture.resource.getSnapshot().categories, [])
  fixture.disconnect()
})
test("limited or non-director session prevents GET; background me preserves draft", async () => {
  for (const next of [
    principal([]),
    principal(["ADMIN"]),
    principal(["HR"]),
    principal(["DIRECTOR"], 10, true),
  ]) {
    let calls = 0
    const { resource, session, change, disconnect } = await setup({
      list: async () => {
        calls++
        return { items: [], page: 1, page_size: 20, total: 0 }
      },
    })
    change(next)
    await session.refresh()
    await resource.load(query)
    assert.equal(calls, 0)
    assert.equal(resource.getSnapshot().denied, true)
    disconnect()
  }
  const normal = await setup()
  await normal.resource.load(query)
  normal.resource.open({ action: "update", entry })
  await normal.session.refresh()
  assert.deepEqual(normal.resource.getSnapshot().editor, { action: "update", entry })
  normal.disconnect()
})
test("CSRF failure before send is not reported as uncertain write", async () => {
  let writes = 0
  const { resource, disconnect } = await setup(
    {
      save: async () => {
        writes++
        return entry
      },
    },
    "categories",
    async () => {
      throw new AuthError(503, "SERVICE_UNAVAILABLE")
    },
  )
  await resource.load(query)
  resource.open({ action: "create" })
  await resource.save("Tên")
  assert.equal(writes, 0)
  assert.equal(resource.getSnapshot().mustReload, false)
  assert.doesNotMatch(resource.getSnapshot().message, /Chưa xác định/)
  disconnect()
})

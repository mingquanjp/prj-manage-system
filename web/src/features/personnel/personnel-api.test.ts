import test from "node:test"
import assert from "node:assert/strict"
import { AuthError } from "../session/auth-api.ts"
import {
  createPersonnelApi,
  parsePersonnelLocation,
  personnelHref,
  personnelQueryValid,
  type PersonnelDetail,
} from "./personnel-api.ts"
const query = { q: "", page: 1, pageSize: 20 }
const person = {
  employee_id: 7,
  employee_code: "E7",
  fullname: "Nhân sự mẫu",
  department: null,
  position: "Kỹ sư",
  job_level: null,
}
const load = { open_task_count: 2, estimate_hours: "120.50", open_project_count: 1 }
const detail: PersonnelDetail = {
  person,
  load,
  skills: {
    items: [{ skill_id: 2, skill_name: "Go", level: "ADVANCED", years_experience: "99.9" }],
    total: 1,
    page: 1,
    page_size: 20,
  },
  execution_history_available: false,
  cv_available: false,
}
function response(body: unknown) {
  return new Response(JSON.stringify(body), { headers: { "Content-Type": "application/json" } })
}
test("directory query preserves literal search and only permits meaningful filters", () => {
  const next = {
    ...query,
    q: "A_%",
    skillId: 2,
    minYears: "0",
    minLevel: "BASIC" as const,
    departmentId: 4,
  }
  assert.deepEqual(parsePersonnelLocation(personnelHref(next, 7).split("?")[1]), {
    query: { ...next, positionId: undefined },
    employeeId: 7,
  })
  assert.equal(personnelQueryValid({ ...query, minYears: "0" }), false)
  for (const value of ["60.1", "61", "01", "1.11", "-1", "1e1"])
    assert.equal(personnelQueryValid({ ...query, skillId: 2, minYears: value }), false)
  for (const value of ["0", "0.0", "1.5", "60.0"])
    assert.equal(personnelQueryValid({ ...query, skillId: 2, minYears: value }), true)
  for (const search of [
    "page=01",
    "page=1&page=2",
    "employee_id=-1",
    "min_level=EXPERT",
    "unknown=1",
    "q=%00",
  ]) {
    assert.equal(parsePersonnelLocation(search), undefined, search)
  }
  assert.equal(parsePersonnelLocation("", "#old"), undefined)
})
test("directory GET keeps nullable organization and exact decimal/historical years without private fields", async () => {
  const calls: { url: string; init?: RequestInit }[] = []
  const api = createPersonnelApi(async (input, init) => {
    calls.push({ url: String(input), init })
    if (String(input).startsWith("/api/personnel/7")) return response(detail)
    return response({ items: [{ person, load }], total: 1, page: 1, page_size: 20 })
  })
  const list = await api.list({ ...query, q: "_%" })
  assert.equal(list.items[0].person.department, null)
  assert.equal(list.items[0].load.estimate_hours, "120.50")
  const result = await api.detail(7, 1, 20)
  assert.equal(result.skills.items[0].years_experience, "99.9")
  assert.match(calls[0].url, /q=_%25/)
  assert.equal(calls[0].init?.cache, "no-store")
  assert.equal(calls[0].init?.credentials, "same-origin")
  assert.equal(calls[0].init?.redirect, "error")
  assert.ok(calls[0].init?.signal)
  for (const years of [null, "0.0", "100.1"]) {
    const parsed = await createPersonnelApi(async () =>
      response({
        ...detail,
        skills: {
          ...detail.skills,
          items: [{ ...detail.skills.items[0], years_experience: years }],
        },
      }),
    ).detail(7, 1, 20)
    assert.equal(parsed.skills.items[0].years_experience, years)
  }
})
test("directory response rejects mixed administrative/private payloads and mismatched pagination", async () => {
  const invalid = [
    { ...detail, email: "secret@example.invalid" },
    { ...detail, person: { ...person, phone: "123" } },
    { ...detail, person: { ...person, employee_id: 8 } },
    { ...detail, cv_available: true },
    { ...detail, skills: { ...detail.skills, page: 2 } },
    {
      ...detail,
      skills: { ...detail.skills, items: [{ ...detail.skills.items[0], note: "private" }] },
    },
    { ...detail, load: { ...load, estimate_hours: 120.5 } },
  ]
  for (const value of invalid)
    await assert.rejects(
      createPersonnelApi(async () => response(value)).detail(7, 1, 20),
      (error: unknown) => error instanceof AuthError && error.code === "INVALID_RESPONSE",
    )
})
test("all picker pages are read including options beyond first 100", async () => {
  const calls: string[] = []
  const api = createPersonnelApi(async (input) => {
    const url = new URL(String(input), "http://test.invalid"),
      p = Number(url.searchParams.get("page")),
      items = []
    calls.push(url.pathname + url.search)
    const total = 101
    let last = 100
    if (p === 2) last = 101
    for (let id = (p - 1) * 100 + 1; id <= last; id++) {
      if (url.pathname === "/api/skills")
        items.push({ id, name: `Kỹ năng ${id}`, category: { id: 1, name: "Nhóm" } })
      else items.push({ id, name: `Danh mục ${id}` })
    }
    if (url.pathname === "/api/skills") return response({ items, total, page: p, page_size: 100 })
    return response({ items, pagination: { total, page: p, page_size: 100 } })
  })
  const pickers = await api.pickers()
  assert.equal(pickers.departments.at(-1)?.id, 101)
  assert.equal(pickers.positions.at(-1)?.id, 101)
  assert.equal(pickers.skills.at(-1)?.id, 101)
  assert.equal(calls.length, 6)
})
test("HTTP access failure is preserved and pre-aborted signal reaches request", async () => {
  const controller = new AbortController()
  controller.abort()
  let aborted = false
  const api = createPersonnelApi(async (_input, init) => {
    aborted = init?.signal?.aborted === true
    return new Response(JSON.stringify({ code: "FORBIDDEN" }), {
      status: 403,
      headers: { "Content-Type": "application/json" },
    })
  })
  await assert.rejects(
    api.list(query, controller.signal),
    (error: unknown) => error instanceof AuthError && error.status === 403,
  )
  assert.equal(aborted, true)
})

import test from "node:test"
import assert from "node:assert/strict"
import {
  AssignmentError,
  assignmentCandidateQuery,
  assignmentPayload,
  createAssignmentApi,
  type AssignmentDraftItem,
} from "./assignment-api.ts"
const key = "a0000000-0000-4000-8000-000000000001"
const item: AssignmentDraftItem = {
  task_id: 1,
  employee_id: 8,
  spec_fingerprint: "a".repeat(64),
  skill_fingerprint: "b".repeat(64),
  adjust_reason: null,
}
const person = {
  employee_id: 8,
  employee_code: "NV008",
  fullname: "Nhân viên",
  department: null,
  position: null,
  job_level: null,
}
const load = { open_task_count: 1, estimate_hours: "999999999999.00", open_project_count: 1 }
const skill = {
  skill_id: 4,
  skill_name: "Go",
  required_level: "BASIC",
  is_mandatory: true,
  official_level: null,
  years_experience: "999.9",
  meets_level: false,
}
const candidate = {
  person,
  skills: [skill],
  skill_fingerprint: "b".repeat(64),
  requires_override: true,
  load,
}
const result = {
  project_id: 3,
  items: [{ assignment_id: 6, task_id: 1, employee_id: 8, assigned_at: "2026-12-13T00:00:00Z" }],
  committed_at: "2026-12-13T00:00:00Z",
  replayed: false,
}
function json(value: unknown, status = 200) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}
function issue(code: string) {
  return (error: unknown) => error instanceof AssignmentError && error.code === code
}

test("candidate query keeps decimal string, requires skill for minimums, and limits new input to60", () => {
  assert.equal(
    assignmentCandidateQuery({
      q: "\u0085 Go \u0085",
      page: 1,
      pageSize: 20,
      skillId: 4,
      minYears: "0",
      minLevel: "BASIC",
    }).get("min_years"),
    "0.0",
  )
  assert.equal(
    assignmentCandidateQuery({ q: "", page: 1, pageSize: 20, skillId: 4, minYears: "60" }).get(
      "min_years",
    ),
    "60.0",
  )
  for (const minYears of ["60.1", "61", "1.25", "01", "-1", "1e1"])
    assert.throws(
      () => assignmentCandidateQuery({ q: "", page: 1, pageSize: 20, skillId: 4, minYears }),
      issue("VALIDATION_ERROR"),
    )
  assert.throws(
    () => assignmentCandidateQuery({ q: "", page: 1, pageSize: 20, minYears: "0" }),
    issue("VALIDATION_ERROR"),
  )
  assert.throws(
    () => assignmentCandidateQuery({ q: "", page: 2, pageSize: 20, employeeId: 8 }),
    issue("VALIDATION_ERROR"),
  )
})
test("payload preserves fingerprints, trims Unicode reason and validates codepoints and batch limits", () => {
  const body = JSON.parse(
    assignmentPayload([{ ...item, adjust_reason: `\u0085 ${"😀".repeat(2000)} \u0085` }]),
  )
  assert.equal([...body.items[0].adjust_reason].length, 2000)
  assert.equal(body.items[0].spec_fingerprint, item.spec_fingerprint)
  assert.throws(
    () => assignmentPayload([{ ...item, adjust_reason: "😀".repeat(2001) }]),
    issue("VALIDATION_ERROR"),
  )
  assert.throws(
    () => assignmentPayload([{ ...item, adjust_reason: "\u0085 " }]),
    issue("VALIDATION_ERROR"),
  )
  assert.throws(
    () => assignmentPayload([{ ...item, adjust_reason: "\uD800" }]),
    issue("VALIDATION_ERROR"),
  )
  assert.throws(() => assignmentPayload([item, item]), issue("VALIDATION_ERROR"))
  assert.throws(
    () => assignmentPayload(Array.from({ length: 21 }, (_, n) => ({ ...item, task_id: n + 1 }))),
    issue("VALIDATION_ERROR"),
  )
})
test("serialized UTF8 body boundary checks bytes, never truncates or splits", () => {
  const items = Array.from({ length: 20 }, (_, n) => ({
    ...item,
    task_id: n + 1,
    adjust_reason: "a".repeat(2000),
  }))
  const base = assignmentPayload(items)
  const byteCount = new TextEncoder().encode(base).length
  const missingBytes = 65536 - byteCount
  let remaining = missingBytes
  const boundary = items.map((row) => {
    const replace = Math.min(2000, remaining)
    remaining -= replace
    return { ...row, adjust_reason: "é".repeat(replace) + "a".repeat(2000 - replace) }
  })
  assert.equal(remaining, 0)
  assert.equal(new TextEncoder().encode(assignmentPayload(boundary)).length, 65536)
  const index = boundary.findIndex((row) => row.adjust_reason.includes("a"))
  boundary[index].adjust_reason = boundary[index].adjust_reason.replace("a", "é")
  assert.throws(() => assignmentPayload(boundary), issue("PAYLOAD_TOO_LARGE"))
  assert.equal(items[0].adjust_reason, "a".repeat(2000))
})
test("candidate DTO keeps historical years/null projection, rejects unexpected PII and wrong exact employee", async () => {
  let response: { items: unknown[]; total: number; page: number; page_size: number } = {
    items: [candidate],
    total: 1,
    page: 1,
    page_size: 20,
  }
  const api = createAssignmentApi(async () => json(response))
  const found = await api.candidates(3, 1, { q: "", page: 1, pageSize: 20, employeeId: 8 })
  assert.equal(found.items[0].skills[0].years_experience, "999.9")
  assert.equal(found.items[0].person.position, null)
  response = {
    ...response,
    items: [{ ...candidate, person: { ...person, email: "private" } }],
  }
  await assert.rejects(
    api.candidates(3, 1, { q: "", page: 1, pageSize: 20 }),
    issue("INVALID_RESPONSE"),
  )
  response = { ...response, items: [candidate] }
  await assert.rejects(
    api.candidates(3, 1, { q: "", page: 1, pageSize: 20, employeeId: 9 }),
    issue("INVALID_RESPONSE"),
  )
})
test("confirm sends one exact payload/key with CSRF and credentials; errors have no response body leakage", async () => {
  let calls = 0
  const body = assignmentPayload([item])
  const api = createAssignmentApi(async (url, init) => {
    calls++
    assert.equal(url, "/api/projects/3/assignments")
    assert.equal(init?.method, "POST")
    assert.equal(init?.body, body)
    assert.equal(init?.credentials, "same-origin")
    assert.equal(init?.cache, "no-store")
    assert.equal(init?.redirect, "error")
    assert.equal(new Headers(init?.headers).get("Idempotency-Key"), key)
    assert.equal(new Headers(init?.headers).get("X-CSRF-Token"), "csrf")
    return json(result, 201)
  })
  assert.equal((await api.confirm(3, body, key, "csrf")).items[0].assignment_id, 6)
  assert.equal(calls, 1)
  const failure = createAssignmentApi(async () => {
    throw new Error("private SQL")
  })
  await assert.rejects(
    failure.confirm(3, body, key, "csrf"),
    (error: unknown) =>
      error instanceof AssignmentError &&
      error.code === "NETWORK_ERROR" &&
      !error.message.includes("SQL"),
  )
})
test("lookup has no confirmation key header, validates recorded batch and preserves RESULT_NOT_FOUND", async () => {
  const api = createAssignmentApi(async (url, init) => {
    assert.equal(url, "/api/projects/3/assignment-results")
    assert.equal(new Headers(init?.headers).has("Idempotency-Key"), false)
    assert.deepEqual(JSON.parse(String(init?.body)), { idempotency_key: key })
    return json({ ...result, replayed: true })
  })
  assert.equal((await api.lookup(3, key, [item], "csrf")).replayed, true)
  await assert.rejects(
    api.lookup(3, key, [{ ...item, employee_id: 9 }], "csrf"),
    issue("INVALID_RESPONSE"),
  )
  const absent = createAssignmentApi(async () =>
    json({ code: "RESULT_NOT_FOUND", message: "private" }, 404),
  )
  await assert.rejects(absent.lookup(3, key, [item], "csrf"), issue("RESULT_NOT_FOUND"))
})
test("preview rejects mismatched batch instead of displaying another task or employee", async () => {
  const api = createAssignmentApi(async () =>
    json({
      project_id: 3,
      items: [
        {
          task_id: 2,
          employee_id: 8,
          requires_override: false,
          override_reason_provided: false,
          skills: [skill],
        },
      ],
      people: [
        {
          employee_id: 8,
          current_load: load,
          added_task_count: 1,
          added_estimate_hours: "2.00",
          projected_load: load,
        },
      ],
      observed_at: "2026-12-13T00:00:00Z",
    }),
  )
  await assert.rejects(api.preview(3, assignmentPayload([item]), "csrf"), issue("INVALID_RESPONSE"))
})

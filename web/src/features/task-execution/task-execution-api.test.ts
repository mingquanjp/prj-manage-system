import test from "node:test"
import assert from "node:assert/strict"
import {
  buildSubmitInput,
  createTaskExecutionApi,
  serializeTaskBody,
  TaskExecutionError,
  taskExecutionOutcomeUnknown,
  validEvidenceLink,
  validateTaskText,
} from "./task-execution-api.ts"

const expected = { expected_assignment_id: 8, expected_status_history_id: 21 }
const key = "10000000-0000-4000-8000-000000000001"
const person = { employee_id: 9, employee_code: "NV009", fullname: "Nhân viên tổng hợp" }
const task = {
  task_id: 2,
  task_code: "WEB-1",
  task_name: "Kết quả",
  project_id: 3,
  project_code: "WEB",
  project_name: "Dự án",
  project_status: "IN_PROGRESS",
  task_status: "PENDING_REVIEW",
}
const spec = {
  description: "Đầu ra đã giao",
  acceptance_criteria: "Đạt tiêu chí đã giao",
  estimate_hours: "2.00",
  priority: "MEDIUM",
  planned_start_date: null,
  planned_end_date: null,
  requirements: [
    {
      skill_id: 4,
      skill_name: "Go",
      category_name: "Backend",
      required_level: "BASIC",
      weight: 2,
      is_mandatory: true,
    },
  ],
}
const receipt = {
  submission_id: 11,
  task_id: 2,
  assignment_id: 8,
  submitted_at: "2026-12-23T09:00:00Z",
}
const detail = {
  submission_id: 11,
  task,
  spec,
  assignment_id: 8,
  submitted_by: person,
  submitted_at: receipt.submitted_at,
  result_summary: "Kết quả đã nộp",
  evidence_links: ["https://example.invalid/result"],
  log_snapshot: { schema_version: 2, logs: [] },
  review: null,
  can_review: true,
}
function json(value: unknown, status = 200) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}
function issue(code: string) {
  return (error: unknown) => error instanceof TaskExecutionError && error.code === code
}

test("submit normalizes Unicode once, keeps link order, and excludes client actor/state", () => {
  const payload = buildSubmitInput(
    expected,
    `\u0085 ${"😀".repeat(2000)} \u0085`,
    "\n HTTPS://example.invalid/a?x=1 \n\nhttps://example.invalid/b#fragment\n",
  )
  assert.equal([...payload.result_summary].length, 2000)
  assert.deepEqual(payload.evidence_links, [
    "HTTPS://example.invalid/a?x=1",
    "https://example.invalid/b#fragment",
  ])
  assert.deepEqual(Object.keys(payload), [
    "expected_assignment_id",
    "expected_status_history_id",
    "result_summary",
    "evidence_links",
  ])
  assert.equal(validateTaskText("\u0085 ", false), null)
  for (const summary of ["\u0085 ", "😀".repeat(2001), "\uD800", "n\0ul"])
    assert.throws(() => buildSubmitInput(expected, summary, ""), issue("VALIDATION_ERROR"))
  assert.throws(
    () => buildSubmitInput({ ...expected, expected_assignment_id: 0 }, "Kết quả", ""),
    issue("VALIDATION_ERROR"),
  )
})

test("evidence accepts only bounded absolute http/https without credentials/control/whitespace", () => {
  assert.ok(validEvidenceLink("HTTPS://example.invalid/a?x=1#done"))
  for (const link of [
    "/relative",
    "javascript:alert(1)",
    "https:///path",
    "https://u:p@example.invalid/a",
    "https://@example.invalid/a",
    "https://example.invalid/a b",
    "https://example.invalid/a\u0085b",
    "https://example.invalid/a\u0001",
    "https://example.invalid/" + "a".repeat(2048),
  ]) {
    assert.equal(validEvidenceLink(link), false, link)
    assert.throws(() => buildSubmitInput(expected, "Kết quả", link), issue("VALIDATION_ERROR"))
  }
  assert.throws(
    () =>
      buildSubmitInput(expected, "Kết quả", Array(11).fill("https://example.invalid").join("\n")),
    issue("VALIDATION_ERROR"),
  )
})

test("UTF-8 body checks actual serialized bytes at65536/65537 without truncation", () => {
  const prefix = JSON.stringify({ text: "" }).length
  const value = { text: "a".repeat(65536 - prefix) }
  assert.equal(new TextEncoder().encode(serializeTaskBody(value)).length, 65536)
  assert.throws(() => serializeTaskBody({ text: value.text + "a" }), issue("PAYLOAD_TOO_LARGE"))
  assert.throws(
    () =>
      buildSubmitInput(
        expected,
        "Kết quả",
        Array(10)
          .fill("https://example.invalid/" + "😀".repeat(1800))
          .join("\n"),
      ),
    issue("PAYLOAD_TOO_LARGE"),
  )
})

test("submit sends canonical body and cookie/CSRF/key boundaries without replay", async () => {
  const calls: { path: string; init?: RequestInit }[] = []
  const api = createTaskExecutionApi(async (path, init) => {
    calls.push({ path: String(path), init })
    return json({ receipt, idempotent_replay: false }, 201)
  })
  const payload = buildSubmitInput(expected, "Kết quả", "https://example.invalid/a")
  const result = await api.submit(2, payload, key, "csrf")
  assert.equal(result.receipt.submission_id, 11)
  assert.equal(calls.length, 1)
  assert.equal(calls[0].path, "/api/my-tasks/2/submissions")
  const init = calls[0].init!
  assert.equal(init.credentials, "same-origin")
  assert.equal(init.cache, "no-store")
  assert.equal(init.redirect, "error")
  assert.equal(init.method, "POST")
  const headers = new Headers(init.headers)
  assert.equal(headers.get("X-CSRF-Token"), "csrf")
  assert.equal(headers.get("Idempotency-Key"), key)
  assert.deepEqual(JSON.parse(String(init.body)), payload)
  assert.equal(init.signal?.aborted, false)
  await assert.rejects(
    api.submit(2, payload, "1000000A-0000-4000-8000-000000000001", "csrf"),
    issue("VALIDATION_ERROR"),
  )
  assert.equal(calls.length, 1)
})

test("replay status and receipt must match task/assignment without fetching or mutating again", async () => {
  let calls = 0
  const payload = buildSubmitInput(expected, "Kết quả", "")
  const api = createTaskExecutionApi(async () => {
    calls++
    return json({ receipt, idempotent_replay: true })
  })
  assert.equal((await api.submit(2, payload, key, "csrf")).idempotent_replay, true)
  assert.equal(calls, 1)
  for (const [value, status] of [
    [{ receipt, idempotent_replay: false }, 200],
    [{ receipt, idempotent_replay: true }, 201],
    [{ receipt: { ...receipt, task_id: 99 }, idempotent_replay: false }, 201],
    [{ receipt: { ...receipt, assignment_id: 99 }, idempotent_replay: false }, 201],
  ] as const) {
    await assert.rejects(
      createTaskExecutionApi(async () => json(value, status)).submit(2, payload, key, "csrf"),
      issue("INVALID_RESPONSE"),
    )
  }
})

test("lookup is a manual POST read with key only in body and no submission replay", async () => {
  const calls: { path: string; init?: RequestInit }[] = []
  const api = createTaskExecutionApi(async (path, init) => {
    calls.push({ path: String(path), init })
    return json(receipt)
  })
  assert.deepEqual(await api.lookup(2, key, "csrf"), receipt)
  assert.equal(calls.length, 1)
  assert.equal(calls[0].path, "/api/my-tasks/2/submission-result")
  assert.deepEqual(JSON.parse(String(calls[0].init?.body)), { idempotency_key: key })
  assert.equal(new Headers(calls[0].init?.headers).has("Idempotency-Key"), false)
})

test("execution/read DTO reject unrelated PII, task mismatch, and snapshot assignment mismatch", async () => {
  assert.deepEqual(await createTaskExecutionApi(async () => json(detail)).submission(11), detail)
  for (const value of [
    { ...detail, email: "private@example.invalid" },
    { ...detail, submission_id: 12 },
    { ...detail, evidence_links: ["javascript:alert(1)"] },
    { ...detail, spec: { ...spec, address: "private" } },
    {
      ...detail,
      log_snapshot: {
        schema_version: 2,
        logs: [
          {
            timelog_id: 1,
            assignment_id: 99,
            work_date: "2026-12-23",
            duration_minutes: 60,
            description: "Nội dung",
            over_daily_limit_reason: null,
          },
        ],
      },
    },
  ]) {
    await assert.rejects(
      createTaskExecutionApi(async () => json(value)).submission(11),
      issue("INVALID_RESPONSE"),
    )
  }
  const execution = {
    task,
    spec,
    assignment_id: 8,
    assigned_at: receipt.submitted_at,
    assigned_by: person,
    last_status_history_id: 21,
    allowed_actions: ["SUBMIT"],
  }
  assert.deepEqual(
    await createTaskExecutionApi(async () => json(execution)).execution(2),
    execution,
  )
  await assert.rejects(
    createTaskExecutionApi(async () =>
      json({ ...execution, allowed_actions: ["ACCEPT"] }),
    ).execution(2),
    issue("INVALID_RESPONSE"),
  )
})

test("paged history/contributions/review queries stay purpose-specific and reject off-scope rows", async () => {
  const paths: string[] = []
  const contribution = {
    assignment_id: 8,
    task_id: 2,
    task_code: "WEB-1",
    task_name: "Kết quả",
    project_id: 3,
    project_code: "WEB",
    project_name: "Dự án",
    assigned_at: receipt.submitted_at,
    ended_at: receipt.submitted_at,
    end_reason: "DONE",
  }
  const api = createTaskExecutionApi(async (path) => {
    paths.push(String(path))
    return json({ items: [contribution], total: 1, page: 1, page_size: 20 })
  })
  await api.contributions({ page: 1, pageSize: 20, taskId: 2, projectId: 3 })
  assert.equal(paths[0], "/api/my-contributions?page=1&page_size=20&task_id=2&project_id=3")
  await assert.rejects(
    api.contributions({ page: 1, pageSize: 20, taskId: 99 }),
    issue("INVALID_RESPONSE"),
  )
  await assert.rejects(api.contributions({ page: 1, pageSize: 101 }), issue("VALIDATION_ERROR"))
  const rows = [
    {
      submission_id: 11,
      task_id: 2,
      assignment_id: 8,
      submitted_at: receipt.submitted_at,
      review: null,
    },
  ]
  const history = createTaskExecutionApi(async (path) => {
    paths.push(String(path))
    return json({ items: rows, total: 1, page: 1, page_size: 20 })
  })
  await history.submissions(2, { page: 1, pageSize: 20, assignmentId: 8 })
  assert.ok(paths.at(-1)?.endsWith("/api/tasks/2/submissions?page=1&page_size=20&assignment_id=8"))
  await assert.rejects(
    history.submissions(2, { page: 1, pageSize: 20, assignmentId: 99 }),
    issue("INVALID_RESPONSE"),
  )
  const reviewApi = createTaskExecutionApi(async (path) => {
    paths.push(String(path))
    return json({ items: [], total: 0, page: 1, page_size: 20 })
  })
  await reviewApi.reviews(3, { page: 1, pageSize: 20, q: "\u0085 %_ \u0085" })
  assert.equal(new URL("https://example.invalid" + paths.at(-1)).searchParams.get("q"), "%_")
  await reviewApi.reviews(3, { page: 1, pageSize: 20, q: `\u0085 ${"a".repeat(150)} \u0085` })
  assert.equal(
    new URL("https://example.invalid" + paths.at(-1)).searchParams.get("q"),
    "a".repeat(150),
  )
  await assert.rejects(
    reviewApi.reviews(3, { page: 1, pageSize: 20, q: `\uFEFF${"a".repeat(150)}` }),
    issue("VALIDATION_ERROR"),
  )
  await assert.rejects(
    reviewApi.reviews(3, { page: 1, pageSize: 20, q: "a".repeat(151) }),
    issue("VALIDATION_ERROR"),
  )
})

test("transition and decision preserve the selected baseline/submission and normalize reason", async () => {
  const calls: { path: string; body: unknown }[] = []
  const transition = {
    task_id: 2,
    assignment_id: 8,
    task_status: "PAUSED",
    status_history_id: 22,
    occurred_at: receipt.submitted_at,
  }
  const api = createTaskExecutionApi(async (path, init) => {
    calls.push({ path: String(path), body: JSON.parse(String(init?.body)) })
    return json(transition)
  })
  await api.transition(2, "pause", expected, "csrf", "\u0085 Chờ thông tin \u0085")
  assert.deepEqual(calls[0].body, { ...expected, reason: "Chờ thông tin" })
  const review = {
    result: "REJECTED",
    reviewed_by: person,
    reviewed_at: receipt.submitted_at,
    comment: "Bổ sung tiêu chí 2",
  }
  const decisionApi = createTaskExecutionApi(async (path, init) => {
    calls.push({ path: String(path), body: JSON.parse(String(init?.body)) })
    return json({
      submission_id: 11,
      assignment_id: 8,
      task_id: 2,
      task_status: "IN_PROGRESS",
      review,
    })
  })
  await decisionApi.decide(11, "request-changes", "\u0085 Bổ sung tiêu chí 2 \u0085", "csrf")
  assert.equal(calls[1].path, "/api/task-submissions/11/request-changes")
  assert.deepEqual(calls[1].body, { reason: "Bổ sung tiêu chí 2" })
  await assert.rejects(
    decisionApi.decide(11, "request-changes", " ", "csrf"),
    issue("VALIDATION_ERROR"),
  )
})

test("network/unknown outcome are separate from typed DB failure and never trigger retry", async () => {
  let calls = 0
  const api = createTaskExecutionApi(async () => {
    calls++
    throw new Error("socket closed")
  })
  const payload = buildSubmitInput(expected, "Kết quả", "")
  await assert.rejects(api.submit(2, payload, key, "csrf"), issue("NETWORK_ERROR"))
  assert.equal(calls, 1)
  assert.equal(taskExecutionOutcomeUnknown(new TaskExecutionError(0, "NETWORK_ERROR")), true)
  assert.equal(
    taskExecutionOutcomeUnknown(new TaskExecutionError(503, "COMMIT_OUTCOME_UNKNOWN")),
    true,
  )
  assert.equal(
    taskExecutionOutcomeUnknown(new TaskExecutionError(503, "SERVICE_UNAVAILABLE")),
    false,
  )
  assert.equal(taskExecutionOutcomeUnknown(new TaskExecutionError(500, "INTERNAL_ERROR")), false)
  assert.equal(taskExecutionOutcomeUnknown(new TaskExecutionError(409, "STALE_TASK")), false)
  for (const response of [
    new Response("proxy unavailable", { status: 503, headers: { "Content-Type": "text/html" } }),
    json({ code: "SERVICE_UNAVAILABLE" }, 502),
  ]) {
    try {
      await createTaskExecutionApi(async () => response).submit(2, payload, key, "csrf")
      assert.fail("proxy error must reject")
    } catch (error) {
      assert.equal(taskExecutionOutcomeUnknown(error), true)
    }
  }
  await assert.rejects(
    createTaskExecutionApi(async () =>
      json({ code: "SERVICE_UNAVAILABLE", message: "Lỗi dịch vụ", request_id: "req-1" }, 503),
    ).submit(2, payload, key, "csrf"),
    (error: unknown) => error instanceof TaskExecutionError && !taskExecutionOutcomeUnknown(error),
  )
  const controller = new AbortController()
  controller.abort()
  await assert.rejects(
    createTaskExecutionApi(async (_path, init) => {
      assert.equal(init?.signal?.aborted, true)
      throw new Error("abort")
    }).execution(2, controller.signal),
    issue("NETWORK_ERROR"),
  )
})

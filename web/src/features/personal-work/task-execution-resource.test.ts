import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import { createTaskExecutionResource } from "./task-execution-resource.ts"
import type {
  TaskExecutionApi,
  Execution,
  Receipt,
  SubmitOutcome,
  SubmissionDetail,
  ContributionDetail,
} from "../task-execution/task-execution-api.ts"
const person = { employee_id: 2, employee_code: "E2", fullname: "Người giao tổng hợp" }
const spec: Execution["spec"] = {
  description: "Đầu ra",
  acceptance_criteria: "Đúng tiêu chí",
  estimate_hours: "2.50",
  priority: "MEDIUM",
  planned_start_date: null,
  planned_end_date: null,
  requirements: [
    {
      skill_id: 3,
      skill_name: "Go",
      category_name: "Backend",
      required_level: "BASIC",
      weight: 1,
      is_mandatory: true,
    },
  ],
}
const execution: Execution = {
  task: {
    task_id: 7,
    task_code: "P-1",
    task_name: "Đầu ra tổng hợp",
    project_id: 8,
    project_code: "P",
    project_name: "Dự án tổng hợp",
    project_status: "IN_PROGRESS",
    task_status: "IN_PROGRESS",
  },
  spec,
  assignment_id: 70,
  assigned_at: "2026-12-23T00:00:00Z",
  assigned_by: person,
  last_status_history_id: 11,
  allowed_actions: ["PAUSE", "SUBMIT"],
}
const receipt: Receipt = {
  submission_id: 19,
  task_id: 7,
  assignment_id: 70,
  submitted_at: "2026-12-23T02:00:00Z",
}
const detail: SubmissionDetail = {
  submission_id: 19,
  task: execution.task,
  spec,
  assignment_id: 70,
  submitted_by: person,
  submitted_at: receipt.submitted_at,
  result_summary: "Kết quả",
  evidence_links: [],
  log_snapshot: { schema_version: 2, logs: [] },
  review: null,
  can_review: false,
}
const contribution: ContributionDetail = {
  contribution: {
    assignment_id: 70,
    task_id: 7,
    task_code: "P-1",
    task_name: "Đầu ra tổng hợp",
    project_id: 8,
    project_code: "P",
    project_name: "Dự án tổng hợp",
    assigned_at: execution.assigned_at,
    ended_at: "2026-12-23T03:00:00Z",
    end_reason: "DONE",
  },
  spec,
  assigned_by: person,
  ended_by: person,
}
const key = "10000000-0000-4000-8000-000000000089"
async function setup(
  overrides: Partial<TaskExecutionApi> = {},
  csrf: () => Promise<string> = async () => "csrf",
) {
  let principal: Principal = {
    user_id: 1,
    employee_id: 101,
    employee_code: "E101",
    fullname: "Nhân viên tổng hợp",
    must_change_password: false,
    system_roles: [],
  }
  let meError = false
  const session = createAuthSession({
    me: async () => {
      if (meError) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return principal
    },
    csrf,
    login: async () => principal,
    logout: async () => {},
    changePassword: async () => {},
  })
  await session.check()
  const api: TaskExecutionApi = {
    execution: async () => execution,
    transition: async () => ({
      task_id: 7,
      assignment_id: 70,
      task_status: "PAUSED",
      status_history_id: 12,
      occurred_at: receipt.submitted_at,
    }),
    submit: async () => ({ receipt, idempotent_replay: false }),
    lookup: async () => receipt,
    contributions: async () => ({
      items: [contribution.contribution],
      page: 1,
      page_size: 20,
      total: 1,
    }),
    contribution: async () => contribution,
    submissions: async () => ({ items: [], total: 0, page: 1, page_size: 20 }),
    submission: async () => detail,
    reviews: async () => ({ items: [], total: 0, page: 1, page_size: 20 }),
    decide: async () => {
      throw new Error("Không thuộc luồng chính chủ")
    },
    ...overrides,
  }
  const resource = createTaskExecutionResource(api, session, () => key),
    disconnect = resource.connect()
  await resource.loadTask(7)
  return {
    resource,
    api,
    session,
    disconnect,
    failMe: () => {
      meError = true
    },
    limited: () => {
      principal = { ...principal, must_change_password: true }
    },
  }
}
function readySubmit(resource: ReturnType<typeof createTaskExecutionResource>) {
  resource.openDraft("submit")
  resource.updateDraft({
    summary: "Đã hoàn thành tiêu chí",
    links: "https://example.invalid/result",
  })
  resource.confirmDraft()
}
function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

test("refresh preserves expected snapshot and cancel never posts", async () => {
  let posts = 0
  const c = await setup({
    submit: async (_task, payload) => {
      posts++
      assert.equal(payload.expected_status_history_id, 11)
      throw new AuthError(409, "STALE_TASK")
    },
  })
  readySubmit(c.resource)
  c.api.execution = async () => ({ ...execution, last_status_history_id: 22 })
  await c.resource.loadTask(7, true)
  assert.equal(c.resource.getSnapshot().draft?.expected.expected_status_history_id, 11)
  await c.resource.save()
  await c.resource.save()
  assert.equal(posts, 1)
  assert.equal(c.resource.getSnapshot().mustReload, true)
  c.resource.cancelDraft()
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.equal(posts, 1)
  c.disconnect()
})
test("background503 keeps draft and expected values without inventing success", async () => {
  const c = await setup()
  readySubmit(c.resource)
  const pending = c.resource.getSnapshot().draft
  c.api.execution = async () => {
    throw new AuthError(503, "SERVICE_UNAVAILABLE")
  }
  await c.resource.loadTask(7, true)
  assert.deepEqual(c.resource.getSnapshot().draft, pending)
  assert.equal(c.resource.getSnapshot().execution?.assignment_id, 70)
  assert.equal(c.resource.getSnapshot().success, "")
  c.disconnect()
})
test("unknown submit keeps key through RESULT_NOT_FOUND and backgroundDONE; only lookup resolves", async () => {
  let submits = 0,
    reads = 0,
    lookups = 0
  const c = await setup({
    submit: async (_id, _payload, used) => {
      submits++
      assert.equal(used, key)
      throw new AuthError(0, "NETWORK_ERROR")
    },
    lookup: async (_id, used) => {
      lookups++
      assert.equal(used, key)
      throw new AuthError(409, "RESULT_NOT_FOUND")
    },
  })
  readySubmit(c.resource)
  await c.resource.save()
  const pending = c.resource.getSnapshot().draft
  c.api.execution = async () => {
    reads++
    throw new AuthError(404, "NOT_FOUND")
  }
  await c.resource.loadTask(7, true)
  c.resource.openDraft("submit")
  c.resource.updateDraft({ summary: "Không được đổi" })
  await c.resource.save()
  await c.resource.reconcile()
  assert.equal(reads, 0)
  assert.equal(submits, 1)
  assert.equal(lookups, 1)
  assert.equal(c.resource.getSnapshot().unknown, true)
  assert.deepEqual(c.resource.getSnapshot().draft, pending)
  c.api.lookup = async () => receipt
  c.api.execution = async () => execution
  await c.resource.reconcile()
  assert.deepEqual(c.resource.getSnapshot().receipt, receipt)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.equal(c.resource.getSnapshot().submission?.submission_id, 19)
  assert.equal(submits, 1)
  c.disconnect()
})
test("receipt survives detailGET503 after successful submit", async () => {
  let submits = 0
  const c = await setup({
    submit: async () => {
      submits++
      return { receipt, idempotent_replay: false }
    },
    submission: async () => {
      throw new AuthError(503, "SERVICE_UNAVAILABLE")
    },
  })
  readySubmit(c.resource)
  await c.resource.save()
  assert.deepEqual(c.resource.getSnapshot().receipt, receipt)
  assert.match(c.resource.getSnapshot().success, /Đã nộp/)
  assert.equal(c.resource.getSnapshot().submission, undefined)
  assert.notEqual(c.resource.getSnapshot().submissionMessage, "")
  await c.resource.save()
  assert.equal(submits, 1)
  c.disconnect()
})
test("execution404 reads ended contribution and history scoped to own assignment", async () => {
  const assignments: number[] = []
  const c = await setup({
    execution: async () => {
      throw new AuthError(404, "NOT_FOUND")
    },
    submissions: async (_id, query) => {
      assignments.push(query.assignmentId!)
      return { items: [], total: 0, page: 1, page_size: 20 }
    },
  })
  assert.equal(c.resource.getSnapshot().execution, undefined)
  assert.equal(c.resource.getSnapshot().contribution?.contribution.assignment_id, 70)
  assert.deepEqual(assignments, [70])
  c.resource.openDraft("submit")
  assert.equal(c.resource.getSnapshot().draft, undefined)
  c.disconnect()
})
test("403 clears draft and aborts oldGET before me503; response cannot restore private data", async () => {
  const late = deferred<SubmissionDetail>()
  let signal: AbortSignal | undefined
  const c = await setup({
    submission: async (_id, current) => {
      signal = current
      return late.promise
    },
  })
  readySubmit(c.resource)
  const pending = c.resource.loadSubmission(19)
  c.failMe()
  c.api.execution = async () => {
    throw new AuthError(403, "FORBIDDEN")
  }
  await c.resource.loadTask(7, true)
  assert.equal(signal?.aborted, true)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.equal(c.resource.getSnapshot().execution, undefined)
  assert.equal(c.resource.getSnapshot().denied, true)
  late.resolve(detail)
  await pending
  assert.equal(c.resource.getSnapshot().submission, undefined)
  c.disconnect()
})
test("limited session clears private draft and discards previousGET", async () => {
  const late = deferred<Execution>()
  const c = await setup()
  readySubmit(c.resource)
  c.api.execution = async () => late.promise
  const pending = c.resource.loadTask(7, true)
  c.limited()
  await c.session.refresh()
  late.resolve(execution)
  await pending
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.equal(c.resource.getSnapshot().execution, undefined)
  assert.equal(c.resource.getSnapshot().denied, true)
  c.disconnect()
})

test("unknown transition only reads current state and never claims its own command won", async () => {
  let writes = 0
  const c = await setup({
    transition: async () => {
      writes++
      throw new AuthError(503, "COMMIT_OUTCOME_UNKNOWN")
    },
  })
  c.resource.openDraft("pause")
  c.resource.updateDraft({ reason: "Chờ xác nhận" })
  c.resource.confirmDraft()
  await c.resource.save()
  assert.equal(c.resource.getSnapshot().unknown, true)
  await c.resource.save()
  assert.equal(writes, 1)
  c.api.execution = async () => ({
    ...execution,
    task: { ...execution.task, task_status: "PAUSED" },
    last_status_history_id: 12,
    allowed_actions: ["RESUME"],
  })
  await c.resource.reconcile()
  assert.equal(c.resource.getSnapshot().unknown, false)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.match(c.resource.getSnapshot().message, /không xác nhận/)
  assert.equal(c.resource.getSnapshot().success, "")
  assert.equal(writes, 1)
  c.disconnect()
})
test("assignment change drops prior draft and submission; ended selection survives refresh", async () => {
  const c = await setup()
  readySubmit(c.resource)
  await c.resource.loadSubmission(19)
  c.api.execution = async () => ({ ...execution, assignment_id: 71, last_status_history_id: 30 })
  await c.resource.loadTask(7, true)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.equal(c.resource.getSnapshot().submission, undefined)
  c.api.execution = async () => {
    throw new AuthError(404, "NOT_FOUND")
  }
  const assignments: number[] = []
  c.api.contribution = async (id) => {
    assignments.push(id)
    return { ...contribution, contribution: { ...contribution.contribution, assignment_id: id } }
  }
  await c.resource.loadTask(7, false, 69)
  await c.resource.loadTask(7, true)
  assert.deepEqual(assignments, [69, 69])
  assert.equal(c.resource.getSnapshot().contribution?.contribution.assignment_id, 69)
  c.disconnect()
})
test("execution404 then fallback503 removes current-assignment content rather than retaining PII", async () => {
  const c = await setup()
  readySubmit(c.resource)
  c.api.execution = async () => {
    throw new AuthError(404, "NOT_FOUND")
  }
  c.api.contributions = async () => {
    throw new AuthError(503, "SERVICE_UNAVAILABLE")
  }
  await c.resource.loadTask(7, true)
  assert.equal(c.resource.getSnapshot().execution, undefined)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  c.disconnect()
})

test("CSRF failure before callback keeps submission and transition safe to retry manually", async (t) => {
  for (const action of ["submit", "pause"] as const) {
    for (const code of ["NETWORK_ERROR", "INVALID_RESPONSE"]) {
      await t.test(action + ": " + code, async () => {
        let writes = 0,
          csrfCalls = 0
        const c = await setup(
          {
            submit: async () => {
              writes++
              return { receipt, idempotent_replay: false }
            },
            transition: async () => {
              writes++
              return {
                task_id: 7,
                assignment_id: 70,
                task_status: "PAUSED",
                status_history_id: 12,
                occurred_at: receipt.submitted_at,
              }
            },
          },
          async () => {
            csrfCalls++
            if (csrfCalls === 1) throw new AuthError(0, code)
            return "csrf"
          },
        )
        if (action === "submit") readySubmit(c.resource)
        else {
          c.resource.openDraft("pause")
          c.resource.updateDraft({ reason: "Chờ xác nhận" })
          c.resource.confirmDraft()
        }
        await c.resource.save()
        assert.equal(writes, 0)
        assert.equal(c.resource.getSnapshot().unknown, false)
        assert.equal(c.resource.getSnapshot().mustReload, false)
        assert.equal(c.resource.getSnapshot().draft?.confirming, true)
        assert.match(c.resource.getSnapshot().message, /Chưa gửi/)
        assert.equal(c.resource.getSnapshot().success, "")
        await c.resource.save()
        assert.equal(writes, 1)
        assert.equal(csrfCalls, 2)
        c.disconnect()
      })
    }
  }
})

test("explicit ended contribution stays read-only when same task also has an open assignment", async () => {
  let historyAssignment: number | undefined
  const c = await setup({
    execution: async () => ({ ...execution, assignment_id: 90 }),
    contributions: async () => ({
      items: [contribution.contribution],
      page: 1,
      page_size: 20,
      total: 1,
    }),
    submissions: async (_taskId, query) => {
      historyAssignment = query.assignmentId
      return { items: [], total: 0, page: 1, page_size: 20 }
    },
  })
  assert.equal(c.resource.getSnapshot().execution?.assignment_id, 90)
  await c.resource.loadTask(7, false, 70)
  assert.equal(c.resource.getSnapshot().execution, undefined)
  assert.equal(c.resource.getSnapshot().contribution?.contribution.assignment_id, 70)
  assert.equal(historyAssignment, 70)
  c.resource.openDraft("submit")
  assert.equal(c.resource.getSnapshot().draft, undefined)
  await c.resource.loadTask(7, true)
  assert.equal(c.resource.getSnapshot().execution, undefined)
  assert.equal(c.resource.getSnapshot().contribution?.contribution.assignment_id, 70)
  assert.equal(historyAssignment, 70)
  c.disconnect()
})

test("manual reload keeps selected ended turn; fresh screen still opens current execution", async () => {
  const c = await setup({ execution: async () => ({ ...execution, assignment_id: 90 }) })
  await c.resource.loadTask(7, false, 70)
  await c.resource.loadTask(7)
  assert.equal(c.resource.getSnapshot().execution, undefined)
  assert.equal(c.resource.getSnapshot().contribution?.contribution.assignment_id, 70)
  c.resource.close()
  await c.resource.loadTask(7)
  assert.equal(c.resource.getSnapshot().execution?.assignment_id, 90)
  assert.equal(c.resource.getSnapshot().contribution, undefined)
  c.disconnect()
})

test("confirmed navigation to another task clears unresolved draft instead of keeping previous task", async () => {
  let submits = 0
  const c = await setup({
    submit: async () => {
      submits++
      throw new AuthError(0, "NETWORK_ERROR")
    },
  })
  readySubmit(c.resource)
  await c.resource.save()
  assert.equal(c.resource.getSnapshot().unknown, true)
  assert.equal(c.resource.getSnapshot().draft?.key, key)
  c.api.execution = async (taskId) => ({
    ...execution,
    task: { ...execution.task, task_id: taskId, task_name: "Công việc mới" },
    assignment_id: 90,
  })
  await c.resource.loadTask(9)
  assert.equal(c.resource.getSnapshot().taskId, 9)
  assert.equal(c.resource.getSnapshot().execution?.task.task_id, 9)
  assert.equal(c.resource.getSnapshot().execution?.assignment_id, 90)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.equal(c.resource.getSnapshot().unknown, false)
  assert.equal(c.resource.getSnapshot().receipt, undefined)
  assert.equal(submits, 1)
  c.disconnect()
})

test("confirmed task change during pendingPOST drops old draft and ignores late commit receipt", async () => {
  const late = deferred<SubmitOutcome>(),
    sent = deferred<void>()
  let signal: AbortSignal | undefined,
    submits = 0
  const c = await setup({
    submit: async (_id, _payload, _key, _csrf, currentSignal) => {
      submits++
      signal = currentSignal
      sent.resolve()
      return late.promise
    },
  })
  readySubmit(c.resource)
  const saving = c.resource.save()
  await sent.promise
  assert.equal(c.resource.getSnapshot().saving, true)
  c.api.execution = async (taskId) => ({
    ...execution,
    task: { ...execution.task, task_id: taskId, task_name: "Công việc mới" },
    assignment_id: 90,
  })
  await c.resource.loadTask(9)
  assert.equal(signal?.aborted, true)
  assert.equal(c.resource.getSnapshot().taskId, 9)
  assert.equal(c.resource.getSnapshot().execution?.task.task_name, "Công việc mới")
  assert.equal(c.resource.getSnapshot().draft, undefined)
  assert.equal(c.resource.getSnapshot().saving, false)
  late.resolve({ receipt, idempotent_replay: false })
  await saving
  assert.equal(c.resource.getSnapshot().taskId, 9)
  assert.equal(c.resource.getSnapshot().execution?.assignment_id, 90)
  assert.equal(c.resource.getSnapshot().receipt, undefined)
  assert.equal(c.resource.getSnapshot().submission, undefined)
  assert.equal(c.resource.getSnapshot().success, "")
  assert.equal(submits, 1)
  c.disconnect()
})

test("new receipt invalidates empty history even when executionGET503 and submissionGET succeeds", async () => {
  const c = await setup()
  assert.equal(c.resource.getSnapshot().historyPhase, "ready")
  assert.equal(c.resource.getSnapshot().history?.total, 0)
  readySubmit(c.resource)
  c.api.execution = async () => {
    throw new AuthError(503, "SERVICE_UNAVAILABLE")
  }
  await c.resource.save()
  assert.deepEqual(c.resource.getSnapshot().receipt, receipt)
  assert.equal(c.resource.getSnapshot().history, undefined)
  assert.equal(c.resource.getSnapshot().historyPhase, "error")
  assert.match(c.resource.getSnapshot().historyMessage, /tải lại/)
  assert.equal(c.resource.getSnapshot().submission?.submission_id, receipt.submission_id)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  c.disconnect()
})

test("lookup receipt also invalidates old history before execution refresh can fail", async () => {
  const c = await setup({
    submit: async () => {
      throw new AuthError(0, "NETWORK_ERROR")
    },
  })
  readySubmit(c.resource)
  await c.resource.save()
  assert.equal(c.resource.getSnapshot().history?.total, 0)
  c.api.execution = async () => {
    throw new AuthError(503, "SERVICE_UNAVAILABLE")
  }
  await c.resource.reconcile()
  assert.deepEqual(c.resource.getSnapshot().receipt, receipt)
  assert.equal(c.resource.getSnapshot().history, undefined)
  assert.equal(c.resource.getSnapshot().historyPhase, "error")
  assert.equal(c.resource.getSnapshot().submission?.submission_id, receipt.submission_id)
  assert.equal(c.resource.getSnapshot().unknown, false)
  assert.equal(c.resource.getSnapshot().draft, undefined)
  c.disconnect()
})

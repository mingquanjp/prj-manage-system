import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import type { ReviewQueuePage, SubmissionDetail } from "../task-execution/task-execution-api.ts"
import {
  createTaskReviewResource,
  taskReviewDirty,
  type TaskReviewApi,
} from "./task-review-resource.ts"

const person = { employee_id: 11, employee_code: "EMP0011", fullname: "Người thực hiện" }
function detail(id = 21): SubmissionDetail {
  return {
    submission_id: id,
    task: {
      task_id: 3,
      task_code: "TEX-1",
      task_name: "Kiểm kết quả",
      project_id: 5,
      project_code: "TEX",
      project_name: "Dự án tổng hợp",
      project_status: "IN_PROGRESS",
      task_status: "PENDING_REVIEW",
    },
    spec: {
      description: "Đầu ra",
      acceptance_criteria: "Đúng tiêu chí",
      estimate_hours: "2.00",
      priority: "MEDIUM",
      planned_start_date: null,
      planned_end_date: null,
      requirements: [
        {
          skill_id: 8,
          skill_name: "Kỹ năng kiểm thử",
          category_name: "Chuyên môn",
          required_level: "BASIC",
          weight: 1,
          is_mandatory: true,
        },
      ],
    },
    assignment_id: 7,
    submitted_by: person,
    submitted_at: "2026-12-23T01:00:00Z",
    result_summary: "Kết quả tổng hợp",
    evidence_links: [],
    log_snapshot: { schema_version: 2, logs: [] },
    review: null,
    can_review: true,
  }
}
function queue(page = 1): ReviewQueuePage {
  return {
    items: [
      {
        submission_id: 21,
        assignment_id: 7,
        task_id: 3,
        task_code: "TEX-1",
        task_name: "Kiểm kết quả",
        submitted_by: person,
        submitted_at: "2026-12-23T01:00:00Z",
      },
    ],
    total: 25,
    page,
    page_size: 20,
  }
}
async function setup(overrides: Partial<TaskReviewApi> = {}, csrfFails = false) {
  let principal: Principal = {
    user_id: 2,
    employee_id: 12,
    employee_code: "EMP0012",
    fullname: "Người phụ trách",
    system_roles: [],
    must_change_password: false,
  }
  let meError = false
  const session = createAuthSession({
    me: async () => {
      if (meError) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return principal
    },
    csrf: async () => {
      if (csrfFails) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return "csrf"
    },
    login: async () => principal,
    logout: async () => {},
    changePassword: async () => {},
  })
  await session.check()
  const api: TaskReviewApi = {
    reviews: async (_projectId, query) => queue(query.page),
    submissions: async (_taskId, query) => ({
      items: [
        {
          submission_id: 21,
          task_id: 3,
          assignment_id: 7,
          submitted_at: "2026-12-23T01:00:00Z",
          review: null,
        },
      ],
      total: 1,
      page: query.page,
      page_size: query.pageSize,
    }),
    submission: async (id) => detail(id),
    decide: async (id) => ({
      submission_id: id,
      assignment_id: 7,
      task_id: 3,
      task_status: "DONE",
      review: {
        result: "ACCEPTED",
        reviewed_by: { ...person, employee_id: 12 },
        reviewed_at: "2026-12-23T02:00:00Z",
        comment: null,
      },
    }),
    ...overrides,
  }
  const resource = createTaskReviewResource(api, session, 5, true)
  const disconnect = resource.connect()
  return {
    resource,
    session,
    disconnect,
    change: (patch: Partial<Principal>) => {
      principal = { ...principal, ...patch }
    },
    failMe: () => {
      meError = true
    },
  }
}
function pending<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

test("review queue paginates separately and task history loads without a queue row after DONE", async () => {
  const calls: number[] = []
  const ctx = await setup({
    reviews: async (_id, query) => {
      calls.push(query.page)
      return { ...queue(query.page), items: [] }
    },
    submission: async (id) => ({
      ...detail(id),
      can_review: false,
      review: {
        result: "ACCEPTED",
        reviewed_by: person,
        reviewed_at: "2026-12-23T02:00:00Z",
        comment: null,
      },
    }),
  })
  await ctx.resource.loadQueue({ q: "TEX", page: 2, pageSize: 20 })
  await ctx.resource.loadTask(3)
  assert.deepEqual(calls, [2])
  assert.equal(ctx.resource.getSnapshot().query.page, 2)
  assert.equal(ctx.resource.getSnapshot().detail?.review?.result, "ACCEPTED")
  ctx.resource.openDecision("accept")
  assert.equal(ctx.resource.getSnapshot().decision, undefined)
  ctx.disconnect()
})

test("cancel and invalid return reason do not mutate; refresh retains the decision snapshot and draft", async () => {
  let posts = 0
  const ctx = await setup({
    decide: async () => {
      posts++
      throw new Error("must not POST")
    },
  })
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("request-changes")
  await ctx.resource.decide()
  assert.equal(posts, 0)
  ctx.resource.editComment("Sửa trong tiêu chí đã giao")
  await ctx.resource.loadTask(3)
  assert.equal(ctx.resource.getSnapshot().decision?.submissionId, 21)
  assert.equal(ctx.resource.getSnapshot().decision?.comment, "Sửa trong tiêu chí đã giao")
  assert.equal(taskReviewDirty(ctx.resource.getSnapshot()), true)
  ctx.resource.closeDecision()
  assert.equal(posts, 0)
  ctx.disconnect()
})

test("a decision uses the selected submission once and the session CSRF token", async () => {
  const sent: unknown[] = []
  const wait = pending<Awaited<ReturnType<TaskReviewApi["decide"]>>>()
  const ctx = await setup({
    decide: async (...args) => {
      sent.push(args.slice(0, 4))
      return wait.promise
    },
  })
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("request-changes")
  ctx.resource.editComment("  Cần sửa tiêu chí 2  ")
  const saving = ctx.resource.decide()
  await Promise.resolve()
  await Promise.resolve()
  await ctx.resource.decide()
  assert.deepEqual(sent, [[21, "request-changes", "Cần sửa tiêu chí 2", "csrf"]])
  wait.resolve({
    submission_id: 21,
    assignment_id: 7,
    task_id: 3,
    task_status: "IN_PROGRESS",
    review: {
      result: "REJECTED",
      reviewed_by: person,
      reviewed_at: "2026-12-23T02:00:00Z",
      comment: "Cần sửa tiêu chí 2",
    },
  })
  await saving
  assert.match(ctx.resource.getSnapshot().notice, /Đã yêu cầu chỉnh sửa/)
  assert.equal(ctx.resource.getSnapshot().decision, undefined)
  ctx.disconnect()
})

test("unknown outcome blocks decision replay and reconciliation only reads the current result", async () => {
  let posts = 0,
    reads = 0
  const ctx = await setup({
    decide: async () => {
      posts++
      throw new AuthError(503, "COMMIT_OUTCOME_UNKNOWN")
    },
    submission: async (id) => {
      reads++
      return detail(id)
    },
  })
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("accept")
  await ctx.resource.decide()
  assert.equal(ctx.resource.getSnapshot().uncertain, true)
  assert.equal(ctx.resource.getSnapshot().notice, "")
  await ctx.resource.decide()
  await ctx.resource.reconcile()
  assert.equal(posts, 1)
  assert.equal(reads, 2)
  assert.equal(ctx.resource.getSnapshot().decision, undefined)
  assert.match(ctx.resource.getSnapshot().decisionMessage, /kết luận hiện hành/)
  ctx.disconnect()
})

test("stale or already reviewed decisions require explicit GET before another intent", async () => {
  for (const code of ["STALE_SUBMISSION", "SUBMISSION_ALREADY_REVIEWED"]) {
    let posts = 0
    const ctx = await setup({
      decide: async () => {
        posts++
        throw new AuthError(409, code)
      },
    })
    await ctx.resource.loadTask(3)
    ctx.resource.openDecision("accept")
    await ctx.resource.decide()
    await ctx.resource.decide()
    assert.equal(posts, 1)
    assert.equal(ctx.resource.getSnapshot().mustReload, true)
    await ctx.resource.reconcile()
    assert.equal(ctx.resource.getSnapshot().mustReload, false)
    ctx.disconnect()
  }
})

test("queue 404 clears the project review data and aborts late detail responses", async () => {
  const slow = pending<SubmissionDetail>()
  let deny = false,
    signal: AbortSignal | undefined
  const ctx = await setup({
    reviews: async () => {
      if (deny) throw new AuthError(404, "NOT_FOUND")
      return queue()
    },
    submission: async (_id, requestSignal) => {
      signal = requestSignal
      return slow.promise
    },
  })
  await ctx.resource.loadQueue()
  const loading = ctx.resource.loadTask(3)
  await Promise.resolve()
  deny = true
  await ctx.resource.loadQueue()
  assert.equal(signal?.aborted, true)
  slow.resolve(detail())
  await loading
  assert.equal(ctx.resource.getSnapshot().denied, true)
  assert.equal(ctx.resource.getSnapshot().queue, undefined)
  assert.equal(ctx.resource.getSnapshot().history, undefined)
  assert.equal(ctx.resource.getSnapshot().detail, undefined)
  ctx.disconnect()
})

test("403 clears the draft immediately even when the following me request fails with 503", async () => {
  const ctx = await setup({
    reviews: async () => {
      throw new AuthError(403, "FORBIDDEN")
    },
  })
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("request-changes")
  ctx.resource.editComment("Nội dung riêng tư")
  ctx.failMe()
  await ctx.resource.loadQueue()
  assert.equal(ctx.resource.getSnapshot().decision, undefined)
  assert.equal(ctx.resource.getSnapshot().detail, undefined)
  assert.equal(ctx.resource.getSnapshot().denied, true)
  await Promise.resolve()
  assert.equal(ctx.resource.getSnapshot().detail, undefined)
  ctx.disconnect()
})

test("submission 404 removes only the selected item, preserving other history and queue", async () => {
  const ctx = await setup({
    submission: async () => {
      throw new AuthError(404, "NOT_FOUND")
    },
  })
  await ctx.resource.loadQueue()
  await ctx.resource.loadTask(3)
  assert.equal(ctx.resource.getSnapshot().detail, undefined)
  assert.equal(ctx.resource.getSnapshot().selectedId, undefined)
  assert.equal(ctx.resource.getSnapshot().history?.total, 1)
  assert.equal(ctx.resource.getSnapshot().queue?.total, 25)
  assert.equal(ctx.resource.getSnapshot().denied, false)
  ctx.disconnect()
})

test("responsibility loss, limited or employee switch clear all privileged data and ignore old requests", async () => {
  for (const change of ["responsibility", "limited", "identity"]) {
    const slow = pending<ReviewQueuePage>()
    const ctx = await setup({ reviews: async () => slow.promise })
    await ctx.resource.loadTask(3)
    ctx.resource.openDecision("request-changes")
    ctx.resource.editComment("Nội dung chưa lưu")
    const loading = ctx.resource.loadQueue()
    if (change === "responsibility") ctx.resource.setAccess(false)
    else {
      if (change === "limited") ctx.change({ must_change_password: true })
      else ctx.change({ user_id: 99, employee_id: 100 })
      await ctx.session.refresh()
    }
    slow.resolve(queue())
    await loading
    assert.equal(ctx.resource.getSnapshot().queue, undefined)
    assert.equal(ctx.resource.getSnapshot().detail, undefined)
    assert.equal(ctx.resource.getSnapshot().decision, undefined)
    ctx.disconnect()
  }
})

test("CSRF failure before a decision POST is a load error, not an unknown mutation", async () => {
  let posts = 0
  const ctx = await setup(
    {
      decide: async () => {
        posts++
        throw new Error("must not POST")
      },
    },
    true,
  )
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("request-changes")
  ctx.resource.editComment("Nội dung cần sửa")
  await ctx.resource.decide()
  assert.equal(posts, 0)
  assert.equal(ctx.resource.getSnapshot().uncertain, false)
  assert.equal(ctx.resource.getSnapshot().mustReload, false)
  assert.equal(ctx.resource.getSnapshot().decision?.comment, "Nội dung cần sửa")
  assert.equal(ctx.resource.getSnapshot().notice, "")
  ctx.disconnect()
})

test("GET 503 preserves the exact submission and decision draft; can_review false hides every decision", async () => {
  let failed = false
  const ctx = await setup({
    submission: async (id) => {
      if (failed) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return detail(id)
    },
  })
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("request-changes")
  ctx.resource.editComment("Giữ nguyên ý kiến")
  failed = true
  await ctx.resource.loadTask(3)
  assert.equal(ctx.resource.getSnapshot().detail?.submission_id, 21)
  assert.equal(ctx.resource.getSnapshot().decision?.submissionId, 21)
  assert.equal(ctx.resource.getSnapshot().decision?.comment, "Giữ nguyên ý kiến")
  assert.ok(ctx.resource.getSnapshot().detailMessage)
  ctx.disconnect()
  const blocked = await setup({ submission: async (id) => ({ ...detail(id), can_review: false }) })
  await blocked.resource.loadTask(3)
  blocked.resource.openDecision("accept")
  assert.equal(blocked.resource.getSnapshot().decision, undefined)
  blocked.resource.openDecision("request-changes")
  assert.equal(blocked.resource.getSnapshot().decision, undefined)
  blocked.disconnect()
})

test("background terminal refresh keeps the draft snapshot but removes permission to decide", async () => {
  let terminal = false,
    posts = 0
  const ctx = await setup({
    submission: async (id) => ({ ...detail(id), can_review: !terminal, review: null }),
    decide: async () => {
      posts++
      throw new Error("must not POST")
    },
  })
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("request-changes")
  ctx.resource.editComment("Giữ để đối soát")
  terminal = true
  await ctx.resource.loadTask(3)
  assert.equal(ctx.resource.getSnapshot().decision?.submissionId, 21)
  assert.equal(ctx.resource.getSnapshot().decision?.comment, "Giữ để đối soát")
  assert.equal(ctx.resource.getSnapshot().mustReload, true)
  await ctx.resource.decide()
  assert.equal(posts, 0)
  ctx.resource.closeDecision()
  assert.ok(ctx.resource.getSnapshot().decisionMessage)
  ctx.disconnect()
})

test("unknown accept reconciles the history row with the detail and rejects an older history response", async () => {
  let committed = false,
    posts = 0,
    slowHistory = false
  const older = pending<Awaited<ReturnType<TaskReviewApi["submissions"]>>>()
  const accepted = {
    result: "ACCEPTED" as const,
    reviewed_by: person,
    reviewed_at: "2026-12-23T02:00:00Z",
    comment: null,
  }
  const initialHistory = {
    items: [
      {
        submission_id: 21,
        task_id: 3,
        assignment_id: 7,
        submitted_at: "2026-12-23T01:00:00Z",
        review: null,
      },
    ],
    total: 1,
    page: 1,
    page_size: 20,
  }
  const ctx = await setup({
    decide: async () => {
      posts++
      committed = true
      throw new AuthError(503, "COMMIT_OUTCOME_UNKNOWN")
    },
    submission: async (id) => {
      if (committed) return { ...detail(id), can_review: false, review: accepted }
      return detail(id)
    },
    submissions: async () => {
      if (slowHistory) return older.promise
      return initialHistory
    },
  })
  await ctx.resource.loadTask(3)
  ctx.resource.openDecision("accept")
  await ctx.resource.decide()
  slowHistory = true
  const background = ctx.resource.loadTask(3)
  await ctx.resource.reconcile()
  assert.equal(ctx.resource.getSnapshot().detail?.review?.result, "ACCEPTED")
  assert.equal(ctx.resource.getSnapshot().history?.items[0].review?.result, "ACCEPTED")
  assert.equal(ctx.resource.getSnapshot().history?.page, 1)
  older.resolve(initialHistory)
  await background
  assert.equal(ctx.resource.getSnapshot().history?.items[0].review?.result, "ACCEPTED")
  assert.equal(ctx.resource.getSnapshot().uncertain, false)
  assert.equal(ctx.resource.getSnapshot().notice, "")
  assert.equal(posts, 1)
  ctx.disconnect()
})

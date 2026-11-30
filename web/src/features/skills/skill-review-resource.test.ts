import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type AuthApi, type Principal } from "../session/auth-api.ts"
import { createAuthSession } from "../session/auth-session.ts"
import { createSkillReviewResource, validSkillDecisionText } from "./skill-review-resource.ts"
import type {
  SkillRequestDetail,
  SkillRequestsApi,
  SkillRequestQuery,
} from "./skill-requests-api.ts"

const query: SkillRequestQuery = { scope: "review", status: "PENDING", page: 1, pageSize: 20 }
const values = { proficiency_level: "BASIC" as const, years_experience: null, note: null }
function detail(patch: Partial<SkillRequestDetail> = {}): SkillRequestDetail {
  return {
    request_id: 8,
    employee: {
      employee_id: 202,
      employee_code: "EMP000202",
      fullname: "Nhân viên kiểm thử",
      position: { id: 1, name: "Lập trình viên" },
    },
    skill: { id: 3, name: "Go", category: { id: 1, name: "Backend" } },
    source: "MANUAL",
    operation: "UPDATE",
    status: "PENDING",
    version: 7,
    requested_at: "2026-11-30T08:00:00Z",
    before_values: values,
    proposed_values: { ...values, proficiency_level: "ADVANCED" },
    current_values: values,
    explanation: "Căn cứ kiểm thử",
    external_evidence: null,
    expert_opinion: null,
    requested_by: 22,
    resolved_by: null,
    resolved_at: null,
    decision_reason: null,
    ...patch,
  }
}
function principal(
  id = 11,
  roles: Principal["system_roles"] = ["DIRECTOR"],
  limited = false,
): Principal {
  return {
    user_id: id,
    employee_id: id + 100,
    employee_code: "EMP000111",
    fullname: "Người duyệt",
    system_roles: roles,
    must_change_password: limited,
  }
}
async function setup(override: Partial<SkillRequestsApi> = {}) {
  let actor = principal()
  let failMe = false
  const session = createAuthSession({
    me: async () => {
      if (failMe) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return actor
    },
    csrf: async () => "token",
  } as unknown as AuthApi)
  await session.check()
  const api: SkillRequestsApi = {
    list: async (input) => ({
      items: [detail()],
      page: input.page,
      page_size: input.pageSize,
      total: 1,
    }),
    detail: async () => detail(),
    decide: async (_id, _decision, input) =>
      detail({
        status: "APPROVED",
        resolved_by: 11,
        resolved_at: "2026-11-30T08:10:00Z",
        decision_reason: input.reason,
        expert_opinion: input.expert_opinion,
      }),
    official: async () => {
      throw new Error("Màn duyệt không được gọi official/profile lookup")
    },
    submit: async () => {
      throw new Error("Màn duyệt không được gửi đề nghị")
    },
    ...override,
  }
  const resource = createSkillReviewResource(api, session)
  const disconnect = resource.connect()
  return {
    resource,
    session,
    api,
    disconnect,
    change: (next: Principal) => {
      actor = next
    },
    failMe: () => {
      failMe = true
    },
  }
}
function draft(resource: ReturnType<typeof createSkillReviewResource>) {
  resource.editDraft({ reason: "Có căn cứ phù hợp", opinion: "" })
}
test("review GET uses explicit status; history all scoped by employee+skill and reads each detail", async () => {
  const queries: SkillRequestQuery[] = [],
    reads: number[] = []
  const ctx = await setup({
    list: async (q) => {
      queries.push(q)
      return { items: [detail({ request_id: 9 })], page: q.page, page_size: q.pageSize, total: 11 }
    },
    detail: async (scope, id) => {
      assert.equal(scope, "review")
      reads.push(id)
      return detail({ request_id: id })
    },
  })
  await ctx.resource.loadList(query)
  await ctx.resource.loadDetail(8)
  assert.deepEqual(queries[0], query)
  assert.deepEqual(queries[1], {
    scope: "review",
    status: "all",
    employeeId: 202,
    skillId: 3,
    page: 1,
    pageSize: 10,
  })
  await ctx.resource.loadHistory(2)
  assert.equal(queries[2].page, 2)
  assert.deepEqual(reads, [8])
  await ctx.resource.openHistory(9)
  assert.deepEqual(reads, [8, 9])
  assert.equal(ctx.resource.getSnapshot().historyDetail?.request_id, 9)
  ctx.disconnect()
})
test("decision sends GET version and trimmed reason/opinion once; success becomes terminal", async () => {
  const inputs: unknown[] = []
  const ctx = await setup({
    decide: async (id, decision, input, csrf) => {
      assert.equal(id, 8)
      assert.equal(decision, "approve")
      assert.equal(csrf, "token")
      inputs.push(input)
      return detail({
        status: "APPROVED",
        resolved_by: 11,
        resolved_at: "2026-11-30T09:00:00Z",
        decision_reason: input.reason,
      })
    },
  })
  await ctx.resource.loadDetail(8)
  ctx.resource.editDraft({
    reason: "\u0085 Đủ căn cứ \u2000",
    opinion: "\u0085 Nguồn: trao đổi chuyên môn \u0085",
  })
  assert.equal(await ctx.resource.decide("approve"), true)
  assert.deepEqual(inputs, [
    {
      expected_request_version: 7,
      reason: "Đủ căn cứ",
      expert_opinion: "Nguồn: trao đổi chuyên môn",
    },
  ])
  assert.equal(ctx.resource.getSnapshot().detail?.status, "APPROVED")
  await ctx.resource.decide("reject")
  assert.equal(inputs.length, 1)
  ctx.disconnect()
})
test("required reason and optional opinion use Unicode code points, NUL and surrogate checks", async () => {
  assert.equal(validSkillDecisionText("\u0085\u2000", true), false)
  assert.equal(validSkillDecisionText("😀".repeat(2000), true), true)
  assert.equal(validSkillDecisionText("😀".repeat(2001), true), false)
  assert.equal(validSkillDecisionText("\ufeff", true), true)
  assert.equal(validSkillDecisionText("\ud800", false), false)
  assert.equal(validSkillDecisionText("a\0", false), false)
  let posts = 0
  const ctx = await setup({
    decide: async () => {
      posts++
      return detail()
    },
  })
  await ctx.resource.loadDetail(8)
  for (const decision of ["approve", "reject"] as const) {
    ctx.resource.editDraft({ reason: "\u0085" })
    await ctx.resource.decide(decision)
  }
  assert.equal(posts, 0)
  ctx.disconnect()
})
test("no self review compares requested_by to principal user_id for role combinations", async () => {
  let posts = 0
  const ctx = await setup({
    detail: async () => detail({ requested_by: 11 }),
    decide: async () => {
      posts++
      return detail()
    },
  })
  ctx.change(principal(11, ["DIRECTOR", "ADMIN", "HR"]))
  await ctx.session.refresh()
  await ctx.resource.loadDetail(8)
  draft(ctx.resource)
  await ctx.resource.decide("approve")
  await ctx.resource.decide("reject")
  assert.equal(posts, 0)
  ctx.disconnect()
})
test("TARGET_INACTIVE and STALE_DATA block approve but allow reject with read version", async () => {
  for (const code of ["TARGET_INACTIVE", "STALE_DATA"]) {
    const calls: string[] = []
    const ctx = await setup({
      decide: async (_id, decision, input) => {
        calls.push(decision)
        assert.equal(input.expected_request_version, 7)
        if (decision === "approve") throw new AuthError(409, code)
        return detail({ status: "REJECTED" })
      },
    })
    await ctx.resource.loadDetail(8)
    draft(ctx.resource)
    await ctx.resource.decide("approve")
    assert.equal(ctx.resource.getSnapshot().approveBlocked, true)
    assert.equal(ctx.resource.getSnapshot().mustReload, false)
    await ctx.resource.decide("approve")
    assert.equal(await ctx.resource.decide("reject"), true)
    assert.deepEqual(calls, ["approve", "reject"])
    ctx.disconnect()
  }
})
test("read current mismatch blocks approve while reject remains valid", async () => {
  const calls: string[] = []
  const ctx = await setup({
    detail: async () => detail({ current_values: null }),
    decide: async (_id, action) => {
      calls.push(action)
      return detail({ status: "REJECTED" })
    },
  })
  await ctx.resource.loadDetail(8)
  draft(ctx.resource)
  await ctx.resource.decide("approve")
  await ctx.resource.decide("reject")
  assert.deepEqual(calls, ["reject"])
  ctx.disconnect()
})
test("STALE_REQUEST and terminal reconcile by GET without replaying decision", async () => {
  for (const code of ["STALE_REQUEST", "REQUEST_ALREADY_RESOLVED"]) {
    let reads = 0,
      posts = 0
    const ctx = await setup({
      detail: async () => {
        reads++
        if (reads > 1) return detail({ status: "REJECTED", version: 8 })
        return detail()
      },
      decide: async () => {
        posts++
        throw new AuthError(409, code)
      },
    })
    await ctx.resource.loadDetail(8)
    draft(ctx.resource)
    await ctx.resource.decide("approve")
    assert.equal(reads, 2)
    assert.equal(posts, 1)
    assert.equal(ctx.resource.getSnapshot().detail?.status, "REJECTED")
    assert.match(ctx.resource.getSnapshot().detailMessage, /tải lại/)
    assert.equal(ctx.resource.getSnapshot().draft.reason, "")
    ctx.disconnect()
  }
})
test("unknown POST locks both decisions until explicit GET and never replays", async () => {
  for (const issue of [
    new AuthError(503, "COMMIT_OUTCOME_UNKNOWN"),
    new AuthError(0, "NETWORK_ERROR"),
    new Error("socket"),
  ]) {
    let posts = 0,
      reads = 0
    const ctx = await setup({
      detail: async () => {
        reads++
        if (reads > 1) return detail({ status: "APPROVED" })
        return detail()
      },
      decide: async () => {
        posts++
        throw issue
      },
    })
    await ctx.resource.loadDetail(8)
    draft(ctx.resource)
    await ctx.resource.decide("approve")
    assert.equal(ctx.resource.getSnapshot().mustReload, true)
    assert.match(ctx.resource.getSnapshot().detailMessage, /Chưa xác định/)
    await ctx.resource.decide("approve")
    await ctx.resource.decide("reject")
    assert.equal(posts, 1)
    assert.equal(reads, 1)
    await ctx.resource.loadDetail(8)
    assert.equal(ctx.resource.getSnapshot().detail?.status, "APPROVED")
    assert.equal(ctx.resource.getSnapshot().mustReload, false)
    assert.equal(posts, 1)
    ctx.disconnect()
  }
})
test("403 clears list/detail/history/draft before foreground me pending then503; resource recreation cannot leak", async () => {
  let meReads = 0,
    reads = 0
  let rejectMe!: (error: Error) => void
  const session = createAuthSession({
    me: async () => {
      meReads++
      if (meReads === 1) return principal()
      return new Promise<Principal>((_resolve, reject) => {
        rejectMe = reject
      })
    },
    csrf: async () => "token",
  } as unknown as AuthApi)
  await session.check()
  const ctx = await setup()
  const api: SkillRequestsApi = {
    ...ctx.api,
    list: async (q) => {
      reads++
      return { items: [detail()], page: q.page, page_size: q.pageSize, total: 1 }
    },
    decide: async () => {
      throw new AuthError(403, "FORBIDDEN")
    },
  }
  const first = createSkillReviewResource(api, session),
    disconnect = first.connect()
  await first.loadList(query)
  await first.loadDetail(8)
  draft(first)
  await first.decide("approve")
  assert.equal(session.getSnapshot().phase, "checking")
  assert.equal(session.getSnapshot().principal, null)
  assert.equal(first.getSnapshot().page, undefined)
  assert.equal(first.getSnapshot().detail, undefined)
  assert.equal(first.getSnapshot().history, undefined)
  assert.equal(first.getSnapshot().draft.reason, "")
  assert.equal(first.getSnapshot().denied, true)
  const before = reads,
    next = createSkillReviewResource(api, session)
  await next.loadList(query)
  assert.equal(reads, before)
  rejectMe(new AuthError(503, "SERVICE_UNAVAILABLE"))
  await new Promise<void>((resolve) => queueMicrotask(resolve))
  assert.equal(session.getSnapshot().phase, "unavailable")
  assert.equal(first.getSnapshot().detail, undefined)
  assert.equal(next.getSnapshot().page, undefined)
  disconnect()
  ctx.disconnect()
})
test("same-session background refresh keeps draft; changed actor or limited aborts and clears late GET", async () => {
  const ctx = await setup()
  await ctx.resource.loadDetail(8)
  draft(ctx.resource)
  await ctx.session.refresh()
  assert.equal(ctx.resource.getSnapshot().draft.reason, "Có căn cứ phù hợp")
  ctx.change(principal(11, ["DIRECTOR"], true))
  await ctx.session.refresh()
  assert.equal(ctx.resource.getSnapshot().detail, undefined)
  assert.equal(ctx.resource.getSnapshot().draft.reason, "")
  ctx.disconnect()
  let finish!: (entry: SkillRequestDetail) => void, signal: AbortSignal | undefined
  const late = await setup({
    detail: async (_scope, _id, observed) => {
      signal = observed
      return new Promise<SkillRequestDetail>((resolve) => {
        finish = resolve
      })
    },
  })
  const loading = late.resource.loadDetail(8)
  late.change(principal(12))
  await late.session.refresh()
  assert.equal(signal?.aborted, true)
  finish(detail())
  await loading
  assert.equal(late.resource.getSnapshot().detail, undefined)
  late.disconnect()
})
test("one in-flight decision blocks duplicate click and close until response", async () => {
  let finish!: (entry: SkillRequestDetail) => void,
    posts = 0
  const ctx = await setup({
    decide: async () => {
      posts++
      return new Promise<SkillRequestDetail>((resolve) => {
        finish = resolve
      })
    },
  })
  await ctx.resource.loadDetail(8)
  draft(ctx.resource)
  const saving = ctx.resource.decide("approve")
  await new Promise<void>((resolve) => queueMicrotask(resolve))
  await ctx.resource.decide("reject")
  ctx.resource.closeDetail()
  assert.equal(ctx.resource.getSnapshot().detail?.request_id, 8)
  assert.equal(posts, 1)
  finish(detail({ status: "APPROVED" }))
  await saving
  ctx.disconnect()
})

test("tải detail chồng sau version conflict giữ cảnh báo và cùng snapshot", async () => {
  let reads = 0
  const { resource } = await setup({
    detail: async () => {
      reads++
      return detail()
    },
  })
  await resource.loadDetail(8)
  const first = resource.loadDetail(8, "Đề nghị đã thay đổi; đọc lại trước khi quyết định.")
  await resource.loadDetail(8)
  await first
  assert.equal(reads, 2)
  assert.match(resource.getSnapshot().detailMessage, /Đề nghị đã thay đổi/)
  assert.equal(resource.getSnapshot().detail?.request_id, 8)
})

test("đóng hoặc clear GET đang chờ vẫn mở lại cùng request được", async () => {
  for (const clear of [false, true]) {
    let reads = 0
    let resolve!: (value: SkillRequestDetail) => void
    const pending = new Promise<SkillRequestDetail>((done) => {
      resolve = done
    })
    const { resource } = await setup({
      detail: async () => {
        reads++
        if (reads === 1) return pending
        return detail()
      },
    })
    const first = resource.loadDetail(8)
    if (clear) resource.clear()
    else resource.closeDetail()
    await resource.loadDetail(8)
    resolve(detail())
    await first
    assert.equal(reads, 2)
    assert.equal(resource.getSnapshot().detail?.request_id, 8)
  }
})

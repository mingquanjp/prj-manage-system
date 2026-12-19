import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type AuthApi, type Principal } from "../session/auth-api.ts"
import { createAuthSession, type SessionState } from "../session/auth-session.ts"
import type { RequestDetail } from "../profiles/profile-requests-api.ts"
import type { MyTaskDetail } from "../personal-work/my-tasks-api.ts"
import type { SkillRequestDetail } from "../skills/skill-requests-api.ts"
import type { ServerNotification } from "./server-notifications-api.ts"
import { createNotificationOpener } from "./notification-opener.ts"

const notification: ServerNotification = {
  notification_id: 7,
  notification_type: "PROFILE_CHANGE_APPROVED",
  resource_type: "PROFILE_CHANGE_REQUEST",
  resource_id: 12,
  message: "Đề nghị đã được chấp thuận.",
  created_at: "2026-11-25T01:00:00Z",
  read_at: null,
}
function deferred() {
  let resolve!: (value: RequestDetail) => void
  let reject!: (error: unknown) => void
  const promise = new Promise<RequestDetail>((done, fail) => {
    resolve = done
    reject = fail
  })
  return { promise, resolve: () => resolve({} as RequestDetail), reject }
}
function setup(readResult = true) {
  let principal: Principal | null = {
    user_id: 1,
    employee_id: 101,
    employee_code: "EMP000001",
    fullname: "Nhân viên thử",
    system_roles: ["HR"],
    must_change_password: false,
  }
  const calls: string[] = []
  const pending: ReturnType<typeof deferred>[] = []
  const signals: AbortSignal[] = []
  let lastMessage = ""
  const read = (label: string, id: number, signal?: AbortSignal) => {
    calls.push(`${label}:${id}`)
    if (signal) signals.push(signal)
    const next = deferred()
    pending.push(next)
    return next.promise
  }
  const opener = createNotificationOpener({
    session: {
      getSnapshot: () =>
        ({
          phase: principal ? "authenticated" : "signed-out",
          principal,
          busy: false,
        }) as SessionState,
      check: async () => {
        calls.push("refresh")
      },
    },
    selfApi: { read: (employeeId, id, signal) => read(`self:${employeeId}`, id, signal) },
    reviewApi: { detail: (id, signal) => read("review", id, signal) },
    skillApi: {
      detail: async (scope, id, signal) => {
        await read(`skill:${scope}`, id, signal)
        return {} as SkillRequestDetail
      },
    },
    myTasksApi: {
      detail: async (id, signal) => {
        await read("task", id, signal)
        return {} as MyTaskDetail
      },
    },
    onState: (state) => {
      lastMessage = state.message
    },
    onOpen: (destination) => {
      calls.push(`open:${destination}`)
    },
    markRead: async (id) => {
      calls.push(`read:${id}`)
      return readResult
    },
  })
  return {
    opener,
    calls,
    pending,
    signals,
    message: () => lastMessage,
    setPrincipal: (value: Principal | null) => {
      principal = value
    },
    principal: () => principal!,
  }
}

test("đợi GET self thành công rồi mở đúng query và mới read; thông báo terminal vẫn mở được", async () => {
  const f = setup()
  const task = f.opener.open(notification)
  assert.deepEqual(f.calls, ["self:101:12"])
  f.pending[0].resolve()
  await task
  assert.deepEqual(f.calls, ["self:101:12", "open:/profile?request_id=12", "read:7"])
})

test("SUBMITTED kiểm HR detail; đã đọc không POST read lại", async () => {
  const f = setup()
  const task = f.opener.open({
    ...notification,
    notification_type: "PROFILE_CHANGE_SUBMITTED",
    read_at: notification.created_at,
  })
  assert.deepEqual(f.calls, ["review:12"])
  f.pending[0].resolve()
  await task
  assert.deepEqual(f.calls, ["review:12", "open:/personnel/profile-requests/12"])
})

test("GET401/403/404/503/mạng không mở hoặc đánh dấu đọc, chỉ401/403 kiểm lại phiên", async () => {
  for (const status of [401, 403, 404, 503, 0]) {
    const f = setup()
    const task = f.opener.open(notification)
    f.pending[0].reject(new AuthError(status, "TEST_ERROR"))
    await task
    assert.deepEqual(
      f.calls,
      status === 401 || status === 403 ? ["self:101:12", "refresh"] : ["self:101:12"],
    )
    assert.notEqual(f.message(), "")
  }
})

test("đóng khung hoặc đổi phiên khi GET chờ không navigate/read dù provider bỏ qua abort", async () => {
  for (const action of ["close", "logout", "other-user", "lost-role", "limited"] as const) {
    const f = setup()
    const task = f.opener.open(notification)
    if (action === "close") f.opener.cancel()
    if (action === "logout") f.setPrincipal(null)
    if (action === "other-user") f.setPrincipal({ ...f.principal(), user_id: 2, employee_id: 202 })
    if (action === "lost-role") f.setPrincipal({ ...f.principal(), system_roles: [] })
    if (action === "limited") f.setPrincipal({ ...f.principal(), must_change_password: true })
    f.pending[0].resolve()
    await task
    assert.deepEqual(f.calls, ["self:101:12"], action)
    if (action === "close") assert.equal(f.signals[0].aborted, true)
  }
})

test("GET mới vô hiệu kết quả thành công/lỗi cũ và chỉ tài nguyên cuối được mở/read", async () => {
  for (const firstFails of [false, true]) {
    const f = setup()
    const first = f.opener.open(notification)
    const second = f.opener.open({ ...notification, notification_id: 8, resource_id: 13 })
    assert.equal(f.signals[0].aborted, true)
    if (firstFails) f.pending[0].reject(new AuthError(403, "FORBIDDEN"))
    else f.pending[0].resolve()
    await first
    assert.equal(f.message(), "")
    f.pending[1].resolve()
    await second
    assert.deepEqual(f.calls, [
      "self:101:12",
      "self:101:13",
      "open:/profile?request_id=13",
      "read:8",
    ])
  }
})

test("thông báo kỹ năng kiểm đúng scope trước khi mở self/review và đánh dấu đọc", async () => {
  for (const kind of [
    "SKILL_CHANGE_SUBMITTED",
    "SKILL_CHANGE_APPROVED",
    "SKILL_CHANGE_REJECTED",
  ] as const) {
    const f = setup()
    const item: ServerNotification = {
      ...notification,
      resource_type: "SKILL_CHANGE_REQUEST",
      notification_type: kind,
    }
    let scope = "self"
    let destination = "/skills?request_id=12"
    if (kind === "SKILL_CHANGE_SUBMITTED") {
      scope = "review"
      destination = "/skill-reviews?request_id=12"
    }
    const task = f.opener.open(item)
    assert.deepEqual(f.calls, [`skill:${scope}:12`])
    f.pending[0].resolve()
    await task
    assert.deepEqual(f.calls, [`skill:${scope}:12`, `open:${destination}`, "read:7"])
  }
})

test("GET kỹ năng lỗi hoặc đổi phiên không mở/read", async () => {
  const item: ServerNotification = {
    ...notification,
    resource_type: "SKILL_CHANGE_REQUEST",
    notification_type: "SKILL_CHANGE_SUBMITTED",
  }
  for (const status of [401, 403, 404, 503, 0]) {
    const f = setup()
    const task = f.opener.open(item)
    f.pending[0].reject(new AuthError(status, "TEST_ERROR"))
    await task
    const expected = ["skill:review:12"]
    if (status === 401 || status === 403) expected.push("refresh")
    assert.deepEqual(f.calls, expected)
    assert.notEqual(f.message(), "")
  }
  const f = setup()
  const task = f.opener.open(item)
  f.setPrincipal({ ...f.principal(), user_id: 2 })
  f.pending[0].resolve()
  await task
  assert.deepEqual(f.calls, ["skill:review:12"])
})

test("GET403 bỏ principal ngay khi me nền còn chờ; me cũ không khôi phục quyền sau503", async () => {
  const principal: Principal = {
    user_id: 102,
    employee_id: 1002,
    employee_code: "EMP001002",
    fullname: "Giám đốc tổng hợp",
    system_roles: ["DIRECTOR"],
    must_change_password: false,
  }
  let meCalls = 0
  let finishBackground!: (value: Principal) => void
  let failForeground!: (error: unknown) => void
  let foregroundStarted!: () => void
  const checking = new Promise<void>((resolve) => {
    foregroundStarted = resolve
  })
  const session = createAuthSession({
    me: async () => {
      meCalls++
      if (meCalls === 1) return principal
      if (meCalls === 2) {
        return new Promise<Principal>((resolve) => {
          finishBackground = resolve
        })
      }
      return new Promise<Principal>((_resolve, reject) => {
        failForeground = reject
        foregroundStarted()
      })
    },
  } as AuthApi)
  await session.check()
  const detail = deferred()
  let opens = 0
  let reads = 0
  const opener = createNotificationOpener({
    session,
    selfApi: { read: async () => assert.fail("Không được gọi API hồ sơ") },
    reviewApi: { detail: async () => assert.fail("Không được gọi API hồ sơ") },
    skillApi: {
      detail: async () => {
        await detail.promise
        return {} as SkillRequestDetail
      },
    },
    myTasksApi: { detail: async () => assert.fail("Không được gọi API task") },
    onState: () => {},
    onOpen: () => {
      opens++
    },
    markRead: async () => {
      reads++
      return true
    },
  })
  const opening = opener.open({
    ...notification,
    resource_type: "SKILL_CHANGE_REQUEST",
    notification_type: "SKILL_CHANGE_SUBMITTED",
  })
  const background = session.refresh()
  assert.equal(session.getSnapshot().busy, true)
  detail.reject(new AuthError(403, "FORBIDDEN"))
  await checking
  assert.equal(session.getSnapshot().phase, "checking")
  assert.equal(session.getSnapshot().principal, null)
  failForeground(new AuthError(503, "SERVICE_UNAVAILABLE"))
  await opening
  assert.equal(session.getSnapshot().phase, "unavailable")
  finishBackground(principal)
  await background
  assert.equal(session.getSnapshot().phase, "unavailable")
  assert.equal(session.getSnapshot().principal, null)
  assert.equal(meCalls, 3)
  assert.equal(opens, 0)
  assert.equal(reads, 0)
})

test("thông báo task đợi own GET, mở trước read và không đóng task khi read thất bại", async () => {
  for (const readResult of [true, false]) {
    const f = setup(readResult)
    const opening = f.opener.open({
      ...notification,
      notification_type: "TASK_ASSIGNED",
      resource_type: "TASK",
    })
    assert.deepEqual(f.calls, ["task:12"])
    f.pending[0].resolve()
    await opening
    assert.deepEqual(f.calls, ["task:12", "open:/my-tasks?task_id=12", "read:7"])
  }
})

test("task GET bị từ chối, lỗi hoặc phiên đổi không mở/read; đã đọc không POST lại", async () => {
  for (const status of [401, 403, 404, 503]) {
    const f = setup()
    const opening = f.opener.open({
      ...notification,
      notification_type: "TASK_ASSIGNED",
      resource_type: "TASK",
    })
    f.pending[0].reject(new AuthError(status, "NOT_FOUND"))
    await opening
    const expected = ["task:12"]
    if (status === 401 || status === 403) expected.push("refresh")
    assert.deepEqual(f.calls, expected)
    assert.notEqual(f.message(), "")
  }
  for (const action of ["close", "user", "limited", "already-read"]) {
    const f = setup()
    let item = {
      ...notification,
      notification_type: "TASK_ASSIGNED",
      resource_type: "TASK",
    } as ServerNotification
    if (action === "already-read") item = { ...item, read_at: notification.created_at }
    const opening = f.opener.open(item)
    if (action === "close") f.opener.cancel()
    if (action === "user") f.setPrincipal({ ...f.principal(), user_id: 2, employee_id: 202 })
    if (action === "limited") f.setPrincipal({ ...f.principal(), must_change_password: true })
    f.pending[0].resolve()
    await opening
    const expected = ["task:12"]
    if (action === "already-read") expected.push("open:/my-tasks?task_id=12")
    assert.deepEqual(f.calls, expected)
  }
})

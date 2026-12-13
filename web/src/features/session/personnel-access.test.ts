import test from "node:test"
import assert from "node:assert/strict"
import { AuthError, type Principal } from "./auth-api.ts"
import { createAuthSession } from "./auth-session.ts"
import { createPersonnelAccess } from "./personnel-access.ts"

async function setup() {
  let principal: Principal = {
    user_id: 1,
    employee_id: 10,
    employee_code: "TEST",
    fullname: "Kiểm thử",
    system_roles: [],
    must_change_password: false,
  }
  let meFails = false
  const session = createAuthSession({
    me: async () => {
      if (meFails) throw new AuthError(503, "SERVICE_UNAVAILABLE")
      return principal
    },
    csrf: async () => "token",
    login: async () => principal,
    logout: async () => {},
    changePassword: async () => {},
  })
  await session.check()
  return {
    session,
    limited() {
      principal = { ...principal, must_change_password: true }
    },
    failMe() {
      meFails = true
    },
  }
}
test("menu tra cứu nhận quyền từ GET thành công, kể cả danh sách rỗng và không role", async () => {
  const { session } = await setup()
  const access = createPersonnelAccess(session, async () => ({ items: [], total: 0 }))
  const disconnect = access.connect()
  await access.load()
  assert.equal(access.getSnapshot().phase, "allowed")
  assert.deepEqual(Object.keys(access.getSnapshot()).sort(), ["message", "phase"])
  disconnect()
})
test("403 dọn quyền ngay; me503 không khôi phục và GET cũ bị bỏ", async () => {
  const { session, failMe } = await setup()
  let finish: (() => void) | undefined
  const access = createPersonnelAccess(
    session,
    () =>
      new Promise<void>((resolve) => {
        finish = resolve
      }),
  )
  const disconnect = access.connect()
  const pending = access.load()
  access.deny()
  failMe()
  await session.check()
  finish!()
  await pending
  assert.equal(access.getSnapshot().phase, "denied")
  disconnect()
})
test("probe 503 không cấp quyền và limited thu hồi quyền đã nhận", async () => {
  const { session, limited } = await setup()
  let fails = true
  const access = createPersonnelAccess(session, async () => {
    if (fails) throw new AuthError(503, "SERVICE_UNAVAILABLE")
  })
  const disconnect = access.connect()
  await access.load()
  assert.equal(access.getSnapshot().phase, "error")
  fails = false
  await access.load()
  assert.equal(access.getSnapshot().phase, "allowed")
  limited()
  await session.refresh()
  assert.equal(access.getSnapshot().phase, "denied")
  disconnect()
})
test("probe forbidden không cần gọi me để kết luận quyền tra cứu", async () => {
  const { session } = await setup()
  const access = createPersonnelAccess(session, async () => {
    throw new AuthError(403, "FORBIDDEN")
  })
  await access.load()
  assert.equal(access.getSnapshot().phase, "denied")
  assert.equal(session.getSnapshot().phase, "authenticated")
})

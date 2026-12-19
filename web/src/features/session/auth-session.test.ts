import { test } from "node:test"
import assert from "node:assert/strict"
import { AuthError, type AuthApi, type Principal } from "./auth-api.ts"
import { createAuthSession } from "./auth-session.ts"

const person: Principal = {
  user_id: 12,
  employee_id: 25,
  employee_code: "E025",
  fullname: "Nhân viên thử",
  system_roles: ["HR"],
  must_change_password: false,
}

test("kiểm foreground thay me nền, xóa quyền cũ ngay và bỏ phản hồi nền đến muộn", async () => {
  const background = deferred<Principal>()
  const foreground = deferred<Principal>()
  let calls = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        calls++
        if (calls === 1) return person
        if (calls === 2) return background.promise
        return foreground.promise
      },
    }),
  )
  await session.check()
  const refreshing = session.refresh()
  assert.equal(session.getSnapshot().principal, person)
  const checking = session.check()
  assert.equal(session.getSnapshot().principal, null)
  assert.equal(session.getSnapshot().phase, "checking")
  foreground.reject(new AuthError(503, "SERVICE_UNAVAILABLE"))
  await checking
  background.resolve(person)
  await refreshing
  assert.equal(session.getSnapshot().phase, "unavailable")
  assert.equal(session.getSnapshot().principal, null)
})

test("thông báo kiểm quyền còn hiển thị sau khi dựng lại workspace, kiểm foreground không chen mutation", async () => {
  const session = createAuthSession(fake())
  const message = "Không thể mở đề nghị theo quyền hiện hành."
  await session.check(message)
  assert.equal(session.getSnapshot().message, message)
  const pending = deferred<void>()
  const writing = session.catalogMutation(async () => pending.promise)
  await session.check()
  assert.equal(session.getSnapshot().principal, person)
  assert.equal(session.getSnapshot().busy, true)
  pending.resolve()
  await writing
})
function fake(overrides: Partial<AuthApi> = {}): AuthApi {
  return {
    me: async () => person,
    login: async () => person,
    csrf: async () => "token",
    logout: async () => {},
    changePassword: async () => {},
    ...overrides,
  }
}
function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (error: unknown) => void
  const promise = new Promise<T>((yes, no) => {
    resolve = yes
    reject = no
  })
  return { promise, resolve, reject }
}

test("bootstrap 401 đến login; reload đọc quyền/cờ mới từ server, không giữ principal cũ", async () => {
  let response: Principal | null = null
  const session = createAuthSession(
    fake({
      me: async () => {
        if (!response) throw new AuthError(401, "UNAUTHORIZED")
        return response
      },
    }),
  )
  await session.check()
  assert.equal(session.getSnapshot().phase, "signed-out")
  response = person
  await session.check()
  assert.deepEqual(session.getSnapshot().principal, person)
  response = { ...person, system_roles: [], must_change_password: true }
  const checking = session.check()
  assert.equal(session.getSnapshot().principal, null)
  await checking
  assert.equal(session.getSnapshot().principal?.must_change_password, true)
})

test("login đúng/sai và hạn chế; không lặp POST hoặc chấp nhận role client", async () => {
  const pending = deferred<Principal>()
  let calls = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        throw new AuthError(401, "UNAUTHORIZED")
      },
      login: async () => {
        calls++
        return pending.promise
      },
    }),
  )
  await session.check()
  const login = session.login("test@example.com", "pass")
  await session.login("test@example.com", "pass")
  await session.check()
  assert.equal(calls, 1)
  pending.resolve({ ...person, system_roles: [], must_change_password: true })
  await login
  assert.equal(session.getSnapshot().principal?.must_change_password, true)
  assert.deepEqual(session.getSnapshot().principal?.system_roles, [])
  const bad = createAuthSession(
    fake({
      me: async () => {
        throw new AuthError(401, "UNAUTHORIZED")
      },
      login: async () => {
        throw new AuthError(401, "INVALID_CREDENTIALS")
      },
    }),
  )
  await bad.check()
  await bad.login("bad@example.com", "wrong")
  assert.equal(bad.getSnapshot().phase, "signed-out")
  assert.match(bad.getSnapshot().message, /Email hoặc mật khẩu/)
})

test("logout lấy token trước mutation, thành công xóa phiên; phiên revoke không khôi phục", async () => {
  let revoked = false
  const calls: string[] = []
  const session = createAuthSession(
    fake({
      me: async () => {
        if (revoked) throw new AuthError(401, "UNAUTHORIZED")
        return person
      },
      csrf: async () => {
        calls.push("csrf")
        return "token-phiên"
      },
      logout: async (token) => {
        calls.push(token)
        revoked = true
      },
    }),
  )
  await session.check()
  await session.logout()
  assert.deepEqual(calls, ["csrf", "token-phiên"])
  assert.equal(session.getSnapshot().principal, null)
  assert.match(session.getSnapshot().message, /đã đăng xuất/)
  await session.check()
  assert.equal(session.getSnapshot().phase, "signed-out")
})

test("503/mất mạng không giả hết phiên/logout thành công; khôi phục bằng GET, không retry POST", async () => {
  for (const error of [
    new AuthError(503, "SERVICE_UNAVAILABLE"),
    new AuthError(0, "NETWORK_ERROR"),
  ]) {
    let logoutCount = 0
    const session = createAuthSession(
      fake({
        logout: async () => {
          logoutCount++
          throw error
        },
      }),
    )
    await session.check()
    await session.logout()
    assert.equal(session.getSnapshot().phase, "unavailable")
    assert.equal(session.getSnapshot().principal, null)
    assert.doesNotMatch(session.getSnapshot().message, /đã đăng xuất/)
    await session.check()
    assert.equal(session.getSnapshot().phase, "authenticated")
    assert.equal(logoutCount, 1)
    const boot = createAuthSession(
      fake({
        me: async () => {
          throw error
        },
      }),
    )
    await boot.check()
    assert.equal(boot.getSnapshot().phase, "unavailable")
  }
})

test("CSRF sai không báo logout, lần thử tiếp lấy token mới; 401 bỏ phiên", async () => {
  let tokenCalls = 0
  let mutations = 0
  const session = createAuthSession(
    fake({
      csrf: async () => `token${++tokenCalls}`,
      logout: async () => {
        if (++mutations === 1) throw new AuthError(403, "FORBIDDEN")
      },
    }),
  )
  await session.check()
  await session.logout()
  assert.equal(session.getSnapshot().phase, "authenticated")
  await session.logout()
  assert.equal(tokenCalls, 2)
  assert.equal(session.getSnapshot().phase, "signed-out")
  const expired = createAuthSession(
    fake({
      csrf: async () => {
        throw new AuthError(401, "UNAUTHORIZED")
      },
      logout: async () => {
        assert.fail("Không được POST khi lấy CSRF thất bại")
      },
    }),
  )
  await expired.check()
  await expired.logout()
  assert.equal(expired.getSnapshot().phase, "signed-out")
})

test("429 dùng clock/Retry-After, không gửi thêm mutation trước hạn", async () => {
  let now = 1000
  let count = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        throw new AuthError(401, "UNAUTHORIZED")
      },
      login: async () => {
        count++
        throw new AuthError(429, "RATE_LIMITED", 30)
      },
    }),
    () => now,
  )
  await session.check()
  await session.login("test@example.com", "pass")
  assert.equal(session.getSnapshot().retryAt, 31000)
  await session.check()
  assert.equal(session.getSnapshot().retryAt, 31000)
  await session.login("test@example.com", "pass")
  assert.equal(count, 1)
  now = 31000
  await session.login("test@example.com", "pass")
  assert.equal(count, 2)
})

test("phản hồi bootstrap cũ không ghi đè kết quả kiểm tra mới", async () => {
  const first = deferred<Principal>()
  let count = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        if (++count === 1) return first.promise
        throw new AuthError(401, "UNAUTHORIZED")
      },
    }),
  )
  const old = session.check()
  await session.check()
  first.resolve(person)
  await old
  assert.equal(session.getSnapshot().phase, "signed-out")
  assert.equal(session.getSnapshot().principal, null)
})

test("mất phản hồi logout sau khi server đã revoke: chỉ GET đối soát, không tự POST lại", async () => {
  let revoked = false
  let writes = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        if (revoked) throw new AuthError(401, "UNAUTHORIZED")
        return person
      },
      logout: async () => {
        writes++
        revoked = true
        throw new AuthError(0, "NETWORK_ERROR")
      },
    }),
  )
  await session.check()
  await session.logout()
  assert.equal(session.getSnapshot().phase, "unavailable")
  assert.doesNotMatch(session.getSnapshot().message, /đã đăng xuất/)
  await session.check()
  assert.equal(session.getSnapshot().phase, "signed-out")
  assert.equal(writes, 1)
})

const limited: Principal = { ...person, system_roles: [], must_change_password: true }
test("đổi thành công: CSRF trước POST, khóa double submit, bỏ phiên và đòi login mới", async () => {
  const pending = deferred<void>()
  const calls: string[] = []
  let meCalls = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        meCalls++
        return limited
      },
      csrf: async () => {
        calls.push("csrf")
        return "token"
      },
      changePassword: async (current, next, token) => {
        calls.push(`${current}/${next}/${token}`)
        return pending.promise
      },
    }),
  )
  await session.check()
  const changing = session.changePassword("old", "new")
  await session.changePassword("old", "new")
  await session.logout()
  await session.check()
  pending.resolve()
  await changing
  assert.deepEqual(calls, ["csrf", "old/new/token"])
  assert.equal(session.getSnapshot().phase, "signed-out")
  assert.equal(session.getSnapshot().principal, null)
  assert.match(session.getSnapshot().message, /Đổi mật khẩu thành công/)
  await session.check()
  assert.equal(meCalls, 1)
  await session.login("email", "new")
  assert.equal(session.getSnapshot().phase, "authenticated")
})

test("chỉ phiên hạn chế được gửi đổi; lỗi CSRF trước POST không bị nhận là đã gửi", async () => {
  for (const restricted of [false, true]) {
    let posted = 0
    const session = createAuthSession(
      fake({
        me: async () => (restricted ? limited : person),
        csrf: async () => {
          throw new AuthError(503, "SERVICE_UNAVAILABLE")
        },
        changePassword: async () => {
          posted++
        },
      }),
    )
    await session.check()
    await session.changePassword("old", "new")
    assert.equal(posted, 0)
    assert.equal(session.getSnapshot().phase, restricted ? "unavailable" : "authenticated")
  }
})

test("sai current, policy, 401, 403 và 429 không báo thành công; cooldown qua focus", async () => {
  for (const [status, code] of [
    [400, "INVALID_CURRENT_PASSWORD"],
    [400, "VALIDATION_ERROR"],
    [401, "UNAUTHENTICATED"],
    [403, "FORBIDDEN"],
    [429, "RATE_LIMITED"],
  ] as const) {
    let calls = 0
    let clock = 1000
    const session = createAuthSession(
      fake({
        me: async () => limited,
        changePassword: async () => {
          calls++
          throw new AuthError(status, code, 10)
        },
      }),
      () => clock,
    )
    await session.check()
    await session.changePassword("old", "new")
    assert.equal(session.getSnapshot().phase, status === 401 ? "signed-out" : "authenticated")
    assert.doesNotMatch(session.getSnapshot().message, /thành công/)
    if (status === 400) assert.equal(session.getSnapshot().issueCode, code)
    if (status === 429) {
      await session.check()
      await session.changePassword("old", "new")
      assert.equal(calls, 1)
      clock = 11000
      await session.changePassword("old", "new")
      assert.equal(calls, 2)
    }
  }
})

test("cờ không còn yêu cầu đổi: đọc me thay vì tự nâng principal", async () => {
  let reads = 0
  const session = createAuthSession(
    fake({
      me: async () => (++reads === 1 ? limited : person),
      changePassword: async () => {
        throw new AuthError(403, "PASSWORD_CHANGE_NOT_REQUIRED")
      },
    }),
  )
  await session.check()
  await session.changePassword("old", "new")
  assert.equal(reads, 2)
  assert.deepEqual(session.getSnapshot().principal, person)
})

test("mất phản hồi sau POST/500/503: giữ trạng thái chưa rõ qua focus, chỉ login thủ công", async () => {
  for (const error of [
    new AuthError(0, "NETWORK_ERROR"),
    new AuthError(500, "INTERNAL_ERROR"),
    new AuthError(503, "SERVICE_UNAVAILABLE"),
  ]) {
    let calls = 0
    let reads = 0
    const session = createAuthSession(
      fake({
        me: async () => {
          reads++
          return limited
        },
        changePassword: async () => {
          calls++
          throw error
        },
      }),
    )
    await session.check()
    await session.changePassword("old", "new")
    await session.check()
    await session.changePassword("old", "new")
    assert.equal(session.getSnapshot().phase, "password-uncertain")
    assert.equal(session.getSnapshot().principal, null)
    assert.equal(reads, 1)
    assert.equal(calls, 1)
    session.loginAfterUncertainChange()
    await session.check()
    assert.equal(reads, 1)
    assert.equal(session.getSnapshot().phase, "signed-out")
    assert.match(session.getSnapshot().message, /mật khẩu mới.*mật khẩu cũ/)
  }
})

test("login kiểm tra sau kết quả chưa rõ bị lỗi mạng: vẫn có đường kiểm lại phiên", async () => {
  const session = createAuthSession(
    fake({
      me: async () => limited,
      changePassword: async () => {
        throw new AuthError(0, "NETWORK_ERROR")
      },
      login: async () => {
        throw new AuthError(0, "NETWORK_ERROR")
      },
    }),
  )
  await session.check()
  await session.changePassword("old", "new")
  session.loginAfterUncertainChange()
  await session.login("email", "new")
  assert.equal(session.getSnapshot().phase, "unavailable")
  await session.check()
  assert.equal(session.getSnapshot().phase, "authenticated")
})

test("catalog CSRF: chặn double submit/focus, không retry lỗi không rõ, xóa token khi lỗi", async () => {
  const pending = deferred<void>()
  let reads = 0,
    tokens = 0,
    writes = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        reads++
        return person
      },
      csrf: async () => `token-${++tokens}`,
    }),
  )
  await session.check()
  const write = session.catalogMutation(async (token) => {
    writes++
    assert.equal(token, "token-1")
    return pending.promise
  })
  await assert.rejects(
    session.catalogMutation(async () => {
      writes++
    }),
    /REQUEST_BUSY/,
  )
  await session.refresh()
  assert.equal(reads, 1)
  pending.reject(new AuthError(0, "NETWORK_ERROR"))
  await assert.rejects(write, /NETWORK_ERROR/)
  assert.equal(writes, 1)
  assert.equal(session.getSnapshot().phase, "authenticated")
  await session.catalogMutation(async (token) => {
    assert.equal(token, "token-2")
  })
  assert.equal(tokens, 2)
})
test("background refresh giữ vùng đọc khi chờ và nhận quyền mới; 503 không giả 401", async () => {
  const pending = deferred<Principal>()
  let calls = 0
  const session = createAuthSession(
    fake({ me: async () => (++calls === 1 ? person : pending.promise) }),
  )
  await session.check()
  const refresh = session.refresh()
  assert.equal(session.getSnapshot().principal, person)
  assert.equal(session.getSnapshot().busy, true)
  pending.resolve({ ...person, system_roles: ["ADMIN"] })
  await refresh
  assert.deepEqual(session.getSnapshot().principal?.system_roles, ["ADMIN"])
  const unavailable = createAuthSession(
    fake({
      me: async () => {
        throw new AuthError(503, "SERVICE_UNAVAILABLE")
      },
    }),
  )
  await unavailable.refresh()
  assert.equal(unavailable.getSnapshot().phase, "unavailable")
})
test("catalog 401 bỏ principal; signed-out/limited không được gửi mutation", async () => {
  const session = createAuthSession(fake())
  await session.check()
  await assert.rejects(
    session.catalogMutation(async () => {
      throw new AuthError(401, "UNAUTHENTICATED")
    }),
    /UNAUTHENTICATED/,
  )
  assert.equal(session.getSnapshot().principal, null)
  await assert.rejects(
    session.catalogMutation(async () => {
      assert.fail("không được ghi")
    }),
    /REQUEST_BUSY/,
  )
  const restricted = createAuthSession(fake({ me: async () => limited }))
  await restricted.check()
  await assert.rejects(
    restricted.catalogMutation(async () => {
      assert.fail("không được ghi")
    }),
    /REQUEST_BUSY/,
  )
})

test("focus ở phiên limited giữ form khi kiểm nền, chặn đổi cho tới khi me trả về", async () => {
  const pending = deferred<Principal>()
  let reads = 0
  let changes = 0
  const session = createAuthSession(
    fake({
      me: async () => (++reads === 1 ? limited : pending.promise),
      changePassword: async () => {
        changes++
      },
    }),
  )
  await session.check()
  const refresh = session.refresh()
  assert.equal(session.getSnapshot().phase, "authenticated")
  assert.equal(session.getSnapshot().principal?.must_change_password, true)
  assert.equal(session.getSnapshot().busy, true)
  await session.changePassword("old", "new")
  assert.equal(changes, 0)
  pending.resolve(limited)
  await refresh
  assert.equal(session.getSnapshot().phase, "authenticated")
  assert.equal(session.getSnapshot().busy, false)
})

test("focus chồng nhau ở login giữ thông báo 429 và cooldown, không thêm POST", async () => {
  const pending = deferred<Principal>()
  let reads = 0
  let logins = 0
  const session = createAuthSession(
    fake({
      me: async () => {
        if (++reads === 1) throw new AuthError(401, "UNAUTHENTICATED")
        return pending.promise
      },
      login: async () => {
        logins++
        throw new AuthError(429, "RATE_LIMITED", 30)
      },
    }),
    () => 1000,
  )
  await session.check()
  await session.login("synthetic@example.invalid", "test")
  const message = session.getSnapshot().message
  const refresh = session.refresh()
  const overlapping = session.refresh()
  const during = session.getSnapshot()
  pending.reject(new AuthError(401, "UNAUTHENTICATED"))
  await Promise.all([refresh, overlapping])
  assert.equal(during.phase, "signed-out")
  assert.equal(during.message, message)
  assert.equal(reads, 2)
  assert.equal(session.getSnapshot().message, message)
  assert.equal(session.getSnapshot().retryAt, 31000)
  assert.equal(logins, 1)
})

test("logout thành công có toast một lần; focus không khôi phục thông báo đã đóng", async () => {
  let loggedOut = false
  const session = createAuthSession(
    fake({
      me: async () => {
        if (loggedOut) throw new AuthError(401, "UNAUTHORIZED")
        return person
      },
      logout: async () => {
        loggedOut = true
      },
    }),
  )
  await session.check()
  await session.logout()
  assert.equal(session.getSnapshot().messageKind, "success")
  assert.equal(session.getSnapshot().message, "Bạn đã đăng xuất.")
  const background = session.refresh()
  session.dismissSuccessMessage()
  await background
  assert.equal(session.getSnapshot().phase, "signed-out")
  assert.equal(session.getSnapshot().message, "")
  assert.equal(session.getSnapshot().messageKind, undefined)
})

test("lỗi logout và kết quả đổi mật khẩu chưa rõ không được chuyển thành toast thành công", async () => {
  const logout = createAuthSession(
    fake({
      logout: async () => {
        throw new AuthError(503, "SERVICE_UNAVAILABLE")
      },
    }),
  )
  await logout.check()
  await logout.logout()
  const failure = logout.getSnapshot()
  assert.equal(failure.messageKind, undefined)
  logout.dismissSuccessMessage()
  assert.equal(logout.getSnapshot(), failure)
  const password = createAuthSession(
    fake({
      me: async () => ({ ...person, must_change_password: true }),
      changePassword: async () => {
        throw new AuthError(0, "NETWORK_ERROR")
      },
    }),
  )
  await password.check()
  await password.changePassword("old", "new")
  assert.equal(password.getSnapshot().phase, "password-uncertain")
  assert.equal(password.getSnapshot().messageKind, undefined)
  assert.ok(password.getSnapshot().message)
  password.dismissSuccessMessage()
  assert.ok(password.getSnapshot().message)
})

import { expect, test } from "@playwright/test"

// Smoke frontend cô lập: không gọi backend/DB hoặc dùng phiên đăng nhập thật.
test.beforeEach(async ({ page }) => {
  await page.route("**/api/**", async (route) => {
    expect(route.request().method()).toBe("GET")
    expect(new URL(route.request().url()).pathname).toBe("/api/auth/me")
    await route.fulfill({
      status: 401,
      headers: { "Cache-Control": "no-store" },
      json: {
        code: "UNAUTHENTICATED",
        message: "Vui lòng đăng nhập.",
        request_id: "playwright-smoke",
      },
    })
  })
})

test("đăng nhập hiển thị và chặn form trống trước POST", async ({ page }) => {
  await page.goto("/login")
  await expect(page.getByRole("heading", { name: "Đăng nhập", exact: true })).toBeVisible()
  const email = page.getByLabel("Email công ty")
  const password = page.getByLabel("Mật khẩu", { exact: true })
  await expect(password).toHaveAttribute("type", "password")
  await page.getByRole("button", { name: "Đăng nhập", exact: true }).click()
  await expect(email).toBeFocused()
  expect(await email.evaluate((input: HTMLInputElement) => input.validity.valueMissing)).toBe(true)
})

test("URL riêng tư chuyển về login khi chưa có phiên", async ({ page }) => {
  await page.goto("/my-tasks?task_id=1")
  await expect(page).toHaveURL("/login")
  await expect(page.getByRole("heading", { name: "Đăng nhập", exact: true })).toBeVisible()
  await expect(page.getByRole("heading", { name: "Việc của tôi", exact: true })).toHaveCount(0)
})

test("login dùng được ở 375 px và giữ thứ tự focus", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 812 })
  await page.goto("/login")
  const email = page.getByLabel("Email công ty")
  await expect(email).toBeVisible()
  await email.focus()
  await page.keyboard.press("Tab")
  await expect(page.getByLabel("Mật khẩu", { exact: true })).toBeFocused()
  await page.keyboard.press("Tab")
  await expect(page.getByRole("button", { name: "Đăng nhập", exact: true })).toBeFocused()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(
    true,
  )
})

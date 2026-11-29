import test from "node:test"
import assert from "node:assert/strict"
import { AuthError } from "../session/auth-api.ts"
import {
  createSkillCatalogApi,
  trimCatalogName,
  validCatalogName,
  type ServerSkill,
} from "./skill-catalog-api.ts"
import { parseSkillCatalogQuery, skillCatalogKindAt } from "./skill-catalog-location.ts"
const category = { id: 7, name: "Nhóm" }
const skill: ServerSkill = { id: 8, name: " Kỹ năng ", category }
function json(value: unknown, status = 200) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json" },
  })
}

test("catalog Unicode uses Go whitespace and code points without folding", () => {
  assert.equal(trimCatalogName("\u0085 Tên \u2003"), "Tên")
  assert.equal(trimCatalogName("\uFEFFTên\uFEFF"), "\uFEFFTên\uFEFF")
  assert.equal(validCatalogName("🙂".repeat(100)), true)
  for (const value of [" ", "🙂".repeat(101), "x\0", "x\uD800"])
    assert.equal(validCatalogName(value), false)
  assert.notEqual(trimCatalogName("á"), trimCatalogName("a\u0301"))
})
test("catalog adapter preserves exact before and sends only expected fields with CSRF", async () => {
  const calls: { url: string; init: RequestInit }[] = []
  const api = createSkillCatalogApi(async (url, init) => {
    calls.push({ url: String(url), init: init! })
    if (init?.method === "DELETE") return new Response(null, { status: 204 })
    let status = 200
    if (init?.method === "POST") status = 201
    return json({ ...skill, name: "Mới", category: { id: 9, name: "Nhóm khác" } }, status)
  })
  await api.save("skills", { action: "update", entry: skill }, "\u2003Mới ", 9, "csrf")
  assert.equal(calls[0].url, "/api/skills/8")
  assert.equal(calls[0].init.method, "PATCH")
  assert.deepEqual(JSON.parse(String(calls[0].init.body)), {
    name: "Mới",
    category_id: 9,
    expected_before: { name: " Kỹ năng ", category_id: 7 },
  })
  assert.equal((calls[0].init.headers as Record<string, string>)["X-CSRF-Token"], "csrf")
  assert.equal(calls[0].init.credentials, "same-origin")
  assert.equal(calls[0].init.cache, "no-store")
  assert.equal(calls[0].init.redirect, "error")
  await api.save("skills", { action: "delete", entry: skill }, "", undefined, "csrf")
  assert.deepEqual(JSON.parse(String(calls[1].init.body)), {
    expected_before: { name: " Kỹ năng ", category_id: 7 },
  })
  assert.equal(calls[1].init.method, "DELETE")
})
test("list literal query/filter/page and padding normalize before length check", async () => {
  let observed = ""
  const api = createSkillCatalogApi(async (url) => {
    observed = String(url)
    return json({ items: [], page: 2, page_size: 10, total: 0 })
  })
  await api.list("skills", { q: " \u0085%_ ", categoryId: 7, page: 2, pageSize: 10 })
  const params = new URL(observed, "http://test.invalid").searchParams
  assert.equal(params.get("q"), "%_")
  assert.equal(params.get("category_id"), "7")
  await api.list("skills", { q: " " + "🙂".repeat(100) + " ", page: 2, pageSize: 10 })
  assert.equal(new URL(observed, "http://test.invalid").searchParams.get("q"), "🙂".repeat(100))
})
test("invalid DTO/PII/status and input fail closed", async () => {
  for (const value of [
    { items: [{ ...skill, phone: "private" }], page: 1, page_size: 20, total: 1 },
    { items: [skill, skill], page: 1, page_size: 20, total: 2 },
    { items: [skill], page: 1, page_size: 20, total: 0 },
    { items: [], page: 1, page_size: 20, total: -1 },
  ]) {
    const api = createSkillCatalogApi(async () => json(value))
    await assert.rejects(api.list("skills", { q: "", page: 1, pageSize: 20 }), {
      code: "INVALID_RESPONSE",
    })
  }
  const api = createSkillCatalogApi(async () => json({ code: "DUPLICATE_NAME" }, 409))
  await assert.rejects(api.save("categories", { action: "create" }, "Nhóm", undefined, "token"), {
    status: 409,
    code: "DUPLICATE_NAME",
  })
  await assert.rejects(api.save("skills", { action: "create" }, "Skill", undefined, "token"), {
    status: 400,
  })
  const lost = createSkillCatalogApi(async () => {
    throw new Error("private provider text")
  })
  await assert.rejects(
    lost.list("categories", { q: "", page: 1, pageSize: 20 }),
    (error) =>
      error instanceof AuthError &&
      error.code === "NETWORK_ERROR" &&
      !String(error).includes("private"),
  )
})
test("route query allows only current category fields and retains existing home", () => {
  assert.equal(skillCatalogKindAt("/skill-catalogs/skills"), "skills")
  assert.equal(skillCatalogKindAt("/skills"), undefined)
  assert.deepEqual(parseSkillCatalogQuery("?q=%25_&category_id=7&page=2&page_size=10", "skills"), {
    q: "%_",
    categoryId: 7,
    page: 2,
    pageSize: 10,
  })
  for (const search of [
    "?actor=1",
    "?page=0",
    "?page=1&page=2",
    "?category_id=0",
    "?page_size=101",
    "?q=%00",
    "?q=" + "x".repeat(101),
  ])
    assert.equal(parseSkillCatalogQuery(search, "skills"), null)
  assert.equal(parseSkillCatalogQuery("?category_id=1", "categories"), null)
})

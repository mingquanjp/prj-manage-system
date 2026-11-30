import test from "node:test"
import assert from "node:assert/strict"
import { parsePersonalSkillsLocation } from "./personal-skills-location.ts"

test("URL self mặc định all, page/page_size chỉ lọc lịch sử và giữ request_id", () => {
  assert.deepEqual(parsePersonalSkillsLocation(""), {
    query: { scope: "self", status: "all", page: 1, pageSize: 20 },
    requestId: undefined,
  })
  assert.deepEqual(
    parsePersonalSkillsLocation("?request_id=42&page=3&page_size=2&status=APPROVED"),
    {
      query: { scope: "self", status: "APPROVED", page: 3, pageSize: 2 },
      requestId: 42,
    },
  )
  for (const status of ["all", "PENDING", "APPROVED", "REJECTED"]) {
    assert.equal(parsePersonalSkillsLocation(`?status=${status}`)?.query.status, status)
  }
  assert.equal(
    parsePersonalSkillsLocation("?request_id=2147483647&page=2147483647&page_size=100")?.requestId,
    2147483647,
  )
})
test("URL từ chối field lạ/PII, duplicate và enum không thuộc contract", () => {
  for (const search of [
    "?employee_id=12",
    "?skill_id=6",
    "?official_page=2",
    "?scope=review",
    "?explanation=private",
    "?page=1&page=2",
    "?request_id=1&request_id=2",
    "?status=all&status=PENDING",
    "?page_size=20&page_size=20",
    "?status=WITHDRAWN",
    "?status=pending",
    "?status=",
    "?status=%00",
  ])
    assert.equal(parsePersonalSkillsLocation(search), null, search)
})
test("URL từ chối ID/phân trang không canonical và hash", () => {
  for (const field of ["request_id", "page", "page_size"]) {
    for (const value of ["", "0", "01", "-1", "1.0", "1e2", "2147483648", "abc", "%00"]) {
      const search = `?${field}=${value}`
      assert.equal(parsePersonalSkillsLocation(search), null, search)
    }
  }
  assert.equal(parsePersonalSkillsLocation("?page_size=101"), null)
  assert.equal(parsePersonalSkillsLocation("?request_id=42", "#details"), null)
  assert.equal(parsePersonalSkillsLocation("", "#"), null)
})

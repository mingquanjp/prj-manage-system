import test from "node:test"
import assert from "node:assert/strict"
import { parseSkillReviewsLocation, skillReviewsUrl } from "./skill-reviews-location.ts"

test("review defaults PENDING explicitly; request_id close preserves all filters and page", () => {
  assert.deepEqual(parseSkillReviewsLocation(""), {
    query: { scope: "review", status: "PENDING", page: 1, pageSize: 20 },
    requestId: undefined,
  })
  const parsed = parseSkillReviewsLocation(
    "?status=all&employee_id=12&skill_id=7&page=3&page_size=10&request_id=99",
  )!
  assert.deepEqual(parsed, {
    query: { scope: "review", status: "all", employeeId: 12, skillId: 7, page: 3, pageSize: 10 },
    requestId: 99,
  })
  assert.equal(
    skillReviewsUrl(parsed.query),
    "/skill-reviews?status=all&page=3&page_size=10&employee_id=12&skill_id=7",
  )
  assert.equal(
    skillReviewsUrl(parsed.query, 99),
    "/skill-reviews?status=all&page=3&page_size=10&employee_id=12&skill_id=7&request_id=99",
  )
})
test("review URL allowlists unique query and positive bounded IDs/pages", () => {
  for (const value of [
    "?scope=self",
    "?status=approved",
    "?status=PENDING&status=all",
    "?page=0",
    "?page=2147483648",
    "?page_size=101",
    "?employee_id=",
    "?employee_id=-1",
    "?skill_id=01",
    "?request_id=0",
    "?request_id=1&request_id=2",
    "?employee_id=9007199254740993",
    "?request_id=2.5",
  ])
    assert.equal(parseSkillReviewsLocation(value), null, value)
  assert.equal(
    parseSkillReviewsLocation("?status=REJECTED&employee_id=2147483647&page_size=100")?.query
      .employeeId,
    2147483647,
  )
})

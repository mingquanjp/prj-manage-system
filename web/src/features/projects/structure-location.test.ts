import test from "node:test"
import assert from "node:assert/strict"
import { parseStructureLocation, structureUrl } from "./structure-location.ts"
test("structure deep link retains task and list filters without draft data", () => {
  const parsed = parseStructureLocation(
    "?view=structure&task_id=3&group_id=22&q=A%25_&page=2&page_size=20",
  )!
  assert.deepEqual(parsed, {
    view: "structure",
    taskId: 3,
    query: { q: "A%_", groupId: 22, page: 2, pageSize: 20 },
  })
  assert.equal(
    structureUrl(5, parsed.query),
    "/projects/5?view=structure&page=2&page_size=20&q=A%25_&group_id=22",
  )
})
test("query rejects duplicated, unknown, malformed ID, Unicode and oversized search", () => {
  for (const value of [
    "?task_id=0",
    "?task_id=01",
    "?group_id=2147483648",
    "?view=structure&view=overview",
    "?actor=2",
    "?page_size=101",
    "?q=%00",
    "?view=tasks",
    `?q=${"á".repeat(151)}`,
  ])
    assert.equal(parseStructureLocation(value), null, value)
})

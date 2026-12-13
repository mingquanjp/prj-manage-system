import assert from "node:assert/strict"
import { test } from "node:test"
import { parseProjectLocation, projectListUrl } from "./project-location.ts"

test("dự án giữ bộ lọc, tìm literal và phân trang trên URL", () => {
  assert.deepEqual(parseProjectLocation("/projects", ""), {
    kind: "list",
    query: { q: "", page: 1, pageSize: 20 },
  })
  const query = { q: "%_ dự án", status: "PLANNING" as const, page: 2, pageSize: 10 }
  const url = projectListUrl(query)
  assert.deepEqual(parseProjectLocation("/projects", url.slice("/projects".length)), {
    kind: "list",
    query,
  })
  assert.deepEqual(
    parseProjectLocation("/projects", "?q=" + encodeURIComponent("\u0085 dự án \u0085")),
    {
      kind: "list",
      query: { q: "dự án", page: 1, pageSize: 20 },
    },
  )
})

test("workspace dùng project ID và giữ query cấu trúc cho deep link", () => {
  assert.deepEqual(
    parseProjectLocation(
      "/projects/2147483647",
      "?view=structure&task_id=8&group_id=3&q=%25_&page=2&page_size=100",
    ),
    {
      kind: "detail",
      projectId: 2147483647,
      view: "structure",
    },
  )
  assert.deepEqual(parseProjectLocation("/projects/1", ""), {
    kind: "detail",
    projectId: 1,
    view: "overview",
  })
  for (const path of [
    "/projects/0",
    "/projects/01",
    "/projects/-1",
    "/projects/2147483648",
    "/projects/1/tasks/2",
    "/projects/1/",
  ])
    assert.equal(parseProjectLocation(path, ""), null)
})

test("query sai, lặp hoặc chứa dữ liệu ngoài allowlist không mở workspace", () => {
  for (const query of [
    "?page=0",
    "?page=2147483648",
    "?page_size=101",
    "?page=1&page=2",
    "?q=%00",
    "?q=" + "a".repeat(151),
    "?status=all",
    "?actor=3",
    "?view=structure",
  ])
    assert.equal(parseProjectLocation("/projects", query), null, query)
  for (const query of [
    "?view=kanban",
    "?view=structure&view=overview",
    "?task_id=0",
    "?task_id=3&task_id=4",
    "?group_id=2147483648",
    "?status=PLANNING",
    "?note=private",
  ])
    assert.equal(parseProjectLocation("/projects/1", query), null, query)
  assert.equal(parseProjectLocation("/projects/1", "", "#task"), null)
  assert.equal(parseProjectLocation("/projects", "?q=" + "😀".repeat(150))?.kind, "list")
})

test("phân công dùng URL riêng, không nhận nháp hoặc query chưa hỗ trợ", () => {
  assert.deepEqual(parseProjectLocation("/projects/7/assignments", ""), {
    kind: "detail",
    projectId: 7,
    view: "assignments",
  })
  for (const path of [
    "/projects/0/assignments",
    "/projects/01/assignments",
    "/projects/7/assignments/",
    "/projects/2147483648/assignments",
  ])
    assert.equal(parseProjectLocation(path, ""), null)
  for (const query of [
    "?view=overview",
    "?employee_id=4",
    "?key=secret",
    "?q=MAS",
    "?page=2",
    "?group_id=0",
    "?group_id=1&group_id=2",
    "?page_size=101",
  ])
    assert.equal(parseProjectLocation("/projects/7/assignments", query), null)
})

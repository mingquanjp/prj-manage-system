import { skillId, skillStatuses, type SkillRequestQuery } from "./skill-requests-api.ts"
export function parsePersonalSkillsLocation(search: string, hash = "") {
  if (hash) return null
  const params = new URLSearchParams(search)
  if (
    [...params.keys()].some(
      (key) =>
        !["request_id", "status", "page", "page_size"].includes(key) ||
        params.getAll(key).length !== 1,
    )
  )
    return null
  const status = params.get("status") ?? "all"
  if (status !== "all" && !Object.hasOwn(skillStatuses, status)) return null
  const page = params.get("page") ?? "1",
    size = params.get("page_size") ?? "20",
    id = params.get("request_id")
  for (const value of [page, size, id]) {
    if (value !== null && (!/^[1-9]\d*$/.test(value) || !skillId(Number(value)))) return null
  }
  if (Number(size) > 100) return null
  const query: SkillRequestQuery = {
    scope: "self",
    status: status as SkillRequestQuery["status"],
    page: Number(page),
    pageSize: Number(size),
  }
  let requestId: number | undefined
  if (id !== null) requestId = Number(id)
  return { query, requestId }
}

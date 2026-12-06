import { skillId, trimSkillText, validSkillText } from "../skills/skill-requests-api.ts"
import type { StructureQuery } from "./structure-api.ts"
export function parseStructureLocation(search: string) {
  const params = new URLSearchParams(search)
  const allowed = ["view", "task_id", "group_id", "q", "page", "page_size"]
  if ([...params.keys()].some((key) => !allowed.includes(key) || params.getAll(key).length !== 1))
    return null
  const view = params.get("view") ?? "overview"
  if (view !== "overview" && view !== "structure") return null
  const q = trimSkillText(params.get("q") ?? ""),
    page = params.get("page") ?? "1",
    size = params.get("page_size") ?? "20"
  if (
    !validSkillText(q) ||
    [...q].length > 150 ||
    !/^[1-9]\d*$/.test(page) ||
    !/^[1-9]\d*$/.test(size) ||
    !skillId(Number(page)) ||
    !skillId(Number(size)) ||
    Number(size) > 100
  )
    return null
  const query: StructureQuery = { q, page: Number(page), pageSize: Number(size) }
  const group = params.get("group_id"),
    task = params.get("task_id")
  let taskId: number | undefined
  if (group !== null) {
    if (!/^[1-9]\d*$/.test(group) || !skillId(Number(group))) return null
    query.groupId = Number(group)
  }
  if (task !== null) {
    if (!/^[1-9]\d*$/.test(task) || !skillId(Number(task))) return null
    taskId = Number(task)
  }
  return { view, query, taskId }
}
export function structureUrl(projectId: number, query: StructureQuery, taskId?: number) {
  const params = new URLSearchParams({
    view: "structure",
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  if (query.q) params.set("q", query.q)
  if (query.groupId !== undefined) params.set("group_id", String(query.groupId))
  if (taskId !== undefined) params.set("task_id", String(taskId))
  return `/projects/${projectId}?${params}`
}

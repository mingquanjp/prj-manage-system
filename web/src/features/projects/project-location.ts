import { trimCatalogName } from "../organization/catalog-api.ts"
import type { ProjectQuery } from "./project-api.ts"

export type ProjectLocation =
  | { kind: "list"; query: ProjectQuery }
  | { kind: "detail"; projectId: number; view: "overview" | "structure" | "assignments" }

function validId(value: string) {
  return /^[1-9]\d*$/.test(value) && Number(value) <= 2147483647
}

export function parseProjectLocation(
  path: string,
  search: string,
  hash = "",
): ProjectLocation | null {
  if (hash) return null
  const params = new URLSearchParams(search)
  const isList = path === "/projects"
  const match = /^\/projects\/([1-9]\d*)(\/assignments)?$/.exec(path)
  if (!isList && (!match || !validId(match[1]))) return null
  let allowed = ["q", "status", "page", "page_size"]
  if (!isList) allowed = ["view", "task_id", "group_id", "q", "page", "page_size"]
  if (match?.[2]) allowed = []
  if ([...params.keys()].some((key) => !allowed.includes(key) || params.getAll(key).length !== 1))
    return null
  const page = params.get("page") ?? "1"
  const pageSize = params.get("page_size") ?? "20"
  const q = trimCatalogName(params.get("q") ?? "")
  if (
    !validId(page) ||
    !validId(pageSize) ||
    Number(pageSize) > 100 ||
    [...q].length > 150 ||
    q.includes("\0") ||
    /[\uD800-\uDFFF]/u.test(q)
  )
    return null
  if (isList) {
    const status = params.get("status")
    if (
      status !== null &&
      !["PLANNING", "IN_PROGRESS", "COMPLETED", "CLOSED", "CANCELLED"].includes(status)
    )
      return null
    const query: ProjectQuery = { q, page: Number(page), pageSize: Number(pageSize) }
    if (status !== null) query.status = status as ProjectQuery["status"]
    return { kind: "list", query }
  }
  if (match?.[2]) {
    return { kind: "detail", projectId: Number(match[1]), view: "assignments" }
  }
  const view = params.get("view") ?? "overview"
  if (view !== "overview" && view !== "structure") return null
  for (const key of ["task_id", "group_id"]) {
    const value = params.get(key)
    if (value !== null && !validId(value)) return null
  }
  return { kind: "detail", projectId: Number(match![1]), view }
}

export function projectListUrl(query: ProjectQuery) {
  const params = new URLSearchParams({
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  if (query.q) params.set("q", query.q)
  if (query.status) params.set("status", query.status)
  return `/projects?${params}`
}

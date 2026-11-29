import {
  skillCatalogId,
  trimCatalogName,
  type SkillCatalogKind,
  type SkillCatalogQuery,
} from "./skill-catalog-api.ts"

export function skillCatalogKindAt(path: string): SkillCatalogKind | undefined {
  if (path === "/skill-catalogs/categories") return "categories"
  if (path === "/skill-catalogs/skills") return "skills"
}
export function parseSkillCatalogQuery(
  search: string,
  kind: SkillCatalogKind,
): SkillCatalogQuery | null {
  const params = new URLSearchParams(search)
  const allowed = ["q", "page", "page_size"]
  if (kind === "skills") allowed.push("category_id")
  if ([...params.keys()].some((key) => !allowed.includes(key) || params.getAll(key).length !== 1))
    return null
  const q = trimCatalogName(params.get("q") ?? "")
  const page = params.get("page") ?? "1",
    size = params.get("page_size") ?? "20"
  if (
    [...q].length > 100 ||
    q.includes("\0") ||
    /[\uD800-\uDFFF]/u.test(q) ||
    !/^[1-9]\d*$/.test(page) ||
    !/^[1-9]\d*$/.test(size) ||
    !skillCatalogId(Number(page)) ||
    !skillCatalogId(Number(size)) ||
    Number(size) > 100
  )
    return null
  const query: SkillCatalogQuery = { q, page: Number(page), pageSize: Number(size) }
  const category = params.get("category_id")
  if (category !== null) {
    if (!/^[1-9]\d*$/.test(category) || !skillCatalogId(Number(category))) return null
    query.categoryId = Number(category)
  }
  return query
}

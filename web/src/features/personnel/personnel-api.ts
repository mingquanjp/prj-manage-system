import { AuthError } from "../session/auth-api.ts"
import { createCatalogApi, trimCatalogName, type CatalogItem } from "../organization/catalog-api.ts"
import { createSkillCatalogApi } from "../skill-catalog/skill-catalog-api.ts"
import { projectId, validProjectText } from "../projects/project-api.ts"

export const personnelLevels = ["BASIC", "INTERMEDIATE", "ADVANCED", "EXPERT"] as const
export type PersonnelLevel = (typeof personnelLevels)[number]
export const personnelLevelLabels: Record<PersonnelLevel, string> = {
  BASIC: "Cơ bản",
  INTERMEDIATE: "Trung cấp",
  ADVANCED: "Nâng cao",
  EXPERT: "Chuyên gia",
}
export type PersonnelQuery = {
  q: string
  page: number
  pageSize: number
  departmentId?: number
  positionId?: number
  skillId?: number
  minLevel?: PersonnelLevel
  minYears?: string
}
export type ProfessionalPerson = {
  employee_id: number
  employee_code: string
  fullname: string
  department: string | null
  position: string | null
  job_level: string | null
}
export type PersonnelLoad = {
  open_task_count: number
  estimate_hours: string
  open_project_count: number
}
export type PersonnelRow = { person: ProfessionalPerson; load: PersonnelLoad }
export type PersonnelPage = {
  items: PersonnelRow[]
  total: number
  page: number
  page_size: number
}
export type PersonnelSkill = {
  skill_id: number
  skill_name: string
  level: PersonnelLevel
  years_experience: string | null
}
export type PersonnelDetail = PersonnelRow & {
  skills: { items: PersonnelSkill[]; total: number; page: number; page_size: number }
  execution_history_available: false
  cv_available: false
}
export type PersonnelPickers = {
  departments: CatalogItem[]
  positions: CatalogItem[]
  skills: CatalogItem[]
}
function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}
function exact(value: Record<string, unknown>, keys: string[]) {
  return Object.keys(value).length === keys.length && keys.every((key) => key in value)
}
function count(value: unknown): value is number {
  return Number.isSafeInteger(value) && (value as number) >= 0
}
function text(value: unknown): value is string | null {
  return value === null || validProjectText(value)
}
function invalid(): never {
  throw new AuthError(0, "INVALID_RESPONSE")
}
function person(value: unknown): ProfessionalPerson {
  if (
    !object(value) ||
    !exact(value, [
      "employee_id",
      "employee_code",
      "fullname",
      "department",
      "position",
      "job_level",
    ]) ||
    !projectId(value.employee_id) ||
    !validProjectText(value.employee_code) ||
    !value.employee_code ||
    !validProjectText(value.fullname) ||
    !value.fullname ||
    !text(value.department) ||
    !text(value.position) ||
    !text(value.job_level)
  )
    return invalid()
  return value as ProfessionalPerson
}
function load(value: unknown): PersonnelLoad {
  if (
    !object(value) ||
    !exact(value, ["open_task_count", "estimate_hours", "open_project_count"]) ||
    !count(value.open_task_count) ||
    !count(value.open_project_count) ||
    typeof value.estimate_hours !== "string" ||
    !/^(0|[1-9]\d*)\.\d{2}$/.test(value.estimate_hours)
  )
    return invalid()
  return value as PersonnelLoad
}
function page(
  value: unknown,
  expectedPage: number,
  pageSize: number,
): Record<string, unknown> & { items: unknown[]; total: number } {
  if (
    !object(value) ||
    !exact(value, ["items", "total", "page", "page_size"]) ||
    !Array.isArray(value.items) ||
    !count(value.total) ||
    value.page !== expectedPage ||
    value.page_size !== pageSize ||
    value.items.length !==
      Math.min(pageSize, Math.max(0, value.total - (expectedPage - 1) * pageSize))
  )
    return invalid()
  return value as Record<string, unknown> & { items: unknown[]; total: number }
}
function pagination(page: number, pageSize: number) {
  return projectId(page) && projectId(pageSize) && pageSize <= 100
}
export function personnelQueryValid(query: PersonnelQuery) {
  return (
    pagination(query.page, query.pageSize) &&
    validProjectText(query.q) &&
    [...trimCatalogName(query.q)].length <= 100 &&
    [query.departmentId, query.positionId, query.skillId].every(
      (id) => id === undefined || projectId(id),
    ) &&
    (query.minLevel === undefined || personnelLevels.includes(query.minLevel)) &&
    (query.minYears === undefined ||
      /^(?:(?:[0-9]|[1-5][0-9])(?:\.[0-9])?|60(?:\.0)?)$/.test(query.minYears)) &&
    ((query.minLevel === undefined && query.minYears === undefined) || query.skillId !== undefined)
  )
}
export function personnelHref(query: PersonnelQuery, employeeId?: number) {
  const params = new URLSearchParams({
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  if (query.q) params.set("q", query.q)
  for (const [key, value] of [
    ["department_id", query.departmentId],
    ["position_id", query.positionId],
    ["skill_id", query.skillId],
    ["min_level", query.minLevel],
    ["min_years", query.minYears],
  ] as const) {
    if (value !== undefined) params.set(key, String(value))
  }
  if (employeeId !== undefined) params.set("employee_id", String(employeeId))
  return `/personnel?${params}`
}
export function parsePersonnelLocation(
  search: string,
  hash = "",
): { query: PersonnelQuery; employeeId?: number } | undefined {
  if (hash) return
  const params = new URLSearchParams(search),
    allowed = [
      "q",
      "page",
      "page_size",
      "department_id",
      "position_id",
      "skill_id",
      "min_level",
      "min_years",
      "employee_id",
    ]
  for (const key of params.keys())
    if (!allowed.includes(key) || params.getAll(key).length !== 1) return
  function id(key: string, fallback?: number) {
    const value = params.get(key)
    if (value === null) return fallback
    if (!/^[1-9]\d*$/.test(value) || !projectId(Number(value))) return NaN
    return Number(value)
  }
  const query: PersonnelQuery = {
    q: trimCatalogName(params.get("q") ?? ""),
    page: id("page", 1)!,
    pageSize: id("page_size", 20)!,
    departmentId: id("department_id"),
    positionId: id("position_id"),
    skillId: id("skill_id"),
  }
  if (params.has("min_level")) query.minLevel = params.get("min_level") as PersonnelLevel
  if (params.has("min_years")) query.minYears = params.get("min_years")!
  const employeeId = id("employee_id")
  if (!personnelQueryValid(query) || (employeeId !== undefined && !projectId(employeeId))) return
  return { query, employeeId }
}
export function createPersonnelApi(fetcher: typeof fetch = fetch) {
  async function get(path: string, signal?: AbortSignal): Promise<unknown> {
    let combined = AbortSignal.timeout(15000)
    if (signal) combined = AbortSignal.any([signal, combined])
    let response: Response
    try {
      response = await fetcher(path, {
        signal: combined,
        credentials: "same-origin",
        cache: "no-store",
        redirect: "error",
        headers: { Accept: "application/json" },
      })
    } catch {
      throw new AuthError(0, "NETWORK_ERROR")
    }
    if (!response.ok) {
      let code = "HTTP_ERROR"
      try {
        const body: unknown = await response.json()
        if (object(body) && typeof body.code === "string") code = body.code
      } catch {
        /* Proxy có thể không trả JSON. */
      }
      throw new AuthError(response.status, code)
    }
    if (
      response.status !== 200 ||
      !response.headers.get("Content-Type")?.toLowerCase().startsWith("application/json")
    )
      return invalid()
    try {
      return await response.json()
    } catch {
      return invalid()
    }
  }
  return {
    async list(query: PersonnelQuery, signal?: AbortSignal): Promise<PersonnelPage> {
      if (!personnelQueryValid(query)) throw new AuthError(400, "VALIDATION_ERROR")
      const value = page(
        await get(
          personnelHref({ ...query, q: trimCatalogName(query.q) }).replace(
            "/personnel?",
            "/api/personnel?",
          ),
          signal,
        ),
        query.page,
        query.pageSize,
      )
      const items = value.items.map((entry) => {
        if (!object(entry) || !exact(entry, ["person", "load"])) return invalid()
        return { person: person(entry.person), load: load(entry.load) }
      })
      if (new Set(items.map((entry) => entry.person.employee_id)).size !== items.length)
        return invalid()
      return { items, total: value.total, page: query.page, page_size: query.pageSize }
    },
    async detail(
      employeeId: number,
      skillPage: number,
      pageSize: number,
      signal?: AbortSignal,
    ): Promise<PersonnelDetail> {
      if (!projectId(employeeId) || !pagination(skillPage, pageSize))
        throw new AuthError(400, "VALIDATION_ERROR")
      const value = await get(
        `/api/personnel/${employeeId}?page=${skillPage}&page_size=${pageSize}`,
        signal,
      )
      if (
        !object(value) ||
        !exact(value, [
          "person",
          "load",
          "skills",
          "execution_history_available",
          "cv_available",
        ]) ||
        value.execution_history_available !== false ||
        value.cv_available !== false
      )
        return invalid()
      const info = person(value.person),
        skills = page(value.skills, skillPage, pageSize)
      if (info.employee_id !== employeeId) return invalid()
      const items = skills.items.map((entry) => {
        if (
          !object(entry) ||
          !exact(entry, ["skill_id", "skill_name", "level", "years_experience"]) ||
          !projectId(entry.skill_id) ||
          !validProjectText(entry.skill_name) ||
          !entry.skill_name ||
          !personnelLevels.includes(entry.level as PersonnelLevel) ||
          (entry.years_experience !== null &&
            (typeof entry.years_experience !== "string" ||
              !/^(0|[1-9]\d*)\.[0-9]$/.test(entry.years_experience)))
        )
          return invalid()
        return entry as PersonnelSkill
      })
      if (new Set(items.map((entry) => entry.skill_id)).size !== items.length) return invalid()
      return {
        person: info,
        load: load(value.load),
        skills: { items, total: skills.total, page: skillPage, page_size: pageSize },
        execution_history_available: false,
        cv_available: false,
      }
    },
    async pickers(signal?: AbortSignal): Promise<PersonnelPickers> {
      const catalog = createCatalogApi(fetcher),
        skillApi = createSkillCatalogApi(fetcher)
      async function catalogs(kind: "departments" | "positions") {
        const items: CatalogItem[] = []
        let current = 1
        let total: number
        do {
          const result = await catalog.list(kind, "", current, 100, signal)
          items.push(...result.items)
          total = result.pagination.total
          current++
        } while ((current - 1) * 100 < total)
        return items
      }
      async function skills() {
        const items: CatalogItem[] = []
        let current = 1
        let total: number
        do {
          const result = await skillApi.list(
            "skills",
            { q: "", page: current, pageSize: 100 },
            signal,
          )
          items.push(...result.items.map(({ id, name }) => ({ id, name })))
          total = result.total
          current++
        } while ((current - 1) * 100 < total)
        return items
      }
      const [departments, positions, allSkills] = await Promise.all([
        catalogs("departments"),
        catalogs("positions"),
        skills(),
      ])
      return { departments, positions, skills: allSkills }
    },
  }
}
export type PersonnelApi = ReturnType<typeof createPersonnelApi>
export function personnelErrorMessage(error: unknown) {
  if (error instanceof AuthError) {
    if (error.status === 401) return "Phiên đã hết hiệu lực. Vui lòng đăng nhập lại."
    if (error.status === 403)
      return "Bạn không còn quyền tra cứu nghề nghiệp. Dữ liệu đã được đóng."
    if (error.status === 404) return "Không tìm thấy nhân sự được phép xem."
    if (error.status === 400)
      return "Kiểm tra bộ lọc: mức và số năm tối thiểu cần một kỹ năng; số năm từ 0 đến 60."
  }
  return "Chưa tải được dữ liệu. Hãy thử tải lại."
}

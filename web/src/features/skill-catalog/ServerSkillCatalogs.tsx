import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import { Pencil1Icon, PlusIcon, TrashIcon } from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import type { AuthSession } from "../session/auth-session"
import {
  createSkillCatalogApi,
  skillCatalogLabels,
  trimCatalogName,
  type SkillCatalogEditor,
  type SkillCatalogKind,
  type SkillCatalogQuery,
} from "./skill-catalog-api"
import { createSkillCatalogResource } from "./skill-catalog-resource"
import { ServerSkillCatalogDialog } from "./ServerSkillCatalogDialog"
import { parseSkillCatalogQuery } from "./skill-catalog-location"

export function ServerSkillCatalogs({
  kind,
  session,
  busy,
}: {
  kind: SkillCatalogKind
  session: AuthSession
  busy: boolean
}) {
  const location = useLocation()
  const navigate = useNavigate()
  const query = useMemo(
    () => parseSkillCatalogQuery(location.search, kind),
    [location.search, kind],
  )
  const resource = useMemo(
    () => createSkillCatalogResource(createSkillCatalogApi(), session, kind),
    [session, kind],
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [search, setSearch] = useState(query?.q ?? "")
  const [categoryId, setCategoryId] = useState(String(query?.categoryId ?? ""))
  const [searchError, setSearchError] = useState("")
  const returnFocus = useRef<HTMLElement | null>(null)
  useEffect(() => resource.connect(), [resource])
  useEffect(() => {
    if (query) void resource.load(query)
  }, [resource, query])
  function reload() {
    if (!query) return
    void resource.load(query)
    document.getElementById("skill-catalog-heading")?.focus()
  }
  function go(next: SkillCatalogQuery) {
    const params = new URLSearchParams({
      q: next.q,
      page: String(next.page),
      page_size: String(next.pageSize),
    })
    if (next.categoryId !== undefined) params.set("category_id", String(next.categoryId))
    void navigate(`/skill-catalogs/${kind}?${params}`)
  }
  function open(editor: SkillCatalogEditor) {
    returnFocus.current = document.activeElement as HTMLElement
    resource.open(editor)
  }
  if (!query)
    return (
      <section className="rounded-xl border border-border bg-white p-6">
        <h1 className="text-2xl font-semibold">Đường dẫn danh mục chưa hợp lệ</h1>
        <Button asChild variant="outline" className="mt-4">
          <Link to={`/skill-catalogs/${kind}`}>Về danh mục</Link>
        </Button>
      </section>
    )
  const disabled =
    busy || state.saving || state.phase !== "ready" || state.mustReload || state.denied
  const page = state.page
  let addLabel = "Thêm nhóm kỹ năng"
  if (kind === "skills") addLabel = "Thêm kỹ năng"
  let categoryClass = "filter-chip",
    skillClass = "filter-chip"
  let categoryCurrent: "page" | undefined, skillCurrent: "page" | undefined
  if (kind === "skills") {
    skillClass += " filter-active"
    skillCurrent = "page"
  } else {
    categoryClass += " filter-active"
    categoryCurrent = "page"
  }
  return (
    <section>
      <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="eyebrow">QUẢN TRỊ · GIÁM ĐỐC</p>
          <h1
            id="skill-catalog-heading"
            tabIndex={-1}
            className="mt-2 text-2xl font-semibold outline-none"
          >
            Danh mục kỹ năng
          </h1>
          <p className="mt-2 max-w-2xl text-sm leading-6 text-muted-foreground">
            Thống nhất cách gọi và nhóm kỹ năng. Sửa tên hoặc nhóm giữ nguyên định danh; không dùng
            để đổi bản chất kỹ năng đã được sử dụng.
          </p>
        </div>
        {!state.denied && (
          <Button disabled={disabled} onClick={() => open({ action: "create" })}>
            <PlusIcon />
            {addLabel}
          </Button>
        )}
      </div>
      <div className="mb-5 flex flex-wrap gap-2" aria-label="Chọn danh mục kỹ năng">
        <Link
          to="/skill-catalogs/categories"
          className={categoryClass}
          aria-current={categoryCurrent}
        >
          Nhóm kỹ năng
        </Link>
        <Link to="/skill-catalogs/skills" className={skillClass} aria-current={skillCurrent}>
          Kỹ năng
        </Link>
      </div>
      {!state.denied && (
        <form
          className="mb-5 flex flex-wrap items-end gap-3"
          onSubmit={(event) => {
            event.preventDefault()
            const q = trimCatalogName(search)
            if ([...q].length > 100 || q.includes("\0") || /[\uD800-\uDFFF]/u.test(q)) {
              setSearchError("Từ khóa tối đa 100 ký tự hợp lệ.")
              return
            }
            setSearchError("")
            const next: SkillCatalogQuery = { q, page: 1, pageSize: query.pageSize }
            if (categoryId) next.categoryId = Number(categoryId)
            go(next)
          }}
        >
          <div className="w-full sm:w-64">
            <label htmlFor="skill-search" className="field-label mb-2 block">
              Tìm {skillCatalogLabels[kind].toLowerCase()}
            </label>
            <input
              id="skill-search"
              className="field w-full"
              value={search}
              disabled={busy || state.saving}
              onChange={(event) => setSearch(event.target.value)}
            />
          </div>
          {kind === "skills" && (
            <div className="w-full sm:w-56">
              <label htmlFor="skill-category-filter" className="field-label mb-2 block">
                Nhóm kỹ năng
              </label>
              <select
                id="skill-category-filter"
                className="field w-full"
                value={categoryId}
                disabled={busy || state.saving || state.phase !== "ready"}
                onChange={(event) => setCategoryId(event.target.value)}
              >
                <option value="">Tất cả nhóm</option>
                {state.categories.map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.name}
                  </option>
                ))}
              </select>
            </div>
          )}
          <Button type="submit" variant="outline" disabled={busy || state.saving}>
            Tìm kiếm
          </Button>
        </form>
      )}
      {searchError && (
        <p role="alert" className="mb-4 text-sm text-warning">
          {searchError}
        </p>
      )}
      {state.message && !state.editor && (
        <p role="status" className="mb-4 rounded-lg bg-accent p-3 text-sm leading-6">
          {state.message}
        </p>
      )}
      {state.phase === "loading" && (
        <p role="status" className="py-6 text-sm text-muted-foreground">
          Đang tải danh mục…
        </p>
      )}
      {page && !state.denied && (
        <>
          <div
            className="overflow-x-auto rounded-xl border border-border bg-white"
            role="region"
            aria-label="Bảng danh mục kỹ năng"
            tabIndex={0}
          >
            <table className="w-full min-w-[520px] text-left text-sm">
              <thead className="table-heading">
                <tr>
                  <th scope="col" className="px-5 py-3">
                    Tên {skillCatalogLabels[kind].toLowerCase()}
                  </th>
                  {kind === "skills" && (
                    <th scope="col" className="px-5 py-3">
                      Nhóm kỹ năng
                    </th>
                  )}
                  <th scope="col" className="w-28 px-5 py-3 text-right">
                    Thao tác
                  </th>
                </tr>
              </thead>
              <tbody>
                {page.items.map((entry) => (
                  <tr key={entry.id} className="border-t border-border">
                    <th
                      scope="row"
                      className="max-w-sm whitespace-pre-wrap break-words px-5 py-3 font-medium"
                    >
                      {entry.name}
                    </th>
                    {"category" in entry && (
                      <td className="max-w-xs break-words px-5 py-3 text-muted-foreground">
                        {entry.category.name}
                      </td>
                    )}
                    <td className="px-4 py-2">
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="icon"
                          disabled={disabled}
                          aria-label={`Sửa ${entry.name}`}
                          onClick={() => open({ action: "update", entry })}
                        >
                          <Pencil1Icon />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          disabled={disabled}
                          className="text-warning"
                          aria-label={`Xóa ${entry.name}`}
                          onClick={() => open({ action: "delete", entry })}
                        >
                          <TrashIcon />
                        </Button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {!page.items.length && (
              <p className="p-6 text-sm text-muted-foreground">
                Không có mục phù hợp. Hãy đổi bộ lọc hoặc thêm mục mới.
              </p>
            )}
          </div>
          <div className="mt-4 flex flex-wrap items-center gap-3 text-sm">
            <p className="mr-auto tabular-nums">
              Trang {page.page} · {page.total} mục
            </p>
            <Button
              variant="outline"
              disabled={busy || state.saving || query.page <= 1}
              onClick={() => go({ ...query, page: query.page - 1 })}
            >
              Trang trước
            </Button>
            <Button
              variant="outline"
              disabled={busy || state.saving || page.page * page.page_size >= page.total}
              onClick={() => go({ ...query, page: query.page + 1 })}
            >
              Trang sau
            </Button>
          </div>
        </>
      )}
      <Button variant="outline" className="mt-4" disabled={busy || state.saving} onClick={reload}>
        Tải lại danh sách
      </Button>
      {state.editor && !state.denied && (
        <ServerSkillCatalogDialog
          kind={kind}
          editor={state.editor}
          categories={state.categories}
          busy={busy || state.saving}
          mustReload={state.mustReload}
          message={state.message}
          returnFocus={returnFocus}
          onClose={resource.close}
          onReload={reload}
          onSave={async (name, selectedCategory) => {
            if (await resource.save(name, selectedCategory)) {
              const message = resource.getSnapshot().message
              void resource.load(query, message)
              document.getElementById("skill-catalog-heading")?.focus()
            }
          }}
        />
      )}
    </section>
  )
}

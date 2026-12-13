import { useEffect, useMemo, useRef, useState, useSyncExternalStore, type FormEvent } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import type { AuthSession } from "../session/auth-session"
import {
  createPersonnelApi,
  parsePersonnelLocation,
  personnelHref,
  personnelLevels,
  personnelLevelLabels,
  personnelQueryValid,
  type PersonnelLevel,
  type PersonnelQuery,
  type PersonnelLoad,
  type PersonnelApi,
} from "./personnel-api"
import { createPersonnelResource } from "./personnel-resource"

function LoadSummary({ load }: { load: PersonnelLoad }) {
  return (
    <p className="text-sm tabular-nums">
      {load.open_task_count} công việc · {load.estimate_hours} giờ ước tính ·{" "}
      {load.open_project_count} dự án
    </p>
  )
}
function missing(value: string | null) {
  if (value === null) return "Chưa cung cấp"
  return value
}
export function ServerPersonnelDirectory({
  session,
  api,
  onAccessDenied,
}: {
  session: AuthSession
  api?: PersonnelApi
  onAccessDenied?: () => void
}) {
  const location = useLocation(),
    navigate = useNavigate()
  const parsed = useMemo(
    () => parsePersonnelLocation(location.search, location.hash),
    [location.search, location.hash],
  )
  const deniedCallback = useRef(onAccessDenied)
  useEffect(() => {
    deniedCallback.current = onAccessDenied
  }, [onAccessDenied])
  const resource = useMemo(
    () =>
      createPersonnelResource(api ?? createPersonnelApi(), session, () =>
        deniedCallback.current?.(),
      ),
    [api, session],
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [filter, setFilter] = useState<PersonnelQuery>(
      parsed?.query ?? { q: "", page: 1, pageSize: 20 },
    ),
    [filterError, setFilterError] = useState("")
  const focusReturn = useRef<HTMLElement | null>(null),
    heading = useRef<HTMLHeadingElement | null>(null)
  const listParams = new URLSearchParams(location.search)
  listParams.delete("employee_id")
  const listSearch = listParams.toString()
  // Mở chi tiết không tải lại danh sách hoặc làm mất nút nhận lại focus.
  const query = useMemo(() => parsePersonnelLocation(listSearch)?.query, [listSearch])
  const validLocation = parsed !== undefined
  const employeeId = parsed?.employeeId
  useEffect(() => resource.connect(), [resource])
  useEffect(() => {
    void resource.loadPickers()
  }, [resource])
  useEffect(() => {
    if (validLocation && query) {
      setFilter(query)
      setFilterError("")
      void resource.load(query)
    } else resource.clear()
  }, [resource, query, validLocation])
  useEffect(() => {
    if (employeeId !== undefined) void resource.loadDetail(employeeId)
    else resource.closeDetail()
  }, [resource, employeeId])
  useEffect(() => {
    if (!query || !validLocation) return
    const reload = () => {
      void resource.load(query)
      if (employeeId !== undefined) {
        const skillPage = resource.getSnapshot().detail?.skills.page ?? 1
        void resource.loadDetail(employeeId, skillPage)
      }
    }
    window.addEventListener("focus", reload)
    window.addEventListener("pageshow", reload)
    return () => {
      window.removeEventListener("focus", reload)
      window.removeEventListener("pageshow", reload)
    }
  }, [resource, query, employeeId, validLocation])
  if (!parsed)
    return (
      <section>
        <h1 className="text-2xl font-semibold">Đường dẫn tra cứu chưa hợp lệ</h1>
        <Link className="mt-4 inline-block underline" to="/personnel">
          Về tra cứu nhân sự
        </Link>
      </section>
    )
  function change(patch: Partial<PersonnelQuery>) {
    setFilter({ ...filter, ...patch })
    setFilterError("")
  }
  function submit(event: FormEvent) {
    event.preventDefault()
    const next = { ...filter, page: 1 }
    if (!personnelQueryValid(next)) {
      setFilterError(
        "Mức và số năm tối thiểu cần chọn kỹ năng. Số năm từ 0 đến 60, tối đa một chữ số thập phân; từ khóa tối đa 100 ký tự.",
      )
      return
    }
    void navigate(personnelHref(next))
  }
  function close() {
    resource.closeDetail()
    void navigate(personnelHref(parsed!.query))
  }
  const page = state.page,
    detail = state.detail
  let listContent
  if (state.phase === "loading") listContent = <p role="status">Đang tải nhân sự…</p>
  else if (state.phase === "error") listContent = <p role="alert">{state.message}</p>
  else if (page && page.items.length === 0)
    listContent = <p role="status">Không tìm thấy nhân sự phù hợp với bộ lọc.</p>
  else if (page)
    listContent = (
      <div className="overflow-x-auto rounded-xl border border-border bg-white">
        <table className="w-full min-w-[720px] text-left text-sm">
          <thead className="table-heading">
            <tr>
              <th className="px-5 py-3" scope="col">
                Nhân sự
              </th>
              <th className="px-5 py-3" scope="col">
                Công tác
              </th>
              <th className="px-5 py-3" scope="col">
                Tải hiện tại
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {page.items.map(({ person, load }) => (
              <tr key={person.employee_id}>
                <td className="px-5 py-4">
                  <button
                    className="text-left font-medium text-primary hover:underline"
                    onClick={(event) => {
                      focusReturn.current = event.currentTarget
                      void navigate(personnelHref(parsed.query, person.employee_id))
                    }}
                  >
                    {person.fullname}
                  </button>
                  <p className="mt-1 text-xs text-muted-foreground">{person.employee_code}</p>
                </td>
                <td className="px-5 py-4">
                  <p>{missing(person.position)}</p>
                  <p className="mt-1 text-xs text-muted-foreground">
                    {missing(person.department)} · {missing(person.job_level)}
                  </p>
                </td>
                <td className="px-5 py-4">
                  <LoadSummary load={load} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    )
  return (
    <section className="space-y-6">
      <header>
        <p className="eyebrow">KHÔNG GIAN LÀM VIỆC</p>
        <h1 ref={heading} tabIndex={-1} className="mt-2 text-2xl font-semibold outline-none">
          Tra cứu nhân sự
        </h1>
        <p className="mt-2 max-w-3xl text-sm text-muted-foreground">
          Tra cứu chuyên môn và tải công việc để hỗ trợ điều phối dự án. Thông tin này không gồm hồ
          sơ hành chính.
        </p>
      </header>
      {!state.denied && (
        <form
          className="grid gap-4 rounded-xl border border-border bg-white p-5 sm:grid-cols-2 lg:grid-cols-3"
          onSubmit={submit}
        >
          <label className="space-y-2 text-sm font-medium">
            Tìm nhân sự
            <input
              className="field w-full"
              value={filter.q}
              onChange={(event) => change({ q: event.target.value })}
              placeholder="Mã, tên hoặc vị trí"
            />
          </label>
          <label className="space-y-2 text-sm font-medium">
            Phòng ban
            <select
              className="field w-full"
              disabled={state.pickerPhase !== "ready"}
              value={filter.departmentId ?? ""}
              onChange={(event) => {
                let departmentId: number | undefined
                if (event.target.value) departmentId = Number(event.target.value)
                change({ departmentId })
              }}
            >
              <option value="">Tất cả phòng ban</option>
              {state.pickers?.departments.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </label>
          <label className="space-y-2 text-sm font-medium">
            Vị trí
            <select
              className="field w-full"
              disabled={state.pickerPhase !== "ready"}
              value={filter.positionId ?? ""}
              onChange={(event) => {
                let positionId: number | undefined
                if (event.target.value) positionId = Number(event.target.value)
                change({ positionId })
              }}
            >
              <option value="">Tất cả vị trí</option>
              {state.pickers?.positions.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </label>
          <label className="space-y-2 text-sm font-medium">
            Kỹ năng
            <select
              className="field w-full"
              disabled={state.pickerPhase !== "ready"}
              value={filter.skillId ?? ""}
              onChange={(event) => {
                let skillId: number | undefined
                if (event.target.value) skillId = Number(event.target.value)
                change({ skillId, minLevel: undefined, minYears: undefined })
              }}
            >
              <option value="">Tất cả kỹ năng</option>
              {state.pickers?.skills.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </label>
          <label className="space-y-2 text-sm font-medium">
            Mức tối thiểu
            <select
              className="field w-full"
              disabled={!filter.skillId}
              value={filter.minLevel ?? ""}
              onChange={(event) => {
                let minLevel: PersonnelLevel | undefined
                if (event.target.value) minLevel = event.target.value as PersonnelLevel
                change({ minLevel })
              }}
            >
              <option value="">Không giới hạn mức</option>
              {personnelLevels.map((level) => (
                <option key={level} value={level}>
                  {personnelLevelLabels[level]}
                </option>
              ))}
            </select>
          </label>
          <label className="space-y-2 text-sm font-medium">
            Số năm tối thiểu
            <input
              className="field w-full"
              inputMode="decimal"
              disabled={!filter.skillId}
              value={filter.minYears ?? ""}
              onChange={(event) => {
                let minYears: string | undefined
                if (event.target.value !== "") minYears = event.target.value
                change({ minYears })
              }}
              placeholder="0–60, tối đa một số lẻ"
            />
          </label>
          <div className="flex flex-wrap gap-2 sm:col-span-2 lg:col-span-3">
            <Button type="submit">Tìm kiếm</Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                void navigate("/personnel")
              }}
            >
              Xóa bộ lọc
            </Button>
          </div>
          {filterError && (
            <p role="alert" className="text-sm text-destructive sm:col-span-2 lg:col-span-3">
              {filterError}
            </p>
          )}
          {state.pickerPhase === "loading" && (
            <p role="status" className="text-sm">
              Đang tải lựa chọn bộ lọc…
            </p>
          )}
          {state.pickerPhase === "error" && (
            <div className="text-sm sm:col-span-2 lg:col-span-3">
              <p role="alert">{state.pickerMessage}</p>
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  void resource.loadPickers()
                }}
              >
                Tải lại lựa chọn
              </Button>
            </div>
          )}
        </form>
      )}
      {listContent}
      {page && state.phase === "ready" && (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-sm tabular-nums">
            Trang {page.page} · {page.total} nhân sự
          </p>
          <div className="flex gap-2">
            <Button
              variant="outline"
              disabled={page.page <= 1}
              onClick={() => {
                void navigate(personnelHref({ ...parsed.query, page: page.page - 1 }))
              }}
            >
              Trang trước
            </Button>
            <Button
              variant="outline"
              disabled={page.page * page.page_size >= page.total}
              onClick={() => {
                void navigate(personnelHref({ ...parsed.query, page: page.page + 1 }))
              }}
            >
              Trang sau
            </Button>
          </div>
        </div>
      )}
      <Button
        variant="outline"
        onClick={() => {
          void resource.load(parsed.query)
          void resource.loadPickers()
          if (employeeId !== undefined) void resource.loadDetail(employeeId)
        }}
      >
        Tải lại dữ liệu
      </Button>
      <p className="max-w-3xl text-xs leading-5 text-muted-foreground">
        Tải là tổng giờ ước lượng của công việc chưa kết thúc, không phải giờ rảnh hoặc giờ còn lại.
        Số giờ đã làm không được trừ khỏi tổng này.
      </p>
      <Dialog
        side
        open={employeeId !== undefined && !state.denied}
        onOpenChange={(open) => {
          if (!open) close()
        }}
        title={detail?.person.fullname ?? "Thông tin nghề nghiệp"}
        description="Thông tin công tác, kỹ năng chính thức và tải tổng hợp trong phạm vi được phép xem."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (focusReturn.current?.isConnected) focusReturn.current.focus()
          else heading.current?.focus()
        }}
      >
        {state.detailPhase === "loading" && <p role="status">Đang tải thông tin nghề nghiệp…</p>}
        {state.detailPhase === "error" && (
          <div>
            <p role="alert">{state.detailMessage}</p>
            <Button
              variant="outline"
              onClick={() => {
                if (employeeId !== undefined) void resource.loadDetail(employeeId)
              }}
            >
              Tải lại chi tiết
            </Button>
          </div>
        )}
        {detail && (
          <div className="space-y-6">
            <section>
              <h2 className="section-title">Thông tin công tác</h2>
              <dl className="mt-3 space-y-2 text-sm">
                <div>
                  <dt className="text-muted-foreground">Mã nhân viên</dt>
                  <dd>{detail.person.employee_code}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">Phòng ban</dt>
                  <dd>{missing(detail.person.department)}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">Vị trí</dt>
                  <dd>{missing(detail.person.position)}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">Cấp bậc</dt>
                  <dd>{missing(detail.person.job_level)}</dd>
                </div>
              </dl>
            </section>
            <section>
              <h2 className="section-title">Kỹ năng chính thức</h2>
              <p className="mt-2 text-xs text-muted-foreground">
                Bốn mức: Cơ bản, Trung cấp, Nâng cao và Chuyên gia. Số năm không tự quyết định mức
                kỹ năng.
              </p>
              {detail.skills.items.length === 0 && (
                <p className="mt-3 text-sm">Không có kỹ năng trên trang này.</p>
              )}
              <dl className="mt-3 divide-y divide-border">
                {detail.skills.items.map((skill) => (
                  <div key={skill.skill_id} className="flex justify-between gap-3 py-3 text-sm">
                    <dt>{skill.skill_name}</dt>
                    <dd className="text-right">
                      {personnelLevelLabels[skill.level]}
                      <p className="mt-1 text-xs text-muted-foreground">
                        {skill.years_experience === null && "Chưa cung cấp số năm"}
                        {skill.years_experience !== null && `${skill.years_experience} năm`}
                      </p>
                    </dd>
                  </div>
                ))}
              </dl>
              <div className="mt-3 flex flex-wrap items-center gap-2">
                <p className="mr-auto text-xs">
                  Trang {detail.skills.page} · {detail.skills.total} kỹ năng
                </p>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={detail.skills.page <= 1}
                  onClick={() => {
                    void resource.loadDetail(detail.person.employee_id, detail.skills.page - 1)
                  }}
                >
                  Kỹ năng trước
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={detail.skills.page * detail.skills.page_size >= detail.skills.total}
                  onClick={() => {
                    void resource.loadDetail(detail.person.employee_id, detail.skills.page + 1)
                  }}
                >
                  Kỹ năng sau
                </Button>
              </div>
            </section>
            <section>
              <h2 className="section-title mb-3">Tải công việc hiện tại</h2>
              <LoadSummary load={detail.load} />
            </section>
            <section>
              <h2 className="section-title">Kết quả thực hiện và CV</h2>
              <p className="mt-2 text-sm text-muted-foreground">
                Chưa hỗ trợ tra cứu kết quả thực hiện và CV.
              </p>
            </section>
          </div>
        )}
      </Dialog>
    </section>
  )
}

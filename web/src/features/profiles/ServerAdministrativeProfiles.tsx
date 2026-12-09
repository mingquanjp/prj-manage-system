import { useEffect, useState, useSyncExternalStore } from "react"
import { Link, useLocation, useNavigate } from "react-router"
import {
  ArrowLeftIcon,
  ReloadIcon,
  MagnifyingGlassIcon,
  Pencil1Icon,
  PersonIcon,
} from "@radix-ui/react-icons"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import type { AuthSession } from "../session/auth-session"
import { parseAdministrativeLocation } from "../session/server-navigation"
import { createAdministrativeProfileApi } from "./administrative-profile-api"
import { createAdministrativeProfileResource } from "./administrative-profile-resource"
import { AdministrativeProfileForm } from "./AdministrativeProfileForm"
import { ProfileFields } from "./ProfileFields"
const root = "/personnel/employees"
const statuses = { ACTIVE: "Đang làm việc", INACTIVE: "Ngừng hoạt động", RESIGNED: "Đã nghỉ việc" }
export function ServerAdministrativeProfiles({
  session,
  busy,
}: {
  session: AuthSession
  busy: boolean
}) {
  const location = useLocation(),
    navigate = useNavigate()
  const parsed = parseAdministrativeLocation(location.pathname, location.search)
  const [resource] = useState(() =>
    createAdministrativeProfileResource(createAdministrativeProfileApi(), session),
  )
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [editing, setEditing] = useState(false)
  const [dirty, setDirty] = useState(false)
  const [discard, setDiscard] = useState(false)
  const [search, setSearch] = useState(parsed?.query.q ?? "")
  const route = `${location.pathname}${location.search}`
  useEffect(() => {
    const value = parseAdministrativeLocation(location.pathname, location.search)
    document.getElementById("personnel-heading")?.focus()
    if (value) void resource.load(value.id ?? value.query)
    return resource.clear
  }, [resource, location.pathname, location.search])
  const locked = busy || state.saving
  const reload = () => {
    if (locked || !parsed) return
    setEditing(false)
    document.getElementById("personnel-heading")?.focus()
    void resource.load(parsed.id ?? parsed.query)
  }
  const pageUrl = (page: number, q = parsed?.query.q ?? "") =>
    `${root}?${new URLSearchParams({ q, page: String(page), page_size: String(parsed?.query.pageSize ?? 20) })}`
  if (!parsed)
    return (
      <section>
        <h1 className="w-fit text-2xl font-semibold">Đường dẫn hồ sơ chưa hợp lệ</h1>
        <Link className="underline" to={root}>
          Về danh sách hồ sơ
        </Link>
      </section>
    )
  const detail = state.detail
  let heading = "Hồ sơ nhân sự"
  if (parsed.id) heading = "Chi tiết hồ sơ nhân sự"
  return (
    <section className="personnel-page space-y-6">
      <p className="text-sm text-muted-foreground">
        Quản lý nhân sự{" "}
        <span aria-hidden="true" className="mx-2">
          /
        </span>{" "}
        Hồ sơ nhân sự
      </p>
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 id="personnel-heading" tabIndex={-1} className="w-fit text-2xl font-semibold">
            {heading}
          </h1>
          <p className="mt-2 text-sm text-muted-foreground">
            Tra cứu và quản lý thông tin hồ sơ chính thức của nhân viên.
          </p>
        </div>
        <Button size="sm" variant="outline" disabled={locked || editing} onClick={reload}>
          <ReloadIcon aria-hidden="true" /> Tải lại dữ liệu
        </Button>
      </div>
      {parsed.id && (
        <Link className="personnel-back" to={root}>
          <ArrowLeftIcon aria-hidden="true" />
          Về danh sách hồ sơ
        </Link>
      )}
      {state.message && (
        <p role="alert" className="rounded-lg bg-accent p-3 text-sm">
          {state.message}
        </p>
      )}
      {state.mustReload && (
        <p className="text-sm">
          Đóng chỉnh sửa và tải lại để đối soát. Yêu cầu không được tự gửi lại.
        </p>
      )}
      {state.phase === "loading" && <p role="status">Đang tải hồ sơ từ máy chủ…</p>}
      {!parsed.id && (
        <form
          className="personnel-search"
          role="search"
          onSubmit={(e) => {
            e.preventDefault()
            navigate(pageUrl(1, search))
          }}
        >
          <label className="relative min-w-0 flex-1">
            <MagnifyingGlassIcon aria-hidden="true" className="personnel-search-icon" />
            <span className="sr-only">Tìm theo mã, họ tên hoặc email</span>
            <input
              className="field workspace-field w-full pl-10"
              placeholder="Tìm mã, họ tên hoặc email"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </label>
          <Button variant="outline" type="submit" disabled={locked || [...search].length > 100}>
            Tìm kiếm
          </Button>
        </form>
      )}
      {state.page && (
        <div className="personnel-results">
          <div className="personnel-results-heading">
            <h2 className="text-sm font-semibold">
              Danh sách nhân viên <span className="count ml-2">{state.page.total}</span>
            </h2>
            <span className="text-xs text-muted-foreground">
              {state.page.items.length} hồ sơ trên trang này
            </span>
          </div>
          <div
            className="overflow-x-auto"
            role="region"
            aria-label="Bảng hồ sơ nhân sự, cuộn ngang để xem đầy đủ"
            tabIndex={0}
          >
            <table className="personnel-table w-full min-w-[960px] text-left text-sm">
              <caption className="sr-only">Danh sách hồ sơ hành chính</caption>
              <thead className="table-heading">
                <tr>
                  {[
                    "Nhân viên",
                    "Email công ty",
                    "Phòng ban",
                    "Vị trí",
                    "Cấp bậc",
                    "Trạng thái",
                    "Chi tiết",
                  ].map((label) => (
                    <th scope="col" className="px-4 py-3" key={label}>
                      {label}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {state.page.items.map((item) => (
                  <tr className="border-t border-border" key={item.employee_id}>
                    <th scope="row" className="px-4 py-3 font-medium">
                      <div className="flex items-center gap-3">
                        <span className="personnel-avatar" aria-hidden="true">
                          <PersonIcon />
                        </span>
                        <span className="whitespace-nowrap">
                          {item.fullname}
                          <span className="mt-1 block font-mono text-xs font-normal text-muted-foreground">
                            {item.employee_code}
                          </span>
                        </span>
                      </div>
                    </th>
                    <td className="px-4 py-3 text-muted-foreground">{item.company_email}</td>
                    <td className="px-4 py-3">{item.department?.name ?? "Chưa cập nhật"}</td>
                    <td className="px-4 py-3">{item.position.name}</td>
                    <td className="px-4 py-3">{item.job_level?.name ?? "Chưa cập nhật"}</td>
                    <td className="px-4 py-3">
                      <span className="personnel-status" data-status={item.employment_status}>
                        {statuses[item.employment_status]}
                      </span>
                    </td>
                    <td className="px-4 py-3">
                      <Link
                        className="personnel-detail-link"
                        to={`${root}/${item.employee_id}`}
                        aria-label={`Xem hồ sơ ${item.fullname}`}
                      >
                        Xem hồ sơ
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {!state.page.items.length && (
            <div className="personnel-empty">
              <MagnifyingGlassIcon
                aria-hidden="true"
                className="mx-auto mb-3 size-6 text-muted-foreground"
              />
              <p className="font-medium">Không tìm thấy hồ sơ</p>
              <p className="mt-1 text-sm text-muted-foreground">
                Không có hồ sơ ở trang và từ khóa này. Hãy thử mã, họ tên hoặc email khác.
              </p>
            </div>
          )}
          <div className="personnel-pagination">
            <span>
              Trang {state.page.page} · Tổng {state.page.total} hồ sơ
            </span>
            <div className="flex gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={locked || parsed.query.page <= 1}
                onClick={() => navigate(pageUrl(parsed.query.page - 1))}
              >
                Trang trước
              </Button>
              <Button
                size="sm"
                variant="outline"
                disabled={
                  locked ||
                  parsed.query.page * parsed.query.pageSize >= state.page.total ||
                  parsed.query.page === 2147483647
                }
                onClick={() => navigate(pageUrl(parsed.query.page + 1))}
              >
                Trang sau
              </Button>
            </div>
          </div>
        </div>
      )}
      {detail && (
        <div className="personnel-profile">
          <div className="personnel-profile-heading">
            <div className="flex min-w-0 items-center gap-4">
              <span className="personnel-avatar personnel-avatar-large" aria-hidden="true">
                <PersonIcon className="size-6" />
              </span>
              <div className="min-w-0">
                <h2 className="text-xl font-semibold break-words">{detail.fullname}</h2>
                <div className="mt-2 flex flex-wrap items-center gap-3">
                  <span className="font-mono text-xs text-muted-foreground">
                    {detail.employee_code}
                  </span>
                  <span className="personnel-status" data-status={detail.employment_status}>
                    {statuses[detail.employment_status]}
                  </span>
                </div>
              </div>
            </div>
            <Button
              disabled={locked || state.mustReload || !state.catalogs}
              onClick={() => {
                setDirty(false)
                setEditing(true)
              }}
            >
              <Pencil1Icon aria-hidden="true" /> Chỉnh sửa hồ sơ
            </Button>
          </div>
          <div className="personnel-profile-sections">
            <section className="personnel-profile-section" aria-labelledby="personal-info-heading">
              <h3 id="personal-info-heading" className="mb-5 text-base font-semibold">
                Thông tin cá nhân
              </h3>
              <ProfileFields
                fields={[
                  ["Số điện thoại", detail.phone],
                  ["Địa chỉ", detail.address],
                ]}
              />
              {detail.address === null && (
                <p className="mt-5 rounded-md border border-border bg-background p-3 text-xs leading-5 text-muted-foreground">
                  Địa chỉ chưa cập nhật. HR có thể bổ sung khi có thông tin; không cản trở đăng nhập
                  hoặc sửa trường khác.
                </p>
              )}
            </section>
            <section className="personnel-profile-section" aria-labelledby="work-info-heading">
              <h3 id="work-info-heading" className="mb-5 text-base font-semibold">
                Thông tin công tác
              </h3>
              <ProfileFields
                fields={[
                  ["Email công ty", detail.company_email],
                  ["Phòng ban", detail.department?.name ?? null],
                  ["Vị trí", detail.position.name],
                  ["Cấp bậc", detail.job_level?.name ?? null],
                ]}
              />
            </section>
          </div>
          <p className="border-t border-border px-6 py-4 text-xs leading-5 text-muted-foreground">
            Thay đổi hành chính được lưu audit phía máy chủ. Chưa kết nối giao diện đọc lịch sử
            audit.
          </p>
        </div>
      )}
      <Dialog
        open={editing && !!detail}
        onOpenChange={(open) => {
          if (!locked) {
            if (!open && dirty) setDiscard(true)
            else setEditing(open)
          }
        }}
        wide
        title="Chỉnh sửa hồ sơ hành chính"
        description="Cập nhật trực tiếp dữ liệu chính thức; không tạo đề nghị nhân viên."
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          document.getElementById("personnel-heading")?.focus()
        }}
      >
        {detail && state.catalogs && (
          <div className="personnel-editor" onChange={() => setDirty(true)}>
            <AdministrativeProfileForm
              key={route}
              profile={detail}
              catalogs={state.catalogs}
              locked={locked || state.mustReload}
              fieldError={state.fieldError}
              onCancel={() => {
                if (dirty) setDiscard(true)
                else setEditing(false)
              }}
              onSave={async (patch) => {
                const saved = await resource.save(patch)
                if (saved) setEditing(false)
                return saved
              }}
            />
          </div>
        )}
        {state.message && (
          <p role="alert" className="mt-4 text-sm">
            {state.message}
          </p>
        )}
        {state.mustReload && (
          <Button
            type="button"
            variant="outline"
            className="mt-3"
            onClick={() => {
              setEditing(false)
              void resource.load(parsed.id ?? parsed.query)
            }}
          >
            Đóng và tải lại để đối soát
          </Button>
        )}
      </Dialog>
      <Dialog
        open={discard}
        onOpenChange={setDiscard}
        title="Bỏ thay đổi chưa lưu?"
        description="Bản nháp sẽ bị xóa; hồ sơ trên máy chủ giữ nguyên."
      >
        <div className="flex flex-wrap gap-3">
          <Button variant="outline" onClick={() => setDiscard(false)}>
            Tiếp tục chỉnh sửa
          </Button>
          <Button
            onClick={() => {
              setDiscard(false)
              setEditing(false)
              setDirty(false)
            }}
          >
            Bỏ thay đổi
          </Button>
        </div>
      </Dialog>
    </section>
  )
}

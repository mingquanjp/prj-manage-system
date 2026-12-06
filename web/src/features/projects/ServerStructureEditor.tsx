import { useEffect, useRef, useState } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { skillLevels } from "../skills/skill-requests-api"
import {
  taskFormErrors,
  taskPriorities,
  type StructureProject,
  type StructureQuery,
} from "./structure-api"
import type { StructureResource, StructureState } from "./structure-resource"

export function structureDraftDirty(state: StructureState) {
  const editor = state.editor
  if (!editor) return false
  if (editor.kind === "group")
    return (
      editor.name !== (editor.before?.group_name ?? "") ||
      editor.description !== (editor.before?.description ?? "")
    )
  return JSON.stringify(editor.draft) !== JSON.stringify(editor.initialDraft)
}
export function ServerStructureEditor({
  project,
  resource,
  state,
  busy,
  onReconcile,
  query,
  onCloseAutoFocus,
}: {
  project: StructureProject
  resource: StructureResource
  state: StructureState
  busy: boolean
  onReconcile: () => void
  query: StructureQuery
  onCloseAutoFocus: (event: Event) => void
}) {
  const editor = state.editor
  const [discard, setDiscard] = useState(false)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const formRef = useRef<HTMLFormElement>(null)
  const dirty = structureDraftDirty(state)
  useEffect(() => {
    function beforeUnload(event: BeforeUnloadEvent) {
      if (dirty) {
        event.preventDefault()
        event.returnValue = ""
      }
    }
    window.addEventListener("beforeunload", beforeUnload)
    return () => window.removeEventListener("beforeunload", beforeUnload)
  }, [dirty])
  if (!editor) return null
  const locked = busy || state.saving || state.mustReload || !project.permissions.edit_structure
  let title = "Tạo nhóm công việc"
  if (editor.kind === "group" && editor.before) title = "Sửa nhóm công việc"
  if (editor.kind === "task") {
    title = "Tạo công việc"
    if (editor.before) title = "Sửa đặc tả công việc"
  }
  function close() {
    if (state.saving) return
    if (dirty && !state.mustReload) setDiscard(true)
    else resource.closeEditor()
  }
  function invalidFields(next: Record<string, string>) {
    setErrors(next)
    const field = Object.keys(next)[0]
    if (field) formRef.current?.querySelector<HTMLElement>(`[name="${field}"]`)?.focus()
  }
  let taskErrors: Record<string, string> = {}
  if (editor.kind === "task") taskErrors = taskFormErrors(editor.draft, project, !!editor.before)
  return (
    <>
      <Dialog
        open
        onOpenChange={(open) => {
          if (!open) close()
        }}
        title={title}
        onCloseAutoFocus={onCloseAutoFocus}
        description="Lưu dữ liệu hành chính và yêu cầu kỹ năng trước phân công. Hủy biểu mẫu không lưu thay đổi."
        wide
      >
        <form
          ref={formRef}
          className="space-y-5"
          onSubmit={(event) => {
            event.preventDefault()
            if (locked) return
            const next: Record<string, string> = { ...taskErrors }
            if (editor.kind === "group") {
              const name = editor.name.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, "")
              if (
                !name ||
                [...name].length > 150 ||
                name.includes("\0") ||
                /[\uD800-\uDFFF]/u.test(name)
              )
                next.group_name = "Tên nhóm cần từ 1 đến 150 ký tự."
              const description = editor.description.replace(
                /^\p{White_Space}+|\p{White_Space}+$/gu,
                "",
              )
              if (
                [...description].length > 5000 ||
                description.includes("\0") ||
                /[\uD800-\uDFFF]/u.test(description)
              )
                next.group_description = "Mô tả tối đa 5000 ký tự hợp lệ."
            }
            invalidFields(next)
            if (!Object.keys(next).length) void resource.save(query)
          }}
        >
          {editor.kind === "group" && (
            <fieldset disabled={locked} className="space-y-4">
              <label className="block">
                <span className="field-label">Tên nhóm *</span>
                <input
                  name="group_name"
                  className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                  value={editor.name}
                  onChange={(event) => resource.editGroup(event.target.value, editor.description)}
                  aria-invalid={!!errors.group_name}
                />
                {errors.group_name && (
                  <p className="mt-1 text-sm text-destructive">{errors.group_name}</p>
                )}
              </label>
              <label className="block">
                <span className="field-label">Mô tả nhóm</span>
                <textarea
                  name="group_description"
                  rows={4}
                  className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                  value={editor.description}
                  onChange={(event) => resource.editGroup(editor.name, event.target.value)}
                  aria-invalid={!!errors.group_description}
                />
                <span className="mt-1 block text-xs text-muted-foreground">
                  Tối đa 5000 ký tự; để trống nếu chưa có mô tả.
                </span>
                {errors.group_description && (
                  <p className="mt-1 text-sm text-destructive">{errors.group_description}</p>
                )}
              </label>
            </fieldset>
          )}
          {editor.kind === "task" && (
            <fieldset disabled={locked} className="space-y-5">
              <div className="grid gap-4 sm:grid-cols-2">
                <label className="block">
                  <span className="field-label">Nhóm công việc *</span>
                  <select
                    name="task_group_id"
                    className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                    value={editor.draft.task_group_id || ""}
                    onChange={(event) =>
                      resource.editTask({ task_group_id: Number(event.target.value) })
                    }
                  >
                    <option value="">Chọn nhóm công việc</option>
                    {state.groups?.map((group) => (
                      <option key={group.task_group_id} value={group.task_group_id}>
                        {group.group_name}
                      </option>
                    ))}
                  </select>
                  {errors.task_group_id && (
                    <p className="mt-1 text-sm text-destructive">{errors.task_group_id}</p>
                  )}
                </label>
                <label className="block">
                  <span className="field-label">Mức ưu tiên *</span>
                  <select
                    name="priority"
                    className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                    value={editor.draft.priority}
                    onChange={(event) => resource.editTask({ priority: event.target.value })}
                  >
                    {Object.entries(taskPriorities).map(([value, label]) => (
                      <option key={value} value={value}>
                        {label}
                      </option>
                    ))}
                  </select>
                </label>
                <label className="block">
                  <span className="field-label">Mã công việc *</span>
                  <input
                    name="task_code"
                    className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                    value={editor.draft.task_code}
                    onChange={(event) => resource.editTask({ task_code: event.target.value })}
                  />
                  <span className="mt-1 block text-xs text-muted-foreground">
                    1–30 ký tự, duy nhất trong dự án.
                  </span>
                  {errors.task_code && (
                    <p className="mt-1 text-sm text-destructive">{errors.task_code}</p>
                  )}
                </label>
                <label className="block">
                  <span className="field-label">Tên công việc *</span>
                  <input
                    name="task_name"
                    className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                    value={editor.draft.task_name}
                    onChange={(event) => resource.editTask({ task_name: event.target.value })}
                  />
                  <span className="mt-1 block text-xs text-muted-foreground">1–150 ký tự.</span>
                  {errors.task_name && (
                    <p className="mt-1 text-sm text-destructive">{errors.task_name}</p>
                  )}
                </label>
              </div>
              <label className="block">
                <span className="field-label">Nội dung và đầu ra *</span>
                <textarea
                  name="description"
                  rows={4}
                  className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                  value={editor.draft.description}
                  onChange={(event) => resource.editTask({ description: event.target.value })}
                />
                <span className="mt-1 block text-xs text-muted-foreground">
                  Nêu việc cần làm và sản phẩm cần bàn giao, tối đa 2000 ký tự.
                </span>
                {errors.description && (
                  <p className="mt-1 text-sm text-destructive">{errors.description}</p>
                )}
              </label>
              <label className="block">
                <span className="field-label">Tiêu chí nghiệm thu *</span>
                <textarea
                  name="acceptance_criteria"
                  rows={4}
                  className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                  value={editor.draft.acceptance_criteria}
                  onChange={(event) =>
                    resource.editTask({ acceptance_criteria: event.target.value })
                  }
                />
                <span className="mt-1 block text-xs text-muted-foreground">
                  Điều kiện để xác nhận đầu ra đạt yêu cầu, tối đa 2000 ký tự.
                </span>
                {errors.acceptance_criteria && (
                  <p className="mt-1 text-sm text-destructive">{errors.acceptance_criteria}</p>
                )}
              </label>
              <label className="block sm:max-w-xs">
                <span className="field-label">Giờ ước lượng *</span>
                <input
                  name="estimate_hours"
                  inputMode="decimal"
                  className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                  value={editor.draft.estimate_hours}
                  onChange={(event) => resource.editTask({ estimate_hours: event.target.value })}
                />
                <span className="mt-1 block text-xs text-muted-foreground">
                  Số giờ dương, tối đa hai chữ số thập phân. Ví dụ: 8 hoặc 8.5.
                </span>
                {errors.estimate_hours && (
                  <p className="mt-1 text-sm text-destructive">{errors.estimate_hours}</p>
                )}
              </label>
              <div className="grid gap-4 sm:grid-cols-2">
                <label>
                  <span className="field-label">Ngày bắt đầu dự kiến</span>
                  <input
                    type="date"
                    name="dates"
                    className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                    readOnly={!!editor.before}
                    value={editor.draft.planned_start_date}
                    onChange={(event) =>
                      resource.editTask({ planned_start_date: event.target.value })
                    }
                  />
                </label>
                <label>
                  <span className="field-label">Ngày kết thúc dự kiến</span>
                  <input
                    type="date"
                    className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                    readOnly={!!editor.before}
                    value={editor.draft.planned_end_date}
                    onChange={(event) =>
                      resource.editTask({ planned_end_date: event.target.value })
                    }
                  />
                </label>
              </div>
              {!editor.before && (
                <p className="text-xs text-muted-foreground">
                  Có thể để trống cả hai ngày; nếu chọn, cần đủ cặp trong kế hoạch dự án.
                </p>
              )}
              {editor.before && (
                <p className="text-xs text-muted-foreground">
                  Ngày kế hoạch chỉ đọc trong lần sửa đặc tả này.
                </p>
              )}
              {errors.dates && <p className="text-sm text-destructive">{errors.dates}</p>}
              <section
                className="space-y-3 rounded-lg border border-border p-4"
                aria-label="Yêu cầu kỹ năng"
              >
                <h3 className="section-title">Yêu cầu kỹ năng *</h3>
                <p className="text-xs leading-5 text-muted-foreground">
                  Chọn 1–50 kỹ năng khác nhau. Trọng số 1–5 thể hiện mức quan trọng của từng kỹ
                  năng; không phải điểm ứng viên và không cần tổng bằng 100.
                </p>
                <label className="block">
                  <span className="field-label">Thêm kỹ năng</span>
                  <select
                    name="requirements"
                    className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-2 w-full"
                    value=""
                    disabled={locked || editor.draft.requirements.length >= 50}
                    onChange={(event) => {
                      const id = Number(event.target.value)
                      if (id)
                        resource.editTask({
                          requirements: [
                            ...editor.draft.requirements,
                            {
                              skill_id: id,
                              required_level: "BASIC",
                              weight: 3,
                              is_mandatory: false,
                            },
                          ],
                        })
                    }}
                  >
                    <option value="">Chọn kỹ năng để thêm</option>
                    {state.skills
                      ?.filter(
                        (skill) =>
                          !editor.draft.requirements.some((row) => row.skill_id === skill.id),
                      )
                      .map((skill) => (
                        <option key={skill.id} value={skill.id}>
                          {skill.category.name} · {skill.name}
                        </option>
                      ))}
                  </select>
                </label>
                {!state.skills?.length && (
                  <p className="text-sm text-muted-foreground">
                    Chưa có kỹ năng để chọn. Giám đốc cần bổ sung danh mục kỹ năng.
                  </p>
                )}
                {editor.draft.requirements.map((row, index) => {
                  const skill = state.skills?.find((skill) => skill.id === row.skill_id)
                  const old = editor.before?.requirements.find(
                    (item) => item.skill_id === row.skill_id,
                  )
                  let name = skill?.name ?? old?.skill_name ?? `Kỹ năng ${row.skill_id}`
                  if (!skill) name += " (không còn trong danh mục)"
                  function update(patch: Partial<typeof row>) {
                    if (editor?.kind !== "task") return
                    resource.editTask({
                      requirements: editor.draft.requirements.map((item, i) => {
                        if (i === index) return { ...item, ...patch }
                        return item
                      }),
                    })
                  }
                  return (
                    <div key={row.skill_id} className="space-y-3 border-t border-border pt-3">
                      <div className="flex items-center justify-between gap-3">
                        <strong className="text-sm font-medium">{name}</strong>
                        <Button
                          type="button"
                          size="sm"
                          variant="ghost"
                          aria-label={`Bỏ kỹ năng ${name}`}
                          onClick={() =>
                            resource.editTask({
                              requirements: editor.draft.requirements.filter(
                                (item) => item.skill_id !== row.skill_id,
                              ),
                            })
                          }
                        >
                          Bỏ
                        </Button>
                      </div>
                      <div className="grid gap-3 sm:grid-cols-3">
                        <label className="block text-xs">
                          Mức yêu cầu
                          <select
                            aria-label={`Mức yêu cầu ${name}`}
                            className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-1 w-full"
                            value={row.required_level}
                            onChange={(event) =>
                              update({
                                required_level: event.target.value as typeof row.required_level,
                              })
                            }
                          >
                            {Object.entries(skillLevels).map(([value, label]) => (
                              <option key={value} value={value}>
                                {label}
                              </option>
                            ))}
                          </select>
                        </label>
                        <label className="block text-xs">
                          Trọng số
                          <select
                            aria-label={`Trọng số ${name}`}
                            className="rounded-lg border border-border bg-white px-3 py-2 text-sm mt-1 w-full"
                            value={row.weight}
                            onChange={(event) => update({ weight: Number(event.target.value) })}
                          >
                            {[1, 2, 3, 4, 5].map((value) => (
                              <option key={value} value={value}>
                                {value}
                              </option>
                            ))}
                          </select>
                        </label>
                        <label className="flex items-center gap-2 text-sm">
                          <input
                            type="checkbox"
                            checked={row.is_mandatory}
                            onChange={(event) => update({ is_mandatory: event.target.checked })}
                          />
                          Bắt buộc
                        </label>
                      </div>
                    </div>
                  )
                })}
                {errors.requirements && (
                  <p className="text-sm text-destructive">{errors.requirements}</p>
                )}
              </section>
            </fieldset>
          )}
          {state.editorMessage && (
            <p role="status" className="rounded-lg bg-accent p-3 text-sm leading-6">
              {state.editorMessage}
            </p>
          )}
          <div className="flex flex-wrap justify-end gap-2">
            <Button type="button" variant="outline" disabled={state.saving} onClick={close}>
              Đóng
            </Button>
            {state.mustReload && (
              <Button type="button" disabled={state.saving} onClick={onReconcile}>
                Bỏ nháp và tải lại đối soát
              </Button>
            )}
            {!state.mustReload && (
              <Button type="submit" disabled={locked}>
                {state.saving && "Đang lưu…"}
                {!state.saving && "Lưu thay đổi"}
              </Button>
            )}
          </div>
        </form>
      </Dialog>
      <Dialog
        open={discard}
        onOpenChange={setDiscard}
        title="Bỏ thay đổi chưa lưu?"
        description="Nội dung đang nhập sẽ bị bỏ. Không có yêu cầu lưu nào được gửi."
        alert
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setDiscard(false)}>
            Tiếp tục sửa
          </Button>
          <Button
            onClick={() => {
              setDiscard(false)
              resource.closeEditor()
            }}
          >
            Bỏ nháp
          </Button>
        </div>
      </Dialog>
    </>
  )
}

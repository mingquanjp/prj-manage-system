import { useEffect, useRef, useState } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { projectPriorities, projectPriorityLabels } from "./project-api"
import type { ProjectListResource } from "./project-resource"

const control = "project-form-control mt-2 w-full"
export function ServerProjectCreateDialog({
  resource,
  busy,
  onCreated,
  onReconcile,
  onCloseAutoFocus,
}: {
  resource: ProjectListResource
  busy: boolean
  onCreated: (id: number) => void
  onReconcile: () => void
  onCloseAutoFocus: (event: Event) => void
}) {
  const state = resource.getSnapshot(),
    draft = state.editor
  const [discard, setDiscard] = useState(false)
  const form = useRef<HTMLFormElement>(null)
  useEffect(() => {
    if (Object.keys(state.errors).length)
      form.current?.querySelector<HTMLElement>("[aria-invalid=true]")?.focus()
  }, [state.errors])
  if (!draft) return null
  const locked = busy || state.saving || state.mustReload
  function close() {
    if (state.saving) return
    if (
      draft &&
      (draft.project_code ||
        draft.project_name ||
        draft.pm_employee_id ||
        draft.start_date ||
        draft.planned_end_date ||
        draft.description ||
        draft.note ||
        draft.priority !== "MEDIUM")
    ) {
      setDiscard(true)
      return
    }
    resource.closeCreate()
  }
  return (
    <>
      <Dialog
        open
        wide
        title="Tạo dự án"
        description="Chọn quản lý dự án và thời gian dự kiến. Người phụ trách chuyên môn được PM chỉ định sau khi tạo."
        onOpenChange={(open) => {
          if (!open) close()
        }}
        onCloseAutoFocus={onCloseAutoFocus}
      >
        <form
          ref={form}
          className="project-create-form space-y-5"
          noValidate
          onSubmit={(event) => {
            event.preventDefault()
            void resource.save().then((result) => {
              if (result) onCreated(result.project_id)
            })
          }}
        >
          <section className="project-editor-section" aria-labelledby="project-create-info-heading">
            <h3 id="project-create-info-heading" className="project-editor-section-title">
              Thông tin dự án
            </h3>
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="field-label" htmlFor="project-code">
                  Mã dự án *
                </label>
                <input
                  id="project-code"
                  autoFocus
                  className={control}
                  value={draft.project_code}
                  disabled={locked}
                  aria-invalid={!!state.errors.project_code}
                  aria-describedby="project-code-error"
                  onChange={(event) => resource.editDraft({ project_code: event.target.value })}
                />
                <p id="project-code-error" className="mt-1 text-xs text-destructive">
                  {state.errors.project_code}
                </p>
              </div>
              <div>
                <label className="field-label" htmlFor="project-name">
                  Tên dự án *
                </label>
                <input
                  id="project-name"
                  className={control}
                  value={draft.project_name}
                  disabled={locked}
                  aria-invalid={!!state.errors.project_name}
                  aria-describedby="project-name-error"
                  onChange={(event) => resource.editDraft({ project_name: event.target.value })}
                />
                <p id="project-name-error" className="mt-1 text-xs text-destructive">
                  {state.errors.project_name}
                </p>
              </div>
            </div>
            <div>
              <label className="field-label" htmlFor="project-pm">
                Quản lý dự án (PM) *
              </label>
              <select
                id="project-pm"
                className={control}
                value={draft.pm_employee_id}
                disabled={locked || state.candidatePhase !== "ready"}
                aria-invalid={!!state.errors.pm_employee_id}
                aria-describedby="project-pm-error"
                onChange={(event) => resource.editDraft({ pm_employee_id: event.target.value })}
              >
                <option value="">Chọn quản lý dự án</option>
                {state.candidates.map((candidate) => (
                  <option key={candidate.employee_id} value={candidate.employee_id}>
                    {candidate.employee_code} · {candidate.fullname} {candidate.position_name}
                  </option>
                ))}
              </select>
              {state.candidatePhase === "loading" && (
                <p className="mt-1 text-xs text-muted-foreground">Đang tải ứng viên…</p>
              )}
              {state.candidatePhase === "ready" && state.candidates.length === 0 && (
                <p className="mt-1 text-xs text-muted-foreground">Chưa có ứng viên đủ điều kiện.</p>
              )}
              <p id="project-pm-error" className="mt-1 text-xs text-destructive">
                {state.errors.pm_employee_id}
              </p>
            </div>
          </section>
          <section className="project-editor-section" aria-labelledby="project-create-plan-heading">
            <h3 id="project-create-plan-heading" className="project-editor-section-title">
              Thời gian và mức ưu tiên
            </h3>
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="field-label" htmlFor="project-start">
                  Ngày bắt đầu *
                </label>
                <input
                  id="project-start"
                  type="date"
                  className={control}
                  value={draft.start_date}
                  disabled={locked}
                  aria-invalid={!!state.errors.start_date}
                  aria-describedby="project-start-error"
                  onChange={(event) => resource.editDraft({ start_date: event.target.value })}
                />
                <p id="project-start-error" className="mt-1 text-xs text-destructive">
                  {state.errors.start_date}
                </p>
              </div>
              <div>
                <label className="field-label" htmlFor="project-end">
                  Ngày kết thúc dự kiến *
                </label>
                <input
                  id="project-end"
                  type="date"
                  className={control}
                  value={draft.planned_end_date}
                  disabled={locked}
                  aria-invalid={!!state.errors.planned_end_date}
                  aria-describedby="project-end-error"
                  onChange={(event) => resource.editDraft({ planned_end_date: event.target.value })}
                />
                <p id="project-end-error" className="mt-1 text-xs text-destructive">
                  {state.errors.planned_end_date}
                </p>
              </div>
            </div>
            <div>
              <label className="field-label" htmlFor="project-priority">
                Mức ưu tiên *
              </label>
              <select
                id="project-priority"
                className={control}
                value={draft.priority}
                disabled={locked}
                onChange={(event) =>
                  resource.editDraft({ priority: event.target.value as typeof draft.priority })
                }
              >
                {projectPriorities.map((priority) => (
                  <option key={priority} value={priority}>
                    {projectPriorityLabels[priority]}
                  </option>
                ))}
              </select>
            </div>
          </section>
          <section
            className="project-editor-section"
            aria-labelledby="project-create-description-heading"
          >
            <h3 id="project-create-description-heading" className="project-editor-section-title">
              Nội dung bổ sung
            </h3>
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="field-label" htmlFor="project-description">
                  Mô tả dự án
                </label>
                <textarea
                  id="project-description"
                  rows={3}
                  className={control}
                  value={draft.description}
                  disabled={locked}
                  aria-invalid={!!state.errors.description}
                  aria-describedby="project-description-error"
                  onChange={(event) => resource.editDraft({ description: event.target.value })}
                />
                <p id="project-description-error" className="mt-1 text-xs text-destructive">
                  {state.errors.description}
                </p>
              </div>
              <div>
                <label className="field-label" htmlFor="project-note">
                  Ghi chú
                </label>
                <textarea
                  id="project-note"
                  rows={2}
                  className={control}
                  value={draft.note}
                  disabled={locked}
                  aria-invalid={!!state.errors.note}
                  aria-describedby="project-note-error"
                  onChange={(event) => resource.editDraft({ note: event.target.value })}
                />
                <p id="project-note-error" className="mt-1 text-xs text-destructive">
                  {state.errors.note}
                </p>
              </div>
            </div>
          </section>
          {state.candidatePhase === "error" && (
            <Button
              type="button"
              variant="outline"
              disabled={locked}
              onClick={() => {
                void resource.reloadCandidates()
              }}
            >
              Tải lại ứng viên PM
            </Button>
          )}
          {state.editorMessage && (
            <p role="alert" className="text-sm text-destructive">
              {state.editorMessage}
            </p>
          )}
          <div className="project-form-actions flex flex-wrap justify-end gap-2">
            <Button type="button" variant="outline" disabled={state.saving} onClick={close}>
              Hủy
            </Button>
            <Button type="submit" disabled={locked || state.candidatePhase !== "ready"}>
              Tạo dự án
            </Button>
          </div>
          {state.mustReload && (
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                resource.closeCreate()
                onReconcile()
              }}
            >
              Đóng để đối soát danh sách
            </Button>
          )}
        </form>
      </Dialog>
      <Dialog
        open={discard}
        alert
        title="Bỏ nháp tạo dự án?"
        description="Các thông tin chưa lưu sẽ bị bỏ."
        onOpenChange={setDiscard}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          document.getElementById("project-code")?.focus()
        }}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setDiscard(false)}>
            Tiếp tục chỉnh sửa
          </Button>
          <Button
            onClick={() => {
              setDiscard(false)
              resource.closeCreate()
            }}
          >
            Bỏ nháp
          </Button>
        </div>
      </Dialog>
    </>
  )
}

import { useEffect, useRef, useState, useSyncExternalStore } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { projectPriorityLabels, projectStatusLabels } from "./project-api"
import type { ProjectDetailResource } from "./project-resource"

export function ServerProjectOverview({
  resource,
  busy,
  onDirtyChange,
}: {
  resource: ProjectDetailResource
  busy: boolean
  onDirtyChange?: (dirty: boolean) => void
}) {
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [discard, setDiscard] = useState(false)
  const returnFocus = useRef<HTMLElement | null>(null)
  const project = state.project,
    editor = state.editor
  let beforeLabel = "Chưa chỉ định",
    dirty = false
  if (project?.technical_lead)
    beforeLabel = `${project.technical_lead.employee_code} · ${project.technical_lead.fullname}`
  if (editor) {
    let before = ""
    if (editor.before !== null) before = String(editor.before)
    dirty = before !== editor.candidate
  }
  useEffect(() => {
    onDirtyChange?.(dirty)
    return () => onDirtyChange?.(false)
  }, [dirty, onDirtyChange])
  useEffect(() => {
    if (!dirty) return
    const leaving = (event: BeforeUnloadEvent) => {
      event.preventDefault()
      event.returnValue = ""
    }
    window.addEventListener("beforeunload", leaving)
    return () => window.removeEventListener("beforeunload", leaving)
  }, [dirty])
  function close() {
    if (state.saving) return
    if (dirty) {
      setDiscard(true)
      return
    }
    resource.closeAppointment()
  }
  if (!project) return null
  let progress = "Chưa có dữ liệu"
  if (project.progress.percent !== null)
    progress = `${project.progress.percent}% (${project.progress.done_or_closed}/${project.progress.total_effective} công việc)`
  const locked = busy || state.saving || state.mustReload || state.phase !== "ready"
  return (
    <section aria-label="Thông tin và trách nhiệm dự án" className="space-y-5">
      {state.message && (
        <p role="status" className="text-sm">
          {state.message}
        </p>
      )}
      {(state.phase === "error" || state.mustReload) && (
        <Button
          variant="outline"
          disabled={state.saving}
          onClick={() => {
            void resource.load()
          }}
        >
          Tải lại thông tin dự án
        </Button>
      )}
      <dl className="grid gap-5 rounded-lg border border-border bg-white p-5 text-sm sm:grid-cols-2">
        <div>
          <dt className="text-muted-foreground">Mã dự án</dt>
          <dd className="mt-1 font-medium">{project.project_code}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Trạng thái</dt>
          <dd className="mt-1">{projectStatusLabels[project.status]}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Quản lý dự án (PM)</dt>
          <dd className="mt-1">
            {project.pm.employee_code} · {project.pm.fullname}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Phụ trách chuyên môn (PTCM)</dt>
          <dd className="mt-1">{beforeLabel}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Thời gian dự kiến</dt>
          <dd className="mt-1 tabular-nums">
            {project.start_date} → {project.planned_end_date}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Ngày kế hoạch gốc</dt>
          <dd className="mt-1 tabular-nums">
            {project.original_start_date} → {project.original_end_date}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Mức ưu tiên</dt>
          <dd className="mt-1">{projectPriorityLabels[project.priority]}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">Tiến độ nghiệm thu</dt>
          <dd className="mt-1">{progress}</dd>
        </div>
      </dl>
      {project.description && (
        <div>
          <h2 className="section-title">Mô tả dự án</h2>
          <p className="mt-2 whitespace-pre-wrap break-words text-sm leading-6">
            {project.description}
          </p>
        </div>
      )}
      {project.note && (
        <div>
          <h2 className="section-title">Ghi chú</h2>
          <p className="mt-2 whitespace-pre-wrap break-words text-sm leading-6">{project.note}</p>
        </div>
      )}
      {project.permissions.appoint_technical_lead && (
        <Button
          variant="outline"
          disabled={locked}
          onClick={() => {
            returnFocus.current = document.activeElement as HTMLElement
            setDiscard(false)
            void resource.openAppointment()
          }}
        >
          Chỉ định / thay PTCM
        </Button>
      )}
      {!project.permissions.read_structure && (
        <p className="text-sm text-muted-foreground">
          Bạn được xem thông tin dự án. Cấu trúc công việc dành cho PM và PTCM hiện hành.
        </p>
      )}
      {state.mustReload && !editor && (
        <p role="alert" className="text-sm">
          Cần tải lại thông tin và đối soát người phụ trách trước khi tiếp tục.
        </p>
      )}
      {editor && (
        <Dialog
          open
          title="Chỉ định người phụ trách chuyên môn"
          description="Chọn người thiết lập nhóm và đặc tả công việc. PM có thể kiêm PTCM khi đủ điều kiện."
          onOpenChange={(open) => {
            if (!open) close()
          }}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            returnFocus.current?.focus()
          }}
        >
          <form
            className="space-y-4"
            onSubmit={(event) => {
              event.preventDefault()
              void resource.saveAppointment()
            }}
          >
            <p className="text-sm">Hiện tại: {beforeLabel}</p>
            <div>
              <label htmlFor="project-technical-lead" className="field-label">
                Người phụ trách chuyên môn *
              </label>
              <select
                id="project-technical-lead"
                autoFocus
                className="mt-2 w-full rounded-md border border-border bg-white px-3 py-2 text-sm"
                value={editor.candidate}
                disabled={locked || state.candidatePhase !== "ready"}
                onChange={(event) => resource.editAppointment(event.target.value)}
              >
                <option value="">Chọn PTCM</option>
                {editor.before !== null &&
                  !state.candidates.some(
                    (candidate) => candidate.employee_id === editor.before,
                  ) && (
                    <option value={editor.before} disabled>
                      Người hiện tại không có trong danh sách ứng viên
                    </option>
                  )}
                {state.candidates.map((candidate) => (
                  <option key={candidate.employee_id} value={candidate.employee_id}>
                    {candidate.employee_code} · {candidate.fullname} {candidate.position_name}
                  </option>
                ))}
              </select>
              {state.candidatePhase === "loading" && (
                <p className="mt-2 text-xs text-muted-foreground">Đang tải ứng viên…</p>
              )}
              {state.candidatePhase === "ready" && state.candidates.length === 0 && (
                <p className="mt-2 text-xs text-muted-foreground">Chưa có ứng viên đủ điều kiện.</p>
              )}
            </div>
            {state.candidatePhase === "error" && (
              <Button
                type="button"
                variant="outline"
                disabled={locked}
                onClick={() => {
                  void resource.reloadCandidates()
                }}
              >
                Tải lại ứng viên PTCM
              </Button>
            )}
            {(state.phase === "error" || state.mustReload) && (
              <p role="alert" className="text-sm text-destructive">
                {state.message}
              </p>
            )}
            {state.editorMessage && (
              <p role="alert" className="text-sm text-destructive">
                {state.editorMessage}
              </p>
            )}
            <div className="flex flex-wrap justify-end gap-2">
              <Button type="button" variant="outline" disabled={state.saving} onClick={close}>
                Hủy
              </Button>
              <Button type="submit" disabled={locked || state.candidatePhase !== "ready"}>
                Lưu PTCM
              </Button>
            </div>
            {(state.mustReload || state.phase === "error") && (
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  void resource.load()
                }}
              >
                Tải lại dự án để đối soát
              </Button>
            )}
          </form>
        </Dialog>
      )}
      <Dialog
        open={discard && !!editor}
        alert
        title="Bỏ thay đổi PTCM?"
        description="Lựa chọn chưa lưu sẽ bị bỏ."
        onOpenChange={setDiscard}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setDiscard(false)}>
            Tiếp tục chỉnh sửa
          </Button>
          <Button
            onClick={() => {
              setDiscard(false)
              resource.closeAppointment()
            }}
          >
            Bỏ nháp
          </Button>
        </div>
      </Dialog>
    </section>
  )
}

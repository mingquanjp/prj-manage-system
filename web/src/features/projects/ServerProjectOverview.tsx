import { useEffect, useRef, useState, useSyncExternalStore, type RefObject } from "react"
import { Button } from "@/components/ui/button"
import { FeedbackMessage, SuccessToast } from "@/components/feedback/FeedbackMessage"
import { Dialog } from "@/components/ui/dialog"
import { PersonIcon, Pencil1Icon } from "@radix-ui/react-icons"
import { ServerProjectProgress } from "./ServerProjectProgress"
import { projectPriorityLabels, projectStatusLabels } from "./project-api"
import type { ProjectDetailResource } from "./project-resource"

export function ServerProjectOverview({
  resource,
  busy,
  onDirtyChange,
  startTrigger,
}: {
  resource: ProjectDetailResource
  busy: boolean
  onDirtyChange?: (dirty: boolean) => void
  startTrigger: RefObject<HTMLButtonElement | null>
}) {
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot)
  const [discard, setDiscard] = useState(false)
  const returnFocus = useRef<HTMLElement | null>(null)
  const heading = useRef<HTMLHeadingElement>(null)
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
  const locked =
    busy || state.saving || state.mustReload || state.startUncertain || state.phase !== "ready"
  function restoreStartFocus() {
    if (startTrigger.current?.isConnected && !startTrigger.current.disabled)
      startTrigger.current.focus()
    else heading.current?.focus()
  }
  return (
    <section aria-label="Thông tin và trách nhiệm dự án" className="space-y-5">
      {state.noticeKind === "success" && (
        <SuccessToast message={state.notice} onDismiss={resource.dismissNotice} />
      )}
      {state.noticeKind === "info" && <FeedbackMessage message={state.notice} tone="info" />}
      <FeedbackMessage message={state.message} tone="warning" />
      {(state.phase === "error" || state.mustReload || state.startUncertain) && (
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
      <div className="project-overview-grid">
        <div className="min-w-0 space-y-5">
          <section className="project-info-card" aria-labelledby="project-information-heading">
            <h2
              ref={heading}
              tabIndex={-1}
              id="project-information-heading"
              className="project-card-title"
            >
              Thông tin dự án
            </h2>
            <dl className="project-metadata-grid">
              <div>
                <dt>Mã dự án</dt>
                <dd className="font-mono">{project.project_code}</dd>
              </div>
              <div>
                <dt>Trạng thái</dt>
                <dd>
                  <span className="project-status" data-status={project.status}>
                    {projectStatusLabels[project.status]}
                  </span>
                </dd>
              </div>
              <div>
                <dt>Thời gian dự kiến</dt>
                <dd className="tabular-nums">
                  {project.start_date} – {project.planned_end_date}
                </dd>
              </div>
              <div>
                <dt>Ngày kế hoạch gốc</dt>
                <dd className="tabular-nums">
                  {project.original_start_date} – {project.original_end_date}
                </dd>
              </div>
              <div>
                <dt>Mức ưu tiên</dt>
                <dd>
                  <span className="project-priority" data-priority={project.priority}>
                    {projectPriorityLabels[project.priority]}
                  </span>
                </dd>
              </div>
              <div>
                <dt>Tiến độ nghiệm thu</dt>
                <dd>
                  <ServerProjectProgress progress={project.progress} />
                </dd>
              </div>
            </dl>
          </section>
          {(project.description || project.note) && (
            <section
              className="project-info-card project-description-card"
              aria-label="Nội dung dự án"
            >
              {project.description && (
                <div>
                  <h2 className="section-title">Mô tả dự án</h2>
                  <p className="mt-3 whitespace-pre-wrap break-words text-sm leading-6">
                    {project.description}
                  </p>
                </div>
              )}
              {project.note && (
                <div>
                  <h2 className="section-title">Ghi chú</h2>
                  <p className="mt-3 whitespace-pre-wrap break-words text-sm leading-6">
                    {project.note}
                  </p>
                </div>
              )}
            </section>
          )}
        </div>
        <section
          className="project-info-card self-start"
          aria-labelledby="project-responsibilities-heading"
        >
          <h2 id="project-responsibilities-heading" className="project-card-title">
            Trách nhiệm dự án
          </h2>
          <dl className="project-responsibilities">
            <div>
              <dt>Quản lý dự án (PM)</dt>
              <dd className="flex items-start gap-3">
                <span className="project-person-mark" aria-hidden="true">
                  <PersonIcon />
                </span>
                <span>
                  {project.pm.fullname}
                  <span className="mt-1 block font-mono text-xs text-muted-foreground">
                    {project.pm.employee_code}
                  </span>
                </span>
              </dd>
            </div>
            <div>
              <dt>Phụ trách chuyên môn (PTCM)</dt>
              <dd className="flex items-start gap-3">
                <span className="project-person-mark" aria-hidden="true">
                  <PersonIcon />
                </span>
                {project.technical_lead && (
                  <span>
                    {project.technical_lead.fullname}
                    <span className="mt-1 block font-mono text-xs text-muted-foreground">
                      {project.technical_lead.employee_code}
                    </span>
                  </span>
                )}
                {!project.technical_lead && <span>{beforeLabel}</span>}
              </dd>
            </div>
          </dl>
          <div className="project-responsibility-action">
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
                <Pencil1Icon aria-hidden="true" /> Chỉ định / thay PTCM
              </Button>
            )}
          </div>
        </section>
      </div>
      {!project.permissions.read_structure && (
        <p className="text-sm text-muted-foreground">
          Bạn được xem thông tin dự án. Cấu trúc công việc dành cho PM và PTCM hiện hành.
        </p>
      )}
      {state.mustReload && !editor && (
        <p role="alert" className="text-sm">
          Cần tải lại thông tin và đối soát trước khi tiếp tục.
        </p>
      )}
      <Dialog
        open={state.startConfirmation}
        alert
        title="Bắt đầu triển khai dự án?"
        description="Dự án sẽ chuyển sang Đang thực hiện. Công việc vẫn ở trạng thái Đã phân công. Thao tác này không ghi nhận thời gian làm việc."
        onOpenChange={(open) => {
          if (!open) resource.closeStart()
        }}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          restoreStartFocus()
        }}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" disabled={state.saving} onClick={() => resource.closeStart()}>
            Hủy
          </Button>
          <Button
            disabled={locked}
            onClick={() => {
              void resource.start()
            }}
          >
            Xác nhận bắt đầu dự án
          </Button>
        </div>
      </Dialog>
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
            className="project-appointment-form space-y-4"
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
                className="field mt-2 w-full"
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

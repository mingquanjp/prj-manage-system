import type { ReactNode, RefObject } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { skillLevels } from "../skills/skill-requests-api"
import { taskPriorities, taskStatuses, type ServerTaskDetail as TaskDetail } from "./structure-api"
export function ServerTaskDetail({
  detail,
  loading,
  message,
  canEdit,
  onEdit,
  onClose,
  onReload,
  editButtonRef,
  onCloseAutoFocus,
  children,
  showSpec = true,
}: {
  detail?: TaskDetail
  loading: boolean
  message: string
  canEdit: boolean
  onEdit: () => void
  onClose: () => void
  onReload: () => void
  editButtonRef: RefObject<HTMLButtonElement | null>
  onCloseAutoFocus: (event: Event) => void
  children?: ReactNode
  showSpec?: boolean
}) {
  let title = "Chi tiết công việc"
  if (detail) title = `${detail.task_code} · ${detail.task_name}`
  return (
    <Dialog
      open
      side
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={title}
      onCloseAutoFocus={onCloseAutoFocus}
      description="Đặc tả công việc và yêu cầu kỹ năng hiện hành trong dự án."
    >
      {loading && (
        <p role="status" className="text-sm">
          Đang tải chi tiết…
        </p>
      )}
      {message && (
        <p role="status" className="mb-4 rounded-lg bg-accent p-3 text-sm">
          {message}
        </p>
      )}
      {detail && (
        <div className="server-task-detail space-y-6 text-sm">
          <dl className="task-detail-metadata">
            <div>
              <dt className="text-muted-foreground">Nhóm</dt>
              <dd className="mt-1 font-medium">{detail.group_name}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Trạng thái</dt>
              <dd className="mt-1">
                <span className="project-status" data-status={detail.status}>
                  {taskStatuses[detail.status as keyof typeof taskStatuses]}
                </span>
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Ước lượng</dt>
              <dd className="mt-1">{detail.estimate_hours} giờ</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Ưu tiên</dt>
              <dd className="mt-1">
                <span className="project-priority" data-priority={detail.priority}>
                  {taskPriorities[detail.priority as keyof typeof taskPriorities]}
                </span>
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Bắt đầu dự kiến</dt>
              <dd className="mt-1">{detail.planned_start_date ?? "Chưa đặt"}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Kết thúc dự kiến</dt>
              <dd className="mt-1">{detail.planned_end_date ?? "Chưa đặt"}</dd>
            </div>
          </dl>
          {showSpec && (
            <>
              <section>
                <h3 className="section-title">Nội dung và đầu ra</h3>
                <p className="mt-2 whitespace-pre-wrap break-words leading-6">
                  {detail.description}
                </p>
              </section>
              <section>
                <h3 className="section-title">Tiêu chí nghiệm thu</h3>
                <p className="mt-2 whitespace-pre-wrap break-words leading-6">
                  {detail.acceptance_criteria}
                </p>
              </section>
              <section>
                <h3 className="section-title">Yêu cầu kỹ năng</h3>
                <p className="mt-2 text-xs leading-5 text-muted-foreground">
                  Trọng số 1–5 là mức quan trọng của kỹ năng.
                </p>
                <ul className="mt-3 space-y-3">
                  {detail.requirements.map((row) => (
                    <li key={row.task_req_id} className="task-detail-requirement">
                      <strong className="font-medium">{row.skill_name}</strong>
                      <p className="mt-2 text-sm leading-6 text-muted-foreground">
                        {row.category_name} · {skillLevels[row.required_level]} · Trọng số{" "}
                        {row.weight}
                        {row.is_mandatory && " · Bắt buộc"}
                        {!row.is_mandatory && " · Không bắt buộc"}
                      </p>
                    </li>
                  ))}
                </ul>
              </section>
            </>
          )}
          {detail.spec_frozen && (
            <p className="rounded-lg bg-accent p-3 text-xs leading-5">
              Đặc tả đã khóa sau lần phân công đầu tiên, kể cả khi công việc trở lại Chờ phân công.
            </p>
          )}
          {canEdit && !detail.spec_frozen && detail.status === "PENDING_ASSIGNMENT" && (
            <Button ref={editButtonRef} onClick={onEdit}>
              Sửa đặc tả
            </Button>
          )}
        </div>
      )}
      {children}
      <div className="project-form-actions mt-6 flex flex-wrap justify-end gap-2">
        <Button variant="outline" onClick={onReload}>
          Tải lại chi tiết
        </Button>
        <Button variant="outline" onClick={onClose}>
          Đóng
        </Button>
      </div>
    </Dialog>
  )
}

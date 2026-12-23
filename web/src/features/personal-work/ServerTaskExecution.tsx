import { useEffect, useRef } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { FeedbackMessage, SuccessToast } from "@/components/feedback/FeedbackMessage"
import { projectPriorityLabels, projectStatusLabels } from "../projects/project-api"
import { skillLevels } from "../skills/skill-requests-api"
import { ServerSubmissionHistory } from "../task-execution/ServerSubmissionHistory"
import { ServerSubmissionDetail } from "../task-execution/ServerSubmissionDetail"
import { myTaskStatusLabels } from "./my-tasks-api"
import type { TaskExecutionResource } from "./task-execution-resource"

export function ServerTaskExecution({
  resource,
  busy,
}: {
  resource: TaskExecutionResource
  busy: boolean
}) {
  const state = resource.getSnapshot()
  const actionTrigger = useRef<HTMLElement | null>(null)
  const statusHeading = useRef<HTMLHeadingElement>(null)
  const draft = state.draft
  useEffect(() => {
    if (!draft) statusHeading.current?.focus()
  }, [draft])
  if (state.denied) return <FeedbackMessage message={state.message} tone={state.messageTone} />
  if (state.phase === "loading") return <p role="status">Đang tải chi tiết công việc…</p>
  const execution = state.execution,
    contribution = state.contribution
  let taskName = "",
    taskCode = "",
    projectName = "",
    status = "",
    assignedAt = ""
  if (execution) {
    taskName = execution.task.task_name
    taskCode = execution.task.task_code
    projectName = execution.task.project_name
    status = myTaskStatusLabels[execution.task.task_status]
    assignedAt = execution.assigned_at
  } else if (contribution) {
    taskName = contribution.contribution.task_name
    taskCode = contribution.contribution.task_code
    projectName = contribution.contribution.project_name
    status = "Đóng góp đã kết thúc"
    if (contribution.contribution.end_reason === "DONE") status = "Đã nghiệm thu"
    assignedAt = contribution.contribution.assigned_at
  }
  let endReason = contribution?.contribution.end_reason ?? ""
  if (endReason === "DONE") endReason = "Đã nghiệm thu"
  const spec = execution?.spec ?? contribution?.spec
  const assignedBy = execution?.assigned_by ?? contribution?.assigned_by
  const locked = busy || state.saving || state.unknown || state.mustReload
  let draftTitle = "Xác nhận bắt đầu công việc"
  if (draft?.action === "pause") draftTitle = "Tạm dừng công việc"
  else if (draft?.action === "resume") draftTitle = "Xác nhận tiếp tục công việc"
  else if (draft?.action === "submit") draftTitle = "Nộp kết quả công việc"
  if (draft?.confirming) draftTitle = "Xác nhận thao tác"
  function closeDraft() {
    if (state.saving || state.unknown) return
    if (
      draft &&
      (draft.summary || draft.links || draft.reason) &&
      !window.confirm("Bỏ nội dung chưa gửi?")
    )
      return
    resource.cancelDraft()
  }
  const labels = { START: "Bắt đầu", PAUSE: "Tạm dừng", RESUME: "Tiếp tục", SUBMIT: "Nộp kết quả" }
  return (
    <div className="min-w-0 space-y-6 break-words text-sm">
      <SuccessToast message={state.success} onDismiss={resource.dismissSuccess} />
      <FeedbackMessage message={state.message} tone={state.messageTone} />
      {state.receipt && (
        <div className="rounded-lg border border-border bg-muted/40 p-3" role="status">
          <p>Đã nhận mã lần nộp #{state.receipt.submission_id}.</p>
          {state.submission?.submission_id !== state.receipt.submission_id && (
            <p>Đã có biên nhận. Bạn có thể tải chi tiết để đối chiếu, không cần gửi lại.</p>
          )}
          <Button
            className="mt-2"
            variant="outline"
            size="sm"
            disabled={state.submissionLoading || busy}
            onClick={() => void resource.loadSubmission(state.receipt!.submission_id)}
          >
            Tải chi tiết lần nộp
          </Button>
        </div>
      )}
      {spec && (
        <>
          <section className="rounded-lg border border-border bg-muted/40 p-4">
            <h2 ref={statusHeading} tabIndex={-1} className="section-title outline-none">
              {taskCode} · {taskName}
            </h2>
            <p className="mt-2">
              {projectName} · {status}
            </p>
            {execution && (
              <p className="mt-1 text-muted-foreground">
                {projectStatusLabels[execution.task.project_status]}
              </p>
            )}
            {execution?.task.project_status === "PLANNING" && (
              <p className="mt-2">Dự án chưa bắt đầu. Bạn có thể đọc công việc được giao.</p>
            )}
            {contribution && (
              <p className="mt-2">
                Đóng góp đã kết thúc ·{" "}
                {new Date(contribution.contribution.ended_at).toLocaleString("vi-VN")}. Chỉ đọc đúng
                lượt thực hiện của bạn. Lý do kết thúc: {endReason}.
              </p>
            )}
          </section>
          {state.turns && state.turns.items.length > 0 && (
            <section className="space-y-2">
              <label className="field-label" htmlFor="contribution-turn">
                Lượt thực hiện
              </label>
              <select
                id="contribution-turn"
                className="field w-full"
                value={contribution?.contribution.assignment_id ?? ""}
                onChange={(event) => void resource.loadContribution(Number(event.target.value))}
              >
                {contribution &&
                  !state.turns.items.some(
                    (turn) => turn.assignment_id === contribution.contribution.assignment_id,
                  ) && (
                    <option value={contribution.contribution.assignment_id}>
                      Lượt #{contribution.contribution.assignment_id} đang xem
                    </option>
                  )}
                {state.turns.items.map((turn) => (
                  <option key={turn.assignment_id} value={turn.assignment_id}>
                    Giao ngày {new Date(turn.assigned_at).toLocaleDateString("vi-VN")} · Lượt #
                    {turn.assignment_id}
                  </option>
                ))}
              </select>
              <div className="flex flex-wrap gap-2">
                <Button
                  size="sm"
                  variant="outline"
                  disabled={state.turns.page <= 1}
                  onClick={() => void resource.loadTurns(state.turns!.page - 1)}
                >
                  Trang lượt trước
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={state.turns.page * state.turns.page_size >= state.turns.total}
                  onClick={() => void resource.loadTurns(state.turns!.page + 1)}
                >
                  Trang lượt sau
                </Button>
              </div>
            </section>
          )}
          <section>
            <h3 className="section-title">Thông tin phân công</h3>
            <dl className="mt-3 grid gap-3 sm:grid-cols-2">
              <div>
                <dt className="text-muted-foreground">Người giao</dt>
                <dd>
                  {assignedBy?.fullname} · {assignedBy?.employee_code}
                </dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Thời điểm giao</dt>
                <dd>{new Date(assignedAt).toLocaleString("vi-VN")}</dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Ước lượng</dt>
                <dd>{spec.estimate_hours} giờ</dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Ưu tiên</dt>
                <dd>{projectPriorityLabels[spec.priority]}</dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Ngày dự kiến</dt>
                <dd>
                  {spec.planned_start_date ?? "Chưa cung cấp"} –{" "}
                  {spec.planned_end_date ?? "Chưa cung cấp"}
                </dd>
              </div>
            </dl>
          </section>
          <section>
            <h3 className="section-title">Nội dung công việc</h3>
            <p className="mt-2 whitespace-pre-wrap leading-6">{spec.description}</p>
          </section>
          <section>
            <h3 className="section-title">Tiêu chí nghiệm thu</h3>
            <p className="mt-2 whitespace-pre-wrap leading-6">{spec.acceptance_criteria}</p>
          </section>
          <section>
            <h3 className="section-title">Yêu cầu kỹ năng</h3>
            <ul className="mt-2 divide-y divide-border rounded-lg border border-border">
              {spec.requirements.map((item) => (
                <li className="space-y-1 p-3" key={item.skill_id}>
                  <p className="font-medium">{item.skill_name}</p>
                  <p>
                    {skillLevels[item.required_level]} · Trọng số {item.weight}
                    {item.is_mandatory && " · Bắt buộc"}
                  </p>
                </li>
              ))}
            </ul>
          </section>
          {execution && (
            <section className="space-y-3">
              <p className="text-muted-foreground">
                Trạng thái không tự ghi nhận thời gian làm việc.
              </p>
              <div className="flex flex-wrap gap-3">
                {execution.allowed_actions.map((action) => (
                  <Button
                    key={action}
                    disabled={locked}
                    onClick={(event) => {
                      actionTrigger.current = event.currentTarget
                      resource.openDraft(
                        action.toLowerCase() as "start" | "pause" | "resume" | "submit",
                      )
                    }}
                  >
                    {labels[action]}
                  </Button>
                ))}
              </div>
            </section>
          )}
          <ServerSubmissionHistory
            page={state.history}
            loading={state.historyPhase === "loading"}
            message={state.historyMessage}
            onPage={(page) => void resource.loadHistory(page)}
            onSelect={(id) => void resource.loadSubmission(id)}
            selectedId={state.submission?.submission_id}
          />
        </>
      )}
      {state.submissionLoading && <p role="status">Đang tải lần nộp…</p>}
      <FeedbackMessage message={state.submissionMessage} />
      {state.submission && <ServerSubmissionDetail detail={state.submission} showSpec={false} />}
      <div className="flex flex-wrap gap-3">
        {state.taskId && !state.unknown && (
          <Button
            variant="outline"
            disabled={busy || state.saving}
            onClick={() => void resource.loadTask(state.taskId!)}
          >
            Tải lại chi tiết
          </Button>
        )}
        {(state.unknown || state.mustReload) && (
          <Button
            variant="outline"
            disabled={busy || state.saving}
            onClick={() => void resource.reconcile()}
          >
            Đối soát kết quả
          </Button>
        )}
      </div>
      <Dialog
        open={!!draft}
        title={draftTitle}
        description="Kiểm tra nội dung trước khi xác nhận."
        onOpenChange={(open) => {
          if (!open) closeDraft()
        }}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (actionTrigger.current?.isConnected) actionTrigger.current.focus()
          else statusHeading.current?.focus()
        }}
      >
        {draft && (
          <div className="space-y-4 text-sm">
            {draft.action === "submit" && !draft.confirming && (
              <>
                <label className="block space-y-2" htmlFor="result-summary">
                  <span className="field-label">Tóm tắt kết quả *</span>
                  <textarea
                    id="result-summary"
                    className="field min-h-32 w-full"
                    value={draft.summary}
                    aria-invalid={!!state.fields.result_summary}
                    aria-describedby="result-summary-help result-summary-error"
                    disabled={state.saving || state.unknown}
                    onChange={(event) => resource.updateDraft({ summary: event.target.value })}
                  />
                </label>
                <p id="result-summary-help" className="text-xs text-muted-foreground">
                  Đối chiếu đầu ra với tiêu chí đã giao. Tối đa 2000 ký tự sau khi bỏ khoảng trắng
                  đầu/cuối.
                </p>
                <p id="result-summary-error" role="alert">
                  {state.fields.result_summary}
                </p>
                <label className="block space-y-2" htmlFor="result-links">
                  <span className="field-label">Link minh chứng</span>
                  <textarea
                    id="result-links"
                    className="field min-h-24 w-full"
                    value={draft.links}
                    aria-invalid={!!state.fields.evidence_links}
                    aria-describedby="result-links-help result-links-error"
                    disabled={state.saving || state.unknown}
                    onChange={(event) => resource.updateDraft({ links: event.target.value })}
                  />
                </label>
                <p id="result-links-help" className="text-xs text-muted-foreground">
                  Mỗi dòng một đường dẫn http/https, tối đa 10 link. Không gửi token hoặc đường dẫn
                  chứa bí mật. Chưa hỗ trợ tải tệp.
                </p>
                <p id="result-links-error" role="alert">
                  {state.fields.evidence_links}
                </p>
                <p className="rounded-lg bg-muted p-3">
                  Bạn vẫn có thể nộp kết quả khi chưa có thời gian ghi nhận.
                </p>
              </>
            )}
            {draft.action === "pause" && !draft.confirming && (
              <label className="block space-y-2" htmlFor="pause-reason">
                <span className="field-label">Lý do tạm dừng *</span>
                <textarea
                  id="pause-reason"
                  className="field min-h-24 w-full"
                  value={draft.reason}
                  aria-invalid={!!state.fields.reason}
                  aria-describedby="pause-reason-error"
                  onChange={(event) => resource.updateDraft({ reason: event.target.value })}
                />
                <span id="pause-reason-error" role="alert">
                  {state.fields.reason}
                </span>
              </label>
            )}
            {draft.confirming && draft.action === "submit" && draft.payload && (
              <div className="space-y-3">
                <p className="whitespace-pre-wrap break-words">{draft.payload.result_summary}</p>
                <ul className="space-y-2">
                  {draft.payload.evidence_links.map((link, index) => (
                    <li className="break-all" key={index}>
                      {link}
                    </li>
                  ))}
                </ul>
                <p>
                  Nội dung lần nộp được giữ nguyên. Nhật ký hiệu lực sẽ được hệ thống chụp khi lưu.
                </p>
              </div>
            )}
            {draft.confirming && draft.action === "pause" && (
              <p className="whitespace-pre-wrap break-words">{draft.reason}</p>
            )}
            {!draft.confirming && draft.action === "start" && (
              <p>Bắt đầu thực hiện công việc này? Thao tác không tự ghi nhận giờ làm.</p>
            )}
            {!draft.confirming && draft.action === "resume" && (
              <p>Tiếp tục thực hiện công việc này?</p>
            )}
            <FeedbackMessage message={state.message} tone={state.messageTone} />
            <div className="flex flex-wrap justify-end gap-3">
              {!state.unknown && (
                <Button variant="outline" disabled={state.saving} onClick={closeDraft}>
                  Hủy
                </Button>
              )}
              {draft.confirming && !state.unknown && (
                <Button variant="outline" disabled={state.saving} onClick={resource.backToDraft}>
                  Quay lại
                </Button>
              )}
              {!draft.confirming && !state.unknown && (
                <Button
                  disabled={busy || state.saving || state.mustReload}
                  onClick={resource.confirmDraft}
                >
                  Kiểm tra và tiếp tục
                </Button>
              )}
              {draft.confirming && !state.unknown && (
                <Button
                  disabled={busy || state.saving || state.mustReload}
                  onClick={() => void resource.save()}
                >
                  Xác nhận
                </Button>
              )}
              {(state.unknown || state.mustReload) && (
                <Button disabled={busy || state.saving} onClick={() => void resource.reconcile()}>
                  Đối soát kết quả
                </Button>
              )}
              {state.unknown && (
                <Button
                  variant="outline"
                  disabled={state.saving}
                  onClick={() => {
                    if (
                      window.confirm(
                        "Rời biểu mẫu và bỏ dữ liệu đối soát trong bộ nhớ? Kết quả lưu vẫn chưa rõ; bạn cần đọc lại lịch sử từ server.",
                      )
                    )
                      resource.abandonDraft()
                  }}
                >
                  Rời biểu mẫu
                </Button>
              )}
            </div>
          </div>
        )}
      </Dialog>
    </div>
  )
}

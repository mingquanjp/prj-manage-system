import { useRef, useState, type RefObject } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { FeedbackMessage, SuccessToast } from "@/components/feedback/FeedbackMessage"
import { ServerSubmissionHistory } from "../task-execution/ServerSubmissionHistory"
import { ServerSubmissionDetail } from "../task-execution/ServerSubmissionDetail"
import { trimSkillText } from "../skills/skill-requests-api"
import {
  taskReviewDirty,
  type TaskReviewResource,
  type TaskReviewState,
} from "./task-review-resource"

export function ServerTaskReviewQueue({
  resource,
  state,
  busy,
  onOpen,
  heading,
}: {
  resource: TaskReviewResource
  state: TaskReviewState
  busy: boolean
  onOpen: (taskId: number, trigger: HTMLElement) => void
  heading: RefObject<HTMLHeadingElement | null>
}) {
  const [search, setSearch] = useState(state.query.q ?? "")
  const [searchError, setSearchError] = useState("")
  const page = state.queue
  function load(page: number) {
    void resource.loadQueue({ ...state.query, page })
  }
  return (
    <section className="space-y-4" aria-label="Hàng chờ nghiệm thu">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h3 ref={heading} tabIndex={-1} className="section-title outline-none">
          Chờ nghiệm thu
        </h3>
        <Button
          variant="outline"
          disabled={busy || state.queueLoading}
          onClick={() => load(state.query.page)}
        >
          Tải lại hàng chờ
        </Button>
      </div>
      <FeedbackMessage message={state.queueMessage} />
      {!state.denied && (
        <>
          <form
            className="flex flex-wrap items-end gap-3"
            onSubmit={(event) => {
              event.preventDefault()
              if ([...trimSkillText(search)].length > 150) {
                setSearchError("Từ khóa tối đa 150 ký tự.")
                return
              }
              setSearchError("")
              void resource.loadQueue({ q: search, page: 1, pageSize: 20 })
            }}
          >
            <label className="min-w-0 flex-1 space-y-2 text-sm">
              <span className="field-label">Tìm kết quả chờ nghiệm thu</span>
              <input
                className="field w-full"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                placeholder="Mã hoặc tên công việc"
                aria-invalid={Boolean(searchError)}
                aria-describedby="review-search-error"
              />
            </label>
            <Button type="submit" variant="outline" disabled={busy || state.queueLoading}>
              Tìm kiếm
            </Button>
          </form>
          {searchError && (
            <p id="review-search-error" role="alert" className="text-sm text-destructive">
              {searchError}
            </p>
          )}
          {state.queueLoading && (
            <p role="status" className="text-sm">
              Đang tải hàng chờ…
            </p>
          )}
          {page && (
            <>
              <div
                className="project-table-scroll"
                role="region"
                aria-label="Kết quả chờ nghiệm thu, cuộn ngang để xem đầy đủ"
                tabIndex={0}
              >
                <table className="project-table w-full min-w-[580px] text-left text-sm">
                  <thead>
                    <tr className="table-heading">
                      <th scope="col" className="p-4">
                        Công việc
                      </th>
                      <th scope="col" className="p-4">
                        Người nộp
                      </th>
                      <th scope="col" className="p-4">
                        Thời điểm nộp
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {page.items.map((row) => (
                      <tr key={row.submission_id} className="border-t border-border">
                        <td className="p-4">
                          <button
                            type="button"
                            className="task-name-button"
                            disabled={busy}
                            onClick={(event) => onOpen(row.task_id, event.currentTarget)}
                          >
                            <span>
                              {row.task_name}
                              <span className="mt-1 block font-mono text-xs font-normal text-muted-foreground">
                                {row.task_code}
                              </span>
                            </span>
                          </button>
                        </td>
                        <td className="p-4">
                          {row.submitted_by.fullname}
                          <span className="mt-1 block text-xs text-muted-foreground">
                            {row.submitted_by.employee_code}
                          </span>
                        </td>
                        <td className="p-4">
                          {new Date(row.submitted_at).toLocaleString("vi-VN")}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
                {page.items.length === 0 && (
                  <p className="project-empty text-sm">Không có kết quả chờ nghiệm thu phù hợp.</p>
                )}
              </div>
              <div className="project-pagination">
                <p>
                  Trang {page.page} · {page.total} kết quả
                </p>
                <div className="flex gap-2">
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={busy || state.queueLoading || page.page <= 1}
                    onClick={() => load(page.page - 1)}
                  >
                    Trang trước
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={
                      busy || state.queueLoading || page.page * page.page_size >= page.total
                    }
                    onClick={() => load(page.page + 1)}
                  >
                    Trang sau
                  </Button>
                </div>
              </div>
            </>
          )}
        </>
      )}
    </section>
  )
}

export function ServerTaskReviewPanel({
  resource,
  state,
  busy,
}: {
  resource: TaskReviewResource
  state: TaskReviewState
  busy: boolean
}) {
  const decisionTrigger = useRef<HTMLElement | null>(null)
  const status = useRef<HTMLDivElement>(null)
  const decision = state.decision
  const locked = busy || state.saving || state.detailLoading
  function closeDecision() {
    if (state.saving) return
    if (taskReviewDirty(state) && !window.confirm("Bỏ nội dung quyết định chưa lưu?")) return
    resource.closeDecision()
  }
  function select(submissionId: number) {
    if (state.saving) return
    if (taskReviewDirty(state) && !window.confirm("Bỏ nội dung quyết định để xem lần nộp khác?"))
      return
    resource.closeDecision()
    void resource.loadSubmission(submissionId)
  }
  if (state.denied) return <FeedbackMessage message={state.queueMessage} />
  let decisionTitle = "Nghiệm thu kết quả"
  let decisionDescription =
    "Đối chiếu đầu ra với tiêu chí đã giao. Nghiệm thu kết thúc lượt thực hiện này."
  let label = "Nhận xét nghiệm thu (không bắt buộc)"
  if (decision?.action === "request-changes") {
    decisionTitle = "Yêu cầu chỉnh sửa kết quả"
    decisionDescription = "Nêu phần cần sửa trong tiêu chí đã giao; không thêm phạm vi công việc."
    label = "Lý do yêu cầu chỉnh sửa"
  }
  return (
    <section
      className="min-w-0 space-y-4 border-t border-border pt-5"
      aria-label="Kết quả và nghiệm thu"
    >
      <h3 className="section-title">Kết quả và nghiệm thu</h3>
      <p className="text-xs leading-5 text-muted-foreground">
        Đọc đúng lần nộp và đối chiếu với tiêu chí. Thiếu nhật ký không tự chặn nghiệm thu.
      </p>
      {state.notice && <SuccessToast message={state.notice} onDismiss={resource.dismissNotice} />}
      <div ref={status} tabIndex={-1} className="outline-none">
        <FeedbackMessage message={state.detailMessage} />
        {!decision && !state.mustReload && (
          <FeedbackMessage message={state.decisionMessage} tone="info" />
        )}
        {!decision && state.mustReload && (
          <FeedbackMessage message={state.decisionMessage} tone="warning" />
        )}
      </div>
      <ServerSubmissionHistory
        page={state.history}
        loading={state.historyLoading}
        message={state.historyMessage}
        selectedId={state.selectedId}
        onSelect={select}
        onPage={(page) => {
          if (state.taskId !== undefined) void resource.loadTask(state.taskId, page)
        }}
      />
      {state.detailLoading && (
        <p role="status" className="text-sm">
          Đang tải lần nộp…
        </p>
      )}
      {state.detail && <ServerSubmissionDetail detail={state.detail} />}
      {state.selectedId !== undefined && (
        <Button
          variant="outline"
          disabled={locked}
          onClick={() => void resource.loadSubmission(state.selectedId!)}
        >
          Tải lại lần nộp
        </Button>
      )}
      {state.detail?.can_review && !state.mustReload && (
        <div className="flex flex-wrap justify-end gap-3">
          <Button
            variant="outline"
            disabled={locked}
            onClick={(event) => {
              decisionTrigger.current = event.currentTarget
              resource.openDecision("request-changes")
            }}
          >
            Yêu cầu chỉnh sửa
          </Button>
          <Button
            disabled={locked}
            onClick={(event) => {
              decisionTrigger.current = event.currentTarget
              resource.openDecision("accept")
            }}
          >
            Nghiệm thu
          </Button>
        </div>
      )}
      {state.mustReload && !decision && (
        <Button disabled={locked} onClick={() => void resource.reconcile()}>
          Tải kết luận để đối soát
        </Button>
      )}
      {decision && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) closeDecision()
          }}
          title={decisionTitle}
          description={decisionDescription}
          onCloseAutoFocus={(event) => {
            event.preventDefault()
            requestAnimationFrame(() => {
              let target: HTMLElement | null = decisionTrigger.current
              if (!target?.isConnected || target.matches(":disabled")) target = status.current
              target?.focus()
            })
          }}
        >
          <form
            className="space-y-4"
            onSubmit={(event) => {
              event.preventDefault()
              void resource.decide()
            }}
          >
            <p className="text-sm">Lần nộp #{decision.submissionId}</p>
            <label className="block space-y-2 text-sm">
              <span className="field-label">{label}</span>
              <textarea
                className="field min-h-32 w-full"
                value={decision.comment}
                disabled={state.saving || state.mustReload}
                onChange={(event) => resource.editComment(event.target.value)}
                aria-describedby="task-review-comment-help task-review-decision-error"
                aria-invalid={Boolean(state.decisionMessage)}
              />
              <span id="task-review-comment-help" className="block text-xs text-muted-foreground">
                Tối đa 2000 ký tự sau khi bỏ khoảng trắng đầu và cuối.
              </span>
            </label>
            <div id="task-review-decision-error">
              <FeedbackMessage message={state.decisionMessage} />
            </div>
            {state.mustReload && (
              <Button type="button" disabled={locked} onClick={() => void resource.reconcile()}>
                Tải kết luận để đối soát
              </Button>
            )}
            <div className="flex flex-wrap justify-end gap-3">
              <Button
                type="button"
                variant="outline"
                disabled={state.saving}
                onClick={closeDecision}
              >
                Đóng
              </Button>
              {!state.mustReload && (
                <Button type="submit" disabled={locked}>
                  Xác nhận
                </Button>
              )}
            </div>
          </form>
        </Dialog>
      )}
    </section>
  )
}

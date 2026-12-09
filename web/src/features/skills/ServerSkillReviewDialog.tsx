import { useState, type RefObject } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import { ServerSkillRequestDetails } from "./ServerSkillRequestDetails"
import { skillStatuses, trimSkillText } from "./skill-requests-api"
import { validSkillDecisionText, type SkillReviewResource } from "./skill-review-resource"

export function ServerSkillReviewDialog({
  resource,
  requestedId,
  busy,
  actorId,
  onClose,
  onReload,
  onDecided,
  returnFocus,
}: {
  resource: SkillReviewResource
  requestedId: number
  busy: boolean
  actorId: number
  onClose: () => void
  onReload: () => void
  onDecided: () => void
  returnFocus: RefObject<HTMLElement | null>
}) {
  const state = resource.getSnapshot()
  const [discard, setDiscard] = useState(false)
  const [validation, setValidation] = useState("")
  let detail = state.detail
  if (detail?.request_id !== requestedId) detail = undefined
  const locked = busy || state.deciding
  const dirty = state.draft.reason !== "" || state.draft.opinion !== ""
  const self = detail?.requested_by === actorId
  const disabled = locked || state.mustReload || self
  let confirmLabel = "Xác nhận chấp thuận"
  if (state.draft.decision === "reject") confirmLabel = "Xác nhận từ chối"
  if (state.deciding) confirmLabel = "Đang xác nhận…"
  function close() {
    if (state.deciding) return
    if (dirty && !state.mustReload) setDiscard(true)
    else onClose()
  }
  return (
    <>
      <Dialog
        open
        wide
        title="Xét duyệt kỹ năng"
        description="Đối chiếu năng lực, giải trình và căn cứ trước khi quyết định. Số năm không tự quyết định mức kỹ năng."
        onOpenChange={(open) => {
          if (!open) close()
        }}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (returnFocus.current?.isConnected) returnFocus.current.focus()
          else document.getElementById("skill-reviews-heading")?.focus()
        }}
      >
        {(state.detailPhase === "loading" || (state.detail && !detail)) && (
          <p role="status">Đang tải chi tiết đề nghị…</p>
        )}
        {state.detailMessage && (
          <p role="status" className="mb-5 rounded-lg bg-accent p-3 text-sm leading-6">
            {state.detailMessage}
          </p>
        )}
        {state.detailPhase === "error" && (
          <Button variant="outline" disabled={locked} onClick={onReload}>
            Tải lại chi tiết
          </Button>
        )}
        {detail && (
          <div className="server-skill-review-detail space-y-5">
            <ServerSkillRequestDetails detail={detail} />
            <p className="text-xs leading-5 text-muted-foreground">
              Năng lực hiện hành được đọc lúc mở chi tiết. Máy chủ kiểm tra lại dữ liệu và quyền khi
              quyết định.
            </p>
            <details className="skills-review-history">
              <summary className="cursor-pointer text-sm font-medium">
                Lịch sử cùng nhân viên và kỹ năng
              </summary>
              <p className="mt-3 text-xs leading-5 text-muted-foreground">
                Danh sách gồm mọi trạng thái; mở từng đề nghị để đọc căn cứ và quyết định từ máy
                chủ.
              </p>
              {state.historyPhase === "loading" && (
                <p role="status" className="mt-3 text-sm">
                  Đang tải lịch sử…
                </p>
              )}
              {state.historyMessage && (
                <p role="alert" className="mt-3 text-sm text-warning">
                  {state.historyMessage}
                </p>
              )}
              {state.historyPhase === "error" && (
                <Button
                  variant="outline"
                  className="mt-3"
                  disabled={locked}
                  onClick={() => {
                    void resource.loadHistory()
                  }}
                >
                  Tải lại lịch sử
                </Button>
              )}
              {state.history && (
                <>
                  {!state.history.items.length && (
                    <p className="mt-3 text-sm">Không có đề nghị trong trang lịch sử này.</p>
                  )}
                  <ul className="mt-3 divide-y divide-border">
                    {state.history.items.map((item) => (
                      <li
                        key={item.request_id}
                        className="flex flex-wrap items-center justify-between gap-2 py-3 text-sm"
                      >
                        <span>
                          #{item.request_id} · {skillStatuses[item.status]} ·{" "}
                          {new Date(item.requested_at).toLocaleString("vi-VN")}
                        </span>
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={state.historyReading || locked}
                          onClick={() => {
                            void resource.openHistory(item.request_id)
                          }}
                        >
                          Đọc đề nghị #{item.request_id}
                        </Button>
                      </li>
                    ))}
                  </ul>
                  <div className="mt-3 flex flex-wrap items-center justify-between gap-2 text-sm">
                    <span>
                      Trang {state.history.page} · {state.history.total} đề nghị
                    </span>
                    <div className="flex gap-2">
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={locked || state.history.page <= 1}
                        onClick={() => {
                          if (state.history) void resource.loadHistory(state.history.page - 1)
                        }}
                      >
                        Trước
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={
                          locked ||
                          state.history.page * state.history.page_size >= state.history.total
                        }
                        onClick={() => {
                          if (state.history) void resource.loadHistory(state.history.page + 1)
                        }}
                      >
                        Sau
                      </Button>
                    </div>
                  </div>
                </>
              )}
              {state.historyReading && (
                <p role="status" className="mt-3 text-sm">
                  Đang đọc đề nghị lịch sử…
                </p>
              )}
              {state.historyDetail && (
                <section className="mt-4 space-y-3 border-t border-border pt-4">
                  <h3 className="font-medium">
                    Chi tiết lịch sử #{state.historyDetail.request_id} ·{" "}
                    {state.historyDetail.skill.name}
                  </h3>
                  <ServerSkillRequestDetails detail={state.historyDetail} />
                </section>
              )}
            </details>
            {detail.status !== "PENDING" && (
              <p className="rounded-lg bg-muted p-3 text-sm">
                Đề nghị đã kết thúc, không thể quyết định lại.
              </p>
            )}
            {detail.status === "PENDING" && (
              <>
                {self && (
                  <p role="alert" className="text-sm text-warning">
                    Bạn không được xét duyệt đề nghị do chính mình gửi, kể cả khi kiêm vai trò khác.
                  </p>
                )}
                {state.approveBlocked && (
                  <p role="alert" className="text-sm text-warning">
                    Không thể chấp thuận đề nghị này. Bạn vẫn có thể từ chối với phiên bản đề nghị
                    đã đọc.
                  </p>
                )}
                {state.mustReload && (
                  <Button disabled={locked} onClick={onReload}>
                    Tải lại chi tiết để đối soát
                  </Button>
                )}
                {!self && !state.mustReload && (
                  <form
                    className="server-skill-decision-form space-y-4"
                    onSubmit={async (event) => {
                      event.preventDefault()
                      if (disabled || !state.draft.decision) return
                      let field = ""
                      if (!validSkillDecisionText(state.draft.reason, true))
                        field = "skill-review-reason"
                      else if (!validSkillDecisionText(state.draft.opinion, false))
                        field = "skill-review-opinion"
                      if (field) {
                        setValidation(
                          "Lý do cần từ 1 đến 2.000 ký tự; ý kiến chuyên môn tối đa 2.000 ký tự hợp lệ sau khi bỏ khoảng trắng đầu/cuối.",
                        )
                        document.getElementById(field)?.focus()
                        return
                      }
                      setValidation("")
                      if (await resource.decide(state.draft.decision)) onDecided()
                    }}
                  >
                    <h3 className="skills-editor-section-title">Quyết định xét duyệt</h3>
                    <div className="skills-review-field">
                      <label className="mb-2 block" htmlFor="skill-review-opinion">
                        <span className="field-label">
                          Ý kiến chuyên môn ngoài hệ thống (nếu có)
                        </span>
                      </label>
                      <textarea
                        id="skill-review-opinion"
                        className="field min-h-20 w-full"
                        value={state.draft.opinion}
                        disabled={disabled}
                        aria-describedby="skill-review-opinion-help"
                        onChange={(event) => {
                          resource.editDraft({ opinion: event.target.value })
                          setValidation("")
                        }}
                      />
                      <p
                        id="skill-review-opinion-help"
                        className="text-xs leading-5 text-muted-foreground"
                      >
                        Ghi nguồn, người nhận xét và nội dung quan sát. Đây là thông tin văn bản,
                        không phải một cấp duyệt khác.{" "}
                        {[...trimSkillText(state.draft.opinion)].length}/2.000 ký tự.
                      </p>
                    </div>
                    <div className="skills-review-field">
                      <label className="mb-2 block" htmlFor="skill-review-reason">
                        <span className="field-label">Lý do quyết định *</span>
                      </label>
                      <textarea
                        id="skill-review-reason"
                        className="field min-h-24 w-full"
                        value={state.draft.reason}
                        disabled={disabled}
                        aria-required="true"
                        aria-invalid={Boolean(validation)}
                        aria-describedby="skill-review-reason-help skill-review-validation"
                        onChange={(event) => {
                          resource.editDraft({ reason: event.target.value })
                          setValidation("")
                        }}
                      />
                      <p
                        id="skill-review-reason-help"
                        className="text-xs leading-5 text-muted-foreground"
                      >
                        Bắt buộc cho cả chấp thuận và từ chối.{" "}
                        {[...trimSkillText(state.draft.reason)].length}/2.000 ký tự sau khi bỏ
                        khoảng trắng đầu/cuối.
                      </p>
                    </div>
                    {validation && (
                      <p id="skill-review-validation" role="alert" className="text-sm text-warning">
                        {validation}
                      </p>
                    )}
                    {!state.draft.decision && (
                      <div className="flex flex-wrap justify-end gap-2">
                        <Button
                          variant="outline"
                          disabled={disabled}
                          onClick={() => {
                            resource.editDraft({ decision: "reject" })
                            document.getElementById("skill-review-reason")?.focus()
                          }}
                        >
                          Từ chối
                        </Button>
                        <Button
                          disabled={disabled || state.approveBlocked}
                          onClick={() => {
                            resource.editDraft({ decision: "approve" })
                            document.getElementById("skill-review-reason")?.focus()
                          }}
                        >
                          Chấp thuận
                        </Button>
                      </div>
                    )}
                    {state.draft.decision && (
                      <div className="flex flex-wrap justify-end gap-2">
                        <Button
                          variant="outline"
                          disabled={locked}
                          onClick={() => resource.editDraft({ decision: undefined })}
                        >
                          Quay lại
                        </Button>
                        <Button
                          type="submit"
                          disabled={
                            disabled || (state.draft.decision === "approve" && state.approveBlocked)
                          }
                        >
                          {confirmLabel}
                        </Button>
                      </div>
                    )}
                  </form>
                )}
              </>
            )}
          </div>
        )}
        <div className="skills-form-actions mt-5 flex justify-end">
          <Button variant="outline" disabled={state.deciding} onClick={close}>
            Đóng chi tiết
          </Button>
        </div>
      </Dialog>
      <Dialog
        open={discard}
        title="Bỏ nội dung xét duyệt chưa lưu?"
        description="Nội dung vừa nhập sẽ bị bỏ. Quyết định chưa được gửi tới máy chủ."
        onOpenChange={setDiscard}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          requestAnimationFrame(() => document.getElementById("skill-review-reason")?.focus())
        }}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setDiscard(false)}>
            Tiếp tục xử lý
          </Button>
          <Button onClick={onClose}>Bỏ nội dung</Button>
        </div>
      </Dialog>
    </>
  )
}

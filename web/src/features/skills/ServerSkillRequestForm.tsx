import { useState, type RefObject } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import {
  skillLevels,
  trimSkillText,
  type SkillLevel,
  type SubmitSkillInput,
} from "./skill-requests-api"
import { initialSkillDraft, prepareSkillSubmit } from "./skill-request-input"
import type { PersonalSkillEditor } from "./personal-skills-resource"
import { ServerSkillRubric, ServerSkillValues } from "./ServerSkillRequestDetails"

export function ServerSkillRequestForm({
  editor,
  busy,
  blocked,
  message,
  onSubmit,
  onClose,
  onReconcile,
  returnFocus,
}: {
  editor: PersonalSkillEditor
  busy: boolean
  blocked: boolean
  message: string
  onSubmit: (input: SubmitSkillInput) => Promise<void>
  onClose: () => void
  onReconcile: () => void
  returnFocus: RefObject<HTMLElement | null>
}) {
  const [original] = useState(() => initialSkillDraft(editor.before))
  const [draft, setDraft] = useState(original)
  const [error, setError] = useState("")
  const [discard, setDiscard] = useState(false)
  const dirty = JSON.stringify(draft) !== JSON.stringify(original)
  function close() {
    if (busy) return
    if (dirty && !blocked) setDiscard(true)
    else onClose()
  }
  let submitLabel = "Gửi đề nghị"
  if (busy) submitLabel = "Đang gửi…"
  function change(field: keyof typeof draft, value: string) {
    setDraft({ ...draft, [field]: value })
    setError("")
  }
  return (
    <>
      <Dialog
        wide
        open
        title={`Đề nghị kỹ năng · ${editor.skill.name}`}
        description="Giám đốc xét duyệt trước khi thay đổi năng lực chính thức. Chỉ nhận giải trình và căn cứ văn bản."
        onOpenChange={(open) => {
          if (!open) close()
        }}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (returnFocus.current?.isConnected) returnFocus.current.focus()
          else document.getElementById("personal-skills-heading")?.focus()
        }}
      >
        <form
          className="server-skill-request-form space-y-5"
          onSubmit={async (event) => {
            event.preventDefault()
            if (busy || blocked) return
            let input: SubmitSkillInput
            try {
              input = prepareSkillSubmit(editor.skill.id, editor.before, draft)
            } catch (issue) {
              let message = "Nội dung chưa hợp lệ."
              if (issue instanceof Error) message = issue.message
              setError(message)
              document.getElementById("skill-request-error")?.focus()
              return
            }
            setError("")
            await onSubmit(input)
          }}
        >
          <section className="skills-current-values">
            <h3 className="field-label mb-2">Năng lực hiện tại</h3>
            <ServerSkillValues values={editor.before} />
          </section>
          <fieldset disabled={busy || blocked} className="space-y-5">
            <h3 className="skills-editor-section-title">Thông tin đề nghị</h3>
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="field-label mb-2 block" htmlFor="self-skill-level">
                  Mức đề nghị
                </label>
                <select
                  id="self-skill-level"
                  autoFocus
                  className="field w-full"
                  value={draft.level}
                  onChange={(event) => change("level", event.target.value as SkillLevel)}
                >
                  {Object.entries(skillLevels).map(([value, label]) => (
                    <option key={value} value={value}>
                      {label}
                    </option>
                  ))}
                </select>
                <div className="mt-2">
                  <ServerSkillRubric />
                </div>
              </div>
              <div>
                <label className="field-label mb-2 block" htmlFor="self-skill-years">
                  Số năm kinh nghiệm
                </label>
                <input
                  id="self-skill-years"
                  className="field w-full"
                  inputMode="decimal"
                  value={draft.years}
                  onChange={(event) => change("years", event.target.value)}
                  aria-describedby="skill-years-hint"
                />
                <p id="skill-years-hint" className="mt-2 text-xs text-muted-foreground">
                  Nhập từ 0 đến 60 năm, tối đa một chữ số thập phân. Để trống nếu chưa cung cấp; 0
                  là chưa có kinh nghiệm.
                </p>
              </div>
            </div>
            <div>
              <label className="field-label mb-2 block" htmlFor="self-skill-note">
                Ghi chú
              </label>
              <textarea
                id="self-skill-note"
                className="field min-h-24 w-full"
                value={draft.note}
                onChange={(event) => change("note", event.target.value)}
              />
              <p className="mt-2 text-xs text-muted-foreground">
                Ghi chú mới hoặc đã sửa tối đa 2000 ký tự. Ghi chú cũ không sửa được giữ nguyên.
              </p>
            </div>
            <h3 className="skills-editor-section-title skills-editor-divider">
              Giải trình và minh chứng
            </h3>
            <div>
              <label className="field-label mb-2 block" htmlFor="self-skill-explanation">
                Giải trình <span className="text-warning">*</span>
              </label>
              <textarea
                id="self-skill-explanation"
                className="field min-h-28 w-full"
                value={draft.explanation}
                aria-required="true"
                onChange={(event) => change("explanation", event.target.value)}
              />
              <p className="mt-2 text-xs text-muted-foreground">
                {[...trimSkillText(draft.explanation)].length}/2000 ký tự. Nêu phần đóng góp và căn
                cứ cho mức đề nghị.
              </p>
            </div>
            <div>
              <label className="field-label mb-2 block" htmlFor="self-skill-evidence">
                Minh chứng tham khảo (không bắt buộc)
              </label>
              <textarea
                id="self-skill-evidence"
                className="field min-h-24 w-full"
                value={draft.externalEvidence}
                onChange={(event) => change("externalEvidence", event.target.value)}
              />
              <p className="mt-2 text-xs text-muted-foreground">
                {[...trimSkillText(draft.externalEvidence)].length}/2000 ký tự. Mô tả công việc, kết
                quả hoặc cung cấp đường dẫn liên quan.
              </p>
            </div>
          </fieldset>
          <p
            id="skill-request-error"
            tabIndex={-1}
            role="alert"
            className="text-sm leading-6 text-warning outline-none"
          >
            {error || message}
          </p>
          <div className="skills-form-actions flex flex-wrap justify-end gap-2">
            <Button variant="outline" disabled={busy} onClick={close}>
              Đóng
            </Button>
            {blocked && (
              <Button disabled={busy} onClick={onReconcile}>
                Tải lịch sử để đối soát
              </Button>
            )}
            {!blocked && (
              <Button type="submit" disabled={busy}>
                {submitLabel}
              </Button>
            )}
          </div>
        </form>
      </Dialog>
      <Dialog
        open={discard}
        alert
        title="Bỏ nội dung chưa gửi?"
        description="Nội dung vừa nhập sẽ được bỏ; năng lực chính thức giữ nguyên."
        onOpenChange={setDiscard}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          requestAnimationFrame(() => document.getElementById("self-skill-level")?.focus())
        }}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setDiscard(false)}>
            Tiếp tục nhập
          </Button>
          <Button onClick={onClose}>Bỏ nội dung</Button>
        </div>
      </Dialog>
    </>
  )
}

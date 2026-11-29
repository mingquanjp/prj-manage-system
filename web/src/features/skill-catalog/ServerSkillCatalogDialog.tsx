import { useState, type RefObject } from "react"
import { Button } from "@/components/ui/button"
import { Dialog } from "@/components/ui/dialog"
import {
  skillCatalogLabels,
  trimCatalogName,
  validCatalogName,
  type SkillCatalogEditor,
  type SkillCatalogKind,
  type SkillCategory,
} from "./skill-catalog-api"

export function ServerSkillCatalogDialog({
  kind,
  editor,
  categories,
  busy,
  mustReload,
  message,
  onSave,
  onClose,
  onReload,
  returnFocus,
}: {
  kind: SkillCatalogKind
  editor: SkillCatalogEditor
  categories: SkillCategory[]
  busy: boolean
  mustReload: boolean
  message: string
  onSave: (name: string, categoryId?: number) => Promise<void>
  onClose: () => void
  onReload: () => void
  returnFocus: RefObject<HTMLElement | null>
}) {
  let originalName = "",
    originalCategory = ""
  if (editor.action !== "create") {
    originalName = editor.entry.name
    if ("category" in editor.entry) originalCategory = String(editor.entry.category.id)
  }
  const [name, setName] = useState(originalName)
  const [categoryId, setCategoryId] = useState(originalCategory)
  const [error, setError] = useState("")
  const [discard, setDiscard] = useState(false)
  const deleting = editor.action === "delete"
  const dirty = !deleting && (name !== originalName || categoryId !== originalCategory)
  let actionLabel = "Thêm"
  if (editor.action === "update") actionLabel = "Sửa"
  if (deleting) actionLabel = "Xóa"
  let saveLabel = "Lưu"
  if (deleting) saveLabel = "Xóa mục"
  if (busy) saveLabel = "Đang lưu…"
  function close() {
    if (busy) return
    if (dirty && !mustReload) setDiscard(true)
    else onClose()
  }
  return (
    <>
      <Dialog
        open
        title={`${actionLabel} ${skillCatalogLabels[kind].toLowerCase()}`}
        description="Định danh và các liên kết được giữ khi sửa tên hoặc nhóm. Chỉ sửa cách viết, tổ chức; kỹ năng khác về bản chất cần tạo mục mới."
        onOpenChange={(open) => {
          if (!open) close()
        }}
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          if (returnFocus.current?.isConnected) returnFocus.current.focus()
          else document.getElementById("skill-catalog-heading")?.focus()
        }}
      >
        <form
          className="space-y-5"
          onSubmit={async (event) => {
            event.preventDefault()
            if (busy || mustReload) return
            if (!deleting && (!validCatalogName(name) || (kind === "skills" && !categoryId))) {
              setError(
                "Nhập tên từ 1 đến 100 ký tự sau khi bỏ khoảng trắng đầu/cuối và chọn nhóm cho kỹ năng.",
              )
              let field = "server-skill-name"
              if (validCatalogName(name) && kind === "skills" && !categoryId)
                field = "server-skill-category"
              document.getElementById(field)?.focus()
              return
            }
            setError("")
            let selectedCategory: number | undefined
            if (categoryId) selectedCategory = Number(categoryId)
            await onSave(trimCatalogName(name), selectedCategory)
          }}
        >
          {deleting && (
            <p className="break-words text-sm leading-6">
              Xóa “{originalName}”? Mục còn được sử dụng sẽ không bị xóa.
            </p>
          )}
          {!deleting && (
            <>
              <div>
                <label className="field-label mb-2 block" htmlFor="server-skill-name">
                  Tên {skillCatalogLabels[kind].toLowerCase()}
                </label>
                <input
                  id="server-skill-name"
                  autoFocus
                  className="field w-full"
                  value={name}
                  disabled={busy || mustReload}
                  aria-required="true"
                  aria-describedby="skill-name-hint skill-form-error"
                  aria-invalid={Boolean(error)}
                  onChange={(event) => {
                    setName(event.target.value)
                    setError("")
                  }}
                />
                <p id="skill-name-hint" className="mt-2 text-xs text-muted-foreground">
                  {[...trimCatalogName(name)].length}/100 ký tự sau khi bỏ khoảng trắng đầu/cuối.
                  Không trùng tên trong cùng danh mục.
                </p>
              </div>
              {kind === "skills" && (
                <div>
                  <label className="field-label mb-2 block" htmlFor="server-skill-category">
                    Nhóm kỹ năng
                  </label>
                  <select
                    id="server-skill-category"
                    className="field w-full"
                    value={categoryId}
                    disabled={busy || mustReload}
                    aria-required="true"
                    onChange={(event) => {
                      setCategoryId(event.target.value)
                      setError("")
                    }}
                  >
                    <option value="">Chọn nhóm kỹ năng</option>
                    {categories.map((category) => (
                      <option key={category.id} value={category.id}>
                        {category.name}
                      </option>
                    ))}
                  </select>
                  {!categories.length && (
                    <p className="mt-2 text-sm text-muted-foreground">
                      Hãy tạo nhóm kỹ năng trước khi thêm kỹ năng.
                    </p>
                  )}
                </div>
              )}
            </>
          )}
          <p id="skill-form-error" role="alert" className="text-sm leading-6 text-warning">
            {error || message}
          </p>
          <div className="flex flex-wrap justify-end gap-2">
            <Button variant="outline" disabled={busy} onClick={close}>
              Hủy
            </Button>
            {mustReload && (
              <Button disabled={busy} onClick={onReload}>
                Tải lại để đối soát
              </Button>
            )}
            {!mustReload && (
              <Button type="submit" disabled={busy}>
                {saveLabel}
              </Button>
            )}
          </div>
        </form>
      </Dialog>
      <Dialog
        open={discard}
        title="Bỏ thay đổi chưa lưu?"
        description="Danh mục vẫn giữ nguyên nếu bạn bỏ nội dung vừa nhập."
        onOpenChange={setDiscard}
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="outline" onClick={() => setDiscard(false)}>
            Tiếp tục chỉnh sửa
          </Button>
          <Button onClick={onClose}>Bỏ thay đổi</Button>
        </div>
      </Dialog>
    </>
  )
}

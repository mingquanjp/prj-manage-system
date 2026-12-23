import { useEffect } from "react"
import { useBeforeUnload, useBlocker } from "react-router"

export function TaskDraftNavigationGuard({ dirty }: { dirty: boolean }) {
  // Link và nút trong màn đã xác nhận nháp; POP cần chặn riêng trước khi router bỏ màn.
  const blocker = useBlocker(({ historyAction }) => dirty && historyAction === "POP")
  useEffect(() => {
    if (blocker.state !== "blocked") return
    if (window.confirm("Bỏ nội dung chưa lưu hoặc kết quả chưa đối soát để quay lại?"))
      blocker.proceed()
    else blocker.reset()
  }, [blocker])
  useBeforeUnload((event) => {
    if (!dirty) return
    event.preventDefault()
    event.returnValue = ""
  })
  return null
}

import {
  CheckCircledIcon,
  Cross2Icon,
  ExclamationTriangleIcon,
  InfoCircledIcon,
} from "@radix-ui/react-icons"
import { useEffect, useState } from "react"
import "./feedback.css"

export function FeedbackMessage({
  message,
  tone = "error",
}: {
  message: string
  tone?: "error" | "warning" | "info"
}) {
  if (!message) return null
  let role = "alert"
  let icon = <ExclamationTriangleIcon aria-hidden="true" />
  if (tone === "info") {
    role = "status"
    icon = <InfoCircledIcon aria-hidden="true" />
  }
  return (
    <div role={role} className="feedback-message" data-tone={tone}>
      {icon}
      <p>{message}</p>
    </div>
  )
}

function SuccessToastContent({ message, onDismiss }: { message: string; onDismiss: () => void }) {
  const [paused, setPaused] = useState(false)
  useEffect(() => {
    if (paused) return
    const timer = window.setTimeout(onDismiss, 8000)
    return () => window.clearTimeout(timer)
  }, [message, onDismiss, paused])
  return (
    <div
      className="success-toast"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocusCapture={() => setPaused(true)}
      onBlurCapture={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) setPaused(false)
      }}
    >
      <div role="status" aria-live="polite" className="success-toast-content">
        <CheckCircledIcon aria-hidden="true" />
        <p>{message}</p>
      </div>
      <button
        type="button"
        className="success-toast-close"
        aria-label="Đóng thông báo thành công"
        onClick={onDismiss}
      >
        <Cross2Icon aria-hidden="true" />
      </button>
    </div>
  )
}

/** Chỉ dùng cho kết quả đã xác nhận thành công; lỗi cần xử lý phải giữ tại vùng thao tác. */
export function SuccessToast({ message, onDismiss }: { message: string; onDismiss: () => void }) {
  if (!message) return null
  // Mỗi thông báo mới phải bỏ trạng thái hover/focus và bộ đếm của thông báo trước.
  return <SuccessToastContent key={message} message={message} onDismiss={onDismiss} />
}

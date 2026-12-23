import { Button } from "@/components/ui/button"
import { FeedbackMessage } from "@/components/feedback/FeedbackMessage"
import type { SubmissionPage } from "./task-execution-api"

export function ServerSubmissionHistory({
  page,
  loading,
  message,
  selectedId,
  onPage,
  onSelect,
}: {
  page?: SubmissionPage
  loading: boolean
  message: string
  selectedId?: number
  onPage: (page: number) => void
  onSelect: (id: number) => void
}) {
  return (
    <section aria-label="Lịch sử nộp kết quả" className="space-y-3">
      <h3 className="section-title">Các lần nộp</h3>
      {loading && <p role="status">Đang tải các lần nộp…</p>}
      <FeedbackMessage message={message} />
      {!loading && page?.items.length === 0 && (
        <p className="text-sm text-muted-foreground">Chưa có lần nộp kết quả.</p>
      )}
      {page && page.items.length > 0 && (
        <>
          <ol className="space-y-2">
            {page.items.map((row) => {
              let label = "Chờ nghiệm thu"
              if (row.review?.result === "ACCEPTED") label = "Đã nghiệm thu"
              else if (row.review?.result === "REJECTED") label = "Yêu cầu chỉnh sửa"
              return (
                <li key={row.submission_id}>
                  <button
                    type="button"
                    className="w-full rounded-lg border border-border p-3 text-left text-sm hover:bg-accent focus-visible:outline-2 focus-visible:outline-primary"
                    aria-pressed={row.submission_id === selectedId}
                    onClick={() => onSelect(row.submission_id)}
                  >
                    <span className="font-medium">
                      Lần nộp #{row.submission_id} · {label}
                    </span>
                    <span className="mt-1 block text-xs text-muted-foreground">
                      {new Date(row.submitted_at).toLocaleString("vi-VN")}
                    </span>
                  </button>
                </li>
              )
            })}
          </ol>
          <div className="flex flex-wrap items-center gap-2 text-sm">
            <span>
              Trang {page.page} · {page.total} lần nộp
            </span>
            <Button
              size="sm"
              variant="outline"
              disabled={loading || page.page <= 1}
              onClick={() => onPage(page.page - 1)}
            >
              Trang trước
            </Button>
            <Button
              size="sm"
              variant="outline"
              disabled={loading || page.page * page.page_size >= page.total}
              onClick={() => onPage(page.page + 1)}
            >
              Trang sau
            </Button>
          </div>
        </>
      )}
    </section>
  )
}

import { skillLevels } from "../skills/skill-requests-api"
import type { SubmissionDetail } from "./task-execution-api"

export function ServerSubmissionDetail({
  detail,
  showSpec = true,
}: {
  detail: SubmissionDetail
  showSpec?: boolean
}) {
  let result = "Chờ nghiệm thu"
  if (detail.review?.result === "ACCEPTED") result = "Đã nghiệm thu"
  else if (detail.review?.result === "REJECTED") result = "Yêu cầu chỉnh sửa"
  const logs = detail.log_snapshot.logs
  return (
    <section
      aria-label={`Chi tiết lần nộp ${detail.submission_id}`}
      className="min-w-0 space-y-5 break-words text-sm"
    >
      <header>
        <h3 className="section-title">
          Lần nộp #{detail.submission_id} · {result}
        </h3>
        <p className="mt-2 text-muted-foreground">
          {detail.submitted_by.fullname} · {detail.submitted_by.employee_code}
        </p>
        <p className="mt-1 text-muted-foreground">Lượt giao #{detail.assignment_id}</p>
        <p className="mt-1 text-muted-foreground">
          {new Date(detail.submitted_at).toLocaleString("vi-VN")}
        </p>
      </header>
      {showSpec && (
        <section className="space-y-3 rounded-lg border border-border p-4">
          <h4 className="font-medium">Đặc tả và tiêu chí đã khóa</h4>
          <p className="whitespace-pre-wrap">{detail.spec.description}</p>
          <div>
            <h5 className="font-medium">Tiêu chí nghiệm thu</h5>
            <p className="mt-1 whitespace-pre-wrap">{detail.spec.acceptance_criteria}</p>
          </div>
          <p>Ước lượng: {detail.spec.estimate_hours} giờ</p>
          <ul className="space-y-1">
            {detail.spec.requirements.map((row) => (
              <li key={row.skill_id}>
                {row.skill_name} · {skillLevels[row.required_level]} · Trọng số {row.weight}
                {row.is_mandatory && " · Bắt buộc"}
              </li>
            ))}
          </ul>
        </section>
      )}
      <section>
        <h4 className="font-medium">Tóm tắt kết quả</h4>
        <p className="mt-2 whitespace-pre-wrap">{detail.result_summary}</p>
      </section>
      {detail.evidence_links.length > 0 && (
        <section>
          <h4 className="font-medium">Minh chứng</h4>
          <ul className="mt-2 space-y-2">
            {detail.evidence_links.map((link, index) => (
              <li key={`${index}:${link}`}>
                <a
                  href={link}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="break-all text-primary underline"
                >
                  {link}
                </a>
              </li>
            ))}
          </ul>
        </section>
      )}
      <section className="rounded-lg border border-border p-4">
        <h4 className="font-medium">Nhật ký tại lần nộp</h4>
        {logs.length === 0 && (
          <p className="mt-2 text-muted-foreground">Chưa có thời gian ghi nhận.</p>
        )}
        {logs.length > 0 && (
          <ul className="mt-2 space-y-3">
            {logs.map((log) => (
              <li key={log.timelog_id}>
                <p>
                  {log.work_date} · {log.duration_minutes} phút
                </p>
                <p className="mt-1 whitespace-pre-wrap">{log.description}</p>
                {log.over_daily_limit_reason && (
                  <p className="mt-1 whitespace-pre-wrap text-muted-foreground">
                    Lý do vượt giới hạn ngày: {log.over_daily_limit_reason}
                  </p>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>
      {detail.review && (
        <section className="rounded-lg border border-border p-4">
          <h4 className="font-medium">Kết luận: {result}</h4>
          <p className="mt-2">
            {detail.review.reviewed_by.fullname} · {detail.review.reviewed_by.employee_code}
          </p>
          <p className="mt-1 text-muted-foreground">
            {new Date(detail.review.reviewed_at).toLocaleString("vi-VN")}
          </p>
          {detail.review.comment && (
            <p className="mt-3 whitespace-pre-wrap">{detail.review.comment}</p>
          )}
        </section>
      )}
    </section>
  )
}

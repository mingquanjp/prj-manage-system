import {
  skillLevels,
  skillStatuses,
  type SkillRequestDetail,
  type SkillValues,
} from "./skill-requests-api"

export function ServerSkillValues({ values }: { values: SkillValues | null }) {
  if (values === null)
    return <p className="text-sm text-muted-foreground">Chưa có năng lực chính thức.</p>
  let years = "Chưa cung cấp"
  if (values.years_experience !== null) years = `${values.years_experience} năm`
  return (
    <div className="space-y-2 text-sm leading-6">
      <p className="font-medium">{skillLevels[values.proficiency_level]}</p>
      <p>{years}</p>
      {values.note !== null && <p className="whitespace-pre-wrap break-words">{values.note}</p>}
    </div>
  )
}
export function ServerSkillRubric() {
  return (
    <details className="rounded-lg border border-border bg-muted/30 p-3 text-sm leading-6">
      <summary className="cursor-pointer font-medium">Xem hướng dẫn các mức kỹ năng</summary>
      <ul className="mt-2 space-y-1">
        <li>
          <strong>Cơ bản:</strong> Làm việc cơ bản khi có hướng dẫn.
        </li>
        <li>
          <strong>Trung cấp:</strong> Tự làm việc thường gặp, biết khi nào cần hỗ trợ.
        </li>
        <li>
          <strong>Nâng cao:</strong> Xử lý việc phức tạp, giải thích lựa chọn và giải quyết phát
          sinh.
        </li>
        <li>
          <strong>Chuyên gia:</strong> Định hướng giải pháp, xử lý vấn đề khó và hỗ trợ người khác.
        </li>
      </ul>
      <p className="mt-2 text-muted-foreground">
        Số năm là thông tin tham khảo, không tự quyết định mức kỹ năng.
      </p>
    </details>
  )
}
export function ServerSkillRequestDetails({ detail }: { detail: SkillRequestDetail }) {
  let operation = "Thêm kỹ năng"
  if (detail.operation === "UPDATE") operation = "Điều chỉnh"
  return (
    <div className="space-y-5 text-sm leading-6">
      <div>
        <h2 className="section-title mb-2">
          {detail.skill.name} · {operation}
        </h2>
        <p className="font-medium">
          {detail.employee.fullname} · {detail.employee.employee_code}
        </p>
        <p className="text-muted-foreground">
          {detail.employee.position.name} · {detail.skill.category.name}
        </p>
        <p className="mt-1">
          {skillStatuses[detail.status]} · Gửi{" "}
          {new Date(detail.requested_at).toLocaleString("vi-VN")}
        </p>
        <p className="text-xs text-muted-foreground">Mã người gửi: {detail.requested_by}</p>
      </div>
      <div className="grid gap-4 sm:grid-cols-3">
        <section className="min-w-0 rounded-lg border border-border p-3">
          <h3 className="field-label mb-2">Nền khi gửi</h3>
          <ServerSkillValues values={detail.before_values} />
        </section>
        <section className="min-w-0 rounded-lg border border-primary/30 bg-primary/5 p-3">
          <h3 className="field-label mb-2">Nội dung đề nghị</h3>
          <ServerSkillValues values={detail.proposed_values} />
        </section>
        <section className="min-w-0 rounded-lg border border-border p-3">
          <h3 className="field-label mb-2">Hiện hành</h3>
          <ServerSkillValues values={detail.current_values} />
        </section>
      </div>
      <section>
        <h3 className="field-label mb-2">Giải trình</h3>
        <p className="whitespace-pre-wrap break-words">{detail.explanation}</p>
      </section>
      {detail.external_evidence !== null && (
        <section>
          <h3 className="field-label mb-2">Căn cứ ngoài hệ thống</h3>
          <p className="whitespace-pre-wrap break-words">{detail.external_evidence}</p>
        </section>
      )}
      {detail.resolved_at !== null && (
        <section className="rounded-lg border border-border p-3">
          <h3 className="field-label mb-2">Kết quả xử lý</h3>
          <p>
            Mã người xử lý: {detail.resolved_by} ·{" "}
            {new Date(detail.resolved_at).toLocaleString("vi-VN")}
          </p>
          <p className="mt-2 whitespace-pre-wrap break-words">{detail.decision_reason}</p>
          {detail.expert_opinion !== null && (
            <p className="mt-2 whitespace-pre-wrap break-words">
              <strong>Ý kiến chuyên môn: </strong>
              {detail.expert_opinion}
            </p>
          )}
        </section>
      )}
      <ServerSkillRubric />
    </div>
  )
}

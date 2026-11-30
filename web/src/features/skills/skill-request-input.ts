import {
  normalizeYears,
  trimSkillText,
  validSkillText,
  validateSkillSubmit,
  type SkillLevel,
  type SkillValues,
  type SubmitSkillInput,
} from "./skill-requests-api.ts"
export type SkillDraft = {
  level: SkillLevel
  years: string
  note: string
  explanation: string
  externalEvidence: string
}
export function initialSkillDraft(before: SkillValues | null): SkillDraft {
  if (before)
    return {
      level: before.proficiency_level,
      years: before.years_experience ?? "",
      note: before.note ?? "",
      explanation: "",
      externalEvidence: "",
    }
  return { level: "BASIC", years: "", note: "", explanation: "", externalEvidence: "" }
}
export function prepareSkillSubmit(
  skillId: number,
  before: SkillValues | null,
  draft: SkillDraft,
): SubmitSkillInput {
  const years = normalizeYears(draft.years)
  if (years === undefined)
    throw new Error(
      "Số năm cần từ 0 đến 60, tối đa một chữ số thập phân; để trống nếu chưa cung cấp.",
    )
  for (const value of [draft.note, draft.explanation, draft.externalEvidence]) {
    if (!validSkillText(value))
      throw new Error("Văn bản không được chứa ký tự NUL hoặc Unicode không hợp lệ.")
  }
  let note: string | null = trimSkillText(draft.note)
  if (note === "") note = null
  // Note không sửa phải giữ raw legacy; chỉnh mức hoặc số năm không làm thay nội dung ghi chú.
  if (before && draft.note === (before.note ?? "")) note = before.note
  const explanation = trimSkillText(draft.explanation)
  let externalEvidence: string | null = trimSkillText(draft.externalEvidence)
  if (externalEvidence === "") externalEvidence = null
  const input: SubmitSkillInput = {
    skill_id: skillId,
    expected_before_values: before,
    proposed_values: { proficiency_level: draft.level, years_experience: years, note },
    explanation,
    external_evidence: externalEvidence,
  }
  if (!explanation || [...explanation].length > 2000)
    throw new Error("Giải trình cần từ 1 đến 2000 ký tự sau khi bỏ khoảng trắng đầu/cuối.")
  if (externalEvidence !== null && [...externalEvidence].length > 2000)
    throw new Error("Căn cứ ngoài hệ thống tối đa 2000 ký tự.")
  if (!(before && note === before.note) && note !== null && [...note].length > 2000)
    throw new Error("Ghi chú mới hoặc đã sửa tối đa 2000 ký tự.")
  if (new TextEncoder().encode(JSON.stringify(input)).length > 65536)
    throw new Error("Dữ liệu vượt 64 KiB. Không cắt dữ liệu nền; cần kiểm tra lại dữ liệu.")
  if (!validateSkillSubmit(input))
    throw new Error(
      "Nội dung đề nghị chưa thay đổi năng lực chính thức hoặc có trường chưa hợp lệ.",
    )
  return input
}

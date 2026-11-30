import test from "node:test"
import assert from "node:assert/strict"
import { initialSkillDraft, prepareSkillSubmit } from "./skill-request-input.ts"
import { normalizeYears, trimSkillText, type SkillValues } from "./skill-requests-api.ts"
test("years text không làm tròn, không float và phân biệt null với0", () => {
  for (const [raw, expected] of [
    ["", null],
    ["0", "0.0"],
    ["0.0", "0.0"],
    ["59.9", "59.9"],
    ["60", "60.0"],
    ["60.0", "60.0"],
    ["12", "12.0"],
  ])
    assert.equal(normalizeYears(raw as string), expected)
  for (const raw of [
    "00",
    "01.2",
    "-1",
    "1000",
    "60.1",
    "61",
    "999.9",
    "1.23",
    "1e2",
    " 1",
    ".5",
    "1.",
    "NaN",
    "Infinity",
    "1,5",
  ])
    assert.equal(normalizeYears(raw), undefined)
  const draft = { ...initialSkillDraft(null), years: "0", explanation: "Căn cứ" }
  assert.equal(prepareSkillSubmit(6, null, draft).proposed_values.years_experience, "0.0")
  assert.equal(
    prepareSkillSubmit(6, null, { ...draft, years: "" }).proposed_values.years_experience,
    null,
  )
})
test("năm lịch sử vẫn giữ trong before; đề nghị mới phải về khoảng 0–60", () => {
  const before: SkillValues = {
    proficiency_level: "BASIC",
    years_experience: "999.9",
    note: "  Ghi chú cũ  ",
  }
  const draft = { ...initialSkillDraft(before), explanation: "Điều chỉnh số năm thực tế" }
  assert.equal(draft.years, "999.9")
  assert.throws(() => prepareSkillSubmit(6, before, draft), /0 đến 60/)
  const input = prepareSkillSubmit(6, before, { ...draft, years: "60" })
  assert.equal(input.expected_before_values?.years_experience, "999.9")
  assert.equal(input.proposed_values.years_experience, "60.0")
  assert.equal(input.proposed_values.note, before.note)
  assert.equal(before.years_experience, "999.9")
})
test("UPDATE ghi chú legacy nguyên vẹn; sửa ghi chú mới trim Unicode và áp max, no-op bị chặn", () => {
  const before: SkillValues = {
    proficiency_level: "BASIC",
    years_experience: null,
    note: " \u0085" + "x".repeat(2100) + "\u2003 ",
  }
  const draft = {
    ...initialSkillDraft(before),
    level: "ADVANCED" as const,
    explanation: "\u0085 Căn cứ \u2003",
  }
  const input = prepareSkillSubmit(6, before, draft)
  assert.equal(input.expected_before_values, before)
  assert.equal(input.proposed_values.note, before.note)
  assert.equal(input.explanation, "Căn cứ")
  assert.throws(() => prepareSkillSubmit(6, before, { ...draft, note: before.note + "y" }), /2000/)
  assert.equal(
    prepareSkillSubmit(6, before, { ...draft, note: "\u0085 Ghi chú \u2003" }).proposed_values.note,
    "Ghi chú",
  )
  assert.equal(
    prepareSkillSubmit(6, before, { ...draft, note: "\u2003" }).proposed_values.note,
    null,
  )
  assert.throws(
    () => prepareSkillSubmit(6, before, { ...initialSkillDraft(before), explanation: "Căn cứ" }),
    /chưa thay đổi/,
  )
  assert.equal(trimSkillText("\uFEFFx\uFEFF"), "\uFEFFx\uFEFF")
})
test("Unicode code point, NUL/surrogate và byte body tính trước POST, không cắt note nền", () => {
  const draft = { ...initialSkillDraft(null), explanation: "😀".repeat(2000) }
  assert.equal(prepareSkillSubmit(6, null, draft).explanation, draft.explanation)
  assert.throws(
    () => prepareSkillSubmit(6, null, { ...draft, explanation: draft.explanation + "x" }),
    /2000/,
  )
  for (const value of ["\0", "\ud800"])
    assert.throws(
      () => prepareSkillSubmit(6, null, { ...draft, externalEvidence: value }),
      /Unicode/,
    )
  const before: SkillValues = {
    proficiency_level: "BASIC",
    years_experience: null,
    note: "😀".repeat(8200),
  }
  assert.throws(
    () =>
      prepareSkillSubmit(6, before, {
        ...initialSkillDraft(before),
        level: "EXPERT",
        explanation: "Căn cứ",
      }),
    /64 KiB/,
  )
  assert.equal(before.note?.length, 16400)
})

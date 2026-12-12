package manualassignment

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func TestSpecFingerprintCanonicalFields(t *testing.T) {
	spec := Spec{ProjectID: 2, TaskID: 7, TaskGroupID: 3, TaskCode: "T-01", TaskName: "Công việc", AcceptanceCriteria: "Đủ đầu ra", EstimateHours: "1.50", Priority: "MEDIUM", Requirements: []Requirement{
		{SkillID: 9, SkillName: "Nhãn 9", RequiredLevel: "BASIC", Weight: 1, IsMandatory: false},
		{SkillID: 4, SkillName: "Nhãn 4", RequiredLevel: "ADVANCED", Weight: 5, IsMandatory: true},
	}}
	// Vector cố định theo SQL plan; không dựng expected bằng chính hàm serialize đang kiểm.
	canonical := `[1,2,7,3,"T-01","Công việc",null,"Đủ đầu ra","1.50","MEDIUM",null,null,[[4,"ADVANCED",5,true],[9,"BASIC",1,false]]]`
	digest := sha256.Sum256([]byte(canonical))
	want := hex.EncodeToString(digest[:])
	if got := SpecFingerprint(spec); got != want {
		t.Fatal("fingerprint khác vector canonical")
	}
	if spec.Requirements[0].SkillID != 9 {
		t.Fatal("hash đổi thứ tự dữ liệu caller")
	}
	spec.Requirements[0], spec.Requirements[1] = spec.Requirements[1], spec.Requirements[0]
	spec.Requirements[0].SkillName = "Tên mới"
	if SpecFingerprint(spec) != want {
		t.Fatal("thứ tự hoặc nhãn làm stale giả")
	}
	spec.Requirements[0].IsMandatory = false
	if SpecFingerprint(spec) == want {
		t.Fatal("thay mandatory không đổi fingerprint")
	}
}

func TestSkillFingerprintIncludesAbsenceAndIgnoresYears(t *testing.T) {
	level := "INTERMEDIATE"
	years := "999.9"
	matches := []SkillMatch{{SkillID: 9, OfficialLevel: &level, YearsExperience: &years}, {SkillID: 4, OfficialLevel: nil}}
	canonical := `[1,7,11,[[4,null],[9,"INTERMEDIATE"]]]`
	digest := sha256.Sum256([]byte(canonical))
	want := hex.EncodeToString(digest[:])
	if SkillFingerprint(7, 11, matches) != want {
		t.Fatal("absence hoặc thứ tự skill sai")
	}
	matches[0].YearsExperience = nil
	matches[0].SkillName = "Tên mới"
	if SkillFingerprint(7, 11, matches) != want {
		t.Fatal("years/nhãn làm stale giả")
	}
	basic := "BASIC"
	matches[1].OfficialLevel = &basic
	if SkillFingerprint(7, 11, matches) == want {
		t.Fatal("absence bị coi bằng BASIC")
	}
	if SkillFingerprint(8, 11, matches) == SkillFingerprint(7, 11, matches) || SkillFingerprint(7, 12, matches) == SkillFingerprint(7, 11, matches) {
		t.Fatal("fingerprint thiếu task hoặc employee")
	}
}

func TestNormalizeItemsReasonAfterUnicodeTrim(t *testing.T) {
	raw := "\u3000" + strings.Repeat("ế", 2000) + "\u00a0"
	base := DraftItem{TaskID: 1, EmployeeID: 2, SpecFingerprint: strings.Repeat("a", 64), SkillFingerprint: strings.Repeat("b", 64), AdjustReason: &raw}
	normalized, err := NormalizeItems([]DraftItem{base})
	if err != nil || normalized[0].AdjustReason == nil || *normalized[0].AdjustReason != strings.Repeat("ế", 2000) {
		t.Fatal("biên 2000 sau trim bị từ chối")
	}
	if *base.AdjustReason != raw {
		t.Fatal("chuẩn hóa đổi nháp caller")
	}
	for _, invalid := range []string{"", "\u3000\u00a0", strings.Repeat("ế", 2001), "lý do\x00", string([]byte{0xff})} {
		item := base
		item.AdjustReason = &invalid
		if _, err = NormalizeItems([]DraftItem{item}); !errors.Is(err, ErrValidation) {
			t.Fatal("lý do sai được nhận")
		}
	}
	base.AdjustReason = nil
	if _, err = NormalizeItems([]DraftItem{base}); err != nil {
		t.Fatal("thiếu reason phải dành cho kiểm mandatory, preview còn được cảnh báo")
	}
}

func TestRequiresOverrideOnlyMandatory(t *testing.T) {
	if RequiresOverride([]SkillMatch{{IsMandatory: false, MeetsLevel: false}, {IsMandatory: true, MeetsLevel: true}}) {
		t.Fatal("optional thiếu mức bắt buộc override")
	}
	if !RequiresOverride([]SkillMatch{{IsMandatory: true, OfficialLevel: nil, MeetsLevel: false}}) {
		t.Fatal("mandatory absence thiếu cảnh báo")
	}
}

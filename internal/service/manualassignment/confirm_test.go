package manualassignment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func confirmInput() ConfirmInput {
	return ConfirmInput{ActorID: 12, ProjectID: 4, Key: "11111111-1111-4111-8111-111111111111", Items: []DraftItem{{TaskID: 8, EmployeeID: 25, SpecFingerprint: strings.Repeat("a", 64), SkillFingerprint: strings.Repeat("b", 64)}}}
}
func TestConfirmCanonicalPayloadAndIdentity(t *testing.T) {
	in := confirmInput()
	reason := "\u3000Lý do ngoại lệ\u00a0"
	in.Items[0].AdjustReason = &reason
	a, e := PrepareConfirm(in)
	if e != nil {
		t.Fatal(e)
	}
	if *a.Input.Items[0].AdjustReason != "Lý do ngoại lệ" || reason != *in.Items[0].AdjustReason {
		t.Fatal("chuẩn hóa làm đổi nháp caller")
	}
	in.Items = append(in.Items, DraftItem{TaskID: 3, EmployeeID: 26, SpecFingerprint: strings.Repeat("c", 64), SkillFingerprint: strings.Repeat("d", 64)})
	a, e = PrepareConfirm(in)
	if e != nil {
		t.Fatal(e)
	}
	in.Items[0], in.Items[1] = in.Items[1], in.Items[0]
	b, e := PrepareConfirm(in)
	if e != nil {
		t.Fatal(e)
	}
	if a.Hash != b.Hash || a.Input.Items[0].TaskID == b.Input.Items[0].TaskID {
		t.Fatal("hash phụ thuộc thứ tự hoặc mất index request")
	}
	reason = "Lý do khác"
	in.Items[1].AdjustReason = &reason
	c, e := PrepareConfirm(in)
	if e != nil || c.Hash == a.Hash {
		t.Fatal("khác lý do không đổi hash")
	}
	in.Items[1].EmployeeID++
	d, _ := PrepareConfirm(in)
	if c.Hash == d.Hash {
		t.Fatal("khác người không đổi hash")
	}
	in.ProjectID++
	e2, _ := PrepareConfirm(in)
	if d.Hash == e2.Hash {
		t.Fatal("khác project không đổi hash")
	}
}
func TestConfirmRejectsWrongKeyAndRedactsInput(t *testing.T) {
	in := confirmInput()
	for _, key := range []string{"", "ABCDEF11-1111-4111-8111-111111111111", "11111111-1111-5111-8111-111111111111", "11111111-1111-4111-7111-111111111111"} {
		in.Key = key
		_, err := PrepareConfirm(in)
		if !errors.Is(err, ErrValidation) {
			t.Fatal("key sai được nhận")
		}
	}
	in = confirmInput()
	reason := "private-adjust-reason"
	in.Items[0].AdjustReason = &reason
	cmd, e := PrepareConfirm(in)
	if e != nil {
		t.Fatal(e)
	}
	for _, value := range []any{in, cmd, ResultQuery{ActorID: 12, ProjectID: 4, Key: in.Key}} {
		for _, s := range []string{fmt.Sprintf("%v", value), fmt.Sprintf("%+v", value), fmt.Sprintf("%#v", value)} {
			if strings.Contains(s, in.Key) || strings.Contains(s, reason) {
				t.Fatal("key hoặc lý do lọt log")
			}
		}
		if _, err := json.Marshal(value); err == nil {
			t.Fatal("input nhạy cảm serialize không kiểm soát")
		}
	}
}

type failedConfirmPort struct {
	called int
	err    error
}

func (p *failedConfirmPort) Confirm(context.Context, ConfirmCommand) (BatchResult, error) {
	p.called++
	return BatchResult{}, p.err
}
func (p *failedConfirmPort) Result(context.Context, ResultQuery) (BatchResult, error) {
	p.called++
	return BatchResult{}, p.err
}
func TestConfirmServiceDoesNotRetryUnknownOutcome(t *testing.T) {
	p := &failedConfirmPort{err: ErrCommitUnknown}
	s := NewConfirmService(p)
	_, e := s.Confirm(t.Context(), confirmInput())
	if !errors.Is(e, ErrCommitUnknown) || p.called != 1 {
		t.Fatal("unknown bị retry hoặc mất phân loại")
	}
	p.err = ErrResultNotFound
	_, e = s.Result(t.Context(), ResultQuery{ActorID: 12, ProjectID: 4, Key: confirmInput().Key})
	if !errors.Is(e, ErrResultNotFound) || p.called != 2 {
		t.Fatal("không tìm thấy bị coi rollback hoặc tự confirm")
	}
	bad := confirmInput()
	bad.ActorID = 0
	_, e = s.Confirm(t.Context(), bad)
	if !errors.Is(e, ErrUnauthenticated) || p.called != 2 {
		t.Fatal("actor sai tới port")
	}
}

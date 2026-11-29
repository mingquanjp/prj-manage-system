package skillchange

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func (f *fakeRepo) Approve(_ context.Context, in DecisionInput) (Detail, error) {
	f.calls++
	f.decisionInput = in
	return f.decision, f.err
}
func (f *fakeRepo) Reject(_ context.Context, in DecisionInput) (Detail, error) {
	f.calls++
	f.decisionInput = in
	return f.decision, f.err
}

func decisionInput() DecisionInput {
	return DecisionInput{ActorID: 8, RequestID: 1, ExpectedVersion: 1, Reason: "Đồng ý", ExpertOpinion: text("Người hướng dẫn: đã quan sát thực hành")}
}

func TestPrepareDecision(t *testing.T) {
	in := decisionInput()
	in.Reason = "\u0085 Lý do \u3000"
	in.ExpertOpinion = text("\u00a0 Ý kiến \u3000")
	got, err := PrepareDecision(in)
	if err != nil || got.Reason != "Lý do" || got.ExpertOpinion == nil || *got.ExpertOpinion != "Ý kiến" {
		t.Fatal("trim Unicode của quyết định sai")
	}
	if in.Reason != "\u0085 Lý do \u3000" || *in.ExpertOpinion != "\u00a0 Ý kiến \u3000" {
		t.Fatal("chuẩn hóa sửa input caller")
	}
	*in.ExpertOpinion = "đổi caller"
	if *got.ExpertOpinion != "Ý kiến" {
		t.Fatal("ý kiến giữ alias caller")
	}
	for _, opinion := range []*string{nil, text("\t\u0085\u3000")} {
		in = decisionInput()
		in.ExpertOpinion = opinion
		got, err = PrepareDecision(in)
		if err != nil || got.ExpertOpinion != nil {
			t.Fatal("ý kiến vắng/trắng phải NULL")
		}
	}
	for _, n := range []int{1, 2000, 2001} {
		in = decisionInput()
		in.Reason = "\u3000" + strings.Repeat("🧑", n) + "\u00a0"
		in.ExpertOpinion = text(in.Reason)
		_, err = PrepareDecision(in)
		if (n <= 2000) != (err == nil) {
			t.Fatal("giới hạn quyết định phải theo code point sau trim")
		}
	}
	in = decisionInput()
	in.ExpectedVersion = math.MaxInt32
	if _, err = PrepareDecision(in); err != nil {
		t.Fatal("MaxInt32 phải hợp lệ")
	}
}

func TestDecisionInputRejectedBeforeRepository(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*DecisionInput)
		want   error
	}{
		{"actor", func(in *DecisionInput) { in.ActorID = 0 }, ErrUnauthenticated},
		{"request", func(in *DecisionInput) { in.RequestID = 0 }, ErrValidation},
		{"version", func(in *DecisionInput) { in.ExpectedVersion = 0 }, ErrValidation},
		{"version overflow", func(in *DecisionInput) { in.ExpectedVersion = math.MaxInt32 + 1 }, ErrValidation},
		{"reason blank", func(in *DecisionInput) { in.Reason = "\u00a0\u3000" }, ErrValidation},
		{"reason NUL", func(in *DecisionInput) { in.Reason = "x\x00" }, ErrValidation},
		{"reason UTF8", func(in *DecisionInput) { in.Reason = "\xff" }, ErrValidation},
		{"reason long", func(in *DecisionInput) { in.Reason = strings.Repeat("ế", 2001) }, ErrValidation},
		{"opinion NUL", func(in *DecisionInput) { in.ExpertOpinion = text("x\x00") }, ErrValidation},
		{"opinion UTF8", func(in *DecisionInput) { in.ExpertOpinion = text("\xff") }, ErrValidation},
		{"opinion long", func(in *DecisionInput) { in.ExpertOpinion = text(strings.Repeat("ế", 2001)) }, ErrValidation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := decisionInput()
			tc.change(&in)
			f := &fakeRepo{}
			s := NewService(f)
			for _, call := range []func(context.Context, DecisionInput) (Detail, error){s.Approve, s.Reject} {
				_, err := call(t.Context(), in)
				if !errors.Is(err, tc.want) || f.calls != 0 {
					t.Fatal("quyết định sai vẫn gọi repository")
				}
			}
		})
	}
}

func decisionDetail(status string) Detail {
	now := time.Now()
	actor := 8
	in := decisionInput()
	return Detail{
		Summary:  Summary{1, Employee{19, "EMP000019", "Nhân viên tổng hợp", Category{1, " Developer "}}, Skill{3, "Go", Category{2, "Ngôn ngữ"}}, "ADD", "MANUAL", status, 1, now},
		Proposed: Values{Level: "BASIC"}, Current: &Values{Level: "BASIC"},
		Explanation: "Giải trình", RequestedBy: 7, ResolvedBy: &actor, ResolvedAt: &now,
		DecisionReason: text(in.Reason), ExpertOpinion: cloneText(in.ExpertOpinion),
	}
}

func TestDecisionServiceProjectionAndNormalization(t *testing.T) {
	for _, status := range []string{"APPROVED", "REJECTED"} {
		t.Run(status, func(t *testing.T) {
			in := decisionInput()
			in.Reason = "\u00a0" + in.Reason + "\u3000"
			in.ExpertOpinion = text(" " + *in.ExpertOpinion + "\n")
			base := decisionDetail(status)
			if status == "REJECTED" {
				base.Current = &Values{Level: "EXPERT", Years: text("0.0")}
			}
			f := &fakeRepo{decision: base}
			s := NewService(f)
			call := s.Approve
			if status == "REJECTED" {
				call = s.Reject
			}
			got, err := call(t.Context(), in)
			if err != nil || !reflect.DeepEqual(got, base) || !reflect.DeepEqual(f.decisionInput, decisionInput()) {
				t.Fatal("quyết định hợp lệ hoặc chuẩn hóa trước port sai")
			}
			for _, change := range []func(*Detail){
				func(d *Detail) { d.RequestID++ },
				func(d *Detail) { d.Version++ },
				func(d *Detail) { d.Status = "PENDING" },
				func(d *Detail) { actor := 9; d.ResolvedBy = &actor },
				func(d *Detail) { d.RequestedBy = 8 },
				func(d *Detail) { d.DecisionReason = text("khác") },
				func(d *Detail) { d.ExpertOpinion = nil },
				func(d *Detail) { d.ResolvedAt = nil },
			} {
				f.decision = base
				change(&f.decision)
				if _, err = call(t.Context(), in); !errors.Is(err, ErrPersistence) {
					t.Fatal("projection quyết định sai được nhận")
				}
			}
			if status == "APPROVED" {
				f.decision = base
				f.decision.Current = nil
				if _, err = call(t.Context(), in); !errors.Is(err, ErrPersistence) {
					t.Fatal("approve không công nhận proposed vẫn thành công")
				}
			}
		})
	}
}

func TestDecisionServiceErrorsDoNotRetry(t *testing.T) {
	for _, want := range []error{ErrAlreadyResolved, ErrStaleRequest, ErrTargetInactive, ErrStale, ErrForbidden, ErrUnauthenticated, ErrPasswordChangeRequired, ErrNotFound, ErrUnavailable, ErrPersistence, errors.Join(ErrCommitUnknown, ErrUnavailable)} {
		for _, approve := range []bool{true, false} {
			f := &fakeRepo{decision: decisionDetail("APPROVED"), err: want}
			s := NewService(f)
			call := s.Approve
			if !approve {
				call = s.Reject
			}
			got, err := call(t.Context(), decisionInput())
			if !errors.Is(err, want) || f.calls != 1 || !reflect.DeepEqual(got, Detail{}) {
				t.Fatal("lỗi bị thay, retry hoặc trả dữ liệu thành công khi có lỗi")
			}
		}
	}
}

func TestDecisionServicePreservesLegacyNote(t *testing.T) {
	raw := "  " + strings.Repeat("ế", 2001) + "\u3000"
	d := decisionDetail("APPROVED")
	d.Operation = "UPDATE"
	d.Before = &Values{Level: "BASIC", Note: &raw}
	d.Proposed = Values{Level: "ADVANCED", Years: text("0.0"), Note: &raw}
	d.Current = &d.Proposed
	f := &fakeRepo{decision: d}
	got, err := NewService(f).Approve(t.Context(), decisionInput())
	if err != nil || got.Before.Note == nil || *got.Before.Note != raw || got.Current.Note == nil || *got.Current.Note != raw || got.Current.Years == nil || *got.Current.Years != "0.0" {
		t.Fatal("approve làm mất note legacy hoặc decimal của proposed")
	}
}

func TestDecisionInputRedaction(t *testing.T) {
	in := decisionInput()
	in.Reason = "reason private"
	in.ExpertOpinion = text("opinion private")
	var log bytes.Buffer
	slog.New(slog.NewJSONHandler(&log, nil)).Info("decision", "input", in)
	all := fmt.Sprintf("%v %+v %#v %s", in, in, in, log.String())
	if strings.Contains(all, in.Reason) || strings.Contains(all, *in.ExpertOpinion) {
		t.Fatal("fmt/log lộ nội dung quyết định")
	}
	if _, err := json.Marshal(in); err == nil {
		t.Fatal("input nội bộ được serialize")
	}
}

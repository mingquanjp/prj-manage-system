package taskexecution

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeTransition(t *testing.T) {
	for _, tc := range []struct {
		action, reason string
		valid          bool
	}{{"START", "", true}, {"RESUME", "", true}, {"START", "x", false}, {"PAUSE", "\u2003 lý do \u2003", true}, {"PAUSE", "\u2003", false}, {"PAUSE", strings.Repeat("ế", 2000), true}, {"PAUSE", strings.Repeat("ế", 2001), false}, {"PAUSE", "\x00", false}, {"PAUSE", string([]byte{255}), false}, {"ACCEPT", "", false}} {
		in := TransitionInput{ActorID: 1, TaskID: 2, ExpectedState: ExpectedState{3, 4}, Reason: tc.reason}
		out, err := NormalizeTransition(in, tc.action)
		if (err == nil) != tc.valid {
			t.Fatalf("%s valid=%v err=%v", tc.action, tc.valid, err)
		}
		if tc.valid && tc.action == "PAUSE" && out.Reason != strings.TrimSpace(tc.reason) {
			t.Fatal("không trim đúng Unicode")
		}
	}
}
func TestContributionQueryBoundaries(t *testing.T) {
	q, err := NormalizeContributionQuery(ContributionQuery{ActorID: 1, Page: 2147483647, PageSize: 100})
	if err != nil || q.Offset() != 214748364600 {
		t.Fatal(q, err)
	}
	for _, q := range []ContributionQuery{{ActorID: 1, Page: -1}, {ActorID: 1, PageSize: 101}, {ActorID: 1, TaskID: -1}, {ActorID: 1, ProjectID: -1}} {
		if _, err := NormalizeContributionQuery(q); !errors.Is(err, ErrValidation) {
			t.Fatal(err)
		}
	}
	if _, err := NormalizeContributionQuery(ContributionQuery{}); !errors.Is(err, ErrUnauthenticated) {
		t.Fatal(err)
	}
}

type transitionStub struct {
	calls   int
	failure error
}

func (r *transitionStub) Transition(context.Context, TransitionInput, string) (TransitionResult, error) {
	r.calls++
	return TransitionResult{}, r.failure
}
func TestTransitionDoesNotRetryUnknown(t *testing.T) {
	r := &transitionStub{failure: ErrCommitUnknown}
	s, _ := NewTransitionService(r)
	_, err := s.Start(t.Context(), TransitionInput{ActorID: 1, TaskID: 2, ExpectedState: ExpectedState{3, 4}})
	if !errors.Is(err, ErrCommitUnknown) || r.calls != 1 {
		t.Fatal(err, r.calls)
	}
	_, err = s.Pause(t.Context(), TransitionInput{})
	if !errors.Is(err, ErrUnauthenticated) || r.calls != 1 {
		t.Fatal("validation đã gọi repository")
	}
}

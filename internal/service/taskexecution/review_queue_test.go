package taskexecution

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeReviewQueue(t *testing.T) {
	q, err := NormalizeReviewQueueQuery(ReviewQueueQuery{ActorID: 1, ProjectID: 2, Query: "\u2003%_\u2003"})
	if err != nil || q.Page != 1 || q.PageSize != 20 || q.Query != "%_" {
		t.Fatal(q, err)
	}
	for _, tc := range []struct {
		text  string
		valid bool
	}{{strings.Repeat("ế", 150), true}, {strings.Repeat("ế", 151), false}, {"\x00", false}, {string([]byte{255}), false}, {"\u2003", true}} {
		_, err := NormalizeReviewQueueQuery(ReviewQueueQuery{ActorID: 1, ProjectID: 2, Query: tc.text})
		if (err == nil) != tc.valid {
			t.Fatal("sai biên query", err)
		}
	}
	for _, q := range []ReviewQueueQuery{{ActorID: 1, ProjectID: 2, Page: -1}, {ActorID: 1, ProjectID: 2, PageSize: 101}, {ActorID: 1, ProjectID: 2, TaskID: -1}, {ActorID: 1, ProjectID: 2147483648}, {ActorID: 1, ProjectID: 2, Page: 2147483648}} {
		if _, err := NormalizeReviewQueueQuery(q); !errors.Is(err, ErrValidation) {
			t.Fatal(err)
		}
	}
}

type reviewQueueStub struct{ calls int }

func (r *reviewQueueStub) ListReviews(context.Context, ReviewQueueQuery) (ReviewQueuePage, error) {
	r.calls++
	return ReviewQueuePage{}, ErrNotFound
}
func TestReviewQueueValidatesBeforePort(t *testing.T) {
	r := &reviewQueueStub{}
	s, _ := NewReviewQueueService(r)
	_, err := s.ListReviews(t.Context(), ReviewQueueQuery{})
	if !errors.Is(err, ErrUnauthenticated) || r.calls != 0 {
		t.Fatal(err, r.calls)
	}
	_, err = s.ListReviews(t.Context(), ReviewQueueQuery{ActorID: 1, ProjectID: 2, Page: 2147483647, PageSize: 100})
	if !errors.Is(err, ErrNotFound) || r.calls != 1 {
		t.Fatal(err, r.calls)
	}
	if _, err = NewReviewQueueService(nil); !errors.Is(err, ErrValidation) {
		t.Fatal(err)
	}
}

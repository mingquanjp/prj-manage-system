package notification

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"
)

type stub struct {
	calls int
	page  Page
	err   error
}

func (s *stub) List(context.Context, ListQuery) (Page, error) { s.calls++; return s.page, s.err }
func (s *stub) MarkRead(context.Context, ReadCommand) error   { s.calls++; return s.err }
func TestValidationBoundariesAndOffset(t *testing.T) {
	r := &stub{}
	s := NewService(r)
	for _, q := range []ListQuery{{ActorID: 0}, {ActorID: 1, Filter: "other"}, {ActorID: 1, Page: -1}, {ActorID: 1, Page: math.MaxInt32 + 1}, {ActorID: 1, PageSize: 101}, {ActorID: 1, PageSize: -1}} {
		if _, e := s.List(t.Context(), q); e == nil {
			t.Fatal("input sai được nhận")
		}
	}
	for _, q := range []ReadCommand{{0, 1}, {1, 0}, {1, math.MaxInt32 + 1}} {
		if s.MarkRead(t.Context(), q) == nil {
			t.Fatal("ID sai được nhận")
		}
	}
	if r.calls != 0 {
		t.Fatal("validation lỗi đã gọi adapter")
	}
	q, e := ValidateList(ListQuery{ActorID: 1})
	if e != nil || q.Filter != "all" || q.Page != 1 || q.PageSize != 20 {
		t.Fatal("default sai")
	}
	q, e = ValidateList(ListQuery{ActorID: 1, Page: math.MaxInt32, PageSize: 100})
	if e != nil || q.Offset() != 214748364600 {
		t.Fatal("offset bị overflow")
	}
}
func TestProjectionFailsClosedAndErrorPreserved(t *testing.T) {
	r := &stub{page: Page{Page: 1, PageSize: 20, Total: 1, UnreadCount: 1, Items: []Item{{ID: 1, Type: "PROFILE_CHANGE_SUBMITTED", ResourceType: "PROFILE_CHANGE_REQUEST", ResourceID: 2, Message: "Có đề nghị hồ sơ.", CreatedAt: time.Now()}}}}
	s := NewService(r)
	if _, e := s.List(t.Context(), ListQuery{ActorID: 1}); e != nil {
		t.Fatal("projection hợp lệ bị chặn")
	}
	r.page.Items[0].Type = "TASK_EVENT"
	if _, e := s.List(t.Context(), ListQuery{ActorID: 1}); !errors.Is(e, ErrPersistence) {
		t.Fatal("loại ngoài phạm vi bị lộ")
	}
	r.err = errors.Join(ErrCommitUnknown, ErrUnavailable)
	if e := s.MarkRead(t.Context(), ReadCommand{1, 1}); !errors.Is(e, ErrCommitUnknown) || !errors.Is(e, ErrUnavailable) {
		t.Fatal("mất kết quả commit chưa rõ")
	}
}

func TestProjectionAcceptsProfileSkillAndTaskTypes(t *testing.T) {
	now := time.Now()
	items := []Item{}
	for _, family := range []string{"PROFILE", "SKILL"} {
		for _, event := range []string{"SUBMITTED", "APPROVED", "REJECTED"} {
			items = append(items, Item{ID: len(items) + 1, Type: family + "_CHANGE_" + event, ResourceType: family + "_CHANGE_REQUEST", ResourceID: 7, Message: "Có cập nhật đề nghị.", CreatedAt: now})
		}
	}
	items = append(items, Item{ID: 7, Type: "TASK_ASSIGNED", ResourceType: "TASK", ResourceID: 9, Message: "Bạn được giao công việc mới.", CreatedAt: now})
	for _, event := range []string{"TASK_SUBMITTED", "TASK_CHANGES_REQUESTED", "TASK_ACCEPTED"} {
		items = append(items, Item{ID: len(items) + 1, Type: event, ResourceType: "TASK_SUBMISSION", ResourceID: 11, Message: "Có kết quả công việc.", CreatedAt: now})
	}
	r := &stub{page: Page{Page: 1, PageSize: 20, Total: 10, UnreadCount: 10, Items: items}}
	p, err := NewService(r).List(t.Context(), ListQuery{ActorID: 1})
	if err != nil || len(p.Items) != 10 || p.Total != 10 || p.UnreadCount != 10 {
		t.Fatal("projection trộn hồ sơ, kỹ năng và công việc bị chặn")
	}
}

func TestProjectionRejectsInvalidTypeResourcePairs(t *testing.T) {
	for _, tc := range []struct{ notificationType, resourceType string }{
		{"PROFILE_CHANGE_SUBMITTED", "SKILL_CHANGE_REQUEST"},
		{"SKILL_CHANGE_APPROVED", "PROFILE_CHANGE_REQUEST"},
		{"SKILL_CHANGE_REJECTED", "EMPLOYEE"},
		{"SKILL_CHANGE_OTHER", "SKILL_CHANGE_REQUEST"},
		{"TASK_EVENT", "SKILL_CHANGE_REQUEST"},
		{"TASK_ASSIGNED", "SKILL_CHANGE_REQUEST"},
		{"TASK_ASSIGNED", "PROFILE_CHANGE_REQUEST"},
		{"TASK_ASSIGNED", "EMPLOYEE"},
		{"SKILL_CHANGE_APPROVED", "TASK"},
		{"TASK_APPROVED", "TASK"},
		{"TASK_SUBMITTED", "TASK"},
		{"TASK_CHANGES_REQUESTED", "PROFILE_CHANGE_REQUEST"},
		{"TASK_ACCEPTED", "SKILL_CHANGE_REQUEST"},
		{"TASK_ASSIGNED", "TASK_SUBMISSION"},
		{"", "SKILL_CHANGE_REQUEST"},
		{"SKILL_CHANGE_SUBMITTED", ""},
	} {
		t.Run(tc.notificationType+"/"+tc.resourceType, func(t *testing.T) {
			r := &stub{page: Page{Page: 1, PageSize: 20, Total: 1, UnreadCount: 1, Items: []Item{{ID: 1, Type: tc.notificationType, ResourceType: tc.resourceType, ResourceID: 7, Message: "Có cập nhật đề nghị.", CreatedAt: time.Now()}}}}
			p, err := NewService(r).List(t.Context(), ListQuery{ActorID: 1})
			if !errors.Is(err, ErrPersistence) || len(p.Items) != 0 {
				t.Fatal("cặp loại và tài nguyên sai không được trả nội dung")
			}
		})
	}
}

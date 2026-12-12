package manualassignment

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type myTasksStub struct {
	calls int
	query MyTaskQuery
	err   error
}

func (p *myTasksStub) ListMyTasks(_ context.Context, q MyTaskQuery) (MyTaskPage, error) {
	p.calls++
	p.query = q
	return MyTaskPage{}, p.err
}
func (p *myTasksStub) MyTask(context.Context, OwnTaskQuery) (MyTaskDetail, error) {
	p.calls++
	return MyTaskDetail{}, p.err
}

func TestMyTaskQueryValidation(t *testing.T) {
	p := &myTasksStub{}
	s, err := NewMyTasksService(p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.ListMyTasks(t.Context(), MyTaskQuery{ActorID: 1, Search: "\u3000Việc%_\\\u00a0"})
	if err != nil || p.query.Page != 1 || p.query.PageSize != 20 || p.query.Search != "Việc%_\\" {
		t.Fatal("mặc định hoặc trim/tìm literal sai")
	}
	for _, q := range []MyTaskQuery{
		{ActorID: 1, Page: -1}, {ActorID: 1, PageSize: 101}, {ActorID: 1, ProjectID: -1}, {ActorID: 1, Status: "DONE"},
		{ActorID: 1, Status: "assigned"}, {ActorID: 1, Search: strings.Repeat("á", 101)}, {ActorID: 1, Search: "a\x00"}, {ActorID: 1, Search: string([]byte{255})},
	} {
		_, err = s.ListMyTasks(t.Context(), q)
		if !errors.Is(err, ErrValidation) {
			t.Fatal("bộ lọc sai được nhận")
		}
	}
	if p.calls != 1 {
		t.Fatal("đầu vào sai tới port")
	}
	q, err := NormalizeMyTaskQuery(MyTaskQuery{ActorID: 1, Page: 2147483647, PageSize: 100, Search: strings.Repeat("á", 100)})
	if err != nil || q.Offset() != 214748364600 {
		t.Fatal("biên Unicode/offset sai")
	}
	for _, status := range []string{"ASSIGNED", "IN_PROGRESS", "PAUSED", "PENDING_REVIEW"} {
		if _, err := NormalizeMyTaskQuery(MyTaskQuery{ActorID: 1, Status: status}); err != nil {
			t.Fatal("trạng thái hợp lệ bị từ chối")
		}
	}
}
func TestMyTasksServiceRightsAndErrorPreserved(t *testing.T) {
	p := &myTasksStub{err: ErrUnavailable}
	s, _ := NewMyTasksService(p)
	_, err := s.ListMyTasks(t.Context(), MyTaskQuery{})
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatal("actor thiếu không bị chặn")
	}
	_, err = s.MyTask(t.Context(), OwnTaskQuery{TaskID: 2})
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatal("detail thiếu actor không bị chặn")
	}
	_, err = s.MyTask(t.Context(), OwnTaskQuery{ActorID: 1})
	if !errors.Is(err, ErrValidation) || p.calls != 0 {
		t.Fatal("task thiếu tới port")
	}
	_, err = s.ListMyTasks(t.Context(), MyTaskQuery{ActorID: 1})
	if !errors.Is(err, ErrUnavailable) || p.calls != 1 {
		t.Fatal("lỗi đọc bị nuốt hoặc retry")
	}
	p.err = ErrNotFound
	_, err = s.MyTask(t.Context(), OwnTaskQuery{ActorID: 1, TaskID: 2})
	if !errors.Is(err, ErrNotFound) || p.calls != 2 {
		t.Fatal("own404 bị nuốt hoặc retry")
	}
	if _, err := NewMyTasksService(nil); !errors.Is(err, ErrValidation) {
		t.Fatal("nhận port nil")
	}
}

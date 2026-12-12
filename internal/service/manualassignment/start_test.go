package manualassignment

import (
	"context"
	"errors"
	"testing"
	"time"
)

type startPort struct {
	calls  int
	err    error
	result StartResult
}

func (p *startPort) Start(context.Context, StartInput) (StartResult, error) {
	p.calls++
	return p.result, p.err
}

func TestStartValidationAndNoRetry(t *testing.T) {
	port := &startPort{err: ErrCommitUnknown}
	service, err := NewStartService(port)
	if err != nil {
		t.Fatal(err)
	}
	valid := StartInput{ActorID: 12, ProjectID: 8, ExpectedStatus: "PLANNING"}
	for _, in := range []StartInput{{ActorID: 0, ProjectID: 8, ExpectedStatus: "PLANNING"}, {ActorID: 12, ProjectID: 0, ExpectedStatus: "PLANNING"}, {ActorID: 12, ProjectID: 8, ExpectedStatus: "IN_PROGRESS"}, {ActorID: 12, ProjectID: 8}} {
		if _, err = service.Start(t.Context(), in); err == nil {
			t.Fatal("input sai được nhận")
		}
	}
	if port.calls != 0 {
		t.Fatal("input sai tới adapter")
	}
	if _, err = service.Start(t.Context(), valid); !errors.Is(err, ErrCommitUnknown) || port.calls != 1 {
		t.Fatal("commit chưa rõ bị mất nguồn hoặc tự retry")
	}
	port.err = nil
	port.result = StartResult{ProjectID: 8, Status: "IN_PROGRESS", StartedAt: time.Now()}
	if _, err = service.Start(t.Context(), valid); err != nil {
		t.Fatal(err)
	}
	port.result.ProjectID = 9
	if _, err = service.Start(t.Context(), valid); !errors.Is(err, ErrPersistence) {
		t.Fatal("projection khác project được nhận")
	}
	if _, err = NewStartService(nil); !errors.Is(err, ErrValidation) {
		t.Fatal("port nil được nhận")
	}
}

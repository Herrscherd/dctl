package dctl

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Herrscherd/dctl/internal/transport"
)

func TestThreadsActiveThreadsKeepsOnlyTheParentChannel(t *testing.T) {
	s := transport.NewStub().Reply(`{"threads":[
		{"id":"t1","name":"a","type":11,"parent_id":"c1"},
		{"id":"t2","name":"b","type":11,"parent_id":"c2"},
		{"id":"t3","name":"c","type":11,"parent_id":"c1"}
	]}`)
	threads, err := thr(s).ActiveThreads(context.Background(), "g1", "c1")
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 2 || threads[0].ID != "t1" || threads[1].ID != "t3" {
		t.Fatalf("threads = %+v, want t1 and t3", threads)
	}
	if call := s.Last(); call.Method != http.MethodGet || call.Path != "/guilds/g1/threads/active" {
		t.Fatalf("call = %s %s", call.Method, call.Path)
	}
}

func TestThreadsActiveThreadsWithoutParentKeepsEveryThread(t *testing.T) {
	s := transport.NewStub().Reply(`{"threads":[{"id":"t1","parent_id":"c1"},{"id":"t2","parent_id":"c2"}]}`)
	threads, err := thr(s).ActiveThreads(context.Background(), "g1", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 2 {
		t.Fatalf("threads = %+v, want both", threads)
	}
}

func TestThreadsArchiveAndUnarchiveSetTheArchivedFlag(t *testing.T) {
	tests := map[string]struct {
		call  func(*Threads) error
		field string
		value bool
	}{
		"archive":   {func(th *Threads) error { return th.Archive(context.Background(), "t1") }, "archived", true},
		"unarchive": {func(th *Threads) error { return th.Unarchive(context.Background(), "t1") }, "archived", false},
		"lock":      {func(th *Threads) error { return th.Lock(context.Background(), "t1") }, "locked", true},
		"unlock":    {func(th *Threads) error { return th.Unlock(context.Background(), "t1") }, "locked", false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s := transport.NewStub().Reply(`{"id":"t1","type":11}`)
			if err := tc.call(thr(s)); err != nil {
				t.Fatal(err)
			}
			assertThreadPatch(t, s.Calls(), tc.field, tc.value)
		})
	}
}

func assertThreadPatch(t *testing.T, calls []transport.Call, field string, value bool) {
	t.Helper()
	if len(calls) != 2 || calls[0].Method != http.MethodGet || calls[0].Path != "/channels/t1" {
		t.Fatalf("calls = %+v, want a read of the channel first", calls)
	}
	patch := calls[1]
	if patch.Method != http.MethodPatch || patch.Path != "/channels/t1" {
		t.Fatalf("patch = %s %s", patch.Method, patch.Path)
	}
	body := asType[map[string]any](t, patch.Body)
	if len(body) != 1 || body[field] != value {
		t.Fatalf("body = %v, want only %s=%v", body, field, value)
	}
}

func TestThreadsStateVerbsRefuseAPlainChannel(t *testing.T) {
	calls := map[string]func(*Threads) error{
		"archive":   func(th *Threads) error { return th.Archive(context.Background(), "c1") },
		"unarchive": func(th *Threads) error { return th.Unarchive(context.Background(), "c1") },
		"lock":      func(th *Threads) error { return th.Lock(context.Background(), "c1") },
		"unlock":    func(th *Threads) error { return th.Unlock(context.Background(), "c1") },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			s := transport.NewStub().Reply(`{"id":"c1","type":0}`)
			err := call(thr(s))
			if !errors.Is(err, ErrNotThread) {
				t.Fatalf("err = %v, want ErrNotThread", err)
			}
			if n := len(s.Calls()); n != 1 {
				t.Fatalf("made %d request(s), want only the type read", n)
			}
		})
	}
}

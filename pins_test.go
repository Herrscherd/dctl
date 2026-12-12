package dctl

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Herrscherd/dctl/internal/transport"
)

func pinsOf(s *transport.Stub) *Pins {
	return &Pins{rt: s, def: &defaults{channel: "def"}}
}

func TestPinsListReadsPinnedMessagesOfChannel(t *testing.T) {
	s := transport.NewStub().Reply(`[{"id":"m1","content":"règle"},{"id":"m2","content":"lien"}]`)
	pinned, err := pinsOf(s).List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pinned) != 2 || pinned[0].ID != "m1" || pinned[1].Content != "lien" {
		t.Fatalf("pinned = %+v", pinned)
	}
	if call := s.Last(); call.Method != http.MethodGet || call.Path != "/channels/def/pins" {
		t.Fatalf("call = %s %s", call.Method, call.Path)
	}
}

func TestPinsPinAndUnpinTargetTheMessage(t *testing.T) {
	s := transport.NewStub()
	pins := pinsOf(s)
	if err := pins.Pin(context.Background(), "chan", "m7"); err != nil {
		t.Fatal(err)
	}
	if call := s.Last(); call.Method != http.MethodPut || call.Path != "/channels/chan/pins/m7" {
		t.Fatalf("pin call = %s %s", call.Method, call.Path)
	}
	if err := pins.Unpin(context.Background(), "chan", "m7"); err != nil {
		t.Fatal(err)
	}
	if call := s.Last(); call.Method != http.MethodDelete || call.Path != "/channels/chan/pins/m7" {
		t.Fatalf("unpin call = %s %s", call.Method, call.Path)
	}
}

func TestPinsWithoutChannelAndDefaultFailsBeforeRequest(t *testing.T) {
	s := transport.NewStub()
	pins := &Pins{rt: s, def: &defaults{}}
	if err := pins.Pin(context.Background(), "", "m1"); !errors.Is(err, ErrNoChannel) {
		t.Fatalf("err = %v, want ErrNoChannel", err)
	}
	if len(s.Calls()) != 0 {
		t.Fatalf("made %d request(s) without a channel", len(s.Calls()))
	}
}

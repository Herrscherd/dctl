package dctl

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Herrscherd/dctl/internal/transport"
)

func TestSendButtonsPostsOneActionRowPerRow(t *testing.T) {
	s := transport.NewStub().Reply(`{"id":"m1"}`)
	c := &Components{rt: s, def: &defaults{channel: "def"}}
	rows := [][]Button{
		{{Label: "Oui", Style: ButtonSuccess, CustomID: "dctlbtn:yes"}, {Label: "Non", Style: ButtonDanger, CustomID: "dctlbtn:no"}},
		{{Label: "Doc", Style: ButtonLink, URL: "https://example.com/doc"}},
	}
	msg, err := c.SendButtons(context.Background(), "", "", "pick", rows)
	if err != nil {
		t.Fatal(err)
	}
	if msg.ID != "m1" {
		t.Fatalf("msg = %+v", msg)
	}
	call := s.Last()
	if call.Method != http.MethodPost || call.Path != "/channels/def/messages" {
		t.Fatalf("call = %s %s", call.Method, call.Path)
	}
	body := asType[map[string]any](t, call.Body)
	layout := asType[[]map[string]any](t, body["components"])
	if len(layout) != 2 || layout[0]["type"] != 1 {
		t.Fatalf("want two ACTION_ROW components, got %v", layout)
	}
	first := asType[[]map[string]any](t, layout[0]["components"])
	if len(first) != 2 || first[0]["type"] != 2 || first[0]["style"] != 3 || first[0]["custom_id"] != "dctlbtn:yes" {
		t.Fatalf("first row buttons = %v", first)
	}
	link := asType[[]map[string]any](t, layout[1]["components"])[0]
	if link["style"] != 5 || link["url"] != "https://example.com/doc" {
		t.Fatalf("link button = %v", link)
	}
	if _, ok := link["custom_id"]; ok {
		t.Errorf("a link button must not carry a custom_id: %v", link)
	}
}

func TestSendButtonsReplyThreadsUnderMessage(t *testing.T) {
	s := transport.NewStub().Reply(`{"id":"m2"}`)
	c := &Components{rt: s, def: &defaults{channel: "def"}}
	rows := [][]Button{{{Label: "Ok", Style: ButtonPrimary, CustomID: "dctlbtn:ok"}}}
	if _, err := c.SendButtons(context.Background(), "chan", "root", "pick", rows); err != nil {
		t.Fatal(err)
	}
	body := asType[map[string]any](t, s.Last().Body)
	ref := asType[map[string]any](t, body["message_reference"])
	if ref["message_id"] != "root" {
		t.Errorf("message_reference = %v, want the reply target", ref)
	}
	if s.Last().Path != "/channels/chan/messages" {
		t.Errorf("path = %s", s.Last().Path)
	}
}

func TestSendButtonsRefusesInvalidLayoutBeforeAnyRequest(t *testing.T) {
	ok := Button{Label: "ok", Style: ButtonPrimary, CustomID: "id"}
	tests := map[string][][]Button{
		"no rows":                  {},
		"six rows":                 {{ok}, {ok}, {ok}, {ok}, {ok}, {ok}},
		"empty row":                {{}},
		"six buttons in a row":     {{ok, ok, ok, ok, ok, ok}},
		"empty label":              {{Button{Style: ButtonPrimary, CustomID: "id"}}},
		"label over 80 chars":      {{Button{Label: strings.Repeat("x", 81), Style: ButtonPrimary, CustomID: "id"}}},
		"button without custom id": {{Button{Label: "a", Style: ButtonPrimary}}},
		"custom id over 100":       {{Button{Label: "a", Style: ButtonPrimary, CustomID: strings.Repeat("x", 101)}}},
		"link without URL":         {{Button{Label: "a", Style: ButtonLink}}},
		"link with custom id":      {{Button{Label: "a", Style: ButtonLink, URL: "https://e.x", CustomID: "id"}}},
		"primary with URL":         {{Button{Label: "a", Style: ButtonPrimary, CustomID: "id", URL: "https://e.x"}}},
		"unknown style":            {{Button{Label: "a", Style: 9, CustomID: "id"}}},
	}
	for name, rows := range tests {
		t.Run(name, func(t *testing.T) {
			s := transport.NewStub()
			c := &Components{rt: s, def: &defaults{channel: "def"}}
			_, err := c.SendButtons(context.Background(), "", "", "pick", rows)
			if !errors.Is(err, ErrInvalidComponent) {
				t.Fatalf("err = %v, want ErrInvalidComponent", err)
			}
			if len(s.Calls()) != 0 {
				t.Fatalf("an invalid layout made %d request(s)", len(s.Calls()))
			}
		})
	}
}

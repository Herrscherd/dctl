package dctl

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Herrscherd/dctl/internal/transport"
)

func TestRespondModalSendsModalCallbackWithTextInputs(t *testing.T) {
	s := transport.NewStub()
	in := &Interactions{rt: s}
	modal := Modal{
		CustomID: "dctlmodal:note",
		Title:    "Note",
		Fields: []TextField{
			{CustomID: "subject", Label: "Sujet", Required: true, MaxLength: 80},
			{CustomID: "body", Label: "Détail", Style: TextParagraph, Placeholder: "écris ici"},
		},
	}
	if err := in.RespondModal(context.Background(), "iid", "tok", modal); err != nil {
		t.Fatal(err)
	}
	call := s.Last()
	if call.Method != http.MethodPost || call.Path != "/interactions/iid/tok/callback" {
		t.Fatalf("call = %s %s", call.Method, call.Path)
	}
	body := asType[map[string]any](t, call.Body)
	if body["type"] != callbackModal {
		t.Fatalf("type = %v, want %d (MODAL)", body["type"], callbackModal)
	}
	data := asType[map[string]any](t, body["data"])
	if data["custom_id"] != "dctlmodal:note" || data["title"] != "Note" {
		t.Fatalf("data = %v", data)
	}
	rows := asType[[]map[string]any](t, data["components"])
	if len(rows) != 2 || rows[0]["type"] != 1 {
		t.Fatalf("want two ACTION_ROW, got %v", rows)
	}
	short := asType[[]map[string]any](t, rows[0]["components"])[0]
	if short["type"] != 4 || short["style"] != 1 || short["custom_id"] != "subject" || short["required"] != true || short["max_length"] != 80 {
		t.Errorf("short input = %v", short)
	}
	if _, ok := short["min_length"]; ok {
		t.Errorf("min_length must be omitted when unset: %v", short)
	}
	paragraph := asType[[]map[string]any](t, rows[1]["components"])[0]
	if paragraph["style"] != 2 || paragraph["placeholder"] != "écris ici" {
		t.Errorf("paragraph input = %v", paragraph)
	}
}

func TestRespondModalRefusesInvalidModalBeforeAnyRequest(t *testing.T) {
	field := TextField{CustomID: "f", Label: "F"}
	tests := map[string]Modal{
		"empty title":      {CustomID: "m", Title: "", Fields: []TextField{field}},
		"title over 45":    {CustomID: "m", Title: strings.Repeat("t", 46), Fields: []TextField{field}},
		"no fields":        {CustomID: "m", Title: "T"},
		"six fields":       {CustomID: "m", Title: "T", Fields: []TextField{field, field, field, field, field, field}},
		"label over 45":    {CustomID: "m", Title: "T", Fields: []TextField{{CustomID: "f", Label: strings.Repeat("l", 46)}}},
		"unknown style":    {CustomID: "m", Title: "T", Fields: []TextField{{CustomID: "f", Label: "F", Style: 7}}},
		"empty field id":   {CustomID: "m", Title: "T", Fields: []TextField{{Label: "F"}}},
		"max over 4000":    {CustomID: "m", Title: "T", Fields: []TextField{{CustomID: "f", Label: "F", MaxLength: 4001}}},
		"min over max":     {CustomID: "m", Title: "T", Fields: []TextField{{CustomID: "f", Label: "F", MinLength: 10, MaxLength: 5}}},
		"negative max":     {CustomID: "m", Title: "T", Fields: []TextField{{CustomID: "f", Label: "F", MaxLength: -3}}},
		"placeholder long": {CustomID: "m", Title: "T", Fields: []TextField{{CustomID: "f", Label: "F", Placeholder: strings.Repeat("p", 101)}}},
	}
	for name, modal := range tests {
		t.Run(name, func(t *testing.T) {
			s := transport.NewStub()
			err := (&Interactions{rt: s}).RespondModal(context.Background(), "iid", "tok", modal)
			if !errors.Is(err, ErrInvalidComponent) {
				t.Fatalf("err = %v, want ErrInvalidComponent", err)
			}
			if len(s.Calls()) != 0 {
				t.Fatalf("an invalid modal made %d request(s)", len(s.Calls()))
			}
		})
	}
}

func TestModalSubmitValueIsReadByFieldID(t *testing.T) {
	raw := `{
		"id": "222", "type": 5, "token": "tok", "channel_id": "999",
		"member": {"user": {"id": "42", "username": "neo"}},
		"data": {"custom_id": "dctlmodal:note", "components": [
			{"type": 1, "components": [{"type": 4, "custom_id": "subject", "value": "Réunion"}]},
			{"type": 1, "components": [{"type": 4, "custom_id": "body", "value": "à 10 h"}]}
		]}
	}`
	var in Interaction
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		t.Fatal(err)
	}
	if in.Type != InteractionModalSubmit {
		t.Fatalf("type = %d, want %d", in.Type, InteractionModalSubmit)
	}
	if in.Data.CustomID != "dctlmodal:note" {
		t.Fatalf("custom_id = %q", in.Data.CustomID)
	}
	if value, ok := in.Data.ModalValue("body"); !ok || value != "à 10 h" {
		t.Fatalf("ModalValue(body) = %q, %v", value, ok)
	}
	if _, ok := in.Data.ModalValue("absent"); ok {
		t.Fatal("ModalValue reported a field the submission does not hold")
	}
}

package dctl

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Herrscherd/dctl/internal/transport"
)

func self(s *transport.Stub) *Self {
	return &Self{rt: s, def: &defaults{rt: s, guilds: &Guilds{rt: s}}}
}

func TestSelfGetReadsOwnAccount(t *testing.T) {
	s := transport.NewStub().Reply(`{"id":"b1","username":"herr","global_name":"Herr","avatar":"a1","banner":"bn1"}`)
	user, err := self(s).Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != "b1" || user.Username != "herr" || user.GlobalName != "Herr" || user.Avatar != "a1" || user.Banner != "bn1" {
		t.Fatalf("user = %+v", user)
	}
	if c := s.Last(); c.Method != http.MethodGet || c.Path != "/users/@me" {
		t.Errorf("call = %s %s", c.Method, c.Path)
	}
}

func TestSelfApplicationReadsApplication(t *testing.T) {
	s := transport.NewStub().Reply(`{"id":"a1","name":"herr","description":"d","flags":262144}`)
	app, err := self(s).Application(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if app.ID != "a1" || app.Name != "herr" || app.Description != "d" {
		t.Fatalf("app = %+v", app)
	}
	if c := s.Last(); c.Method != http.MethodGet || c.Path != "/applications/@me" {
		t.Errorf("call = %s %s", c.Method, c.Path)
	}
}

func TestApplicationIntentFlags(t *testing.T) {
	tests := []struct {
		name  string
		flags int
		check func(Application) bool
		want  bool
	}{
		{"message content", appFlagMessageContent, Application.MessageContentGranted, true},
		{"message content limited", appFlagMessageContentLimited, Application.MessageContentGranted, true},
		{"message content absent", appFlagGuildMembers, Application.MessageContentGranted, false},
		{"members", appFlagGuildMembers, Application.ServerMembersGranted, true},
		{"members limited", appFlagGuildMembersLimited, Application.ServerMembersGranted, true},
		{"members absent", appFlagMessageContent, Application.ServerMembersGranted, false},
		{"presence", appFlagPresence, Application.PresenceGranted, true},
		{"presence limited", appFlagPresenceLimited, Application.PresenceGranted, true},
		{"presence absent", 0, Application.PresenceGranted, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.check(Application{Flags: tt.flags}); got != tt.want {
				t.Errorf("granted = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSelfSetDescriptionSendsText(t *testing.T) {
	s := transport.NewStub()
	if err := self(s).SetDescription(context.Background(), "bonjour"); err != nil {
		t.Fatal(err)
	}
	c := s.Last()
	if c.Method != http.MethodPatch || c.Path != "/applications/@me" {
		t.Fatalf("call = %s %s", c.Method, c.Path)
	}
	if !sameJSON(t, c.Body, map[string]any{"description": "bonjour"}) {
		t.Errorf("body = %+v", c.Body)
	}
}

func TestSelfSetDescriptionEmptySendsEmptyString(t *testing.T) {
	s := transport.NewStub()
	if err := self(s).SetDescription(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, s.Last().Body, map[string]any{"description": ""}) {
		t.Errorf("body = %+v", s.Last().Body)
	}
}

func TestSelfSetNicknameOnGuild(t *testing.T) {
	s := transport.NewStub()
	if err := self(s).SetNickname(context.Background(), "g1", "herr"); err != nil {
		t.Fatal(err)
	}
	c := s.Last()
	if c.Method != http.MethodPatch || c.Path != "/guilds/g1/members/@me" {
		t.Fatalf("call = %s %s", c.Method, c.Path)
	}
	if !sameJSON(t, c.Body, map[string]any{"nick": "herr"}) {
		t.Errorf("body = %+v", c.Body)
	}
}

func TestSelfSetNicknameEmptyClears(t *testing.T) {
	s := transport.NewStub()
	if err := self(s).SetNickname(context.Background(), "g1", ""); err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, s.Last().Body, map[string]any{"nick": nil}) {
		t.Errorf("body = %+v, want nick null", s.Last().Body)
	}
}

func TestSelfSetNicknameResolvesSoleGuild(t *testing.T) {
	s := transport.NewStub().Reply(`[{"id":"g9","name":"srv"}]`)
	if err := self(s).SetNickname(context.Background(), "", "herr"); err != nil {
		t.Fatal(err)
	}
	if c := s.Last(); c.Path != "/guilds/g9/members/@me" {
		t.Errorf("path = %s, want the sole guild", c.Path)
	}
}

func TestSelfApplicationCommandsListsBothScopes(t *testing.T) {
	s := transport.NewStub().
		Reply(`{"id":"app1"}`).
		Reply(`[{"id":"c1","name":"ping"}]`).
		Reply(`[{"id":"c2","name":"here"}]`)
	scopes, err := self(s).ApplicationCommands(context.Background(), "g1")
	if err != nil {
		t.Fatal(err)
	}
	if len(scopes.Global) != 1 || scopes.Global[0].Name != "ping" {
		t.Errorf("global = %+v", scopes.Global)
	}
	if len(scopes.Guild) != 1 || scopes.Guild[0].Name != "here" {
		t.Errorf("guild = %+v", scopes.Guild)
	}
	calls := s.Calls()
	if got := calls[1].Path; got != "/applications/app1/commands" {
		t.Errorf("global path = %s", got)
	}
	if got := calls[2].Path; got != "/applications/app1/guilds/g1/commands" {
		t.Errorf("guild path = %s", got)
	}
}

func TestSelfApplicationCommandsTransportError(t *testing.T) {
	boom := errors.New("boom")
	s := transport.NewStub().Fail(boom)
	if _, err := self(s).ApplicationCommands(context.Background(), "g1"); !errors.Is(err, boom) {
		t.Errorf("err = %v, want the transport error", err)
	}
}
